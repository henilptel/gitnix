package cli

import (
	"context"

	"github.com/spf13/cobra"

	migrateuc "github.com/gitnix/gitnix/internal/usecase/migrate"
)

func newMigrateCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	var narrowFetch bool

	command := &cobra.Command{
		Use:   "migrate",
		Short: "Migrate an existing full clone to gitnix settings",
		RunE: func(_ *cobra.Command, _ []string) error {
			service := migrateuc.NewService(
				runtime.Container.GitRunner,
				runtime.Container.LockManager,
				runtime.Container.JournalStore,
			)
			request := migrateuc.Request{EnableNarrowFetch: narrowFetch}

			return runWithEnvelope(ctx, runtime, "gitnix migrate", func(runCtx context.Context) (map[string]any, error) {
				return service.Execute(runCtx, runtime.RepoRoot, runtime.Flags, request)
			})
		},
	}

	command.Flags().BoolVar(&narrowFetch, "narrow-fetch", true, "Enable narrow branch fetch behavior")
	return command
}
