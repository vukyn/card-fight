# Chains (`RUL-018`) and Sealing Rune: design

Status: approaches and every decision below approved by the owner in conversation, 2026-11-29; a builder check was run and its answers folded in (calls marked "builder-check call"). Awaiting the owner's review of the whole document.

Context pack for builders (how the engine works today, with file:line citations): the engine sections of `CLAUDE.md` (**Card effects run in a Lua sandbox**, **Trap cards**, **Summon traps**, **Redirecting traps**, **Cancelled attacks**) and the code they name. This document names the code it changes; it does not re-describe what exists.

## Why

The owner wants traps that answer more than an attack or a Triệu hồi thường. Four faction-less cards of `EFX-055` wait on it:

- card 5, "khi quái đối phương kích hoạt hiệu ứng thì vô hiệu" (shipped with this work, as **Sealing Rune**);
- card 9, "vô hiệu eff của 1 lá bất kỳ, xong đối phương được rút 1 lá" (later);
- cards 3 and 4 when they answer an effect rather than an attack (later).

This overturns the `RUL-012` owner decision "one trap per attack, no chains".

## Goals

1. **A full chain** (owner choice B, 2026-11-29). An action or effect becomes **link 1**. The other side may answer it with a trap, which becomes link 2. The first side may answer that, and so on. When the side whose turn it is to answer passes, the chain resolves **last in, first out**.
2. **Everything can start a chain** (owner choice B, 2026-11-29):
   - a field, graveyard or environment activation (`activate:*`);
   - every spell cast (`cast:*`, every kind);
   - a trap that fires, including the two existing windows (`attacked`, `opp_summon`), where the fired trap becomes link 1;
   - **every triggered effect**: Bị phá, Xuống mộ, Tiêu diệt, Cuối lượt, Đầu lượt, Khi được Triệu hồi thường, Khi hồi máu, Khi quái được gắn bị phá, and Khi tấn công.
3. **Negation keeps the cost** (owner choice A, 2026-11-29). A negated link's effect does not happen; whatever was paid to start it stays paid. A negated spell or trap still goes to the graveyard; a negated `Mỗi lượt` / `Dưới mộ` / environment activation still uses its once-per-turn mark; a negated triggered effect simply does not happen.
4. **Sealing Rune ships with it** (owner, 2026-11-29): `sealing_rune`, Bùa Phong Ấn, **rare** trap, no faction. It answers **every effect of an opponent's monster** that enters a chain: activated (`Mỗi lượt`, `Dưới mộ`) and triggered (Bị phá, Tiêu diệt, …), never a spell or a trap. Effect: negate it.

## Non-goals

- Cards 3, 4 and 9 (later items under `EFX-055`).
- Answering with anything but a set trap: no quick spells, no monster effects that answer.
- A player answering their own link (no self-chaining; see Decisions below).
- Making a Triệu hồi thường, an attack declaration, a stance change, a set or a summon cost a chain link. The two existing windows stay where they are; only the trap they fire becomes a link.
- `on_field` (Trên sân): it is a continuous value read on every ATK read, never an activation, so it never enters a chain and cannot be negated.
- Decision steps (`on_choice`) are not links. A decision is part of its effect's resolution.

## Anti-goals (a failure even if it works)

- Any path that lets the other seat (human or agent: view, event, MCP result, Lua) learn a face-down card's id or name before it fires or leaves the field. A window's options stay private to the decider, as today.
- A pause with nothing to answer. A response window opens **only** when the side to answer holds a set trap that can fire on that link (the `RUL-012` rule, kept). Most actions therefore pause nowhere, and the cost of the feature is paid only by decks that run counter traps.
- Breaking replay: every step still goes through `Apply` from a seed and an action log, with no clock or randomness outside the match RNG.
- Changing the result of a shipped card in a game without counter traps, except the outcomes named under **Order changes** (each one an owner decision). Order changes are allowed only where listed there; the builder proves the rest with the existing order tests, adjusted only where this document says the order moves.

## Decisions

### Owner decisions (2026-11-29)

- Full chain, last in first out (choice B over "one answer only" and "two levels").
- Every action and effect may start a chain, triggered effects included (choice B over "player actions only").
- Negation keeps the cost; only the effect is undone (choice A over "undo the whole activation").
- Triggered effects are **queued and resolved at checkpoints** (approach A over "pause in place"). Order among triggered effects is kept; only the places where an engine step sat between two of them may move, listed under **Order changes**.
- Sealing Rune / Bùa Phong Ấn, rare, answers every effect of an opponent's monster.

