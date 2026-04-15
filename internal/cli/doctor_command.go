package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/ui/tui"
	doctoruc "github.com/gitnix/gitnix/internal/usecase/doctor"
)

func newDoctorCommand(ctx context.Context, runtime *Runtime) *cobra.Command {
	var fix bool
	var interactive bool

	command := &cobra.Command{
		Use:   "doctor",
		Short: "Run diagnostics and suggest safe remediations",
		RunE: func(_ *cobra.Command, _ []string) error {
			service := doctoruc.NewService(
				runtime.Container.GitRunner,
				runtime.Container.LockManager,
				runtime.Container.JournalStore,
			)
			request := doctoruc.Request{Fix: fix}

			return runWithEnvelope(ctx, runtime, "gitnix doctor", func(runCtx context.Context) (map[string]any, error) {
				data, err := service.Execute(runCtx, runtime.RepoRoot, runtime.Flags, request)
				if err != nil {
					return nil, err
				}

				if interactive && !runtime.Flags.JSON {
					items := parseCheckItems(data["checks"])
					if len(items) > 0 {
						if uiErr := tui.RunChecks(items); uiErr != nil {
							return nil, apperr.Wrap(
								apperr.KindPrecondition,
								"unable to open interactive doctor view",
								"Try running without --interactive.",
								uiErr,
							)
						}
					}
				}

				return data, nil
			})
		},
	}

	command.Flags().BoolVar(&fix, "fix", false, "Attempt safe automated remediations")
	command.Flags().BoolVar(&interactive, "interactive", false, "Open interactive diagnostic view")
	return command
}

func parseCheckItems(raw any) []tui.CheckItem {
	checks, ok := raw.([]map[string]string)
	if !ok {
		return []tui.CheckItem{}
	}

	items := make([]tui.CheckItem, 0, len(checks))
	for _, check := range checks {
		items = append(items, tui.CheckItem{
			Name:   check["name"],
			Status: check["status"],
			Detail: check["detail"],
		})
	}
	return items
}
