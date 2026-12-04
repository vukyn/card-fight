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

// MaskHidden replaces, in text the human will read, the agent's hidden cards (its hand, its deck
// and its face-down Phép/Bẫy cards) with HiddenMark: their full names, their ids and their distinctive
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
	hidden = append(hidden, m.g.DeckContents(m.Agent)...)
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
			case s.FaceDown && own && !s.Exposed: // the agent's own face-down card; the opponent's is a blank card
				hidden = append(hidden, s.Card)
			case !s.FaceDown || s.Exposed: // an exposed face-down card is public (EFX-063)
				public = append(public, s.Card)
			}
		}
		if side.Env != nil {
			public = append(public, *side.Env)
		}
	}
	return hidden, public
}

// masker holds everything maskCards derives from its card inputs, so a pass that masks many texts
// against the same state compiles its patterns and folds its names once (AGT-015).
type masker struct {
	publicNames []pattern // public names set aside first (a forced name never is)
	publicVI    []string  // folded public Vietnamese names set aside, longest first
	viTargets   []string  // folded Vietnamese names masked, longest first
	tokens      []pattern // full names and ids of hidden and forced cards, longest first
	words       []pattern // distinctive name words
}

// pattern is a whole-token pattern with two shortcuts. lit is its lowercase text when that is
// plain ASCII: a text whose lowercase lacks lit cannot match and skips the regexp. scan is set
// when lit also starts and ends with an ASCII word character, so a match is just lit found in the
// lowercase text with a word boundary on each side, found without the regexp engine.
type pattern struct {
	re   *regexp.Regexp
	lit  string
	scan bool
}

func newPattern(s string) pattern {
	p := pattern{re: wordPattern(s)}
	if s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r >= utf8.RuneSelf }) {
		p.lit = strings.ToLower(s)
		p.scan = isASCIIWord(p.lit[0]) && isASCIIWord(p.lit[len(p.lit)-1])
	}
	return p
}

// isASCIIWord is \w of Go's regexp, the class its \b is built on.
func isASCIIWord(b byte) bool {
	return b == '_' || '0' <= b && b <= '9' || 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// lowerAligned reports whether strings.ToLower(s) keeps every rune's width, so a byte offset in
// the lowercase text is the same offset in s. It is false for invalid UTF-8 and for the few runes
// whose lowercase has another width.
func lowerAligned(s string) bool {
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && w == 1 || utf8.RuneLen(unicode.ToLower(r)) != w {
			return false
		}
		i += w
	}
	return true
}

// textView is a text as the patterns read it: its lowercase, and the two flags that say which
// shortcuts are sound. odd: the text holds U+017F or U+212A, which (?i) folds to s and k but
// ToLower does not, so no shortcut applies. aligned: lowerAligned, so scanning may use offsets.
type textView struct {
	lower string
	odd   bool
	align bool
}

func newTextView(text string) textView {
	return textView{lower: strings.ToLower(text), odd: strings.ContainsAny(text, "\u017f\u212a"), align: lowerAligned(text)}
}

// maybeIn reports whether the pattern may match the text.
func (p pattern) maybeIn(v textView) bool {
	return v.odd || p.lit == "" || strings.Contains(v.lower, p.lit)
}

// replace replaces every whole-token match in text with f(match), exactly as
// p.re.ReplaceAllStringFunc would. v is the view of text; the caller refreshes it after a change.
func (p pattern) replace(text string, v textView, f func(match string) string) string {
	if !p.maybeIn(v) {
		return text
	}
	if !p.scan || v.odd || !v.align {
		return p.re.ReplaceAllStringFunc(text, f)
	}
	var out strings.Builder
	done, pos := 0, 0
	for pos <= len(v.lower)-len(p.lit) {
		i := strings.Index(v.lower[pos:], p.lit)
		if i < 0 {
			break
		}
		i += pos
		end := i + len(p.lit)
		if i > 0 && isASCIIWord(text[i-1]) || end < len(text) && isASCIIWord(text[end]) {
			pos = i + 1
			continue
		}
		out.WriteString(text[done:i])
		out.WriteString(f(text[i:end]))
		done, pos = end, end
	}
	if done == 0 {
		return text
	}
	out.WriteString(text[done:])
	return out.String()
}

// maskCards masks the full name and the id of every hidden card that is not also public, every
// forced card's name and id regardless, then every distinctive word of those names: at least
// minMaskedWord letters, not generic, and not a word of any public name.
func maskCards(text string, hidden, public, forced []engine.Card, namesVI map[string]string) string {
	return newMasker(hidden, public, forced, namesVI).apply(text)
}

