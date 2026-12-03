package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/vukyn/card-fight/internal/match"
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

// LessonFile is one lessons file and its word count (match.LessonFile).
type LessonFile = match.LessonFile

// gamesFile is the game log's stem (AGT-020): readable like a scope, written only by AppendGame.
const gamesFile = match.GamesFile

// Read returns the lessons of one scope, or the game log ("games"); a missing file is empty, not
// an error.
func (f ScopedLessons) Read(scope string) (string, error) {
	path := filepath.Join(f.Dir, "lessons", gamesFile+".md")
	if scope != gamesFile {
		var err error
		if path, err = f.path(scope); err != nil {
			return "", err
		}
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

// Files lists the lesson files that exist (AGT-020): general, then as-* and vs-* by name, then the
// game log, each with its word count. Any other file in the directory is ignored.
func (f ScopedLessons) Files() ([]LessonFile, error) {
	ents, err := os.ReadDir(filepath.Join(f.Dir, "lessons"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rank := func(stem string) int {
		switch {
		case stem == match.GeneralScope:
			return 0
		case strings.HasPrefix(stem, "as-"):
			return 1
		case strings.HasPrefix(stem, "vs-"):
			return 2
		}
		return 3 // games
	}
	var out []LessonFile
	for _, e := range ents {
		stem, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() || (stem != gamesFile && !validScope.MatchString(stem)) {
			continue
		}
		text, err := f.Read(stem)
		if err != nil {
			return nil, err
		}
		out = append(out, LessonFile{Name: stem, Words: len(strings.Fields(text))})
	}
	slices.SortStableFunc(out, func(a, b LessonFile) int {
		if r := rank(a.Name) - rank(b.Name); r != 0 {
			return r
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

// AppendGame adds one line to the game log (AGT-020), once per match: a line starting with
// "<matchID>:" already there is kept and the call does nothing. The line must be a single line.
func (f ScopedLessons) AppendGame(matchID, line string) error {
	if matchID == "" || matchID == "." || matchID == ".." || filepath.Base(matchID) != matchID || strings.ContainsAny(matchID, `/\`) {
		return fmt.Errorf("invalid match id %q", matchID)
	}
	if strings.ContainsAny(line, "\r\n") {
		return fmt.Errorf("a game log entry must be one line")
	}
	dir := filepath.Join(f.Dir, "lessons")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	old, err := f.Read(gamesFile)
	if err != nil {
		return err
	}
	for _, l := range strings.Split(old, "\n") {
		if strings.HasPrefix(l, matchID+":") {
			return nil
		}
	}
	file, err := os.OpenFile(filepath.Join(dir, gamesFile+".md"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, werr := file.WriteString(line + "\n")
	if cerr := file.Close(); werr == nil {
		werr = cerr
	}
	return werr
}
