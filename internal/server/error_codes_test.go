package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// TestErrorCodesStable pins every code with its status and text. The UI's
// SERVER_ERROR_CODES mirrors this table: a code is never renamed or reused.
func TestErrorCodesStable(t *testing.T) {
	table := []struct {
		code, want string
		status     int
		text       string
	}{
		{codeNotLoggedIn, "not_logged_in", 401, "Chưa đăng nhập"},
		{codeBadCredentials, "bad_credentials", 401, "Sai tên đăng nhập hoặc mật khẩu"},
		{codeUsernameTaken, "username_taken", 409, "Tên đăng nhập đã có người dùng"},
		{codeInvalidUsername, "invalid_username", 400, "Tên đăng nhập 3–20 ký tự: chữ thường, số, _"},
		{codeInvalidPassword, "invalid_password", 400, "Mật khẩu 8–72 ký tự"},
		{codeServerError, "server_error", 500, "lỗi máy chủ"},
		{codeBadContentType, "bad_content_type", 415, "content-type must be application/json"},
		{codeBodyTooLarge, "body_too_large", 413, "body too large"},
		{codeBadJSON, "bad_json", 400, "bad json"},
		{codeNotFound, "not_found", 404, "not found"},
		{codeDeckNotFound, "deck_not_found", 404, "Không tìm thấy deck"},
		{codeDeckNameTaken, "deck_name_taken", 409, "Tên deck đã có"},
		{codeDeckBadName, "deck_bad_name", 400, "Tên deck 1–40 ký tự"},
		{codeTooManyCards, "too_many_cards", 400, "too many cards"},
		{codeDeckUnknownCard, "deck_unknown_card", 400, "Lá không tồn tại: %s"},
		{codeDeckBadCount, "deck_bad_count", 400, "%s: số lượng phải ≥ 1"},
		{codeDeckNoPrinting, "deck_no_printing", 400, "%s không có bản in %s"},
		{codeDeckTooSmall, "deck_too_small", 400, "Deck cần ít nhất %d lá (đang có %d)"},
		{codeDeckTooLarge, "deck_too_large", 400, "Deck tối đa %d lá (đang có %d)"},
		{codeDeckBanned, "deck_banned", 400, "%s bị cấm"},
		{codeDeckOverLimit, "deck_over_limit", 400, "%s: tối đa %d bản"},
		{codeDeckNotOwned, "deck_not_owned", 400, "%s (%s): bạn chỉ có %d bản"},
		{codeUnknownPack, "unknown_pack", 404, "unknown pack"},
		{codePackComingSoon, "pack_coming_soon", 409, "Gói sắp ra mắt"},
		{codeInsufficientFunds, "insufficient_funds", 402, "Không đủ tiền để mở gói"},
		{codePackSaveFailed, "pack_save_failed", 500, "không lưu được gói"},
		{codePackOpenFailed, "pack_open_failed", 500, "(the roll error's text)"},
		{codeCollectionReadFailed, "collection_read_failed", 500, "không đọc được bộ sưu tập"},
		{codeUnknownDeck, "unknown_deck", 400, "unknown deck"},
		{codeMatchRunning, "match_running", 409, "a match is already running"},
		{codeReviewRunning, "review_running", 409, "review đang chạy"},
		{codeMatchStartFailed, "match_start_failed", 400, "(the engine's or match's error text)"},
		{codeAgentStartFailed, "agent_start_failed", 500, "start agent: …"},
	}
	if len(table) != 33 {
		t.Fatalf("%d codes, want 33", len(table))
	}
	seen := map[string]bool{}
	for _, row := range table {
		if row.code != row.want {
			t.Errorf("constant %q, want %q", row.code, row.want)
		}
		if seen[row.code] {
			t.Errorf("duplicate code %q", row.code)
		}
		seen[row.code] = true
		if row.status < 400 || row.text == "" {
			t.Errorf("%s: bad row %d %q", row.code, row.status, row.text)
		}
	}
}

func decodeError(t *testing.T, body []byte) errorBody {
	t.Helper()
	var out errorBody
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	return out
}

