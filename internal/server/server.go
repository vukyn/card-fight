// Package server serves the web UI, the REST API and the per-match WebSocket.
package server

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vukyn/card-fight/internal/auth"
	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/decks"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
	"github.com/vukyn/card-fight/internal/shop"
)

// Seats: the human always sits at seat 0, the agent at seat 1.
const (
	humanSeat = engine.PlayerID(0)
	agentSeat = engine.PlayerID(1)
)

// maxCreateBody caps the create-match request body; a real one is well under 1 KiB.
const maxCreateBody = 1 << 16

// AgentLauncher is implemented by the agent runner.
type AgentLauncher interface {
	Start(m *match.Match) error
	// Restart kills a running agent process (if any) and resumes its session.
	Restart(m *match.Match) error
	// Stop kills m's agent (play or review) with no review afterwards.
	Stop(m *match.Match) error
	// Busy reports whether m's agent still runs, including the post-game review.
	Busy(m *match.Match) bool
}

// ChatService is the banter chat (internal/chat.Service). It is separate from the
// AgentLauncher on purpose: chat never reaches the playing agent.
type ChatService interface {
	// Attach starts chat for a new match; Detach stops it.
	Attach(m *match.Match)
	Detach(m *match.Match)
	// Say records a player line and starts a reply, or refuses it (off, busy, capped,
	// empty or too long) without recording anything.
	Say(m *match.Match, text string) (match.ChatLine, error)
}

type Config struct {
	RunsDir string
	// ImagesDir holds card art, served by /cards/img/{file}, and its thumbnails in ImagesDir/thumbs,
	// served by /cards/img/thumbs/{file}; empty disables both routes' files.
	ImagesDir string
	// ArtDir holds the <card_id>.md art prompt records; /api/cards flags which exist. Empty disables.
	ArtDir string
	// EffectsDir holds the card effect scripts (.lua); GET /api/cards/{id}/script serves them. Empty disables.
	EffectsDir string
	// Meta is the series, rarity and printings of each card id; /api/cards lists it.
	Meta map[string]cards.CardMeta
	// Tokens are the cards effects summon; /api/cards lists them, flagged token.
	Tokens map[string]cards.Token
	// Limits lowers a card's copy limit (data/limits.yaml); /api/cards serves it as `limit` so the
	// deck builder stops where the server would refuse. Nil = every card at cards.MaxCopies.
	Limits cards.Limits
	// UI is the built React app (internal/web.FS() in production); nil serves no UI.
	UI fs.FS
	// Seed returns the shuffle seed for a new match; nil means time.Now().UnixNano().
	Seed func() int64
	// Ruleset is used for new matches; the zero value means engine.DefaultRuleset().
	Ruleset engine.Ruleset
	// AgentTurnTimeout is the agent's per-turn time limit (AGT-006); 0 = unlimited.
	AgentTurnTimeout time.Duration
	// Chat is the banter chat; nil switches chat off for every match.
	Chat ChatService
	// Packs is the pack catalog; nil means no packs (the list is empty, opening is 404).
	Packs *shop.Catalog
	// PackSource feeds the pack roll; nil means a PCG seeded from time.Now().UnixNano().
	// It is separate from Seed on purpose: opening never touches the match shuffle.
	PackSource rand.Source
	// Effects runs card effects in every new match; nil means no card has an effect.
	Effects engine.Effects
	// Auth owns accounts and sessions; it mounts /api/auth/* and gates every other
	// /api/ route and /ws/. nil disables both (tests only: cmd/arena always sets it).
	Auth *auth.Service
	// Collection keeps each account's cards and wallet; opening a pack saves to it
	// and GET /api/collection reads it. nil means opening saves nothing and the
	// route is absent (tests only: cmd/arena always sets it).
	Collection *collection.Service
	// Decks keeps each account's own decks: it mounts /api/my-decks*, lists them
	// in GET /api/decks as my:<id> and lets the human seat start with one. nil
	// means shipped decks only (tests only: cmd/arena always sets it).
	Decks *decks.Service
}

