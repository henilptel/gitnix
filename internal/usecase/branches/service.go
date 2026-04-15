package branchesuc

import (
	"context"
	"fmt"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
	shareduc "github.com/gitnix/gitnix/internal/usecase/shared"
)

// FetchRequest contains inputs for branch fetch execution.
type FetchRequest struct {
	Branch         string
	Remote         string
	CreateTracking bool
	LocalBranch    string
}

// Service orchestrates branch-related workflows.
type Service struct {
	git      ports.GitRunner
	locks    ports.LockManager
	journals ports.JournalStore
}

func NewService(git ports.GitRunner, locks ports.LockManager, journals ports.JournalStore) *Service {
	return &Service{git: git, locks: locks, journals: journals}
}

func (s *Service) Fetch(ctx context.Context, repoRoot string, flags options.Global, request FetchRequest) (map[string]any, error) {
	if request.Branch == "" {
		return nil, apperr.New(
			apperr.KindInvalidUsage,
			"branch name is required",
			"Pass --branch <name>.",
		)
	}

	remote := request.Remote
	if remote == "" {
		remote = "origin"
	}

	fetchRef := fmt.Sprintf("refs/heads/%s:refs/remotes/%s/%s", request.Branch, remote, request.Branch)
	plannedFetchArgs := []string{"fetch", remote, fetchRef}

	data := map[string]any{
		"remote_branch":    fmt.Sprintf("%s/%s", remote, request.Branch),
		"tracking_created": false,
		"planned_fetch":    plannedFetchArgs,
	}

	if flags.DryRun {
		data["changed"] = false
		return data, nil
	}

	localBranch := request.LocalBranch
	if localBranch == "" {
		localBranch = request.Branch
	}

	entryID, err := shareduc.RunWithTransaction(
		ctx,
		repoRoot,
		"gitnix branches fetch",
		s.locks,
		s.journals,
		map[string]string{
			"branch": request.Branch,
			"remote": remote,
		},
		func(runCtx context.Context) error {
			_, fetchErr := s.git.Run(runCtx, repoRoot, plannedFetchArgs)
			if fetchErr != nil {
				return fetchErr
			}

			if request.CreateTracking {
				_, trackErr := s.git.Run(runCtx, repoRoot, []string{"branch", "--track", localBranch, fmt.Sprintf("%s/%s", remote, request.Branch)})
				if trackErr != nil {
					return trackErr
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if request.CreateTracking {
		data["tracking_created"] = true
		data["local_branch"] = localBranch
	} else {
		data["local_branch"] = ""
	}

	data["changed"] = true
	data["transaction_id"] = entryID
	return data, nil
}
