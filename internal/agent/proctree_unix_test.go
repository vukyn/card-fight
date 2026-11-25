//go:build unix

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// AGT-004: a grandchild that inherits the CLI's stdout must not keep Stop waiting
// for its 10 s timeout, and must not outlive the agent.
func TestStopKillsGrandchildHoldingStdout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "grandchild.pid")
	t.Setenv("FAKECLAUDE_GRANDCHILD", pidFile)
	t.Setenv("FAKECLAUDE_SLEEP_MS", "20000")
	l, _ := newTestLauncher(t)
	m := newTestMatch(t, "m-tree")
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	waitSession(t, l, m)
	var pid int
	for deadline := time.Now().Add(5 * time.Second); pid == 0; {
		if b, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
		if pid == 0 && time.Now().After(deadline) {
			t.Fatal("fakeclaude never started its grandchild")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) }) // never leak it on failure

	start := time.Now()
	if err := l.Stop(m); err != nil {
		t.Fatalf("Stop: %v (after %v)", err, time.Since(start))
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("Stop took %v; the grandchild kept stdout open", d)
	}
	for deadline := time.Now().Add(3 * time.Second); ; {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("grandchild %d outlived the agent", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
