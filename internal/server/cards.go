package server

import (
	"io"
	"log"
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
		Style  string `json:"style"`
		Image  string `json:"image,omitempty"`
		FocusY *int   `json:"focus_y,omitempty"` // art focus, 0-100 % from the top; omitted = the face's default
	}
	type item struct {
		ID           string               `json:"id"`
		Name         string               `json:"name"`
		NameVI       string               `json:"name_vi,omitempty"` // Vietnamese name, shown only in the catalog detail
		ATK          int                  `json:"atk"`
		DEF          int                  `json:"def"`
		Type         string               `json:"type"`             // card kind: "monster" (tokens included), "spell" or "trap"
		Spell        string               `json:"spell,omitempty"`  // spell kind; omitted for a monster
		Series       *cards.Series        `json:"series,omitempty"` // nil for a token
		No           int                  `json:"no,omitempty"`
		Rarity       string               `json:"rarity,omitempty"`
		Token        bool                 `json:"token,omitempty"`
		Printings    []printing           `json:"printings"`
		Effects      []engine.Effect      `json:"effects,omitempty"`           // the card's effects ({trigger keyword id, text}); omitted when none
		Text         string               `json:"text,omitempty"`              // an equip / environment spell's rules text (it has no effects); omitted when empty
		Cost         engine.Cost          `json:"cost,omitzero"`               // summon price; omitted when free
		SelfDestruct []string             `json:"self_destruct,omitempty"`     // self-destruct condition ids; omitted when none
		Taunt        bool                 `json:"taunt,omitempty"`             // only legal attack target while on the field; omitted when false
		Undying      int                  `json:"undying,omitempty"`           // Bất tử: battle saves per turn; omitted when 0
		Flying       bool                 `json:"flying,omitempty"`            // Bay: may attack directly past non-taunt monsters; omitted when false
		NoSpecial    bool                 `json:"no_special_summon,omitempty"` // Chỉ Triệu hồi thường (RUL-016); omitted when false
		AttackNeeds  *engine.Presence     `json:"attack_needs,omitempty"`      // EFX-072: attacks only while another own unit matches
		Deflect      bool                 `json:"deflect,omitempty"`           // EFX-067: once per turn, may move an attack on it to another own unit
		Hatch        *engine.Hatch        `json:"hatch,omitempty"`             // EFX-057: a token's hatching rule
		SummonByTag  string               `json:"summon_by_tag,omitempty"`     // EFX-061: enters only through a summon_card of a card with this tag
		SpecialByTag string               `json:"special_by_tag,omitempty"`    // EFX-093: beside no_special_summon, a card with this tag may Special Summon it
		SummonOpp    *engine.SummonOpp    `json:"summon_opp,omitempty"`        // RUL-031: Special Summon onto the opponent's field by sacrificing their monsters
		TagLimit     string               `json:"tag_limit,omitempty"`         // EFX-076: one unit with this tag per field
		SummonFree   *engine.SummonFree   `json:"summon_free,omitempty"`       // EFX-076: free Special Summon to your field while the opponent holds the tag
		FollowSummon *engine.FollowSummon `json:"follow_summon,omitempty"`     // CRD-040: Xuống theo quân, a Special Summon from the hand beside an own summon of that faction
		SpecialOnly  bool                 `json:"special_only,omitempty"`      // RUL-031: never Normal Summoned
		OnePerField  bool                 `json:"one_per_field,omitempty"`     // EFX-061/062: one copy per owner's field (monsters) or zones (spells)
		Recall       bool                 `json:"recall,omitempty"`            // Thu hồi: back to hand after its attack; omitted when false
		Faction      string               `json:"faction,omitempty"`           // Phe id; omitted for none and for tokens
		Tags         []string             `json:"tags,omitempty"`              // EFX-058: tag ids (engine.Tags); omitted when none
		Script       string               `json:"script,omitempty"`            // effect script file name; omitted when the card has none
		ArtRecord    bool                 `json:"art_record,omitempty"`        // true when ArtDir holds <id>.md
		Limit        *int                 `json:"limit,omitempty"`             // copies a deck may hold when data/limits.yaml lowers it (0 = banned); omitted otherwise
		Equip        *engine.EquipStats   `json:"equip,omitempty"`             // an equip spell's data (grants, faction limit); omitted on every other card (EFX-048)
		Environment  *engine.EnvStats     `json:"environment,omitempty"`       // an environment spell's data (ATK bonus, faction); omitted on every other card (CRD-016)
		Loc          *cards.CardLoc       `json:"loc,omitempty"`               // raw bilingual text templates ({card:<id>} placeholders); omitted when the card has no text and for tokens
	}
	toPrintings := func(in []cards.Printing) []printing {
		out := []printing{}
		for _, p := range in {
			pr := printing{Style: p.Style, FocusY: p.FocusY}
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
		if m.Effects != nil {
			script = m.Effects.Script
		}
		var limit *int
		if n, ok := s.cfg.Limits[id]; ok {
			limit = &n
		}
		var equip *engine.EquipStats
		if c.Spell == engine.SpellEquip {
			e := c.Equip
			equip = &e
		}
		var environment *engine.EnvStats
		if c.Spell == engine.SpellEnvironment {
			e := c.Environment
			environment = &e
		}
		var loc *cards.CardLoc
		if len(m.Loc.Effects) > 0 || m.Loc.Text != nil {
			loc = &m.Loc
		}
		out = append(out, item{ID: id, Name: c.Name, NameVI: m.NameVI, ATK: c.ATK, DEF: c.DEF, Type: cardType(c), Spell: c.Spell, Series: &series, No: m.No, Rarity: m.Rarity, Printings: toPrintings(m.Printings), Effects: c.Effects, Text: c.Text, Cost: c.Cost, SelfDestruct: c.SelfDestruct, Taunt: c.Taunt, Flying: c.Flying, NoSpecial: c.NoSpecialSummon, AttackNeeds: c.AttackNeeds, Deflect: c.Deflect, SummonByTag: c.SummonByTag, SpecialByTag: c.SpecialByTag, SummonOpp: c.SummonOpp, SpecialOnly: c.SpecialOnly, TagLimit: c.TagLimit, SummonFree: c.SummonFree, FollowSummon: c.FollowSummon, OnePerField: c.OnePerField, Undying: c.Undying, Recall: c.Recall, Faction: c.Faction, Tags: c.Tags, Script: script, ArtRecord: hasArtRecord(id), Limit: limit, Equip: equip, Environment: environment, Loc: loc})
	}
	for id, t := range s.cfg.Tokens {
		out = append(out, item{ID: id, Name: t.Name, NameVI: t.NameVI, ATK: t.ATK, DEF: t.DEF, Type: typeMonster, Token: true, Printings: toPrintings(t.Printings), ArtRecord: hasArtRecord(id), Hatch: t.Hatch})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, http.StatusOK, out)
}

