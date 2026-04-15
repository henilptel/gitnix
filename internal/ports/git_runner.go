package ports

import "context"

// GitResult captures process outputs from git command execution.
type GitResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// GitRunner executes native git commands.
type GitRunner interface {
	Run(ctx context.Context, repoRoot string, args []string) (GitResult, error)
}
