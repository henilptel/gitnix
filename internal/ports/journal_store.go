package ports

import (
	"context"
	"time"
)

// JournalEntry tracks operation state for interruption recovery.
type JournalEntry struct {
	ID       string            `json:"id"`
	Command  string            `json:"command"`
	RepoRoot string            `json:"repo_root"`
	Status   string            `json:"status"`
	Started  time.Time         `json:"started_at"`
	Ended    *time.Time        `json:"ended_at,omitempty"`
	Metadata map[string]string `json:"metadata"`
}

// JournalStore persists operation journals.
type JournalStore interface {
	Create(ctx context.Context, repoRoot string, entry JournalEntry) (JournalEntry, error)
	Complete(ctx context.Context, repoRoot string, id string) (JournalEntry, error)
	Pending(ctx context.Context, repoRoot string) ([]JournalEntry, error)
}