func expectError(t *testing.T, name string, status int, body []byte, wantStatus int, code, text string) errorBody {
	t.Helper()
	got := decodeError(t, body)
	if status != wantStatus || got.Code != code || got.Error != text {
		t.Errorf("%s = %d %+v, want %d %s %q", name, status, got, wantStatus, code, text)
	}
	return got
}

func TestErrorBodiesCarryCode(t *testing.T) {
	// Auth family.
	_, ats, anon := authServer(t)
	resp, err := anon.Get(ats.URL + "/api/collection")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	resp.Body.Close()
	expectError(t, "unauthenticated", resp.StatusCode, buf.Bytes(), 401, "not_logged_in", "Chưa đăng nhập")

	post := func(c *http.Client, u, ct, body string) (int, []byte) {
		return deckDo(t, c, http.MethodPost, u, ct, body)
	}
	creds := `{"username":"bob","password":"` + fixturePassword + `"}`
	if st, b := post(anon, ats.URL+"/api/auth/register", "application/json", creds); st != 201 {
		t.Fatalf("register = %d %s", st, b)
	}
	st, b := post(anon, ats.URL+"/api/auth/login", "application/json", `{"username":"bob","password":"`+fixtureWrongPassword+`"}`)
	expectError(t, "wrong password", st, b, 401, "bad_credentials", "Sai tên đăng nhập hoặc mật khẩu")
	st, b = post(anon, ats.URL+"/api/auth/register", "application/json", creds)
	expectError(t, "taken", st, b, 409, "username_taken", "Tên đăng nhập đã có người dùng")
	st, b = post(anon, ats.URL+"/api/auth/login", "text/plain", creds)
	expectError(t, "content type", st, b, 415, "bad_content_type", "content-type must be application/json")

	// Decks family.
	e := deckServer(t)
	var lines []string
	for i := range 6 {
		lines = append(lines, fmt.Sprintf(`{"card_id":"m%d","printing":"normal","count":3}`, i))
	}
	lines = append(lines, `{"card_id":"m6","printing":"normal","count":1}`)
	st, b = post(e.alice, e.ts.URL+"/api/my-decks", "application/json",
		fmt.Sprintf(`{"name":"Short","cards":[%s]}`, strings.Join(lines, ",")))
	got := expectError(t, "19 cards", st, b, 400, "deck_too_small", "Deck cần ít nhất 20 lá (đang có 19)")
	if !reflect.DeepEqual(got.Params, map[string]any{"min": float64(20), "count": float64(19)}) {
		t.Errorf("params = %v", got.Params)
	}
	st, b = post(e.alice, e.ts.URL+"/api/matches", "application/json", `{"human_deck":"balanced","agent_deck":"my:1"}`)
	expectError(t, "agent my deck", st, b, 400, "unknown_deck", "unknown deck")

	// Packs family.
	_, pts, palice, _, _ := collectionServer(t, 2)
	st, b = post(palice, pts.URL+"/api/packs/fix/open", "application/json", "{}")
	expectError(t, "empty wallet", st, b, 402, "insufficient_funds", "Không đủ tiền để mở gói")
	_, cts, calice, _, _ := collectionServerWith(t, packYAML+"price: 2\ncoming_soon: true\n")
	st, b = post(calice, cts.URL+"/api/packs/fix/open", "application/json", "{}")
	expectError(t, "coming soon", st, b, 409, "pack_coming_soon", "Gói sắp ra mắt")

	// Match family: a second create while one runs.
	_, mts, _ := newTestServer(t)
	body := `{"human_deck":"balanced","agent_deck":"aggro"}`
	if st, b := post(mts.Client(), mts.URL+"/api/matches", "application/json", body); st != 200 {
		t.Fatalf("first create = %d %s", st, b)
	}
	st, b = post(mts.Client(), mts.URL+"/api/matches", "application/json", body)
	expectError(t, "second create", st, b, 409, "match_running", "a match is already running")
}

// No handler writes an error as a bare {"error": ...} map: every one goes through writeError.
func TestNoBareErrorBodies(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	bare := regexp.MustCompile(`map\[string\]string\{\s*"error":`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if bare.Match(src) {
			t.Errorf("%s writes a bare error map; use writeError", f)
		}
	}
}

var _ = httptest.NewServer
