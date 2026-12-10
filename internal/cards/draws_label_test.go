package cards

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-086: the draws label on an effect line and the opp_draw_effect trap trigger.

// TestDrawsLabelParses: draws: true reaches engine.Effect.Draws on that line only; it is refused on
// an on_field line (never a chain link).
func TestDrawsLabelParses(t *testing.T) {
	yml := strings.Replace(spellCard(""), `text_en: en}`, `text_en: en, draws: true}`, 1)
	pool, _, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Effects; len(got) != 1 || !got[0].Draws {
		t.Fatalf("effects %+v", got)
	}
	pool, _, _, err = LoadPool(tokenDir(t, spellCard("")))
	if err != nil || pool["x"].Effects[0].Draws {
		t.Fatalf("unlabelled: %+v %v", pool["x"].Effects, err)
	}
	onField := spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: on_field, text: \"x\", text_en: en, draws: true}]\n"
	if _, _, _, err := LoadPool(tokenDir(t, onField)); err == nil || !strings.Contains(err.Error(), "cannot carry draws") {
		t.Fatalf("on_field draws: err = %v", err)
	}
}

// TestOppDrawEffectTrapOnly: opp_draw_effect is a trap trigger; a trap lists it alone, never in a
// pair; a monster or a spell listing it is a load error.
func TestOppDrawEffectTrapOnly(t *testing.T) {
	trap := strings.Replace(trapCard(""), "trigger: attacked", "trigger: opp_draw_effect", 1)
	pool, meta, _, err := LoadPool(tokenDir(t, trap))
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].IsTrap() || !slices.Equal(meta["x"].Effects.Triggers, []string{TriggerOppDrawEffect}) {
		t.Fatalf("trap %+v meta %+v", pool["x"], meta["x"].Effects)
	}
	pair := strings.Replace(trapCard(""), `list: [{trigger: attacked, text: "Phá quái tấn công.", text_en: en}]`,
		`list: [{trigger: opp_effect, text: "a", text_en: en}, {trigger: opp_draw_effect, text: "b", text_en: en}]`, 1)
	if _, _, _, err := LoadPool(tokenDir(t, pair)); err == nil || !strings.Contains(err.Error(), "is a trap and needs effects with exactly one") {
		t.Errorf("pair: err = %v", err)
	}
	for name, yml := range map[string]string{
		"spell":   strings.Replace(spellCard(""), "trigger: cast", "trigger: opp_draw_effect", 1),
		"monster": spellHeader + monsterBody + "    effects:\n      script: x.lua\n      list: [{trigger: opp_draw_effect, text: \"x\", text_en: en}]\n",
	} {
		// A spell is refused by the spell rule first ("a spell lists only cast"), a monster by the trap rule.
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil || !strings.Contains(err.Error(), `trigger "opp_draw_effect" is for`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// TestOppDrawEffectKeywordLive: the keyword reads the owner-approved card wording with its own colour.
func TestOppDrawEffectKeywordLive(t *testing.T) {
	for _, k := range LiveKeywords() {
		if k.ID == TriggerOppDrawEffect {
			if k.Label != "Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài" || k.LabelEN != "On Opponent's Draw Effect" || k.Color != "keyword.opp_draw_effect" || k.InText || k.ExplainEN == "" {
				t.Fatalf("keyword %+v", k)
			}
			return
		}
	}
	t.Fatal("opp_draw_effect is not a live keyword")
}

// scriptDrawCall matches a call or a result key that moves a card from a deck to a hand: ctx.draw,
// ctx.search, ctx.take_revealed, and the trap result keys draw, opp_draw and summon_draw.
var scriptDrawCall = regexp.MustCompile(`ctx\.(draw|search|take_revealed)\s*\(|\b(opp_draw|summon_draw|draw)\s*=[^=]`)

// luaComment strips a "--" comment to the end of the line.
var luaComment = regexp.MustCompile(`--[^\n]*`)

// drawsLabelExceptions lists cards whose script draws or searches but carry no draws label, with
// the reason. The label means the activator draws or searches (owner decision 2026-12-08), so a line
// whose only draw is the activator's opponent's stays unlabelled.
var drawsLabelExceptions = map[string]string{
	"heavens_bounty": "draws only for the opponent (ctx.draw(1 - ctx.owner, 3)); the caster draws nothing",
	"nullify":        "draws only for the opponent (result opp_draw = 1); the trap's owner draws nothing",
}

// TestShippedDrawsLabelsMatchScripts keeps the label honest both ways: a card whose script draws or
// searches (outside comments) has at least one line labelled draws, unless drawsLabelExceptions names
// it with a reason, and a card with a labelled line has a script that does. A new card cannot forget
// the label, or draw only for the opponent unlisted, without this test naming it.
func TestShippedDrawsLabelsMatchScripts(t *testing.T) {
	dir := filepath.Join("..", "..", "data", "cards")
	pool, meta, _, err := LoadPool(dir)
	if err != nil {
		t.Fatal(err)
	}
	labelled := 0
	for id, m := range meta {
		if m.Effects == nil {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, "effects", m.Effects.Script))
		if err != nil {
			t.Fatal(err)
		}
		draws := scriptDrawCall.Match(luaComment.ReplaceAll(src, nil))
		hasLabel := slices.ContainsFunc(pool[id].Effects, func(e engine.Effect) bool { return e.Draws })
		if hasLabel {
			labelled++
		}
		if _, skip := drawsLabelExceptions[id]; skip {
			if hasLabel || !draws {
				t.Errorf("%s: listed as an exception, yet labelled %v / script draws %v", id, hasLabel, draws)
			}
			continue
		}
		if draws && !hasLabel {
			t.Errorf("%s: %s draws or searches but no effect line carries draws: true", id, m.Effects.Script)
		}
		if hasLabel && !draws {
			t.Errorf("%s: a line carries draws: true but %s neither draws nor searches", id, m.Effects.Script)
		}
	}
	if labelled != 31 { // EFX-092: Gleaning; CRD-040: Heavenly Soldier
		t.Errorf("labelled cards = %d, want 31 (EFX-086 audit, Gleaning, Heavenly Soldier)", labelled)
	}
}
