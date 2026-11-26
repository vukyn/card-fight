package effects

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"
)

// runCounting runs src under the real budget and returns the global n it left and the error.
func runCounting(t *testing.T, src string) (float64, error) {
	t.Helper()
	chunk, err := parse.Parse(strings.NewReader(src), "budget.lua")
	if err != nil {
		t.Fatal(err)
	}
	proto, err := lua.Compile(chunk, "budget.lua")
	if err != nil {
		t.Fatal(err)
	}
	L, cancel := start(proto)
	defer cancel()
	runErr := L.PCall(0, 0, nil)
	n, _ := L.GetGlobal("n").(lua.LNumber)
	return float64(n), runErr
}

// TestBudgetStopPointDeterministic: the same runaway script stops after the same amount of
// work on every run, which a wall-clock limit cannot promise.
func TestBudgetStopPointDeterministic(t *testing.T) {
	var first float64
	for i := range 3 {
		n, err := runCounting(t, "n = 0\nwhile true do n = n + 1 end")
		if err == nil || !strings.Contains(err.Error(), errBudgetExceeded.Error()) {
			t.Fatalf("run %d: err %v, want the budget error", i, err)
		}
		if n <= 0 || n >= instructionBudget {
			t.Fatalf("run %d: n = %v, want between 1 and the budget", i, n)
		}
		if i == 0 {
			first = n
		} else if n != first {
			t.Fatalf("run %d stopped at n = %v, run 0 at %v", i, n, first)
		}
	}
}

// TestBudgetUnderCompletes: a script well under the budget finishes; one over it is cut,
// including inside pcall.
func TestBudgetUnderCompletes(t *testing.T) {
	if n, err := runCounting(t, "n = 0\nfor i = 1, 200000 do n = n + 1 end"); err != nil || n != 200000 {
		t.Fatalf("under budget: n %v, err %v", n, err)
	}
	for _, src := range []string{
		"n = 0\nfor i = 1, 5000000 do n = n + 1 end",
		"n = 0\npcall(function() while true do n = n + 1 end end)\nwhile true do n = n + 1 end",
	} {
		if _, err := runCounting(t, src); err == nil || !strings.Contains(err.Error(), errBudgetExceeded.Error()) {
			t.Fatalf("over budget: err %v, want the budget error", err)
		}
	}
}

// TestBudgetContextCounts: Done() is open for exactly the budget, then closed with the budget error.
func TestBudgetContextCounts(t *testing.T) {
	b := newBudgetContext(t.Context(), 3)
	for i := range 3 {
		select {
		case <-b.Done():
			t.Fatalf("call %d closed early", i)
		default:
		}
	}
	select {
	case <-b.Done():
	default:
		t.Fatal("call 4 should be closed")
	}
	if b.Err() != errBudgetExceeded {
		t.Fatalf("Err = %v", b.Err())
	}
}

// TestLoadTopLevelBounded: a top-level infinite loop fails the load with the budget error.
func TestLoadTopLevelBounded(t *testing.T) {
	dir := writeScript(t, "s.lua", "while true do end\nfunction on_destroyed(ctx) end\n")
	_, err := Load(dir, probeMeta("s.lua"), probeTokens)
	if err == nil || !strings.Contains(err.Error(), errBudgetExceeded.Error()) {
		t.Fatalf("load err %v, want the budget error", err)
	}
}
