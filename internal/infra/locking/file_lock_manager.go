package locking

import (
	"context"
	"path/filepath"

	"github.com/gofrs/flock"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/infra/gitmeta"
	"github.com/gitnix/gitnix/internal/ports"
)

type fileHandle struct {
	lock *flock.Flock
}

func (h *fileHandle) Release() error {
	return h.lock.Unlock()
}

// FileLockManager provides repository-wide lock coordination.
type FileLockManager struct{}

func NewFileLockManager() *FileLockManager {
	return &FileLockManager{}
}

func (m *FileLockManager) Acquire(_ context.Context, repoRoot string) (ports.LockHandle, error) {
	gitDir, err := gitmeta.ResolveGitCommonDir(repoRoot)
	if err != nil {
		return nil, err
	}

	lock := flock.New(filepath.Join(gitDir, "gitnix.lock"))
	locked, err := lock.TryLock()
	if err != nil {
		return nil, apperr.Wrap(
			apperr.KindPrecondition,
			"unable to acquire repository lock",
			"Check file permissions for .git directory.",
			err,
		)
	}

	if !locked {
		return nil, apperr.New(
			apperr.KindInterruptedTxn,
			"another gitnix operation is running",
			"Wait for the active operation to finish or recover stale locks.",
		)
	}

	return &fileHandle{lock: lock}, nil
}

func (m *FileLockManager) IsLocked(repoRoot string) (bool, error) {
	gitDir, err := gitmeta.ResolveGitCommonDir(repoRoot)
	if err != nil {
		normalized := apperr.Normalize(err)
		if normalized.Kind == apperr.KindPrecondition && normalized.Message == "not a git repository" {
			return false, nil
		}
		return false, err
	}

	lock := flock.New(filepath.Join(gitDir, "gitnix.lock"))
	locked, err := lock.TryLock()
	if err != nil {
		return false, apperr.Wrap(
			apperr.KindPrecondition,
			"failed to probe repository lock",
			"Verify repository path and permissions.",
			err,
		)
	}

	if locked {
		_ = lock.Unlock()
		return false, nil
	}

	return true, nil
}
