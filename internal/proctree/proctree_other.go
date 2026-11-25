//go:build !unix && !windows

package proctree

import (
	"errors"
	"os"
	"os/exec"
)

type sysTree struct{}

func prepare(*exec.Cmd) {}

func attach(*exec.Cmd) sysTree { return sysTree{} }

func (sysTree) kill(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

func (sysTree) close() {}
