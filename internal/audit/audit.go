package audit

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	SchemaVersion = "1.0"

	defaultCommandTimeout = 2 * time.Minute
	defaultMaxOutputBytes = 16 * 1024
)

var (
	ErrNotGoModule        = errors.New("not a Go module")
	ErrCommandUnavailable = errors.New("command unavailable")
)

type CheckStatus string

const (
	StatusPass        CheckStatus = "pass"
	StatusFail        CheckStatus = "fail"
	StatusUnavailable CheckStatus = "unavailable"
)

type RiskLevel string

const (
	RiskLow      RiskLevel = "low"
	RiskModerate RiskLevel = "moderate"
	RiskHigh     RiskLevel = "high"
	RiskUnknown  RiskLevel = "unknown"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityModerate Severity = "moderate"
	SeverityHigh     Severity = "high"
)

type Config struct {
	Root           string
	CommandTimeout time.Duration
	MaxOutputBytes int
}

type CommandSpec struct {
	Name    string
	Args    []string
	Dir     string
	Timeout time.Duration
}

type CommandResult struct {
	ExitCode int
	Duration time.Duration
	Output   string
	Err      error
}

type Runner interface {
	Run(context.Context, CommandSpec) CommandResult
}

type Metrics struct {
	Packages  int `json:"packages"`
	GoFiles   int `json:"go_files"`
	TestFiles int `json:"test_files"`
	Lines     int `json:"lines"`
	Todos     int `json:"todos"`
}

type Check struct {
	Name       string      `json:"name"`
	Command    string      `json:"command"`
	Status     CheckStatus `json:"status"`
	ExitCode   int         `json:"exit_code"`
	DurationMS int64       `json:"duration_ms"`
	Output     string      `json:"output,omitempty"`
}

type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Summary  string   `json:"summary"`
	Evidence string   `json:"evidence,omitempty"`
}

type RiskSummary struct {
	Level    RiskLevel `json:"level"`
	Findings []Finding `json:"findings"`
}

type Result struct {
	SchemaVersion string      `json:"schema_version"`
	Root          string      `json:"root"`
	Module        string      `json:"module"`
	GeneratedAt   time.Time   `json:"generated_at"`
	Metrics       Metrics     `json:"metrics"`
	Checks        []Check     `json:"checks"`
	Risk          RiskSummary `json:"risk"`
}

type checkDefinition struct {
	name     string
	args     []string
	code     string
	severity Severity
	summary  string
}

var checkDefinitions = []checkDefinition{
	{name: "go test", args: []string{"test", "-mod=readonly", "./..."}, code: "tests-failing", severity: SeverityHigh, summary: "The test suite failed."},
	{name: "go test -race", args: []string{"test", "-mod=readonly", "-race", "./..."}, code: "race-check-failing", severity: SeverityHigh, summary: "The race-enabled test suite failed."},
	{name: "go vet", args: []string{"vet", "-mod=readonly", "./..."}, code: "vet-failing", severity: SeverityModerate, summary: "Go vet reported a problem."},
}

func Run(ctx context.Context, config Config, runner Runner) (Result, error) {
	config = withDefaults(config)
	root, err := filepath.Abs(config.Root)
	if err != nil {
		return Result{}, fmt.Errorf("resolve repository root: %w", err)
	}

	module, err := readModule(root)
	if err != nil {
		return Result{}, err
	}
	metrics, err := inventory(root)
	if err != nil {
		return Result{}, err
	}
	if runner == nil {
		return Result{}, errors.New("runner is required")
	}

	result := Result{
		SchemaVersion: SchemaVersion,
		Root:          root,
		Module:        module,
		GeneratedAt:   time.Now().UTC(),
		Metrics:       metrics,
		Checks:        make([]Check, 0, len(checkDefinitions)),
	}

	for _, definition := range checkDefinitions {
		spec := CommandSpec{
			Name:    "go",
			Args:    append([]string(nil), definition.args...),
			Dir:     root,
			Timeout: config.CommandTimeout,
		}
		commandResult := runner.Run(ctx, spec)
		check := toCheck(definition, commandResult, config.MaxOutputBytes)
		result.Checks = append(result.Checks, check)
	}

	result.Risk = summarizeRisk(result.Checks, metrics)
	return result, nil
}

