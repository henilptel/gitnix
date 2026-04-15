package journal

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/infra/gitmeta"
	"github.com/gitnix/gitnix/internal/ports"
)

// FileStore persists journal entries in .git/gitnix/txn.
type FileStore struct{}

func NewFileStore() *FileStore {
	return &FileStore{}
}

func (s *FileStore) Create(_ context.Context, repoRoot string, entry ports.JournalEntry) (ports.JournalEntry, error) {
	dir, err := txnDir(repoRoot)
	if err != nil {
		return ports.JournalEntry{}, err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to create transaction journal directory",
			"Verify write permissions in .git directory.",
			err,
		)
	}

	normalized := normalizeEntry(entry)
	filePath := filepath.Join(dir, normalized.ID+".json")
	payload, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindInternal,
			"unable to serialize transaction journal",
			"This is an implementation error.",
			err,
		)
	}

	if err := writeFileAtomic(filePath, payload, 0o644); err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to write transaction journal",
			"Verify write permissions in .git directory.",
			err,
		)
	}

	return normalized, nil
}

func (s *FileStore) Complete(_ context.Context, repoRoot string, id string) (ports.JournalEntry, error) {
	dir, err := txnDir(repoRoot)
	if err != nil {
		return ports.JournalEntry{}, err
	}

	filePath := filepath.Join(dir, id+".json")
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to read transaction journal",
			"Check whether the journal exists and permissions are correct.",
			err,
		)
	}

	var entry ports.JournalEntry
	if err := json.Unmarshal(content, &entry); err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindInternal,
			"unable to parse transaction journal",
			"Journal file appears corrupted.",
			err,
		)
	}

	ended := time.Now().UTC()
	updated := ports.JournalEntry{
		ID:       entry.ID,
		Command:  entry.Command,
		RepoRoot: entry.RepoRoot,
		Status:   "completed",
		Started:  entry.Started,
		Ended:    &ended,
		Metadata: copyMap(entry.Metadata),
	}

	payload, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindInternal,
			"unable to serialize completed journal",
			"This is an implementation error.",
			err,
		)
	}

	if err := writeFileAtomic(filePath, payload, 0o644); err != nil {
		return ports.JournalEntry{}, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to update transaction journal",
			"Verify write permissions in .git directory.",
			err,
		)
	}

	return updated, nil
}

func (s *FileStore) Pending(_ context.Context, repoRoot string) ([]ports.JournalEntry, error) {
	dir, err := txnDir(repoRoot)
	if err != nil {
		normalized := apperr.Normalize(err)
		if normalized.Kind == apperr.KindPrecondition && normalized.Message == "not a git repository" {
			return []ports.JournalEntry{}, nil
		}
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ports.JournalEntry{}, nil
		}
		return nil, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to list transaction journals",
			"Verify repository permissions.",
			err,
		)
	}

	pending := make([]ports.JournalEntry, 0)
	for _, item := range entries {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ".json") {
			continue
		}

		content, readErr := os.ReadFile(filepath.Join(dir, item.Name()))
		if readErr != nil {
			return nil, apperr.Wrap(
				apperr.KindPrecondition,
				"unable to read transaction journal file",
				"Verify repository permissions.",
				readErr,
			)
		}

		var entry ports.JournalEntry
		if unmarshalErr := json.Unmarshal(content, &entry); unmarshalErr != nil {
			return nil, apperr.Wrap(
				apperr.KindInternal,
				"unable to parse transaction journal file",
				"Journal file appears corrupted.",
				unmarshalErr,
			)
		}

		if entry.Status != "completed" {
			pending = append(pending, entry)
		}
	}

	sort.Slice(pending, func(i int, j int) bool {
		return pending[i].Started.Before(pending[j].Started)
	})

	return pending, nil
}

func writeFileAtomic(path string, payload []byte, mode fs.FileMode) error {
	dir := filepath.Dir(path)
	tempFile, err := os.CreateTemp(dir, "*.tmp-journal")
	if err != nil {
		return err
	}

	tempPath := tempFile.Name()
	cleanup := func() {
		_ = os.Remove(tempPath)
	}

	if _, err := tempFile.Write(payload); err != nil {
		_ = tempFile.Close()
		cleanup()
		return err
	}

	if err := tempFile.Sync(); err != nil {
		_ = tempFile.Close()
		cleanup()
		return err
	}

	if err := tempFile.Close(); err != nil {
		cleanup()
		return err
	}

	if err := os.Chmod(tempPath, mode); err != nil {
		cleanup()
		return err
	}

	if err := os.Rename(tempPath, path); err != nil {
		cleanup()
		return err
	}

	return nil
}

func normalizeEntry(entry ports.JournalEntry) ports.JournalEntry {
	started := entry.Started
	if started.IsZero() {
		started = time.Now().UTC()
	}

	status := entry.Status
	if status == "" {
		status = "running"
	}

	return ports.JournalEntry{
		ID:       entry.ID,
		Command:  entry.Command,
		RepoRoot: entry.RepoRoot,
		Status:   status,
		Started:  started,
		Ended:    entry.Ended,
		Metadata: copyMap(entry.Metadata),
	}
}

func copyMap(input map[string]string) map[string]string {
	if input == nil {
		return map[string]string{}
	}

	cloned := make(map[string]string, len(input))
	for key, value := range input {
		cloned[key] = value
	}
	return cloned
}

func txnDir(repoRoot string) (string, error) {
	gitDir, err := gitmeta.ResolveGitCommonDir(repoRoot)
	if err != nil {
		return "", err
	}

	return filepath.Join(gitDir, "gitnix", "txn"), nil
}
