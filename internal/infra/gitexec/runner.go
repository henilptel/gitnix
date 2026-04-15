package gitexec

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/ports"
)

// Runner executes the native git binary.
type Runner struct{}

func NewRunner() *Runner {
	return &Runner{}
}

func (r *Runner) Run(ctx context.Context, repoRoot string, args []string) (ports.GitResult, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if repoRoot != "" {
		cmd.Dir = repoRoot
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result := ports.GitResult{
		Stdout:   strings.TrimSpace(stdout.String()),
		Stderr:   strings.TrimSpace(stderr.String()),
		ExitCode: 0,
	}

	if err == nil {
		return result, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, apperr.Wrap(
			apperr.KindGitFailure,
			"git command failed",
			"Inspect stderr output or run with --debug.",
			err,
		)
	}

	result.ExitCode = -1
	return result, apperr.Wrap(
		apperr.KindGitFailure,
		"unable to execute git command",
		"Verify git is installed and available in PATH.",
		err,
	)
}
