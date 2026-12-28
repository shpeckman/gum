//go:build !windows

package chat

import (
	"os/exec"
	"syscall"
)

// isolate runs the command in its own session, so that it cannot take over the
// terminal and is stopped together with the processes it starts.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// terminate asks the command and the processes it started to stop.
func terminate(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) //nolint:wrapcheck
}

// kill stops what is left of the command and the processes it started.
func kill(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
