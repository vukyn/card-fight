//go:build unix

package proctree

import (
	"bufio"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A grandchild that inherits stdout keeps the pipe open after its parent is killed.
// Kill must end the whole tree, and Wait must not hang on that pipe.
func TestKillEndsGrandchild(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 60 & echo $!; wait")
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	tree, err := Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	grandchild, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatalf("grandchild pid %q: %v", line, err)
	}
	t.Cleanup(func() { syscall.Kill(grandchild, syscall.SIGKILL) }) // never leak it on failure

	if err := tree.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
	waited := make(chan struct{})
	go func() { cmd.Wait(); close(waited) }()
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("Wait did not return after Kill")
	}
	tree.Close()

	deadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(grandchild, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("grandchild %d still alive after Kill (signal 0: %v)", grandchild, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Kill after the process already exited is not an error.
func TestKillAfterExit(t *testing.T) {
	cmd := exec.Command("true")
	tree, err := Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Wait()
	if err := tree.Kill(); err != nil {
		t.Fatalf("Kill after exit: %v", err)
	}
	tree.Close()
}
