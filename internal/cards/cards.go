// Package cards loads the card pool and decks from YAML files.
package cards

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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

// Series is the set a card belongs to; Code is unique across the pool.
type Series struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Printing is one look of a card. Image is a bare file name inside <dir>/images
// and may be empty.
type Printing struct {
	Style string `json:"style"`
	Image string `json:"image,omitempty"`
}

// CardMeta is what the collection needs to know about a card; the rules never
// read it. Printings[0] is the card's default printing.
type CardMeta struct {
	Series    Series
	No        int
	Rarity    string
	Printings []Printing
	Effect    *Effect // nil when the card has none
}

var (
	rarities = map[string]bool{"common": true, "rare": true, "epic": true, "legendary": true}
	styles   = map[string]bool{"normal": true, "fullart": true, "foil": true, "colorless": true, "manga": true}
)

func validRarity(r string) bool { return rarities[r] }

// Effect is a card's scripted effect: Script is a bare .lua file name, Text the
// rules text shown to players.
type Effect struct {
	Script string `yaml:"script"`
	Text   string `yaml:"text"`
}

type printingYAML struct {
	Style string `yaml:"style"`
	Image string `yaml:"image"`
}

type cardYAML struct {
	ID        string         `yaml:"id"`
	No        int            `yaml:"no"`
	Name      string         `yaml:"name"`
	ATK       int            `yaml:"atk"`
	DEF       int            `yaml:"def"`
	Rarity    string         `yaml:"rarity"`
	Printings []printingYAML `yaml:"printings"`
	Effect    *Effect        `yaml:"effect"`
}

type cardFileYAML struct {
	Series Series     `yaml:"series"`
	Cards  []cardYAML `yaml:"cards"`
}

