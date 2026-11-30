package match

import (
	"bytes"
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/kuery/text"
)

// HiddenMark replaces a hidden card's name in text the human reads (AGT-010).
const HiddenMark = "[lá ẩn]"

// genericNameWords are name words never masked on their own: words shared by whole factions,
// whose masking would garble the commentary without hiding anything, and everyday game
// vocabulary, whose masking would itself point at the card ("Vào battle đánh thẳng" read as
// "Vào [lá ẩn] đánh thẳng" names a hidden Battle Mage).
var genericNameWords = map[string]bool{
	"dragon": true, "goblin": true, "forest": true, "knight": true, "lac": true,
	"battle": true, "trap": true, "attack": true, "defense": true, "direct": true, "summon": true,
	"cast": true, "spell": true, "phase": true, "turn": true, "card": true, "deck": true,
	"hand": true, "field": true, "grave": true, "main": true,
}

// minMaskedWord is the shortest name word masked on its own ("Archer" for Elf Archer, "Pup" for
// Wolf Pup; AGT-012 lowered it from 4, since the agent writes "Pup" alone).
const minMaskedWord = 3

var nameWord = regexp.MustCompile(`\p{L}+`)

// MaskHidden replaces, in text the human will read, the agent's hidden cards (its hand and its
// face-down Phép/Bẫy cards) with HiddenMark: their full names, their ids and their distinctive
// name words, case-insensitive. A name or id the human can already see on the table is kept,
// and after game over the text is returned unchanged.
func (m *Match) MaskHidden(text string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maskLocked(text)
}

// maskLocked is MaskHidden with m.mu held. forced cards are masked even when a copy is public
// (the card a set: reason sets face down, review I2).
func (m *Match) maskLocked(text string, forced ...engine.Card) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	v := m.g.View(m.Agent)
	if v.Over {
		return text
	}
	hidden, public := hiddenAndPublic(v)
	return maskCards(text, hidden, public, forced, m.namesVI)
}

// hiddenAndPublic lists the cards in the agent's hand and face-down zones, and every card the
// human can see: both fields, both graveyards, face-up zones and environments.
func hiddenAndPublic(v engine.PlayerView) (hidden, public []engine.Card) {
	hidden = append(hidden, v.Me.Hand...)
	for i, side := range []engine.SideView{v.Me, v.Opponent} {
		own := i == 0
		for _, u := range side.Field {
			if u != nil {
				public = append(public, u.Card)
			}
		}
		public = append(public, side.Discard...)
		for _, s := range side.Spells {
			switch {
			case s == nil:
			case s.FaceDown && own: // the agent's own face-down card; the opponent's is a blank card
				hidden = append(hidden, s.Card)
			case !s.FaceDown:
				public = append(public, s.Card)
			}
		}
		if side.Env != nil {
			public = append(public, *side.Env)
		}
	}
	return hidden, public
}

