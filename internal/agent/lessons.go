package agent

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// FileLessons stores the agent's lessons in <Dir>/lessons.md and implements
// mcpserver.Lessons. Each Write first keeps the previous text in
// <Dir>/lessons.history/<matchID>.md.
type FileLessons struct{ Dir string }

// Read returns the current lessons; a missing file is empty, not an error.
func (f FileLessons) Read() (string, error) {
	b, err := os.ReadFile(filepath.Join(f.Dir, "lessons.md"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(b), err
}

func (f FileLessons) Write(matchID, text string) error {
	if err := os.MkdirAll(f.Dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(f.Dir, "lessons.md")
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		hist := filepath.Join(f.Dir, "lessons.history")
		if err := os.MkdirAll(hist, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(hist, matchID+".md"), old, 0o644); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
