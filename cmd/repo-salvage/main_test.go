package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/raul-clearframe/repo-salvage/internal/audit"
)

func TestParseOptionsDefaultsToMarkdownAndCurrentDirectory(t *testing.T) {
	options, err := parseOptions(nil)
	if err != nil {
		t.Fatalf("parseOptions() error = %v", err)
	}
	if options.Root != "." || options.Format != "markdown" || options.Timeout != 2*time.Minute {
		t.Fatalf("options = %#v", options)
	}
}

func TestParseOptionsRejectsUnknownFormat(t *testing.T) {
	_, err := parseOptions([]string{"--format", "xml"})
	if err == nil || !strings.Contains(err.Error(), "format") {
		t.Fatalf("parseOptions() error = %v, want format validation error", err)
	}
}

func TestParseOptionsRejectsInvalidBoundsAndExtraPaths(t *testing.T) {
	for _, args := range [][]string{
		{"--timeout", "0s"},
		{"--max-output", "0"},
		{"first", "second"},
	} {
		if _, err := parseOptions(args); err == nil {
			t.Fatalf("parseOptions(%v) error = nil, want validation error", args)
		}
	}
}

func TestRunWritesJSONToStdout(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	auditFn := func(context.Context, audit.Config, audit.Runner) (audit.Result, error) {
		return audit.Result{SchemaVersion: "1.0", Module: "example.com/widget"}, nil
	}

	exitCode := run([]string{"--format", "json", "/repo"}, stdout, stderr, auditFn)

	if exitCode != 0 {
		t.Fatalf("run() exitCode = %d, stderr = %q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"module": "example.com/widget"`) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunReturnsNonzeroWhenAuditCannotStart(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	auditFn := func(context.Context, audit.Config, audit.Runner) (audit.Result, error) {
		return audit.Result{}, errors.New("not a Go module")
	}

	exitCode := run([]string{"/repo"}, stdout, stderr, auditFn)

	if exitCode != 1 {
		t.Fatalf("run() exitCode = %d, want 1", exitCode)
	}
	if !strings.Contains(stderr.String(), "not a Go module") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunWritesMarkdownToRequestedFile(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "triage.md")
	auditFn := func(context.Context, audit.Config, audit.Runner) (audit.Result, error) {
		return audit.Result{SchemaVersion: "1.0", Module: "example.com/widget"}, nil
	}

	exitCode := run([]string{"--output", outputPath, "/repo"}, io.Discard, io.Discard, auditFn)

	if exitCode != 0 {
		t.Fatalf("run() exitCode = %d, want 0", exitCode)
	}
	payload, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", outputPath, err)
	}
	if !strings.Contains(string(payload), "example.com/widget") {
		t.Fatalf("output = %q, want module", payload)
	}
}

func TestRunReportsOutputFailures(t *testing.T) {
	auditFn := func(context.Context, audit.Config, audit.Runner) (audit.Result, error) {
		return audit.Result{SchemaVersion: "1.0", Module: "example.com/widget"}, nil
	}

	t.Run("file", func(t *testing.T) {
		stderr := &bytes.Buffer{}
		exitCode := run([]string{"--output", t.TempDir()}, io.Discard, stderr, auditFn)
		if exitCode != 1 || !strings.Contains(stderr.String(), "write report") {
			t.Fatalf("exitCode = %d, stderr = %q", exitCode, stderr.String())
		}
	})

	t.Run("stdout", func(t *testing.T) {
		stderr := &bytes.Buffer{}
		exitCode := run(nil, failingWriter{}, stderr, auditFn)
		if exitCode != 1 || !strings.Contains(stderr.String(), "write output") {
			t.Fatalf("exitCode = %d, stderr = %q", exitCode, stderr.String())
		}
	})
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	stderr := &bytes.Buffer{}
	exitCode := run([]string{"--format", "xml"}, io.Discard, stderr, audit.Run)
	if exitCode != 2 || !strings.Contains(stderr.String(), "unsupported format") {
		t.Fatalf("exitCode = %d, stderr = %q", exitCode, stderr.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
