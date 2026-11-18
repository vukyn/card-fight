# TODO

The index of open work for card-fight v2 (a browser card game where a human plays a Claude CLI agent over MCP). It lists what is open and what has been settled. It deliberately does not explain the design: that lives in the v2 spec and plan under `.superpowers/sdd/2026-11-18-agent-arena/` and, later, `docs/TECHNICAL_OVERVIEW.md`.

⚠️ This file goes stale silently. Tick or move an entry here in the same commit as the work.

⚠️ Refer to items by CODE (`EFX-001`), never by line number.

## The codes

| area | short for | what it covers |
|---|---|---|
| `EFX` | **ef**fe**x** | card effects: the script language, Spell/Trap behaviour |
| `RUL` | **rul**es | the engine's rules: hand limit, rule growth over time |
| `CRD` | **c**a**rd**s | card data and the tooling that produces it |
| `WEB` | **web** | the browser UI |
| `RPL` | **repl**ay | replaying a match from its log |
| `AGT` | **ag**en**t** | the Claude agent: prompt template, launcher, review |

Codes are permanent and never reused. Take the next free number from the index below, never by counting entries.

Status words: `open` (in *Not done*), `done` (in *Done*), `refused` (in *Decided against*).

| code | status | what it is |
|---|---|---|
| `EFX-001` | open | Choose the effect scripting language |
| `EFX-002` | open | Implement card effects and Spell/Trap cards |
| `RUL-001` | open | Enforce the 5-card hand limit |
| `RUL-002` | open | Grow the rule set incrementally |
| `CRD-001` | open | Tool converting `cards.cdb` to YAML |
| `WEB-001` | open | React UI |
| `RPL-001` | open | Replay a match from `log.jsonl` |
| `AGT-001` | done | Agent called a non-existent `end_turn` tool — DONE: template now says action ids are not tools (unverified against a real run) |
| `WEB-002` | done | `reason` was stamped on every event of an apply (log.jsonl, WS, get_history), not only over WS — DONE: only the action's own event carries it |
| `WEB-003` | open | UI never checked in a real browser |

## Done

Nothing shipped under a code yet. The v1 terminal game was removed and the v2 module layout scaffolded (`cmd/arena`, dependencies `yaml.v3`, `coder/websocket`, `modelcontextprotocol/go-sdk`); the engine and the rest arrive in later tasks.

- [x] `WEB-002` **`match.Play` stamped the acting seat's `reason` on every event of one apply; it now stamps only the first (the action's own event).**
      Raised 2026-11-19 from E2E 1 as a WebSocket-only defect, with the claim that `log.jsonl` was correct. ⚠️ That claim was wrong: the stamping happened in `match.Play` itself, so `log.jsonl`, the WS `entries` and `get_history` all showed the agent's `end_turn` reason on the human's following `turn_start`/`draw`. Fixed 2026-11-19 in `internal/match/match.go`; `TestPlayReasonOnlyOnActionEntry` checks the returned entries, `History` and `log.jsonl` (exactly 1 `reason` field after one `end_turn` that produced 3 events).

- [x] `AGT-001` **The agent tried `mcp__cardfight__end_turn`, which is not a tool; `internal/agent/claude.md.tmpl` now says outright that `end_turn` / `end_battle` / `summon:…` / `stance:…` / `attack:…` are `action_id`s, not tools, and to always call `play(action_id="end_turn", reason="…")`.**
      Raised 2026-11-19 from E2E 1 (`docs/notes/claude-cli-spike.md`): 5 such calls in one 8-turn match, each answered with an error before the agent fell back to `play(action_id="end_turn")`. Fixed 2026-11-19 by template wording only; the opponent is also now named "đối thủ (người chơi N)". ⚠️ Unmeasured: no real match has been run since the change, so the 5-call count is not yet re-measured.

## Not done

- [ ] `EFX-001` **The effect script language is not chosen.**
      Raised 2026-11-19 out of spec section 10 (open questions).

      **Options.** Declarative YAML, Lua via `gopher-lua`, or Starlark. Current lean: YAML first, with Lua kept as the escape hatch when YAML cannot express an effect. Unmeasured: no effect has been written in any option yet, so there is no expressiveness or cost number.

      → spec section 10.

- [ ] `EFX-002` **Cards have no effects, and Spell/Trap card types do not exist.**
      Raised 2026-11-19 out of spec section 10. Blocked on `EFX-001`.

- [ ] `RUL-001` **The hand limit of 5 is not enforced by the v2 engine.**
      Raised 2026-11-19 out of spec section 10. In v1 the limit was documented but a draw was still allowed past it (`docs/HowToPlay.md`, "Max hand size: 5 (draw still allowed)"); the v2 behaviour must be decided and tested.

- [ ] `RUL-002` **The rule set starts minimal and is to be extended gradually.**
      Raised 2026-11-19 out of spec section 10. Each added rule gets its own code when it is taken on.

- [ ] `CRD-001` **No tool turns `cards.cdb` into the YAML card format.**
      Raised 2026-11-19 out of spec section 10. Cards are hand-written YAML until it exists.

- [ ] `WEB-001` **The UI is not React.**
      Raised 2026-11-19 out of spec section 10. The first UI is plain `web/`; moving to React is deferred.

- [ ] `RPL-001` **A finished match cannot be replayed.**
      Raised 2026-11-19 out of spec section 10. The input would be the per-match `log.jsonl`; determinism of the engine given the log is unverified.

- [ ] `WEB-003` **The browser UI was not exercised end to end.**
      Raised 2026-11-19: E2E 1 ran with a WebSocket driver because nobody could click. Panel rendering, button enabling and reload behaviour in a real browser are unchecked.

## Decided against — do not re-raise

Nothing has been refused yet.
