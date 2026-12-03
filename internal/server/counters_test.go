package server

import (
	"io"
	"net/http"
	"testing"
)

func TestCountersRoute(t *testing.T) {
	ts := cardsServer(t, t.TempDir(), nil)
	resp, err := ts.Client().Get(ts.URL + "/api/counters")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	want := `[{"id":"growth","label":"Trưởng thành","label_en":"Growth"},{"id":"good","label":"Thiện","label_en":"Good"},{"id":"evil","label":"Ác","label_en":"Evil"},{"id":"bolt","label":"Lẫy","label_en":"Bolt"},{"id":"elixir","label":"Kim Đan","label_en":"Elixir"},{"id":"egg","label":"Trứng","label_en":"Egg"},{"id":"tribulation","label":"Nạn","label_en":"Tribulation"}]`
	if resp.StatusCode != http.StatusOK || string(body) != want+"\n" && string(body) != want {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestCountersRouteGated(t *testing.T) {
	_, ts, c := authServer(t)
	resp, err := c.Get(ts.URL + "/api/counters")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
