package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	inituc "github.com/gitnix/gitnix/internal/usecase/init"
)

func newInitCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	var repoURL string
	var branch string
	var filter string
	var singleBranch bool
	var destination string
	var sparsePaths string

	command := &cobra.Command{
		Use:   "init",
		Short: "Initialize a new lean clone",
		RunE: func(_ *cobra.Command, _ []string) error {
			service := inituc.NewService(runtime.Container.GitRunner)
			request := inituc.Request{
				RepoURL:      repoURL,
				Branch:       branch,
				Filter:       filter,
				SingleBranch: singleBranch,
				Directory:    destination,
				SparsePaths:  splitCSV(sparsePaths),
			}

			return runWithEnvelope(ctx, runtime, "gitnix init", func(runCtx context.Context) (map[string]any, error) {
				return service.Execute(runCtx, runtime.RepoRoot, runtime.Flags, request)
			})
		},
	}

	flags := command.Flags()
	flags.StringVar(&repoURL, "repo", "", "Repository URL to clone")
	flags.StringVar(&branch, "branch", "main", "Default branch to clone")
	flags.StringVar(&filter, "filter", "blob:none", "Partial clone filter")
	flags.BoolVar(&singleBranch, "single-branch", true, "Fetch only selected branch")
	flags.StringVar(&destination, "dir", "", "Destination directory (defaults to repository name)")
	flags.StringVar(&sparsePaths, "paths", "", "Comma-separated sparse paths or files to keep after clone")

	return command
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	return strings.Split(raw, ",")
}
