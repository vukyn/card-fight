# Card Fight: Slime's choice effect and pending decisions (`EFX-002`, slice 2)

Date: 2026-11-22. The owner approved the effect, approach A (deferred decision) and building it on a separate worktree. TODO: `EFX-002`.

## Purpose

The owner wants Slime's effect:

> **Slime: when destroyed, its owner may summon 1 copy with ATK 1 / DEF 1 into an empty slot, in a stance of their choice.**

Goblin Scout's effect runs instantly. Slime's needs a **player decision in the middle of play**, often on the opponent's turn. This is the first "choice" in the effect system, and it lays the ground that Spell/Trap and the YGOPro-style chain (`EFX-002`) will grow into.

## Goals

- **The effect.** When Slime is destroyed, its owner chooses one of:
  - summon a **"Slime con"** token (ATK 1 / DEF 1, no effect) into one of their empty slots, in Attack or Defense;
  - skip.
- **Either seat decides**, at any time, including during the opponent's turn:
  - the human through a dialog;
  - the agent through its existing MCP tools.
- **The engine owns the decision state.** Lua keeps a fresh state per call (owner decision of 2026-11-22).
- **Hidden information is unchanged.** The decision and its options are public: both seats see that Slime's owner is deciding, and what they chose.

## Non-goals

- Chains, responses, costs, or effects that target the opponent.
- Spell/Trap cards.
- Token art. The token shows the art-less face.
- A timeout on decisions.

## Anti-goals

- **A stuck match.** A decision that cannot be answered, or a turn player who can still act while a decision is open.
- **Infinite loops.** A token that triggers Slime's effect again.
- **Lua state that lives across calls.**
- **A decision dialog that appears before the replay has shown the Slime dying.**

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. Deferred decision.** The triggering action resolves fully; the engine then enters a "pending decision" state where only the deciding player has legal actions (`choose:*`); a second hook applies the answer | Fits the existing End-phase discard pattern and keeps a fresh Lua state per call. It is the base for a later chain | **owner chose** |
| B. Pause mid-resolution (a Lua coroutine yields) | Needs a Lua state that lives across calls, which contradicts the owner's decision | no |
| C. Choose in advance, when Slime is summoned | No interruption, but the owner cannot decline at the moment, and the flow is odd | no |

## Design

### Card data and token

```yaml
  - id: slime
    ...
    effect:
      script: slime.lua
      text: "Khi bị phá: có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn."
```

- **The token** is created by the script, not listed in the YAML:
  - id `slime_token`, name `Slime con`, ATK 1, DEF 1;
  - `engine.Card` gains `Token bool` (`json:"token,omitempty"`);
  - the token has no `text`, and `Handles("slime_token")` is false, so it never triggers anything.
- **Destroyed token:** it leaves the field and **does not go to the discard**. The `destroy` event is still emitted, with `Card.Token` set, so the log and UI can say it vanished.

### Engine: pending decisions

- **State.** `Game` keeps a FIFO queue of pending offers, `{owner, card}`, plus the open decision, if any.
- **Queueing.** A hook queues an offer through `ctx.offer()` while it runs. In a tie, both Slimes queue in destroy order: defender first, then attacker.
- **Opening.** After any action finishes resolving (inside `Apply`, before it returns), if no decision is open and the queue is not empty, the engine pops the next offer and asks the script for its options (see the hooks below):
  - no options (e.g. no empty slot), or the game is over: the offer is dropped and the next one is tried;
  - otherwise the decision opens, and an event `decision` is emitted with `Player` = the decider, `Card` = the source card, and `Detail` = `open`.
- **While a decision is open:**
  - `LegalActions(decider)` returns only that decision's actions, `choose:<option id>`;
  - `LegalActions(anyone else)` returns nothing, even for the turn player;
  - phases do not advance.
- **The "actor".** `engine.Game.Actor()` returns the player who must act now: the decider when a decision is open, otherwise the current player. Callers that used `Current()` to decide who may act switch to `Actor()`: `match.WaitForTurn`, the UI `legal`, and the agent's status.
- **Answering.** `Apply(decider, "choose:<id>")`:
  1. emits `decision` (`Detail` = `<id>`);
  2. calls the answer hook;
  3. closes the decision;
  4. opens the next queued offer, if any;
  5. returns control to the actor.
