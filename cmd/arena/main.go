package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/vukyn/card-fight/internal/agent"
	"github.com/vukyn/card-fight/internal/auth"
	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/chat"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/decks"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/mcpserver"
	"github.com/vukyn/card-fight/internal/server"
	"github.com/vukyn/card-fight/internal/shop"
	"github.com/vukyn/card-fight/internal/store"
	"github.com/vukyn/card-fight/internal/web"
)

// loopbackURL checks that addr listens on loopback only and returns the URL the
// agent CLI uses to reach it. The MCP endpoint has no token, so listening on a LAN
// interface (or all interfaces: "", 0.0.0.0, ::) would expose the game; it is refused.
func loopbackURL(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("listen address %q: %w", addr, err)
	}
	switch host {
	case "localhost":
		host = "127.0.0.1"
	case "127.0.0.1", "::1":
	default:
		return "", fmt.Errorf("listen address %q is not loopback: host must be 127.0.0.1, localhost or ::1 (the MCP endpoint has no auth)", addr)
	}
	return "http://" + net.JoinHostPort(host, port), nil
}

// checkAgentTurnTimeout refuses a negative or sub-second -agent-turn-timeout (0 = unlimited);
// a sub-second value is refused rather than rounded, since the prompt counts whole seconds.
func checkAgentTurnTimeout(d time.Duration) error {
	if d < 0 || (d > 0 && d < time.Second) {
		return fmt.Errorf("-agent-turn-timeout must be 0 (unlimited) or at least 1s, got %v", d)
	}
	return nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	data := flag.String("data", "data", "data directory (cards/, decks/, packs/)")
	agentDir := flag.String("agent-dir", "agent", "directory with strategy.md and the lessons/ files")
	runs := flag.String("runs", "runs", "directory for match logs")
	claudeBin := flag.String("claude", "claude", "claude CLI binary")
	model := flag.String("model", "sonnet", "agent model")
	effort := flag.String("effort", "high", "agent effort")
	chatOn := flag.Bool("chat", true, "banter chat with a separate, sandboxed chat Claude (one haiku call per reply)")
	chatModel := flag.String("chat-model", "haiku", "chat Claude model")
	state := flag.String("state", "state", "directory for the SQLite database (accounts and sessions)")
	agentTurnTimeout := flag.Duration("agent-turn-timeout", 0, "per-turn time limit for the agent, 0 = unlimited")
	flag.Parse()
	if err := checkAgentTurnTimeout(*agentTurnTimeout); err != nil {
		fmt.Fprintln(os.Stderr, "arena:", err)
		os.Exit(2)
	}

	url, err := loopbackURL(*addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "arena:", err)
		os.Exit(2)
	}

	pool, meta, tokens, err := cards.LoadPool(filepath.Join(*data, "cards"))
	if err != nil {
		log.Fatal(err)
	}
	limits, err := cards.LoadLimits(filepath.Join(*data, "limits.yaml"), pool)
	if err != nil {
		log.Fatalf("limits: %v", err)
	}
	shipped, err := cards.LoadDecks(filepath.Join(*data, "decks"), pool, meta, limits)
	if err != nil {
		log.Fatal(err)
	}
	runner, err := effects.Load(filepath.Join(*data, "cards", "effects"), meta, tokens)
	if err != nil {
		log.Fatal(err)
	}
	runner.SetCards(pool) // ctx.create_card copies from the pool (EFX-065)
	series, err := cards.LoadSeries(filepath.Join(*data, "cards"))
	if err != nil {
		log.Fatal(err)
	}
	packs, err := shop.LoadPacks(filepath.Join(*data, "packs"), meta, series...)
	if err != nil {
		log.Fatal(err)
	}
	db, err := store.Open(*state)
	if err != nil {
		log.Fatalf("state: %v", err)
	}
	defer db.Close()
	launcher := agent.NewLauncher(agent.Config{
		ClaudeBin: *claudeBin, Model: *model, Effort: *effort,
		AgentDir: *agentDir, ServerURL: url,
	})
	col := collection.New(db)
	authSvc := auth.New(db)
	authSvc.OnRegister = col.GrantStarter // a new account starts with collection.StarterBalance (COL-007)
	cfg := server.Config{
		RunsDir:          *runs,
		AgentTurnTimeout: *agentTurnTimeout,
		ImagesDir:        filepath.Join(*data, "cards", "images"),
		ArtDir:           filepath.Join(*data, "cards", "art"),
		EffectsDir:       filepath.Join(*data, "cards", "effects"),
		Meta:             meta,
		Limits:           limits,
		Tokens:           tokens,
		Packs:            packs,
		UI:               web.FS(),
		Effects:          runner,
		Auth:             authSvc,
		Collection:       col,
		Decks:            decks.New(db, pool, meta, limits, col),
	}
	var chatService *chat.Service
	if *chatOn {
		chatService = chat.NewService(chat.Options{Runner: chat.CLIRunner{Bin: *claudeBin, Model: *chatModel}})
		cfg.Chat = chatService
	}
	srv := server.New(cfg, pool, shipped, launcher)
	srv.SetMCPHandler(mcpserver.Handler(srv.Match, agent.ScopedLessons{Dir: *agentDir}))
	hs := &http.Server{Addr: *addr, Handler: srv.Handler()}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	log.Printf("listening on http://%s", *addr)
	err = hs.ListenAndServe()
	launcher.Close() // kill agent processes before closing match logs
	if chatService != nil {
		chatService.Close() // cancel chat calls before closing chat logs
	}
	srv.Close()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