// maskCards masks the full name and the id of every hidden card that is not also public, every
// forced card's name and id regardless, then every distinctive word of those names: at least
// minMaskedWord letters, not generic, and not a word of any public name.
func maskCards(text string, hidden, public, forced []engine.Card, namesVI map[string]string) string {
	text = strings.ReplaceAll(text, "\x00", "") // NUL delimits the placeholders below
	publicNames, publicIDs, publicWords := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range public {
		publicNames[strings.ToLower(c.Name)] = true
		publicIDs[c.ID] = true
		for _, w := range nameWord.FindAllString(c.Name, -1) {
			publicWords[strings.ToLower(w)] = true
		}
	}
	var tokens []string // full names and ids, matched as whole tokens
	words := map[string]bool{}
	add := func(c engine.Card, force bool) {
		name := strings.ToLower(strings.TrimSpace(c.Name))
		if name != "" && (force || !publicNames[name]) && !slices.Contains(tokens, name) {
			tokens = append(tokens, name)
			for _, w := range nameWord.FindAllString(name, -1) {
				if utf8.RuneCountInString(w) >= minMaskedWord && !genericNameWords[w] && !publicWords[w] {
					words[w] = true
				}
			}
		}
		if c.ID != "" && (force || !publicIDs[c.ID]) && !slices.Contains(tokens, c.ID) {
			tokens = append(tokens, c.ID)
		}
	}
	for _, c := range hidden {
		add(c, false)
	}
	for _, c := range forced {
		add(c, true)
	}
	// A public name is set aside first, so a hidden name inside it stays readable there: hidden
	// "Slime" must not turn a public "Baby Slime" into "Baby [lá ẩn]" (AGT-012).
	// A forced card is masked even where its name is public, so it is never set aside.
	forcedNames := map[string]bool{}
	for _, c := range forced {
		forcedNames[strings.ToLower(strings.TrimSpace(c.Name))] = true
	}
	var kept []string
	// Public Vietnamese names are set aside the same way, before the English pass can touch them.
	for _, sp := range publicVISpans(text, public, forced, namesVI) {
		r := []rune(text)
		kept = append(kept, string(r[sp[0]:sp[1]]))
		text = string(slices.Concat(r[:sp[0]], []rune("\x00"+strconv.Itoa(len(kept)-1)+"\x00"), r[sp[1]:]))
	}
	for name := range publicNames {
		if name == "" || forcedNames[name] {
			continue
		}
		text = wordPattern(name).ReplaceAllStringFunc(text, func(m string) string {
			kept = append(kept, m)
			return "\x00" + strconv.Itoa(len(kept)-1) + "\x00"
		})
	}
	// The Vietnamese pass runs after both set-asides and before the English token and word
	// passes, which would otherwise break a name_vi sharing a word with an English name ("Mai"
	// in "Mai An Tiêm"). The placeholders stand, and NUL is not a word rune, so no match crosses one.
	text = maskVietnamese(text, hidden, public, forced, namesVI)
	slices.SortFunc(tokens, func(a, b string) int { return len(b) - len(a) })
	for _, s := range tokens {
		text = wordPattern(s).ReplaceAllLiteralString(text, HiddenMark)
	}
	for w := range words {
		text = wordPattern(w).ReplaceAllLiteralString(text, HiddenMark)
	}
	for i, m := range kept {
		text = strings.Replace(text, "\x00"+strconv.Itoa(i)+"\x00", m, 1)
	}
	return text
}

// SetNamesVI stores the id -> Vietnamese name table the mask also hides. It is set once before
// play starts; a nil or empty table means English-only masking.
func (m *Match) SetNamesVI(names map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.namesVI = maps.Clone(names)
}

// foldRunes folds s one rune at a time (diacritics stripped, lowercased), so the result has
// exactly one rune per input rune and its offsets match the original text.
func foldRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if f := []rune(text.FoldVN(string(r))); len(f) == 1 {
			out = append(out, f[0])
		} else {
			out = append(out, unicode.ToLower(r))
		}
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

// viFind lists the whole-token matches of the folded name that touch no blocked rune.
func viFind(orig, folded []rune, name string, blocked []bool) [][2]int {
	n := []rune(name)
	var spans [][2]int
	for i := 0; i+len(n) <= len(folded); i++ {
		if !slices.Equal(folded[i:i+len(n)], n) {
			continue
		}
		if i > 0 && isWordRune(orig[i-1]) || i+len(n) < len(orig) && isWordRune(orig[i+len(n)]) {
			continue
		}
		if slices.Contains(blocked[i:i+len(n)], true) {
			continue
		}
		spans = append(spans, [2]int{i, i + len(n)})
		i += len(n) - 1
	}
	return spans
}

func viBlock(blocked []bool, spans [][2]int) {
	for _, sp := range spans {
		for k := sp[0]; k < sp[1]; k++ {
			blocked[k] = true
		}
	}
}

// viLonger orders folded names longest first, ties by string, so output is deterministic.
func viLonger(a, b string) int {
	return cmp.Or(utf8.RuneCountInString(b)-utf8.RuneCountInString(a), cmp.Compare(a, b))
}

// viNames folds the Vietnamese names of cards into a set (empty names dropped).
func viNames(cards []engine.Card, namesVI map[string]string) map[string]bool {
	out := map[string]bool{}
	for _, c := range cards {
		if n := string(foldRunes(strings.TrimSpace(namesVI[c.ID]))); n != "" {
			out[n] = true
		}
	}
	return out
}

// publicVISpans returns the rune spans of in holding a public card's Vietnamese name (a forced
// card's name is never set aside), longer names first, sorted right to left.
func publicVISpans(in string, public, forced []engine.Card, namesVI map[string]string) [][2]int {
	if len(namesVI) == 0 {
		return nil
	}
	forcedNames := viNames(forced, namesVI)
	var names []string
	for n := range viNames(public, namesVI) {
		if !forcedNames[n] {
			names = append(names, n)
		}
	}
	slices.SortFunc(names, viLonger)
	orig, folded := []rune(in), foldRunes(in)
	blocked := make([]bool, len(orig))
	var spans [][2]int
	for _, n := range names {
		found := viFind(orig, folded, n, blocked)
		viBlock(blocked, found)
		spans = append(spans, found...)
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return b[0] - a[0] })
	return spans
}

