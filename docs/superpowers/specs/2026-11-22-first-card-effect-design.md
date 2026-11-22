# Card Fight: the first card effect, in Lua (`EFX-001`, first slice of `EFX-002`)

Date: 2026-11-22. The owner approved the effect, the empty-deck rule and the Lua approach in conversation. TODO: `EFX-001`, `EFX-002`.

## Purpose

Cards today are only `name/atk/def`. The owner wants the first card effect:

> **Goblin Scout: "Khi bị phá: rút 1 lá."** When it is destroyed, its owner draws 1 card.

This is also the first slice of the effect system (`EFX-001` chose the language, `EFX-002` covers effects and Spell/Trap). It must therefore leave a system that later effects grow into, not a special case.

Goblin Scout is a weak card (ATK 2 / DEF 1, common). The effect makes it worth trading away.

## Goals

- Goblin Scout's owner draws 1 card when it is destroyed, by any cause.
- The effect is written as a **Lua script** in the card data, run by the engine in a sandbox.
- Both seats play with it:
  - the human sees the effect text on the card and a log line when it fires;
  - the agent sees the effect text in every card it can see, and its prompt explains `text`.
- Hidden information holds: the opponent learns that a card was drawn, never which one.

## Non-goals

- Spell/Trap cards, targeting, choices, costs, other triggers. They stay in `EFX-002`.
- Effects that read or change anything beyond "draw for a player".
- A visual animation for the effect beyond the log line and the existing draw.

## Anti-goals

- A script that can read files, the network, the clock, randomness, or another player's hidden cards.
- A script that can hang or crash the server, or break the deterministic replay of a match from its seed.
- Effect text that claims something the script does not do, with nothing to catch it.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| A. Declarative YAML (`on: destroyed, do: draw`) + a small Go runner; text generated from the declaration | Smallest; text can never drift; but each new kind of effect needs Go code | no |
| B. Hard-coded Go per card id | Fastest for one card; postpones `EFX-001`; every card edits engine code | no |
| **C. Lua via `gopher-lua`** | Most expressive: new effects are data, not engine code. Needs a sandbox, a host API, and hand-written text | **owner chose** |

## Decided with the owner

- **The effect:** "Khi bị phá: rút 1 lá." Its owner draws 1.
- **Empty deck:** if the owner's deck is empty when the effect draws, **nothing is drawn and nobody loses**. This differs on purpose from the Draw phase, where an empty deck loses.
- **Language:** Lua (`github.com/yuin/gopher-lua`, pure Go, Lua 5.1).

## Design

### Card data

A card may carry an `effect`:

```yaml
  - id: goblin_scout
    ...
    effect:
      script: goblin_scout.lua
      text: "Khi bị phá: rút 1 lá."
```

- **`script`:** a bare file name under `data/cards/effects/`, `.lua` only, with the same file-name rules as images. It is opened through `os.Root`.
- **`text`:** the Vietnamese effect text. It is required whenever there is a script, and it is what players and the agent read. Lua cannot generate it, so it is hand-written; the anti-drift guard is a test per scripted card (below).
- A card without `effect` behaves exactly as today. Strict decoding (`KnownFields`) still applies.

### Script shape and host API (v1)

A script defines hook functions named after triggers. v1 has exactly one trigger:

```lua
-- data/cards/effects/goblin_scout.lua
function on_destroyed(ctx)
  ctx.draw(ctx.owner, 1)
end
```

- **Triggers v1:** `on_destroyed(ctx)` runs right after the card leaves the field for the discard, inside `destroy`. Every cause of destruction goes through `destroy`, including a tie that destroys both cards.
- **`ctx` v1:**
  - `ctx.owner`: the seat (0 or 1) that owned the destroyed card.
  - `ctx.card`: a read-only table `{id, name, atk, def}` describing the card itself.
  - `ctx.draw(player, n)`:
    - draws up to `n` cards (1 ≤ n ≤ 5) for `player`, one at a time through the engine's normal draw;
    - it stops when the deck is empty, without losing;
    - it returns the number actually drawn;
    - any other argument is a script error.
- **The API is a narrow, explicit surface.** Scripts never get engine state, other hands, deck order, or the RNG; every action goes through engine functions that emit events. Each new trigger or API function later is a deliberate addition to this list.
- **Load-time checks:**
  - every script compiles;
  - each script defines at least one known hook;
  - a global function whose name starts with `on_` but is not a known hook (a typo such as `on_destroy`) is an error naming the file;
  - errors stop startup, like other card-data errors.

### Sandbox

- **Libraries:** a fresh `lua.LState` per hook call, with only `base`, `table`, `string` and `math` opened.
- **Removed from `base`:** `dofile`, `loadfile`, `load`, `loadstring`, `require`, `module`, `collectgarbage`, `getfenv`, `setfenv`, `newproxy`, `print`.
- **Removed from `math`:** `math.random` and `math.randomseed`.
- **Never opened:** `os`, `io`, `package`, `debug`, `channel`, `coroutine`.
- **Limits:**
  - each call runs under a context deadline (e.g. 50 ms);
  - call stack and registry stay at gopher-lua's small fixed sizes;
  - a runaway loop is cut off.
