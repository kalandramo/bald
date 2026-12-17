//go:build unix

package cobramcp

import (
	"context"
	"os/exec"
	"syscall"
	"time"
)

const processGracePeriod = 500 * time.Millisecond

func runContextCommand(_ context.Context, cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = processGracePeriod + time.Second
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); err != nil {
			return err
		}
		go func(pid int) { time.Sleep(processGracePeriod); _ = syscall.Kill(-pid, syscall.SIGKILL) }(cmd.Process.Pid)
		return nil
	}
	return cmd.Run()
}
