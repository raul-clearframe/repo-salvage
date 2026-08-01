package main

import (
	"bytes"
	"context"
	"errors"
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
