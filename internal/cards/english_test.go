package cards

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestEveryKeywordHasEnglish(t *testing.T) {
	seen := map[string]string{}
	for _, keyword := range Keywords() {
		if strings.TrimSpace(keyword.LabelEN) == "" || strings.TrimSpace(keyword.ExplainEN) == "" {
			t.Errorf("%s: label_en %q, explain_en %q", keyword.ID, keyword.LabelEN, keyword.ExplainEN)
		}
		lower := strings.ToLower(keyword.LabelEN)
		if other, dup := seen[lower]; dup {
			t.Errorf("%s and %s share the English label %q", other, keyword.ID, keyword.LabelEN)
		}
		seen[lower] = keyword.ID
		for _, condition := range keyword.Conditions {
			if strings.TrimSpace(condition.LabelEN) == "" {
				t.Errorf("%s condition %s has no label_en", keyword.ID, condition.ID)
			}
		}
	}
}

func TestEveryFactionHasEnglish(t *testing.T) {
	for _, faction := range engine.Factions {
		if strings.TrimSpace(faction.LabelEN) == "" {
			t.Errorf("faction %s has no label_en", faction.ID)
		}
	}
	for i, faction := range LiveFactions() {
		if faction.LabelEN != engine.Factions[i].LabelEN {
			t.Errorf("LiveFactions %s label_en = %q", faction.ID, faction.LabelEN)
		}
	}
}

// glossary reads data/cards/GLOSSARY.md: id -> the Vietnamese and English cells of every
// three-column table row, and id -> the English explanation of the two-column rows.
func glossary(t *testing.T) (labels map[string][2]string, explains map[string]string) {
	t.Helper()
	file, err := os.Open("../../data/cards/GLOSSARY.md")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	labels, explains = map[string][2]string{}, map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), " | ")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		id := strings.Trim(cells[0], "`")
		switch len(cells) {
		case 3:
			if _, dup := labels[id]; dup {
				t.Fatalf("glossary lists %s twice", id)
			}
			labels[id] = [2]string{cells[1], cells[2]}
		case 2:
			explains[id] = cells[1]
		default:
			t.Fatalf("glossary row %q has %d cells", line, len(cells))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return labels, explains
}

// TestGlossaryMatchesGo keeps data/cards/GLOSSARY.md the single source of the English terms:
// every id has a row, and the Go values equal it.
func TestGlossaryMatchesGo(t *testing.T) {
	labels, explains := glossary(t)
	check := func(id, vi, en string) {
		t.Helper()
		row, ok := labels[id]
		if !ok {
			t.Errorf("glossary has no row for %s", id)
			return
		}
		if row != [2]string{vi, en} {
			t.Errorf("%s: glossary %q, Go %q", id, row, [2]string{vi, en})
		}
		delete(labels, id)
	}
	for _, keyword := range Keywords() {
		check(keyword.ID, keyword.Label, keyword.LabelEN)
		if explains[keyword.ID] != keyword.ExplainEN {
			t.Errorf("%s explanation: glossary %q, Go %q", keyword.ID, explains[keyword.ID], keyword.ExplainEN)
		}
		delete(explains, keyword.ID)
		for _, condition := range keyword.Conditions {
			check(condition.ID, condition.Label, condition.LabelEN)
		}
	}
	for _, faction := range engine.Factions {
		check(faction.ID, faction.Label, faction.LabelEN)
	}
	for _, tag := range engine.Tags {
		check(tag.ID, tag.Label, tag.LabelEN)
	}
	for _, kind := range engine.CounterKinds {
		check(kind.ID, kind.Label, kind.LabelEN)
	}
	if len(labels) > 0 || len(explains) > 0 {
		t.Errorf("glossary rows with no Go value: %v %v", labels, explains)
	}
}
