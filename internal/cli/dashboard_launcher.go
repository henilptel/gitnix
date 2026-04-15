package cli

import "github.com/gitnix/gitnix/internal/ui/tui"

var runInteractiveDashboard = func(runtime *Runtime) error {
	return tui.RunDashboard(tui.DashboardDeps{
		Version:      runtime.Version,
		RepoRoot:     runtime.RepoRoot,
		Flags:        runtime.Flags,
		GitRunner:    runtime.Container.GitRunner,
		LockManager:  runtime.Container.LockManager,
		JournalStore: runtime.Container.JournalStore,
	})
}