type deckYAML struct {
	Name  string `yaml:"name"`
	Cards []struct {
		ID       string `yaml:"id"`
		Count    int    `yaml:"count"`
		Printing string `yaml:"printing"`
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

// decodeStrict decodes YAML and rejects keys the target struct does not know,
// so a misplaced or misspelled key is a load error instead of silently ignored.
func decodeStrict(b []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) { // io.EOF: empty file
		return err
	}
	return nil
}

// LoadPool reads every *.yaml in dir and returns cards and their metadata keyed
// by id. A card in the pool carries its default printing. The pre-series list
// format is refused.
func LoadPool(dir string) (map[string]engine.Card, map[string]CardMeta, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, nil, err
	}
	pool := map[string]engine.Card{}
	meta := map[string]CardMeta{}
	seriesFile := map[string]string{}        // series code -> file that declared it
	seriesNos := map[string]map[int]string{} // series code -> no -> card id
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		var node yaml.Node
		if err := yaml.Unmarshal(b, &node); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", f, err)
		}
		if len(node.Content) > 0 && node.Content[0].Kind == yaml.SequenceNode {
			return nil, nil, fmt.Errorf("%s: old list format; move to `series:` + `cards:` (see data/cards/basic.yaml)", f)
		}
		var file cardFileYAML
		if err := decodeStrict(b, &file); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", f, err)
		}
		series := file.Series
		if series.Code == "" || series.Name == "" {
			return nil, nil, fmt.Errorf("%s: missing series (need series.code and series.name)", f)
		}
		if prev, dup := seriesFile[series.Code]; dup {
			return nil, nil, fmt.Errorf("%s: series code %q already declared in %s", f, series.Code, prev)
		}
		seriesFile[series.Code] = f
		seriesNos[series.Code] = map[int]string{}
		for _, c := range file.Cards {
			if c.ID == "" {
				return nil, nil, fmt.Errorf("%s: card %q has empty id", f, c.Name)
			}
			if _, dup := pool[c.ID]; dup {
				return nil, nil, fmt.Errorf("%s: duplicate card id %q", f, c.ID)
			}
			if c.ATK < 0 || c.ATK > maxStat || c.DEF < 0 || c.DEF > maxStat {
				return nil, nil, fmt.Errorf("%s: card %q stats out of range 0-%d (atk=%d def=%d)", f, c.ID, maxStat, c.ATK, c.DEF)
			}
			if c.No < 1 {
				return nil, nil, fmt.Errorf("%s: card %q has invalid no %d (want a positive integer)", f, c.ID, c.No)
			}
			if other, dup := seriesNos[series.Code][c.No]; dup {
				return nil, nil, fmt.Errorf("%s: duplicate no %d in series %s (cards %q and %q)", f, c.No, series.Code, other, c.ID)
			}
			seriesNos[series.Code][c.No] = c.ID
			if !validRarity(c.Rarity) {
				return nil, nil, fmt.Errorf("%s: card %q has unknown rarity %q (want common|rare|epic|legendary)", f, c.ID, c.Rarity)
			}
			if len(c.Printings) == 0 {
				return nil, nil, fmt.Errorf("%s: card %q needs at least one printing", f, c.ID)
			}
			printings := make([]Printing, 0, len(c.Printings))
			seenStyle := map[string]bool{}
			for _, p := range c.Printings {
				if !styles[p.Style] {
					return nil, nil, fmt.Errorf("%s: card %q has unknown printing style %q (want normal|fullart|foil|colorless|manga)", f, c.ID, p.Style)
				}
				if seenStyle[p.Style] {
					return nil, nil, fmt.Errorf("%s: card %q has duplicate printing style %q", f, c.ID, p.Style)
				}
				seenStyle[p.Style] = true
				image := p.Image
				if image != "" {
					if !ValidImageName(image) {
						log.Printf("cards: card %q printing %q declares invalid image name %q (want a bare .png/.jpg/.jpeg/.webp file name); ignored", c.ID, p.Style, image)
						image = ""
					} else if _, err := os.Stat(filepath.Join(dir, "images", image)); err != nil {
						log.Printf("cards: card %q printing %q declares image %q but %v", c.ID, p.Style, image, err)
					}
				}
				printings = append(printings, Printing{Style: p.Style, Image: image})
			}
			card := engine.Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Printing: printings[0].Style}
			if c.Effect != nil {
				if c.Effect.Script == "" || strings.TrimSpace(c.Effect.Text) == "" {
					return nil, nil, fmt.Errorf("%s: card %q effect needs both script and text", f, c.ID)
				}
				if !ValidScriptName(c.Effect.Script) {
					return nil, nil, fmt.Errorf("%s: card %q effect script %q must be a bare .lua file name", f, c.ID, c.Effect.Script)
				}
				card.Text = c.Effect.Text
			}
			pool[c.ID] = card
			meta[c.ID] = CardMeta{Series: series, No: c.No, Rarity: c.Rarity, Printings: printings, Effect: c.Effect}
		}
	}
	return pool, meta, nil
}

// LoadDecks reads every *.yaml in dir; the map key is the file name without extension.
// A line is {id, count, printing?}: it expands in line order, then count, and a
// missing printing means the card's default one.
func LoadDecks(dir string, pool map[string]engine.Card, meta map[string]CardMeta) (map[string]Deck, error) {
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
		if err := decodeStrict(b, &dy); err != nil {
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
			if e.Printing != "" {
				has := false
				for _, p := range meta[e.ID].Printings {
					if p.Style == e.Printing {
						has = true
						break
					}
				}
				if !has {
					return nil, fmt.Errorf("%s: card %q has no printing %q", f, e.ID, e.Printing)
				}
				c.Printing = e.Printing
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
// LoadPool share it, so a name the loader keeps is one the route serves.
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

// ValidScriptName accepts a bare file name (no path separator, no "..", no NUL)
// ending in .lua with a non-empty stem.
func ValidScriptName(name string) bool {
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsRune(name, 0) {
		return false
	}
	return strings.HasSuffix(name, ".lua") && len(name) > len(".lua")
}
