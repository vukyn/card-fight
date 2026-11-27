# A trigger on an equip, and Seed of Life (`EFX-048`) — design

Date: 2026-11-28. Status: approved by the owner ("duyệt", 2026-11-28, on the design proposed in chat).

## Intent

Hạt giống sự sống (`EFX-034`) reads "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP." The
engine has three gaps for it:

- An equip cannot carry an effect.
- An equip must grant ATK, Bất tử or Khiêu khích.
- Nothing fires when an equipped monster is destroyed.

The engine piece and the card ship together, as for Binding Roots and Forest Labyrinth.

## Owner decisions (2026-11-28)

- **A new keyword, not "Bị phá".** Trigger `equip_destroyed`, label **"Khi quái được gắn bị phá"**,
  equips only. "Bị phá" on an equip would read as "when this card is destroyed" (by Gust, for example).
- **When it fires:** only when the equipped monster is destroyed through `g.destroy`, which covers
  battle, Tự huỷ and Goblin Trap's destroy.
- **When it does not fire:**
  - a Bất tử save;
  - Hiến tế (the summon cost, `sacrifice_self`, `ctx.sacrifice`);
  - Thu hồi or a return to hand;
  - the equip itself leaving while the monster lives;
  - after game over.
- **Order:**
  1. the monster's `destroy` event;
  2. each firing equip, in ascending zone order: its `effect` event (`detail` `equip_destroyed`), then
     its hook, then its own `destroy` event and the graveyard;
  3. the monster's own Bị phá, then Xuống mộ.
- **Data:** an equip with an effect may grant no stat, as an environment with an effect may omit its ATK.
- **The card:** `seed_of_life`, no 51, **Seed of Life** / Hạt Giống Sự Sống, rare, Phe Rừng,
  `equip: { faction: forest }`, and a script that calls `ctx.heal(4)`.

## Goals

- Equips can run a Lua hook when their monster is destroyed.
- Seed of Life ships playable, with its art.

## Non-goals

- Other equip triggers, such as "when equipped" or "when this equip leaves". They come when a card needs
  them.
- A trigger on an environment or a continuous spell.

## Anti-goals

- A trigger that fires on a non-destroy leave. Hiến tế, Thu hồi and return-to-hand are not "bị phá".
- A heal that could save a player from lethal battle damage. Battle damage is applied before destroys
  (owner ruling 2026-11-26), and the hook does not run after game over.

## Approaches

1. **A Lua hook on a new trigger (chosen).** `effects.list: [{trigger: equip_destroyed, text}]` and
   `on_equip_destroyed(ctx)`. This follows the owner rule "a per-card extra = an optional Lua hook at the
   engine-owned moment", and it lets later equips draw or deal damage.
2. **Data only** (`equip: { heal_on_destroyed: 4 }`). Narrower, and every new reaction would need a new
   key.
3. **Reuse `destroyed` ("Bị phá").** Rejected: it misreads on an equip (see the owner decisions).

## Rules

### Keyword and data (`internal/cards`)

- **Keyword.** `cards.TriggerEquipDestroyed = engine.TriggerEquipDestroyed = "equip_destroyed"`, live,
  label "Khi quái được gắn bị phá". Colour token `keyword.equip_destroyed`, with its own hue (`text` and
  `textOnDark`). Its explain says the monster this card is attached to is destroyed: in battle (not when
  Bất tử saves it), by Tự huỷ or by an effect, but not by Hiến tế or Thu hồi. It is served by
  `GET /api/keywords`.
- **What an equip may now carry.** An equip may have `effects` with exactly one effect, whose trigger is
  `equip_destroyed`, and a script.
- **Load errors:**
  - `equip_destroyed` on any card that is not an equip;
  - any other trigger on an equip;
  - more than one effect on an equip;
  - an equip with no effect and no grant (the old rule stands without an effect).
- **Text.** An equip with an effect still needs `text:`. The UI draws the effect body instead, the same
  `hasEffectBody` rule environments use.

### Engine (`internal/engine`)

- **Optional interface.** `EquipEffects { OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card) }`,
  asserted like `HealEffects`. Without it nothing fires and no event is logged.
- **`leaveField` callback.** `leaveField` gains an optional `onEquip func(z int, equip Card)`. It is called
  for each attached equip, in ascending zone order, before that equip's `destroySpellZone`. `leaveField`
  stays the only code that writes nil into a monster slot. Only `destroy` passes the callback.
- **When it fires.** In `destroy`, the callback fires an equip that lists `equip_destroyed` and is handled,
  while the game is not over:
  - event `effect`, with `player` the owner, `card` the equip, `zone`, and `detail` `equip_destroyed`;
  - then `OnEquipDestroyed`.
  - An effect API with no source unit (`unit` nil, `slot` -1), as for an environment or `on_summoned`.
- **Permissions.** The API carries the trigger `equip_destroyed` with `on_destroyed`'s permissions:
  `offer`, `draw`, `summon_token`, `heal` and `damage`, plus the read-only getters. Everything else
  raises, including `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `summon_card`, `summon_self` and
  `lock_attack`.
- **Offers.** An offer opened by the hook has the equip as its source card and no source unit.

### Lua (`internal/effects`)

- **Hook.** `on_equip_destroyed(ctx)` is mapped from the trigger. It is a load error without an
  `equip_destroyed` effect, and the reverse is a load error too.
- **Sandbox.** It allows what `on_destroyed` allows. The Lua API comment moves to the next version.

### Seed of Life

| id | no | name / name_vi | type | rarity | faction | data | effect |
|---|---|---|---|---|---|---|---|
| `seed_of_life` | 53 (51 when designed; Knight's Challenge and Declaration of War took 51-52 first) | Seed of Life / Hạt Giống Sự Sống | spell, equip | rare | forest | `equip: { faction: forest }` | `equip_destroyed`: "hồi 4 HP." |

- **Text:** "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP."
- **Script:** `on_equip_destroyed(ctx)` calls `ctx.heal(4)`. The heal is partial at the cap and does
  nothing at full HP.
- **Synergy:** Sylvan Sovereign's Khi hồi máu answers this heal, as it answers any heal.
- **Printings:** `normal` and `foil`, both with `seed_of_life.webp`. The owner supplied the image on
  2026-11-28. It is cropped to remove Gemini's ✦ mark, and its record is `data/cards/art/seed_of_life.md`.

## Agent, UI and docs

- **Agent prompt:** one line for the keyword and one for the card. Guarded by
  `TestPromptEquipDestroyed`.
- **UI:**
  - the keyword colour token;
  - the fixture keyword list;
  - the rules-guide keyword tab, which reads `/api/keywords`;
  - an equip with an effect shows its effect body rather than `text`;
  - the log already prints `effect` lines with the keyword label.
- **Rules text:** `docs/HowToPlay.md` and `HowToPlayDialog`, with the same wording in both.
- **Project docs:**
  - `CLAUDE.md`: the keyword list, the Lua API entry and a short **Equip trigger** paragraph;
  - `TODO.md`: close `EFX-048`, and update `EFX-034` to 1 of 8 left, Bẫy dây leo.

## Left to the builder

- Test names and file layout.
- The keyword's hue and the exact explain wording.
- Whether the engine reuses `hookDestroyed` for the API kind or adds `hookEquipDestroyed`. Either way
  the permissions must equal `on_destroyed`'s.
- The keyword-count pins.
