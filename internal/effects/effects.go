// Package effects runs card effects written as Lua scripts, inside a sandbox. It is the
// only package that imports gopher-lua; the engine sees it through engine.Effects.
package effects

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// callTimeout bounds every run of a script, at load and per hook call.
const callTimeout = 50 * time.Millisecond

// maxScriptBytes caps a script file.
const maxScriptBytes = 64 << 10

// hookDestroyed is the only trigger in v1. Each new trigger is a deliberate addition.
const hookDestroyed = "on_destroyed"

var knownHooks = []string{hookDestroyed}

// Runner implements engine.Effects with the compiled scripts of every card. It holds no
// Lua state: each call gets a fresh one, so nothing leaks between calls or matches,
// and one Runner serves every match.
type Runner struct {
	scripts map[string]script // card id -> its script
	logf    func(format string, args ...any)
}

type script struct {
	name  string
	proto *lua.FunctionProto
}

// Load compiles the script of every card in meta that has an effect. A script that is
// missing, does not compile, fails to run, defines no known hook or defines an unknown
// on_* function is an error naming the file.
func Load(dir string, meta map[string]cards.CardMeta) (*Runner, error) {
	r := &Runner{scripts: map[string]script{}, logf: log.Printf}
	ids := make([]string, 0, len(meta))
	for id, m := range meta {
		if m.Effect != nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return r, nil
	}
	slices.Sort(ids)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("effects: %w", err)
	}
	defer root.Close()
	compiled := map[string]*lua.FunctionProto{}
	for _, id := range ids {
		name := meta[id].Effect.Script
		proto, ok := compiled[name]
		if !ok {
			if proto, err = compile(root, name); err != nil {
				return nil, fmt.Errorf("effects: card %q: %s: %w", id, name, err)
			}
			compiled[name] = proto
		}
		r.scripts[id] = script{name: name, proto: proto}
	}
	return r, nil
}

// compile reads name through root (which refuses any path leaving the directory),
// compiles it and checks its hooks by running it once in the sandbox.
func compile(root *os.Root, name string) (*lua.FunctionProto, error) {
	if !cards.ValidScriptName(name) {
		return nil, errors.New("not a bare .lua file name")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	src, err := io.ReadAll(io.LimitReader(f, maxScriptBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > maxScriptBytes {
		return nil, fmt.Errorf("larger than %d bytes", maxScriptBytes)
	}
	chunk, err := parse.Parse(bytes.NewReader(src), name)
	if err != nil {
		return nil, err
	}
	proto, err := lua.Compile(chunk, name)
	if err != nil {
		return nil, err
	}
	// Before anything runs: a script with `..` must not even run its top level.
	if err := rejectConcat(proto); err != nil {
		return nil, err
	}
	return proto, checkHooks(proto)
}

// rejectConcat refuses any OP_CONCAT (the `..` operator) in proto or a nested function.
// `..` is a VM instruction that no cap can reach: a doubling loop allocated 1-2 GiB
// before the deadline stopped it. Without it, every string a script builds goes
// through a capped builder (string.rep, string.format, table.concat).
func rejectConcat(proto *lua.FunctionProto) error {
	for pc, inst := range proto.Code {
		// The opcode is the top 6 bits (gopher-lua v1.1.2 opcode.go, opGetOpCode).
		if int(inst>>26) == lua.OP_CONCAT {
			line := 0
			if pc < len(proto.DbgSourcePositions) {
				line = proto.DbgSourcePositions[pc]
			}
			return fmt.Errorf("line %d: the `..` operator is not allowed (use string.format)", line)
		}
	}
	for _, nested := range proto.FunctionPrototypes {
		if err := rejectConcat(nested); err != nil {
			return err
		}
	}
	return nil
}

// checkHooks runs the script's top level and inspects the global functions it defined.
func checkHooks(proto *lua.FunctionProto) error {
	L, cancel := start(proto)
	defer cancel()
	if err := L.PCall(0, 0, nil); err != nil {
		return err
	}
	found := false
	var err error
	L.G.Global.ForEach(func(k, v lua.LValue) {
		key, ok := k.(lua.LString)
		if !ok || !strings.HasPrefix(string(key), "on_") || err != nil {
			return
		}
		if !slices.Contains(knownHooks, string(key)) {
			err = fmt.Errorf("unknown hook %q (known: %s)", key, strings.Join(knownHooks, ", "))
			return
		}
		if _, isFn := v.(*lua.LFunction); !isFn {
			err = fmt.Errorf("hook %q is not a function", key)
			return
		}
		found = true
	})
	if err == nil && !found {
		err = fmt.Errorf("defines no hook (known: %s)", strings.Join(knownHooks, ", "))
	}
	return err
}

// start returns a fresh sandbox under the call deadline with proto pushed, ready for
// PCall(0, 0). cancel releases both.
func start(proto *lua.FunctionProto) (*lua.LState, func()) {
	ctx, cancelCtx := context.WithTimeout(context.Background(), callTimeout)
	L := newState()
	L.SetContext(ctx)
	L.Push(L.NewFunctionFromProto(proto))
	return L, func() {
		L.Close()
		cancelCtx()
	}
}

// Handles reports whether cardID has a loaded script; the engine fires effects only then.
// A nil Runner handles nothing, so a typed nil in engine.Effects cannot panic.
func (r *Runner) Handles(cardID string) bool {
	if r == nil {
		return false
	}
	_, ok := r.scripts[cardID]
	return ok
}

// OnDestroyed runs the destroyed card's on_destroyed hook, if it has one. A script error
// or the deadline stops the effect; draws it made stand, the error is logged with the
// card id, and the match goes on.
func (r *Runner) OnDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	if r == nil {
		return
	}
	s, ok := r.scripts[card.ID]
	if !ok {
		return
	}
	if err := r.call(s, hookDestroyed, func(L *lua.LState) lua.LValue { return newCtx(L, api, owner, card) }); err != nil {
		r.logf("effects: card %q (%s) %s: %v", card.ID, s.name, hookDestroyed, err)
	}
}

// call runs s's top level, then its hook with the ctx from mkCtx, in one fresh state
// under one deadline. A script without the hook does nothing.
func (r *Runner) call(s script, hook string, mkCtx func(*lua.LState) lua.LValue) (err error) {
	defer func() {
		if rec := recover(); rec != nil { // never let a script take the server down
			err = fmt.Errorf("panic: %v", rec)
		}
	}()
	L, cancel := start(s.proto)
	defer cancel()
	if err := L.PCall(0, 0, nil); err != nil {
		return err
	}
	fn, ok := L.GetGlobal(hook).(*lua.LFunction)
	if !ok {
		return nil
	}
	L.Push(fn)
	L.Push(mkCtx(L))
	return L.PCall(1, 0, nil)
}