- **Game over.** The queue is cleared and no decision opens.
- **Determinism.** Everything is driven by the action log. Same seed and same actions give the same log.

### Lua API v2 (additions; every v1 rule stays)

- **Hooks:**
  - `on_destroyed(ctx)`: unchanged trigger. It may call `ctx.offer()`.
  - `choice_options(ctx)`: called when the decision opens. Returns an array of `{id = string, label = string}`. The ids must be unique, made of `[a-z0-9_:-]`, at most 32 characters, and at most 16 options. An empty array drops the offer.
  - `on_choice(ctx, id)`: called with the chosen id, which is always one of the options just returned.
- **New `ctx` functions:**
  - `ctx.offer()`: valid only inside `on_destroyed`; queues one decision for `ctx.owner`, for this card.
  - `ctx.free_slots(player)`: returns the empty slot indexes, ascending.
  - `ctx.summon_token(player, slot, stance, {id, name, atk, def})`:
    - it is a script error unless the slot is empty and the stance is `attack` or `defense`;
    - stats must be 0–99, `id` must end in `_token`, and `name` must be 1–30 characters;
    - it emits the usual `summon` event (with `slot`) and places the token;
    - it does not use up the turn's once-per-turn summon;
    - the token is marked as having attacked and changed stance this turn, so **it cannot act in the turn it appears**; flags reset at its owner's next Draw phase as usual.
- **Load-time checks** grow: a script defining `on_choice` must also define `choice_options`, and the reverse.
- **Errors.** A script error in `choice_options` drops the offer. A script error in `on_choice` closes the decision with no effect. The match continues either way, as in v1.

### `slime.lua` (shape)

```lua
function on_destroyed(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  for _, slot in ipairs(ctx.free_slots(ctx.owner)) do
    table.insert(opts, { id = "attack:" .. slot,  label = "Tấn công, ô " .. (slot + 1) })
    table.insert(opts, { id = "defense:" .. slot, label = "Phòng thủ, ô " .. (slot + 1) })
  end
  if #opts > 0 then table.insert(opts, { id = "skip", label = "Bỏ qua" }) end
  return opts
end

function on_choice(ctx, id)
  if id == "skip" then return end
  local stance, slot = id:match("^(%a+):(%d+)$")
  ctx.summon_token(ctx.owner, tonumber(slot), stance,
    { id = "slime_token", name = "Slime con", atk = 1, def = 1 })
end
```

### Match, MCP, agent

- **`match`:**
  - `WaitForTurn(p)` returns `your_turn` when `Actor() == p`, so the agent is woken for its own decision during the human's turn;
  - `TurnInfo` gains `Decision *{card, options:[{id,label}]}` when a decision is open for that player.
- **MCP:** `wait_for_my_turn`, `get_state` and `legal_actions` carry `decision` the same way, and answers go through the existing `play` tool with the `choose:*` id. No new tool.
- **Agent prompt (`claude.md.tmpl`):** a short bullet:
  - some effects ask you to decide;
  - you then get `your_turn` with only `choose:*` actions, even on the opponent's turn;
  - pick one with `play`;
  - Slime's copy cannot attack in the turn it appears.
- **`BuildArgs` and the sandbox flags do not change.**

### UI

- **The dialog.** When the human's `legal` holds `choose:*` actions, a modal dialog opens. It reuses the `ConfirmDialog` look and shows:
  - the source card at `detail` size;
  - its effect text;
  - one button per option, labelled with the option's `label`.
- **Dialog keyboard:**
  - arrows move between buttons and Enter picks;
  - **Esc does nothing**, because declining is the explicit "Bỏ qua" option;
  - the duel keys are off while the dialog is open (`useDuelKeys` is already disabled during dialogs).
- **Replay order.** On the agent's turn the dialog opens only after the replay queue has shown the destroy step, by waiting until the replay is idle. Space still skips the replay.
- **The opponent deciding.** When the agent is deciding, the table shows a short status line: `Claude đang quyết định hiệu ứng Slime…`.
- **Log lines:**
  - `decision` `open` reads `Hiệu ứng Slime: chờ <tên người chơi> quyết định`;
  - the answer reads `<tên> chọn: <label>`, with the label taken from the matching option, or the id if it is unknown;
  - a destroyed token reads `Slime con biến mất`.
