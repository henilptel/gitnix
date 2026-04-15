package doctoruc

import (
	"context"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/infra/gitmeta"
	"github.com/gitnix/gitnix/internal/ports"
)

// Request contains inputs for doctor usecase execution.
type Request struct {
	Fix bool
}

// Service orchestrates repository and runtime diagnostics.
type Service struct {
	git      ports.GitRunner
	locks    ports.LockManager
	journals ports.JournalStore
}

func NewService(git ports.GitRunner, locks ports.LockManager, journals ports.JournalStore) *Service {
	return &Service{git: git, locks: locks, journals: journals}
}

func (s *Service) Execute(ctx context.Context, repoRoot string, _ options.Global, request Request) (map[string]any, error) {
	checks := make([]map[string]string, 0)

	versionResult, err := s.git.Run(ctx, "", []string{"--version"})
	if err != nil {
		return nil, err
	}
	checks = append(checks, map[string]string{
		"name":   "git-version",
		"status": "ok",
		"detail": versionResult.Stdout,
	})

	isRepo := false
	if _, gitDirErr := gitmeta.ResolveGitCommonDir(repoRoot); gitDirErr == nil {
		isRepo = true
	} else {
		normalized := apperr.Normalize(gitDirErr)
		if normalized.Kind != apperr.KindPrecondition || normalized.Message != "not a git repository" {
			checks = append(checks, map[string]string{
				"name":   "repository",
				"status": "warn",
				"detail": "repository metadata lookup failed",
			})
		}
	}

	if isRepo {
		checks = append(checks, map[string]string{
			"name":   "repository",
			"status": "ok",
			"detail": "inside git repository",
		})
	} else {
		checks = append(checks, map[string]string{
			"name":   "repository",
			"status": "warn",
			"detail": "not inside a git repository",
		})
	}

	locked := false
	pendingCount := 0
	if isRepo {
		lockState, lockErr := s.locks.IsLocked(repoRoot)
		if lockErr != nil {
			checks = append(checks, map[string]string{
				"name":   "repo-lock",
				"status": "warn",
				"detail": "lock state unavailable",
			})
		} else {
			locked = lockState
			status := "ok"
			detail := "no active lock"
			if locked {
				status = "warn"
				detail = "lock is active"
			}
			checks = append(checks, map[string]string{
				"name":   "repo-lock",
				"status": status,
				"detail": detail,
			})
		}

		pending, pendingErr := s.journals.Pending(ctx, repoRoot)
		if pendingErr != nil {
			checks = append(checks, map[string]string{
				"name":   "transaction-journals",
				"status": "warn",
				"detail": "unable to inspect journals",
			})
		} else {
			pendingCount = len(pending)
			status := "ok"
			detail := "no pending transactions"
			if pendingCount > 0 {
				status = "warn"
				detail = "pending transactions detected"
			}
			checks = append(checks, map[string]string{
				"name":   "transaction-journals",
				"status": status,
				"detail": detail,
			})
		}
	}

	fixes := []string{}
	if request.Fix {
		if pendingCount > 0 {
			fixes = append(fixes, "manual review required for pending journals")
		}
		if locked {
			fixes = append(fixes, "confirm no active process before removing stale lock")
		}
	}

	return map[string]any{
		"checks":          checks,
		"summary":         summarize(checks),
		"fixes_available": fixes,
	}, nil
}

func summarize(checks []map[string]string) map[string]int {
	summary := map[string]int{
		"ok":   0,
		"warn": 0,
	}

	for _, check := range checks {
		status := check["status"]
		summary[status]++
	}

	return summary
}
