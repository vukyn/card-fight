# Cancelling an attack, and Vine Trap (`EFX-034`) — design

Date: 2026-11-28. Status: approved by the owner ("duyet", 2026-11-28). The owner chose option A ("A",
2026-11-28) on whether a cancelled attack counts as made.

## Intent

Bẫy dây leo is the last of the eight approved Phe Rừng cards (`EFX-034`). It reads "Khi quái đối thủ tấn
công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ."

The trap machinery shipped with `RUL-012`. A trap hook is read-only, and its result can only lower the
attacker's ATK (`attacker_atk`) or move the attack (`redirect`, `EFX-035`). Two things are missing:

- cancelling the attack;
- changing the attacker's stance.

The engine piece and the card ship together, as for Knight's Challenge.

## Owner decisions (2026-11-28)

- **A cancelled attack counts as the attacker's attack (option A).**
  - The unit is spent exactly as `resolveAttack` spends it: `Attacked = true`, or one `ExtraAttacks` used
    when it had already attacked.
  - So `ctx.attacked` is true: Squire gets no Thiện at Cuối lượt, and Battle Mage cannot activate in Main 2.
  - A Dark Knight whose extra attack is cancelled loses that extra attack.
  - Reason: the attacker chose to attack, so a cancelled attack costs it the attack.
- **The card:** a trap, rare, Phe Rừng, trigger `attacked`. Stats and rarity were proposed in the `TODO.md`
  table and approved with it (2026-11-27).

## Goals

- An attack trap can cancel the attack and send the attacker to Phòng thủ.
- Vine Trap ships playable, with its art and prompt record.

## Non-goals

- Cancelling a summon, or any trap answering something other than an attack.
- Changing a stance from a non-trap hook. `attacker_stance` exists only in a trap result.
- Ending the battle phase or the turn.

## Anti-goals

- A cancelled attack must never resolve, deal damage or fire anything of the attack: no `attack` event, no Khi
  tấn công, no Tiêu diệt, no Thu hồi, no `after_attack` self-destruct.
- Nothing about a face-down trap may leak before it fires. The window already guarantees this, and this design
  adds nothing hidden.

## Design

### The Lua result (Lua API v27)

`on_trigger` of an `attacked` trap may return two new keys:

- **`cancel = true`** cancels the attack.
- **`attacker_stance = "defense"`** sends the attacker to Phòng thủ.
  - It needs `cancel = true`, because an attack cannot go on from Phòng thủ.
  - `"defense"` is its only value. The attacker is always in Tấn công, so `"attack"` would do nothing.

These results are invalid:

- `cancel` with anything other than `true`;
- `attacker_stance` with anything other than `"defense"`, or without `cancel`;
- `cancel` together with a non-zero `attacker_atk`, or with `redirect`.

An invalid result follows the existing convention for a bad result: it is logged, the attack resolves as if
the trap returned `{}`, and the trap is still spent.

Engine side: `engine.TrapResult` gains `Cancel bool` and `AttackerStance Stance`. The engine ignores
`AttackerStance` without `Cancel`, and ignores `AttackerATK` and `Redirect` with `Cancel`. This second guard
sits behind the Lua validation, as `attacker_atk` already has one.

### The engine (`answerTrap`)

After the trap fires, the order is unchanged up to the graveyard:

1. `trap`;
2. `effect` (`detail` `attacked`);
3. `on_trigger`;
4. the trap goes to the graveyard.

Then, when the result has `Cancel`:

- If the game is not over and the same `*Unit` is still in the attacker's slot:
  1. spend the attack as `resolveAttack` does (one shared helper, so the two cannot drift);
  2. set `Stance = StanceDefense` when `AttackerStance` is `defense`;
  3. emit a new public event **`attack_cancel`**: `player` = the attacker's owner, `card` = the attacker,
     `slot`, and `detail` = `"defense"` when the stance changed (empty otherwise).
- The attack is not resumed. `pendingAttack` is cleared, and no `attack` event follows.
- A cancelled attack never opens the redirect decision.

The forced stance change does not set `StanceChanged`. `Attacked` already blocks a stance change for the rest
of the turn, and `StanceChanged` resets at the owner's next turn start. That turn, the owner may switch the
unit back to Tấn công as usual.

### The card

- `vine_trap`, no 54, **Vine Trap** / `name_vi` **Bẫy Dây Leo**, `type: trap`, rare, `faction: forest`.
- `effects.list`: one effect, trigger `attacked`, text "huỷ đòn tấn công đó, quái tấn công chuyển sang thế
  Phòng thủ." (the owner's sentence after its colon). The UI prefixes the label "Khi bị tấn công".
- No `can_trigger`: every attack opens the window, as long as the trap was set in an earlier turn. That
  includes an attack on a monster, a direct attack and a Bay direct attack.
- `on_trigger` returns `{ cancel = true, attacker_stance = "defense" }`.
- Printings `normal` + `foil`, image `vine_trap.webp`, prompt record `data/cards/art/vine_trap.md`.

### UI

- Log line for `attack_cancel` (`describeEvent`): "Đòn tấn công của <card> bị huỷ", plus "; <card> chuyển
  sang thế Phòng thủ" when `detail` is `defense`. The builder picks the exact wording.
- The board needs no new code: the stance comes from the next state snapshot.
- A story shows the whole sequence: `declare` → `trap` → `effect` → `attack_cancel`, with the attacker turned
  to Phòng thủ (`Pages/DuelPage` `VineTrapCancel`).
- Rules text: `docs/HowToPlay.md` and `HowToPlayDialog` (edit both).

### Agent

The prompt (`claude.md.tmpl`) needs two edits:

- Its trap section says "Đòn tấn công vẫn diễn ra". Change it to say that a trap may cancel the attack:
  `attack_cancel`, the unit counts as having attacked, and it may go to Phòng thủ.
- Add a Vine Trap line.

`TestPromptTraps` pins both.

### Docs and records

- `CLAUDE.md`: Lua API v27, the result keys and `attack_cancel`, beside **Redirecting traps**.
- `TODO.md`: close `EFX-034`.
- `docs/decisions.md`: the record.
- The pool and faction pins move to 54 cards.

## What is left to the builder

- The helper's name, the exact log wording and the story's shape.
