package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
)

// Execute runs the command tree and returns process exit code.
func Execute(ctx context.Context, version string, args []string, out io.Writer, errOut io.Writer) int {
	root := NewRootCommand(ctx, version, out, errOut)
	root.SetArgs(args)

	err := root.Execute()
	if err == nil {
		return 0
	}

	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		return exitErr.Code
	}

	_, _ = fmt.Fprintln(errOut, err)
	return 1
}
