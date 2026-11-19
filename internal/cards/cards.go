// Package cards loads the card pool and decks from YAML files.
package cards

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vukyn/card-fight/internal/engine"

	"gopkg.in/yaml.v3"
)

const maxStat = 99

// Deck is a named, fully expanded list of cards.
type Deck struct {
	Name  string
	Cards []engine.Card
}

type cardYAML struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	ATK  int    `yaml:"atk"`
	DEF  int    `yaml:"def"`
	// Image is a bare file name inside <dir>/images; optional.
	Image string `yaml:"image"`
}

type deckYAML struct {
	Name  string `yaml:"name"`
	Cards []struct {
		ID    string `yaml:"id"`
		Count int    `yaml:"count"`
	} `yaml:"cards"`
}

func yamlFiles(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// LoadPool reads every *.yaml in dir and returns cards keyed by id.
func LoadPool(dir string) (map[string]engine.Card, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, err
	}
	pool := map[string]engine.Card{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var list []cardYAML
		if err := yaml.Unmarshal(b, &list); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, c := range list {
			if c.ID == "" {
				return nil, fmt.Errorf("%s: card %q has empty id", f, c.Name)
			}
			if _, dup := pool[c.ID]; dup {
				return nil, fmt.Errorf("%s: duplicate card id %q", f, c.ID)
			}
			if c.ATK < 0 || c.ATK > maxStat || c.DEF < 0 || c.DEF > maxStat {
				return nil, fmt.Errorf("%s: card %q stats out of range 0-%d (atk=%d def=%d)", f, c.ID, maxStat, c.ATK, c.DEF)
			}
			pool[c.ID] = engine.Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF}
		}
	}
	return pool, nil
}

// LoadDecks reads every *.yaml in dir; the map key is the file name without extension.
func LoadDecks(dir string, pool map[string]engine.Card) (map[string]Deck, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, err
	}
	want := engine.DefaultRuleset().DeckSize
	decks := map[string]Deck{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var dy deckYAML
		if err := yaml.Unmarshal(b, &dy); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		d := Deck{Name: dy.Name}
		for _, e := range dy.Cards {
			c, ok := pool[e.ID]
			if !ok {
				return nil, fmt.Errorf("%s: unknown card id %q", f, e.ID)
			}
			if e.Count < 1 {
				return nil, fmt.Errorf("%s: card %q has invalid count %d", f, e.ID, e.Count)
			}
			for i := 0; i < e.Count; i++ {
				d.Cards = append(d.Cards, c)
			}
		}
		if len(d.Cards) != want {
			return nil, fmt.Errorf("%s: deck has %d cards, want %d", f, len(d.Cards), want)
		}
		key := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		decks[key] = d
	}
	return decks, nil
}

// ValidImageName accepts a bare file name (no path separator, no "..", no NUL)
// with an allowed image extension and a non-empty stem. The image route and
// LoadImages share it, so a name the loader keeps is one the route serves.
func ValidImageName(name string) bool {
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

// LoadImages returns card id -> image file name, as declared by `image:` in the
// YAML files of dir (cards without one are absent). A name that fails
// ValidImageName logs a warning and is skipped. A declared file that is missing
// from <dir>/images only logs a warning and stays in the map, so the UI can fall
// back to a placeholder.
func LoadImages(dir string) (map[string]string, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, err
	}
	images := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var list []cardYAML
		if err := yaml.Unmarshal(b, &list); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, c := range list {
			if c.Image == "" {
				continue
			}
			if !ValidImageName(c.Image) {
				log.Printf("cards: card %q declares invalid image name %q (want a bare .png/.jpg/.jpeg/.webp file name); ignored", c.ID, c.Image)
				continue
			}
			images[c.ID] = c.Image
			if _, err := os.Stat(filepath.Join(dir, "images", c.Image)); err != nil {
				log.Printf("cards: card %q declares image %q but %v", c.ID, c.Image, err)
			}
		}
	}
	return images, nil
}
