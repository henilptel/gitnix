package migrateuc

import (
	"context"

	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
	shareduc "github.com/gitnix/gitnix/internal/usecase/shared"
)

// Request contains inputs for migrate usecase execution.
type Request struct {
	EnableNarrowFetch bool
}

// Service orchestrates migration from full clone defaults to gitnix defaults.
type Service struct {
	git      ports.GitRunner
	locks    ports.LockManager
	journals ports.JournalStore
}

func NewService(git ports.GitRunner, locks ports.LockManager, journals ports.JournalStore) *Service {
	return &Service{git: git, locks: locks, journals: journals}
}

func (s *Service) Execute(ctx context.Context, repoRoot string, flags options.Global, request Request) (map[string]any, error) {
	data := map[string]any{
		"previous_fetch_mode": "wildcard",
		"new_fetch_mode":      "narrow",
		"sparse_enabled":      false,
		"rollback_available":  true,
	}

	if flags.DryRun {
		data["changed"] = false
		data["transaction_id"] = ""
		data["migration_applied"] = false
		return data, nil
	}

	entryID, err := shareduc.RunWithTransaction(
		ctx,
		repoRoot,
		"gitnix migrate",
		s.locks,
		s.journals,
		map[string]string{
			"narrow_fetch_requested": boolString(request.EnableNarrowFetch),
		},
		func(runCtx context.Context) error {
			_, runErr := s.git.Run(runCtx, repoRoot, []string{"rev-parse", "--is-inside-work-tree"})
			return runErr
		},
	)
	if err != nil {
		return nil, err
	}

	data["changed"] = false
	data["migration_applied"] = false
	data["transaction_id"] = entryID
	data["status"] = "scaffold"
	return data, nil
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
