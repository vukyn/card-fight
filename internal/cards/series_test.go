package cards

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The shipped data declares BAS and the coming MYT series, whose file has no card yet (CRD-006).
func TestLoadSeriesShipped(t *testing.T) {
	got, err := LoadSeries("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	want := []Series{{Code: "BAS", Name: "Thế giới Huyền ảo"}, {Code: "MYT", Name: "Miền Cổ Tích"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("series = %+v, want %+v", got, want)
	}
}

func writeSeriesFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadSeriesRefusesDuplicateCode(t *testing.T) {
	dir := writeSeriesFiles(t, map[string]string{
		"a.yaml": "series: { code: AAA, name: One }\ncards: []\n",
		"b.yaml": "series: { code: AAA, name: Two }\ncards: []\n",
	})
	if _, err := LoadSeries(dir); err == nil || !strings.Contains(err.Error(), "already declared") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadSeriesRefusesMissingName(t *testing.T) {
	dir := writeSeriesFiles(t, map[string]string{"a.yaml": "series: { code: AAA }\ncards: []\n"})
	if _, err := LoadSeries(dir); err == nil || !strings.Contains(err.Error(), "missing series") {
		t.Fatalf("err = %v", err)
	}
}

// A series file with no card yet loads in the pool too: it adds nothing.
func TestEmptySeriesFileLoadsInPool(t *testing.T) {
	dir := writeSeriesFiles(t, map[string]string{"a.yaml": "series: { code: AAA, name: One }\ncards: []\n"})
	pool, meta, _, err := LoadPool(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(pool) != 0 || len(meta) != 0 {
		t.Fatalf("pool=%d meta=%d", len(pool), len(meta))
	}
}
