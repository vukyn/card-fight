# Targeting an opponent's monster, the attack lock, and Binding Roots (`EFX-038`, `EFX-046`) — design

Date: 2026-11-27. Status: approved by the owner (2026-11-27: "B", then "duyệt"). A locked unit keeps its
activations: a locked Battle Mage still deals its 2 damage, and a locked Dark Knight may still pay 2 HP
for an extra attack it cannot use. The prompt warns the agent about that waste, and no gate changes.

## Intent

Rễ quấn (`EFX-034`, owner-approved text: "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt
tới của đối thủ.") needs two engine pieces that do not exist:

- `EFX-038`: an effect cannot read or act on an opponent's monster. Lua sees only its own field
  (`ctx.own_field()`); the only cross-side action is `destroy_spell` (Gust), and it reaches spells only.
- `EFX-046`: nothing can stop a monster from attacking. Attack legality reads only stance, `Attacked`,
  `ExtraAttacks` and the summon turn.

The owner chose (2026-11-27, option "B") to build both pieces **together with the card**, so one playable
card ships. `EFX-038` alone would ship nothing visible.

## Goals

- Effects can list the opponent's field monsters (public information) and lock one chosen monster out of
  attacking.
- Binding Roots ships as a playable card, with its art.
- The agent and the human both see the lock (view field, log line, pill on the slot) and the legal
  actions already reflect it.

## Non-goals

- The **side lock** of `EFX-046` (Mê cung rừng rậm: "quái của đối thủ không được tấn công" while a
  continuous spell is on the field). It needs `RUL-015`; `EFX-046` stays open for that half.
- Any other action on an opponent's monster (destroy, return, ATK change, stance change). They are added
  when a card needs them.
- An engine-built target step (card data declaring a target). See Approaches.
- Effect targeting counting as "bị nhắm đến" (`self_destruct: targeted`). It stays attack-only. No shipped
  card uses the condition.

## Anti-goals

- The UI or MCP evaluating the lock. Both only read `legal` and the view.
- A lock that outlives the turn it is meant for, or survives the unit leaving the field.
- Any hidden-information leak: the read covers only face-up field monsters, which both seats already see.

## Approaches

1. **The script picks, the engine locks (chosen).** Two Lua calls: `ctx.opp_field()`, a mirror of
   `own_field()`, and `ctx.lock_attack(slot)`, allowed only in a cast's `on_choice`. The script builds
   the public decision itself, the way Gust and Dragon Heart do. Smallest change. It follows the existing
   `offer` / `choice_options` / `on_choice` pattern, and the engine still owns the rule (the lock and its
   expiry).
2. **The engine builds the target step.** Card YAML declares `target: opponent_monster`, the engine opens
   the decision (like the trap window), and the script receives `ctx.target`. Closer to YGOPro, but it is
   a second decision mechanism beside `offer`, it costs far more, and no other card needs it yet.
3. **A data-only lock** (`spell: instant` + `lock_attack: true`, no script). Rejected: an instant spell
   must have effects and a script, and the pick still needs a decision.

The owner handed the how to the builder; option 1 is the builder's pick.

## Rules

### `ctx.opp_field()` (Lua API v21)

- Read-only. Returns a fresh Lua array of the **opponent's** field units in slot order, tokens included,
  either stance.
- Each entry has the same fields as `own_field()`: `{slot, id, name, def, faction}` (`faction` is `""`
  for a token or a card without one).
- Both `own_field()` and `opp_field()` entries gain `attack_locked` (boolean, true while the unit's lock
  is active).
- Allowed in the same hooks as `own_field()`: `choice_options`, `on_choice`, `can_activate` and
  `can_cast`. Elsewhere it raises (and the engine answers nil).
- It is public information: every field monster is face up in both seats' views.

### `ctx.lock_attack(slot)` (Lua API v21)

- Locks the **opponent's** unit in `slot` (0-based): it cannot attack until the end of its owner's next
  turn.
- Allowed only in `on_choice` with `ctx.trigger == "cast"`. Anywhere else it is a script error.
- An empty slot, an out-of-range slot or a non-integer slot is a script error, and nothing changes.
- After game over it does nothing.
- Locking an already-locked unit only re-sets the same expiry.
- Engine side: `EffectAPI.LockAttack(slot int) error`, with an `ErrBadLock` sentinel like
  `ErrBadDestroySpell`.

### The lock (engine)

- A new unit field `AttackLockTurn int` (`json:"-"`): the last turn number in which the unit cannot
  attack. `lock_attack` sets it to `g.turn + 1`.
  - Turns count per player turn (`g.turn++` at each turn end).
  - A cast happens only in the caster's own Main 1 / Main 2, so `g.turn + 1` is always the opponent's
    next turn.
- The lock is active while `g.turn <= AttackLockTurn`. No reset step is needed, because it simply
  expires.
- `attackActions` skips a unit whose lock is active. That covers every attack: monster targets, a direct
  attack, Bay's extra direct attack and `ExtraAttacks`. Changing stance and activations stay legal.
- The lock belongs to the unit (`*Unit`). It goes when the unit leaves the field by any route, because
  a new unit starts at zero. A Bất tử save keeps the same unit, so the lock stays.
- Event `lock` (`EvLock`): `player` = the locked unit's owner, `card` = the locked unit's card,
  `slot` = its slot, `detail` = `"attack"`. It is public.
- Views: a unit carries `attack_locked: true` (omitted when false) while the lock is active, in both
  seats' views. It is set only on view copies, like `atk_aura`.

### Binding Roots

| id | no | name / name_vi | type | rarity | faction | effect (`cast`) |
|---|---|---|---|---|---|---|
| `binding_roots` | 47 (45 when designed; Dragon Sanctuary and Knight Commander took 45-46 first) | Binding Roots / Rễ Quấn | spell, instant | rare | forest | "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ." |

- **Name:** "Binding Roots" is the builder's proposal. The Vietnamese name is the owner's, and the
  English name was picked to avoid an existing game's spell name.
- **Script (`binding_roots.lua`):**
  - `can_cast`: the opponent has at least one unit whose `attack_locked` is false. So the spell is never
    cast for nothing (the owner's ruling for spells, as for Forest Rain).
  - `on_cast`: `ctx.offer{}`, a **public** decision with **no skip**, like Gust.
  - `choice_options`: one `slot:<n>` option for each unlocked opponent unit, labelled
    `<name> (ô <n+1>)`.
  - `on_choice`: `ctx.lock_attack(n)`.
- **Valid targets:** any opponent unit, tokens included, in either stance. A defence-stance monster can
  change stance and attack in its turn, so it is a real target. Khiêu khích does not limit the pick.
- **Printings:** `normal` and `foil`, both with `binding_roots.webp`. The owner supplied the image on
  2026-11-27. It is already in `data/cards/images/`, and its record is `data/cards/art/binding_roots.md`.

## Agent

- The prompt (`claude.md.tmpl`) gets one line on Binding Roots and one on `attack_locked`:
  - a locked monster has no `attack:*` in `legal` until the end of its owner's next turn;
  - count that when weighing the opponent's next attacks;
  - a locked own monster can still change stance and activate.
- The `play` description needs no change.
- Guards: a prompt test (`TestPromptBindingRoots`), and an MCP test where the agent's view shows
  `attack_locked` on its own unit and that unit has no attack in `legal`.

## UI

- `ui/src/types/game.ts`: `attack_locked?: boolean` on a unit.
- **Field slot:**
  - a pill **"Bị trói"** beside the counter pills (the slot that today shows `+N lượt đánh`);
  - its accessible text is "Không tấn công được đến hết lượt tới";
  - its colour is the Rừng faction token.
- **Detail panel:** the same line.
- **Log:** a `lock` line, "<card> của <owner> bị trói: không tấn công được lượt tới".
- **Stories:** a field slot with the pill, and a `Pages/DuelPage` replay of the cast. The cast already
  plays through the existing `cast` flight and the decision dialog.
- **Rules text:** the card and the lock in `docs/HowToPlay.md` and `HowToPlayDialog` (edit both, same
  wording).

## Constraints

- Every action still goes through `Apply` / `LegalActions`. A seed plus the log still replays the match,
  because the lock uses no RNG.
- The Lua sandbox rules hold: a fresh state per call, and no engine state beyond the two new calls.
- `CLAUDE.md` gets the API v21 entry (both calls, their hooks and errors) and a short **Attack lock**
  paragraph with its guards.

## Left to the builder

- Test names and file layout.
- The exact log, pill and prompt wording within the meaning above.
- The `TODO.md` / `docs/decisions.md` bookkeeping, done with the writing-todo rules:
  - close `EFX-038`;
  - keep `EFX-046` open for the side lock only;
  - update `EFX-034` (Rễ quấn shipped as Binding Roots).
- Bumping the pool-count and price tests (`TestBasicPoolHasFortyFourCardsNormalFirst`,
  `TestShippedCardPrices`) and any test that pins the card list.
