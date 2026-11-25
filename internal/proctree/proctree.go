// Package proctree starts a child process so that killing it ends its whole process
// tree, not just the direct child. A CLI started through a wrapper (a shell script, a
// .cmd file, node) leaves a grandchild that inherits stdout; killing only the wrapper
// orphans it and keeps the pipe open.
//
// Unix: the child gets its own process group and Kill signals the group.
// Windows: the child is assigned to a Job Object that kills the tree.
// Elsewhere: Kill ends the direct child only.
package proctree

import "os/exec"

// Tree is a started process and whatever is needed to kill its descendants.
type Tree struct {
	cmd *exec.Cmd
	sys sysTree
}

// Start configures cmd for tree killing and starts it.
func Start(cmd *exec.Cmd) (*Tree, error) {
	prepare(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Tree{cmd: cmd, sys: attach(cmd)}, nil
}

// Kill ends the process and its descendants. Killing a tree that already exited is
// not an error.
func (t *Tree) Kill() error {
	return t.sys.kill(t.cmd)
}

// Close releases OS resources held for the tree. Call it once the process was reaped.
func (t *Tree) Close() {
	t.sys.close()
}
