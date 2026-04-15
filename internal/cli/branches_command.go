package cli

import (
	"context"

	"github.com/spf13/cobra"

	branchesuc "github.com/gitnix/gitnix/internal/usecase/branches"
)

func newBranchesCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	branches := &cobra.Command{
		Use:   "branches",
		Short: "Branch operations",
	}
	branches.AddCommand(newBranchesFetchCommand(ctx, runtime))
	return branches
}

func newBranchesFetchCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	var branch string
	var remote string
	var track bool
	var local string

	command := &cobra.Command{
		Use:   "fetch",
		Short: "Fetch a remote branch on demand",
		RunE: func(_ *cobra.Command, _ []string) error {
			service := branchesuc.NewService(
				runtime.Container.GitRunner,
				runtime.Container.LockManager,
				runtime.Container.JournalStore,
			)
			request := branchesuc.FetchRequest{
				Branch:         branch,
				Remote:         remote,
				CreateTracking: track,
				LocalBranch:    local,
			}

			return runWithEnvelope(ctx, runtime, "gitnix branches fetch", func(runCtx context.Context) (map[string]any, error) {
				return service.Fetch(runCtx, runtime.RepoRoot, runtime.Flags, request)
			})
		},
	}

	flags := command.Flags()
	flags.StringVar(&branch, "branch", "", "Remote branch to fetch")
	flags.StringVar(&remote, "remote", "origin", "Remote name")
	flags.BoolVar(&track, "track", false, "Create local tracking branch after fetch")
	flags.StringVar(&local, "local", "", "Local branch name when --track is enabled")
	return command
}
