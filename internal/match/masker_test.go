package match

import (
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/kuery/text"
)

// AGT-015: the masker must produce exactly what maskCards produced before it. maskCardsReference
// below is a frozen copy of that maskCards and of the Vietnamese helpers it used; do not edit it.

// maskCards masks the full name and the id of every hidden card that is not also public, every
// forced card's name and id regardless, then every distinctive word of those names: at least
// minMaskedWord letters, not generic, and not a word of any public name.
func maskCardsReference(text string, hidden, public, forced []engine.Card, namesVI map[string]string) string {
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
	for _, sp := range refPublicVISpans(text, public, forced, namesVI) {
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
	text = refMaskVietnamese(text, hidden, public, forced, namesVI)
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

// viNames folds the Vietnamese names of cards into a set (empty names dropped).
func refViNames(cards []engine.Card, namesVI map[string]string) map[string]bool {
	out := map[string]bool{}
	for _, c := range cards {
		if n := string(refFoldRunes(strings.TrimSpace(namesVI[c.ID]))); n != "" {
			out[n] = true
		}
	}
	return out
}

// publicVISpans returns the rune spans of in holding a public card's Vietnamese name (a forced
// card's name is never set aside), longer names first, sorted right to left.
func refPublicVISpans(in string, public, forced []engine.Card, namesVI map[string]string) [][2]int {
	if len(namesVI) == 0 {
		return nil
	}
	forcedNames := refViNames(forced, namesVI)
	var names []string
	for n := range refViNames(public, namesVI) {
		if !forcedNames[n] {
			names = append(names, n)
		}
	}
	slices.SortFunc(names, viLonger)
	orig, folded := []rune(in), refFoldRunes(in)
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
func refMaskVietnamese(in string, hidden, public, forced []engine.Card, namesVI map[string]string) string {
	if len(namesVI) == 0 {
		return in
	}
	publicNames, forcedNames := refViNames(public, namesVI), refViNames(forced, namesVI)
	var targets []string
	for n := range refViNames(hidden, namesVI) {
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
	orig, folded := []rune(in), refFoldRunes(in)
	blocked := make([]bool, len(orig))
	viBlock(blocked, refPublicVISpans(in, public, forced, namesVI))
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

var (
	refCards = []engine.Card{
		{ID: "elf_archer", Name: "Elf Archer"}, {ID: "wolf_pup", Name: "Wolf Pup"},
		{ID: "vine_trap", Name: "Vine Trap"}, {ID: "goblin_warrior", Name: "Goblin Warrior"},
		{ID: "slime", Name: "Slime"}, {ID: "baby_slime", Name: "Baby Slime"},
		{ID: "dark_elf", Name: "Dark Elf"}, {ID: "battle_mage", Name: "Battle Mage"},
		{ID: "mai_an_tiem", Name: "Mai An Tiem"}, {ID: "pad", Name: "Pad"}, {ID: "mai", Name: "Mai"}, {ID: "kes", Name: "Kess Sky"},
		{ID: "stone_golem", Name: "Stone Golem"}, {ID: "saint_giong", Name: "Saint Giong"},
	}
	refNamesVI = map[string]string{
		"elf_archer": "Cung Thủ Elf", "wolf_pup": "Sói Con", "vine_trap": "Bẫy Dây Leo",
		"goblin_warrior": "Chiến Binh Goblin", "slime": "Slime Xanh", "baby_slime": "Slime Con",
		"dark_elf": "Elf Bóng Tối", "battle_mage": "Pháp Sư Chiến Đấu", "mai_an_tiem": "Mai An Tiêm",
		"stone_golem": "Người Đá", "mai": "Mai", "saint_giong": "Thánh Gióng",
	}
	refWords = []string{
		"elf", "archer", "wolf", "pup", "vine", "trap", "goblin", "slime", "baby", "dark", "mage", "pad",
		"cung", "thủ", "THU", "sói", "con", "bẫy", "day", "leo", "pháp", "sư", "đá", "người", "nguoi", "mai",
		"an", "tiêm", "tiem", "thánh", "gióng", "giong", "elf_archer", "vine_trap", "wolf_pup", "stone_golem",
		"Cung Thủ Elf", "cung thu elf", "SÓI CON", "Elf Bóng Tối", "elf bong toi", "Mai An Tiêm", "Người Đá",
		"Slime Con", "slime con", "Baby Slime", "Elf Archer", "WOLF PUP", "Vine Trap", "Stone Golem",
		"[lá ẩn]", "x", "Mai An Tiêm và Mai", "Kess Sky", "Kess Sky", "Sky", "kess", "ſlime", "ſky", "\u212aess", "\u017fky", "slime", "KESS", "", " ", ".", ",", ";", "!", "-", "\x00", "(", ")", "1", "99", "đ",
	}
)

// refCorpusStrings returns every double-quoted string literal in the two existing mask test files.
func refCorpusStrings(t *testing.T) []string {
	t.Helper()
	lit := regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"`)
	var out []string
	for _, f := range []string{"mask_test.go", "remask_test.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range lit.FindAllString(string(b), -1) {
			if s, err := strconv.Unquote(m); err == nil && utf8.ValidString(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

func refPick(r *rand.Rand, n int) []engine.Card {
	var out []engine.Card
	for _, i := range r.Perm(len(refCards))[:n] {
		out = append(out, refCards[i])
	}
	return out
}

func TestMaskerMatchesMaskCards(t *testing.T) {
	corpus := refCorpusStrings(t)
	if len(corpus) < 100 {
		t.Fatalf("corpus has only %d strings", len(corpus))
	}
	r := rand.New(rand.NewPCG(15, 2026))
	for i := 0; i < 200; i++ { // seeded random mixes of names, punctuation and NUL
		var parts []string
		for j := 0; j < 3+r.IntN(10); j++ {
			if r.IntN(3) == 0 {
				parts = append(parts, refCards[r.IntN(len(refCards))].Name)
			} else {
				parts = append(parts, refWords[r.IntN(len(refWords))])
			}
		}
		corpus = append(corpus, strings.Join(parts, []string{" ", ", ", ".", "-", ""}[r.IntN(5)]))
	}
	for i := range 40 { // 40 card states: hidden, public, forced, with and without a Vietnamese table
		hidden, public := refPick(r, 1+r.IntN(5)), refPick(r, r.IntN(5))
		var forced []engine.Card
		if r.IntN(2) == 0 {
			forced = refPick(r, 1+r.IntN(2))
		}
		namesVI := refNamesVI
		if i%4 == 0 {
			namesVI = nil
		}
		k := newMasker(hidden, public, forced, namesVI)
		for _, text := range corpus {
			want := maskCardsReference(text, hidden, public, forced, namesVI)
			if got := k.apply(text); got != want {
				t.Fatalf("state %d, text %q:\n got  %q\n want %q", i, text, got, want)
			}
			if got := maskCards(text, hidden, public, forced, namesVI); got != want {
				t.Fatalf("maskCards, state %d, text %q:\n got  %q\n want %q", i, text, got, want)
			}
		}
	}
}

// TestMaskerMatchesOnEdgeCases pins the cases the shortcuts must not change: boundaries next to
// non-ASCII letters, runes that fold across ASCII (U+017F, U+212A), runes whose lowercase changes
// width, invalid UTF-8, repeated matches, and a Vietnamese name inside a public one.
func TestMaskerMatchesOnEdgeCases(t *testing.T) {
	slime := engine.Card{ID: "slime", Name: "Slime"}
	baby := engine.Card{ID: "baby_slime", Name: "Baby Slime"}
	kess := engine.Card{ID: "kess", Name: "Kess Sky"}
	mai := engine.Card{ID: "mai", Name: "Mai"}
	mat := engine.Card{ID: "mai_an_tiem", Name: "Mai An Tiem"}
	states := []struct {
		hidden, public, forced []engine.Card
		vi                     map[string]string
	}{
		{hidden: []engine.Card{slime, kess}, public: []engine.Card{baby}},
		{hidden: []engine.Card{slime, kess}, public: nil, forced: []engine.Card{baby}},
		{hidden: []engine.Card{mai}, public: []engine.Card{mat}, vi: refNamesVI},
		{hidden: []engine.Card{mai, kess}, public: nil, forced: []engine.Card{mat}, vi: refNamesVI},
	}
	texts := []string{
		"slime slime,slime;SLIME", "áslime slimeá _slime slime_ 1slime slime9", "ſlime ſky Sky \u212aess kess",
		"İ slime İslime", "slime \xff slime", "\xffslime", "kess sky kess_sky kess-sky", "slimeslime slime slime",
		"Baby Slime and slime", "baby slime, Slime", "Mai An Tiêm và Mai, mai an tiem MAI", "đslime slimeđ",
		"Mai\x00An", "\x00slime\x00", "", "slime", "ǅslime ǆ", "ẞslime ẞ slime",
	}
	for si, st := range states {
		k := newMasker(st.hidden, st.public, st.forced, st.vi)
		for _, text := range texts {
			want := maskCardsReference(text, st.hidden, st.public, st.forced, st.vi)
			if got := k.apply(text); got != want {
				t.Errorf("state %d, text %q:\n got  %q\n want %q", si, text, got, want)
			}
		}
	}
}

// refFoldRunes is the frozen pre-AGT-015 foldRunes: one rune at a time through FoldVN.
func refFoldRunes(s string) []rune {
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

// TestMaskerFoldsInsideTokens: Go's (?i) matches U+017F as s and U+212A as k inside a name, so the
// shortcuts must not skip such a text. Expected outputs are asserted, not only equality.
func TestMaskerFoldsInsideTokens(t *testing.T) {
	kess := engine.Card{ID: "kess", Name: "Kess Sky"}
	bakk := engine.Card{ID: "bakk", Name: "Bakk"}
	cases := []struct {
		hidden engine.Card
		text   string
		want   string
	}{
		{kess, "keſs sky", HiddenMark},
		{kess, "Keſs", HiddenMark},
		{kess, "the keſs ſky", "the " + HiddenMark},
		{kess, "KEſS SKY", HiddenMark},
		{bakk, "ba\u212aK", HiddenMark},
		{bakk, "a ba\u212ak b", "a " + HiddenMark + " b"},
	}
	for _, c := range cases {
		hidden := []engine.Card{c.hidden}
		if ref := maskCardsReference(c.text, hidden, nil, nil, nil); ref != c.want {
			t.Errorf("%q: reference gives %q, test expects %q", c.text, ref, c.want)
		}
		if got := maskCards(c.text, hidden, nil, nil, nil); got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

// TestMaskCardsPublicNamesOrder pins the new output where the old one depended on map order:
// hidden "King", public "Baby Slime" and "Slime King". The old code gave "baby slime [lá ẩn]" or
// "baby slime king" depending on which public name it set aside first; the masker sets them aside
// in sorted order, one of those two outcomes.
func TestMaskCardsPublicNamesOrder(t *testing.T) {
	hidden := []engine.Card{{ID: "king", Name: "King"}}
	public := []engine.Card{{ID: "baby_slime", Name: "Baby Slime"}, {ID: "slime_king", Name: "Slime King"}}
	got := maskCards("baby slime king", hidden, public, nil, nil)
	if got != "baby slime [lá ẩn]" {
		t.Fatalf("got %q", got)
	}
}
