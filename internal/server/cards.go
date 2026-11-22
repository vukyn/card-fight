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
		ID        string       `json:"id"`
		Name      string       `json:"name"`
		ATK       int          `json:"atk"`
		DEF       int          `json:"def"`
		Series    cards.Series `json:"series"`
		No        int          `json:"no"`
		Rarity    string       `json:"rarity"`
		Printings []printing   `json:"printings"`
		Text      string       `json:"text,omitempty"` // effect text; omitted when the card has none
	}
	out := make([]item, 0, len(s.pool))
	for id, c := range s.pool {
		m := s.cfg.Meta[id]
		it := item{ID: id, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Series: m.Series, No: m.No, Rarity: m.Rarity, Printings: []printing{}, Text: c.Text}
		for _, p := range m.Printings {
			pr := printing{Style: p.Style}
			if p.Image != "" {
				pr.Image = imageURLPrefix + url.PathEscape(p.Image)
			}
			it.Printings = append(it.Printings, pr)
		}
		out = append(out, it)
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
