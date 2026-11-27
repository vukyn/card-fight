# Continuous spells, the side attack lock and Forest Labyrinth (`RUL-015`, `EFX-046`) — design

Date: 2026-11-27. Status: approved by the owner ("duyệt", 2026-11-27, on the design as proposed in chat).

## Intent

Mê cung rừng rậm (`EFX-034`): "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không
được tấn công. Mỗi End phase của bạn: mất 3 HP." It needs two pieces the engine lacks:

- **`RUL-015`:** a fourth spell kind, **Liên tục** (`continuous`). It sits in a Phép/Bẫy zone attached
  to no unit, lives a number of its owner's turns and may cost an upkeep in HP.
- **The side half of `EFX-046`:** while such a spell says so, no unit of the other side can attack. The
  per-unit half shipped with `EFX-038`.

As with Binding Roots, the engine pieces and the card ship together, so one playable card comes out.

## Owner decisions (2026-11-27, in `TODO.md` before this design)

- **How turns count.** The owner's own turns count, the cast turn included. At each own End phase the
  card pays its upkeep, then ticks down by 1; at 0 it goes to the graveyard.
  - Cast in turn T with `turns: 3`, it pays and ticks at the End of T, T+2 and T+4, then leaves.
  - So it locks the opponent's turns T+1 and T+3.
- **An upkeep that cannot be paid.** When HP ≤ the upkeep, the card is destroyed (to the graveyard)
  and no HP is lost.
