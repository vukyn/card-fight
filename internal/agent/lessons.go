package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// FileLessons stores the agent's lessons in <Dir>/lessons.md and implements
// mcpserver.Lessons. The first Write of a match keeps the previous text in
// <Dir>/lessons.history/<matchID>.md; later Writes of the same match leave that
// pre-match backup alone.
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
	if matchID == "" || matchID == "." || matchID == ".." || filepath.Base(matchID) != matchID || strings.ContainsAny(matchID, `/\`) {
		return fmt.Errorf("invalid match id %q", matchID)
	}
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
		// O_EXCL: only the first Write of a match backs up (the pre-match text).
		bf, err := os.OpenFile(filepath.Join(hist, matchID+".md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		switch {
		case err == nil:
			_, werr := bf.Write(old)
			if cerr := bf.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				return werr
			}
		case !errors.Is(err, fs.ErrExist):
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
