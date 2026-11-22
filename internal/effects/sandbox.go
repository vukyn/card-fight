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
	restrictString(L, L.GetGlobal(lua.StringLibName).(*lua.LTable))
	tableLib := L.GetGlobal(lua.TabLibName).(*lua.LTable)
	tableLib.RawSetString("concat", L.NewFunction(cappedConcat(tableLib.RawGetString("concat").(*lua.LFunction).GFunction)))
	return L
}

// stringWhitelist is all of the string library a script gets. find, match, gmatch,
// gsub (and gfind) are left out: gopher-lua's pattern matcher backtracks in Go without
// checking the call deadline, so one call can run for minutes. dump always errors.
var stringWhitelist = map[string]bool{
	"byte": true, "char": true, "len": true, "lower": true, "upper": true,
	"sub": true, "reverse": true, "rep": true, "format": true,
}

// restrictString cuts the string table down to stringWhitelist and caps rep and format.
// The same table is the strings' metatable __index, so ("x"):find is gone too.
func restrictString(L *lua.LState, strLib *lua.LTable) {
	var drop []lua.LValue
	strLib.ForEach(func(k, _ lua.LValue) {
		if name, ok := k.(lua.LString); !ok || !stringWhitelist[string(name)] {
			drop = append(drop, k)
		}
	})
	for _, k := range drop {
		strLib.RawSet(k, lua.LNil)
	}
	strLib.RawSetString("__index", strLib)
	strLib.RawSetString("rep", L.NewFunction(cappedRep))
	strLib.RawSetString("format", L.NewFunction(cappedFormat(L.GetGlobal(lua.StringLibName).(*lua.LTable).RawGetString("format"))))
}

// maxBuildBytes caps the result of every string-building library call (string.rep,
// string.format, table.concat). Each is one Go allocation that the call deadline cannot
// interrupt, so an uncapped one could exhaust the server's memory. The `..` operator is
// a VM instruction no cap can reach, so a script using it is rejected at load
// (rejectConcat in effects.go).
const maxBuildBytes = 64 << 10

// cappedRep is string.rep(s, n) with a result of at most maxBuildBytes; above it, a script error.
func cappedRep(L *lua.LState) int {
	str := L.CheckString(1)
	n := L.CheckInt(2)
	if n <= 0 || str == "" {
		L.Push(lua.LString(""))
		return 1
	}
	if n > maxBuildBytes/len(str) {
		L.RaiseError("string.rep: result longer than %d bytes", maxBuildBytes)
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

// cappedFormat wraps string.format. Before formatting it bounds the result from the
// format string and the arguments, so the allocation never exceeds maxBuildBytes:
// width and precision have at most 2 digits (as in Lua 5.1), and `*` and explicit
// argument indexes (`[n]`) are refused.
func cappedFormat(orig lua.LValue) lua.LGFunction {
	format := orig.(*lua.LFunction).GFunction
	return func(L *lua.LState) int {
		f := L.CheckString(1)
		bound := len(f)
		arg := 2
		for i := 0; i < len(f); i++ {
			if f[i] != '%' {
				continue
			}
			i++
			if i < len(f) && f[i] == '%' {
				continue
			}
			for i < len(f) && strings.IndexByte("-+ #0", f[i]) >= 0 {
				i++
			}
			digits := 0
			for i < len(f) && f[i] >= '0' && f[i] <= '9' {
				i, digits = i+1, digits+1
			}
			if i < len(f) && f[i] == '.' {
				i++
				prec := 0
				for i < len(f) && f[i] >= '0' && f[i] <= '9' {
					i, prec = i+1, prec+1
				}
				digits = max(digits, prec)
			}
			if digits > 2 || (i < len(f) && (f[i] == '*' || f[i] == '[')) {
				L.RaiseError("string.format: width or precision too long, or not a plain specifier")
			}
			if i >= len(f) {
				break
			}
			// Per specifier: the widest padding, room for Go's %!verb(type=...) wrappers,
			// and the argument's text times its worst expansion (%x doubles, %q escapes).
			grow := 1
			switch f[i] {
			case 'x', 'X':
				grow = 2
			case 'q':
				grow = 4
			}
			bound += 99 + 64
			if arg <= L.GetTop() {
				bound += grow * len(L.Get(arg).String())
			}
			arg++
			if bound > maxBuildBytes {
				break
			}
		}
		if bound > maxBuildBytes {
			L.RaiseError("string.format: result may exceed %d bytes", maxBuildBytes)
		}
		return format(L)
	}
}

// cappedConcat wraps table.concat: it sums the parts it would join (same range rules)
// and refuses a result longer than maxBuildBytes before anything is allocated.
func cappedConcat(concat lua.LGFunction) lua.LGFunction {
	return func(L *lua.LState) int {
		tbl := L.CheckTable(1)
		sep := L.OptString(2, "")
		i := max(L.OptInt(3, 1), 1)
		j := min(L.OptInt(4, tbl.Len()), tbl.Len())
		total := 0
		for k := i; k <= j; k++ {
			switch v := tbl.RawGetInt(k).(type) {
			case lua.LString:
				total += len(v)
			case lua.LNumber:
				total += len(v.String())
			default:
				return concat(L) // raises the usual "invalid value" error
			}
			if k > i {
				total += len(sep)
			}
			if total > maxBuildBytes {
				L.RaiseError("table.concat: result longer than %d bytes", maxBuildBytes)
			}
		}
		return concat(L)
	}
}
