package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/raul-clearframe/repo-salvage/internal/audit"
)

func fixtureResult() audit.Result {
	return audit.Result{
		SchemaVersion: "1.0",
		Root:          "/tmp/example",
		Module:        "example.com/widget",
		GeneratedAt:   time.Date(2026, 8, 1, 15, 0, 0, 0, time.UTC),
		Metrics:       audit.Metrics{Packages: 2, GoFiles: 4, TestFiles: 2, Lines: 80, Todos: 1},
		Checks: []audit.Check{
			{Name: "go test", Status: audit.StatusFail, ExitCode: 1, DurationMS: 25, Output: "FAIL TestInvariant\n"},
			{Name: "go vet", Status: audit.StatusPass, ExitCode: 0, DurationMS: 10},
		},
		Risk: audit.RiskSummary{
			Level: audit.RiskHigh,
			Findings: []audit.Finding{
				{Code: "tests-failing", Severity: audit.SeverityHigh, Summary: "The test suite failed.", Evidence: "go test exited with code 1"},
			},
		},
	}
}

func TestMarkdownIncludesDecisionEvidenceAndLimitations(t *testing.T) {
	report := Markdown(fixtureResult())

	for _, expected := range []string{
		"# Go repository triage",
		"example.com/widget",
		"HIGH",
		"go test",
		"FAIL TestInvariant",
		"tests-failing",
		"does not decide whether a rewrite is required",
	} {
		if !strings.Contains(report, expected) {
			t.Fatalf("Markdown() missing %q\n%s", expected, report)
		}
	}

	for lineNumber, line := range strings.Split(report, "\n") {
		if strings.TrimRight(line, " \t") != line {
			t.Fatalf("Markdown() line %d has trailing whitespace: %q", lineNumber+1, line)
		}
	}
}

func TestJSONUsesStableSchema(t *testing.T) {
	payload, err := JSON(fixtureResult())
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(): %v", err)
	}
	if decoded["schema_version"] != "1.0" {
		t.Fatalf("schema_version = %#v, want 1.0", decoded["schema_version"])
	}
	if decoded["module"] != "example.com/widget" {
		t.Fatalf("module = %#v, want example.com/widget", decoded["module"])
	}
}
