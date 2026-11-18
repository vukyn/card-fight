package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"card-fight/internal/agent"
	"card-fight/internal/cards"
	"card-fight/internal/mcpserver"
	"card-fight/internal/server"
)

// serverURL turns a listen address into a loopback URL the agent CLI can reach
// (the server only accepts loopback Host headers).
func serverURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr
	}
	switch host {
	case "", "0.0.0.0", "::", "localhost":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	data := flag.String("data", "data", "data directory (cards/, decks/)")
	agentDir := flag.String("agent-dir", "agent", "directory with strategy.md and lessons.md")
	runs := flag.String("runs", "runs", "directory for match logs")
	claudeBin := flag.String("claude", "claude", "claude CLI binary")
	model := flag.String("model", "sonnet", "agent model")
	effort := flag.String("effort", "high", "agent effort")
	flag.Parse()

	pool, err := cards.LoadPool(filepath.Join(*data, "cards"))
	if err != nil {
		log.Fatal(err)
	}
	decks, err := cards.LoadDecks(filepath.Join(*data, "decks"), pool)
	if err != nil {
		log.Fatal(err)
	}
	launcher := agent.NewLauncher(agent.Config{
		ClaudeBin: *claudeBin, Model: *model, Effort: *effort,
		AgentDir: *agentDir, ServerURL: serverURL(*addr),
	})
	srv := server.New(server.Config{RunsDir: *runs}, pool, decks, launcher)
	srv.SetMCPHandler(mcpserver.Handler(srv.Match, lessonsStub{}))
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
	srv.Close()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// lessonsStub is replaced by the file-backed implementation in a later task.
type lessonsStub struct{}

func (lessonsStub) Read() (string, error)   { return "", errors.New("lessons not configured") }
func (lessonsStub) Write(_, _ string) error { return errors.New("lessons not configured") }