// handleCardImage serves one file from ImagesDir. The name is validated as a
// bare file name, and the file is opened through os.Root, which refuses any
// path (including symlinks) that would leave the directory.
func (s *Server) handleCardImage(w http.ResponseWriter, r *http.Request) {
	s.serveImage(w, r, r.PathValue("file"), "")
}

// handleCardThumb serves one thumbnail from ImagesDir/thumbs under the same rules.
// Thumbnails are always WebP; a missing one is a 404 and the UI falls back to the full art.
func (s *Server) handleCardThumb(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if !strings.EqualFold(filepath.Ext(name), ".webp") {
		http.NotFound(w, r)
		return
	}
	s.serveImage(w, r, name, cards.ThumbsDir)
}

// serveImage serves name from ImagesDir, or from its subdirectory sub when sub is set.
// The subdirectory is opened through the images root, so it cannot lead outside it either.
func (s *Server) serveImage(w http.ResponseWriter, r *http.Request, name, sub string) {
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
	if sub != "" {
		subRoot, err := root.OpenRoot(sub)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer subRoot.Close()
		root = subRoot
	}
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

// maxSourceBytes caps a served script or art record; larger files answer 404.
const maxSourceBytes = 256 << 10

// handleCardScript serves the Lua file named by the card's loaded metadata.
func (s *Server) handleCardScript(w http.ResponseWriter, r *http.Request) {
	m, ok := s.cfg.Meta[r.PathValue("id")]
	if _, inPool := s.pool[r.PathValue("id")]; !ok || !inPool || m.Effects == nil {
		sourceNotFound(w)
		return
	}
	serveDataText(w, s.cfg.EffectsDir, m.Effects.Script)
}

// handleCardArt serves <id>.md from ArtDir for a known card or token id.
func (s *Server) handleCardArt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_, isCard := s.pool[id]
	_, isToken := s.cfg.Tokens[id]
	if !isCard && !isToken {
		sourceNotFound(w)
		return
	}
	serveDataText(w, s.cfg.ArtDir, id+".md")
}

func sourceNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, codeNotFound, "not found")
}

// serveDataText writes one regular file of at most maxSourceBytes from dir as
// plain text. name comes from loaded data, never from the request; the file is
// opened through os.Root so nothing can leave dir. Any failure is a JSON 404.
func serveDataText(w http.ResponseWriter, dir, name string) {
	if dir == "" || name == "" {
		sourceNotFound(w)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		sourceNotFound(w)
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		sourceNotFound(w)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		sourceNotFound(w)
		return
	}
	if st.Size() > maxSourceBytes {
		log.Printf("server: %s is %d bytes, over the %d byte source cap", name, st.Size(), maxSourceBytes)
		sourceNotFound(w)
		return
	}
	body, err := io.ReadAll(io.LimitReader(f, maxSourceBytes+1))
	if err != nil || len(body) > maxSourceBytes {
		sourceNotFound(w)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(body)
}

// typeMonster is the card kind /api/cards reports for a monster or a token.
const typeMonster = "monster"

// cardType names the card's kind for /api/cards: the engine leaves Type empty for a monster.
func cardType(c engine.Card) string {
	if c.Type == "" {
		return typeMonster
	}
	return c.Type
}
