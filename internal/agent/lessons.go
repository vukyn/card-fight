package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ScopedLessons stores the agent's lessons split by scope (AGT-019) in
// <Dir>/lessons/<scope>.md, scope = "general", "as-<deck>" or "vs-<faction>"
// (match.LessonScopes.Files), and implements mcpserver.Lessons. The first Write of a
// match per scope keeps the previous text in <Dir>/lessons.history/<matchID>-<scope>.md;
// later Writes of the same match and scope leave that pre-match backup alone.
type ScopedLessons struct{ Dir string }

var validScope = regexp.MustCompile(`^(general|as-[a-z0-9_]{1,40}|vs-[a-z0-9_]{1,40})$`)

func (f ScopedLessons) path(scope string) (string, error) {
	if !validScope.MatchString(scope) {
		return "", fmt.Errorf("invalid lessons scope %q", scope)
	}
	return filepath.Join(f.Dir, "lessons", scope+".md"), nil
}

// Read returns the lessons of one scope; a missing file is empty, not an error.
func (f ScopedLessons) Read(scope string) (string, error) {
	path, err := f.path(scope)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(b), err
}

// Write replaces the lessons of one scope atomically (temp file + rename).
func (f ScopedLessons) Write(matchID, scope, text string) error {
	if matchID == "" || matchID == "." || matchID == ".." || filepath.Base(matchID) != matchID || strings.ContainsAny(matchID, `/\`) {
		return fmt.Errorf("invalid match id %q", matchID)
	}
	path, err := f.path(scope)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		hist := filepath.Join(f.Dir, "lessons.history")
		if err := os.MkdirAll(hist, 0o750); err != nil {
			return err
		}
		// O_EXCL: only the first Write of a match backs up (the pre-match text).
		bf, err := os.OpenFile(filepath.Join(hist, matchID+"-"+scope+".md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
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
	if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
