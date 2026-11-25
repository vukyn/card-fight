# Card Fight: N effects per card (`EFX-017`)

Date: 2026-11-25. Approved by the owner in conversation (approach A, N effects).

## Purpose

Today a card carries at most one effect (one `effect: {trigger, script, text}`). Dragon Whelp (`EFX-011`), Squire (`EFX-016`), Elite Swordsman (`EFX-018`) and Dark Knight (`EFX-019`) each need two. The owner wants a card to carry **N effects** (not capped at two). This change is the shared prerequisite; it adds no new effect to any shipped card.

## Goals / non-goals

- Goal: a card declares 1..N effects, each with its own trigger and text, all implemented by one Lua script per card.
- Goal: game behaviour is unchanged for the five shipped cards with an effect (Goblin Scout, Slime, Dragon Egg, Legendary Dragon, Goblin King).
- Non-goal: any new trigger, Lua API call, counter, or second effect on a shipped card (those are `EFX-011/016/018/019`).
- Anti-goal: two shapes living side by side. The old `effect:` key is removed, not kept as an alias.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. One script per card, a list of `{trigger, text}`** | Keeps the one-`<card_id>.lua`-per-card convention; hooks are keyed by trigger, so a trigger appears once per card; `per_turn`/`from_graveyard` share `on_activate` and the choice hooks are shared, so both get `ctx.trigger`. | ✅ owner |
| B. One script per effect | Each effect fully separate (own choice hooks), but more files and the engine looks effects up by (card, trigger). | |

## Rules

### Card YAML

```yaml
effects:
  script: elite_swordsman.lua
  list:
    - { trigger: destroyed, text: "Triệu hồi đặc biệt 1 Squire ..." }
    - { trigger: on_field,  text: "+1 ATK cho quái khác của bạn." }
```

- `effects` (cards only; tokens have none, strict decoding) has `script` (same rules as today's `effect.script`: bare `.lua` name, `cards.ValidScriptName`) and `list`, 1..N entries.
- Each entry: `trigger` (a known effect trigger: `destroyed`, `graveyard`, `kill`, `per_turn`, `from_graveyard`, `on_field`) and `text` (same rules as today's `effect.text`: body only, no keyword prefix).
- **A trigger appears at most once per card.** A duplicate, an unknown trigger, an empty `list`, or a missing `script` is a load error naming the card.
- The old `effect:` key no longer exists (strict decoding rejects it). The five shipped cards move to a one-entry `effects.list`, same trigger, script and text.

### Script load rules (`internal/effects`)

- The script must define the hook of **every** listed trigger (`destroyed` → `on_destroyed`, `graveyard` → `on_graveyard`, `kill` → `on_kill`, `per_turn` / `from_graveyard` → `on_activate`, `on_field` → `on_field`) and **no other** trigger hook. "More than one trigger hook" is no longer an error by itself.
- A card listing both `per_turn` and `from_graveyard` defines one `on_activate`; it tells them apart by `ctx.trigger`.
- `choice_options` / `on_choice` still come as a pair, at most one pair per script.
- All other load errors (size, compile, top level, unknown `on_*`, deadline) are unchanged.

### `ctx.trigger`

- Every hook call gets `ctx.trigger`, the trigger of the effect being run (a string from the list above).
- `ctx.offer()` remembers the trigger it was called from; the later `choice_options(ctx)` and `on_choice(ctx, id)` for that decision get that trigger as `ctx.trigger`. Two effects of one card that both offer are told apart this way.
- The engine keeps that trigger with the queued and open decision. Whether it is shown in `view.decision` is the builder's call (it is public data either way).

### Engine

- `engine.Card` drops `Trigger` and `Text` and gains `Effects []Effect` (`Effect{Trigger, Text string}`, JSON `effects: [{trigger, text}]`, omitted when empty) plus `HasTrigger(t string) bool`.
- Every gate that read `c.Trigger == X` reads `c.HasTrigger(X)` (battle `destroyed`/`kill`, `graveyard`, activation, the `on_field` aura). With several triggers, each fires at its own moment; the order between triggers is today's order (e.g. Bị phá before Xuống mộ, then the attacker's Tiêu diệt).
- Each firing still emits one `effect` event whose `detail` is that trigger.
- Activation stays once per turn per source as today (`Unit.Activated` for a field monster, `graveUsed` for a graveyard index); a card has at most one `per_turn` and one `from_graveyard` effect, so the action ids are unchanged.

### Server, views, agent, UI, docs

- `GET /api/cards` and the views carry `effects: [{trigger, text}]` in place of `trigger` / `text`.
- `RulesText` / `rulesLines` / `hasRules`: each effect is its own " · " part, in list order, after taunt, cost and self-destruct, each rendered like today's effect part (coloured keyword + `:` + body, tooltip).
- Every other UI reader of `trigger` / `text` (log `effectLine`, `describeEvent`, `cardOf`, `PackOpening`, fixtures, stories) moves to `effects`.
- The agent prompt and the `play` tool description describe `effects` as a list; the chat prompt (`internal/chat`) likewise. `docs/HowToPlay.md`, the rules guide, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`EFX-017` done) follow.

