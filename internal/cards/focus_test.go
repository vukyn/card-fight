package cards

import (
	"strings"
	"testing"
)

// TestPrintingFocusY: a printing's optional focus_y (0-100) loads into Printing.FocusY for cards
// and tokens; absent stays nil (the UI default), and a value outside 0-100 stops the load.
func TestPrintingFocusY(t *testing.T) {
	withFocus := func(yml, style, focus string) string {
		out := strings.Replace(yml, "- style: "+style+"\n", "- style: "+style+"\n        focus_y: "+focus+"\n", 1)
		if out == yml {
			t.Fatalf("fixture has no %q printing", style)
		}
		return out
	}
	tok := withFocus(slimeTokenYAML, "manga", "0")
	_, meta, tokens, err := LoadPool(tokenDir(t, slimeYAML+tok))
	if err != nil {
		t.Fatal(err)
	}
	if p := meta["slime"].Printings[0]; p.FocusY != nil {
		t.Fatalf("absent focus_y = %v, want nil", *p.FocusY)
	}
	if p := tokens["slime_token"].Printings[1]; p.FocusY == nil || *p.FocusY != 0 {
		t.Fatalf("token manga focus_y = %v, want 0 (top, not absent)", p.FocusY)
	}

	card := withFocus(slimeYAML, "normal", "15")
	_, meta, _, err = LoadPool(tokenDir(t, card))
	if err != nil {
		t.Fatal(err)
	}
	if p := meta["slime"].Printings[0]; p.FocusY == nil || *p.FocusY != 15 {
		t.Fatalf("card normal focus_y = %v, want 15", p.FocusY)
	}

	for _, bad := range []string{"-1", "101"} {
		_, _, _, err := LoadPool(tokenDir(t, withFocus(slimeYAML, "normal", bad)))
		if err == nil || !strings.Contains(err.Error(), `printing "normal" focus_y must be 0-100`) {
			t.Fatalf("focus_y %s: err = %v", bad, err)
		}
	}
}
