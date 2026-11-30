package main

import (
	"testing"
	"time"
)

func TestLoopbackURL(t *testing.T) {
	ok := map[string]string{
		"127.0.0.1:8080": "http://127.0.0.1:8080",
		"localhost:9":    "http://127.0.0.1:9",
		"[::1]:8080":     "http://[::1]:8080",
	}
	for addr, want := range ok {
		got, err := loopbackURL(addr)
		if err != nil || got != want {
			t.Errorf("loopbackURL(%q) = %q, %v; want %q", addr, got, err, want)
		}
	}
	for _, addr := range []string{":8080", "0.0.0.0:8080", "[::]:8080", "192.168.1.5:8080", "example.com:80", "127.0.0.1", "garbage"} {
		if got, err := loopbackURL(addr); err == nil {
			t.Errorf("loopbackURL(%q) = %q, want error", addr, got)
		}
	}
}

func TestAgentTurnTimeoutFlag(t *testing.T) {
	for _, d := range []time.Duration{0, time.Second, 90 * time.Second} {
		if err := checkAgentTurnTimeout(d); err != nil {
			t.Errorf("checkAgentTurnTimeout(%v) = %v", d, err)
		}
	}
	for _, d := range []time.Duration{-1, -time.Second, 500 * time.Millisecond, 999 * time.Millisecond} {
		if err := checkAgentTurnTimeout(d); err == nil {
			t.Errorf("checkAgentTurnTimeout(%v) accepted", d)
		}
	}
}
