package shareduc

import (
	"context"
	"fmt"
	"time"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/ports"
)

// RunWithTransaction enforces pending check, lock acquisition, journal write, and completion.
func RunWithTransaction(
	ctx context.Context,
	repoRoot string,
	command string,
	locks ports.LockManager,
	journals ports.JournalStore,
	metadata map[string]string,
	mutator func(context.Context) error,
) (string, error) {
	pending, err := journals.Pending(ctx, repoRoot)
	if err != nil {
		return "", err
	}
	if len(pending) > 0 {
		return "", apperr.New(
			apperr.KindInterruptedTxn,
			"pending transaction detected",
			"Resolve pending transactions via doctor before running another mutating command.",
		)
	}

	lockHandle, err := locks.Acquire(ctx, repoRoot)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = lockHandle.Release()
	}()

	entryID := fmt.Sprintf("%s-%d", sanitizeCommand(command), time.Now().UTC().UnixNano())
	entry, err := journals.Create(ctx, repoRoot, ports.JournalEntry{
		ID:       entryID,
		Command:  command,
		RepoRoot: repoRoot,
		Status:   "running",
		Started:  time.Now().UTC(),
		Metadata: copyMetadata(metadata),
	})
	if err != nil {
		return "", err
	}

	if mutateErr := mutator(ctx); mutateErr != nil {
		return "", mutateErr
	}

	if _, completeErr := journals.Complete(ctx, repoRoot, entry.ID); completeErr != nil {
		return "", completeErr
	}

	return entry.ID, nil
}

func sanitizeCommand(input string) string {
	runes := make([]rune, 0, len(input))
	for _, char := range input {
		switch {
		case char >= 'a' && char <= 'z':
			runes = append(runes, char)
		case char >= 'A' && char <= 'Z':
			runes = append(runes, char+('a'-'A'))
		case char >= '0' && char <= '9':
			runes = append(runes, char)
		default:
			runes = append(runes, '-')
		}
	}
	return string(runes)
}

func copyMetadata(input map[string]string) map[string]string {
	if input == nil {
		return map[string]string{}
	}

	copied := make(map[string]string, len(input))
	for key, value := range input {
		copied[key] = value
	}
	return copied
}
