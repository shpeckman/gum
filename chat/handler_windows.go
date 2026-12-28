package chat

import (
	"context"
	"os/exec"
	"strconv"
	"syscall"
)

// isolate runs the command in its own process group, so that ctrl+c does not
// reach it.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

// terminate stops the command and the processes it started.
func terminate(cmd *exec.Cmd) error {
	pid := strconv.Itoa(cmd.Process.Pid)
	if exec.CommandContext(context.Background(), "taskkill", "/T", "/F", "/PID", pid).Run() == nil { //nolint:gosec
		return nil
	}
	return cmd.Process.Kill() //nolint:wrapcheck
}

// kill has nothing left to do, as terminate is not a request on Windows.
func kill(*exec.Cmd) {}
