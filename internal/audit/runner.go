package audit

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, spec CommandSpec) CommandResult {
	if spec.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, spec.Timeout)
		defer cancel()
	}

	startedAt := time.Now()
	command := exec.CommandContext(ctx, spec.Name, spec.Args...)
	command.Dir = spec.Dir
	output, err := command.CombinedOutput()
	result := CommandResult{
		ExitCode: 0,
		Duration: time.Since(startedAt),
		Output:   string(output),
		Err:      err,
	}
	if err == nil {
		return result
	}

	result.ExitCode = -1
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		result.ExitCode = exitError.ExitCode()
		return result
	}
	var commandError *exec.Error
	if errors.As(err, &commandError) || errors.Is(err, exec.ErrNotFound) {
		result.Err = errors.Join(ErrCommandUnavailable, err)
	}
	return result
}
