# "Trên sân" keyword and Goblin King (EFX-007)

Date: 2026-11-24. Status: approved by the owner 2026-11-24.

## Intent

Goblin King (`goblin_king`, 8/6, legendary, Hiện diện "Goblin Queen") gets its first effect:
**"Trên sân: +1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân)."** While the King
stands on its owner's field, it gains +1 ATK for every other monster on that same field whose
name contains "Goblin". The owner asked for it on 2026-11-24.

It needs a new kind of effect: a **continuous** one, live only while the card is on its owner's
field, recomputed from the field whenever ATK is read. The owner named the keyword **"Trên
sân"** (id `on_field`) and chose a Lua hook (approach 1 below).

**Owner convention (applies to every effect, now and later):** an effect that counts cards
counts the card itself too, unless its text says **"ngoại trừ bản thân"**. Goblin King's text
says it, so the King does not count itself.

## Goals

- New live keyword `on_field` = "Trên sân", with a theme colour token and an explain text that
  states the convention.
- A card with `effect.trigger: on_field` runs its script's `on_field(ctx)` hook to get an ATK
  bonus; the engine adds it to the unit's effective ATK while the unit is on the field.
- Goblin King ships with that effect.
- The views, the UI and the agent prompt show the bonus.

## Non-goals

- Counting the opponent's field (the owner chose "only your own field").
- Continuous effects on DEF, on targeting or on rules; only ATK for now.
- No change to Goblin King's stats, cost or rarity, or to any deck.

## Anti-goals

- The bonus must never go stale: when a Goblin leaves or arrives, the King's ATK changes at once,
  with no event needed.
- The `on_field` hook must not change the game: it is read-only.
- A seed must still replay a match; no hidden information reaches a script.

## Approaches

1. **Lua hook that returns the ATK bonus. (picked by the owner)** `on_field(ctx)` returns an
   integer; the engine calls it whenever it needs the unit's ATK. Keeps "effects are Lua"
   (`EFX-001`) and lets later "Trên sân" cards count other things without a schema change. Cost:
   one sandboxed Lua call per ATK read (at most 3 units a side).
2. Declarative YAML (`aura: { atk_per: { contains: "Goblin" }, exclude_self: true }`), computed
   by the engine. Simpler and cheaper, but every new shape of continuous effect needs engine
   and schema work, against the `EFX-001` decision.
3. Compute once after each action and store it. Dropped: stale inside an action (a Goblin
   destroyed just before the King's battle).

## Design

### Keyword

`internal/cards/keywords.go`: `{ID: "on_field", Label: "Trên sân", Color: "keyword.on_field",
Explain: "Hiệu ứng liên tục: chỉ có tác dụng khi quái này ở trên field của bạn. Hiệu ứng đếm lá thì
tính cả chính quái này, trừ khi ghi \"ngoại trừ bản thân\".", Live: true}`. New theme colour token
`keyword.on_field` (with `.text` / `.textOnDark` like the others), a colour distinct from the ten
existing ones (my call: amber/gold). `cards.TriggerOnField = "on_field"`.

### Card data

```yaml
effect:
  trigger: on_field
  script: goblin_king.lua
  text: "+1 ATK cho mỗi \"Goblin\" trên field của bạn (ngoại trừ bản thân)."
```

### Lua API (v4)

- New trigger hook `on_field(ctx)`, required for trigger `on_field` (load rules as for the
  other triggers). It returns an integer 0-99: the ATK bonus. A non-integer or out-of-range
  return, a script error or the 50 ms deadline is logged with the card id and counts as 0.
- `on_field` is **read-only**: `draw`, `offer`, `summon_token`, `summon_card`, `add_atk` raise there.
- New `ctx.count_own_field(filter)`, allowed **only in `on_field`** (a script error elsewhere).
  `filter` is a table with exactly one of `name` (whole name, equality) or `contains`
  (substring), 1-40 characters, case-sensitive (same matching as Hiện diện, `Presence.Matches`),
  plus optional `exclude_self` (boolean, default **false**, per the owner convention). It
  returns how many monsters and tokens on the owner's field, either stance, match; with
  `exclude_self = true` the unit running the hook is left out.

### Engine

- `Effects` gains `OnField(api EffectAPI, owner PlayerID, card Card) int`; `EffectAPI` gains
  `CountOwnField(name, contains string, excludeSelf bool) int`, which knows the running unit
  (its slot) so it can exclude it.
- The aura of a unit = the hook's result when the unit is not a token, `Effects.Handles` its
  card and its trigger is `on_field`; else 0.
- **Effective ATK = min(card.atk + ATKBonus + aura, 99)**, computed by the game (it needs the
  field), and used everywhere ATK is read today: battle damage and comparisons, and the views.
  `ATKBonus` (Tiêu diệt) is unchanged and still capped so `card.atk + ATKBonus <= 99`.
- No event when the aura changes; it is derived state.
- Views: each unit carries `atk_aura` (omitted when 0) beside `atk_bonus`.

### `goblin_king.lua`

```lua
function on_field(ctx)
  return ctx.count_own_field({ contains = "Goblin", exclude_self = true })
end
```

Today that counts Goblin Scout, Goblin Warrior and Goblin Queen; with Hiện diện the King always
enters with at least the Queen, so it starts at 9 ATK or more.

### UI

The UI shows `card.atk + atk_bonus + atk_aura` as the effective ATK. The existing "+N" pill and
the detail "ATK 11 (8+3)" use the sum of both bonuses (my call: one number for the player; the
split is not worth a second pill). Screen readers hear "11, cộng 3 ATK" as today. The keyword
chip and tooltip come from `/api/keywords` as for the others; no targeting or legality code.

### Agent

The prompt's ATK line becomes: effective ATK = `card.atk` + `atk_bonus` + `atk_aura`, max 99;
`atk_aura` is a "Trên sân" bonus that follows the field and has no event. The keyword list
(built from the same Go list) explains "Trên sân" and the convention.

## Docs

`CLAUDE.md` (keyword count and list, Lua API v4, guard tests, the convention), `docs/HowToPlay.md`
+ `HowToPlayDialog` (keyword, convention, Goblin King), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md`
(`EFX-007`).

## Left to the builder

- Go names beyond those above, where effective ATK lives (a `Game` method replacing
  `Unit.EffectiveATK` callers), and the colour value.
- Tests: hook load rules; read-only enforcement; `count_own_field` argument checks (exactly one
  of name/contains, length, `exclude_self` type, only in `on_field`); self included by default and
  excluded on request; opponent's Goblins ignored; tokens counted; King's ATK follows a Goblin
  dying and arriving within one turn; battle uses the aura (King 8 + 2 Goblins beats a 9);
  cap at 99 with `ATKBonus`; a bad return counts as 0 and logs; views carry `atk_aura`; MCP
  results show it; replay determinism.
