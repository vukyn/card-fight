//go:build unix

package proctree

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

type sysTree struct{}

func prepare(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true // the child leads a new group: pgid == its pid
}

func attach(*exec.Cmd) sysTree { return sysTree{} }

func (sysTree) kill(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err == nil || errors.Is(err, syscall.ESRCH) {
		return nil
	}
	// The group could not be signalled: at least end the direct child.
	if kerr := cmd.Process.Kill(); kerr != nil && !errors.Is(kerr, os.ErrProcessDone) {
		return errors.Join(err, kerr)
	}
	return nil
}

func (sysTree) close() {}
