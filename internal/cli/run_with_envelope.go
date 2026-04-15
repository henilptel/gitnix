package cli

import (
	"context"
	"time"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/domain/contract"
)

func runWithEnvelope(
	ctx context.Context,
	runtime *Runtime,
	commandName string,
	executor func(context.Context) (map[string]any, error),
) error {
	startedAt := time.Now()
	data, err := executor(ctx)
	duration := time.Since(startedAt)

	if err != nil {
		normalized := apperr.Normalize(err)
		envelope := contract.Failure(commandName, runtime.Version, runtime.RepoRoot, duration, contract.ErrorDetail{
			Code:    string(normalized.Kind),
			Message: normalized.Message,
			Hint:    normalized.Hint,
		})
		if writeErr := writeEnvelope(runtime.Out, runtime.Flags.JSON, envelope); writeErr != nil {
			return apperr.Wrap(
				apperr.KindInternal,
				"failed to write command output",
				"Verify output stream is writable.",
				writeErr,
			)
		}
		return &ExitError{Code: apperr.ExitCode(normalized)}
	}

	envelope := contract.Success(commandName, runtime.Version, runtime.RepoRoot, duration, data)
	if writeErr := writeEnvelope(runtime.Out, runtime.Flags.JSON, envelope); writeErr != nil {
		return apperr.Wrap(
			apperr.KindInternal,
			"failed to write command output",
			"Verify output stream is writable.",
			writeErr,
		)
	}

	return nil
}
