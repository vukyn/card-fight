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

## Done

Nothing shipped under a code yet. The v1 terminal game was removed and the v2 module layout scaffolded (`cmd/arena`, dependencies `yaml.v3`, `coder/websocket`, `modelcontextprotocol/go-sdk`); the engine and the rest arrive in later tasks.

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

## Decided against — do not re-raise

Nothing has been refused yet.