- **Compiled once:** scripts are compiled to `*lua.FunctionProto` at load, and each call loads the proto into its fresh state. No state leaks between calls or between matches.
- **Runtime errors:**
  - if a hook errors or hits the deadline, that effect does nothing more and the match continues;
  - actions it took before the error stand, since they are already events;
  - the error is logged server-side with the card id.

  A test proves the match keeps going.

### Engine

- **No new dependency in the engine.** `internal/engine` defines a small interface, and a new package `internal/effects` implements it with gopher-lua. The engine stays pure.
  - Sketch of the interface: `Effects.OnDestroyed(api EffectAPI, owner PlayerID, card Card)`.
  - `EffectAPI` exposes only `Draw(p, n) int`.
- **New engine pieces:**
  - `engine.New` takes the effects runner as an option, defaulting to none. A test with no runner behaves exactly as today.
  - `engine.Card` gains `Text string json:"text,omitempty"`. Unlike `Printing`, it is rules text: **both seats and the agent see it** wherever they see the card. Hidden cards stay hidden as today.
  - A new event `effect`, with `Card` set to the card and `Detail` set to the trigger name (`destroyed`), is emitted before the hook's actions. The log can then say whose effect fired, and the draws follow it.
- **Ordering:**
  - the effect fires inside `destroy`, before the rest of the attack resolves (damage);
  - in a tie, both cards are destroyed in the existing order (defender, then attacker), and each effect fires as its card is destroyed;
  - if the game is already over, no effect fires.
- **Determinism:** scripts get no randomness and no clock, so a seed still reproduces a match exactly.
- **Hand limit:** a draw during the opponent's turn may push a hand above 5. The limit is still checked only at the owner's own End phase, as today.

### Agent

- MCP results already carry `Card`, so `text` reaches the agent through `View`/`ViewEvents` unchanged. `StripPrinting` keeps `text`.
- `claude.md.tmpl` gains a short rule: a card may have `text` describing its effect; the engine applies it automatically; for example, a card with "Khi bị phá: rút 1 lá." gives its owner a card when destroyed, and nothing when the deck is empty.
- `BuildArgs` and the sandbox flags do not change.

### API and UI

- `GET /api/cards` adds `text` to each card that has one.
- **Card faces:** `CardFace` already has an effect-text slot (`effectText`), shown only at `detail` size. It now receives the card's `text`. Every printing shows it.
- **Log:** an `effect` event reads `Hiệu ứng <tên lá>: <text>`. The draw that follows is logged as usual, and the opponent's draw stays hidden.
- No new board animation in this item.

### Docs and TODO

- `CLAUDE.md` gains an invariant for the Lua sandbox: the removed libraries and functions, the deadline, a fresh state per call, and the narrow API. Widening it needs an owner decision, like the agent sandbox.
- `docs/HowToPlay.md` gains a short "Hiệu ứng" section. `docs/TECHNICAL_OVERVIEW.md` covers `internal/effects`. The README notes `data/cards/effects/`.
- `TODO.md`:
  - `EFX-001` closes, with Lua chosen;
  - `EFX-002` stays open for Spell/Trap, more triggers and choices, and its text notes that the first effect has shipped.

## Constraints

- **Invariants stay:**
  - loopback and the Host allowlist;
  - the agent sandbox, unchanged;
  - hidden information (`TestNoLeakAcrossTools` stays green, and a new test checks the effect's draw is hidden from the opponent in both the WS and the MCP views);
  - the deterministic shuffle (a new test replays a match where Goblin Scout dies and gets the same log twice for the same seed);
  - file permissions.
- **Tests that must exist:**
  - Goblin Scout destroyed draws 1 for its owner, in each case:
    - attacked while in Defense;
    - attacked while in Attack;
    - attacking into a stronger card;
    - a tie.
  - An empty deck draws 0, and the game is not over.
  - Two Goblins destroyed in a tie each draw for their owner.
  - Sandbox:
    - a script calling `os.exit`, `io.open`, `require` or `load` fails to load or errors;
    - `math.random` is absent;
    - an infinite loop is cut by the deadline and the match continues.
  - Load errors: a misnamed hook, a missing `text`, a script path with `/` or `..`, and a non-`.lua` file.
  - **Anti-drift guard:** Goblin Scout's text is asserted against its observed behaviour, in a test that loads the real data and plays a destruction.
- **Gates:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.
- **No inline keyframes** in Chakra; the copy is Vietnamese.

## My calls after the builder check (the owner can override them)

- **`text` without a script** is a load error. In v1, every effect a card claims must be executed by a script, which keeps text from promising behaviour nothing performs.
- **`ctx.card` is a fresh copy** of `{id, name, atk, def}` built for each call. Writing to it changes nothing in the engine, because the engine never reads it back.
- **The game-over guard** ("no effect fires once the game is over") cannot trigger today, since `destroy` always runs before `damage`. It is kept as a cheap guard for future triggers.
- **Wiring:**
  - `cmd/arena` loads the scripts with the cards and passes the runner to every match through `server.Config`, then into `match`/`engine.New`;
  - tests that build games directly pass nothing and get no effects.

## Left to the builder

- The exact deadline value and the gopher-lua options.
- How the per-call state is pooled, if at all.
- The internal names in `internal/effects`.
- The log wording beyond the fixed prefix `Hiệu ứng`.

## Out of scope

- Spell/Trap, targets, choices, costs and other triggers (`EFX-002`).
- Effect animations.
- Effects on the agent's deck building.
