package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// name_en is for the UI only: nothing the agent, MCP, match or chat code does may read it.
func TestNameENStaysOutOfAgent(t *testing.T) {
	for _, pkg := range []string{"agent", "mcpserver", "match", "chat"} {
		files, err := filepath.Glob(filepath.Join("..", pkg, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no files (%v)", pkg, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "NameEN") {
				t.Errorf("%s mentions NameEN", f)
			}
		}
	}
}