func newMasker(hidden, public, forced []engine.Card, namesVI map[string]string) *masker {
	k := &masker{}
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
	for _, name := range slices.Sorted(maps.Keys(publicNames)) {
		if name != "" && !forcedNames[name] {
			k.publicNames = append(k.publicNames, newPattern(name))
		}
	}
	k.initVietnamese(hidden, public, forced, namesVI)
	slices.SortFunc(tokens, func(a, b string) int { return len(b) - len(a) })
	for _, s := range tokens {
		k.tokens = append(k.tokens, newPattern(s))
	}
	for _, w := range slices.Sorted(maps.Keys(words)) {
		k.words = append(k.words, newPattern(w))
	}
	return k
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

// initVietnamese folds the Vietnamese names once: the public ones set aside (a forced card's name
// never is) and the hidden and forced ones masked, each longest first.
func (k *masker) initVietnamese(hidden, public, forced []engine.Card, namesVI map[string]string) {
	if len(namesVI) == 0 {
		return
	}
	publicNames, forcedNames := viNames(public, namesVI), viNames(forced, namesVI)
	for n := range publicNames {
		if !forcedNames[n] {
			k.publicVI = append(k.publicVI, n)
		}
	}
	slices.SortFunc(k.publicVI, viLonger)
	for n := range viNames(hidden, namesVI) {
		if !publicNames[n] {
			k.viTargets = append(k.viTargets, n)
		}
	}
	for n := range forcedNames {
		if !slices.Contains(k.viTargets, n) {
			k.viTargets = append(k.viTargets, n)
		}
	}
	slices.SortFunc(k.viTargets, viLonger)
}

// publicVISpans returns the rune spans of in holding a public card's Vietnamese name, longer
// names first, sorted right to left.
func (k *masker) publicVISpans(in string) [][2]int {
	if len(k.publicVI) == 0 {
		return nil
	}
	orig, folded := []rune(in), foldRunes(in)
	blocked := make([]bool, len(orig))
	var spans [][2]int
	for _, n := range k.publicVI {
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
func (k *masker) maskVietnamese(in string) string {
	if len(k.viTargets) == 0 {
		return in
	}
	orig, folded := []rune(in), foldRunes(in)
	blocked := make([]bool, len(orig))
	viBlock(blocked, k.publicVISpans(in))
	var masks [][2]int
	for _, n := range k.viTargets {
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

// apply masks one text.
func (k *masker) apply(text string) string {
	text = strings.ReplaceAll(text, "\x00", "") // NUL delimits the placeholders below
	var kept []string
	// Public Vietnamese names are set aside the same way, before the English pass can touch them.
	for _, sp := range k.publicVISpans(text) {
		r := []rune(text)
		kept = append(kept, string(r[sp[0]:sp[1]]))
		text = string(slices.Concat(r[:sp[0]], []rune("\x00"+strconv.Itoa(len(kept)-1)+"\x00"), r[sp[1]:]))
	}
	view := newTextView(text)
	for _, p := range k.publicNames {
		if masked := p.replace(text, view, func(m string) string {
			kept = append(kept, m)
			return "\x00" + strconv.Itoa(len(kept)-1) + "\x00"
		}); masked != text {
			text = masked
			view.lower = strings.ToLower(text)
		}
	}
	// The Vietnamese pass runs after both set-asides and before the English token and word
	// passes, which would otherwise break a name_vi sharing a word with an English name ("Mai"
	// in "Mai An Tiêm"). The placeholders stand, and NUL is not a word rune, so no match crosses one.
	text = k.maskVietnamese(text)
	view.lower = strings.ToLower(text)
	toMark := func(string) string { return HiddenMark }
	for _, group := range [][]pattern{k.tokens, k.words} {
		for _, p := range group {
			if masked := p.replace(text, view, toMark); masked != text {
				text = masked
				view.lower = strings.ToLower(text)
			}
		}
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
		out = append(out, foldRune(r))
	}
	return out
}

// foldLow and foldMid are fixed tables of foldRuneSlow for the runes texts really hold: Basic
// Latin through Latin Extended-B (U+0000-U+024F) and Latin Extended Additional (U+1E00-U+1EFF,
// the Vietnamese letters). They are built once at start-up and never written again; any other
// rune folds the slow way.
var foldLow, foldMid = buildFoldTable(0, 0x250), buildFoldTable(0x1E00, 0x1F00)

func buildFoldTable(from, to rune) []rune {
	t := make([]rune, to-from)
	for r := from; r < to; r++ {
		t[r-from] = foldRuneSlow(r)
	}
	return t
}

func foldRune(r rune) rune {
	switch {
	case r >= 0 && r < 0x250:
		return foldLow[r]
	case r >= 0x1E00 && r < 0x1F00:
		return foldMid[r-0x1E00]
	}
	return foldRuneSlow(r)
}

func foldRuneSlow(r rune) rune {
	if f := []rune(text.FoldVN(string(r))); len(f) == 1 {
		return f[0]
	}
	return unicode.ToLower(r)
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
	opening := m.openingLocked()
	for _, it := range m.agentItems {
		if it.sealed {
			if opening {
				kept = append(kept, it)
				continue
			}
			it.sealed = false // the opening step resolved: render it for real (RUL-027)
		}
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
	// The deck is hidden too (AGT-022), but a deck copy does not keep a set card forced: once
	// the set card leaves the field its name reads like any public name.
	hidden = append(hidden, m.g.DeckContents(m.Agent)...)
	// One masker per distinct set of still-forced cards: patterns compile once per pass, not per
	// text (AGT-015).
	maskers := map[string]*masker{}
	return func(text string, forced []engine.Card) string {
		if strings.TrimSpace(text) == "" {
			return text
		}
		var still []engine.Card
		var key strings.Builder
		for _, c := range forced {
			if hiddenIDs[c.ID] {
				still = append(still, c)
				key.WriteString(c.ID + "\x00")
			}
		}
		// The key is the ids only: it relies on a card id fixing its name in the card data.
		k := maskers[key.String()]
		if k == nil {
			k = newMasker(hidden, public, still, namesVI)
			maskers[key.String()] = k
		}
		return k.apply(text)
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
