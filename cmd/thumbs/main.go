// Command thumbs keeps one small WebP thumbnail per art file in <images>/thumbs: it encodes a
// missing thumbnail or one older than its art with cwebp, and removes thumbnails whose art is
// gone. Run it through `make thumbs` after adding or changing art; the thumbnails are committed.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"github.com/vukyn/card-fight/internal/cards"
)

// Thumbnail encoding. The width covers the largest face that shows a thumbnail (a hand-size
// card, 92 px wide, and the pack shelf's fanned cards, about 115 px) at devicePixelRatio 2;
// the height follows the art's aspect ratio.
const (
	thumbWidth   = "256"
	thumbQuality = "75"
)

func main() {
	imagesDir := flag.String("images", "data/cards/images", "card art directory")
	flag.Parse()
	cwebp, err := exec.LookPath("cwebp")
	if err != nil {
		fmt.Fprintln(os.Stderr, "thumbs: cwebp not found on PATH; install libwebp (macOS: brew install webp, Debian/Ubuntu: apt install webp)")
		os.Exit(1)
	}
	encode := func(src, dst string) error {
		out, err := exec.Command(cwebp, cwebpArgs(src, dst)...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("cwebp %s: %v: %s", filepath.Base(src), err, out)
		}
		return nil
	}
	report, err := run(*imagesDir, encode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "thumbs:", err)
		os.Exit(1)
	}
	fmt.Printf("thumbs: %d built, %d up to date, %d removed\n", report.built, report.kept, report.removed)
}

func cwebpArgs(src, dst string) []string {
	return []string{"-quiet", "-q", thumbQuality, "-m", "6", "-resize", thumbWidth, "0", "-metadata", "none", src, "-o", dst}
}

type report struct{ built, kept, removed int }

// run brings imagesDir/thumbs in line with the art in imagesDir. encode writes the thumbnail
// of src to dst; dst is a temporary name renamed into place only after a successful encode.
func run(imagesDir string, encode func(src, dst string) error) (report, error) {
	var rep report
	thumbsDir := filepath.Join(imagesDir, cards.ThumbsDir)

	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		return rep, err
	}
	sources := map[string]string{} // thumbnail name -> art file name
	for _, e := range entries {
		if !e.Type().IsRegular() || !cards.ValidImageName(e.Name()) {
			continue
		}
		thumb := cards.ThumbName(e.Name())
		if other, dup := sources[thumb]; dup {
			return rep, fmt.Errorf("%s and %s would share the thumbnail %s; rename one", other, e.Name(), thumb)
		}
		sources[thumb] = e.Name()
	}
	if err := os.MkdirAll(thumbsDir, 0o755); err != nil {
		return rep, err
	}

	// Remove every file that is not the thumbnail of an existing art file (orphans, leftovers).
	thumbEntries, err := os.ReadDir(thumbsDir)
	if err != nil {
		return rep, err
	}
	for _, e := range thumbEntries {
		if _, ok := sources[e.Name()]; ok && e.Type().IsRegular() {
			continue
		}
		if err := os.RemoveAll(filepath.Join(thumbsDir, e.Name())); err != nil {
			return rep, err
		}
		rep.removed++
	}

	thumbs := make([]string, 0, len(sources))
	for thumb := range sources {
		thumbs = append(thumbs, thumb)
	}
	sort.Strings(thumbs)
	for _, thumb := range thumbs {
		src := filepath.Join(imagesDir, sources[thumb])
		dst := filepath.Join(thumbsDir, thumb)
		fresh, err := upToDate(src, dst)
		if err != nil {
			return rep, err
		}
		if fresh {
			rep.kept++
			continue
		}
		tmp := dst + ".tmp"
		if err := encode(src, tmp); err != nil {
			_ = os.Remove(tmp)
			return rep, err
		}
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Remove(tmp)
			return rep, err
		}
		rep.built++
	}
	return rep, nil
}

// upToDate reports whether dst exists and is not older than src.
func upToDate(src, dst string) (bool, error) {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return false, err
	}
	dstInfo, err := os.Stat(dst)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !dstInfo.ModTime().Before(srcInfo.ModTime()), nil
}
