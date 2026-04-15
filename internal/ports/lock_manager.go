package ports

import "context"

// LockHandle represents an acquired lock that must be released.
type LockHandle interface {
	Release() error
}

// LockManager coordinates cross-process repository mutation locks.
type LockManager interface {
	Acquire(ctx context.Context, repoRoot string) (LockHandle, error)
	IsLocked(repoRoot string) (bool, error)
}