- **The token on the board** shows the art-less normal face with the name `Slime con`. It is not in the catalogue, so `cardArt` falls back to no art, as it already does.

### Docs and TODO

- `CLAUDE.md`:
  - the Lua sandbox section lists API v2 (`offer`, `free_slots`, `summon_token`, and the two new hooks);
  - the keyboard model mentions the decision dialog;
  - the hidden-information section notes that decisions are public.
- `docs/HowToPlay.md`: "Hiệu ứng" gains Slime and the decision rule.
- `TECHNICAL_OVERVIEW`: pending decisions and `Actor()`.
- `TODO.md`: `EFX-002` keeps Spell/Trap and the chain, and notes that choices shipped.

## Constraints

- **Every invariant stays:**
  - loopback and the Host allowlist;
  - the agent sandbox (unchanged `BuildArgs`);
  - hidden information (`TestNoLeakAcrossTools` green; decisions carry only public data);
  - the deterministic shuffle;
  - file permissions;
  - the Lua sandbox: a fresh state per call, same removals, same 50 ms deadline.
- **Tests that must exist:**
  - **Slime destroyed in the turn player's attack, owner = the non-turn player:**
    - the decision opens after the attack fully resolves (damage applied);
    - the turn player has no legal actions;
    - the owner's legal actions are exactly the options;
    - answering summons the token with the right stats, slot and stance;
    - the turn player's actions come back.
  - **Skip:** no token is summoned, and play resumes.
  - **No empty slot:** no decision opens.
  - **A tie with two Slimes:** two decisions in destroy order; when the first fills the last slot, the second is dropped.
  - **The token is destroyed:** not in the discard, no effect fires, and the `destroy` event has `token: true`.
  - **The token cannot attack or change stance** in the turn it appears, and can on its owner's next turn.
  - **Game over while an offer is queued:** no decision opens.
  - **Determinism:** same seed and same actions, including choices, give an identical log with the real runner.
  - **`WaitForTurn` wakes the agent** for a decision during the human's turn, and `play` with `choose:*` works over MCP. A turn player's `play` during an open decision is refused.
  - **Script errors** in `choice_options` and in `on_choice` keep the match going.
  - **Load checks:** `on_choice` without `choice_options`, and the reverse.
  - **UI:**
    - the dialog opens on `choose:*` legal;
    - Esc does nothing;
    - Enter picks;
    - the dialog waits for the replay to be idle;
    - the opponent-deciding status line;
    - the log lines.
  - **The anti-drift guard** for Slime's text against its behaviour.
- **Gates:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## My calls after the builder check (the owner can override them)

- **The decision is part of the public view.**
  - `PlayerView` gains `decision *{decider, card, options:[{id,label}]}`, present while a decision is open. Both seats see it in full: decisions are public.
  - The human dialog, the "Claude đang quyết định…" status line, MCP results and `TurnInfo` all read it. A reload or reconnect therefore restores it, with no reliance on the log.
  - Wherever the UI or agent logic decides who may act, it uses `Actor()` (exposed in the view as `actor`), not `current`.
- **The agent waits while the human decides during the agent's turn.**
  - `legal_actions` and the `play` result are empty for the agent, and `view.decision.decider` is the human.
  - `wait_for_my_turn` returns `still_waiting` until the human answers, then `your_turn`.
  - The prompt bullet says: "if `view.decision` exists and you are not the decider, call `wait_for_my_turn`; do not end your turn."
  - A test checks that the agent seat's `play` during an open decision is refused, and that `wait_for_my_turn` wakes it after the human answers.
- **The `decision` events are public.**
  - `ViewEvents` keeps them in full for both seats, including `Card` (the source card, already public in the discard) and the chosen id.
  - A leak test checks that the human's hand never appears in any decision event or view field.
- **Options live in the engine.** They are stored in `Game` when the decision opens, because `LegalActions` never calls Lua.
- **The log line names the source card** from the event, not a hard-coded "Slime".

## Left to the builder

- The exact Go types and names for the queue and the decision.
- The dialog layout within the theme.
- How the UI detects "replay idle", reusing `useReplay`.
- The internal helper names in `internal/effects`.

## Out of scope

- Chains and responses, costs, targeting the opponent, Spell/Trap (`EFX-002` remains open).
- Token art.
- Decision timeouts.
- Effect animations.
