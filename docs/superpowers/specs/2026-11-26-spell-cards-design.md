# Spell cards — design (`RUL-011`)

Approved by the owner on 2026-11-26 (brainstorm + builder check).

## Intent

Every card today is a monster. The owner wants **Spell cards (Phép)** so each faction can get deeper without adding more monsters (`EFX-032`..`EFX-035`). Trap cards (`RUL-012`) come later and will reuse the zone built here.

**Goal:** a player can cast spells of three kinds, and four first spells ship in the `BAS` series.

**Non-goals:**
- traps, face-down cards and response windows (`RUL-012`);
- casting in the opponent's turn;
- targeting opposing **monsters** (`EFX-036`).

**Anti-goal:** a spell slipping onto a monster path. A spell must never be summoned, sacrificed, counted by Hiện diện or returned by a monster search, because each of those paths assumes a card with ATK/DEF.

## Owner decisions (2026-11-26)

- **Three kinds:**
  - **Dùng ngay (instant):** resolves at once, then goes to the graveyard.
  - **Trang bị (equip):** sits in a Phép/Bẫy slot, attached to one of its owner's monsters. It goes to the graveyard when destroyed, or when that monster leaves the field.
  - **Môi trường (environment):** sits in the environment zone with a continuous effect until destroyed.
- **Board, per player:**
  - the 3 monster slots stay as they are;
  - **3 Phép/Bẫy slots** sit directly under them;
  - **1 environment zone** sits beside the monster row, as in Yu-Gi-Oh.

  ```
  [MT] [Q1][Q2][Q3]  [Mộ]
       [P1][P2][P3]  [Deck]
  ```
