# Goblin Queen, Hiến tế by name, step-by-step private decisions (EFX-008, RUL-009, EFX-010)

Owner request, 2026-11-25. Three TODO items done together because they share one mechanism.

## Intent

- **EFX-008.** Goblin Queen gets an effect: once per turn, summon a Goblin *soldier* from the hand
  without using the turn's summon. Soldiers are Goblins other than the King and the Queen.
- **RUL-009.** Goblin Queen gets a price: it can be summoned only by sacrificing one Goblin.
- **EFX-010.** Dragon Egg's choice stops telling the opponent whether its owner holds a Dragon Whelp.
- **Every effect choice that names a hidden card works the same way**: chosen in steps (card or source,
  then slot, then stance), and the step that lists hidden cards is private to the decider. Dragon Egg is
  rewritten to this shape so later cards follow one pattern.

## Owner decisions

1. Steps, one decision each: **source/card -> slot -> stance**. `Bỏ qua` only at the first step.
2. The opponent learns only the card that is summoned, never the other cards in hand (or whether the
   deck holds one). The first step's options are private to the decider.
3. "Goblin" = the card's name contains `Goblin` (case-sensitive, Hiện diện's matching). Soldiers exclude
   by exact name: `except = { "Goblin King", "Goblin Queen" }`. A future Goblin is a soldier unless listed.
4. Queen text: `Mỗi lượt: Triệu hồi ĐB 1 "Goblin" (trừ King, Queen) từ tay.`
5. Queen cost: `cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } }`, shown `Hiến tế (1 "Goblin")`.
6. Dragon Egg goes step by step too (consistency), and private at its first step.

## Approaches considered

- **Script-held steps (chosen).** `ctx.offer{step=…}` queues the next step from `on_choice`; the step
  string carries the earlier answers. Scripts stay stateless (`EFX-001`); the engine only learns to queue
  a follow-up at the front and to hide options.
- **Engine-held multi-step choice.** The engine would own a "pick card, slot, stance" flow. Less Lua,
  but every new card shape (e.g. pick a target, then a slot) needs engine code. Rejected.
- **One big option list (today's Egg).** Breaks the 16-option limit for the Queen (3 Goblins × 3 slots ×
  2 stances + skip = 19) and cannot hide the hand. Rejected.

## Design

### Engine: decisions

- `offer` gains `step string` and `private bool`. `Decision` gains `Private bool` (`json:"private,omitempty"`)
  and an unexported-to-JSON `Step string` (`json:"-"`): the step may name a hand card, so it never leaves
  the engine.
- `EffectAPI.Offer(step string, private bool)`. An offer made **inside an answer** (`hookChoice`) is the
  next step: it goes to the **front** of the queue, so it opens right after the current decision closes,
  before any other queued offer. Between steps nothing else can happen (an open decision blocks every
  other action), so the field and hand the next step reads are the ones the earlier step saw.
- `ChoiceOptions` and `OnChoice` receive the step (the Lua side reads `ctx.step`, `""` at the first step).
- **Views.** `View(seat)` copies the decision; when `Private` and `seat != Decider`, `Options` is empty
  (`[]`, never `null`). The decider sees them. The same holds for MCP results (they come from `View`).
- **Answer event.** The `decision` answer event gains `Label` (`json:"label,omitempty"`): the chosen
  option's label, so both logs can name the choice even when one side never saw the options. For a private
  step that label names only the chosen card (or source), which the summon shows anyway.
- `ValidateOptions` and the 16-option limit are unchanged.

### Lua API v5

- `ctx.offer()` as today; `ctx.offer{ step = "<s>", private = true|false }` (table form; both fields
  optional). `step`: 0-32 chars of `[a-z0-9_:-]` (the option-id alphabet). Anything else is a script error.
- `offer` stays allowed where it is today, **and** in `on_choice` (to queue the next step), for the same
  triggers (`destroyed`, `graveyard`, `per_turn`, `from_graveyard`).
- `ctx.step` (string) in `choice_options` and `on_choice`.
- `ctx.hand_ids{ contains = "<s>" | name = "<s>", except = { "<name>", … } }`: the distinct card ids in the
  **owner's own hand** whose name matches (Hiện diện's matcher: exactly one of `name`/`contains`, 1-40
  chars) and is not one of `except` (exact names, optional, at most 8). Order: first appearance in the hand.
  Tokens are never in a hand. **Allowed only in `choice_options` and `on_choice` of a private decision**;
  anywhere else a script error. That is what keeps its result from reaching the opponent.
