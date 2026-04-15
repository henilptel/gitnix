package branchesuc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
)

type fakeGitRunner struct {
	calls [][]string
	err   error
}

type fakeLockHandle struct{}

func (h *fakeLockHandle) Release() error {
	return nil
}

type fakeLockManager struct{}

func (m *fakeLockManager) Acquire(_ context.Context, _ string) (ports.LockHandle, error) {
	return &fakeLockHandle{}, nil
}

func (m *fakeLockManager) IsLocked(_ string) (bool, error) {
	return false, nil
}

type fakeJournalStore struct {
	entries []ports.JournalEntry
}

func (s *fakeJournalStore) Create(_ context.Context, _ string, entry ports.JournalEntry) (ports.JournalEntry, error) {
	s.entries = append(s.entries, entry)
	return entry, nil
}

func (s *fakeJournalStore) Complete(_ context.Context, _ string, id string) (ports.JournalEntry, error) {
	ended := time.Now().UTC()
	for index, entry := range s.entries {
		if entry.ID == id {
			updated := ports.JournalEntry{
				ID:       entry.ID,
				Command:  entry.Command,
				RepoRoot: entry.RepoRoot,
				Status:   "completed",
				Started:  entry.Started,
				Ended:    &ended,
				Metadata: entry.Metadata,
			}
			s.entries[index] = updated
			return updated, nil
		}
	}
	return ports.JournalEntry{}, errors.New("not found")
}

func (s *fakeJournalStore) Pending(_ context.Context, _ string) ([]ports.JournalEntry, error) {
	pending := make([]ports.JournalEntry, 0)
	for _, entry := range s.entries {
		if entry.Status != "completed" {
			pending = append(pending, entry)
		}
	}
	return pending, nil
}

func (f *fakeGitRunner) Run(_ context.Context, _ string, args []string) (ports.GitResult, error) {
	copied := make([]string, len(args))
	copy(copied, args)
	f.calls = append(f.calls, copied)
	if f.err != nil {
		return ports.GitResult{}, f.err
	}
	return ports.GitResult{Stdout: "ok", ExitCode: 0}, nil
}

func TestFetchDryRunDoesNotCallGit(t *testing.T) {
	runner := &fakeGitRunner{}
	service := NewService(runner, &fakeLockManager{}, &fakeJournalStore{})

	data, err := service.Fetch(context.Background(), "/repo", options.Global{DryRun: true}, FetchRequest{Branch: "feature"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("expected no git calls during dry-run, got %d", len(runner.calls))
	}
	if changed, ok := data["changed"].(bool); !ok || changed {
		t.Fatalf("expected changed=false, got %#v", data["changed"])
	}
}

func TestFetchRequiresBranch(t *testing.T) {
	runner := &fakeGitRunner{}
	service := NewService(runner, &fakeLockManager{}, &fakeJournalStore{})
	_, err := service.Fetch(context.Background(), "/repo", options.Global{}, FetchRequest{})
	if err == nil {
		t.Fatal("expected error when branch is missing")
	}
}

func TestFetchCallsGit(t *testing.T) {
	runner := &fakeGitRunner{}
	service := NewService(runner, &fakeLockManager{}, &fakeJournalStore{})

	_, err := service.Fetch(context.Background(), "/repo", options.Global{}, FetchRequest{Branch: "feature"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("expected 1 git call, got %d", len(runner.calls))
	}
	if runner.calls[0][0] != "fetch" {
		t.Fatalf("expected first git call to be fetch, got %v", runner.calls[0])
	}
}

func TestFetchPropagatesGitErrors(t *testing.T) {
	runner := &fakeGitRunner{err: errors.New("git failed")}
	service := NewService(runner, &fakeLockManager{}, &fakeJournalStore{})
	_, err := service.Fetch(context.Background(), "/repo", options.Global{}, FetchRequest{Branch: "feature"})
	if err == nil {
		t.Fatal("expected git error")
	}
}