type Server struct {
	cfg      Config
	pool     map[string]engine.Card
	decks    map[string]cards.Deck
	launcher AgentLauncher

	packMu  sync.Mutex // guards packRng
	packRng *rand.Rand

	// createMu serialises match creation; it is taken before mu and held while an old
	// agent stops, so mu (every match lookup) is never held across that wait.
	createMu sync.Mutex
	mu       sync.Mutex
	matches  map[string]*match.Match
	current  *match.Match
	mcp      http.Handler
}

func New(cfg Config, pool map[string]engine.Card, decks map[string]cards.Deck, launcher AgentLauncher) *Server {
	if cfg.Seed == nil {
		cfg.Seed = func() int64 { return time.Now().UnixNano() }
	}
	if cfg.Ruleset == (engine.Ruleset{}) {
		cfg.Ruleset = engine.DefaultRuleset()
	}
	if cfg.PackSource == nil {
		cfg.PackSource = rand.NewPCG(uint64(time.Now().UnixNano()), 0x9e3779b97f4a7c15) // #nosec G404 -- simulated pack roll, not a security token
	}
	return &Server{cfg: cfg, pool: pool, decks: decks, launcher: launcher, packRng: rand.New(cfg.PackSource), matches: map[string]*match.Match{}}
}

// SetMCPHandler mounts h under /mcp/. Call before Handler().
func (s *Server) SetMCPHandler(h http.Handler) {
	s.mu.Lock()
	s.mcp = h
	s.mu.Unlock()
}

func (s *Server) Match(id string) *match.Match {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.matches[id]
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/decks", s.handleDecks)
	mux.HandleFunc("GET /api/cards", s.handleCards)
	mux.HandleFunc("GET /api/keywords", s.handleKeywords)
	mux.HandleFunc("GET /api/factions", s.handleFactions)
	mux.HandleFunc("GET /api/tags", s.handleTags)
	mux.HandleFunc("GET /api/counters", s.handleCounters)
	mux.HandleFunc("GET /api/cards/{id}/script", s.handleCardScript)
	mux.HandleFunc("GET /api/cards/{id}/art", s.handleCardArt)
	mux.HandleFunc("GET /cards/img/{file}", s.handleCardImage)
	mux.HandleFunc("GET /cards/img/thumbs/{file}", s.handleCardThumb)
	mux.HandleFunc("POST /api/matches", s.handleCreate)
	mux.HandleFunc("GET /api/packs", s.handlePacks)
	mux.HandleFunc("POST /api/packs/{id}/open", s.handleOpenPack)
	mux.HandleFunc("GET /ws/matches/{id}", s.handleWS)
	if s.cfg.Collection != nil {
		mux.HandleFunc("GET /api/collection", s.handleCollection)
	}
	if s.cfg.Decks != nil {
		mux.HandleFunc("GET /api/my-decks", s.handleMyDecks)
		mux.HandleFunc("POST /api/my-decks", s.handleCreateDeck)
		mux.HandleFunc("GET /api/my-decks/{id}", s.handleMyDeck)
		mux.HandleFunc("PUT /api/my-decks/{id}", s.handleUpdateDeck)
		mux.HandleFunc("DELETE /api/my-decks/{id}", s.handleDeleteDeck)
	}
	if s.cfg.Auth != nil {
		mux.HandleFunc("POST /api/auth/register", s.handleRegister)
		mux.HandleFunc("POST /api/auth/login", s.handleLogin)
		mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
		mux.HandleFunc("GET /api/auth/me", s.handleMe)
	}
	s.mu.Lock()
	if s.mcp != nil {
		mux.Handle("/mcp/", s.mcp)
	}
	s.mu.Unlock()
	mux.Handle("/", s.spaHandler())
	// Host check first, then the session gate, then the routes.
	return hostAllowList(s.requireSession(mux))
}

