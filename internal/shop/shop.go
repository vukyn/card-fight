// Package shop loads booster packs and rolls their cards. One table per pack
// feeds both the odds the UI publishes and the roll, so they cannot drift apart.
package shop

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/vukyn/card-fight/internal/cards"

	"gopkg.in/yaml.v3"
)

// ErrUnknownPack is returned by Open for an id the catalog does not hold.
var ErrUnknownPack = errors.New("shop: unknown pack")

// ErrComingSoon is returned by Open for a pack marked `coming_soon`: it is on the shelf but
// cannot be bought yet (CRD-006).
var ErrComingSoon = errors.New("shop: pack coming soon")

const normalStyle = "normal"

// printingOrder fixes the order the printing table is walked in, so a seed gives one result.
var printingOrder = []string{normalStyle, "foil", "fullart", "colorless", "manga"}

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

// Pack is one booster definition. Printing is the percent chance of each printing
// style (summing to 100). A picked card without one of the special printings has
// that share split evenly over the special printings it does have; the normal share
// never changes, and a card with only a normal printing is always normal.
type Pack struct {
	ID         string
	Name       string
	NameEN     string // optional English display name
	Series     string // series code
	SeriesName string
	Image      string // bare file name, may be empty
	Size       int
	Slots      []Slot
	Printing   map[string]int
	Price      int  // cost to open, 0 when the YAML has no price
	ComingSoon bool // on the shelf, not for sale: Open refuses it and its series may have no cards yet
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
	ID       string         `yaml:"id"`
	Name     string         `yaml:"name"`
	NameEN   string         `yaml:"name_en"`
	Series   string         `yaml:"series"`
	Image    string         `yaml:"image"`
	Size     int            `yaml:"size"`
	Slots    []Slot         `yaml:"slots"`
	Printing map[string]int `yaml:"printing"`
	Price    int            `yaml:"price"`
	Coming   bool           `yaml:"coming_soon"`
}

// Catalog holds the validated packs and the cards each can contain.
type Catalog struct {
	packs  []Pack
	byID   map[string]int
	cards  map[string]map[string][]CardChoice // series code -> rarity -> cards (id order)
	rarity map[string]string                  // card id -> rarity
}

// LoadPacks reads every *.yaml in dir against the card metadata. Any problem is
// an error naming the file. series adds series that may hold no card yet (cards.LoadSeries),
// so a coming-soon pack can name one; a series' name otherwise comes from its cards.
func LoadPacks(dir string, meta map[string]cards.CardMeta, series ...cards.Series) (*Catalog, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	c := &Catalog{byID: map[string]int{}, cards: map[string]map[string][]CardChoice{}, rarity: map[string]string{}}
	seriesName := map[string]string{}
	for _, s := range series {
		seriesName[s.Code] = s.Name
	}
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
	nameEN, err := cards.CheckNameEN(y.NameEN)
	if err != nil {
		return Pack{}, err
	}
	name, ok := seriesName[y.Series]
	if !ok {
		return Pack{}, fmt.Errorf("unknown series %q", y.Series)
	}
	if y.Image != "" && !cards.ValidImageName(y.Image) {
		return Pack{}, fmt.Errorf("image %q must be a bare .png/.jpg/.jpeg/.webp file name", y.Image)
	}
	if y.Price < 0 {
		return Pack{}, fmt.Errorf("price %d must not be negative", y.Price)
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
			if w > 0 && !y.Coming && len(c.cards[y.Series][r]) == 0 {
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
	if err := checkPrinting(y.Printing); err != nil {
		return Pack{}, err
	}
	for _, byRarity := range c.cards[y.Series] {
		for _, ch := range byRarity {
			hasNormal := false
			for _, st := range ch.Printings {
				if st == normalStyle {
					hasNormal = true
				} else if y.Printing[st] == 0 {
					// It could never be pulled: a printing the shop cannot give is a data mistake.
					return Pack{}, fmt.Errorf("card %q has printing %q, which has no weight in printing", ch.ID, st)
				}
			}
			if !hasNormal {
				return Pack{}, fmt.Errorf("card %q has no normal printing", ch.ID)
			}
		}
	}
	return Pack{ID: y.ID, Name: y.Name, NameEN: nameEN, Series: y.Series, SeriesName: name, Image: y.Image,
		Size: y.Size, Slots: y.Slots, Printing: y.Printing, Price: y.Price, ComingSoon: y.Coming}, nil
}

// checkPrinting validates the printing table: known styles, no negative weight, a
// normal entry, and weights summing to 100.
func checkPrinting(weights map[string]int) error {
	if len(weights) == 0 {
		return errors.New("pack needs a printing table")
	}
	sum := 0
	for st, w := range weights {
		if !slices.Contains(printingOrder, st) {
			return fmt.Errorf("printing: unknown style %q (want %s)", st, strings.Join(printingOrder, "|"))
		}
		if w < 0 {
			return fmt.Errorf("printing: negative weight for %q", st)
		}
		sum += w
	}
	if _, ok := weights[normalStyle]; !ok {
		return errors.New("printing: needs a normal weight")
	}
	if sum != 100 {
		return fmt.Errorf("printing: weights sum to %d, want 100", sum)
	}
	return nil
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
	if p.ComingSoon {
		return nil, ErrComingSoon
	}
	pulls := make([]Pull, 0, p.Size)
	for _, slot := range p.Slots {
		for n := 0; n < slot.Count; n++ {
			rarity := rollRarity(slot.Rarity, rng)
			pool := c.cards[p.Series][rarity]
			card := pool[rng.IntN(len(pool))]
			pulls = append(pulls, Pull{ID: card.ID, Printing: rollPrinting(card, p.Printing, rng), Rarity: rarity})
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

// rollPrinting picks a printing: the normal share stays as in the table, and the
// shares of special styles the card lacks are split evenly over the special styles
// it has. The roll is over 100 x (owned specials) so the even split stays exact in
// integers; owned styles are walked in printingOrder so a seed gives one result.
func rollPrinting(card CardChoice, weights map[string]int, rng *rand.Rand) string {
	owned, missing := []string{}, 0
	for _, st := range printingOrder {
		if st == normalStyle {
			continue
		}
		if slices.Contains(card.Printings, st) {
			owned = append(owned, st)
		} else {
			missing += weights[st]
		}
	}
	if len(owned) == 0 {
		return normalStyle
	}
	n := len(owned)
	r := rng.IntN(100 * n)
	for _, st := range owned {
		share := weights[st]*n + missing
		if r < share {
			return st
		}
		r -= share
	}
	return normalStyle
}

// RevealOrder returns a copy sorted by rarity, low to high; ties keep their order.
func RevealOrder(pulls []Pull) []Pull {
	out := append([]Pull(nil), pulls...)
	sort.SliceStable(out, func(a, b int) bool { return rarityRank(out[a].Rarity) < rarityRank(out[b].Rarity) })
	return out
}
