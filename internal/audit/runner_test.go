package audit

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestExecRunnerCapturesSuccessfulCommand(t *testing.T) {
	result := (ExecRunner{}).Run(context.Background(), CommandSpec{
		Name:    "go",
		Args:    []string{"version"},
		Dir:     t.TempDir(),
		Timeout: time.Minute,
	})

	if result.Err != nil {
		t.Fatalf("ExecRunner.Run() error = %v", result.Err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", result.ExitCode)
	}
	if !strings.Contains(result.Output, "go version") {
		t.Fatalf("Output = %q, want Go version evidence", result.Output)
	}
	if result.Duration <= 0 {
		t.Fatalf("Duration = %v, want positive duration", result.Duration)
	}
}

func TestExecRunnerPreservesNonzeroExitEvidence(t *testing.T) {
	result := (ExecRunner{}).Run(context.Background(), CommandSpec{
		Name: "go",
		Args: []string{"not-a-real-go-command"},
		Dir:  t.TempDir(),
	})

	if result.Err == nil {
		t.Fatal("ExecRunner.Run() error = nil, want command failure")
	}
	if result.ExitCode == 0 {
		t.Fatal("ExitCode = 0, want nonzero exit code")
	}
	if result.Output == "" {
		t.Fatal("Output is empty, want command failure evidence")
	}
	if errors.Is(result.Err, ErrCommandUnavailable) {
		t.Fatalf("error = %v, command exists and should not be marked unavailable", result.Err)
	}
}

func TestExecRunnerMarksMissingExecutableUnavailable(t *testing.T) {
	result := (ExecRunner{}).Run(context.Background(), CommandSpec{
		Name: "repo-salvage-command-that-does-not-exist",
		Dir:  t.TempDir(),
	})

	if !errors.Is(result.Err, ErrCommandUnavailable) {
		t.Fatalf("error = %v, want ErrCommandUnavailable", result.Err)
	}
	if result.ExitCode != -1 {
		t.Fatalf("ExitCode = %d, want -1", result.ExitCode)
	}
}