// spaHandler serves UI files, falling back to index.html for any other path.
// Paths owned by the API (/api/, /ws/, /mcp/, /cards/) that reach it are
// unknown routes: they get a JSON 404, never the app shell.
func (s *Server) spaHandler() http.Handler {
	ui := s.cfg.UI
	if ui == nil {
		ui = embed.FS{}
	}
	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean(r.URL.Path)
		for _, prefix := range []string{"/api/", "/ws/", "/mcp/", "/cards/"} {
			if strings.HasPrefix(p+"/", prefix) {
				writeError(w, http.StatusNotFound, codeNotFound, "not found")
				return
			}
		}
		if p != "/" {
			if info, err := fs.Stat(ui, strings.TrimPrefix(p, "/")); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFileFS(w, r, ui, "index.html")
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// handleDecks lists the shipped decks sorted by key, then the session user's
// own decks (sorted by name) as my:<id>, flagged mine.
func (s *Server) handleDecks(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Key    string `json:"key"`
		Name   string `json:"name"`
		NameEN string `json:"name_en,omitempty"`
		Mine   bool   `json:"mine,omitempty"`
	}
	out := []item{}
	for k, d := range s.decks {
		out = append(out, item{Key: k, Name: d.Name, NameEN: d.NameEN})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	if user, ok := userFrom(r.Context()); ok && s.cfg.Decks != nil {
		mine, err := s.cfg.Decks.List(r.Context(), user.ID)
		if err != nil {
			writeDeckError(w, err)
			return
		}
		for _, d := range mine {
			out = append(out, item{Key: myDeckPrefix + strconv.FormatInt(d.ID, 10), Name: d.Name, Mine: true})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, codeBadContentType, "content-type must be application/json")
		return
	}
	var req struct {
		HumanDeck string `json:"human_deck"`
		AgentDeck string `json:"agent_deck"`
		// Force replaces an unfinished match (or one whose review still runs):
		// its agent is stopped and the match closed (ruling R15).
		Force bool `json:"force"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateBody)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codeBodyTooLarge, "body too large")
			return
		}
		writeError(w, http.StatusBadRequest, codeBadJSON, "bad json")
		return
	}
	// The agent seat plays shipped decks only: an account deck key is unknown there.
	ad, ok := s.decks[req.AgentDeck]
	if !ok || strings.HasPrefix(req.AgentDeck, myDeckPrefix) {
		writeError(w, http.StatusBadRequest, codeUnknownDeck, "unknown deck")
		return
	}
	hd, status, refusal := s.resolveHumanDeck(r.Context(), req.HumanDeck)
	if status != 0 {
		writeErrorParams(w, status, refusal.Code, refusal.Error, refusal.Params)
		return
	}
	s.createMu.Lock()
	defer s.createMu.Unlock()
	if old := s.takeForced(w, req.Force); old == nil {
		return
	} else if old != noOld {
		// Outside mu: Stop may wait up to 10 s for the old agent, and match lookups (WS,
		// MCP) must not wait with it. The old match is already out of the map and closed
		// below, so a stop error only leaves a process the launcher could not reap.
		if err := s.launcher.Stop(old); err != nil {
			log.Printf("server: stop agent of replaced match %s: %v", old.ID, err)
		}
		old.Close()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var opts []engine.Option
	if s.cfg.Effects != nil {
		opts = append(opts, engine.WithEffects(s.cfg.Effects))
	}
	g, err := engine.New(s.cfg.Ruleset, [2][]engine.Card{hd.Cards, ad.Cards}, s.cfg.Seed(), opts...)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeMatchStartFailed, err.Error())
		return
	}
	base := time.Now().Format("20060102-150405")
	id := base
	// A match replaced by force leaves the map, so also skip ids whose run dir exists:
	// a new match must never reuse an old match's log.
	for n := 2; s.matches[id] != nil || runDirExists(filepath.Join(s.cfg.RunsDir, id)); n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	m, err := match.New(id, g, humanSeat, filepath.Join(s.cfg.RunsDir, id))
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeMatchStartFailed, err.Error())
		return
	}
	m.SetNamesVI(s.namesVI())
	m.SetAgentTurnTimeout(s.cfg.AgentTurnTimeout)
	// The agent reads and writes the lessons of its own deck and of the human deck's faction (AGT-019).
	m.SetLessonScopes(match.LessonScopes{AsDeck: req.AgentDeck, VsFaction: match.MainFaction(hd.Cards), VsDeck: req.HumanDeck})
	if err := s.launcher.Start(m); err != nil {
		m.Close()
		writeError(w, http.StatusInternalServerError, codeAgentStartFailed, "start agent: "+err.Error())
		return
	}
	if s.cfg.Chat != nil {
		s.cfg.Chat.Attach(m)
	} else {
		m.SetChatEnabled(false)
	}
	s.matches[id] = m
	s.current = m
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

var errNoMatch = errors.New("no such match")

// noOld is takeForced's "nothing to stop" answer (nil means the response was written).
var noOld = new(match.Match)

// takeForced decides, under mu, what happens to the current match before a create.
// It writes a 409 and returns nil when the create must not go on; it returns the
// current match when force replaces it (already out of the map and no longer current,
// its chat detached), for the caller to stop and close without holding mu; otherwise noOld.
func (s *Server) takeForced(w http.ResponseWriter, force bool) *match.Match {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.current
	if old == nil {
		return noOld
	}
	v, _ := old.View(humanSeat)
	busy := s.launcher.Busy(old)
	switch {
	case !v.Over && !force:
		writeError(w, http.StatusConflict, codeMatchRunning, "a match is already running")
		return nil
	case v.Over && busy && !force:
		writeError(w, http.StatusConflict, codeReviewRunning, "review đang chạy")
		return nil
	case !v.Over || busy: // forced
		if s.cfg.Chat != nil {
			s.cfg.Chat.Detach(old)
		}
		delete(s.matches, old.ID)
		s.current = nil
		return old
	}
	// Over and idle: the old match stays viewable, but its chat stops like on the forced
	// path, so a tab left on it cannot spend chat replies.
	if s.cfg.Chat != nil {
		s.cfg.Chat.Detach(old)
	}
	return noOld
}

func runDirExists(dir string) bool {
	_, err := os.Stat(dir)
	return err == nil
}

// Close stops chat and closes every match's log files.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.matches {
		if s.cfg.Chat != nil {
			s.cfg.Chat.Detach(m)
		}
		m.Close()
	}
}

// hostAllowList rejects requests whose Host header is not loopback (DNS-rebinding
// defence: a hostile page cannot reach the local API via a name that resolves to 127.0.0.1).
func hostAllowList(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Host
		if host, _, err := net.SplitHostPort(h); err == nil {
			h = host
		} else {
			h = strings.Trim(h, "[]") // bare "[::1]" or hostname without port
		}
		switch h {
		case "127.0.0.1", "localhost", "::1":
			next.ServeHTTP(w, r)
		default:
			http.Error(w, "forbidden host", http.StatusForbidden)
		}
	})
}

// namesVI maps each card id to its Vietnamese name, so a match hides a hidden card's name_vi
// like its English one (AGT-017). Cards and tokens without one are left out.
func (s *Server) namesVI() map[string]string {
	names := make(map[string]string, len(s.cfg.Meta)+len(s.cfg.Tokens))
	for id, meta := range s.cfg.Meta {
		if meta.NameVI != "" {
			names[id] = meta.NameVI
		}
	}
	for id, token := range s.cfg.Tokens { // a token on the field is public: its name must stay readable
		if token.NameVI != "" {
			names[id] = token.NameVI
		}
	}
	return names
}
