// Package shop loads booster packs and rolls their cards. One table per pack
// feeds both the odds the UI publishes and the roll, so they cannot drift apart.
package shop

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vukyn/card-fight/internal/cards"

	"gopkg.in/yaml.v3"
)

// ErrUnknownPack is returned by Open for an id the catalog does not hold.
var ErrUnknownPack = errors.New("shop: unknown pack")

const normalStyle = "normal"

// rarityOrder is the rank, lowest first.
var rarityOrder = []string{"common", "rare", "epic", "legendary"}

func rarityRank(r string) int {
	for i, name := range rarityOrder {
		if name == r {
			return i
		}
	}
	return len(rarityOrder)
}

// Slot is `Count` independent picks from one rarity table (weights are percents).
type Slot struct {
	Count  int            `yaml:"count" json:"count"`
	Rarity map[string]int `yaml:"rarity" json:"rarity"`
}

// Pack is one booster definition. Special is the percent chance of each
// non-normal printing a picked card has.
type Pack struct {
	ID         string
	Name       string
	Series     string // series code
	SeriesName string
	Image      string // bare file name, may be empty
	Size       int
	Slots      []Slot
	Special    int
}

// Pull is one rolled card.
type Pull struct {
	ID       string `json:"id"`
	Printing string `json:"printing"`
	Rarity   string `json:"rarity"`
}

// CardChoice is a card a pack can contain with its printing styles in file order.
type CardChoice struct {
	ID        string   `json:"id"`
	Printings []string `json:"printings"`
}

type packYAML struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Series   string `yaml:"series"`
	Image    string `yaml:"image"`
	Size     int    `yaml:"size"`
	Slots    []Slot `yaml:"slots"`
	Printing struct {
		Special int `yaml:"special"`
	} `yaml:"printing"`
}

// Catalog holds the validated packs and the cards each can contain.
type Catalog struct {
	packs  []Pack
	byID   map[string]int
	cards  map[string]map[string][]CardChoice // series code -> rarity -> cards (id order)
	rarity map[string]string                  // card id -> rarity
}

// LoadPacks reads every *.yaml in dir against the card metadata. Any problem is
// an error naming the file.
func LoadPacks(dir string, meta map[string]cards.CardMeta) (*Catalog, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	c := &Catalog{byID: map[string]int{}, cards: map[string]map[string][]CardChoice{}, rarity: map[string]string{}}
	seriesName := map[string]string{}
	ids := make([]string, 0, len(meta))
	for id := range meta {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		m := meta[id]
		styles := make([]string, len(m.Printings))
		for i, p := range m.Printings {
			styles[i] = p.Style
		}
		byRarity := c.cards[m.Series.Code]
		if byRarity == nil {
			byRarity = map[string][]CardChoice{}
			c.cards[m.Series.Code] = byRarity
		}
		byRarity[m.Rarity] = append(byRarity[m.Rarity], CardChoice{ID: id, Printings: styles})
		seriesName[m.Series.Code] = m.Series.Name
		c.rarity[id] = m.Rarity
	}

	for _, f := range files {
		p, err := c.loadFile(f, seriesName)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if _, dup := c.byID[p.ID]; dup {
			return nil, fmt.Errorf("%s: duplicate pack id %q", f, p.ID)
		}
		c.byID[p.ID] = len(c.packs)
		c.packs = append(c.packs, p)
	}
	sort.Slice(c.packs, func(i, j int) bool { return c.packs[i].ID < c.packs[j].ID })
	for i, p := range c.packs {
		c.byID[p.ID] = i
	}
	return c, nil
}

