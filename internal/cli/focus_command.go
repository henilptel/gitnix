package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	focusuc "github.com/gitnix/gitnix/internal/usecase/focus"
)

func newFocusCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	var rawPaths string
	var depScope string
	var verifyOnly bool

	command := &cobra.Command{
		Use:   "focus",
		Short: "Set sparse focus paths",
		RunE: func(_ *cobra.Command, _ []string) error {
			service := focusuc.NewService()
			request := focusuc.Request{
				Paths:  splitPaths(rawPaths),
				Scope:  depScope,
				Verify: verifyOnly,
			}

			return runWithEnvelope(ctx, runtime, "gitnix focus", func(runCtx context.Context) (map[string]any, error) {
				return service.Execute(runCtx, runtime.RepoRoot, runtime.Flags, request)
			})
		},
	}

	flags := command.Flags()
	flags.StringVar(&rawPaths, "paths", "", "Comma-separated paths to include in sparse focus")
	flags.StringVar(&depScope, "dep-scope", "build", "Dependency expansion scope: runtime|build")
	flags.BoolVar(&verifyOnly, "verify", false, "Validate dependency expansion without mutation")
	return command
}

func splitPaths(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	return strings.Split(raw, ",")
}