- `ctx.has_card` gets the same restriction (private choice hooks only). Dragon Egg is its only user.

### Goblin Queen

`effects: { script: goblin_queen.lua, list: [{ trigger: per_turn, text: 'Triệu hồi ĐB 1 "Goblin" (trừ King, Queen) từ tay.' }] }`

- `on_activate`: `ctx.offer{ step = "card", private = true }` when the owner has a free slot; nothing
  otherwise (free slots are public).
- Step `card` (private): one option per `hand_ids{contains="Goblin", except={"Goblin King","Goblin Queen"}}`,
  label = the card name, id `card:<id>`; plus `skip` / `Bỏ qua`. **Always opened, even with no soldier
  in hand** (then only `Bỏ qua`): whether a decision opens must not depend on the hand.
- Step `slot:<id>` (public): one option per free slot, `slot:<n>` / `Ô <n+1>`.
- Step `stance:<id>:<n>` (public): `attack` / `Tấn công`, `defense` / `Phòng thủ`; `on_choice` calls
  `summon_card("hand", id, n, stance)`.
- Once per turn per Queen unit (`EFX-005`); the activation is spent even on `Bỏ qua`.

### Dragon Egg

Same three steps; Bị phá offers `{ step = "source", private = true }` when a slot is free.
Step `source`: `hand` / `Từ tay` if `has_card("hand","dragon_whelp")`, `deck` / `Từ deck` likewise, and
`skip` / `Bỏ qua`; always opened while a slot is free. Then `slot:<zone>`, then `stance:<zone>:<n>`,
`summon_card(zone, "dragon_whelp", n, stance)`. Text unchanged. The `summon` event still says
`from: "deck"` and is followed by `shuffle`, so the source shows once the Whelp lands: accepted.
`TestDragonEggOptionsFitTheLimit` is replaced by step tests. CLAUDE.md's `EFX-006` exception under
**Hidden information** is removed and replaced by the private-decision rule.

### RUL-009: Hiến tế by name

- YAML `cost.sacrifice_match: { name | contains }` (Hiện diện's shape and validation); requires
  `sacrifice`; cards only. Engine `Cost.SacrificeMatch *Presence` (`json:"sacrifice_match,omitempty"`).
- Every legal sacrifice set holds only monsters (tokens included) whose name matches. With Hiện diện on the
  same card the existing "a matching monster stays outside the set" rule still applies (test only; no card).
- Display: `Hiến tế (1 "Goblin")` for `contains`, `Hiến tế (1 đúng tên "X")` for `name` (UI `costSuffix`,
  agent prompt, rules guide). The keyword explain for Hiến tế mentions the name filter.
- Goblin Queen ships with it. A Queen summoned by another Queen's effect ignores it (effect summons pay nothing).

### UI

- `Decision.private?: boolean`, event `label?`. The decision dialog is unchanged for the decider. While the
  opponent decides privately the table hint stays `Claude đang quyết định hiệu ứng <tên lá>…`.
- The log uses the event `label` when present (no raw ids for a choice the viewer never saw).
- Cost text through `costSuffix`; catalog filters unaffected.

### Agent

Prompt: decisions may come in steps; `decision.private` means the options are hidden from the other side;
when the human decides privately, wait (same as today). Goblin Queen and Hiến tế by name explained;
Dragon Egg's "opponent learns whether you hold a Whelp" sentence removed.

## Guards (tests)

- Engine: follow-up offer opens next, before other queued offers; private options hidden from the other
  seat, shown to the decider, `[]` not `null`; answer event carries the label.
- Sandbox: `hand_ids` / `has_card` raise outside private choice hooks; `hand_ids` argument validation;
  `offer` table validation; `ctx.step` passed through.
- Queen: full flow (card -> slot -> stance) summons the soldier, no turn summon used; King / Queen not
  offered; no soldier -> only `Bỏ qua`; no free slot -> no decision; once per turn.
- Egg: steps; private source; skip.
- **No leak**: an MCP test in the style of `TestDecisionNoHandLeak`: while the human decides the Queen's
  card step with two soldiers in hand, no agent-facing result names either; after the answer only the
  summoned one appears.
- RUL-009: only matching sets legal; non-matching field -> no legal summon; cost display.

## Non-goals

No change to Slime (its options name no hidden card). No engine-held multi-step flow. No new keyword.
No limit changes. The deck/collection work in other worktrees is untouched.

## Left to the builder

Exact Go names beyond those above, test names, story names, how `describeEvent` reads `label`.