- **Mê cung's numbers.** Upkeep 3 HP, `turns: 3`, at most 1 copy per deck.
- **Removal.** It can be destroyed like any Phép/Bẫy (Gió lốc, Làng goblin's destroy branch).
- **This design.** Data, not a script. The card is named Forest Labyrinth / Mê Cung Rừng Rậm, its
  emblem is an hourglass, and the upkeep is paid after the Cuối lượt effects.

## Goals

- A data-driven continuous spell kind: a lifetime, an optional upkeep, and one lasting effect today,
  the side attack lock.
- Forest Labyrinth ships playable, with the art once the owner supplies it.
- Both seats see the countdown and the lock: in the views, on a pill, in the log and in the agent
  prompt.

## Non-goals

- Lua hooks on a continuous spell: no `on_*` and no script. A card that needs one comes later, under
  the owner rule "a per-card extra = an optional Lua hook".
- Any other lasting effect (an ATK aura, a summon lock). Each is a new data key when a card needs it.
- Changing the per-unit lock or Binding Roots.

## Anti-goals

- The UI or MCP working out the lock themselves. They read `legal`, `attacks_locked` and `turns_left`.
- An upkeep that can end the game, or that is paid when the HP is not there. It never deals damage.
- Hidden information: a continuous spell is face up, like an equip.

## Approaches

1. **Data-only (chosen).** Card data `continuous: { turns, upkeep_hp, lock_opponent_attacks }`, and the
   engine owns the lifetime, the upkeep and the lock. This matches the owner rule "same rule with
   another number = data" and the equip / environment precedent.
2. **A Lua hook per continuous effect** (for example a gate the engine asks before listing attacks). It
   is more flexible, but a new sandbox surface no card needs yet, and it is slower on every
   `LegalActions`.
3. **A countdown counter on an environment.** Rejected: the environment zone holds one card that is
   replaced on every cast, and the owner asked for a Phép/Bẫy zone.

## Rules

### Card data (`internal/cards`)

- `type: spell`, `spell: continuous`, plus:
  - `continuous: { turns: 1-9, upkeep_hp?: 1-99, lock_opponent_attacks: true }`;
  - `text:` (1 to `maxFieldText` characters), as for an equip or an environment.
- Load errors:
  - a missing `continuous`;
  - `turns` out of range;
  - `upkeep_hp` out of range;
  - no lasting effect (`lock_opponent_attacks` must be true; it is the only one today);
  - effects or a script on a continuous spell;
  - `continuous` on any other card.
- Engine type: `Card.Continuous ContinuousStats` (`json:"continuous,omitzero"`) with `Turns`,
  `UpkeepHP` and `LockOpponentAttacks`. New constant `SpellContinuous = "continuous"`.

### Cast and the zone (`internal/engine`)

- The action `cast:<h>` (type `cast`) is listed in the owner's Main 1 / Main 2, with no decision open
  or queued, while a Phép/Bẫy zone is free.
- The card takes the **lowest free zone** (the trap's rule) as `SpellSlot{Card, EquipTo: -1, TurnsLeft:
  Turns}`.
- Event `cast`: `detail` `continuous`, `zone` the zone.
- `SpellSlot.TurnsLeft` is in both views as `turns_left` (omitted when 0, so equips and traps do not
  carry it).

### The side lock (`EFX-046`)

- `g.attacksLocked(p)` is true while `other(p)` has a continuous spell with `LockOpponentAttacks` in a
  Phép/Bẫy zone.
- `attackActions(p)` returns nothing while it holds: no monster attack, no direct attack, no Bay
  direct attack, no extra attack.
- Changing stance, activations and `to_battle` stay legal.
- `SideView.attacks_locked` is true (omitted when false) on the side whose units cannot attack, in
  both seats' views.
- It is read live, never stored, so destroying the spell lifts the lock at once.

### Upkeep and lifetime (End phase)

In the `PhaseEnd` case, after `turnEnd()` and before `endPhase()` (the discard and turn pass), for each
of the current player's continuous spells in ascending zone order (the step stops at game over):

1. **Upkeep due** (`upkeep_hp > 0`):
   - **HP > upkeep:** pay it. The HP drops (never to 0) with a `cost` event: player, `card` = the
     spell, `amount`, `zone`.
   - **Otherwise:** the spell is destroyed through `destroySpellZone` (`destroy` event with its zone and
     `detail` `"upkeep"`), no HP is lost, and no tick follows.
2. **Tick.** `TurnsLeft--`. At 0 the spell goes to the graveyard (`destroy` event, its zone, `detail`
   `"expired"`).

The End phase runs this once, on entering End. The pause for decisions and the discard does not
repeat it.

### Forest Labyrinth

| id | no | name / name_vi | type | rarity | faction | data |
|---|---|---|---|---|---|---|
| `forest_labyrinth` | 50 (48 when designed; Dragon Tomb and Goblin Trap took 48-49 first) | Forest Labyrinth / Mê Cung Rừng Rậm | spell, continuous | epic | forest | `continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true }` |

- **Text** (the owner's): "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được
  tấn công. Mỗi End phase của bạn: mất 3 HP."
- **`data/limits.yaml`:** `forest_labyrinth: 1`.
- **Printings:** `normal` and `foil`, both with `forest_labyrinth.webp`. The owner supplied the image
  on 2026-11-27. It is cropped to remove Gemini's ✦ mark, and its record is
  `data/cards/art/forest_labyrinth.md`.

## Agent

The prompt (`claude.md.tmpl`) gets four things:

- **The Liên tục kind:** `turns_left`, the upkeep at your End phase and expiry at 0.
- **`attacks_locked`:** your side has no `attack:*` while the opponent's continuous spell stands, and
  you remove it with Gió lốc or Làng goblin.
- **Forest Labyrinth:** HP planning, since the upkeep is 3 per own End phase and the card is destroyed
  when HP ≤ 3.
- **Prompt test:** `TestPromptContinuousSpells`.

MCP results need no change; views carry the new fields. An MCP test checks the agent's view under the
lock.

## UI

- **Types:**
  - `spell` gains `"continuous"`, and `Card.continuous?` is added;
  - `SpellSlot.turns_left?` and `SideView.attacks_locked?` are added.
- **Kind label and emblem:** `SPELL_KIND_LABEL.continuous = "Liên tục"`. `TypeEmblem` uses
  `LuHourglass` (a circle, like every spell), and `typeName` reads "Lá Phép Liên tục".
- **Spell strip:** a pill "N lượt" (`data-turns-left`).
- **Locked side:** every unit shows the "Bị trói" pill (`CounterPills` `attackLocked`). The hidden
  slot text and the detail note read "Bị trói: không tấn công được khi <tên lá> còn trên sân", naming
  the first locking continuous spell on the other side, which is public.
- **Log lines:**
  - a `cost` event carrying a card appends "(<card>)";
  - `destroy` with `detail: expired` reads "<card> hết hạn";
  - `destroy` with `detail: upkeep` reads "<card> bị phá: không đủ HP trả phí duy trì".
- **Rules text** in `docs/HowToPlay.md` and `HowToPlayDialog`, with the same wording in both.
- **Stories:**
  - `Board/SpellZone` with a countdown;
  - `Board/FieldRow` with a side lock;
  - `Pages/DuelPage` covering the cast, the upkeep and the expiry;
  - `Card/CardTypeFrames` with the new emblem.

## Constraints

- **Replay:** every action still goes through `Apply` / `LegalActions`, and nothing here draws RNG, so
  a seed replays the match.
- **Removal:** `destroySpellZone` is the single removal path, so Gió lốc and Làng goblin work
  unchanged.
- **Docs:** `CLAUDE.md` gets a **Continuous spells** paragraph and updates to the spell-kind lists.
  `TODO.md` closes `RUL-015` and `EFX-046` and updates `EFX-034` (Mê cung shipped).

## Left to the builder

- Test names and file layout.
- The exact log, pill and prompt wording within the meaning above.
- Whether `checkSpellKind` and `parseFieldSpell` grow, or a `parseContinuous` sits beside them.
- The pool-count, price and faction pins that need bumping.