### Calls made in the conversation, approved with the summary

- **Who answers.** Only a set trap, face down, set in an earlier turn (as today). The right to answer passes to the side opposite the newest link. If that side passes, the chain resolves at once. A side never adds to its own link.
- **Windows stay private and conditional.** A response window is a private decision for the answering side (`trap:<zone>` per firable trap, plus `skip` "Bỏ qua"), with the existing 45 s human timeout (timeout = `skip`) and `wait_for_my_turn` for the agent. The opponent sees that a decision is open and who decides, with no options, as today.
- **The two existing windows.** A trap fired in the `attacked` or `opp_summon` window becomes link 1, and the attacker or summoner may answer it. Its `on_trigger` result (ATK modifier, redirect, cancel, return / destroy) is applied when that link resolves. A negated window trap is spent and the attack or summon goes on as if it had been skipped.
- **A new trap trigger** `opp_effect` = "Khi đối thủ kích hoạt hiệu ứng" (keyword, theme token `keyword.opp_effect`). A trap with it may answer any link whose controller is its owner's opponent. `can_trigger` / `on_trigger` read the link being answered as `ctx.event.link` (below). `on_trigger` may return `{ negate = true }`.
- **Costs move out of the effect.** Costs that a script pays directly in its activation or cast hook move to a new optional hook that runs **before** the link enters the chain (see **Costs**).
- **UI.** The decision dialog names the link being answered; the log writes each link as it enters the chain and each resolution or negation; the table shows the open chain.

## The model

### Links and the chain

A **link** records what will run when it resolves and who controls it:

- controller (the player whose card it is);
- the card (for a trap, revealed when it fires; for an activation, the activated card; for a trigger, the triggering card; for an equip trigger, the equip);
- kind: `activate`, `cast`, `trap` or `trigger`;
- trigger id (`per_turn`, `from_graveyard`, `cast`, `attacked`, `opp_summon`, `opp_effect`, `destroyed`, `graveyard`, `kill`, `turn_end`, `turn_start`, `summoned`, `heal`, `equip_destroyed`, `attack`);
- what the hook needs to run later: slot and `*Unit` for a field source, the graveyard source for `from_graveyard`, the zone for an equip trigger or an environment, the heal amount for `heal`, the attack it belongs to for `attack`;
- `negated` (set by a later link).

The **chain** is a stack of links on `Game`. Only one chain is open at a time.

### Building a chain

