package effects

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// TestReadOptionsLabelEN: label_en is read, and required: a missing or empty one is an error (AGT-016).
func TestReadOptionsLabelEN(t *testing.T) {
	read := func(src string) ([]string, error) {
		L := lua.NewState()
		defer L.Close()
		if err := L.DoString("r = " + src); err != nil {
			t.Fatal(err)
		}
		opts, err := readOptions(L.GetGlobal("r"))
		var out []string
		for _, o := range opts {
			out = append(out, o.Label+"|"+o.LabelEN)
		}
		return out, err
	}
	got, err := read(`{ { id = "a", label = "Ê", label_en = "Ex" }, { id = "b", label = "Bê", label_en = "Bee" } }`)
	if err != nil || strings.Join(got, ",") != "Ê|Ex,Bê|Bee" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := read(`{ { id = "b", label = "Bê" } }`); err == nil {
		t.Fatal("a missing label_en was accepted")
	}
	if _, err := read(`{ { id = "b", label = "Bê", label_en = "" } }`); err == nil {
		t.Fatal("an empty label_en was accepted")
	}
	if _, err := read(`{ { id = "a", label = "Ê", label_en = 1 } }`); err == nil {
		t.Fatal("a non-string label_en was accepted")
	}
}

// TestChoiceOptionsBadLabelEN: a label_en over 60 characters drops the offer like a bad label.
func TestChoiceOptionsBadLabelEN(t *testing.T) {
	long := strings.Repeat("e", 61)
	g, l := probeChoiceGame(t, choiceScript(`{ { id = "go", label = "Go", label_en = "`+long+`" } }`, ""))
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision opened: %+v", d)
	}
	if !strings.Contains(l.text(), "choice_options") {
		t.Fatalf("log %q", l.text())
	}
}