func (c *Catalog) loadFile(f string, seriesName map[string]string) (Pack, error) {
	b, err := os.ReadFile(f)
	if err != nil {
		return Pack{}, err
	}
	var y packYAML
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&y); err != nil {
		return Pack{}, err
	}
	if y.ID == "" || y.Name == "" {
		return Pack{}, errors.New("pack needs id and name")
	}
	name, ok := seriesName[y.Series]
	if !ok {
		return Pack{}, fmt.Errorf("unknown series %q", y.Series)
	}
	if y.Image != "" && !cards.ValidImageName(y.Image) {
		return Pack{}, fmt.Errorf("image %q must be a bare .png/.jpg/.jpeg/.webp file name", y.Image)
	}
	if len(y.Slots) == 0 {
		return Pack{}, errors.New("pack needs at least one slot table")
	}
	total := 0
	for i, s := range y.Slots {
		if s.Count < 1 {
			return Pack{}, fmt.Errorf("slot %d: invalid count %d", i+1, s.Count)
		}
		total += s.Count
		sum := 0
		for r, w := range s.Rarity {
			if rarityRank(r) == len(rarityOrder) {
				return Pack{}, fmt.Errorf("slot %d: unknown rarity %q (want common|rare|epic|legendary)", i+1, r)
			}
			if w < 0 {
				return Pack{}, fmt.Errorf("slot %d: negative weight for %q", i+1, r)
			}
			if w > 0 && len(c.cards[y.Series][r]) == 0 {
				return Pack{}, fmt.Errorf("slot %d: series %s has no %s card", i+1, y.Series, r)
			}
			sum += w
		}
		if sum != 100 {
			return Pack{}, fmt.Errorf("slot %d: weights sum to %d, want 100", i+1, sum)
		}
	}
	if total != y.Size {
		return Pack{}, fmt.Errorf("size %d does not equal the slot counts (%d)", y.Size, total)
	}
	if y.Printing.Special < 0 {
		return Pack{}, fmt.Errorf("negative printing.special %d", y.Printing.Special)
	}
	for _, byRarity := range c.cards[y.Series] {
		for _, ch := range byRarity {
			specials, hasNormal := 0, false
			for _, st := range ch.Printings {
				if st == normalStyle {
					hasNormal = true
				} else {
					specials++
				}
			}
			if !hasNormal {
				return Pack{}, fmt.Errorf("card %q has no normal printing", ch.ID)
			}
			if specials*y.Printing.Special > 100 {
				return Pack{}, fmt.Errorf("card %q: %d special printings at %d%% each exceed 100%%", ch.ID, specials, y.Printing.Special)
			}
		}
	}
	return Pack{ID: y.ID, Name: y.Name, Series: y.Series, SeriesName: name, Image: y.Image,
		Size: y.Size, Slots: y.Slots, Special: y.Printing.Special}, nil
}

// Packs returns the packs sorted by id.
func (c *Catalog) Packs() []Pack { return append([]Pack(nil), c.packs...) }

// Cards lists the cards the pack can contain, grouped by rarity (id order).
// An unknown pack yields nil.
func (c *Catalog) Cards(packID string) map[string][]CardChoice {
	i, ok := c.byID[packID]
	if !ok {
		return nil
	}
	return c.cards[c.packs[i].Series]
}

// Open rolls one pack: slot tables in file order, each table's count in turn.
// Every pick is independent; a card is uniform within its rarity.
func (c *Catalog) Open(packID string, rng *rand.Rand) ([]Pull, error) {
	i, ok := c.byID[packID]
	if !ok {
		return nil, ErrUnknownPack
	}
	p := c.packs[i]
	pulls := make([]Pull, 0, p.Size)
	for _, slot := range p.Slots {
		for n := 0; n < slot.Count; n++ {
			rarity := rollRarity(slot.Rarity, rng)
			pool := c.cards[p.Series][rarity]
			card := pool[rng.IntN(len(pool))]
			pulls = append(pulls, Pull{ID: card.ID, Printing: rollPrinting(card, p.Special, rng), Rarity: rarity})
		}
	}
	return pulls, nil
}

// rollRarity walks the table in rank order so a seed gives one result.
func rollRarity(weights map[string]int, rng *rand.Rand) string {
	r := rng.IntN(100)
	last := ""
	for _, name := range rarityOrder {
		w := weights[name]
		if w == 0 {
			continue
		}
		last = name
		if r < w {
			return name
		}
		r -= w
	}
	return last
}

// rollPrinting gives each non-normal printing `special` percent; the rest is normal.
func rollPrinting(card CardChoice, special int, rng *rand.Rand) string {
	r := rng.IntN(100)
	for _, st := range card.Printings {
		if st == normalStyle {
			continue
		}
		if r < special {
			return st
		}
		r -= special
	}
	return normalStyle
}

// RevealOrder returns a copy sorted by rarity, low to high; ties keep their order.
func RevealOrder(pulls []Pull) []Pull {
	out := append([]Pull(nil), pulls...)
	sort.SliceStable(out, func(a, b int) bool { return rarityRank(out[a].Rarity) < rarityRank(out[b].Rarity) })
	return out
}