## Tests that pin it

- Loader: one-entry and three-entry lists load; duplicate trigger, unknown trigger, empty list, missing script, old `effect:` key are each a load error.
- Script load: missing hook for a listed trigger, a hook for an unlisted trigger, `per_turn` + `from_graveyard` sharing `on_activate` (loads), each as expected.
- Engine: a test card with three effects (e.g. `destroyed`, `graveyard`, `kill`) fires each at its moment, in today's order, one `effect` event each with the right `detail`; `ctx.trigger` is the right one in each hook and in `choice_options`/`on_choice` of an offer.
- Regression: the five shipped cards behave as before (existing tests keep passing after the data move).
- UI: a three-effect card renders three " · " parts in list order with coloured keywords.

## Calls made by the controller (from the builder check; owner may overrule)

1. **API permissions key on the effect's trigger, not the hook name.** Every ctx gate that today depends on the hook (`add_atk` only for `kill` / `per_turn`, `offer` not in `kill` or `on_field`, `summon_card` only in `on_choice`, `has_card` not in `on_field`, `count_own_field` only in `on_field`) is decided by `ctx.trigger` (and by "choice hook or not"). So `add_atk` in a shared `on_activate` is allowed when it runs as `per_turn` and a script error when it runs as `from_graveyard`. The existing guard tests keep their meaning.
2. **`offer` stays forbidden in `kill` and `on_field`.** Only `destroyed`, `graveyard`, `per_turn`, `from_graveyard` can offer. The loader does not check that a script which calls `offer` has the choice pair (today's behaviour: an offer with no `choice_options` is dropped).
3. **Several effects on one event:** they fire in today's order (Bị phá, then Xuống mộ; the attacker's Tiêu diệt after the defender's); decisions open in the order they were queued. `view.decision` gains `trigger` (public, omitted when empty), and `DecisionDialog` shows the keyword label next to the card name so two decisions of one card look different.
4. **`Effects.Handles(cardID)` stays per card** ("this card has a loaded script"); every engine gate is `c.HasTrigger(X) && Handles(c.ID)`. `FieldEffects` and the `fieldLogEvery` throttle stay per card (a card has at most one `on_field`).
5. Covered by 4: a card whose list names a trigger its script lacks cannot load; engine test fakes keep answering `Handles` per card.
6. **No compatibility for old JSON.** `log.jsonl` is per match and there is no replay (`RPL-001` is open); no golden file embeds `trigger`/`text`. Old runs are not reloaded.
7. **One PR**: server, views, UI, agent prompt and chat prompt change together (the UI is embedded in the same binary). `agent/lessons.md` is free text, untouched.
8. **`effects.script` is required** (all five shipped cards have one; keyword-only rules like `taunt`, `cost`, `self_destruct` are separate fields, not effects). A card with no effect omits `effects`.
9. **No cap on N** in the loader. The rules text already flows inline and wraps between parts; each keyword stays on one line (`KeywordChip` nowrap). Long text on a small face is the owner's data choice.
10. **Every hook gets `ctx.trigger`**, including `on_field` (`"on_field"`); a plain string, rebuilt each call like the rest of `ctx`.

## Left to the builder

- Exact Go/TS names beyond those above; how the queued decision stores its trigger.
