package journal

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gitnix/gitnix/internal/ports"
)

func TestFileStoreCreatePendingCompleteFlow(t *testing.T) {
	repoRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	store := NewFileStore()
	entry, err := store.Create(context.Background(), repoRoot, ports.JournalEntry{
		ID:       "txn-1",
		Command:  "gitnix migrate",
		RepoRoot: repoRoot,
		Started:  time.Now().UTC(),
		Metadata: map[string]string{"mode": "test"},
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if entry.Status != "running" {
		t.Fatalf("expected running status, got %s", entry.Status)
	}

	pending, err := store.Pending(context.Background(), repoRoot)
	if err != nil {
		t.Fatalf("pending failed: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending journal, got %d", len(pending))
	}

	completed, err := store.Complete(context.Background(), repoRoot, entry.ID)
	if err != nil {
		t.Fatalf("complete failed: %v", err)
	}
	if completed.Status != "completed" {
		t.Fatalf("expected completed status, got %s", completed.Status)
	}

	pendingAfter, err := store.Pending(context.Background(), repoRoot)
	if err != nil {
		t.Fatalf("pending-after failed: %v", err)
	}
	if len(pendingAfter) != 0 {
		t.Fatalf("expected no pending journals after completion, got %d", len(pendingAfter))
	}
}
