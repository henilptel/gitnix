package inituc

import (
	"context"
	"testing"

	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
)

type fakeInitGitRunner struct {
	calls [][]string
}

func (f *fakeInitGitRunner) Run(_ context.Context, _ string, args []string) (ports.GitResult, error) {
	copied := make([]string, len(args))
	copy(copied, args)
	f.calls = append(f.calls, copied)
	if len(args) > 0 && args[0] == "--version" {
		return ports.GitResult{Stdout: "git version 2.46.0", ExitCode: 0}, nil
	}
	return ports.GitResult{Stdout: "ok", ExitCode: 0}, nil
}

func TestInitDryRunDoesNotExecuteGit(t *testing.T) {
	runner := &fakeInitGitRunner{}
	service := NewService(runner)

	data, err := service.Execute(context.Background(), "", options.Global{DryRun: true}, Request{
		RepoURL:      "https://github.com/example/huge-repo.git",
		Branch:       "main",
		SingleBranch: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("expected no git calls in dry-run, got %d", len(runner.calls))
	}
	if changed, ok := data["changed"].(bool); !ok || changed {
		t.Fatalf("expected changed=false, got %#v", data["changed"])
	}
}

func TestInitExecutesCloneAndSparseFlow(t *testing.T) {
	runner := &fakeInitGitRunner{}
	service := NewService(runner)

	_, err := service.Execute(context.Background(), "", options.Global{}, Request{
		RepoURL:      "https://github.com/example/huge-repo.git",
		Branch:       "mobile-app/main",
		SingleBranch: true,
		Directory:    "huge-repo-lean",
		SparsePaths:  []string{"packages/mobile-app", "packages/nexus-dashboard", "packages/sdk"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(runner.calls) != 5 {
		t.Fatalf("expected 5 git calls, got %d", len(runner.calls))
	}

	clone := runner.calls[0]
	if len(clone) < 2 || clone[0] != "clone" {
		t.Fatalf("expected first call to be clone, got %v", clone)
	}

	sparseInit := runner.calls[1]
	if len(sparseInit) < 5 || sparseInit[2] != "sparse-checkout" || sparseInit[3] != "init" {
		t.Fatalf("expected sparse init call, got %v", sparseInit)
	}

	sparseSet := runner.calls[2]
	if len(sparseSet) < 6 || sparseSet[2] != "sparse-checkout" || sparseSet[3] != "set" {
		t.Fatalf("expected sparse set call, got %v", sparseSet)
	}

	checkout := runner.calls[3]
	if len(checkout) < 4 || checkout[2] != "checkout" {
		t.Fatalf("expected checkout call, got %v", checkout)
	}

	version := runner.calls[4]
	if len(version) < 1 || version[0] != "--version" {
		t.Fatalf("expected final call to be --version, got %v", version)
	}
}
