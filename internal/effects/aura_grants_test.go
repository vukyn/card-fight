package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestFieldGrantsParsed(t *testing.T) {
	r, l := loadField(t, fieldScript(`return { grants = {
		{ to = { name = "Sơn Tinh" }, atk = 2 },
		{ to = { faction = "lac_hong" }, atk = 1, undying = 1 },
		{ to = { token = true }, undying = 2 },
		{ to = { names = { "B", "A" } }, atk = 3 },
	} }`))
	want := engine.FieldBonus{Grants: []engine.AuraGrant{
		{To: engine.AuraTarget{Presence: engine.Presence{Name: "Sơn Tinh"}}, ATK: 2},
		{To: engine.AuraTarget{Presence: engine.Presence{Faction: "lac_hong"}}, ATK: 1, Undying: 1},
		{To: engine.AuraTarget{Token: true}, Undying: 2},
		{To: engine.AuraTarget{Names: []string{"B", "A"}}, ATK: 3},
	}}
	if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, want) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	r, _ = loadField(t, fieldScript(`return { self = 1, grants = { { to = { name = "X" }, atk = 1 } } }`))
	got := r.OnField(&recAPI{}, 0, fieldCard)
	if got.Self != 1 || got.Others != 0 || len(got.Grants) != 1 {
		t.Fatalf("self + grants = %+v", got)
	}
	r, _ = loadField(t, fieldScript(`return { others = 2, grants = { { to = { name = "X" }, atk = 1 } } }`))
	if got := r.OnField(&recAPI{}, 0, fieldCard); got.Others != 2 || got.Self != 0 || len(got.Grants) != 1 {
		t.Fatalf("others + grants = %+v", got)
	}
}

func TestFieldGrantsInvalid(t *testing.T) {
	ok := `{ to = { name = "X" }, atk = 1 }`
	names7 := `{ "1", "2", "3", "4", "5", "6", "7" }`
	for name, body := range map[string]string{
		"empty grants":    `return { grants = {} }`,
		"five entries":    `return { grants = { ` + strings.Repeat(ok+",", 5) + ` } }`,
		"missing to":      `return { grants = { { atk = 1 } } }`,
		"two to keys":     `return { grants = { { to = { name = "X", faction = "goblin" }, atk = 1 } } }`,
		"token false":     `return { grants = { { to = { token = false }, atk = 1 } } }`,
		"empty names":     `return { grants = { { to = { names = {} }, atk = 1 } } }`,
		"seven names":     `return { grants = { { to = { names = ` + names7 + ` }, atk = 1 } } }`,
		"long name":       `return { grants = { { to = { name = "` + strings.Repeat("G", 41) + `" }, atk = 1 } } }`,
		"unknown faction": `return { grants = { { to = { faction = "nope" }, atk = 1 } } }`,
		"atk zero":        `return { grants = { { to = { name = "X" }, atk = 0 } } }`,
		"atk fraction":    `return { grants = { { to = { name = "X" }, atk = 1.5 } } }`,
		"undying ten":     `return { grants = { { to = { name = "X" }, undying = 10 } } }`,
		"no atk/undying":  `return { grants = { { to = { name = "X" } } } }`,
		"unknown entry":   `return { grants = { { to = { name = "X" }, atk = 1, extra = 1 } } }`,
		"unknown top key": `return { grants = { ` + ok + ` }, bonus = 1 }`,
		"self alone":      `return { self = 1 }`,
		"others alone":    `return { others = 1 }`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript(body))
			if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("OnField = %+v, log %q", got, l.text())
			}
			if n := strings.Count(strings.TrimSpace(l.text()), "\n") + 1; n != 1 {
				t.Fatalf("want one log line, got %d: %q", n, l.text())
			}
		})
	}
}

func TestFieldOldShapesUnchanged(t *testing.T) {
	r, l := loadField(t, fieldScript(`return 3`))
	if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 3}) || l.text() != "" {
		t.Fatalf("integer: %+v %q", got, l.text())
	}
	r, l = loadField(t, fieldScript(`return { self = 1, others = 2 }`))
	if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 1, Others: 2}) || l.text() != "" {
		t.Fatalf("table: %+v %q", got, l.text())
	}
}

func TestCountOwnFieldToken(t *testing.T) {
	r, l := loadField(t, fieldScript(`return ctx.count_own_field({ token = true })`))
	if got := r.OnField(&recAPI{tokens: 2, count: 3}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 2}) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	for name, call := range map[string]string{
		"with faction": `{ token = true, faction = "goblin" }`,
		"with name":    `{ token = true, name = "X" }`,
		"token number": `{ token = 1 }`,
		"token false":  `{ token = false }`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript(`return ctx.count_own_field(`+call+`)`))
			if got := r.OnField(&recAPI{tokens: 2}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("OnField = %+v, log %q", got, l.text())
			}
		})
	}
}