// maskVietnamese hides the full Vietnamese names of hidden and forced cards, matched on folded
// text (case and diacritics ignored) as whole tokens. A public card's name is set aside first,
// and longer names win over shorter ones.
func maskVietnamese(in string, hidden, public, forced []engine.Card, namesVI map[string]string) string {
	if len(namesVI) == 0 {
		return in
	}
	publicNames, forcedNames := viNames(public, namesVI), viNames(forced, namesVI)
	var targets []string
	for n := range viNames(hidden, namesVI) {
		if !publicNames[n] {
			targets = append(targets, n)
		}
	}
	for n := range forcedNames {
		if !slices.Contains(targets, n) {
			targets = append(targets, n)
		}
	}
	if len(targets) == 0 {
		return in
	}
	orig, folded := []rune(in), foldRunes(in)
	blocked := make([]bool, len(orig))
	viBlock(blocked, publicVISpans(in, public, forced, namesVI))
	slices.SortFunc(targets, viLonger)
	var masks [][2]int
	for _, n := range targets {
		spans := viFind(orig, folded, n, blocked)
		viBlock(blocked, spans)
		masks = append(masks, spans...)
	}
	slices.SortFunc(masks, func(a, b [2]int) int { return b[0] - a[0] })
	for _, sp := range masks { // right to left keeps the earlier indexes valid
		orig = slices.Concat(orig[:sp[0]], []rune(HiddenMark), orig[sp[1]:])
	}
	return string(orig)
}

// remaskLocked re-masks, against the state now, every reason that still hides a name (AGT-013):
// a card the agent named while it was in its hand reads plainly once it is public, and everything
// reads plainly after game over. Each changed reason is patched in m.entries and in the backlog
// (replaced, never mutated: subscribers may hold the old slice) and broadcast as "entry_patch".
func (m *Match) remaskLocked() {
	mask := m.currentMaskLocked()
	for i := range m.entries {
		e := &m.entries[i]
		if e.raw == "" || !strings.Contains(e.Reason, HiddenMark) {
			continue
		}
		r := mask(e.raw, e.forced)
		if r == e.Reason {
			continue
		}
		e.Reason = r
		m.patchBacklogEntryLocked(e.Seq, r)
		m.broadcastLocked(Update{Kind: "entry_patch", Entries: []Entry{{Event: e.Event, Reason: r}}})
	}
	kept := m.agentItems[:0]
	for _, it := range m.agentItems {
		b := marshalItem(it.render(func(s string) string { return mask(s, it.forced) }))
		if !bytes.Equal(b, m.updates[it.upd].Agent) {
			m.updates[it.upd].Agent = b // a new slice: subscribers may still hold the old one
			m.broadcastLocked(Update{Kind: "agent_patch", Index: it.index, Agent: b})
		}
		if bytes.Contains(b, []byte(HiddenMark)) {
			kept = append(kept, it)
		}
	}
	m.agentItems = kept
}

// currentMaskLocked returns a mask against the state now, the view read once. A forced card stays
// forced only while the agent still hides a card with its id (in hand or face down; AGT-014: a set:
// tool_use is published before its set applies); after game over it masks nothing.
func (m *Match) currentMaskLocked() func(text string, forced []engine.Card) string {
	v := m.g.View(m.Agent)
	if v.Over {
		return func(text string, _ []engine.Card) string { return text }
	}
	hidden, public := hiddenAndPublic(v)
	namesVI := m.namesVI
	hiddenIDs := map[string]bool{} // the agent's hand and face-down cards: a set card before and after its set
	for _, c := range hidden {
		hiddenIDs[c.ID] = true
	}
	return func(text string, forced []engine.Card) string {
		if strings.TrimSpace(text) == "" {
			return text
		}
		var still []engine.Card
		for _, c := range forced {
			if hiddenIDs[c.ID] {
				still = append(still, c)
			}
		}
		return maskCards(text, hidden, public, still, namesVI)
	}
}

// patchBacklogEntryLocked sets the reason of entry seq in the backlog's "entries" updates.
func (m *Match) patchBacklogEntryLocked(seq int, reason string) {
	for i, u := range m.updates {
		if u.Kind != "entries" {
			continue
		}
		for j, e := range u.Entries {
			if e.Seq == seq {
				es := slices.Clone(u.Entries)
				es[j].Reason = reason
				m.updates[i].Entries = es
				return
			}
		}
	}
}

// wordPattern matches s as a whole token, case-insensitive.
func wordPattern(s string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(s) + `\b`)
}
