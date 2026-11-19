package server

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// imageURLPrefix is where handleCardImage is mounted.
const imageURLPrefix = "/cards/img/"

// handleCards lists the card catalog, sorted by id. Card art is optional:
// `image` is a ready URL and is omitted when the card has none.
func (s *Server) handleCards(w http.ResponseWriter, r *http.Request) {
	type item struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		ATK   int    `json:"atk"`
		DEF   int    `json:"def"`
		Image string `json:"image,omitempty"`
	}
	out := make([]item, 0, len(s.pool))
	for id, c := range s.pool {
		it := item{ID: id, Name: c.Name, ATK: c.ATK, DEF: c.DEF}
		if f := s.cfg.Images[id]; f != "" {
			it.Image = imageURLPrefix + f
		}
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

// validImageName accepts a bare file name with an allowed image extension.
func validImageName(name string) bool {
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsRune(name, 0) {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		return len(name) > len(filepath.Ext(name))
	}
	return false
}

// handleCardImage serves one file from ImagesDir. The name is validated as a
// bare file name, and the file is opened through os.Root, which refuses any
// path (including symlinks) that would leave the directory.
func (s *Server) handleCardImage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if s.cfg.ImagesDir == "" || !validImageName(name) {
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
