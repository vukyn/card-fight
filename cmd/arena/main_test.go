package main

import "testing"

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
