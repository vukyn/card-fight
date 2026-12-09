package cards

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestThumbName(t *testing.T) {
	cases := map[string]string{
		"wolf.webp":     "wolf.webp",
		"wolf.png":      "wolf.webp",
		"Big Wolf.JPEG": "Big Wolf.webp",
		"a.b.jpg":       "a.b.webp",
	}
	for in, want := range cases {
		if got := ThumbName(in); got != want {
			t.Errorf("ThumbName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every art file in data/cards/images has its thumbnail in data/cards/images/thumbs, and
// every thumbnail has its art file. Freshness is not checked here: a checkout resets
// mtimes, so `make thumbs` owns staleness.
func TestEveryArtHasThumb(t *testing.T) {
	imagesDir := filepath.Join("..", "..", "data", "cards", "images")
	thumbsDir := filepath.Join(imagesDir, ThumbsDir)

	sources := map[string]string{} // thumb name -> source name
	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !ValidImageName(e.Name()) {
			continue
		}
		thumb := ThumbName(e.Name())
		if other, dup := sources[thumb]; dup {
			t.Errorf("%s and %s would share the thumbnail %s; rename one", other, e.Name(), thumb)
		}
		sources[thumb] = e.Name()
	}
	if len(sources) == 0 {
		t.Fatal("no art found")
	}

	thumbs := map[string]bool{}
	thumbEntries, err := os.ReadDir(thumbsDir)
	if err != nil {
		t.Fatalf("%v (run `make thumbs`)", err)
	}
	for _, e := range thumbEntries {
		if e.Name() == ".gitkeep" {
			continue
		}
		thumbs[e.Name()] = true
	}

	var missing, orphans []string
	for thumb, source := range sources {
		if !thumbs[thumb] {
			missing = append(missing, source)
		}
	}
	for thumb := range thumbs {
		if _, ok := sources[thumb]; !ok {
			orphans = append(orphans, thumb)
		}
	}
	sort.Strings(missing)
	sort.Strings(orphans)
	if len(missing) > 0 {
		t.Errorf("art without a thumbnail (run `make thumbs`): %v", missing)
	}
	if len(orphans) > 0 {
		t.Errorf("thumbnails without art (run `make thumbs`): %v", orphans)
	}

	// Each thumbnail is a real WebP file, and small.
	for thumb := range thumbs {
		data, err := os.ReadFile(filepath.Join(thumbsDir, thumb))
		if err != nil {
			t.Fatal(err)
		}
		if len(data) < 12 || !bytes.Equal(data[:4], []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WEBP")) {
			t.Errorf("%s is not a WebP file", thumb)
		}
		if len(data) > maxThumbBytes {
			t.Errorf("%s is %d bytes, over %d", thumb, len(data), maxThumbBytes)
		}
	}
}

// maxThumbBytes catches a full-size file copied in as a thumbnail.
const maxThumbBytes = 40 << 10
