package effects

import (
	"math"
	"strings"

	lua "github.com/yuin/gopher-lua"

	"github.com/vukyn/card-fight/internal/engine"
)

// The sandbox. Widening any of it (a library, a global, the host API) needs an owner
// decision: see "Card effects run in a Lua sandbox" in CLAUDE.md.

// openLibs are the only libraries a script gets. os, io, package, debug, channel and
// coroutine are never opened.
var openLibs = []struct {
	name string
	fn   lua.LGFunction
}{
	{lua.BaseLibName, lua.OpenBase},
	{lua.TabLibName, lua.OpenTable},
	{lua.StringLibName, lua.OpenString},
	{lua.MathLibName, lua.OpenMath},
}

// removedGlobals are base functions that reach files, load code, expose the runtime or
// print to the server's stdout. _printregs is gopher-lua's register dump.
var removedGlobals = []string{
	"dofile", "loadfile", "load", "loadstring", "require", "module", "collectgarbage",
	"getfenv", "setfenv", "newproxy", "print", "_printregs",
}

// removedMath keeps randomness out, so a seed still replays a match exactly.
var removedMath = []string{"random", "randomseed"}

// maxDraw caps ctx.draw's n; the engine caps it too.
const maxDraw = 5

// newState returns a fresh state with only the sandbox libraries. gopher-lua's call
// stack and registry keep their default fixed sizes (no growth).
func newState() *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	for _, lib := range openLibs {
		L.Push(L.NewFunction(lib.fn))
		L.Push(lua.LString(lib.name))
		L.Call(1, 0)
	}
	for _, name := range removedGlobals {
		L.SetGlobal(name, lua.LNil)
	}
	mathLib := L.GetGlobal(lua.MathLibName).(*lua.LTable)
	for _, name := range removedMath {
		mathLib.RawSetString(name, lua.LNil)
	}
	// The string table is also the strings' metatable __index, so ("x"):rep(n) uses it too.
	L.GetGlobal(lua.StringLibName).(*lua.LTable).RawSetString("rep", L.NewFunction(cappedRep))
	return L
}

// maxRepBytes caps string.rep's result. One rep is one Go allocation that the call
// deadline cannot interrupt, so an uncapped rep could exhaust the server's memory.
const maxRepBytes = 64 << 10

// cappedRep is string.rep(s, n) with a result of at most maxRepBytes; above it, a script error.
func cappedRep(L *lua.LState) int {
	str := L.CheckString(1)
	n := L.CheckInt(2)
	if n <= 0 || str == "" {
		L.Push(lua.LString(""))
		return 1
	}
	if n > maxRepBytes/len(str) {
		L.RaiseError("string.rep: result longer than %d bytes", maxRepBytes)
	}
	L.Push(lua.LString(strings.Repeat(str, n)))
	return 1
}

// newCtx builds the hook's ctx: the owner seat, a fresh copy of the card (writing to it
// changes nothing, since nothing reads it back) and draw, the only action.
func newCtx(L *lua.LState, api engine.EffectAPI, owner engine.PlayerID, card engine.Card) *lua.LTable {
	c := L.NewTable()
	c.RawSetString("id", lua.LString(card.ID))
	c.RawSetString("name", lua.LString(card.Name))
	c.RawSetString("atk", lua.LNumber(card.ATK))
	c.RawSetString("def", lua.LNumber(card.DEF))

	ctx := L.NewTable()
	ctx.RawSetString("owner", lua.LNumber(owner))
	ctx.RawSetString("card", c)
	ctx.RawSetString("draw", L.NewFunction(func(L *lua.LState) int {
		if L.GetTop() != 2 {
			L.RaiseError("draw(player, n) takes exactly 2 arguments, got %d", L.GetTop())
		}
		p := intArg(L, 1, "player", 0, 1)
		n := intArg(L, 2, "n", 1, maxDraw)
		L.Push(lua.LNumber(api.Draw(engine.PlayerID(p), n)))
		return 1
	}))
	return ctx
}

// intArg returns argument i as an integer in [lo, hi], or raises a script error.
func intArg(L *lua.LState, i int, name string, lo, hi int) int {
	v, ok := L.Get(i).(lua.LNumber)
	f := float64(v)
	// Compare as floats: converting a huge or NaN float to int is not defined.
	if !ok || f != math.Trunc(f) || f < float64(lo) || f > float64(hi) {
		L.RaiseError("draw: %s must be an integer from %d to %d, got %s", name, lo, hi, L.Get(i).String())
	}
	return int(f)
}
