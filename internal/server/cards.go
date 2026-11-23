package server

import (
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// imageURLPrefix is where handleCardImage is mounted.
const imageURLPrefix = "/cards/img/"

// handleCards lists the card catalog, sorted by id. A printing's art is optional:
// `image` is a ready URL and is omitted when the printing has none.
func (s *Server) handleCards(w http.ResponseWriter, r *http.Request) {
	type printing struct {
		Style string `json:"style"`
		Image string `json:"image,omitempty"`
	}
	type item struct {
		ID           string        `json:"id"`
		Name         string        `json:"name"`
		ATK          int           `json:"atk"`
		DEF          int           `json:"def"`
		Series       *cards.Series `json:"series,omitempty"` // nil for a token
		No           int           `json:"no,omitempty"`
		Rarity       string        `json:"rarity,omitempty"`
		Token        bool          `json:"token,omitempty"`
		Printings    []printing    `json:"printings"`
		Text         string        `json:"text,omitempty"`          // effect text; omitted when the card has none
		Trigger      string        `json:"trigger,omitempty"`       // effect keyword id; omitted when the card has no effect
		Cost         engine.Cost   `json:"cost,omitzero"`           // summon price; omitted when free
		SelfDestruct []string      `json:"self_destruct,omitempty"` // self-destruct condition ids; omitted when none
		Taunt        bool          `json:"taunt,omitempty"`         // only legal attack target while on the field; omitted when false
		Script       string        `json:"script,omitempty"`        // effect script file name; omitted when the card has none
		ArtRecord    bool          `json:"art_record,omitempty"`    // true when ArtDir holds <id>.md
	}
	toPrintings := func(in []cards.Printing) []printing {
		out := []printing{}
		for _, p := range in {
			pr := printing{Style: p.Style}
			if p.Image != "" {
				pr.Image = imageURLPrefix + url.PathEscape(p.Image)
			}
			out = append(out, pr)
		}
		return out
	}
	// One os.Root per request: a symlink in ArtDir cannot point the check outside it.
	hasArtRecord := func(string) bool { return false }
	if s.cfg.ArtDir != "" {
		if root, err := os.OpenRoot(s.cfg.ArtDir); err == nil {
			defer root.Close()
			hasArtRecord = func(id string) bool {
				st, err := root.Stat(id + ".md")
				return err == nil && st.Mode().IsRegular()
			}
		}
	}
	out := make([]item, 0, len(s.pool)+len(s.cfg.Tokens))
	for id, c := range s.pool {
		m := s.cfg.Meta[id]
		series := m.Series
		script := ""
		if m.Effect != nil {
			script = m.Effect.Script
		}
		out = append(out, item{ID: id, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Series: &series, No: m.No, Rarity: m.Rarity, Printings: toPrintings(m.Printings), Text: c.Text, Trigger: c.Trigger, Cost: c.Cost, SelfDestruct: c.SelfDestruct, Taunt: c.Taunt, Script: script, ArtRecord: hasArtRecord(id)})
	}
	for id, t := range s.cfg.Tokens {
		out = append(out, item{ID: id, Name: t.Name, ATK: t.ATK, DEF: t.DEF, Token: true, Printings: toPrintings(t.Printings), ArtRecord: hasArtRecord(id)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

// handleCardImage serves one file from ImagesDir. The name is validated as a
// bare file name, and the file is opened through os.Root, which refuses any
// path (including symlinks) that would leave the directory.
func (s *Server) handleCardImage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if s.cfg.ImagesDir == "" || !cards.ValidImageName(name) {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(s.cfg.ImagesDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, st.ModTime(), f)
}
