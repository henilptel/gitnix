package app

import (
	"github.com/rs/zerolog"

	"github.com/gitnix/gitnix/internal/infra/gitexec"
	"github.com/gitnix/gitnix/internal/infra/journal"
	"github.com/gitnix/gitnix/internal/infra/locking"
	"github.com/gitnix/gitnix/internal/infra/logging"
	"github.com/gitnix/gitnix/internal/ports"
)

// Container holds runtime dependencies and infrastructure adapters.
type Container struct {
	Logger       zerolog.Logger
	GitRunner    ports.GitRunner
	LockManager  ports.LockManager
	JournalStore ports.JournalStore
}

func NewContainer(debug bool, quiet bool) *Container {
	logger := logging.New(debug, quiet)
	return &Container{
		Logger:       logger,
		GitRunner:    gitexec.NewRunner(),
		LockManager:  locking.NewFileLockManager(),
		JournalStore: journal.NewFileStore(),
	}
}
