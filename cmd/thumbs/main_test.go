package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// fakeEncoder records each call and writes a marker file instead of running cwebp.
type fakeEncoder struct{ calls []string }

func (f *fakeEncoder) encode(src, dst string) error {
	f.calls = append(f.calls, filepath.Base(src))
	return os.WriteFile(dst, []byte("thumb of "+filepath.Base(src)), 0o644)
}

func writeFile(t *testing.T, path, body string, mtime time.Time) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func TestRunBuildsMissingStaleAndRemovesOrphans(t *testing.T) {
	images := t.TempDir()
	thumbs := filepath.Join(images, "thumbs")
	if err := os.Mkdir(thumbs, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	recent := time.Now().Add(-1 * time.Hour)

	writeFile(t, filepath.Join(images, "fresh.webp"), "src", old)
	writeFile(t, filepath.Join(thumbs, "fresh.webp"), "kept", recent)
	writeFile(t, filepath.Join(images, "stale.png"), "src", recent)
	writeFile(t, filepath.Join(thumbs, "stale.webp"), "old thumb", old)
	writeFile(t, filepath.Join(images, "missing.jpg"), "src", old)
	writeFile(t, filepath.Join(thumbs, "orphan.webp"), "x", old)
	writeFile(t, filepath.Join(thumbs, "half.webp.tmp"), "x", old)
	writeFile(t, filepath.Join(images, "notes.txt"), "not art", old)

	enc := &fakeEncoder{}
	report, err := run(images, enc.encode)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(enc.calls)
	if want := []string{"missing.jpg", "stale.png"}; !reflect.DeepEqual(enc.calls, want) {
		t.Fatalf("encoded %v, want %v", enc.calls, want)
	}
	if got, want := listDir(t, thumbs), []string{"fresh.webp", "missing.webp", "stale.webp"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("thumbs = %v, want %v", got, want)
	}
	if body, _ := os.ReadFile(filepath.Join(thumbs, "fresh.webp")); string(body) != "kept" {
		t.Fatalf("fresh thumb was rewritten: %q", body)
	}
	if report.built != 2 || report.removed != 2 || report.kept != 1 {
		t.Fatalf("report = %+v", report)
	}

	// A second run has nothing to do.
	enc2 := &fakeEncoder{}
	report, err = run(images, enc2.encode)
	if err != nil {
		t.Fatal(err)
	}
	if len(enc2.calls) != 0 || report.built != 0 || report.removed != 0 || report.kept != 3 {
		t.Fatalf("second run: calls %v report %+v", enc2.calls, report)
	}
}

func TestRunCreatesThumbsDir(t *testing.T) {
	images := t.TempDir()
	writeFile(t, filepath.Join(images, "a.webp"), "src", time.Now())
	enc := &fakeEncoder{}
	if _, err := run(images, enc.encode); err != nil {
		t.Fatal(err)
	}
	if got := listDir(t, filepath.Join(images, "thumbs")); !reflect.DeepEqual(got, []string{"a.webp"}) {
		t.Fatalf("thumbs = %v", got)
	}
}

func TestRunRefusesSharedThumbName(t *testing.T) {
	images := t.TempDir()
	writeFile(t, filepath.Join(images, "a.webp"), "src", time.Now())
	writeFile(t, filepath.Join(images, "a.png"), "src", time.Now())
	enc := &fakeEncoder{}
	_, err := run(images, enc.encode)
	if err == nil || !strings.Contains(err.Error(), "a.webp") {
		t.Fatalf("err = %v", err)
	}
	if len(enc.calls) != 0 {
		t.Fatalf("encoded before refusing: %v", enc.calls)
	}
}

// A failed encode leaves no thumbnail behind, so the next run retries it.
func TestRunEncodeFailureLeavesNoThumb(t *testing.T) {
	images := t.TempDir()
	writeFile(t, filepath.Join(images, "a.webp"), "src", time.Now())
	failing := func(src, dst string) error {
		_ = os.WriteFile(dst, []byte("partial"), 0o644)
		return os.ErrInvalid
	}
	if _, err := run(images, failing); err == nil {
		t.Fatal("want error")
	}
	if got := listDir(t, filepath.Join(images, "thumbs")); len(got) != 0 {
		t.Fatalf("thumbs = %v", got)
	}
}

func TestCwebpArgs(t *testing.T) {
	got := cwebpArgs("in.webp", "out.tmp")
	want := []string{"-quiet", "-q", "75", "-m", "6", "-resize", "256", "0", "-metadata", "none", "in.webp", "-o", "out.tmp"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %v", got)
	}
}
