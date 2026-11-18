package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"path/filepath"

	"card-fight/internal/cards"
	"card-fight/internal/match"
	"card-fight/internal/mcpserver"
	"card-fight/internal/server"
)

// noopLauncher is replaced by the real agent launcher in a later task.
type noopLauncher struct{}

func (noopLauncher) Start(*match.Match) error   { return nil }
func (noopLauncher) Restart(*match.Match) error { return nil }

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	data := flag.String("data", "data", "data directory (cards/, decks/)")
	_ = flag.String("agent-dir", "agent", "agent working directory")
	runs := flag.String("runs", "runs", "directory for match logs")
	_ = flag.String("claude", "claude", "claude CLI binary")
	_ = flag.String("model", "sonnet", "agent model")
	_ = flag.String("effort", "high", "agent effort")
	flag.Parse()

	pool, err := cards.LoadPool(filepath.Join(*data, "cards"))
	if err != nil {
		log.Fatal(err)
	}
	decks, err := cards.LoadDecks(filepath.Join(*data, "decks"), pool)
	if err != nil {
		log.Fatal(err)
	}
	srv := server.New(server.Config{RunsDir: *runs}, pool, decks, noopLauncher{})
	defer srv.Close()
	srv.SetMCPHandler(mcpserver.Handler(srv.Match, lessonsStub{}))
	log.Printf("listening on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}

// lessonsStub is replaced by the file-backed implementation in a later task.
type lessonsStub struct{}

func (lessonsStub) Read() (string, error)   { return "", errors.New("lessons not configured") }
func (lessonsStub) Write(_, _ string) error { return errors.New("lessons not configured") }