1. Something starts a link (an action, a window trap, or a queued trigger at a checkpoint). Its cost, if any, is paid first (see **Costs**). The link is pushed and an event announces it (`chain`, below).
2. The engine looks for the **answering side**, the opponent of the newest link's controller, and lists its firable `opp_effect` traps for that link: face down, set in an earlier turn, a loaded script, `can_trigger` true with `ctx.event.link` = the newest link. None: go to **Resolving**.
3. Some: a private decision opens for the answering side, `window: "chain"`, trigger `opp_effect`, options `trap:<zone>` (labelled with the trap's name, zone order) plus `skip`.
   - `skip`: go to **Resolving**.
   - `trap:<zone>`: the trap is revealed (`trap` event, as today), pushed as a new link of kind `trap`, and step 2 runs again for the other side.

### Resolving

Links resolve from the top of the stack down. For each link:

- if `negated`: emit `negate` (below) and run nothing of its effect. A spell or trap link's card goes to the graveyard as it would after resolving;
- else run its effect: the hook it recorded (`on_activate`, `on_cast`, the trap's `on_trigger` result, the triggered hook), with today's guards re-checked at resolution time (game over stops everything; a `kill` still needs the same unit in its slot; a triggered hook of a unit whose card left keeps today's behaviour for that hook);
- a fired trap's own result: an `opp_effect` trap's `{ negate = true }` marks the link **directly below it**. An `attacked` / `opp_summon` trap's result is stored for the paused attack or summon, exactly as `answerTrap` / `answerSummonTrap` apply it today.

The chain closes when the last link resolves. Offers queued while it resolved open as today (after everything else in the action has finished). Triggers raised while it resolved are queued and drained at the next checkpoint (below), each as link 1 of a new chain, in the order they were raised.

### Triggered effects: the queue and the checkpoints

A triggered effect no longer runs where it fires today. Where the engine used to emit `effect` and call the hook, it now **queues a trigger** (with what the hook needs). At a **checkpoint**, the queue is drained in order: each queued trigger becomes link 1 of its own chain, which is built and resolved in full before the next queued trigger starts.

- **Depth first** (builder-check call, 2026-11-29): triggers raised while a chain resolves go **right after that chain, ahead of older queued triggers**, in the order raised. This is today's inline order (a nested trigger ran inside the effect that caused it), shifted only past the end of the raising effect. A plain FIFO would move a nested Sylvan Sovereign damage behind an unrelated Tiêu diệt and can swap a game's winner.
- **A hook always finishes before any trigger it caused** (the general rule; see **Order changes** 1). A Lua hook cannot pause mid-call for a response window, so a trigger raised inside one (`heal` → Khi hồi máu, `sacrifice` / `sacrifice_self` / `discard` / `mill` → Xuống mộ, `destroy_all_monsters` → every Bị phá and Xuống mộ) is queued and runs when the hook returns. This applies to `on_choice` and the new `cost` hook too: they are not links, but the triggers they raise are, and they drain at the end of that hook. Offers made by those triggers keep today's priority: during a `choose` answer they still go ahead of older queued offers (`TestFollowUpOfferOpensFirst` keeps passing).
- **A destroyed card finishes moving before its effects run** (builder-check call, 2026-11-29): `destroy` empties the slot, emits the monster's `destroy`, detaches and destroys its equips (`destroy` events, graveyard) and sends the monster to the graveyard **at once**; its equip triggers, Bị phá and Xuống mộ are queued in today's relative order (equips by zone, then Bị phá, then Xuống mộ). The card is therefore in the graveyard when those hooks run, as in Yu-Gi-Oh!. The builder audits every shipped triggered script that reads the graveyard (`grave_cards`, `has_card("grave", …)`, `summon_card("grave", …)`) and lists any whose result changes; none may change without it being listed under **Order changes**.

Checkpoints (the builder may add more, never fewer, and must list them in the plan):

- **the end of every action** (`Apply`), before queued offers open and before the End phase resumes;
- **in a battle, after the battle step and before `afterAttack`**: damage, the destroys of that battle (`destroy` events, Bất tử saves), then the queue (equip triggers, Bị phá, Xuống mộ of the defender, then of the attacker, then the attacker's Tiêu diệt), then `afterAttack`, then the queue again, then Thu hồi;
- **after the Khi tấn công trigger** of a battle, before the values are read (so a negated Khi tấn công gives no modifier);
- **after a Triệu hồi thường's sacrifices reach the graveyard**, before the `opp_summon` window, and again before the summoned monster's own Khi được Triệu hồi thường;
- **in the End phase**, after the self-destruct passes and Cuối lượt (in today's order) and before the continuous upkeep, and again after the upkeep;
- **in the Draw phase**, after Đầu lượt and before Main 1.

Because a checkpoint can pause on a response window, the engine resolution between checkpoints has to be resumable: the remaining steps of the action (the rest of a battle, the rest of a phase) wait while a window is open and continue after it is answered. How that is built is the builder's call (a step list on `Game` is the obvious shape); it must stay deterministic and must not hold goroutines.

### Costs

A new optional hook, `cost(ctx)`, runs when a link is created and before it enters the chain. Only one of: `on_activate` (`per_turn`, `from_graveyard`, an environment `per_turn`), `on_cast`. It may call only the paying calls: `pay_hp`, `sacrifice_self`, `end_attacks`, `skip_battle`, plus the read-only getters and `free_slots` (read-only and public; Dark Elf's cost refuses with no free slot. Added by `RUL-025`: the code allowed it from the start). A script error in `cost` stops the link: no link, the once-per-turn mark stays used, a spell still goes to the graveyard (as a script error does today).

Shipped scripts move their direct cost into it (from the 2026-11-29 sweep; the builder re-checks the list):

| script | today | after |
| --- | --- | --- |
| `dark_elf.lua` | `on_activate`: `pay_hp(3)`, then `summon_self` | `cost`: `pay_hp(3)`; `on_activate`: summon |
| `dark_knight.lua` | `on_activate`: `pay_hp(2)`, then `grant_extra_attack` | `cost`: `pay_hp(2)` |
| `dragon_tomb.lua` | `on_cast`: `pay_hp(3)`, then offer | `cost`: `pay_hp(3)` |
| `wandering_scholar.lua` | `on_activate`: `sacrifice_self()`, then draw 2 | `cost`: `sacrifice_self()` |
| `battle_mage.lua` | `on_activate`: `damage(2)`, then `end_attacks()` | `cost`: `end_attacks()`; `on_activate`: `damage(2)` |
| `blood_resurrection.lua` | `on_cast`: `skip_battle()`, then the first step | `cost`: `skip_battle()` (the lost Battle phase is the card's price); the per-pick HP stays in `on_choice` (below) |

**Costs chosen through a decision stay where they are** (Goblin Elder, Treant, Forest Guardian, Dragon Whelp, Squire, Goblin Village, Lucky Rummage's discard, Blood Resurrection's per-pick HP). They are part of the effect's resolution, so a negated activation of those cards pays nothing. This is a deliberate gap, recorded as a known deviation from "negation keeps the cost"; closing it would need a decision before the link enters the chain.

Summon costs are not links and are unchanged.

### Field spells as links (builder-check call, 2026-11-29)

An equip, environment or continuous cast is a link like an instant. The card leaves the hand and **reserves** its zone when the link is pushed (no other cast or set may take it), but it takes effect **when the link resolves**: the equip attaches (its target re-checked: the same unit still in its slot, else the card goes to the graveyard), the environment replaces the old one, the continuous spell starts its turns. Until then it grants nothing. A negated field spell leaves its reserved zone for the graveyard and changes nothing on the table. No shipped card negates a spell; this matters for card 9 later.

### The Lua API

- `ctx.event.link` in `can_trigger` / `on_trigger` of an `opp_effect` trap: `{ kind, trigger, controller, card = {id, name, type, faction} }`, `type` `monster` / `spell` / `trap`, `faction` `""` when none. Only public data: a link's card is public by the time it is a link (an activation, a cast, a fired trap or a triggered effect of a card that just moved publicly).
- `on_trigger` of an `opp_effect` trap returns `{ negate = true }` or `{}`; any other shape is logged and counts as `{}` (the trap is still spent), as for the other trap results.
- `cost(ctx)` as above. A script defining `cost` without an activation or cast effect is a load error.
- No call lets a script negate anything outside `on_trigger` of an `opp_effect` trap.
- The Lua API version moves by one (the builder takes the next free number at build time; other branches are moving it too).

### Events and views

- `chain` {player = link controller, card, detail = kind, `Trigger`, `Link` = 1-based depth}. Public.
- `negate` {player = negated link's controller, card, `Link`}. Public.
- `chain_resolve` is not needed: the effect events of each link follow in order.
- `view.chain`: the open chain, bottom first, `[{player, card, kind, trigger}]`, public in both seats (every link's card is public; a window trap that has not fired is never in it). Omitted when empty.
- `effect` events still come right before each hook runs, now at resolution time.

### Agent and MCP

- `wait_for_my_turn` already wakes for a decision on the opponent's turn; no change.
- The prompt (`internal/agent/claude.md.tmpl`) explains the chain, the `chain` window (`choose:trap:<ô>` / `choose:skip`), that a link resolves last in first out, what Sealing Rune negates, and repeats the rule not to name its own face-down trap before it fires.
- The `play` tool description mentions the chain window.

### UI

- `DecisionDialog`: `window === "chain"` is titled "Phản hồi hiệu ứng", naming the link being answered ("<card> · <keyword label of its trigger>", and its controller).
- A chain strip on the table while `view.chain` is open: one small card per link, bottom first, the newest marked.
- Log lines: "<card> vào chuỗi (mắt N)"; "Mắt N (<card>) bị vô hiệu".
- The waiting hint while Claude decides a chain window names no card ("Claude đang cân nhắc phản hồi…", as for the other windows).
- Rules text in `docs/HowToPlay.md` and `HowToPlayDialog` (edit both): what a chain is, who may answer, last in first out, negation keeps the cost.

### Sealing Rune

- `sealing_rune`, name "Sealing Rune", `name_vi` "Bùa Phong Ấn", trap, rare, no faction, next free collector number at build time.
- One effect, trigger `opp_effect`. Text (builder's wording, owner checks it at review): "Khi đối thủ kích hoạt hiệu ứng của một quái: vô hiệu hiệu ứng đó."
- `can_trigger`: `ctx.event.link.card.type == "monster"`. A token never has an effect, so it never appears.
- `on_trigger`: `{ negate = true }`.
- Art made by the owner; its prompt is recorded in `data/cards/art/sealing_rune.md` (the builder drafts the prompt; the image waits on the owner).
- Added to the pack and pool pins like every new card.

## Order changes

What may move compared with today, and nothing else:

1. **A hook finishes before the triggers it caused.** Khi hồi máu runs after the effect that healed; the Xuống mộ of a unit sacrificed by Treant, Goblin Elder, Goblin Village, Forest Guardian, Wandering Scholar, Dragon Whelp or Squire runs after the rest of that hook (Treant's heal and Elder's draw now come first); Lucky Rummage's discarded card and Grave Calling's milled card likewise. ⚠️ **One shipped outcome changes, accepted by the owner 2026-11-29 (choice A over keeping Cataclysm's Bị phá inline):** Cataclysm destroys every monster before any Bị phá runs, as in Yu-Gi-Oh!, so a Stone Golem finds the field empty and places 2 Rubble, where today it may place 1. The test pinning today's count changes for this reason.
2. **Triggers raised while a link resolves** run right after that link's chain, ahead of older queued triggers, instead of inline in that link.
3. **A tie in battle**: both monsters leave the field before either's Bị phá / Xuống mộ runs (today the defender's effects run before the attacker is destroyed). Relative order of the effects is kept (defender's first).
4. **Khi tấn công**: its `effect` event comes after the `attack` event and before the battle values are read (today the hook runs before the `attack` event and the `effect` event after it).
5. **A destroyed card is in the graveyard before its effects run**, and an equip's `destroy` event comes before its `equip_destroyed` `effect` event (today the reverse). `TestEquipTriggerBeforeMonsterEffects`, `TestTwoEquipTriggersInZoneOrder` and `TestEquipHookSeesNoLaterEquipOnTheSlot` change for this reason only; the relative order of the hooks (equips by zone, then Bị phá, then Xuống mộ) is kept.
6. **Tự huỷ khi hết bài trên tay (`hand_empty`)** runs once the action's own windows have been answered, not while one is open (the end-of-action check is a step of the action). No shipped card uses `hand_empty`.

The builder lists every existing test whose expectations change, with the reason from this list. A test that changes for a reason not on this list is a bug.

## Constraints

- One worktree, one branch, one PR, as the project's other engine items.
- `go test ./cmd/... ./internal/... -race`, `make test-web`, `make build-storybook` stay green.
- The engine stays pure and clock-free; `internal/match` keeps the timer.
- CLAUDE.md is updated (the trap sections lose "one trap per attack, no chains"; the Lua API section gains the version, `cost`, `opp_effect`, `ctx.event.link`), and the stale CLAUDE.md line saying the redirect window has no human timeout is corrected while there (it times out like every human decision, `EFX-040`).

## Left to the builder

- The shape of the resumable resolution (step list, continuation struct).
- Exact Go types and names, event field names beyond those above.
- How the existing `pendingAttack` / `pendingSummon` fold into the chain.
- The chain strip's look, within the existing table tokens; a Storybook story for it and for the `chain` window.
- Test names, so long as the guards below exist.

## Guards the work must add

- A chain of 3+ links resolves last in first out (engine).
- A window opens only when a firable trap exists; never in the set turn; never after game over.
- A negated activation keeps its cost and its once-per-turn mark; a negated spell reaches the graveyard; a negated triggered effect does nothing.
- Sealing Rune negates an opponent monster's `Mỗi lượt`, `Dưới mộ`, Bị phá and Tiêu diệt; it does not fire on a spell, a trap or the owner's own monster.
- A window trap (`attacked`) answered and negated: the attack resolves as if skipped.
- No face-down leak: the chain window's options are hidden from the other seat in views, events and MCP results (agent and human seats).
- The human timeout skips a chain window.
- Every shipped card's order test still passes, changed only per **Order changes**.
