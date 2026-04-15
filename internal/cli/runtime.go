package cli

import (
	"io"

	"github.com/gitnix/gitnix/internal/app"
	"github.com/gitnix/gitnix/internal/domain/options"
)

// Runtime holds process-scoped command dependencies and options.
type Runtime struct {
	Version   string
	RepoRoot  string
	Out       io.Writer
	ErrOut    io.Writer
	Flags     options.Global
	Container *app.Container
}
