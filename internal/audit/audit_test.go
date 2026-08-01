package audit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	results []CommandResult
	specs   []CommandSpec
}

func (runner *fakeRunner) Run(_ context.Context, spec CommandSpec) CommandResult {
	runner.specs = append(runner.specs, spec)
	result := runner.results[0]
	runner.results = runner.results[1:]
	return result
}

func TestRunRejectsDirectoryWithoutGoModule(t *testing.T) {
	root := t.TempDir()

	_, err := Run(context.Background(), Config{Root: root}, &fakeRunner{})

	if !errors.Is(err, ErrNotGoModule) {
		t.Fatalf("Run() error = %v, want ErrNotGoModule", err)
	}
}

func TestRunInventoriesRepositoryAndExecutesReadonlyChecks(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "go.mod", "module example.com/widget\n\ngo 1.24\n")
	writeFixture(t, root, "main.go", "package widget\n\n// TODO: remove adapter\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
	writeFixture(t, root, "main_test.go", "package widget\n\nfunc ExampleAdd() {\n\t_ = Add(1, 2)\n}\n")
	writeFixture(t, root, "sub/helper.go", "package sub\n\nfunc Ready() bool { return true }\n")
	writeFixture(t, root, "vendor/ignored.go", "package ignored\n")

	runner := &fakeRunner{results: []CommandResult{
		{ExitCode: 0, Duration: 20 * time.Millisecond, Output: "ok example.com/widget"},
		{ExitCode: 0, Duration: 30 * time.Millisecond, Output: "ok example.com/widget"},
		{ExitCode: 0, Duration: 10 * time.Millisecond},
	}}

	result, err := Run(context.Background(), Config{
		Root:           root,
		CommandTimeout: time.Minute,
		MaxOutputBytes: 4096,
	}, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Module != "example.com/widget" {
		t.Fatalf("Module = %q, want example.com/widget", result.Module)
	}
	wantMetrics := Metrics{Packages: 2, GoFiles: 3, TestFiles: 1, Lines: 14, Todos: 1}
	if !reflect.DeepEqual(result.Metrics, wantMetrics) {
		t.Fatalf("Metrics = %#v, want %#v", result.Metrics, wantMetrics)
	}
	if len(result.Checks) != 3 {
		t.Fatalf("len(Checks) = %d, want 3", len(result.Checks))
	}
	for _, check := range result.Checks {
		if check.Status != StatusPass {
			t.Fatalf("check %q status = %q, want pass", check.Name, check.Status)
		}
	}

	wantArgs := [][]string{
		{"test", "-mod=readonly", "./..."},
		{"test", "-mod=readonly", "-race", "./..."},
		{"vet", "-mod=readonly", "./..."},
	}
	if len(runner.specs) != len(wantArgs) {
		t.Fatalf("runner calls = %d, want %d", len(runner.specs), len(wantArgs))
	}
	for index, spec := range runner.specs {
		if spec.Name != "go" || !reflect.DeepEqual(spec.Args, wantArgs[index]) {
			t.Fatalf("call %d = %s %v, want go %v", index, spec.Name, spec.Args, wantArgs[index])
		}
		if spec.Dir != root {
			t.Fatalf("call %d dir = %q, want %q", index, spec.Dir, root)
		}
	}
}

func TestRunReportsFailedChecksWithoutHidingEvidence(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "go.mod", "module example.com/broken\n\ngo 1.24\n")
	writeFixture(t, root, "broken.go", "package broken\n")

	runner := &fakeRunner{results: []CommandResult{
		{ExitCode: 1, Output: "--- FAIL: TestInvariant\nexpected 1, got 2"},
		{ExitCode: 1, Output: "WARNING: DATA RACE"},
		{ExitCode: 0},
	}}

	result, err := Run(context.Background(), Config{Root: root, MaxOutputBytes: 4096}, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Risk.Level != RiskHigh {
		t.Fatalf("Risk.Level = %q, want high", result.Risk.Level)
	}
	if !hasFinding(result.Risk.Findings, "tests-failing") {
		t.Fatal("missing tests-failing finding")
	}
	if !hasFinding(result.Risk.Findings, "race-check-failing") {
		t.Fatal("missing race-check-failing finding")
	}
	if !strings.Contains(result.Checks[0].Output, "TestInvariant") {
		t.Fatalf("test output = %q, want failure evidence", result.Checks[0].Output)
	}
}

func TestRunTruncatesCommandOutputAtConfiguredLimit(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "go.mod", "module example.com/noisy\n\ngo 1.24\n")
	writeFixture(t, root, "noisy.go", "package noisy\n")

	runner := &fakeRunner{results: []CommandResult{
		{ExitCode: 1, Output: strings.Repeat("x", 100)},
		{ExitCode: 0},
		{ExitCode: 0},
	}}

	result, err := Run(context.Background(), Config{Root: root, MaxOutputBytes: 24}, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(result.Checks[0].Output) > 50 {
		t.Fatalf("truncated output length = %d, want <= 50", len(result.Checks[0].Output))
	}
	if !strings.Contains(result.Checks[0].Output, "truncated") {
		t.Fatalf("truncated output = %q, want marker", result.Checks[0].Output)
	}
}

func TestRunMarksUnavailableToolingAsUnknownEvidence(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "go.mod", "module example.com/missing\n\ngo 1.24\n")
	writeFixture(t, root, "main.go", "package missing\n")

	runner := &fakeRunner{results: []CommandResult{
		{Err: ErrCommandUnavailable},
		{Err: ErrCommandUnavailable},
		{Err: ErrCommandUnavailable},
	}}

	result, err := Run(context.Background(), Config{Root: root}, runner)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Risk.Level != RiskUnknown {
		t.Fatalf("Risk.Level = %q, want unknown", result.Risk.Level)
	}
	for _, check := range result.Checks {
		if check.Status != StatusUnavailable {
			t.Fatalf("check status = %q, want unavailable", check.Status)
		}
	}
}

func writeFixture(t *testing.T, root, relativePath, contents string) {
	t.Helper()
	path := filepath.Join(root, relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}

func hasFinding(findings []Finding, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