- **When:** only in the owner's own Main 1 / Main 2, never in the opponent's turn.
- **Hand limit:** spells count toward `MaxHand` (5).
- **No per-turn cast limit** (owner, after the builder check): a player may cast any number of spells in a turn. A limit, when one is wanted, comes from the card's own text ("chỉ một lần mỗi lượt") or from `data/limits.yaml`, never from a global rule.
- **The agent casts spells** like the human, through `play` and the `cast` ids in `legal`. The owner rebuilds the shipped decks later, so `data/decks` stays unchanged in this work; agent casting is proven by tests with a synthetic deck.
- **Implementation (approach B):**
  - instant spells are Lua (`on_cast`);
  - equip and environment effects are **card data**, applied by the engine with no Lua call. A Lua hook is added only when a card needs something data cannot say (the owner's data-vs-Lua rule).
- **Wording rule:** "trên sân" means both players' fields. Only "trên sân của bạn" means the owner's side.
- **First four spells:**

  | name (proposal) | kind | text | data / script |
  |---|---|---|---|
  | Lục túi | instant | Bỏ 1 lá trên tay, rồi rút 2 lá. | `lucky_rummage.lua`: castable only with ≥ 1 other card in hand |
  | Gió lốc | instant | Phá 1 lá Phép/Bẫy trên sân. | `gust.lua`: castable only while one is on the field |
  | Kiếm sắt | equip | Quái được trang bị +2 ATK. | `equip: { atk: 2 }` |
  | Rừng cổ thụ | environment | Mọi quái Phe Rừng trên sân +1 ATK. | `environment: { atk: 1, faction: forest }` |

## Rules

### Card data
- `type: spell` (default: monster) and `spell: instant | equip | environment`.
- A spell has **no** `atk`/`def`, `cost`, `self_destruct`, `taunt`, `undying` or `recall`; any of these is a load error naming the card.
- It still has `no`, `rarity`, `series`, `printings` and an optional `faction`, so packs, the collection and the deck builder treat it like any card. Deck rules are unchanged: it counts toward the 30 cards and `MaxCopies` = 3.
- **Instant:** `effects.list: [{trigger: cast, text}]` and a script with `on_cast(ctx)`. `cast` is a new keyword, label "Kích hoạt" (my call).
- **Equip:** `equip: { atk: 1-9 }`. **Environment:** `environment: { atk: 1-9, faction?: <id> }`. Without `faction` the bonus applies to every monster.
- An equip or environment card has no script. Its text is display only, like a monster's rules text.
- `engine.Card` gains `Type` and `Spell` (both `omitempty`), plus `Equip`/`Environment` (`omitzero`).

### Casting
- **New action `cast`:**
  - `cast:<hand>` for instant and environment spells;
  - `cast:<hand>:<monster slot>` for equip, which takes the target from the action, so no decision dialog opens.
  - It is legal only for the current player, in Main 1 / Main 2, while no decision is open or queued. It does not use the turn's summon.
- **Instant:**
  - legal when the optional `can_cast(ctx)` returns true (same contract as `can_activate`: anything other than true counts as false);
  - the card leaves the hand, `on_cast` runs, then it goes to the graveyard;
  - events: `cast`, `effect` (detail `cast`), then whatever the script does;
  - it needs **no** free Phép/Bẫy slot.
- **Equip:**
  - needs a free Phép/Bẫy slot and one of the owner's own monsters (tokens included);
  - the engine takes the **lowest free slot** (my call: the player picks only the monster, which keeps one step in the UI);
  - event `cast` carries the spell slot and the target slot.
- **After any cast** the engine runs the same per-action checks as after a summon, `hand_empty` self-destruct included (casting the last hand card triggers it).
- **Environment:**
  - always legal in Main 1 / Main 2;
  - an environment already in the owner's zone goes to the graveyard first (event `destroy`);
  - each player's zone is their own, and both may be active at once.

### On the field
- Units gain no new state. `Game` gains `spells [2][]*SpellSlot` (always 3 long, `nil` = empty) and `envs [2]*Card`. `SpellSlot` holds `{Card, EquipTo int}`; `-1` = not an equip. A later `FaceDown` flag is for `RUL-012`.
- **ATK:**
  - equip bonus: `+atk` on the attached unit;
  - environment bonus: `+atk` on every unit on **both** fields that matches the faction (tokens never match a faction, and every unit matches an environment with no faction);
  - several equips on one monster stack (my call); all of it stays under the 99 cap;
  - both add to the continuous bonus that `atk_aura` already carries (my call: one number for "continuous bonus", capped under 99 as today);
  - battle uses the same sum.
- **Leaving the field:** every path a monster takes off the field detaches its equips. The equip goes to its owner's graveyard, emitting a `destroy` event for the spell. The paths are:
  - `battleDestroy`;
  - self-destruct;
  - `sacrificeUnit` (`sacrifice_self` included);
  - Thu hồi;
  - and any future path.

  A battle saved by Bất tử is not a leave, so the equip stays. One helper owns this, so a new path cannot forget it.
- **Bị phá / Xuống mộ:** a spell going to the graveyard fires nothing (spells have no such triggers yet).

### Effect API (v10)
- `ctx.hand_cards{}` (no filter) returns **every** hand card as `{id, name}`, spells included. It is allowed only where `hand_cards` already is (private-decision hooks).
- The `name`/`contains`/`faction` forms keep returning **monsters only**. A spell named "Goblin …" must never reach a Goblin Queen summon list.
- `ctx.discard(id)`: only in `on_choice`, and only when the decision's trigger is `cast`. It moves the first hand card with that id to the graveyard, emitting a `discard` event that names the card. A missing card is a script error.
- `ctx.hand_count()` (my call, after the builder check): read-only, allowed in every hook; the owner's own hand size. The count is already public (`hand_count` in both views), so it reveals nothing. Lục túi's `can_cast` uses it.
- `ctx.spell_cards()`: public and read-only, allowed in every hook. It returns the Phép/Bẫy and environment cards on both fields as `{player, zone, id, name}`, with `zone` `"0"`-`"2"` or `"env"`.
- `ctx.destroy_spell(player, zone)`: only in `on_choice` of a `cast` decision. It sends that card to its owner's graveyard (event `destroy`). An empty zone is a script error.
- **`summon_card`, `has_card`, Dragon Egg, Elite Swordsman and every other monster search refuse or skip spells.** `has_card` answers false for a spell id. `summon_card` with a spell id is a script error.

### The two instant scripts
- **Lục túi:**
  - `can_cast` is true when `hand_count() >= 2` (the gate runs while the spell is still in hand, so ≥ 1 other card);
  - `on_cast` opens a **private** offer, then `choice_options` lists `hand_cards{}`. With the 16-option cap, a hand over 16 cards shows only its first 16.
  - `on_choice` runs `discard(id)`, then `draw(owner, 2)`;
  - no `Bỏ qua` option, because the spell is already spent.
- **Gió lốc:**
  - `can_cast` is true when `spell_cards()` is non-empty;
  - `on_cast` opens a **public** offer, and the options list every Phép/Bẫy card on the field, **environment cards included** (an environment is a spell; my call, as Yu-Gi-Oh), labelled with the card name plus "(của bạn)" / "(đối thủ)";
  - `on_choice` runs `destroy_spell`;
  - no skip option.

### Hidden information
- A spell in the hand or deck is hidden like any card.
- Casting reveals it (`cast` event).
- Field spells and environments are public in both views, as `spells: [...]` and `env` on `SideView`.
- Lục túi's options are private (they name hand cards). The discarded card becomes public when it reaches the graveyard, which is the same reveal as the End-phase discard.

### UI
- `DuelTable` gets a Phép/Bẫy row under each monster row and an environment zone at the left of each monster row. The opponent's side is mirrored.
- Every printing face handles `type: spell` (my call):
  - the ATK/DEF area is replaced by a type line ("PHÉP · Dùng ngay" / "Trang bị" / "Môi trường");
  - the frame takes a spell tone, theme token `card.spell` (violet, proposed). The exact look is reviewed in Storybook before the port.
- **Keyboard:**
  - the cursor reaches the new row and zone;
  - a spell's hand menu has "Dùng" (instant / environment);
  - an equip enters a **target step** like the summon slot step: `←`/`→` over its legal monster slots, Enter casts, Esc goes back.
- An equipped unit shows a small link mark, and the detail panel says "Trang bị: Kiếm sắt" (my call).
- **Log lines:** `cast`, `discard` and spell `destroy`.
- `HowToPlay.md` and `HowToPlayDialog` gain a "Lá Phép" section. Both must be edited together.

### Agent
- The MCP views carry `spells`/`env`.
- The prompt explains the three kinds, `cast` ids, and the wording rule.
- Lục túi's options are private to the agent, like other private steps; `TestPrivateDecisionNoHandLeak` extends to it.

### Data and art
- The four spells are `no` 22-25 in `data/cards/basic.yaml`, series `BAS`.
- **Rarity (my call):** Lục túi common, Kiếm sắt common, Gió lốc rare, Rừng cổ thụ rare.
- Faction: Rừng cổ thụ `forest`, the rest none.
- Printings: `normal` and `foil`. No art yet; the art-less face is shown, and the owner adds art later with its `data/cards/art/` record.
- Shipped decks (`data/decks`) are unchanged (owner: rebuilt later). Spells reach players through packs and the deck builder.

## Delivery

One spec, two plans, each ending in a shippable match:
1. **1a — instant spells:**
   - `type`/`spell` data;
   - the `cast` action for instant spells, `can_cast` and `on_cast`;
   - `hand_cards{}` and `discard`;
   - Lục túi, the hand-card face and the cast menu;
   - prompt and rules text.
2. **1b — field spells:**
   - the Phép/Bẫy row and environment zone (engine, views, UI);
   - equip and environment data and ATK;
   - the leave-field helper;
   - `spell_cards`/`destroy_spell`;
   - Kiếm sắt, Rừng cổ thụ and Gió lốc.

## Left to the builder
- Event field names for the spell slot / target slot.
- The exact helper names.
- Story names.
- How the type line fits each of the five faces.
- Test names (the guards listed above must exist).
