package web

import "testing"

// FS must work on a fresh checkout where dist holds only .gitkeep.
func TestFSWithoutBuild(t *testing.T) {
	if FS() == nil {
		t.Fatal("FS() = nil")
	}
}
