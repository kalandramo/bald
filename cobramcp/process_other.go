//go:build !unix

package cobramcp

import (
	"context"
	"os/exec"
)

// Non-Unix platforms retain Go's direct-child cancellation behavior.
func runContextCommand(_ context.Context, cmd *exec.Cmd) error {
	return cmd.Run()
}
