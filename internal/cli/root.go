package cli

import (
	"context"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/gitnix/gitnix/internal/app"
	"github.com/gitnix/gitnix/internal/domain/apperr"
)

func NewRootCommand(ctx context.Context, version string, out io.Writer, errOut io.Writer) *cobra.Command {
	runtime := &Runtime{
		Version: version,
		Out:     out,
		ErrOut:  errOut,
	}

	root := &cobra.Command{
		Use:           "gitnix",
		Short:         "Gitnix keeps large Git repositories fast and focused",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			if runtime.Flags.JSON {
				return apperr.New(
					apperr.KindInvalidUsage,
					"interactive dashboard is not available with --json at root",
					"Run gitnix without --json, or run a subcommand such as `gitnix doctor --json`.",
				)
			}
			return runInteractiveDashboard(runtime)
		},
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			repoRoot, err := os.Getwd()
			if err != nil {
				return apperr.Wrap(
					apperr.KindPrecondition,
					"unable to resolve current working directory",
					"Run the command from an accessible directory.",
					err,
				)
			}

			runtime.RepoRoot = repoRoot
			runtime.Container = app.NewContainer(runtime.Flags.Debug, runtime.Flags.Quiet)
			return nil
		},
	}
	root.SetOut(out)
	root.SetErr(errOut)

	flags := root.PersistentFlags()
	flags.BoolVar(&runtime.Flags.JSON, "json", false, "Emit JSON output")
	flags.BoolVar(&runtime.Flags.DryRun, "dry-run", false, "Preview changes without mutating repository state")
	flags.BoolVar(&runtime.Flags.NoColor, "no-color", false, "Disable color output")
	flags.BoolVar(&runtime.Flags.Quiet, "quiet", false, "Suppress non-error logs")
	flags.BoolVar(&runtime.Flags.AllowDirty, "allow-dirty", false, "Allow operations in a dirty working tree")
	flags.BoolVar(&runtime.Flags.Debug, "debug", false, "Enable debug logging")

	root.AddCommand(newInitCommand(ctx, runtime))
	root.AddCommand(newMigrateCommand(ctx, runtime))
	root.AddCommand(newFocusCommand(ctx, runtime))
	root.AddCommand(newDoctorCommand(ctx, runtime))
	root.AddCommand(newBranchesCommand(ctx, runtime))

	return root
}