func withDefaults(config Config) Config {
	if config.Root == "" {
		config.Root = "."
	}
	if config.CommandTimeout <= 0 {
		config.CommandTimeout = defaultCommandTimeout
	}
	if config.MaxOutputBytes <= 0 {
		config.MaxOutputBytes = defaultMaxOutputBytes
	}
	return config
}

func readModule(root string) (string, error) {
	path := filepath.Join(root, "go.mod")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w: %s", ErrNotGoModule, root)
	}
	if err != nil {
		return "", fmt.Errorf("open go.mod: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			module := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			if module != "" {
				return module, nil
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	return "", fmt.Errorf("%w: go.mod has no module directive", ErrNotGoModule)
}

func inventory(root string) (Metrics, error) {
	var metrics Metrics
	packageDirs := make(map[string]struct{})

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && shouldSkipDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}

		metrics.GoFiles++
		if strings.HasSuffix(entry.Name(), "_test.go") {
			metrics.TestFiles++
		}
		packageDirs[filepath.Dir(path)] = struct{}{}

		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			metrics.Lines++
			upper := strings.ToUpper(scanner.Text())
			if strings.Contains(upper, "TODO") || strings.Contains(upper, "FIXME") {
				metrics.Todos++
			}
		}
		scanErr := scanner.Err()
		closeErr := file.Close()
		if scanErr != nil {
			return fmt.Errorf("scan %s: %w", path, scanErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close %s: %w", path, closeErr)
		}
		return nil
	})
	if err != nil {
		return Metrics{}, fmt.Errorf("inventory repository: %w", err)
	}
	metrics.Packages = len(packageDirs)
	return metrics, nil
}

func shouldSkipDirectory(name string) bool {
	switch name {
	case ".git", "vendor", "node_modules":
		return true
	default:
		return false
	}
}

func toCheck(definition checkDefinition, result CommandResult, maxOutputBytes int) Check {
	status := StatusPass
	if errors.Is(result.Err, ErrCommandUnavailable) {
		status = StatusUnavailable
	} else if result.Err != nil || result.ExitCode != 0 {
		status = StatusFail
	}

	return Check{
		Name:       definition.name,
		Command:    "go " + strings.Join(definition.args, " "),
		Status:     status,
		ExitCode:   result.ExitCode,
		DurationMS: result.Duration.Milliseconds(),
		Output:     truncateOutput(result.Output, maxOutputBytes),
	}
}

func truncateOutput(output string, maxBytes int) string {
	output = strings.ToValidUTF8(output, "�")
	if len(output) <= maxBytes {
		return output
	}
	return output[:maxBytes] + "\n[output truncated]"
}

func summarizeRisk(checks []Check, metrics Metrics) RiskSummary {
	findings := make([]Finding, 0)
	unavailable := 0
	level := RiskLow

	for index, check := range checks {
		if check.Status == StatusUnavailable {
			unavailable++
			continue
		}
		if check.Status != StatusFail {
			continue
		}
		definition := checkDefinitions[index]
		findings = append(findings, Finding{
			Code:     definition.code,
			Severity: definition.severity,
			Summary:  definition.summary,
			Evidence: fmt.Sprintf("%s exited with code %d", definition.name, check.ExitCode),
		})
		if definition.severity == SeverityHigh {
			level = RiskHigh
		} else if level != RiskHigh {
			level = RiskModerate
		}
	}

	if unavailable == len(checks) {
		return RiskSummary{Level: RiskUnknown, Findings: []Finding{{
			Code: "tooling-unavailable", Severity: SeverityInfo,
			Summary: "Go tooling was unavailable, so executable evidence could not be collected.",
		}}}
	}
	if metrics.TestFiles == 0 {
		findings = append(findings, Finding{
			Code: "no-test-files", Severity: SeverityModerate,
			Summary: "No Go test files were found.",
		})
		if level == RiskLow {
			level = RiskModerate
		}
	}
	if metrics.Todos > 0 {
		findings = append(findings, Finding{
			Code: "todo-markers", Severity: SeverityLow,
			Summary: fmt.Sprintf("Found %d TODO or FIXME marker(s).", metrics.Todos),
		})
	}

	return RiskSummary{Level: level, Findings: findings}
}
