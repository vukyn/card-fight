package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func cardsServer(t *testing.T, imagesDir string, images map[string]string) *httptest.Server {
	t.Helper()
	pool := map[string]engine.Card{
		"wolf":  {ID: "wolf", Name: "Wolf", ATK: 3, DEF: 2},
		"alpha": {ID: "alpha", Name: "Alpha", ATK: 1, DEF: 1},
	}
	s := New(Config{RunsDir: t.TempDir(), ImagesDir: imagesDir, Images: images}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.Close)
	return ts
}

func TestCardsEndpoint(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), map[string]string{"wolf": "wolf.webp"})
	resp, err := http.Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || len(out) != 2 || out[0]["id"] != "alpha" || out[1]["id"] != "wolf" {
		t.Fatalf("status=%d out=%v", resp.StatusCode, out)
	}
	if _, has := out[0]["image"]; has {
		t.Fatalf("alpha must have no image key: %v", out[0])
	}
	if out[1]["image"] != "/cards/img/wolf.webp" || out[1]["atk"] != float64(3) || out[1]["def"] != float64(2) || out[1]["name"] != "Wolf" {
		t.Fatalf("wolf = %v", out[1])
	}
}

func TestCardImageRoute(t *testing.T) {
	root := t.TempDir()
	imagesDir := filepath.Join(root, "images")
	if err := os.Mkdir(imagesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wolf := []byte("RIFFwolfbytes")
	if err := os.WriteFile(filepath.Join(imagesDir, "wolf.webp"), wolf, 0o644); err != nil {
		t.Fatal(err)
	}
	secret := []byte("TOPSECRET")
	if err := os.WriteFile(filepath.Join(root, "secret.png"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	// a symlink inside the dir pointing outside must not escape either
	if err := os.Symlink(filepath.Join(root, "secret.png"), filepath.Join(imagesDir, "link.png")); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, nil)

	cases := []struct {
		name, path string
		want       int
	}{
		{"ok", "wolf.webp", 200},
		{"missing", "missing.webp", 404},
		{"dotdot", "../secret.png", 404},
		{"slash", "a/b.png", 404},
		{"encoded dotdot", "%2e%2e%2fsecret.png", 404},
		{"encoded backslash", "..%5Csecret.png", 404},
		{"bad ext", "x.svg", 404},
		{"no stem", ".png", 404},
		{"empty", "", 404},
		{"symlink escape", "link.png", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, err := http.Get(ts.URL + "/cards/img/" + c.path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != c.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, c.want)
			}
			if string(body) == string(secret) {
				t.Fatal("secret leaked")
			}
			if c.want == 200 {
				if string(body) != string(wolf) {
					t.Fatalf("body = %q", body)
				}
				if resp.Header.Get("Cache-Control") != "no-cache" {
					t.Fatalf("cache-control = %q", resp.Header.Get("Cache-Control"))
				}
			}
		})
	}

	req, _ := http.NewRequest("GET", ts.URL+"/cards/img/wolf.webp", nil)
	req.Host = "evil.com"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("evil host status = %d", resp.StatusCode)
	}
}

// A file name with a space is a valid bare name: the listed URL is escaped and
// the route serves the file at that URL.
func TestCardImageNameWithSpace(t *testing.T) {
	imagesDir := t.TempDir()
	art := []byte("RIFFbigwolf")
	if err := os.WriteFile(filepath.Join(imagesDir, "big wolf.webp"), art, 0o644); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, map[string]string{"wolf": "big wolf.webp"})
	resp, err := http.Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	err = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	img, _ := out[1]["image"].(string)
	if img != "/cards/img/big%20wolf.webp" {
		t.Fatalf("image = %q", img)
	}
	resp, err = http.Get(ts.URL + img)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(body) != string(art) {
		t.Fatalf("status = %d body = %q", resp.StatusCode, body)
	}
}
