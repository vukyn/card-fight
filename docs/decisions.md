# Decisions

The full record of every finished item in [`TODO.md`](../TODO.md): what shipped, what was measured, the traps, the rulings and the misreadings on the way. `TODO.md` keeps one line per finished item; the record lives here under the same code.

⚠️ Refer to items by CODE (`EFX-001`), never by line number. A closed item's record moves here in the same commit that closes it.

## Faction cards progress (`EFX-032`, `EFX-033` closed 2026-11-27, `EFX-034`, `EFX-035` closed 2026-11-28)

**The eight "ready" faction cards shipped 2026-11-27** (cards no 26-33; spec `docs/superpowers/specs/2026-11-27-ready-faction-cards-design.md`, plan `docs/superpowers/plans/2026-11-27-ready-faction-cards.md`): Dragon Matriarch and Fire Dragonkin (`EFX-032`), Goblin Elder (`EFX-033`), Forest Cleric, Thornbush and Forest Rain (`EFX-034`), Knight's Page and Cavalier (`EFX-035`). The four items stay open in `TODO.md`: their other cards still need `RUL-012`, `RUL-013`, `RUL-014`, `EFX-038`, `EFX-041`..`EFX-046` and the rest. Owner decisions:
- **Names are English, with `name_vi`:** `Dragon Matriarch` (`Rồng Mẹ`, chosen 2026-11-27), `Fire Dragonkin`, `Goblin Elder`, `Forest Cleric`, `Thornbush`, `Forest Rain`, `Knight's Page`, `Cavalier`; the rules text stays Vietnamese and names a card by its English name.
- **`ctx.own_field()` carries `faction` (option (a), Lua API v14; v15 added `ctx.max_field()` the same day):** `""` for a card without a faction and always for a token. Goblin Elder needs it to tell a Goblin from a token or any other unit.
- **Dragon Matriarch is gated on a free slot (owner decision 2026-11-27, Lua API v15):** the first ruling left it ungated (a full field would have wasted the use, as Dark Elf does) because `free_slots` raises inside a gate and Lua had no field-size API. The owner then asked for the gate, so `ctx.max_field()` was added (read-only, every hook, `Ruleset.MaxField`) and the gate is `#ctx.own_field() < ctx.max_field()`; with a full field `activate:field` is not legal. `free_slots` stays unavailable in gates: they run during `LegalActions` with a read-only API of public counts only, a deliberate narrowing. `on_activate` still offers only when a slot is free and `choice_options` re-checks.
- **Goblin Elder's gate needs more than one own Goblin:** `own_field` lists the Elder itself and `can_activate` has no `self_slot`.
- **Forest Rain's `can_cast` is HP below the maximum** (a ruling, by analogy with the healers).
- Existing API only apart from `faction`; the pool grew from 25 to 33 cards (`TestBasicPoolHasThirtyThreeCardsNormalFirst`), none is in a shipped deck, and pack rolls take the new cards automatically. (`RUL-012` later made it 35 cards: `TestBasicPoolHasThirtyFiveCardsNormalFirst`; `EFX-044` made it 36: `TestBasicPoolHasThirtySixCardsNormalFirst`.)

Shipped: `data/cards/basic.yaml`, `data/cards/effects/{dragon_matriarch,fire_dragonkin,goblin_elder,forest_cleric,thornbush,forest_rain,knights_page,cavalier}.lua`, `FieldUnit.Faction` + the `own_field` entry, the agent prompt (`TestPromptReadyFactionCards`), the rules guide (`docs/HowToPlay.md` + `HowToPlayDialog`).

### Five ready faction cards, progress note (2026-11-27)

Shipped under `EFX-032`, `EFX-033` and `EFX-035` (the items stay open): cards no 39-43, with art and records in `data/cards/art/`.

- **Dragon Scale Armor** (Giáp Vảy Rồng): Trang bị, Phe Rồng only, Bất tử 1. **Goblin Axe** (Rìu Goblin): Trang bị, Phe Goblin only, +2 ATK.
- **Dragon Heart** (Tim Rồng): instant. A public decision picks an own Dragon Whelp for +1 Trưởng thành; the gate is a Whelp on the field. No skip, and the spell is spent even when the counter is at its cap.
- **Knighting Ceremony** (Lễ Phong Tước): instant. A public decision picks Thiện or Ác on an own Squire; the gate is a Squire on the field. No skip, and the spell is spent even at the cap.
- **Goblin Rally** (Hiệu Triệu Khẩn Cấp): instant, castable only with no own monster on the field. Up to two private steps, each picking a Goblin from the deck (not King, Queen) into defense in the lowest free slot. A skip at the first step ends the effect. The Goblin id list stays in the script and a test pins it against the data.

### Entries slimmed 2026-11-27 (todo audit)

The four faction entries in `TODO.md` still described the factions as of 2026-11-26. What follows is the text taken out of them, unchanged: the old titles, the "Nothing built" lines, the "why this faction was thin" analysis, the shipped card rows and the history of their decisions. The cards still to ship, and the decisions that bind them, stay in `TODO.md`.

#### `EFX-032` Phe Rồng (closed 2026-11-27)

**Closed 2026-11-27:** all eight approved cards shipped with art: Dragon Matriarch and Fire Dragonkin (no 26-27), Ancient Oath (no 35, `RUL-012`), Dragon Scale Armor (no 39), Dragon Heart (no 40), Celestial Dragonkin (no 44, `RUL-013`), Dragon Sanctuary (no 45, `RUL-014`) and Dragon Tomb (no 48, `EFX-049`, the last one, art `dragon_tomb.webp`). With Dragon Egg, Dragon Whelp and Legendary Dragon the faction has 11 cards.

Old title: `EFX-032` **Phe Rồng is thin: Dragon Egg → Dragon Whelp → Legendary Dragon, 3 cards (9 copies).**

Raised 2026-11-26 by the owner, first among the four factions to grow (Rồng, Goblin, Rừng, Hiệp sĩ). Nothing built.
**Its identity:** slow ramp. Hatch the Egg, grow the Whelp's counters, sacrifice it into Legendary Dragon.
`CRD-005` shipped: `faction = "dragon"` matches a Rồng monster.
**The card list (owner, 2026-11-27).**
- The owner named eight cards. I split them into 3 monsters, 4 spells and 1 trap and proposed each effect; the owner approved them all.
- Stats and rarities are my proposal, sized against Egg 0/6, Whelp 7/5 and Legendary 9/7.
- All are `faction: dragon`.
- This replaces the earlier spell ideas (Lửa ấp, Hơi thở rồng, Tổ rồng).

Shipped rows of the card table (columns: card, type, stats / rarity, text, engine):

| card | type | stats / rarity | text | engine |
| --- | --- | --- | --- | --- |
      | **Rồng mẹ** | monster | 6/7, epic, Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ. | shipped (2026-11-27) |
      | **Hoả long nhân** | monster | 5/2, common | Tiêu diệt: gây 2 sát thương cho đối thủ. | shipped (2026-11-27) |
      | **Lời thề cổ xưa** | trap | rare | Khi quái Phe Rồng của bạn bị tấn công: quái tấn công −3 ATK trong trận đó. | shipped as Ancient Oath (no 35, 2026-11-27, `RUL-012`) |

**Thiên long nhân balance (owner, 2026-11-27).**
- First proposed as 4/4 with no cost. The owner flagged it as too strong: 4 unblockable damage a turn from turn 2, 12 with three copies, double Battle Mage's 2 with no trade-off.
- Rejected alternatives: 2/4 with no cost; 4/3 with Trả máu 4.

**Build order:**
1. The ready cards first: Rồng mẹ and Hoả long nhân. Shipped 2026-11-27 (`EFX-032`).
2. Then Tim rồng (`EFX-042` shipped; Shipped 2026-11-27, no 40), Long mộ (`EFX-042` shipped; gate needs `EFX-049`), `RUL-013` (Thiên long nhân), Giáp vảy rồng (`EFX-041` shipped; Shipped 2026-11-27, no 39) and `RUL-014` (Thánh địa loài rồng).
3. Lời thề cổ xưa shipped as Ancient Oath (2026-11-27, `RUL-012`).

#### `EFX-033` Phe Goblin (closed 2026-11-27)

**The summon trap window and Goblin Trap (2026-11-27, Lua API v23).** Bẫy goblin shipped as Goblin Trap (no 49, `goblin_trap`, Bẫy Goblin, rare trap, Phe Goblin), the last of the six approved Goblin cards; its art `goblin_trap.webp` (normal, foil, record `data/cards/art/goblin_trap.md`) closed the item on 2026-11-27.
- **New trap trigger** `opp_summon` = "Khi đối thủ Triệu hồi thường" (keyword plum `keyword.opp_summon`). Right after a Triệu hồi thường (cost paid, sacrifices in the graveyard), the opponent's firable `opp_summon` traps open the same private window as an attack trap (`window: "trap"`, `trap:<zone>` / `skip`, 45 s human timeout); Triệu hồi ĐB, tokens and effect placements never open it. Engine: `pendingSummon`, `openSummonWindow`, `answerSummonTrap`, optional interface `SummonTrapEffects`.
- **Owner decisions (2026-11-27):** the window comes **before** the summoned monster's own Khi được Triệu hồi thường (a returned or destroyed Baby Goblin calls nothing); a returned monster goes to a **random hand position like Thu hồi** (`returnToHand`, now shared with `recall`, `hand_idx` for the owner only). Earlier decisions stand: any monster, any ATK; any deck may run it; destroy instead of return only beside a Phe Goblin monster of the trap's owner; the turn's summon stays used.
- **Lua:** `ctx.event = { summoned = {slot, id, name, faction, atk} }`; `on_trigger` returns `{ summoned = "return" | "destroy" }` or `{}` (anything else is logged, nothing happens); the engine applies it only if the same unit is still in its slot and the game is not over. A destroy goes through `destroy` (Bị phá, graveyard, Xuống mộ; Bất tử does not stop it).
- **Rulings (mine):** `ctx.own_field()` / `ctx.opp_field()` now answer in both trap hooks (the field is public; Goblin Trap reads its owner's Goblins; `TestTrapHooksGettersAnswer` used to assert the refusal and was changed); a token never counts as a Goblin (it has no faction); the summon window emits no `declare` (the `summon` event already names the monster; the dialog reads it); rarity rare and two printings (normal, foil) like Ancient Oath; keyword colour plum, a darker neighbour of the trap tone.
- Guards: `internal/engine/summon_trap_test.go`, `internal/effects/summon_trap_test.go`, `internal/effects/goblin_trap_test.go`, `TestPromptTraps`, stories `Duel/DecisionDialog` `SummonTrapWindow`, `Help/HowToPlayDialog` `Keywords`.

Old title: `EFX-033` **Phe Goblin: Scout, Warrior, Queen, King, 4 cards (12 copies).**

Raised 2026-11-26 by the owner. Nothing built.
**Its identity:** a wide board. Queen sacrifices Goblins, King's aura grows with the swarm, Warrior's Khiêu khích shields.
`CRD-005` shipped: Goblin King and Queen already match `faction = "goblin"`.
**The card list (owner, 2026-11-27).**
- The owner named six cards and set their main lines. I proposed the rest; the owner approved after the changes below.
- Stats and rarities are my proposal. All are `faction: goblin`.
- This replaces the earlier spell ideas (Hiệu triệu Goblin, Tiệc Goblin).

Shipped rows of the card table (columns: card, type, stats / rarity, text, engine):

| card | type | stats / rarity | text | engine |
| --- | --- | --- | --- | --- |
      | **Baby Goblin** | monster | 1/1, common | Khi được Triệu hồi thường: Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck. | shipped (2026-11-27; `EFX-039` on-summon trigger, `EFX-043` the term; card no 37, art added 2026-11-27) |
      | **Goblin già làng** | monster | 2/4, rare | Mỗi lượt: hiến tế 1 quái Phe Goblin khác của bạn, rút 1 lá. | shipped (2026-11-27) |
      | **Làng goblin** | spell, Môi trường | epic | Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ. | shipped (2026-11-27; `EFX-044` activating an environment; card no 36, art added) |

- **Baby Goblin does not chain.**
  - It fires only on a Triệu hồi thường. The sibling arrives by Triệu hồi ĐB, so it never calls a third.
  - Each Baby gives exactly 2 bodies.
  - A token "Goblin con" was proposed first and dropped (odd flavour and extra data/art), as was a chaining version (up to 3 Babies, filling the field).
- **Làng goblin:** one of its two abilities per turn, not each once. Its summon overlaps Goblin Queen's.

**Build order:**
1. Goblin già làng (ready). Shipped 2026-11-27 (`EFX-033`).
2. Hiệu triệu khẩn cấp (Shipped 2026-11-27, no 42).
3. Rìu Goblin (`EFX-041` shipped; Shipped 2026-11-27, no 41), Làng goblin (`EFX-044` shipped; no 36, 2026-11-27), Baby Goblin (`EFX-039` shipped; no 37, 2026-11-27).
4. Bẫy goblin needs a summon window on top of the shipped trap machinery (`RUL-012`).

#### `EFX-034` Phe Rừng (closed 2026-11-28)

**Cancelled attacks and Vine Trap (2026-11-28, Lua API v27).** Bẫy dây leo shipped as Vine Trap (no 54, `vine_trap`, Bẫy Dây Leo, rare trap, Phe Rừng), the last of the eight approved Rừng cards, with art `vine_trap.webp` (normal, foil, record `data/cards/art/vine_trap.md`). Spec `docs/superpowers/specs/2026-11-28-vine-trap-design.md`, plan `docs/superpowers/plans/2026-11-28-vine-trap.md`.
- **Lua:** an `attacked` trap's `on_trigger` may return `{ cancel = true }`, optionally with `attacker_stance = "defense"`. A cancel takes no `attacker_atk` and no `redirect`; `attacker_stance` needs `cancel`. Anything else is logged and counts as `{}` (the trap is still spent). Engine: `TrapResult{Cancel, AttackerStance}`; the engine ignores the modifier and the redirect with a cancel, and the stance without one.
- **Engine:** `cancelAttack` runs after the trap reaches the graveyard. If the game goes on and the same unit is in the attacker's slot, it spends the attack through `spendAttack` (shared with `resolveAttack`), sends the unit to defense when asked, and emits the public `attack_cancel` (`detail` `defense` when the stance changed). The attack is never resumed: no `attack`, Khi tấn công, battle, damage, Tiêu diệt, `after_attack` or Thu hồi, and no redirect decision.
- **Owner decision (2026-11-28, option A):** a cancelled attack counts as made. `ctx.attacked` is true, so Squire gets no Thiện and Battle Mage cannot activate in Main 2, and a cancelled extra attack (Dark Knight) is lost. Option B (not counted) was declined: it would let the attacker profit from an attack the trap stopped.
- **Rulings (mine):** the forced stance change does not set `StanceChanged` (`Attacked` already blocks a change that turn; the owner switches back on their next turn); no `can_trigger`, so every attack opens the window, direct and Bay included; the effect text is the owner's sentence after its colon; rarity rare and two printings like the other traps; the stance change rides on `attack_cancel` instead of a `change_stance` event, whose log line reads as the player's own choice.
- Guards: `internal/engine/attack_cancel_test.go`, `TestOnTriggerResult` (`internal/effects/trap_test.go`), `internal/effects/vine_trap_test.go`, `TestPromptTraps`, the vitest `attack cancelled` cases, story `Pages/DuelPage` `VineTrapCancel`.
- **Moved here from `TODO.md`:** the last row of the card table, "**Bẫy dây leo** | trap | rare | Khi quái đối thủ tấn công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ. | the trap machinery shipped (`RUL-012`); still needs cancelling the attack and changing an opponent's stance (a trap hook is read-only today)". Each new card needed art and its prompt record.

Old title: `EFX-034` **Phe Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup (from `EFX-022`..`EFX-031`).**

Raised 2026-11-26 by the owner. Nothing built.
**Its identity:** sacrifice to heal and outlast. Tokens (Slime con, Đá vụn) and Wolf Pup feed Treant; Dark Elf revives itself.
**The gap was a finisher:** the faction healed but closed slowly. Thần rừng below turns healing into damage.
**The card list (owner, 2026-11-27).**
- I proposed five cards and two reserves; the owner kept all seven and added Mê cung rừng rậm.
- Stats and rarities are my proposal. All are `faction: forest`.
- With today's 7 Rừng cards (Rừng cổ thụ included) the faction reaches 15.
- This replaces the earlier spell ideas (Mưa rừng as written there, Rễ cây).

Shipped rows of the card table (columns: card, type, stats / rarity, text, engine):

| card | type | stats / rarity | text | engine |
| --- | --- | --- | --- | --- |
      | **Thần rừng** | monster | 7/7, legendary, Hiến tế 2 | Trên sân: mỗi khi bạn hồi máu, đối thủ mất số HP bằng số HP bạn vừa hồi. | shipped (2026-11-27) as Sylvan Sovereign (no 38, art added 2026-11-27) |
      | **Tu sĩ rừng** | monster | 2/3, common | Mỗi lượt: hồi 2 HP. | shipped (2026-11-27) |
      | **Bụi gai** | monster | 0/5, common | Bị phá: đối thủ mất 2 HP. | shipped (2026-11-27) |
      | **Mưa rừng** | spell, Tức thì | common | Hồi 4 HP. | shipped (2026-11-27) |

- **Thần rừng deals damage equal to the HP healed, with no cap.**
  - Treant sacrificing Stone Golem (DEF 6) is then a 6-HP hit.
  - The owner accepts it and will nerf later if needed (a cap of 3 per heal was proposed and not taken).
  - A heal at full HP heals 0, so it deals 0: no loop.

**Build order:**
1. Tu sĩ rừng, Bụi gai, Mưa rừng (ready). Shipped 2026-11-27 (`EFX-034`).
2. `EFX-045` (Thần rừng), shipped 2026-11-27 as Sylvan Sovereign.
3. `EFX-038` + the per-unit half of `EFX-046` (Rễ quấn). Shipped 2026-11-27 as Binding Roots (no 47).
4. `RUL-015` (Mê cung rừng rậm). Shipped 2026-11-27 as Forest Labyrinth (no 50).
5. `EFX-048` (Hạt giống sự sống; `EFX-041` shipped). Shipped 2026-11-28 as Seed of Life (no 53).
6. Bẫy dây leo needs its own cancel-attack and stance effects on top of the shipped trap machinery (`RUL-012`). Shipped 2026-11-28 as Vine Trap (no 54).

`CRD-005` shipped (`faction = "forest"`). `EFX-024` shipped (`ctx.heal`, `ctx.max_hp`). `EFX-022` (Elf Archer) and `EFX-023` (Dark Elf) shipped: the Rừng line had two scripted cards. `EFX-025` (Forest Guardian) and `EFX-026` (Treant) shipped: four scripted Rừng cards; Treant can now sacrifice tokens through `ctx.sacrifice(slot)`. `EFX-030` (Wolf Pup) and `EFX-031` (Stone Golem) shipped: all six Rừng cards are scripted.

#### `EFX-035` Phe Hiệp sĩ (closed 2026-11-28)

**Attack redirection and Knight's Challenge (2026-11-28, Lua API v24).** Lời thách đấu shipped as Knight's Challenge (no 51, `knights_challenge`, Lời Thách Đấu, rare trap, Phe Hiệp sĩ), the last of the six approved Hiệp sĩ cards, with art `knights_challenge.webp` (normal, foil, record `data/cards/art/knights_challenge.md`).
- **Engine:** `TrapEffects.OnTrigger` now returns `TrapResult{AttackerATK, Redirect}`. The engine keeps the trap owner's slots that hold a unit other than the original target (ascending, once each); one moves the paused attack at once, several open a **public** decision for the trap's owner (`window: "redirect"`, the revealed trap as its card, `slot:<n>` options, no skip). The trap's `attacker_atk` still applies; the attack becomes a battle with the new target even when it was direct, and Khiêu khích does not apply.
- **Owner decisions (2026-11-28):** a direct attack opens it too (a knight steps in for your HP, also against Bay); the new target must be a different monster than the one attacked, and the gate stays closed without one, so the trap never fires for nothing.
- **Rulings (mine):** no skip on the redirect step (the trap has fired); no human timeout on it, like every effect decision; the redirect decision is public (the trap is revealed and the field is public); a token never counts as a knight; rarity rare and two printings (normal, foil) like the other traps; card text "chọn 1 quái Phe Hiệp sĩ khác của bạn làm mục tiêu mới của đòn đánh đó (kể cả khi đối thủ đánh thẳng)."
- **Moved here from `TODO.md` (owner decisions 2026-11-27 on the legendary):** the legendary is named "Thống Lĩnh Hiệp sĩ" (first proposed as "Hiệp sĩ Cân bằng"); it merges both Squire branches (Elite's aura, Dark Knight's attack modifier), so a Squire deck has a reason to grow both Thiện and Ác; 9/8 with both effects is the faction's strongest card, judged fair because it costs two epics.
- Guards: `internal/engine/redirect_test.go`, `TestOnTriggerResult` (`internal/effects/trap_test.go`), `internal/effects/knights_challenge_test.go`, `TestPromptTraps`.

**Declaration of War, the reserve card (2026-11-28, Lua API v25).** The owner asked to ship the reserve Lời tuyên chiến in the same change: Declaration of War (no 52, `declaration_of_war`, Lời Tuyên Chiến, rare instant spell, Phe Hiệp sĩ), "Chọn 1 quái Phe Hiệp sĩ của bạn: nó được tấn công thêm 1 lần lượt này."
- **API:** `ctx.grant_extra_attack(slot)`, a one-argument form allowed only in `on_choice` of a `cast` decision, on an own unit (tokens included); `EffectAPI.GrantExtraAttackAt` refuses any other hook or trigger and an empty or out-of-range slot (`ErrBadExtraAttack`). The zero-argument form is unchanged (`per_turn`, the source unit).
- **Rulings (mine):** `can_cast` needs an own Phe Hiệp sĩ unit (a token never counts); the pick is public with no skip, like Dragon Heart; castable in Main 1 and Main 2 like every spell (in Main 2 the extra attack is wasted; the prompt and the rules text say to cast it in Main 1); rarity rare, two printings (normal, foil). Art `declaration_of_war.webp` (record `data/cards/art/declaration_of_war.md`) closed `EFX-035` on 2026-11-28.
- Guards: `internal/engine/extra_attack_at_test.go`, `internal/effects/extra_attack_at_test.go`, `internal/effects/declaration_of_war_test.go`, `TestPromptTraps`.

Old title: `EFX-035` **Phe Hiệp sĩ: Squire → Elite Swordsman (Thiện) / Dark Knight (Ác), 3 cards (9 copies).**

Raised 2026-11-26 by the owner. Nothing built.
**Its identity:** grow a Squire's Thiện/Ác counters and evolve it.
**The gaps were** more Squire-like starters, and a reason to mix Thiện and Ác. Thị đồng and Thống Lĩnh Hiệp sĩ below answer them.
`CRD-005` shipped: `faction = "knight"` matches a Hiệp sĩ.
**The card list (owner, 2026-11-27).**
- The owner asked for about 9 cards in all: today's 3 plus 6. I proposed them and the owner approved.
- Stats and rarities are my proposal. All are `faction: knight`.
- This replaces the earlier spell ideas (Lời thề, Hiệp sĩ đoàn).
- Kiếm sắt fits the theme but stays Đánh thuê (no faction).

Shipped rows of the card table (columns: card, type, stats / rarity, text, engine):

| card | type | stats / rarity | text | engine |
| --- | --- | --- | --- | --- |
      | **Thị đồng** | monster | 2/2, common | Bị phá: Triệu hồi ĐB 1 Squire từ deck. | shipped (2026-11-27) |
      | **Kỵ binh** | monster | 5/3, rare | Khi tấn công: quái bị tấn công −3 DEF trong trận đó. | shipped (2026-11-27) |
      | **Khiên hiệp sĩ** | spell, Trang bị | rare | Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích. | shipped (2026-11-27; `EFX-041` faction limit, `EFX-047` granted Khiêu khích; card no 34, art added) |

**Build order:**
1. Thị đồng, Kỵ binh (ready). Shipped 2026-11-27 (`EFX-035`).
2. Lễ phong tước (`EFX-042` shipped; Shipped 2026-11-27, no 43), Khiên hiệp sĩ (`EFX-047` shipped; no 34, 2026-11-27), `RUL-016` (Thống Lĩnh Hiệp sĩ).
3. Lời thách đấu needs redirecting an attack on top of the shipped trap machinery (`RUL-012`).

## `EFX-083`

**An attack lock that reads the board: environment `lock: larger_side` (Barren Waste).** Raised 2026-12-05 out of `CRD-028` for Barren Waste / Đồng Hoang; designed and approved 2026-12-09 (six owner decisions, approach A), closed the same day. Spec `docs/superpowers/specs/2026-12-09-barren-waste-design.md`, plan `docs/superpowers/plans/2026-12-09-barren-waste.md`.

- **What was there:** the only side attack lock was Forest Labyrinth's (`RUL-015`, `lock_opponent_attacks`): fixed, on the opponent, while a continuous spell stands. A lock that depends on the board had no home.
- **Owner decisions (2026-12-09):** approach A, card data and not a script (engine design rule: the same rule with another number is data; B, a Lua `turn_end` hook for environments with a scripted lock, and C, a continuous spell, rejected); the key is `environment: {lock: larger_side}`, the only value, any other is a load error; the lock binds the environment's owner too (symmetric); the count is every unit in a field slot, tokens included, whatever its stance, and the engine has no face-down monsters; at every turn end of either player, the turn it was played included, equal counts (0-0 too) destroy every lock environment, the current player's first; Barren Waste is a faction-less rare environment, MYT 118, in no shipped deck.
- **Controller's ruling (turn-end placement):** a new `envLockCheck` step in the End phase, after the continuous upkeep and its checkpoint and before `waterRecede`. Reason: every Cuối lượt link and the decisions they opened have resolved by then, so the counts are the board the turn really ends on, with one exception: queued offers/placements and the third-summon window open in settle after the check, and a unit placed then does not re-trigger it (`resumeEnd` re-runs only `endPhase`); no shipped card reaches this; the upkeep cannot change a count and nothing after it (water, discard) touches the field. It is a rule check, not a chain link: no window, no effect event, `opp_effect` traps cannot answer it.
- **The card:** Barren Waste, `data/cards/myt.yaml` no 118, `environment: {lock: larger_side}`, no effects, no script, art `barren_waste.webp`.
- **Event:** `destroy`, zone `env`, detail `"even"`; the UI reads "<lá> bị phá: số quái hai bên bằng nhau". `SideView.attacks_locked` follows with no code change; `sideLockName` names the continuous spell first, else a lock environment on either side.
- **Moved:** `docs/mechanics.md` (side lock second source, End-phase order, environment data), `docs/HowToPlay.md` + `HowToPlayDialog`, the agent prompt tip, `docs/card-design.md` register, `docs/factions/shared.md`, the agent-text golden (owner approved).
- **Guards:** `internal/engine/env_lock_test.go`, `internal/cards/env_lock_test.go`, `internal/effects/barren_waste_test.go`, `ui/src/utils/spell.test.ts`, `ui/src/utils/describeEvent.test.ts`.

## `CRD-028`

**The faction-less (mercenary) pool grew by 30 cards; closed 2026-12-09 with Barren Waste.** Raised 2026-12-05 by the owner ("dựa trên ý tưởng của yugioh tạo ra các lá bài mới") after asking which cards the Yu-Gi-Oh meta splashes into every deck.

- **Shipped (30 cards):** MYT 92-116 and BAS 71-74, each recorded under its own code: `CRD-029`, `EFX-075`..`EFX-082`, `EFX-084`..`EFX-091`, `RUL-030`..`RUL-032`, and **Barren Waste (MYT 118, `EFX-083`) last**. The Gust upgrade and burn group closed with Nightmare Room (`EFX-089`), the faction-lock and deck-out group with Bottomless Well (`EFX-086`). The card list is `docs/factions/shared.md`, the mechanics the register in `docs/card-design.md`.
- **Roles that got cards:** hand traps came with `RUL-030`; the rest of the entry's table (board breaker, draw, side floodgate) is covered by the register in `docs/card-design.md`.
- **Not pursued (owner's choice, 2026-12-09):** the "protect / bait the answer" role (Called by the Grave, Crossout Designator, Triple Tactics Talent: answer an answer) and any other role of the table with no card. Nothing is designed for them; a new idea gets its own code.

## `WEB-029`

**The card catalogue (`#cards`, and the deck editor's grid) was slow with the full pool.** Raised 2026-12-09 by the owner ("khi vào màn hình tra cứu bài thì web đang load khá chậm do hiện tại đang có nhiều lá"), closed the same day. 194 cards plus tokens: 205 tiles.

- **What was there.** Every tile's `CardArt` was a plain `<img>`: the first view fetched and decoded all 205 full-size arts (864x1000 webp) for 92x128 tiles. The grid had no memoised tile, so every arrow-key move re-rendered all 205 faces. `FitText` refitted (a forced layout per shrink step) and rebuilt its `ResizeObserver` on every render.
- **Fix.** `CardArt` loads lazily with `decoding="async"`; `eager` (on `CardArt`, `CardFace`, `FaceProps`) loads at once, set where art must show the moment a face appears: the pack reveal flip (`RevealCard`), the duel's flying cards (`EffectsLayer`) and the reveal overlay (`RevealOverlay`). `CatalogGrid` renders a memoised `CatalogTile` with primitive props and one stable pick callback (it reads the caller's latest `onPick` through a ref), so a move re-renders the two tiles it touches. `FitText` refits only when its text (`textContent`), `fontSize` or `maxH` changed, keeps one `ResizeObserver` per mount, and counts its fits in `data-fit-runs`.
- **Measured** (headless Chromium, built binary on loopback, 1600x1000 viewport, fresh account, 40 arrow moves inside the first row; two runs each, figures stable within 10%):

  | | before | after |
  |---|---|---|
  | art requests on first view | 205 (34.3 MB) | 120 (21.5 MB) |
  | main-thread script per cursor move | 40-47 ms | 5 ms |
  | main-thread task time per cursor move | 47-56 ms | 10 ms |
  | wall time per move (key + 2 frames) | 70-84 ms | 33.5 ms (2-frame floor) |
  | reload, warm cache | 205 x 304, 0.03 MB | same |

  The 304s show `Cache-Control: no-cache` on `/cards/img/` revalidates without re-downloading, so the header stayed. Time to the first tile (~0.9 s) did not change: it is not the art.
- **Not done.** Chrome's lazy-load distance is thousands of pixels, so 120 of 205 arts still load on the first view, each 864x1000 for a 92x128 tile. Small thumbnails per art (built offline or by the server) would cut the first view to a few MB; left for a separate item.
- **Guards.** Story `Card/CardFace` `FitTextKeepsFitOnRerender` (three parent re-renders leave `data-fit-runs` unchanged, a new text refits) and `WithImage` (art is `loading="lazy"`).

## `WEB-030`

**Small card faces loaded the full art.** Raised and closed 2026-12-09, after `WEB-029` left 120 full 864x1000 arts (21.5 MB) on the catalogue's first view for 92x128 tiles.

- **Owner decision (2026-12-09):** thumbnails are files committed to the repo, one small WebP per art file, made with `cwebp` by a `make` target, with a test that every art has its thumbnail. Not generated by the server.
- **Files.** `data/cards/images/thumbs/<stem>.webp` (`cards.ThumbsDir`, `cards.ThumbName`) for every file in `data/cards/images/`, the two pack covers included (one rule, no exceptions; the covers themselves still show full art). 256 px wide, height from the art (256x297 for 864x1000): the largest face that shows one is a hand-size card, 92 px wide, and the pack shelf's fanned cards, about 115 px, at devicePixelRatio 2. `cwebp -q 75 -m 6 -resize 256 0 -metadata none`. 230 files, 3.25 MB in all, average 14.1 KB, median 12.8 KB, largest 33 KB (23 over 20 KB, mostly manga art with fine screentone).
- **`make thumbs`** runs `cmd/thumbs` (Go, so it also runs on Windows): it stops with an install hint when `cwebp` is not on PATH, refuses two art files that would share a thumbnail (`a.png` + `a.webp`), encodes a missing thumbnail or one older than its art into `<name>.tmp` and renames it into place, and removes every other file in `thumbs/` (orphans, leftovers). A second run does nothing.
- **Guards.** `TestEveryArtHasThumb` (`internal/cards/thumbs_test.go`): every art file has its thumbnail, no thumbnail lacks its art, each is a RIFF/WEBP file under 40 KB. It never checks freshness by mtime (a checkout resets mtimes; `make thumbs` owns staleness). No pixel-width check: `golang.org/x/image` is not a dependency and was not added for it. `cmd/thumbs/main_test.go` (missing, stale, fresh, orphan, leftover `.tmp`, shared name, failed encode leaves nothing). `.gitattributes` gains `*.webp binary`.
- **Route.** `GET /cards/img/thumbs/{file}` (`handleCardThumb`): a bare `.webp` name, opened through `os.Root` on the images dir and then `Root.OpenRoot("thumbs")`, so a `thumbs` symlink out of the dir serves nothing; same `Content-Type`, `Cache-Control: no-cache`, `nosniff`. Public like `/cards/img/`. A missing thumbnail is a 404 (`TestCardThumbRoute`, `TestCardThumbDirSymlinkEscape`).
- **UI.** `/api/cards` is unchanged: `thumbUrl` derives `/cards/img/thumbs/<stem>.webp` from a `/cards/img/<file>` URL (anything else, such as the story fixtures' `/fixtures/*.svg`, has none). `CardFace` passes `thumb` for `board` and `hand` sizes (field, hand, piles, catalogue tiles, deck editor, pack card list, opening hand, flying cards); `detail` faces load the full file. The pack reveal flip (`RevealCard`) and the deck-top reveal (`RevealOverlay`) first shipped on full art through a `fullArt` prop; at 92x128 the thumbnail looks the same, so the owner had them moved to thumbnails the same day ("xử lý luôn phần còn nặng và chậm") and the prop was removed (both stay `eager`). Full art is kept only where a face is wider than a 256 px thumbnail covers at devicePixelRatio 2: the detail faces (catalogue, deck editor, duel panel, how-to-play examples) and the pack covers (shelf 288 px, side covers 144 px, torn pack 200 px). `CardArt` tries `artCandidates(src, thumb)` in order: the thumbnail, then the full art, then the pattern; `eager` / lazy from `WEB-029` is kept. `ThumbImage` does the same for plain images: the pack shelf's fanned cards and the decision dialog's 32 px option icons.
- **Measured** (the `WEB-029` method: headless Chromium, built binary on loopback, 1600x1000 viewport, fresh account, catalogue first view, 40 arrow moves inside the first row; before = the `WEB-029` state, two runs, identical):

  | | before | after |
  |---|---|---|
  | art requests on first view | 120 (21.48 MB) | 120 thumbnails (1.57 MB) |
  | wall time per cursor move (key + 2 frames), median | 33.2-33.3 ms | 33.3 ms (2-frame floor) |
  | reload, warm cache | 120 x 304, 0 MB | same |
  | time to the first tile | ~0.86 s | ~0.87 s |

  The first-tile row timed a `goto` plus a `reload`, so it covered two page loads; `WEB-031` measures one load from navigation start and finds where it went.

- **Not done.** The request count is unchanged (Chrome's lazy-load distance still pulls 120 of 205); at about 13 KB each it no longer matters. The pack covers on the shelf stay full art (288 px wide).

## `WEB-031`

**Every page but the start screen waited 300 ms before it showed.** Raised and closed 2026-12-09 while looking for the ~0.86 s before the catalogue's first tile (`WEB-030`).

- **Where it went** (headless Chromium, built binary on loopback, 1600x1000, fresh account, cache cleared, one load of `/#cards`, `performance` timings from navigation start, five runs): entry JS (1 MB in four chunks, not compressed) arrives at 10 ms and evaluates until about 55 ms; `/api/auth/me` answers at 57 ms; the `CardsPage` chunk arrives at 59 ms; then nothing for 300 ms; `/api/cards` and the four other catalogue requests start together at 363 ms and end by 371 ms; the first tile at about 430 ms. The 300 ms is React 19's Suspense fallback throttle (`FALLBACK_THROTTLE_MS = 300` in `react-dom`): `App` renders each page through `React.lazy` inside `<Suspense fallback={null}>`, the lazy page suspends on its first render even when its chunk is about to arrive, and React reveals suspended content no sooner than 300 ms after the fallback committed. The same wait hit every in-app move to a page (start screen to `#cards`: about 390 ms to the first tile).
- **Fix.** `lazyPage` (`ui/src/pages/lazyPage.tsx`) wraps a page chunk: `preload()` starts the download once (a failed one is tried again by the next call), and a page whose module is already in renders it directly instead of through `lazy`, chosen once per mount so a page never remounts. `App` preloads the page the hash opens while `/api/auth/me` is in flight, and `Route` preloads every page chunk once the browser is idle (`requestIdleCallback`, 2 s timeout; else 500 ms), after the first page has drawn. Unit tests: a preloaded page renders without suspending, an unloaded one suspends, one download however often preloaded, a failed download is retried.
- **Measured** (same method, five runs each):

  | | before | after |
  |---|---|---|
  | `/#cards` load, navigation start to first tile | 421-443 ms | 127-164 ms |
  | start screen to `#cards` in the app, to first tile | 379-417 ms | 82-109 ms |
  | `WEB-029` script (`goto` + `reload`, wall clock) | 850-869 ms | 194-287 ms |

- **Looked at and left alone, with numbers.** Compression: the app is loopback-only, where the 1 MB of entry JS arrives in 2-4 ms uncompressed, while gzip of the entry chunks plus `/api/cards` costs about 21 ms of server CPU per cold load (Go `compress/gzip`, best speed and default alike, 1.3 MB to 0.4 MB); it would make the local load slower, so no compression middleware was added. `/api/cards` is built per request but takes 1.5-2 ms (150 KB), so it is not cached. The catalogue's five requests already run in parallel. Fonts load after first paint and do not hold the tiles back. Code splitting was already per page.
- **What remains** (about 130 ms, not built): about 45 ms evaluating the entry chunks (Chakra alone is 391 KB), then about 50 ms for the JSON and the first render of all 205 tiles. Rendering only the visible rows (grid virtualisation) would cut the second part but changes the keyboard cursor, scrolling and the Storybook guards; it is a separate decision.

## `CRD-041`

**Heavenly Soldier's Xuống mộ searches any Tây Du card.** Owner decision 2026-12-11, closed the same day.

- **Why:** the `CRD-040` search took Tang Sanzang only, which helps `tay_du_pilgrims` (3 Tang) but nothing in `tay_du_heaven`, which also runs 2 Soldiers and no Tang. The owner wants the card useful in every Tây Du deck.
- **Rule:** Xuống mộ is still one private step that always opens: the deck's Phe Tây Du cards of any kind (monster, spell, trap, environment), at most 15, never another Heavenly Soldier (no self-chain), plus Bỏ qua (`heavenly_soldier.lua`, `ctx.deck_cards{ kind = "card", faction = "tay_du" }`, `ctx.search`; `draws: true` kept). Script only: no engine or Lua API change.
- **Moved:** `data/cards/myt.yaml` text / `text_en`, `docs/factions/tay_du.md` (`make faction-docs`), `docs/mechanics.md`, `docs/lua-api.md`, the agent-text golden (owner approval).
- **Guards:** `TestHeavenlySoldierGraveyardSearchesTayDu` (options, the query, a Soldier answer ignored, skip only on an empty deck), `TestHeavenlySoldierInGame` (end to end, takes Tang), `TestTayDuTextMatchesData`.

## `CRD-040`

**Heavenly Soldier and White Dragon Horse no longer strand in hand.** Raised 2026-12-10 out of `docs/card-watchlist.md` (watched since 2026-12-07); owner decisions the same day, closed 2026-12-10.

- **Why:** `tay_du_pilgrims` (2 Soldier, 2 Horse) stranded them in g26, g28, g30, g33, g35 and g38 (`agent/lessons/as-tay_du_pilgrims.md`): both carry Hiện diện, and the Horse wanted Tang Sanzang only. Read from the lessons, 6 of 39 games; no win rate measured.
- **White Dragon Horse** (MYT 58): Hiện diện is any Tây Du monster, `cost: { presence: { faction: tay_du } }` (was `name: "Tang Sanzang"`). Card data only; the generated cost line reads `Hiện diện (Phe Tây Du)`.
- **Heavenly Soldier** (MYT 47) keeps 4/2, common, Hiện diện Phe Tây Du. A weaker body without Hiện diện was **rejected** by the owner (it loses what makes the card). It gains two things:
  - **Xuống theo quân** (keyword `follow_summon`, "Follow the Army"), card data `follow_summon: { faction: tay_du }`. Each time another Tây Du monster (never a Soldier) lands on its owner's own field by any summon (Triệu hồi thường, `summon_card`, `summon_self`, placements, a trap's summon, `summon_free`; never `summon_opp`, a token or a foreign landing), an owner holding a Soldier and a free slot is asked: `follow:<slot>:<stance>` Special Summons one Soldier from the hand (counted like every Special Summon and in the third-summon count; no cost, Hiện diện not paid again) or `skip`. **No per-turn limit** (owner): each landing may pull one Soldier.
  - **Xuống mộ:** a private step that always opens: take Tang Sanzang from the deck (`heavenly_soldier.lua`, `ctx.search`; `draws: true`). Covers whatever the `graveyard` trigger already covers (destroyed, sacrificed, discarded); not widened.
- **Design chosen (coder, within the owner's latitude): engine data, not a Lua hook.** The engine design rule says the same rule with another faction is card data. So no trigger, no hook and no Lua API change: the API stays **v73**, although the owner had approved a widening to v74 for it. Code: `internal/engine/follow_summon.go` (`noteFollow` at the four landing points, `openFollow` in `settle`, `answerFollow`), loader `follow_summon` (monster only, a known faction, not with `summon_by_tag` or `no_special_summon`).
- **Order:** the question waits until the landing and everything it set off have settled (its `opp_summon` window, Khi được Triệu hồi thường, Xuống mộ, chains, offers) and opens **before the third-summon window**, one landing at a time; the Soldier it lands counts toward that window (`TestFollowBeforeThirdSummonWindow`). A paused End phase waits for it. Game over drops it.
- ⚠️ **Owner-accepted information leak (2026-12-10).** The question opens **only** while the owner holds a Soldier and has a free slot, so the opponent learns a Soldier is in that hand when it opens. This is a deliberate exception to "a private step always opens while a slot is free" (`CLAUDE.md` Hidden information), **for this rule only**; nothing else may copy it. The decision is private (`window: "follow"`): the opponent sees the open decision with `options: []` and the Soldier as its card, then the public answer (`follow:<slot>:<stance>` or `skip`) and the `summon`; no hand index and no other hand card is ever published (`TestFollowOpensOnlyWithASoldierInHand`, `TestFollowAsksOnNormalSummon`).
- **Moved:** the agent prompt (`claude.md.tmpl`, Follow the Army), `/api/cards` `follow_summon`, the UI rules line (i18n key `rules.followSummon`, `vi.ts` + `en.ts`) + keyword colour `keyword.follow_summon`, `data/cards/GLOSSARY.md`, `docs/mechanics.md`, `docs/lua-api.md` (note: not a hook), `docs/HowToPlay.md` + `HowToPlayDialog`, the register in `docs/card-design.md`, `docs/factions/tay_du.md` (regenerated), the agent-text golden (owner-approved: only the Soldier's Xuống mộ line and the new keyword changed), `docs/card-watchlist.md` (both rows out).
- **Guards:** `internal/engine/follow_summon_test.go` (normal and special summons, skip, one question per landing, every case that must not open, the order, game over, a stale answer), `internal/effects/heavenly_soldier_test.go` (the script, and both rules end to end on the shipped cards), `TestWhiteDragonHorseNeedsTayDuMonster`, `TestTayDuWaveData`, `TestPromptFollowSummon`.
- **Left open:** Ruyi Jingu Bang strands in the same games (watchlist); re-read it after this lands rather than changing it here.

## `CRD-039`

**Eighty-One Tribulations reworked: a journey that moves every turn and pays along the way.** Raised 2026-12-09 by the owner when `CRD-035` cut it from both Tây Du decks ("ghi nhận lại để tối ưu chứ ko phải lá chết luôn của phe"); design approved the same day ("A, duyệt, nâng lua api"), closed the same day. Spec: `docs/superpowers/specs/2026-12-09-tribulations-rework-design.md`.

- **Why:** it needed 9 own Tây Du monsters destroyed to draw 3; the lessons saw 1 Nạn in g25 and 6 in g26 (`as-tay_du_pilgrims.md`: "low value … cast only into a spare slot"), so it never paid. It also listened to the same event as Book of Life and Death.
- **Now** (MYT 69, epic continuous, never expires, same art): Đầu lượt: +1 Nạn; Khi quái của bạn bị phá: a Tây Du monster +1 Nạn; at 3 and at 6 Nạn draw 1; at 9 draw 2, then it goes to the graveyard (`retire`). It reaches 9 in at most 9 of its owner's turns, sooner for every Tây Du monster lost; 4 cards in all instead of 3 at the end. Both effect lines carry `draws: true`.
- **Rejected:** option B (destroys only, draw 1 per 3): still dead when nothing of its owner dies.
- **Engine:** `EFX-094` (Lua API v73): `ctx.retire()` and `effectAPI.Retire` accept a zone's `turn_start` hook too; still refused elsewhere (`turn_end`, gates), a second time, or after game over.
- **Moved:** `tay_du_pilgrims` runs it again (×1, for Lucky Rummage: 24 cards, 2 faction-less); the agent prompt, `docs/mechanics.md`, `docs/HowToPlay.md` + `HowToPlayDialog`, the register in `docs/card-design.md`, `docs/factions/tay_du.md` (regenerated), the agent-text golden (card approved). Its `docs/card-watchlist.md` row is removed (fixed).
- **Guards:** `TestEightyOneTribulationsData` (two triggers, both `draws`), `TestEightyOneTribulationsTurnStart` and `TestEightyOneTribulationsScript` (each step 1, 3, 4, 6, 9 at both hooks; other factions and tokens count nothing), `TestRetireAtZoneTurnStart`, `TestRetireRefusedElsewhere` (now `turn_end`), `TestRetireAndOfferRules`.

## `EFX-094`

**`ctx.retire()` at a continuous spell's Đầu lượt (Lua API v73).** Raised and closed 2026-12-09 with `CRD-039` (owner: "nâng lua api"). `Retire` used to accept only the `ally_destroyed` hook, so a counter reaching its end at Đầu lượt could not send its spell away. Now `trigger` `ally_destroyed` or `turn_start`, the zone still live; the sandbox raises with "retire is only allowed in a continuous spell's on_ally_destroyed or on_turn_start". The event stays `retire` (no destroy event). Guards: `TestRetireAtZoneTurnStart`, `TestRetireRefusedElsewhere`, `TestRetireAndOfferRules`.

## `CRD-035`

**The 13 shipped decks rebuilt thinner: 24-25 cards, at most 3 faction-less, each with a recycling card.** Raised 2026-12-07 by the owner with `RUL-033` ("build lại deck … deck mỏng thì dễ lấy chủ lực lên hơn, ko cần nhiều đánh thuê"), closed 2026-12-09. Spec with every list: `docs/superpowers/specs/2026-12-09-thin-decks-design.md`.

- **Owner decisions (2026-12-09):** about 24 per deck (22-26), the core at 3 copies; at most 3 mercenaries; each deck its own faction's recycling card (`CRD-034`), Gleaning where it does not fit; the measurement split to `CRD-038`; Eighty-One Tribulations cut but recorded for a rework, not written off (`CRD-039`).
- **Before / after:** every deck 30 → 24 (dragon, knight, palace, growth, swarm, demons, heaven, pilgrims) or 25 (forest, goblin, fairy_tale_forest, crossbow, water); faction-less cards 2-10 → 0-3 (fairy_tale_forest 0).
- **Cut first:** the watchlist's bricks and weak cards (Eighty-One Tribulations out; Magic Mirror, Hundred-Knot Bamboo, Bo Chinh, 72 Transformations to 1; Heavenly Soldier, White Dragon Horse to 2), then pure bodies and filler mercenaries (Shadow Assassin, Battle Mage, Ancient Guardian, Grave Calling, Fortune Reading, Arcane Ward, Iron Sword, Wayfinding where one environment is run, Sealing Rune, Warding Charm, Blood Resurrection). Kept where they fill a gap: Gust, Lucky Rummage, Guardian Veil, Cataclysm, Nullify, Slime, Gleaning.
- **Recycling in:** Hatchery Keeper ×2 (dragon), Acorn Keeper ×2 (forest), Goblin Shaman ×2 + Scavenge (goblin), Knight Chaplain ×2 + Oath of Two Blades (knight), Out of the Wolf's Belly ×2 (fairy_tale_forest), Turtle Claw (crossbow ×2, growth, swarm), Book of Life and Death (the three Tây Du decks), Gleaning (palace, crossbow, pilgrims). The palace keeps Prince Charming as its own way back; water keeps Đền Hùng.
- **Builder's calls:** deck-pulling chains keep their copies (Wolf Pup 3, Baby Goblin 3, the pigs 3/2/3, Dragon Egg 3, Squire 3); Goblin runs no Gust (Goblin Village removes a Spell/Trap).
- **Guards:** `TestShippedDeckShape` (`internal/cards/deck_shape_test.go`: each deck's exact size, 22-26, at most 3 faction-less, a recycling card); `TestDeckExpansionOrderUnchanged` re-pinned for the four BAS decks; `TestShippedDataLoads` accepts 22-26. Every YAML header rewritten to its list.
- **Moved:** `docs/card-watchlist.md` copy counts and the closed "no recycling" gap; `docs/factions/shared.md` § Recycling numbers (Acorn Keeper 41, Gleaning 77, Oath 52) and two deck-size notes. Not touched: the agent's lessons, which still name old copy counts until it plays.

## `CRD-037`

**Three recycling cards on the engine as it was: Goblin Shaman, Knight Chaplain, Out of the Wolf's Belly.** Raised 2026-12-08 out of `CRD-034`, closed 2026-12-09. Spec: `docs/superpowers/specs/2026-12-09-recycling-three-design.md`. No engine or Lua API change.

- **Cards** (texts fixed 2026-12-08, `docs/factions/shared.md` § Recycling): Goblin Shaman / Goblin Pháp Sư (BAS 25, Goblin, rare 1/3, `per_turn`), Knight Chaplain / Tuyên Uý Hiệp Sĩ (BAS 53, Hiệp sĩ, rare 1/4, `per_turn`), Out of the Wolf's Belly / Thoát Khỏi Bụng Sói (MYT 92, Cổ Tích, rare instant). Printings `normal` + `foil`, art by the owner (Gemini, 2026-12-09), records in `data/cards/art/<id>.md`.
- **Numbers** (owner rule of `CRD-032` / `EFX-092`): each at the end of its faction's block; BAS old 25-51 +1 (Oath of Two Blades 52), old 52-75 +2 (Gleaning 77); MYT old 92-116 +1 (Bottomless Well 117). Pool 194 (BAS 77, MYT 117). Records keep their old numbers.
- **Builder's calls** (in the spec, approved with it):
  - Goblin Shaman sacrifices itself in `on_activate` (no confirm step, as Wandering Scholar), then two public steps: the first with no skip, the second with Bỏ qua while a revivable Goblin and a free slot remain; Defense is given, the engine asks for the slot; two copies of one id may both come back. Gate: a revivable Goblin in the graveyard (King, Queen, Shaman and `no_special_summon` excluded).
  - Knight Chaplain: a public graveyard step with no skip, `grave_to_deck`; for Elite Swordsman, Dark Knight or Knight Commander a **private** Squire step that opens while a slot is free, offers the Squire only when the deck holds one, and always has Bỏ qua.
  - Out of the Wolf's Belly: with The Huntsman on the caster's field each of the two in the graveyard comes back (placement drops a second with no slot left); otherwise both there → a public step with no skip, one there → it comes back directly. Gate: a free slot and one of them in the graveyard.
- **Moved:** Goblin Rally's id list (`goblin_rally.lua`; `TestGoblinRallyIDsMatchPool` pins it to every Goblin monster but King and Queen) gained the Shaman. The card-number pins in 40-odd effects tests moved with the renumber (mechanical, by id and by name on the line). `TestShippedDataLoads` (194), the BAS count (77), `TestCatalogNumbering`, `TestFactionLoaded`, faction docs (the empty planned sections of `goblin` and `fairy_tale` removed, `knight` keeps its rulings as notes), `shared.md` § Recycling, the register in `docs/card-design.md`, the agent-text golden (cards approved 2026-12-08). Shipped decks unchanged (`CRD-035`).
- **Guards:** `internal/effects/recycling_three_test.go` (data; the Shaman's sacrifice, two revives in Defense, the exclusions and the skip; the Chaplain's shuffle, the private Squire step and a plain Knight; the Wolf's Belly with one, both by pick, both with the Huntsman; every gate).

## `CRD-034`

**Every faction gets a way back from the graveyard.** Raised 2026-12-07 by the owner ("các deck thiếu recycle … xuống mộ thì ko còn tài nguyên đánh"), list fixed 2026-12-08, closed 2026-12-09 when the last three shipped (`CRD-037`). The list, the counts and the owner's six decisions: `docs/factions/shared.md` § Recycling. Shipped: Hatchery Keeper, Scavenge, Acorn Keeper, Gleaning, Turtle Claw, Book of Life and Death (`EFX-092`), Oath of Two Blades (`EFX-093`), Goblin Shaman, Knight Chaplain, Out of the Wolf's Belly (`CRD-037`). **Not done:** the four decks that had none (`goblin`, `fairy_tale_forest`, `tay_du_pilgrims`, `lac_hong_crossbow`) do not carry them yet; that is the deck rebuild, `CRD-035`.

## `CRD-030`

**The Thầy trò thỉnh kinh deck keeps its list: 4 wins in 11 games after the change.** Raised 2026-12-05 by the owner ("deck thỉnh kinh có đang ổn ko"); closed 2026-12-08 in a todo audit.

- **Step 1 (owner, 2026-12-05):** −2 Flowing Sand River, −1 Golden Headband; +2 Slime, +1 Battle Mage. No-cost bodies 6 → 9. Before it: 1 win in 7 (mixed pilots).
- **Step 2, measured from `agent/lessons/games.md`:** 11 games after the change, all piloted by Claude, 2026-12-06 to 2026-12-07: won 4 (vs `fairy_tale_palace`, `lac_hong_growth`, `knight`, `forest`), lost 7 (vs `fairy_tale_forest`, `lac_hong_growth`, `goblin`, `dragon`, `forest`, `lac_hong_swarm`, `lac_hong_crossbow`). 36%, at the plan's keep line (about 35%); 11 games is a small sample.
- **Ruling:** list kept, no card changed. What the lessons keep naming (Heavenly Soldier and White Dragon Horse stuck in hand, Golden Headband dead against walls, a full field stranding non-sacrifice cards in g33) is in `docs/card-watchlist.md`; the thinner rebuild and the next measurement belong to `CRD-035` (`RUL-033`).

## `AGT-027`

**A lesson edit names its line twice: number and first words.** Owner decision 2026-12-14, closed the same day.

- **Why:** the g48 review (`20261213-012516`) meant to rewrite lesson 35 of `general.md` and sent `replace line 35`; line 35 of the file is lesson 30 (the title and the A-D section lines shift the numbers), so "30. PASSIVITY and EMPTY FIELDS" was overwritten and lesson 35 appeared twice. The next two reviews kept both mistakes. The prompt shows `40| 35. ...`, and the two numbers are easy to confuse.
- **Rule:** `replace` and `delete` require `old`: at least the first 3 words of the target line (the whole line when shorter), compared case- and spacing-insensitively (`oldMismatch`, `internal/mcpserver/lesson_edits.go`). A mismatch is refused, the reply quoting how that line really starts and saying the number is the one before `|`. `add` is unchanged. Nothing in a refused call is saved and the field may be resent (`AGT-025`). The review prompt and the tool schema describe `old`.
- **Lessons fixed by hand** the same day: lesson 30 restored from `agent/lessons.history/20261213-012516-general.md`, the duplicate 35 removed (the new text kept), the duplicate-trap line numbered 36, items 30 and 35 shortened to stay under 1500 words; the four g48-g50 lines of `as-knight.md` folded into lessons 1-3 and new lessons 11-14.
- **Guards:** `TestSubmitLessonsOldGuardsLineNumber` (wrong line, a lesson number used as the line, missing `old`, too few words; case and spacing ignored), every older edit test now quotes `old`, `TestReviewPromptScopes`.

## `AGT-026`

**`general` takes no per-game lines.** Owner decision 2026-12-12, closed the same day.

- **Why:** after #303 told the review prompt that `general` is no game diary, the next four games (g44-g47, built 2026-12-11 23:43 with that prompt) still appended `g45: ...` / `g47 LOSS ...` lines to `general.md` (1484/1500 words), repeating items 7 and 30. A prompt line was not enough.
- **Rule:** `applyLessonEdits` refuses an `add` or `replace` in `general` whose text has a line matching `^(?:[-*]\s*)?[gG]\d+\b` (`gameDiaryLine`), with "general is no game diary ... fold the point into the numbered lesson it belongs to ... or put it in as_deck / vs_faction". A game cited inside a lesson (`(g44, g47)`) is fine; `as_deck` and `vs_faction` still take per-game lines. Like every refusal, nothing in the call is saved and the field may be resent (`AGT-025`). The `general` field's schema text says the same.
- **Lessons cleaned by hand** the same day: g44-g47 lines folded into numbered lessons (`as-knight.md` rebuilt around "two bodies first" and the fast line it had dropped under its cap; the deck line added), the two `general` lines removed, `vs-tay_du.md` card notes brought up to `CRD-040` / `CRD-041`.
- **Guards:** `TestSubmitLessonsGeneralRefusesGameDiary` (add, multi-line add, a bulleted `G12`, replace; a cited game and a scoped per-game line pass).

## `AGT-025`

**A refused review call no longer loses lessons; the caps grow to 1500 / 800 words.** Raised 2026-12-10 when the owner asked to check the Tây Du lessons ("check lesson của tây du"); decided the same day ("làm cả 3 việc, và nâng giới hạn bài học lên chút").

- **What happened.** Reviews of `20261210-000021` (g38, vs `fairy_tale_palace`) and `20261210-000458` (g39, vs `tay_du_demons`): `general` (1273, 1282 words) and `as_deck` (646, 708) ran over their caps, so the first call was refused; the agent resent only `vs_faction`, which saved; its compressed `general` / `as_deck` then met `AGT-024`'s "lessons already saved for this match". Both games' general and deck lessons were lost (kept only in `runs/<id>/agent-stream.jsonl`). The files had no room: the `AGT-024` restoration left `general.md` at 1189 of 1200.
- **What shipped.** (1) The lock is per file: `Match.MarkLessonScopeSaved` / `LessonScopeSaved`; a field whose file was saved this match is refused (the whole call, nothing written), a file not saved yet can be saved by a later call. `LessonsSaved` still marks any save (`AGT-005`). (2) The over-cap reply says nothing was saved, gives the excess and asks to resend that field with replace edits that shorten old lines by at least that many words. The review prompt adds: a refused call saved nothing, resend it fixed with every field, never drop a field. (3) `match.GeneralLessonsWords` 1200 → 1500, `match.ScopedLessonsWords` 600 → 800 (owner: "nâng giới hạn bài học lên chút"); the prompt grows by up to 900 words.
- **Restored by hand:** the g38 / g39 general and deck lessons from the refused calls, added as new lines (not the agent's compressions, which had overwritten the record line and deleted the win recaps); the demons game renamed g39 in `vs-tay_du.md` (the agent numbered both games g38).
- **Guards:** `TestSubmitLessonsOncePerFile` (replaces `TestSubmitLessonsOnce`), `TestSubmitLessonsTooLongSaysCompress`, the cap tests now read the constants (`internal/mcpserver`); `TestReviewPromptScopes` (`internal/agent`).

## `AGT-024`

**The review edits its lessons line by line; a whole-file rewrite no longer drops details.** Raised and decided 2026-12-08 by the owner ("vấn đề bị cắt bài học có cách nào giải quyết ko", then "làm cách 3 luôn").

- **What happened.** The review of `20261207-233347` (g33, `tay_du_pilgrims` vs `lac_hong_crossbow`) rewrote `general.md` from 1033 to 859 words while under its 1200 cap, and squeezed `as-tay_du_pilgrims.md` and `vs-lac_hong.md` the same way. It lost standing facts (Golden Bamboo +5 in their Main 1, Kinh's death fetches Lac Long Quan, Au Co fetches a spell, water level 5 recalls DEF < 5, the AI fires a trap on the first attack, the old point 31 "do not overwrite older notes"). The `AGT-018` guard (refuse under 60% of the old count) let 83% through. Cause: the prompt asked for "ONE NEW MERGED text ... rewrite it all".
- **Options shown:** (1) prompt only: keep old lines unless over the cap; (2) a tighter server floor; (3) line edits; (4) report dropped lines after the fact. **Owner chose (3).**
- **What shipped.** `submit_lessons` fields are lists of edits (`internal/mcpserver/lesson_edits.go`, `applyLessonEdits`): `add` (after a line; 0 or none = at the end), `replace` (one line, by number), `delete` (by number, `why` required). Numbers are the old file's lines as `match.NumberLessonLines` shows them in the review prompt (`match.LessonLines`, shared by the prompt and the tool), before any edit of the call, so edit order never shifts a number. A line no edit names is kept byte for byte. Refused, nothing written: unknown op, line out of range, a line replaced or deleted twice, an empty add/replace text, a delete without `why`, more than 80 edits (`maxLessonEdits`), a second call after a save (the numbers would be stale). The caps, the byte limit and the `AGT-018` floor still apply to the edited result, so only a run of deletes can trip the floor. The reply counts what each field did (`saved (general: 2 added, 1 replaced, 0 deleted)`); the `why` stays in the tool call in `runs/<id>/agent-stream.jsonl`.
- **Prompt.** `reviewPrompt` (`internal/agent/launcher.go`) shows each file numbered with its word count and cap and says: lines not named stay word for word, do not re-add lessons that still hold, compress or delete only when a file would run over its cap.
- **Restored by hand the same day:** the facts the g33 review dropped, merged back into the three files with its new lessons.
- **Guards:** `TestSubmitLessonsEditsLines`, `TestSubmitLessonsRefusesBadEdits`, `TestSubmitLessonsOnce` and the reworked `TestSubmitLessons*` (`internal/mcpserver`); `TestReviewPromptScopes`, `TestReviewPromptKeepsOldLessons` (`internal/agent`).

## `EFX-091`

**A battle-destroy trap can deal damage; Backfire ships.** Raised 2026-12-05 out of `CRD-028` (owner-approved card), built 2026-12-07 when the owner asked for it ("làm efx91"), which is the approval to widen the Lua API.

- **Shape:** a trap result key, not `ctx.damage` in trap hooks: trap hooks stay read-only and return what they do. `ally_battle_destroyed` results take `damage = 1..9` (`BattleDestroyResult.Damage`), alone or with `destroy = "killer"`. The engine applies it when the trap's link resolves (`internal/engine/battle_destroy_trap.go`), after the killer's destroy, through `damageFrom` to the trap owner's opponent: the normal effect-damage path (a damage ward stops it; it can end the game). A bad value invalidates the whole result (logged, nothing happens).
- **Backfire / Phản Hoả** (MYT 109, trap, rare, faction-less): "Khi quái của bạn bị phá trong chiến đấu: gây 3 sát thương cho đối thủ." No `can_trigger`, as Promise: the window opens whenever it was set in an earlier turn. A negated Backfire deals nothing (the link does not resolve). Art 2026-12-07 (`data/cards/art/backfire.md`).
- **Not done:** balanced together with Battle Mage and the other burn cards (`CRD-025`); unmeasured in play.
- **Guards:** `TestBattleDestroyResultDamage` (valid, combined, 0 / 10 / 1.5 / string refused), `TestBackfireData`, `TestBackfireBurnsOnBattleDestroy` (`internal/effects`).
- **Moved:** `docs/lua-api.md` (v66), `docs/factions/shared.md` (planned row removed), the register, the agent-text golden (owner-approved card), `TestShippedDataLoads` (177).

## `EFX-084`

**A script can mill the opponent: `ctx.mill_opp(n)`; three mill cards ship.** Raised 2026-12-05 out of `CRD-028` (owner-approved cards), built 2026-12-07 when the owner asked for it ("làm efx84"), which is the approval to widen the Lua API and the triggers.

- **The call:** `EffectAPI.MillOpponent(n)` (`internal/engine/deck_spells.go`), Lua `ctx.mill_opp(n)`, n 1-5, in the acting hooks (the same ones that may heal). The top n of the opponent's deck go to their graveyard in order, one public `mill` event each (player = the milled seat), through `toGraveyard` (Xuống mộ fires, a created card vanishes). A short deck mills what it holds; milling never loses (only a draw does, `RUL-032`). Returns the number milled. The top cards are public once milled, as every graveyard card.
- **New trigger placement:** a continuous spell may list `opp_turn_start` (Đầu lượt của đối thủ; environments only before). `turnStart` raises the opponent's continuous spells' `opp_turn_start` after the current player's own zone `turn_start` (`raiseZoneHooks(other(p), TriggerOppTurnStart)`), i.e. after that player's draw. The loader accepts it on environments and continuous spells only.
- **Cards (MYT, faction-less, art 2026-12-07, records in `data/cards/art/`):** Bookworm / Mọt Sách 106 (common 1/1; Khi được Triệu hồi thường: mill 3), Hungry Ghost / Ma Đói 107 (rare 2/4; Mỗi lượt: mill 2, may still attack, no gate: there is no read of the opponent's deck size), Whirlpool / Xoáy Nước 108 (rare continuous, 3 turns; Đầu lượt của đối thủ: mill 2).
- **Not done:** Bottomless Well (trap, mill 3 when the opponent draws or searches by an effect) waits on `EFX-086`. Hungry Ghost is to be balanced with Battle Mage (`CRD-025`): the same stall-and-grind shape. Unmeasured in play.
- **Guards:** `TestMillOpponent` (`internal/engine`: order, events, short deck, refused hook and n), `TestMillOppSandbox`, `TestMillCardsData`, `TestBookwormMillsThreeOnSummon`, `TestHungryGhostMillsTwo`, `TestWhirlpoolMillsAtOpponentTurnStart` (after the opponent's draw) (`internal/effects`); `TestOppTurnStartEnvOnly` still refuses a monster, an instant and a trap.
- **Moved:** `docs/lua-api.md` (v65), `docs/factions/shared.md` (planned rows removed), the register, the agent-text golden (owner-approved cards), `TestShippedDataLoads` (176).

## `RUL-030`

**Hand traps: a monster answers an opponent's chain link from the hand (trigger `from_hand`, "Từ tay").** Raised 2026-12-05 by the owner out of `CRD-028`, built 2026-12-07 (spec `docs/superpowers/specs/2026-12-07-hand-traps-design.md`, Lua API v64, branch `feat/hand-traps`).

- **Owner answers (2026-12-07):**
  - events: a hand window opens when the opponent activates an effect, that is every chain link, in every turn;
  - price: the card goes from the hand to the graveyard, and each player uses at most one "Từ tay" card per turn;
  - hiding: the window opens always (option A: it needs a non-empty hand and an unused mark, never what the hand holds);
  - scope: the rule, two new mercenaries (Moth Spirit, Hush Crow), Night Owl and Lookout Tower (closes `EFX-082`);
  - Night Owl: tied to the window, "khi đối thủ kích hoạt hiệu ứng".
- **The window:** `handWindow` (`internal/engine/chain.go`): non-empty hand, mark unused, `HandTrapEffects` present, not game over. Options `trap:<zone>`, `hand:<idx>`, `skip`. The window is private, so the opponent sees `options: []`. A skip-only window is auto-skipped by the server for both seats (`autoSkipLocked`, `internal/match/follow_up.go`; see the final-review fix wave below).
- **Hidden information:** the public `decision` answer reads `hand`, the `hand_trap` event names the card and never the index, and the agent panel rewrites `choose:hand:<n>` to `choose:hand` (`maskItem`). Guard: `TestHandTrapWindowNoLeakToAgent`, `TestMaskItemHidesHandAnswerIndex`.
- **Rulings:**
  - the order of one result is ward, then `deck_lock`, then `summon_draw`, then `opp_draw` (so a result with `deck_lock` and `opp_draw` draws nothing);
  - `deck_lock` and `summon_draw` are hand-only: a set trap's result carrying either is invalid and counts as `{}`;
  - the summoner of a Special Summon is the effect's owner (the player who plays the card for `summon_opp` / `summon_free`), so a token the owner puts on the opponent's field still counts for the owner;
  - the `from_hand` rule needs `HandTrapEffects` (the production Runner always has it), so engine fakes without it open no new windows;
  - the EFX-080 interaction: negation is field-only, so a negated side still answers from the hand (`TestHandTrapUnderMonsterNegation`);
  - card texts drop the repeated "Từ tay," because the keyword chip already shows it, and Hush Crow reads "nếu" (the factiondoc loader refuses a text starting with another keyword's label, and "Khi đối thủ kích hoạt hiệu ứng" is `opp_effect`'s);
  - `Play` and `PlayGuarded` return the entries of the auto-skips that directly follow the play (`finishWithSkips`), so the agent's result shows the whole resolution; the auto-skip reason is empty;
  - test helpers: `enginetest.SkipEmptyChainWindows[Err]` answers skip-only windows the way play does, which replaced 140+ per-test edits; a window with any other option is never auto-answered;
  - the card flight animation for `hand_trap` is not built (the log line ships).
- **Final-review fix wave (owner decisions 2026-12-07):**
  - **the server auto-skips the human's skip-only chain windows too**, not the UI: nearly every agent link opened one (the human almost always holds a card), and the UI could answer it only after the replay showed the agent's step, so each agent effect cost an extra `wait_for_my_turn` round trip and model turn, and a backgrounded tab could stall every link up to the 45 s timer. `autoSkipLocked` now answers either seat's chain window whose only option is `skip`, under the match lock, in the same `followUpLocked` loop and cap as the agent's; a window with any other option is never answered. The window still opens and is logged (`log.jsonl` and replay unchanged); no state message, MCP result or wait shows it open, and the human timer its open armed is stopped by the skip. Guards: `TestHumanSkipOnlyChainWindowAutoSkipped`, `TestHumanChainWindowWithRealOptionLeftOpen`, `TestEffectDrawHiddenFromOpponentWS`; the mcpserver test helper now asserts no such window is ever left open instead of skipping it;
  - the UI auto-skip stays only as a fallback (if the follow-up cap is ever hit), sent once per window keyed on the seq of its `decision open` event instead of object identity (review Minor 1);
  - accepted timing channel, now on both seats: a window that closes at once tells the other side the answerer had no firable hand or set trap for that link, and one that stays open tells it they had one (the owner accepted this for the agent seat with option A; the human seat has the same channel since the server auto-skips it too);
  - log noise: the game log hides a skipped chain window that changed nothing (`skippedChainWindowSeqs`: its `open`, a reasonless `Bỏ qua` right after it, and the `mắt 1` chain line it opened on). The events stay in the engine log, `log.jsonl` and the replay; a timed-out or reasoned skip and deeper links still show. MCP `get_history` is unchanged;
  - `deck_lock` / `summon_draw` were described backwards in the agent prompt and three docs: `deck_lock` locks the **opponent** of the hand trap's owner, and `summon_draw` draws the **owner** 1 card each time the **opponent** Special Summons (the engine was right; `TestPromptHandTraps` now pins the direction);
  - two copies of the same hand trap in hand list one `hand:` option per card id (the lowest index);
  - the MCP `play` description names `choose:hand:<idx>`;
  - `ctx.is_opp_turn()` is kept.
- **The settle fix:** `Game.settle` returned right after `openNextDecision` when no decision opened, so a trigger raised while a placement landed waited until the next checkpoint. It now keeps looping while triggers or pending steps remain. Guards: `TestPlacementLandingDrainsRaisedTriggers`, `TestLookoutTowerDrawsOnlyOnTheFirstSummon`.
- **Moved:** `docs/mechanics.md` § chains, `docs/lua-api.md` (v64), `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md` (hidden-information bullet), the register, the agent prompt (`TestPromptHandTraps`), the agent-text golden (owner-approved), the keyword pins (live 32 to 34), the pool pin (173).

## `EFX-092`

**A script can return a card from the graveyard to the hand: `ctx.grave_to_hand(id)`; six recycling cards ship.** Raised 2026-12-08 out of `CRD-034`; the owner approved graveyard → hand, spells included, and merged the cast permission for `grave_to_deck` into this item (one Lua API bump, v72; main took v71 for `EFX-093` first). Spec and plan: `docs/superpowers/{specs,plans}/2026-12-08-grave-to-hand*.md`.

- **The call:** `EffectAPI.GraveToHand` (`Game.graveToHand`, `internal/engine/deck_spells.go`): the **oldest** copy of any non-token, non-created card in the owner's graveyard (monster, spell or trap), the **newest** copy in `on_ally_destroyed` (the card just destroyed is the one wanted), `dropGraveMark` kept aligned, inserted at a random hand position (`g.rng`). Public `grave_to_hand` event {player, card, hand_idx}: both seats see the card, `hand_idx` only the owner (as `search`). Allowed in `on_cast` of an instant, in `on_choice` with trigger `cast`, `destroyed`, `graveyard`, `summoned` or `per_turn`, and in `on_ally_destroyed`; a script error elsewhere, a missing card moves nothing.
- **Not a draw:** no `draws` label (of the six, only Gleaning carries `draws` (pin 29 → 30)), and Hush Crow's `deck_lock` does **not** block it, since the card says deck → hand and nothing leaves the deck.
- **Reads:** `ctx.grave_cards{kind?, <one filter>?}` with `kind` `monster` (default) | `spell` | `trap` | `card`, like `deck_cards`; each entry carries `count`, the copies of that id. `ctx.grave_to_deck` is also allowed in `on_choice` of a cast; `ctx.event.destroyed.owner` in `on_ally_destroyed`.
- **The owner's renumber decision:** the six cards go at the end of their faction's block and every later card moves up (BAS: 12-22 +1, 23-37 +2, 38-70 +3; MYT: 37-68 +1, 69-114 +2), so BAS is 74 and MYT 116 (pool 190). Rebased onto `EFX-093` (main shipped Oath of Two Blades as BAS 77, after the faction-less cards): under the same rule **Oath of Two Blades moved BAS 77 → 51** (the end of the Hiệp sĩ block) and every faction-less card moved up by 1 (Gleaning 74 → 75, Single Banner 73 → 74), so BAS is 75 and the pool 191. **Records keep the old numbers** (`docs/decisions.md`, `docs/superpowers/`, art records, closed `TODO.md` rows): a number in a record names the card at that date, the card's id is the stable key. Several Lua header comments were already stale from `CRD-032`; they now read the current numbers.
- **Four rulings made mid-run (they changed the spec):**
  - Book of Life and Death ships with **no cast gate**: a continuous spell cannot have `can_cast` (`castActions` asks the gate for instants only, the loader refuses it without a `cast` effect), the card text has no such condition, and the gate was a designer checklist note. Cost if wrong: a Book can be cast with no Tây Du monster out.
  - `grave_to_hand` is also allowed in `on_cast`, so Turtle Claw takes the Crossbow with no step, as the spec says.
  - `grave_cards` entries gain `count`, so Gleaning's gate counts copies (three monsters of two ids count 3).
  - `grave_cards` with a non-monster kind plus a name, contains or faction filter matches spells and traps too (`Presence.Matches` is monster-only; found in review, fixed with a test).
- **Cards:** Hatchery Keeper / Người Giữ Tổ Rồng (BAS 12), Scavenge / Hôi Của (BAS 24), Acorn Keeper / Sóc Giữ Hạt (BAS 40), Gleaning / Mót Lúa (BAS 75), Turtle Claw / Móng Thần Kim Quy (MYT 37), Book of Life and Death / Sổ Sinh Tử (MYT 70, continuous, 3 turns). `CRD-034` stays open: 7 of 10 shipped (with Oath of Two Blades, `EFX-093`).
- **UI and agent:** the log line "<ai> lấy <lá> từ mộ lên tay" (`describeEvent.ts`; the card is public, never the hand position), a card-arrival effect at `hand_idx` like a search (`boardEffects.ts`), and the same line for the chat prompt (`internal/chat/prompt.go`).
- **Guards:** `internal/engine` graveyard-to-hand tests, `internal/effects/{v72_api,recycling_cards}_test.go`, `internal/cards/numbering_test.go`, the pool pins (191, BAS 75), `describeEvent.test.ts`, `boardEffects.test.ts`, `TestDescribeGraveToHand`.
- **Moved:** `docs/lua-api.md` (v72), `docs/mechanics.md` § Graveyard to hand, `docs/TECHNICAL_OVERVIEW.md`, `docs/card-design.md` (register: planned → shipped), `docs/factions/{dragon,forest,lac_hong,tay_du,shared}.md` (empty planned sections removed), the agent-text golden (owner-approved).

## `EFX-078`, `EFX-079`

**The opponent's third summon of a turn opens a window; Omen Comet and Falling Stars ship.** Raised 2026-12-05 out of `CRD-028`; the owner chose on 2026-12-08 ("làm efx79") to build both items and ship both cards together, since `EFX-079` has no card without `EFX-078`. Lua API v69. Spec and plan: `docs/superpowers/{specs,plans}/2026-12-08-third-summon*.md`.

- **The count:** `Game.summons[p]` counts every unit the **turn player** lands (a Triệu hồi thường and everything `noteSpecialSummon` sees, each unit 1: Snow White's four Dwarf tokens count 4). The non-turn player's summons never count. Reset in the Draw phase with `specialSummons` and `handTrapUsed`. The first time it reaches 3 the window is due, once per turn (a batch crossing 3 makes it due once).
- **The window:** `third_summon`, for the non-turn player at the first checkpoint with an empty chain and no decision, trigger or step open (a 3rd summon inside a chain or an effect waits for it; during an attack step it opens at the next checkpoint, routed by its own `Window` value). It opens on **public facts only**, as `RUL-030`: a firable `opp_third_summon` trap, or a non-empty hand and an unused hand-trap mark. Private (the turn player sees `options: []`), the hand answer is published as `hand`, and a skip-only window is auto-skipped by the server for both seats (`autoSkipLocked`, `internal/match/follow_up.go`). An answer spends the same once-per-turn mark as `RUL-030`, the hand card goes to the graveyard first, and the effect is the first link of a new chain the turn player may answer.
- **Opt-in gate:** a `from_hand` card is offered in this window only if its `can_trigger` returns true there. A hand card with no gate is closed (the safe default: a future hand trap never leaks into it); a trap with no gate is open. The three `RUL-030` cards now gate on `ctx.event.kind == "chain"` (Hush Crow gained a `can_trigger`); `ctx.event` is `{kind = "third_summon", count}` in the window and the chain-window event gains `kind = "chain"`.
- **Trap trigger:** `opp_third_summon` (keyword "Khi đối thủ Triệu hồi lá thứ 3" / "On Opponent's Third Summon", colour `keyword.opp_third_summon`, trap only), registered beside `opp_summon`. GLOSSARY rows, UI fixture and colour, HowToPlay chips.
- **Result keys** (engine-applied, hooks read-only, precedent `EFX-070`; order `sacrifice_board`, `summon_self`, `opp_token`): `sacrifice_board` (both kinds), `summon_self` and `opp_token` (hand only), `destroy_summoned` (trap only). A key of the wrong kind, an unknown token id or an unknown key **refuses the whole result** as a script error for that effect; nothing applies.
- **Rulings:**
  - `sacrifice_board` goes through `sacrificeToGraveyard`: Xuống mộ fires, no Bị phá, **Bất tử does not save**, tokens and created cards vanish, equips go to their owners' graveyards (no `equip_destroyed`), a foreign unit to its owner's. Owner's field first, then the opponent's, each target re-checked; face-down Phép/Bẫy and environments stay.
  - `destroy_summoned` is an ordinary effect-destroy: Bị phá fires and wards apply, and **Bất tử does not save** (the keyword text says it never stops a destroying effect). The spec first said it did; corrected 2026-12-08 (`df2c757e`).
  - `summon_self` revives the **answering copy** (tracked by graveyard index, so a second copy in the graveyard is never taken) and is also refused by the card's own special-summon limits (`specialSummonRefusal`: `tag_limit`, `one_per_field`...).
  - `opp_token` is a Special Summon by the owner: it fires the turn player's `opp_special_summon` reactions and does not count for the turn player.
  - Omen Comet is `special_only` (it is never Normal Summoned).
- **Cards (faction-less, art by the owner):** Omen Comet / Sao Chổi Điềm Dữ (MYT 112, epic monster 6/2, `from_hand`, gate `kind == "third_summon"`, result `{sacrifice_board, summon_self, opp_token = "star_shard_token"}`), Falling Stars / Mưa Sao Băng (MYT 113, rare trap, `opp_third_summon`, `{destroy_summoned = true}`, no gate), token Star Shard / Mảnh Sao (6/2, normal + fullart). Pool 182 (BAS 70, MYT 113), live keywords 35.
- **Guards:** `internal/engine/third_summon_test.go`, `internal/effects/{v69_api,third_summon_cards}_test.go`, `internal/cards/opp_third_summon_test.go`, `internal/match/third_summon_autoskip_test.go`, `TestPromptThirdSummon` (`internal/agent`), UI `autoSkip.test.ts` and the `ThirdSummonWindow` story.
- **Moved:** `docs/mechanics.md` § third-summon window, `docs/lua-api.md` (v69), `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md` (hidden-information bullet), the register, `docs/factions/shared.md`, the agent prompt, the agent-text golden (owner-approved with the spec), the keyword pins (live 35), the pool pin (183).

## `EFX-082`

**A continuous spell and a hand trap react to the opponent's Special Summons: Night Owl and Lookout Tower ship.** Raised 2026-12-05 out of `CRD-028`, built 2026-12-07 with `RUL-030`.

- **The count:** `Game.specialSummons[p]`, reset in the Draw phase, counts every unit an effect lands: `placeEffectUnit` (tokens, `summon_card`, `summon_self`, every queued placement, a summon trap's landing), `summonOpp` (`RUL-031`) and `summonFree` (`EFX-076`). A Triệu hồi thường, control changes, merges and recalls do not count; nothing counts after game over. `EFX-078` can reuse this count.
- **The trigger:** `opp_special_summon` (keyword "Khi đối thủ Triệu hồi ĐB", continuous spells only), hook `on_opp_special_summon`, `ctx.event = {count, card, opp_turn}`, raised once per firing zone and resolved at the next checkpoint with a zone `on_turn_start`'s powers.
- **Summon draw:** `summon_draw = 1 | 2` (a hand result): each Special Summon by the owner's opponent draws 1 for the owner, at most n times in the turn. It runs inline in `noteSpecialSummon`, so the log reads `summon` then `draw`, and no window opens for it. A draw blocked by `deck_lock` still spends one of n (the count is "times it fired", not "cards drawn"). Night Owl counts tokens (Snow White's four Dwarf tokens draw 2, then it is spent).
- **Deck lock:** `deck_lock = true` (a hand result): the answered side (the opponent of the hand trap's owner) cannot move a card from deck to hand by an effect until the turn ends. Blocked: every `draw`, a chain `opp_draw`, an attack trap's `draw`, `Search`, `TakeRevealed` and the summon draw. Not blocked: the Draw phase and the opening deal. `Search` under the lock still validates its call first. An empty deck never loses under the lock.
- **`ctx.is_opp_turn()` (Lua API v64): kept, owner decision 2026-12-07** (the final review left it to the owner, who kept it as built). Nothing in the sandbox said whose turn it is, and comparing a link's controller is wrong (the opponent can put a link on the chain during the owner's own turn). `EffectAPI.Current()` plus a read-only `ctx.is_opp_turn()` in every hook is the minimal read; Night Owl's gate is `return ctx.is_opp_turn()`. To revert: drop the call and gate Night Owl another way.
- **Cards (MYT 102-105, faction-less, rare, normal + foil, art by the owner):** Moth Spirit / Hồn Bướm Đêm 0/2, Hush Crow / Quạ Câm 1/1, Night Owl / Cú Mèo Canh Đêm 1/1, Lookout Tower / Chòi Canh (continuous, 3 turns).
- **Guards:** `internal/engine/{deck_lock,opp_special_summon,placement}_test.go`, `internal/effects/{v64_api,hand_trap_cards}_test.go`, `internal/cards/opp_special_summon_test.go`.

## `EFX-087`

**A script can discard a whole hand: `ctx.discard_hand(player)`; Clean Slate ships.** Raised 2026-12-05 out of `CRD-028` (the owner approved Clean Slate), built 2026-12-07 when the owner asked for it ("làm efx87"), which is the approval to widen the Lua API.

- **The call:** `EffectAPI.DiscardHand(p)` (`internal/engine/effects.go`), Lua `ctx.discard_hand(player)`, player 0 or 1, only in an instant spell's `on_cast` (`ErrBadDiscardHand` / a script error elsewhere). Every card of that hand goes through `toGraveyard` in hand order with one `discard` event each: a created card vanishes (`EFX-065`), Xuống mộ effects run. Returns the number of cards that left the hand.
- **Hidden information:** the discarded cards become public, as every discard and graveyard card is; the call reveals nothing about the deck.
- **Clean Slate / Làm Lại Từ Đầu** (MYT 98, instant, rare, faction-less): "Cả hai người bỏ hết bài trên tay vào mộ, rồi mỗi người rút số lá bằng số đã bỏ (tối đa 5)." The "(tối đa 5)" is new against the `CRD-028` text: `ctx.draw` draws 1-5, and a hand rarely holds more than 5 on its owner's turn. The caster discards and draws first, so under `RUL-032` (an empty-deck draw loses) a caster with the shorter deck loses first. Castable while the caster holds another card (`hand_count() >= 2`): there is no read of the opponent's hand size, and this keeps it from only refreshing the opponent. Art 2026-12-07 (`data/cards/art/clean_slate.md`).
- **Guards:** `TestDiscardHand` (`internal/engine`: both seats, a created card vanishes, events, refused in `on_choice`, bad player), `TestDiscardHandSandbox`, `TestCleanSlateData`, `TestCleanSlateRefreshesBothHands`, `TestCleanSlateNeedsAnotherCard` (`internal/effects`).
- **Moved:** `docs/lua-api.md` (v62), `docs/factions/shared.md` (planned row removed), the register, the agent-text golden (owner-approved card), `TestShippedDataLoads` (166).

## `EFX-075`

**A script can heal the opponent: `ctx.heal_opponent(n)`; Borrowed Luck ships.** Raised 2026-12-05 out of `CRD-028` (the owner approved Borrowed Luck), built 2026-12-07 when the owner asked for it ("làm efx75"), which is the approval to widen the Lua API.

- **Shape:** a new call rather than a player argument on `ctx.heal`, so no shipped script changes. `EffectAPI.HealOpponent(n)` and `Heal(n)` share one path, `effectAPI.healSeat(p, n)` (`internal/engine/effects.go`): the same hooks, 1-99, the `Ruleset.StartHP` cap, nothing after game over or at 0 HP.
- **Answers to the open points:** the `heal` event's player is the healed seat (the UI's heal flight and the log line "<seat> hồi N HP (card)" already follow the event's player); that seat's own environment `heal_bonus` (Ancient Forest, `CRD-033`) adds to it and its Khi hồi máu monsters trigger (so Borrowed Luck against a Sylvan Sovereign costs its caster HP). The caster's own `heal_bonus` never applies to it.
- **Borrowed Luck / Vận May Vay Mượn** (MYT 97, instant, common, faction-less): "Rút 1 lá. Đối thủ hồi 2 HP." `on_cast`: `draw(owner, 1)`, then `heal_opponent(2)`; castable while the caster's deck holds a card. MYT, as the owner set for new mercenaries (2026-12-05). Art 2026-12-07 (`data/cards/art/borrowed_luck.md`).
- **Guards:** `TestHealOpponent` (`internal/engine`: event, the healed seat's bonus only, cap, read-only hook), `TestHealOpponentSandbox`, `TestBorrowedLuckData`, `TestBorrowedLuckDrawsAndHealsOpponent` (`internal/effects`).
- **Moved:** `docs/lua-api.md` (v61), `docs/factions/shared.md` (planned row removed), the register, the agent-text golden (owner-approved card), `TestShippedDataLoads` (165).

## `CRD-033`

**Ancient Forest becomes a real Forest environment.** Raised 2026-12-06 by the owner ("lá bas29 khá yếu so với các lá cùng loại"), closed the same day.

- **Why:** "Mọi quái Phe Rừng trên sân +1 ATK" and nothing else, while every other environment has an extra (Dragon Sanctuary's sacrifice weight, the Tây Du per-turn effects, Đền Hùng's recycle). It also helped the opponent's Forest monsters, and the Forest deck plays walls and heals (Treant, Forest Cleric, Forest Rain, Sylvan Sovereign), where +1 ATK does little. Read, not measured.
- **Owner chose** (2026-12-06) two of three proposals together: A, your Forest monsters only (`own_only`) with +2 DEF, and C, every heal of yours 1 more. The third (a per-turn summon from the graveyard) was not picked.
- **New text:** "Quái Phe Rừng của bạn +1 ATK / +2 DEF. Mỗi khi bạn hồi HP: hồi thêm 1." / "Your Forest monsters get +1 ATK / +2 DEF. Whenever you heal HP, heal 1 more."
- **How (card data, no script; engine design rule):** environment YAML `heal_bonus` (1-9) → `engine.EnvStats.HealBonus`; `effectAPI.Heal` adds the owner's environment bonus before the starting-HP cap, so the `heal` event and every Khi hồi máu trigger (Sylvan Sovereign's damage) read the larger amount; nothing at full HP. Only effect heals pass through `Heal` (there is no other heal path).
- **Moved:** `docs/HowToPlay.md` + `HowToPlayDialog`, `docs/mechanics.md`, the agent prompt's Environment line, the register in `docs/card-design.md`, the UI `Card.environment` type (`heal_bonus`), the agent-text golden (regenerated under the owner's choice), `make faction-docs`. Field-spell tests that counted the opponent's Ancient Forest on the caster's sprout now expect its own side only (`TestAncientForestOwnSideOnly`, `TestGustDestroysEquipAndEnv`).
- **Guards:** `TestEnvHealBonus`, `TestEnvOwnForestAura` (`internal/engine`), `TestFieldSpellCardsTextMatchesData`.
- **Not done:** unmeasured in play.

## `CRD-031`

**Goblin Axe grows with the swarm instead of copying Iron Sword.** Raised 2026-12-05 by the owner ("lá bas23 và bas41 hiện đang giống nhau"; Iron Sword BAS 54 and Goblin Axe BAS 19 since `CRD-032`), closed 2026-12-06.

- **Why:** both were common equips with +2 ATK; Goblin Axe only added the Goblin limit, so it was a strictly worse Iron Sword ("one role per card", `docs/card-design.md`).
- **Owner chose** (2026-12-05, option A of three: the others were a deck summon on the monster's death, or +3 ATK): "Chỉ gắn cho quái Phe Goblin. Quái được gắn +1 ATK cho mỗi quái Phe Goblin khác của bạn trên sân (tối đa +4)." Iron Sword unchanged.
- **Corrected before merge (owner, 2026-12-06):** a field has 3 slots (`MaxField`), so at most 2 other Goblins: +1 each topped out at +2, the old flat value, and the "+4" could never be reached (the first engine test hid it by capping at `MaxField-1`). The owner chose **+2 ATK per other Goblin, at most +4** (0 / +2 / +4); the cap test now fails if a 3-slot field cannot reach it. ⚠️ Check a "per X" grant against `MaxField` before proposing its cap.
- **How (card data, no script):** equip YAML `per_ally: {atk, max, faction?}` (faction defaults to `equip.faction`; atk 1-9, max atk-9), `engine.EquipStats.PerAlly` (`EquipPerAlly{Faction, ATK, Max}`), read live in `spellBonus` by `perAllyBonus`: every other unit on the equipped unit's side whose card has the faction. A token has no faction and never counts, the same as Goblin King's `count_own_field` (the owner's open question, answered by that reference). Not allowed on an opponent equip (`target: opponent` refuses other grants).
- **Moved:** `docs/HowToPlay.md` + `HowToPlayDialog`, `docs/mechanics.md`, the agent prompt's faction-cards line, the register in `docs/card-design.md`, the UI `Card.equip` type (`per_ally`), the agent-text golden (regenerated under the owner's choice), `make faction-docs`. The Goblin deck keeps 2 copies.
- **Guards:** `TestEquipPerAllyCountsOtherGoblins`, `TestEquipPerAllyCapsAtMax` (`internal/engine`), `TestGoblinAxeLoaded` (now compares `EquipStats` with `reflect.DeepEqual`), `TestFactionEquipsTarget` (the axe on a lone Goblin beside a token and a Dragon Egg gives +0).
- **Not done:** unmeasured in play.

## `CRD-029`

**The first faction-less MYT cards ship: five mercenaries buildable on today's engine.** Raised 2026-12-05 out of `CRD-028` (owner-approved list), closed 2026-12-06.

| no | card | kind | effect | how |
| --- | --- | --- | --- | --- |
| MYT 90 | Shared Fortune / Lộc Chia Đôi | instant · common | Rút 1 lá; đối thủ cũng rút 1 lá. | `on_cast`: `draw(owner, 1)` then `draw(opp, 1)`; castable while the caster's deck holds a card |
| MYT 91 | Blood Price / Giá Máu | instant · common | Chọn 1: trả 3 HP, rút 1 lá; hoặc trả 5 HP, rút 2 lá. | public step `pay3` / `pay5`; HP paid in `on_choice` (the price depends on the pick, so a negated cast pays nothing); castable while HP > 3 and the deck holds a card; `pay5` listed only while HP > 5 |
| MYT 92 | Heaven's Bounty / Lộc Trời | instant · rare | Đối thủ rút 3 lá. | `on_cast`: `draw(opp, 3)`; a finisher against a short deck since `RUL-032` |
| MYT 93 | Typhoon / Cuồng Phong | instant · epic | Trả 4 HP: phá mọi lá Phép/Bẫy trên sân đối thủ. | `cost` pays 4 HP (RUL-018, paid even when negated); `on_cast` destroys every opponent Phép/Bẫy (face-down and environment included), no confirm step; castable while HP > 4 and the opponent has one |
| MYT 94 | Ember Imp / Tiểu Hoả Quỷ | monster · common · 2/2 | Mỗi lượt: 1 sát thương cho đối thủ cho mỗi quái trên sân đối thủ (tối đa 3). | `on_activate`: `damage(min(#opp_field(), 3))`, tokens counted; listed while the opponent has a monster; it may still attack (unlike Battle Mage) |

- **Numbers:** faction-less cards come last in a series (`CRD-032`), so they take MYT 90-94; the MYT pack rolls by series and takes them.
- **Lua API v58** (owner approved the widening, 2026-12-06): `ctx.destroy_spell` is allowed in `on_cast` too (sandbox guard and `effectAPI.DestroySpell`), so Typhoon needs no one-option step; the first build had one.
- **Art** (2026-12-06, Gemini): `normal` + `foil` (Typhoon also `fullart`), each image cropped 160px at the bottom to drop Gemini's mark, records in `data/cards/art/<id>.md`.
- **Not done:** Ember Imp is to be balanced with Battle Mage (`CRD-025`); unmeasured in play.
- **Moved:** `TestShippedDataLoads` (160), the agent-text golden (regenerated: the owner approved the cards in `CRD-028`), `make faction-docs`, `docs/factions/shared.md` (shipped rows left the planned list), the register in `docs/card-design.md`.
- **Guards:** `TestDestroySpellOnlyInCastOrPerTurnChoice` (engine, v58), `TestDestroySpellStillRaisesElsewhere`, `internal/effects/mercenary_cards_test.go` (data, both draw, both Blood Price options and the HP gates, deck-out by Heaven's Bounty, Typhoon keeps the caster's own spells, Ember Imp burns 1 per monster and keeps its attack).

## `EFX-076`

**The Cự Thú group: one per field by tag, and a free summon against it.** Raised 2026-12-05 out of `CRD-028` for River Serpent / Thuồng Luồng, closed 2026-12-06. Spec: `docs/superpowers/specs/2026-12-06-kaiju-cards-design.md`.

- **Owner answers 2026-12-06.** (1) A field holding a Cự Thú refuses every summon of another (Normal, Special, `summon_opp`); a foreign Cự Thú counts for its controller's field. (2) While the opponent's field holds a Cự Thú, River Serpent may be Special Summoned from the hand to your own field at no cost: no summon used, the summoner picks the stance, no summon trap. (3) Ship the cards with the mechanics; River Serpent goes to MYT (95).
- **Builder's call:** a `summon_opp` checks the tag after its sacrifices, so sacrificing their Cự Thú lets yours land (Yu-Gi-Oh's Kaiju play). Cheap to flip: `summonOppActions` passes the set to `fieldRefuses`.
- **Data.** Tag `kaiju` (Cự Thú / Kaiju) in `engine.Tags`; `tag_limit: <tag>` (one of the card's tags) and `summon_free: {opp_tag}`, monsters only, `summon_free` refused with `summon_to`, `summon_by_tag`, `no_special_summon`. `/api/cards`, the faction docs and the rules panel print both.
- **Engine.** `fieldHoldsOnePer` now reads `fieldRefuses(p, c, freed)`: the id check of `one_per_field` and the tag check, so every placement path that refused a one-per-field copy refuses a second Cự Thú. `summonFreeActions` / `summonFree` (`internal/engine/summon_opp.go`): `summon_free:<hand>:<slot>:<stance>`.
- **UI.** A "Triệu hồi ĐB miễn phí" hand-menu entry, slot step on your row, stance pick (cursor `Flow.via = "summon_free"`).
- **Guards.** `internal/engine/kaiju_test.go`, `TestKaijuDataParsed`, `TestKaijuDataInvalid`, `TestFactionDocKaiju`, `TestAPICardsRulesFields`, `TestPromptKaiju`, `TestKaijuCardsData`, `TestRiverSerpentFreeSummonAgainstAKaiju`, `cursor.test.ts` "summon_free onto your own field (EFX-076)", `actionLabel.test.ts`, `rulesLines.test.ts`.

## `EFX-088`

**A spell deals damage when cast.** Raised 2026-12-05 out of `CRD-028` for Fireball and Volcanic Burst, closed 2026-12-07. Spec: `docs/superpowers/specs/2026-12-07-cast-damage-design.md`.

- **What was there.** `ctx.damage` raised in `on_cast` (the `damage` call's allowed hooks in `internal/effects/sandbox.go`; `effectAPI.Damage` returned 0 for `hookCast`).
- **Built.** Both accept an instant spell's `on_cast`; `can_cast` and `cost` still refuse it. Same rules as every other damage: the opponent only, 1-9, damage path (`damage` event with the source card, ward, `hp_zero`, game over). Lua API v60.
- **Refused approach:** a card-data `damage: N` on spells. The cards already use `on_cast`, and Volcanic Burst needs the `cost` hook anyway.
- **Owner answers 2026-12-07.** Fireball goes to BAS (68), Volcanic Burst to MYT (96). Volcanic Burst's 2 HP is a cost like Typhoon's (`can_cast` HP > 2, `cost` `pay_hp(2)`): paid before the link, so a negated cast still paid, and it never kills its caster.
- **Cards.** Fireball / Hoả Cầu, common, `fireball.lua` `ctx.damage(3)`; Volcanic Burst / Núi Lửa Phun, rare, `volcanic_burst.lua`. Both faction-less instant spells, printings `normal` + `foil`, art (Gemini, 2026-12-07) with records in `data/cards/art/<id>.md`.
- **Not done:** balance with Battle Mage and Ember Imp (`CRD-025`); unmeasured in play.
- **Moved:** `TestShippedDataLoads` (164), the BAS count (68), the agent-text golden (cards approved in `CRD-028`), `make faction-docs`, `docs/factions/shared.md` (both rows left the planned list), the register in `docs/card-design.md`.
- **Guards.** `TestDamageInCast` (engine), `TestOnCastMayDamage` (effects), `internal/effects/burn_spells_test.go` (data, Fireball deals 3, Volcanic Burst pays 2 and deals 5, not castable at 2 HP).

## `EFX-077`

**A monster trigger at the start of its controller's turn, and a call that burns that controller.** Raised 2026-12-05 out of `CRD-028` for Molten Giant / Khổng Lồ Dung Nham, closed 2026-12-06.

- **What was there.** A foreign unit's `turn_start` ran at its **owner's** turn start, and `ctx.damage` hit the owner's opponent: a Molten Giant on the opponent's field would burn them at the wrong turn, and one on its owner's field would burn the wrong player.
- **Owner chose** a new trigger over a card-data field or a reworded text (2026-12-06; it widens the Lua API).
- **Built.** Trigger `controller_turn_start` (keyword "Đầu lượt của người điều khiển", live, colour `keyword.controller_turn_start`, monsters only): `raiseControllerTurnStart` raises it after the current player's `turn_start` units, before the environments, for every non-token unit on the current player's field, whoever owns it. `ctx.lose_hp(n)` (`EffectAPI.LoseHP`, 1-9, only there): the controller loses n through the damage path; not a cost. Lua API v59.
- **Card.** Molten Giant ships as **BAS 67** (owner), epic 6/6, `special_only`, `summon_opp: {sacrifice: 2}`, `molten_giant.lua` `ctx.lose_hp(2)`.
- **Guards.** `TestControllerTurnStartHitsItsController`, `TestControllerTurnStartOnItsOwnersField`, `TestLoseHPOnlyInControllerTurnStart` (engine and effects), `TestLoseHPCanEndTheGame`, `TestControllerTurnStartHookLoseHP`, `TestControllerTurnStartHookLoadErrors`, `TestMoltenGiantBurnsItsController`; keyword pins (32 live).

## `WEB-028`

**A `summon_to: opponent` card picks its slot on the opponent's row.** Found 2026-12-06 while building `RUL-031`, closed the same day.

- **What was wrong.** The engine lists Trọng Thủy's `summon:<h>:<slot>:<stance>` over the opponent's free slots (`RUL-021`), but the cursor's slot step always sat on `myField` and `DuelTable` lit your own row: with 2+ free opponent slots the player saw your slot of the same index (possibly holding your monster). Enter still sent the right `field_idx`, so the card always landed right; only the pointer was wrong. With 1 free slot the step is skipped, which hid it.
- **Fix.** `cursor.ts` splits the summon flow into `Flow = { opp, via }`: `opp` walks the opponent's row (a summon_opp, or a hand card with `summon_to: "opponent"`, read from the view when its entry opens), `via: "summon_opp"` reads the summon_opp actions. `toTableProps` then sets `slotPicking.opponent`, which `DuelTable` already draws on the opponent's `FieldRow` (`RUL-031`).
- **Guard.** `cursor.test.ts` "summon_to: opponent picks its slot on the opponent's row (WEB-028)".

## `RUL-031`

**A monster can be Special Summoned from the hand onto the opponent's field by sacrificing the opponent's monsters (Kaiju role).** Raised 2026-12-05 out of `CRD-028` for River Serpent / Thuồng Luồng and Molten Giant / Khổng Lồ Dung Nham, closed 2026-12-06. Spec: `docs/superpowers/specs/2026-12-06-opponent-sacrifice-summon-design.md`.

- **Card data.** `summon_opp: {sacrifice: N}` (1..`engine.MaxSummonOppSacrifice` = 3) and `special_only` (never Normal Summoned), monsters only; `summon_opp` refused with `summon_to`, `summon_by_tag` or `no_special_summon`. Both reach `/api/cards`, the faction docs and the rules panel ("Chỉ Triệu hồi ĐB", "Triệu hồi ĐB từ tay lên sân đối thủ … hiến tế N quái của đối thủ").
- **Action.** `summon_opp:<hand>:<slot>:<stance>:<sacrificed slots>` (type `summon_opp`, `sacrifice` = the opponent's slots), listed in the owner's Main phases by `summonOppActions`: every set of exactly N occupied opponent slots (any unit, Bất tử, foreign and token included, each counts 1), every slot free after them, both stances.
- **Owner answers 2026-12-06 (all "a").** (1) It does not use the turn's summon. (2) The summoner picks the stance. (3) It opens no `opp_summon` trap window. (4) The sacrificed monsters' Xuống mộ fire.
- **Resolution** (`Game.summonOpp`, `internal/engine/summon_opp.go`): the units are sacrificed (no destroy: Bất tử does not save them; each goes to its owner's graveyard through `homeOf`, a token vanishes, merge material follows), the card lands with `Foreign: true` (`RUL-021` rules from there), `summon` event with `foreign: true` and no `normal`, then each sacrificed card's Xuống mộ.
- **UI.** One "Triệu hồi lên sân đối thủ" hand-menu entry; the sacrifice and slot steps walk the opponent's row (`oppField`, `opp` on the cursor modes, `opponent` on `slotPicking` / `sacrificing`), then the stance pick. Agent prompt: the RUL-031 bullet.
- ⚠️ **Not fixed here:** a `summon_to: opponent` Normal Summon (Trọng Thủy) still ran its slot step on your own row although its slots are the opponent's; fixed in `WEB-028`.
- **Guards.** `internal/engine/summon_opp_test.go` (listing, not gated by the summon, apply, own foreign unit goes home, Xuống mộ fires, no summon window, `special_only`), `TestSummonOppParsed`, `TestSummonOppInvalid`, `TestFactionDocSummonOpp`, `TestAPICardsRulesFields`, `TestPromptSummonOpp`, `cursor.test.ts` ("summon onto the opponent's field (RUL-031)"), `actionLabel.test.ts`, `rulesLines.test.ts`.

## `CRD-032`

**Card numbers follow the factions; the catalog filters by series.** Raised 2026-12-06 by the owner ("sắp xếp lại thứ tự của bas và myt theo series và phe cho khớp, hiện tại còn lộn xộn quá, và có filter theo từng phe ko"), closed the same day.

- **Why:** the catalog sorts by series, then number, and the numbers followed the order cards shipped in, so factions were interleaved (BAS 23 Iron Sword, 24 Ancient Forest, …; MYT Lạc Hồng 1-10, then Tây Du, then Lạc Hồng again at 34).
- **Owner chose** renumbering the cards over a display-only sort (asked 2026-12-06), knowing the collector codes change.
- **What changed:** inside each series, cards are numbered by faction in `engine.Factions` order (Rồng, Goblin, Rừng, Hiệp sĩ, Lạc Hồng, Tây Du, Cổ Tích), faction-less cards last; inside a faction the old order is kept. BAS 55 of 66 and MYT 61 of 89 cards moved. `data/cards/basic.yaml` and `myt.yaml` list cards in number order (`TestBasicPoolHasSixtySixCardsNormalFirst`, the MYT order check); a wave comment now sits above the first card it named, not always beside its whole wave. Ids, art files, collections (keyed by card id and printing) and decks are untouched.
- **Docs:** `make faction-docs`; collector codes in `TODO.md`, `docs/card-design.md`, `docs/mechanics.md`, `docs/TECHNICAL_OVERVIEW.md` rewritten. ⚠️ **Older records keep the old numbers:** every `MYT n` / `BAS n` in the records below this one and in `docs/superpowers/` is the number before 2026-12-06; look the card up by its id.
- **Series filter:** `CatalogFilter.series` (`all` or a code; a token has no series, so a pick hides tokens), `catalogSeries(cards)`, a `Series` select before `Phe` in the catalog and the deck builder. The `Phe` filter already existed (with `Không phe (đánh thuê)`).
- **Guards:** the shipped-data pins in `internal/cards` and `internal/effects` (numbers updated), `catalog.test.ts` (series filter), the `CardsPage` `SeriesFilter` story.

## `RUL-033`

**A deck holds 20 to 30 cards.** Raised 2026-12-07 by the owner ("giới hạn của card trong deck sẽ là 20-30 lá, mục tiêu là deck mỏng thì dễ lấy chủ lực lên hơn, ko cần nhiều đánh thuê"), closed the same day. Spec: `docs/superpowers/specs/2026-12-07-deck-size-range-design.md`.

- **Owner decisions.** 20 minimum, 30 maximum; `cards.MaxCopies` (3) and the limit list stay; each seat picks its own size ("2 bên thoải mái xài deck miễn số lá trong khoảng cho phép"). The engine checks the range too (refused: only `BuildDeck` checking the minimum, which would let code start a 5-card game). The deck builder counter keeps `N / 30`.
- **Built.** `Ruleset.DeckSize` became `DeckMin` (20) and `DeckMax` (30) (json `deck_min`, `deck_max`); `engine.New` refuses each deck outside the range ("player %d deck has %d cards, want 20-30"). `cards.BuildDeck`: `Deck cần ít nhất 20 lá (đang có N)` / `Deck tối đa 30 lá (đang có N)`; account decks (save, `Resolve`) and the YAML loader go through it. UI `deckRules.ts` `DECK_MIN` / `DECK_MAX` with the same two messages, `+` stops at 30, the counter is bright from 20 to 30. The agent prompt says "Deck: 20 to 30 cards, each player picks its own size (`my_decklist` gives yours)".
- **Not done.** The shipped decks stay 30 cards (legal) until `CRD-035`. ⚠️ A thin deck decks out sooner: about 16 of its owner's turns at 20 cards (26 at 30), and since `RUL-032` an effect draw from an empty deck loses too; unmeasured in play.
- **Moved.** Test fixtures that set `DeckSize = n` set both bounds to n (mechanical); messages in `internal/cards`, `internal/decks`, `internal/server` and `deckRules.test.ts` tests; `docs/HowToPlay.md` + `HowToPlayDialog`, `README.md`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`.
- **Guards.** `TestNewDeckSizeRange`, `TestBuildDeckSizeRange`, `TestBuildDeckMessages`, `TestLoadDeckWrongSize`, `TestRuleErrors`, `TestMyDecksErrors`, `TestWorkdirRulesFromRuleset`, `deckRules.test.ts` "accepts 20 to 30 cards (RUL-033)".

## `RUL-032`

**Every draw from an empty deck loses, an effect's too, not only the Draw phase draw.** Raised 2026-12-05 by the owner ("thêm luật cho thua") with the deck-out cards of `CRD-028`, closed 2026-12-06.

- **Engine.** One path, `Game.drawOrLose(p)` (`internal/engine/game.go`): nothing once the game is over; an empty deck ends the game for the other seat (`game_over`, `detail` `deck_out`). The Draw phase, `ctx.draw` (`effectAPI.Draw`), a trap's `draw`, a chain trap's `opp_draw` and the On Leave draw all use it. The opening deal and the opening redraw keep the plain `draw` (a 30-card deck cannot run out there).
- **Owner answers 2026-12-06.** (1) A partial draw (2 asked, 1 left) draws the card that is there, then loses. (2) When one effect empties both decks, the first player to draw from an empty deck loses; the effect's script order decides (a card that makes both draw lists its user first). No draw result was added.
- **Shipped cards that change.** Every forced draw can now kill (Nullify's `opp_draw`), every own draw can lose (Lucky Rummage, Goblin Scout, the On Leave draw of a foreign unit). Heaven's Bounty (`CRD-029`) is buildable.
- **Text.** `docs/HowToPlay.md` and `HowToPlayDialog` (both), `docs/lua-api.md` (`ctx.draw`, trap `draw`, `opp_draw`), `docs/mechanics.md` (On Leave), the agent prompt (Draw phase line, the Goblin Scout example, ownership, Conceding).
- **Guards.** `internal/engine/draw_loss_test.go` (partial draw, the first drawer loses, a trap's draw), `TestEffectDrawFromEmptyDeckLoses`, `TestOppDrawCappedAndEmptyDeck`, `TestForeignLeaveEmptyDeckLoses`, `TestLuckyRummageShortDeck`, `TestNullifyEmptyDeckLoses`, `TestPromptDeckOutByEffect`. The old tests that pinned "no loss" were turned over, not deleted.

## `WEB-027`

**Four chain UI details from `RUL-018` fixed.** Raised 2026-11-30 out of the `RUL-018` final review, closed 2026-12-05. None hid or leaked information.

- **Answering trap** (`ui/src/utils/boardEffects.ts`): on its `trap` event a trap still face up in its zone in the step's view does not fly; it flies from that zone on the `effect` or `negate` event of its link, once the view after shows the zone without it. A trap fired and resolved in one step still flies once, on `trap` (its zone was face down before the step).
- **Negated environment:** when the environment zone still shows another card after the step, the `destroy{zone: env, detail: negated}` flight is dropped (it read as the old environment leaving); only the cast flight plays and the log says it was negated. Over an empty zone it still flies to the graveyard.
- **Chain strip** (`ChainStrip.tsx`): the strip is `role="group"`; a visually hidden `role="status"` reads only "Mắt N: <Bạn|Claude>, <card>", so a screen reader hears one line per new link instead of the whole chain.
- **Log** (`describeEvent.ts`): "<card> của bạn / của Claude bị vô hiệu" and "… không còn mục tiêu", like the zone destroy line. "hết hạn" / upkeep lines unchanged.
- **Guards:** `boardEffects.test.ts` (answering trap waits then flies on `effect` and `negate`; one-step trap flies once; negated environment with and without an old one), `describeEvent.test.ts` (owner in both lines), the `ChainStrip` `TwoLinks` story (one live region, newest link only).

## `CRD-027`

**Two shipped Cổ Tích decks, one per play style, with faction-less BAS cards as mercenaries.** Raised and closed 2026-12-05 on the owner's request ("build thêm các deck cho những phe đã thêm": Lạc Hồng had four, Tây Du three, Cổ Tích none). Each 30 cards, at most 3 copies, the limit list kept. Unmeasured in play.

- **Rừng sâu** (`fairy_tale_forest`): Big Bad Wolf x2, Little Red Riding Hood x3, Huntsman x3, Grandmother x3, Straw / Wood / Brick House Pig x3 each, Dark Forest x2, Enchanted Castle, Brick Wall x3, Cursed Spindle x2; Wayfinding, Gust.
- **Cung điện** (`fairy_tale_palace`): Fairy Godmother x2, Evil Queen, Cinderella x3, Prince Charming x2, Sleeping Beauty x2, Snow White x3, Frog Prince x3, Glass Slipper x2, Poisoned Apple x2, Magic Mirror x3, Enchanted Castle x2; Grave Calling, Wayfinding, Lucky Rummage, Guardian Veil, Gust.
- **Builder calls.** Hiến tế copies: 2 in Rừng sâu (the Wolf, fed by Wolf Cubs and the pig chain), 5 in Cung điện on purpose (the princesses come free through Fairy Godmother and the Prince; Snow White's Dwarfs feed the costs). Prince Charming x2 only: Cinderella and Frog Prince fetch him from the deck. Grave Calling feeds the Prince's revive. No Battle Mage (`CRD-025`).
- **Guard.** `TestShippedDataLoads` loads all thirteen shipped decks at 30 cards.

## `CRD-021`

**Dark Knight is weaker: 7/4, −1/−1 on attack, 3 HP for the extra attack.** Raised 2026-12-01 by the owner ("cân bằng lại dark knight: khá mạnh"), closed 2026-12-04.

- **Why:** the 2026-12-01 bo3 (`runs/20261201-234556`, game 3): the Knight deck won on turn 7 with 0 damage taken; the finish was Dark Knight breaking Coconut Boy (0/4) through −2 DEF, then a second attack for 9 (Elite's aura) on 6 HP. The line comes through Squire's Special Summon from the deck, so the Hiến tế price was not the lever.
- **Owner chose** (2026-12-04): ATK 8 → 7, Khi tấn công −2/−2 → −1/−1, the Mỗi lượt extra attack 2 HP → 3 HP (listed only while HP is above 3). Hiến tế 1 unchanged. With Elite's aura it now hits 8 twice (16 for 3 HP) instead of 9 twice (18 for 2 HP).
- **Not changed:** Knight Commander keeps its own −2/−2 (it no longer reads like Dark Knight's; `TestKnightCommanderData` pins its text); the Knight deck keeps 2 copies; unmeasured in play.
- **Moved:** `basic.yaml` (`dark_knight`), `dark_knight.lua`, the agent prompt (`claude.md.tmpl`: −1/−1, HP above 3, "wastes 3 HP"), `HowToPlay.md` + `HowToPlayDialog`, `mechanics.md`, `lua-api.md`, `card-design.md`, `docs/factions/knight.md`, the agent-text golden (regenerated under this owner decision), and the numbers in `agent/lessons/as-knight.md`'s fast line.
- **Guards:** `TestDarkKnightTexts`, `TestDarkKnightWeakensTarget` (mod `-1/-1`), `TestDarkKnightGate` (HP 3 no, HP 4 yes), `TestDarkKnightExtraAttack` (pays 3).

## `CRD-011`

**Done 2026-12-04: the Cổ Tích faction is complete, 21 of 21 cards with art.** The last card, Enchanted Castle / Lâu Đài Phép (MYT 89, epic environment, "Tường gai hoa hồng: quái Phòng thủ của bạn +2 DEF."), shipped with two environment data keys (spec `docs/superpowers/specs/2026-12-04-enchanted-castle-design.md`). The palace is `CRD-017`; the progress record of Rừng sâu follows.

- **Environment `stance` and `own_only`.** `engine.EnvStats` gained `Stance` (`attack` | `defense`) and `OwnOnly`; `envReaches(env, owner, p, u)` drops a unit in the other stance and, with `own_only`, a unit off the environment owner's field. Both filters apply to the ATK (`spellBonus`) and the DEF (`envDEF`) alike and are read on every use, so a stance change switches the bonus at once. The loader accepts only `attack` / `defense` and refuses either key in a block with no atk or def (even on an environment with effects). Approach: card data, not a Lua aura hook (the API has none) and not Go code for one card.
- **Owner answers 2026-12-04.** Only your own monsters, as the text says; tokens included (Snow White's Dwarfs enter in Phòng thủ and get +2 DEF). No faction, so every own Phòng thủ monster gets it.
- **Text lines.** The UI `envBonusLine` and the faction doc name the filters ("+2 DEF cho quái Phòng thủ của bạn.") for an environment whose rules are an effect; the Castle has no effect, so its `text` is drawn as is.
- **Guards.** `internal/engine/env_filters_test.go` (own Phòng thủ unit +2, own Tấn công unit and the opponent's unit 0, stance change, a token, the ATK side), `internal/cards/env_filters_test.go`, `TestFactionDocEnvironmentDEFLine`, `rulesLines.test.ts`.

**Progress 2026-12-04: Cổ Tích Rừng sâu shipped, 10 of 21 cards (MYT 72-78, the Sói Con token, environments without an aura).** The faction's list is fixed 2026-11-30 in `docs/factions/fairy_tale.md`; this section covers the first of its sections, spec `docs/superpowers/specs/2026-12-04-deep-forest-design.md`. The palace section (Lâu Đài Phép and the rest) remains, so `CRD-011` stays open; `CRD-017` no longer lists these cards as pending.

- **Cards.** Sói Già (MYT 72, On Attack: the attacked monster gets -4 DEF for that battle, floor 0; Tiêu diệt: heal 2), Cô Bé Quàng Khăn Đỏ (73), Người Thợ Săn (74, On Attack: -2 ATK and -2 DEF for that battle), Bà Ngoại (75), Heo Nhà Rơm (76), Heo Nhà Gỗ (77), Khu Rừng Tối (78, epic environment). Token `wolf_cub_token` (Sói Con, 2/1). Scripts under `data/cards/effects/`.
- **Owner answers 2026-12-04.** (1) Khu Rừng Tối is activated (Mỗi lượt, once per turn by the player), with no aura. (2) Every Triệu hồi ĐB here (Thợ Săn, Heo Gỗ, Heo Gạch) and the Sói Con token: the player picks the stance. (3) Sói Già's Tiêu diệt (heal 2) uses the existing rule: only when it destroys the defender and survives. (4) No limit on Khu Rừng Tối in `limits.yaml`.
- **An environment may have no aura.** The loader already accepted an environment with effects and no `environment:` block; it now also accepts an empty one (`environment: {}`, a bare key, `~`). A block holding only `faction` or `sacrifice_weight` still fails, and no aura plus no effects still fails. Readers are zero-safe: the engine takes a value `EnvStats`, `/api/cards` sends a zeroed environment, the faction doc skips the bonus line for 0/0, the UI `envBonusLine` returns nothing for 0/0. Guards: `TestEnvironmentWithoutAuraLoads`, `TestEnvironmentWithoutAuraOrEffectsFails` (`internal/cards/env_no_aura_test.go`).
- **Private steps.** Cô Bé and the pigs, destroyed, open a one-step `private` decision (`choose:hand` / `choose:deck` for Cô Bé, `choose:card:<id>` for a pig, `choose:skip`), then the usual slot and stance decision. The step returns no options when no slot is free (like `nine_gifts`); otherwise it always opens, so opening it reveals nothing about hand or deck.
- **Dark Forest text uses a comma form** ("Mỗi lượt, đặt 1 token ..."): the loader rejects a text that starts with a keyword label.
- **The token has a fullart printing too**, following token precedent.
- **Pins moved.** Pool 137 -> 144, faction map, Big Bad Wolf in the sacrifice test, the agent-text golden (regenerated with the owner's approval for this card set; it only adds the cards, the token has no agent text), `make faction-docs`. The agent prompt gained one bullet and `TestPromptDeepForest`.
- **Mutation check.** Changing the wolf to -1 DEF fails 3 wolf tests. The MCP no-leak test checks the quoted id `"huntsman"`, not the name, since Cô Bé's public text names The Huntsman.

## `AGT-021`

**The banter chat knows whose card is whose and comments on the event that triggered it, in its turn.** Raised 2026-12-04 by the owner ("phần chat claude bị lệch thông tin nghiêm trọng so với nhịp độ trận đấu") after `runs/20261204-001638`, closed the same day.

- **What was wrong** (read in `internal/chat`, one match): the prompt calls the model "bạn (Claude)" while every event line reads "Claude …" in the third person, and it held no board, so the model guessed owners from card names ("bạn vẫn còn Tang Sanzang" to the player, whose card it was not). The event trigger was generic ("quái của Claude bị phá"), so the model picked any destroy among the last 20 lines; the reply landed seconds later, after the agent played on, stamped with the new turn.
- **What shipped.**
  - `BuildPrompt` states once that "Claude" is the model and "người chơi" its opponent, and adds a **Sân hiện tại** block from `View(human)`: each side's monsters (effective ATK/DEF, stance, a foreign unit's owner), environment and face-up Phép/Bẫy by name, face-down cards only counted (`sideLine`). Public facts only; the agent's hand and face-down cards never appear.
  - `notableEvent` names the destroyed monster, its owner in the model's own person (`ownerOf`: "bạn (Claude)" / "người chơi"; a foreign unit counts for its owner) and the turn ("quái Ogre của bạn (Claude) bị phá ở lượt 7"); a big hit names the turn too. A spell's own destroy (an equip leaving) no longer counts as a monster destroyed.
  - `Trigger.Turn`: `run` drops an event comment whose reply arrives after the engine turn moved on (logged); a reply to the player still shows.
- **Not done:** the event lines stay in the third person ("Claude …"), explained by the new header line rather than rewritten (every `describeEvent` pin would move); unmeasured in play.
- **Guards:** `TestChatPromptBoardByOwner`, `TestNotableEventNamesCardOwnerTurn`, `TestChatDropsLateEventComment` (`internal/chat/chat_test.go`); `TestChatPromptHasNoAgentHand` still holds.

## `CRD-022`

**Each wedding gift has an effect of its own, so none is a dead card without Sơn Tinh / Thủy Tinh (Lua API v57).** Raised 2026-12-01 by the owner ("voi, gà, ngựa bổ sung thêm 1 hiệu ứng độc nhất mỗi lá, hiện tại 3 lá trùng nhau và khá vô dụng"), designed through the `card-design` skill and closed 2026-12-03.

- **Owner answers 2026-12-03** (one proposal round): Nine-Tusk Elephant / Voi Chín Ngà: the equipped monster is never recalled by the Mực nước (the elephant stands in Thủy Tinh's flood); Nine-Spur Rooster / Gà Chín Cựa: the equipped monster cannot be destroyed by effects, and its owner draws 1 each time it destroys a monster in battle; Nine-Mane Horse / Ngựa Chín Hồng Mao: when attached, the monster may attack 1 more time this turn. Each keeps +2 ATK / +2 DEF to a Phe Lạc Hồng monster and the Mị Nương clause. ⚠️ The Rooster's immunity repeats Arcane Ward's; the owner picked that option knowing the register (its Tiêu diệt draw is the part no other card has).
- **Engine.** Equip data `water_immune` (`EquipStats.WaterImmune`; `effectiveWaterImmune` replaces the card-only check in `waterRecalls`; view `water_immune_granted`). An equip may list `kill`: `equipKills` raises it for the equip's owner after the killer's own Tiêu diệt, resolving only while the killer and the equip are both still in place; `ctx.equipped()` answers in that `on_kill`. `GrantExtraAttack` in `on_attached` (trigger `equip_attached`) goes to the equipped unit. Loader: an equip lists `equip_attached`, `equip_destroyed` and `kill`, each at most once; `water_immune` is a grant on its own; an opponent equip refuses it.
- **Scripts.** `nine_gifts.lua` stays the Elephant's; `nine_spur_rooster.lua` and `nine_mane_horse.lua` carry the same Mị Nương step beside their own hook (a script may define only the hooks of its card's triggers, so the three could no longer share one file).
- **A gap fixed on the way.** An equip whose rules are an effect drew only its faction limit and its effect body, so the gifts' +2 ATK / +2 DEF never showed on the card face. `equipGrantLine` (`ui/src/utils/rulesLines.ts`) now prints "Quái được gắn: +2 ATK / +2 DEF; …" from `equip`.
- **Mị Nương in `lac_hong_water`:** re-checked as the item asked; she stays at 2 copies (one per field, still only through a gift on a groom), unmeasured in play.
- **Agent.** The **Wedding gifts** prompt bullet names each gift's own effect; `agent_text.golden.json` regenerated (the three gifts' texts only).
- **Guards:** `internal/engine/wedding_gift_grants_test.go`, `internal/cards/gift_grants_test.go` (+ the message pins in `equip_attached_test.go`, `equip_trigger_test.go`, `spell_test.go`), `TestWeddingCardsData`, `TestNineManeHorseGrantsExtraAttack`, `TestNineSpurRoosterDrawsOnKill` (`internal/effects`), `TestPromptEquipAttach` (`internal/agent`), the vitest `equipGrantLine` cases.

## `CRD-026`

**Three shipped Tây Du decks, one per play style, with faction-less BAS cards as mercenaries.** Raised 2026-12-03 out of `CRD-013`, closed the same day on the owner's request ("cho bas bổ sung nếu cần, chia deck theo lối chơi"), each 30 cards, at most 3 copies, the limit list kept.

- **Thầy trò thỉnh kinh** (`tay_du_pilgrims`): Tang Sanzang x3, Sun Wukong x2, Zhu Bajie, Sha Wujing x3, White Dragon Horse x3, Heavenly Soldier x3, Golden Headband x2, Ruyi Jingu Bang x2, Peach of Immortality x2, Flowing Sand River x2, 72 Transformations x2, Eighty-One Tribulations, Flower-Fruit Mountain; Wayfinding, Guardian Veil, Lucky Rummage.
- **Thiên Đình** (`tay_du_heaven`): Jade Emperor x2, Erlang Shen x2, Nezha x3, Guanyin, Taishang Laojun x2, Heavenly Soldier x3, Alchemy Furnace, Heavenly Palace x2, Five Elements Mountain x3, Fiery Golden Eyes x2, Heaven's Net x2; Slime x2, Wayfinding, Sealing Rune, Guardian Veil, Warding Charm, Gust.
- **Yêu quái động** (`tay_du_demons`): Bull Demon King x2, Princess Iron Fan x3, Red Boy x3, White Bone Demon x3, Minor Demon x3, Golden & Silver Horn Kings, Purple-Gold Gourd x2, Flaming Mountains x2, Spider Web x3, Eighty-One Tribulations; Shadow Assassin x2, Iron Sword, Blood Resurrection, Lucky Rummage, Gust, Wayfinding.
- **Builder calls.** Hiến tế copies kept at 3 in the pilgrims and the demons decks (the `CRD-023` lesson from the Lạc Hồng bo3); Thiên Đình keeps 5 on purpose (its style is costly monsters) and feeds them with tokens (Heavenly Palace's guards, Erlang Shen's hound, Slime) and cheap bodies. No Battle Mage (`CRD-025` is reviewing its ping). Golden Headband only in the pilgrims deck, the one with Tang Sanzang for its lock. Every card of the faction is in at least one deck. Unmeasured in play.
- **Guard.** `TestShippedDataLoads` loads all eleven shipped decks at 30 cards.

## `CRD-013`

**The MYT faction Tây Du is complete: all 32 approved cards shipped, each with art on every printing.** Raised 2026-11-29 out of `CRD-006`, the list and every effect approved by the owner 2026-11-30 (traps reworked the same day), closed 2026-12-03.

- **What shipped, by item.** `CRD-016` (the first wave, 19 cards, MYT 11-29), `EFX-056` (Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi Jingu Bang), `EFX-060` / `EFX-073` (Princess Iron Fan, Purple-Gold Gourd), `EFX-071` (Flaming Mountains), `EFX-062` / `EFX-058` (Alchemy Furnace, Taishang Laojun's search), `EFX-058` (Golden & Silver Horn Kings), `EFX-070` (Spider Web; 72 Transformations whole), `EFX-063` (Fiery Golden Eyes), `EFX-068` (Golden Headband, MYT 70), `EFX-069` (Eighty-One Tribulations, MYT 71).
- **Checked at close (2026-12-03):** the generated block of `docs/factions/tay_du.md` lists 32 Tây Du cards (6 common, 13 rare, 10 epic, 3 legendary; 17 monsters, 9 spells, 6 traps); every printing of every Tây Du card in `data/cards/myt.yaml` names an image present in `data/cards/images/`, and every card has `data/cards/art/<id>.md`; no card shipped with part of its effect.
- **A wrong count, corrected in place.** The approved list's count line read "16 monsters, 16 spells and traps (7 traps, 3 environments)" from 2026-11-30 (`b7c361c`); the approved table in that same commit held 17 monsters and 6 traps, as shipped. The table was right, the sentence was not.
- **The list** stays in `docs/factions/tay_du.md` (generated rows, the counts and the owner's approval); its "planned" tables were removed once empty, as for Lạc Hồng (`CRD-010`).
- **Decks.** None shipped yet; filed as `CRD-026` (Lạc Hồng's came as `CRD-020`).

## `RUL-023`

**Either seat may concede; the match ends at once for the other seat.** Closed 2026-12-03.

- **Owner answers 2026-12-03:** concede is open **any time after the coin toss's order choice** (both seats' turns, any phase, while a decision, chain or the opening redraw / keep is open); the human concedes with a button `Đầu hàng` in the side panel's action row and the key `Q`, through a confirm whose default button is Huỷ; the agent concedes **only when the loss is certain** (lethal on board next turn with no answer, or a deck-out before any possible win).
- **Engine.** `Apply` handles the id `concede` before the `CanAct` check: `Game.CanConcede(p)` (`!over && (phase != setup || opening)`) else `ErrIllegalAction`; then event `concede` {player}, the opening step closed, and `gameOver(other(p), "concede")`. **It is never listed in `LegalActions`** (builder call): the UI menus, `isEnvActivation`'s "only legal action", the agent timeout's "first `discard:*` / `order:*`" and every test that compares a legal list stay as they were. `PlayerView.can_concede` tells each seat.
- **Agent.** `withCards` (MCP) appends `engine.ConcedeAction()` to the agent's `legal` while that list is non-empty and `can_concede` is set (owner decision 2026-11-29: "the action is in its legal"); `play` accepts it (the card guard ignores it). The prompt bullet **Conceding (RUL-023)** and the `play` description say when. The review prompt already names the reason ("you lost (concede)").
- **Human.** `ws.go` passes any id to `Match.Play`, so the confirm sends `concede` as a play; `ConfirmDialog` is reused; `confirmOpen` covers it so no duel key acts while it is open. `Q` is inert while a decision, the opening dialog, the graveyard or the settings are open (the duel keys are off there); the button stays reachable from the panel outside those modals.
- **Log.** UI "<ai> đầu hàng" and "Hết ván: đầu hàng" (`game_over` details now read "hết HP" / "hết bài" / "đầu hàng"); the banter chat reads "<ai> đầu hàng".
- **Guards:** `internal/engine/concede_test.go` (own turn, opponent's turn, not in `LegalActions`, with a decision open, refused before the order choice, during the opening step), `internal/mcpserver/concede_test.go`, `TestPromptConcede`, `TestDescribeConcedeEvent`, the vitest `describeEvent` cases, stories `Pages/DuelPage` `ConcedeConfirm` / `ConcedeUnavailable`; `TestDecisionInToolResults` and `TestWaitReturnsYourTurnDuringDiscard` now expect `concede` at the end of the agent's legal.

## `EFX-068`

**An equip can go on an opponent's monster, with a negative ATK floored at 0 and a lock while a named card stands on its caster's field; Golden Headband / Vòng Kim Cô ships (MYT 70).** Closed 2026-12-03.

- **Owner answers 2026-12-03:** ship the card with the engine; art drawn the same day (`golden_headband.webp` on `normal` + `foil` + `fullart`, record in `data/cards/art/golden_headband.md`); a lowered ATK shows as a red "−N" pill (token `stat.malus`), the detail "ATK 2 (4−2)"; the lock reuses the "Bị trói" pill; a unit wearing an opponent's equip counts as **equipped** (Golden Bamboo gives it +3, not +5; `own_field()` / `opp_field()` `equipped`).
- **Card data.** Equip YAML `target: opponent` (only value) turns on `EquipStats.Opponent`; then `atk` is -9..-1 and `lock_attack_while: {name | contains | faction}` (Hiện diện's parser, `EquipStats.LockAttackWhile`) may be set, at least one of them; `faction` still limits the targets; `def`, `undying`, `taunt`, `flying`, `immune_effect_destroy`, `bonus` and any `effects` are load errors; `lock_attack_while` without `target: opponent` is a load error and a negative `atk` without it stays out of range.
- **Engine.** `SpellSlot.EquipOpp` (view `equip_opp`): the equip stays in its caster's zone, `EquipTo` names the **opponent's** slot. `attachedEquips(p, slot)` is now the one reader of "equips on this unit" (own zones without `EquipOpp`, then the other side's with it, each in zone order; Pending skipped): `spellBonus`, `effectiveUndying`, `effectiveTaunt`, `equipDEF`, `effectiveFlying`, `effectImmune`, `equipped` and `leaveField` go through it. `leaveField` detaches both sides' equips before any hook and sends each to **its owner's** graveyard (`onEquip` now gets the owner). `fieldCastActions` lists `cast:<h>:<slot>` over the opponent's units; `castField` resolves onto `fields[other(p)]` (`no_target` when that unit left), emits `cast` with `foreign: true`, and fires no `equip_attached` (an opponent equip carries no effect). `effectiveATK` is clamped to 0..`MaxATK` (owner decision 2026-11-30: no ATK reads below 0); the view's `atk_aura` is clamped the same way so `card.atk + atk_bonus + atk_aura` stays the battle ATK. `equipLock(p, slot)` returns the first `LockAttackWhile` whose equip owner has a matching monster on their own field, read live: `attackActions` skips the unit, views carry `attack_locked` and `attack_lock_while`, Lua `attack_locked` includes it.
- **UI.** `equipsOn` / `equippedUnit` / `attackLockNote` (`ui/src/utils/equips.ts`): `FieldRow` takes `otherSpells`, `SpellRow` takes `otherUnits`, the detail notes read "Trang bị cho Ô n bên kia" and "<lá> (của bên kia)"; the equip target step walks the opponent's row (`cursor.ts` mode `row`, `pointer.ts`); `StatValue` / `cardLabel` show a negative bonus ("trừ 2 ATK"); the log line adds "của đối phương". Rules text in `docs/HowToPlay.md` + `HowToPlayDialog`.
- **Agent.** The prompt bullet **Equip on an opponent's monster** and the `play` description; ATK reads "0 to 99"; golden `agent_text.golden.json` regenerated (+6 lines, the card only).
- **Pins moved:** `TestShippedDataLoads` 136, `TestFactionLoaded`, `TestPromptTayDu` (34 names), `make faction-docs`.
- **Guards:** `internal/engine/opp_equip_test.go` (`TestOppEquipCastListsOpponentUnitsOnly`, `TestOppEquipCastAttachesToOpponentUnit`, `TestOppEquipATKFloorsAtZero`, `TestOppEquipStacksWithOwnEquip`, `TestOppEquipLockWhileNamedCardOnCasterField`, `TestOppEquipLeavesToCasterGraveyard`), `internal/cards/opp_equip_test.go`, `TestGoldenHeadbandInGame` (`internal/effects`), `TestPromptOpponentEquip` (`internal/agent`), vitest `equips.test.ts`, the `cursor` opponent-equip case, the `describeEvent` case, story `Board/FieldRow` `OpponentEquip`.
- **Not done:** no test runs a negated or `no_target` opponent equip through a chain (the shared `castField` path covers it).

## `EFX-057`

**A token can hatch: card data `hatch`, an egg counter at its owner's turn start, then placements of the child token. Au Co ships with it.** Raised 2026-11-29 out of `CRD-010` (Bọc Trăm Trứng), built and closed 2026-12-01 with `EFX-067` (spec `docs/superpowers/specs/2026-12-01-hatch-deflect-design.md`, plan `docs/superpowers/plans/2026-12-01-hatch-deflect.md`).

- **What shipped.** Token YAML `hatch: { at, into, count }` resolved at load (`engine.Hatch`), copied onto every placed token; the `egg` counter ("Trứng", unit kind, max 2); `hatchUnits` at the owner's turn start (before the Đầu lượt links): +1 egg, at `At` the token leaves (`hatch` event) and `Count` child placements are queued. Au Co (MYT 68) places the sac; the Hundred-Egg Sac token carries `hatch: { at: 2, into: lac_viet_child_token, count: 2 }`.
- **Owner decisions 2026-12-01.** The owner places each child (slot and stance); Au Co and Cuoi ship with art.
- **Builder calls.** A data rule, not token scripts (owner rule: same rule with another number = data); the hatch is not a chain link, so Sealing Rune cannot negate it. Au Co's search lists at most 15 distinct Lạc Hồng spells and traps.
- **Guards.** `internal/engine/hatch_deflect_test.go` (`TestHatch*`), `internal/cards/hatch_deflect_test.go` (`TestTokenHatch*`), `TestAuCo*`, `TestCountersRoute`, `TestPromptHatchDeflect`.

## `EFX-067`

**A monster can deflect an attack once per turn: card data `deflect`, a public slot-or-skip decision. Cuoi ships with it.** Raised 2026-11-29 out of `CRD-010` (Chú Cuội), built and closed 2026-12-01 with `EFX-057` (same spec).

- **What shipped.** `Card.Deflect`, `Unit.DeflectTurn`, `openDeflect` / `answerDeflect` in `resumeAttack` (the non-trap attack path now builds a `pendingAttack` and goes through `resumeAttack`), window `deflect`; `/api/cards` `deflect`; UI title and chip; prompt; HowToPlay. Cuoi (MYT 69, 4/2, Thu hồi).
- **Owner decisions 2026-12-01.** Optional (Bỏ qua allowed, and it still uses the turn); the trap window comes first.
- **Builder calls.** Not on a direct attack; tokens are valid new targets; Khiêu khích ignored as for a trap redirect; once per attack (a deflected attack never asks again).
- **Guards.** `TestDeflect*` (`internal/engine/hatch_deflect_test.go`), `TestDeflectParsed`, `TestCuoiData`, `TestAPICardsRulesFields`, story `Duel/DecisionDialog` `DeflectWindow`.

## `EFX-063`

**A face-down card can be exposed to the opponent, and still fires: Lua API v55, My Chau and Fiery Golden Eyes.** Raised 2026-11-29 out of `CRD-010` (Mị Châu), built and closed 2026-12-01 (spec `docs/superpowers/specs/2026-12-01-exposed-sets-design.md`, plan `docs/superpowers/plans/2026-12-01-exposed-sets.md`).

- **What shipped.** `Card.ExposesSets` (monster card data `exposes_sets`), `SpellSlot.Shown` / `ExposeLogged`, the view flag `exposed`, `Game.setVisible` read by `Game.side`, `SpellCards` and (through `exposed`) `MaskHidden`; the public `expose` event logged at the end of `Apply`; the `opp_summon` result `{ reveal_sets = true }` (`SummonTrapRevealSets`). My Chau (MYT 66) and Fiery Golden Eyes (MYT 67) with art. UI "Lộ" pill and log line; prompt; HowToPlay.
- **Owner decisions 2026-12-01.** Revealed cards stay face down and still fire; Mị Châu exposes only while she is on the field (cards set later included, hidden again when she leaves); both cards ship with art.
- **Builder calls.** The exposure follows the controller's side (a stolen Mị Châu exposes the thief's cards). `ViewEvents` stays stateless and keeps blanking the `set` event; the reveal is logged by `expose` instead (also for a card set while exposed). No event when a card hides again. `reveal_sets` must stand alone. Divine Crossbow's +2 for My Chau was already in its script.
- **Guards.** `internal/engine/expose_test.go`, `internal/effects/reveal_sets_test.go`, `internal/effects/expose_cards_test.go`, `TestExposesSetsParsed`, `TestExposedFaceDownIsPublic`, `TestPromptExposedSets`, the vitest `expose` case, story `Board/SpellZone` `FaceDownExposed`.

## `EFX-061`

**An equip can grant DEF and Bay and trigger when it attaches; a monster can be summoned only by a tagged card and be one per field (Lua API v54); the five wedding-gift cards ship.** Closed 2026-12-01; spec `docs/superpowers/specs/2026-12-01-equip-attach-design.md`, plan `docs/superpowers/plans/2026-12-01-equip-attach.md`.

- **Owner answers 2026-12-01:** scope = the engine plus all five cards (Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao, Ngựa Sắt, Mị Nương); the gift's summon is "có thể" (the player may skip it); the player picks Mị Nương's stance; "Chỉ lên sân bằng sính lễ" blocks every other summon, special summons included; Mị Nương is one per field; Ngựa Sắt has no faction limit; the owner draws the art from the prompts given the same day.
- **Engine.** Equip data `def` (1..`maxEffect`) and `flying: true`: `effectiveDEF` adds every attached equip's DEF (capped at `MaxDEF`; battle, views and the Mực nước recall check read one number), `effectiveFlying` is the printed Bay or a granted one (`attackActions`, `AttackSide.Flying`, the view's `flying_granted`). Trigger `equip_attached` ("Khi gắn", `on_attached`) fires once when the equip's cast resolves onto its monster and is raised as a link; `ctx.equipped()` is `{id, name, faction, slot}` in it and in the choice hooks of the decision it opened, nil elsewhere and once the unit left. Monster `summon_by_tag` and `one_per_field` (`Card.SummonByTag`, `Card.OnePerField`).
- **Rulings.**
  - **Ngựa Sắt keeps the card faction `lac_hong`** (the faction list and the planned-card list put it under Lạc Hồng) with **no equip limit**: it may be attached to a monster of any faction. The art record said "không phe" and was corrected.
  - **The gift step's public gates run in `choice_options`**, not in `on_attached`: `own_field()` is not allowed there, so `on_attached` checks only `ctx.equipped().id` (Sơn Tinh / Thủy Tinh) and offers; Mị Nương already on the field or no free slot returns an empty list, which drops the offer silently and shows nothing to either seat. The step is private and always opens otherwise (hand / deck only while that zone holds her, plus skip), so it reveals nothing about hand or deck.
  - **Trap summons refuse one-per-field copies** as they refuse `summon_by_tag` cards (`trapSummonable` refuses any `summon_by_tag` card; Mị Nương is already blocked that way). `one_per_field` is also rechecked when a placement lands, since a copy could arrive while its slot step is open.
  - **The flag lines are Vietnamese-only**, like `attack_needs`: "Mỗi sân 1 lá" and the Lễ vật tag line are drawn by `flagLines` (the UI maps a tag id to its label, never a raw id).
  - **`on_attached` has `on_equip_destroyed`'s powers** (`offer`, `draw`, `summon_token`, `heal`, `damage`, short-form `summon_card`); `add_atk` and the like raise naming `on_attached`.
- **Cards.** Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse (MYT 61-63, epic, `offering` tag, +2 ATK / +2 DEF to a Lạc Hồng monster; Khi gắn on Sơn Tinh / Thủy Tinh: Special Summon Mị Nương from hand or deck), Iron Horse (64, rare, +2 ATK and Bay), Mi Nuong (65, epic 2/2, Trên sân: Sơn Tinh / Thủy Tinh +3 ATK and Bất tử (1)).
- **One per field and foreign units (rebase onto `RUL-021`, 2026-12-01).** A `one_per_field` normal summon reads the field the card would land on (`summonField`): the opponent's for a `summon_to: opponent` card, the summoner's own otherwise; a foreign unit on a field counts as a unit there. No shipped card combines the two. `summon_by_tag` is unaffected (a card with it is never normal summoned).
- **Guards:** `internal/engine/{equip_grants,equip_attached,summon_by_tag}_test.go`, `internal/effects/{v54_api,wedding_gifts}_test.go`, `internal/cards/{equip_grants,equip_attached}_test.go`, `internal/mcpserver/wedding_gifts_test.go`, `TestAPICardsEquipDEFAndFlying` (`internal/server`), `TestPromptEquipAttach` (`internal/agent`), the vitest `effectiveFlying` and `rulesLines` cases, story `Duel/DuelTable` `EquipGrantsFlying`.
- **`TestAgentTextUnchanged` fails until the owner approves** the new agent-facing text (the keyword `equip_attached`, the five cards, the prompt bullets); the golden is not regenerated by an agent.

## `EFX-066`

**Hung Temple / Đền Hùng: environments may give DEF, and a graveyard monster can be shuffled back into the deck (Lua API v53, closed 2026-12-01).**

- **Owner decisions 2026-12-01:** the **player chooses** which Phe Lạc Hồng monster of their own graveyard is shuffled in: one **public** step (the graveyard is public), one option per distinct id (label = name, `card` set), **no skip**, as Dragon Tomb. No Lạc Hồng monster in the graveyard means the card **cannot activate** (`can_activate` false), so it never activates only to heal.
- **Rulings (controller).**
  - **Environment DEF.** Environment YAML gains `def` (1-9) beside `atk`: `environment: {atk?, def?, faction?}`, and a block needs at least one of `atk` / `def` (a load error otherwise; an environment with effects may still leave the block out). It follows the ATK precedent exactly: every environment on **both** sides adds it to every matching unit on either field (`envReaches`, shared with `spellBonus`), every unit including tokens when it has no faction, and a token never matches a faction. The engine reads it live inside `defAura` (`envDEF`), so `effectiveDEF`, battle, the view's `def_aura` (capped under `MaxDEF`, so view and battle agree) and the Mực nước recall check all see it; it goes the moment the environment is replaced or destroyed.
  - **Grave to deck.** `ctx.grave_to_deck(id)` (`EffectAPI.GraveToDeck`): the oldest own graveyard **monster** with that id (never a spell, trap, token or created card) leaves the graveyard with `dropGraveMark` (a `Dưới mộ` mark on a later index stays on its card), goes into the owner's deck, the deck is shuffled with `g.rng` (a seed replays), then the public `grave_to_deck` {player, card} and `shuffle` are emitted. Allowed only in `on_choice` with `ctx.trigger == "per_turn"` (sandbox and engine both check); a missing card, wrong kind or bad argument is a script error and moves nothing (`ErrBadDeckMove`); after game over it does nothing.
  - **Script.** `can_activate` is `#ctx.grave_cards{ faction = "lac_hong" } > 0` (`grave_cards` answers in every hook and needs no source unit); `on_activate` offers the public step `card`; `choice_options` lists the distinct ids, oldest first, at most 16; `on_choice` is `grave_to_deck(id)` then `heal(2)` (partial at the cap, nothing at full HP; the heal fires Khi hồi máu triggers as usual). The activation is a chain link like every environment activation, so a negated one keeps its mark. Option ids are the card ids, as Dragon Tomb (every id fits the 32-char option cap, `TestCardIDsFitOptionIDCap`).
- **Names (builder call, for the owner to confirm).** The approved list names the card "Hung Temple, Root of the Viet Land / Đền Hùng – Cội Nguồn Đất Việt". The English name is 34 characters, over the loader's 30-character name cap, and the Vietnamese one fails the name rule (every word capitalised; "–" is a word). It ships as **Hung Temple / Đền Hùng**, the register's short form; the rules text is the approved one verbatim.
- **Card.** `den_hung`, MYT 60, epic environment, Phe Lạc Hồng, `environment: {def: 1, faction: lac_hong}`, printings `normal` + `foil` with `den_hung.webp` (art added 2026-12-01, record in `data/cards/art/den_hung.md`).
- **UI.** Log line "<ai> xáo <lá> từ mộ vào deck"; the card flies face up from the graveyard pile to the deck pile (`boardEffects` kind `graveToDeck`, drawn as the Thu hồi flight), then the deck shuffle; `envBonusLine` prints "+N DEF" (and "+N ATK, +N DEF") for an environment whose rules are an effect; the field detail's DEF already reads `def_aura`. HowToPlay (both) mentions environment DEF and Hung Temple.
- **Agent.** The prompt's **Environment DEF bonus** bullet; the card's agent text is in `internal/cards/testdata/agent_text.golden.json` (regenerated with `UPDATE_GOLDEN=1`: the owner approved the card).
- **Guards:** `internal/engine/den_hung_test.go`, `internal/effects/v53_api_test.go`, `internal/effects/den_hung_test.go`, `internal/cards/env_def_test.go`, `TestFactionDocEnvironmentDEFLine`, `TestDenHungInAgentView` (`internal/mcpserver`), `TestPromptHungTemple` (`internal/agent`), `TestDescribeGraveToDeck` (`internal/chat`), the vitest `grave_to_deck` and DEF bonus cases.

## `EFX-058`

**The deck search takes filters, any card kind and monster triggers (Lua API v51), and cards carry tags.** Closed 2026-12-01; spec `docs/superpowers/specs/2026-12-01-deck-search-design.md`, plan `docs/superpowers/plans/2026-12-01-deck-search.md`.

- **Owner answers 2026-12-01:** scope (a), the whole widening (filters, spell/trap kinds, monster triggers, tags); the **player chooses** take or skip (no forced take); Hung King XVIII is **gated** (`can_activate`: HP above 2 and an Offering card in the deck, so the use is never wasted); **Lễ vật** is Hung King's Offering, Bánh Chưng (Square Rice Cake) and the Nine-* equips once they ship (`EFX-061`).
- **API.** `ctx.deck_cards{ kind?, name | contains | faction | tag }`: `kind` is `monster | environment | spell | trap | card`, at most one of the four filters, anything else a script error; it answers in `can_cast`, `can_activate` and the choice hooks of a private decision, nil elsewhere. `ctx.search(id)` takes any non-token card and runs from `on_choice` of `cast`, `destroyed`, `graveyard`, `summoned` and `per_turn`. Each search is a **private step that always opens** (the card option plus `skip`), so opening it tells the opponent nothing about the deck; the found card becomes public (`search` event), and the deck is reshuffled.
- **Tags (controller rulings).** `engine.Tags` sits beside `engine.Factions` (`offering` = "Lễ vật" / "Offering"), served by `GET /api/tags`; a card's `tags` is in `/api/cards` and every view. `CardDetail` prints a "Nhóm:" line from the table and **never a raw tag id**.
- **Spell and trap targets are checked with `deck_cards{ name = ... }`**, because `has_card` only sees monsters (Cao Lo, the Horn Kings, Taishang Laojun); Kinh Dương Vương, a monster, uses `has_card`.
- **Taishang Laojun now prompts on every Normal Summon:** its summon search is a private step that always opens, so each Triệu hồi thường of it asks the owner once.
- **Cards.** Kinh Duong Vuong (MYT 55, Bị phá: Lac Long Quan), Cao Lo (56, Khi được Triệu hồi thường: Nỏ Thần), Golden & Silver Horn Kings (57, Khi được Triệu hồi thường: Bình Hồ Lô; Purple-Gold Gourd's draw clause now matches), Hung King XVIII (58, Mỗi lượt, pay 2 HP: an Offering card). Âu Cơ still waits on `EFX-057` only.
- **Guards:** `internal/engine/deck_search_test.go`, `internal/effects/v51_api_test.go`, `internal/effects/deck_search_cards_test.go`, `internal/mcpserver/deck_search_test.go`, `internal/server/tags_test.go`, `TestPromptDeckSearchMonsters` (`internal/agent`), the vitest `tag` cases, story `Panel/CardDetail` tag cases.
- **`TestAgentTextUnchanged` fails until the owner approves** the new agent-facing text (four cards, Taishang's second effect, the prompt bullet); the golden is not regenerated by an agent.
## `RUL-021`

**Ownership vs control: Trọng Thủy is summoned onto the opponent's field, steals a hand card at his owner's turn start, and draws his owner a card when he leaves (closed 2026-12-01).**

- **Owner decisions 2026-12-01.** (1) A unit may be controlled by one player (it sits on their field) and owned by the other. Whenever it leaves the field by **any** path the card goes to its **owner's** zone: graveyard, hand (random position), or deck (shuffled). Collection and decks are never changed; tokens are unaffected. (2) The stolen card is **public to both players**: one event names the card for both seats, the agent's view and the UI log show it. (3) "Rời sân: bạn rút 1 lá" fires on every way of leaving (destroyed in battle or by effect, sacrificed as a cost or by an effect, recalled to hand or deck, taken as Khắc nhập material, any other leave); the **owner** draws 1 through the normal draw path (an empty deck draws nothing and never loses); a Bất tử save is not a leave. (4) The card ships with engine, agent prompt and UI.
- **Card.** `trong_thuy` (MYT 59, Trọng Thủy, epic monster 4/3, Phe Lạc Hồng, printings `normal` + `foil`, `trong_thuy.webp`). Text: "Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển. Đầu lượt của bạn: lấy ngẫu nhiên 1 lá trên tay đối thủ về tay bạn. Rời sân: bạn rút 1 lá." **Cost: none beyond the normal summon.** The rules do not force a sacrifice (Sơn Tinh, the other MYT epic with no `cost`, has none either, and no test ties rarity to cost), and a Hiến tế would be paid from the summoner's own field for a card that helps the opponent's board; `summon_to` is a load error together with a Hiến tế / Hiện diện cost, an `hp` cost stays allowed.
- **Rulings (the controller's).** *Summon:* the only legal summon is a normal summon (it uses the owner's one normal summon) into an **empty slot of the opponent's field** (same action id `summon:<h>:<slot>:<stance>`, the slot read on the opponent's row); a full opponent field means no legal summon; it is never effect-summoned (the loader sets `no_special_summon`), never lands on the owner's field. Stance as the normal summon rules give it. *Control:* the controller treats it as their own monster in every rule (attack once summoning sickness allows, stance change, Hiến tế cost, auras and equips of that field, faction counts); the owner's effects see an enemy unit. *Traps:* the owner performed the summon, so the **owner's opponent (the controller)** is the one whose set `opp_summon` traps may answer it; the window targets the unit on the field it stands on (`pendingSummon.field`). *Đầu lượt:* runs at the **owner's** turn start, after the draw, in the existing order (the owner's own field first, then the opponent's); it takes 1 uniformly random card (`g.rng`, so seeds replay) from the controller's hand into the owner's hand at a random position; an empty hand does nothing; there is no hand limit at that point (the End-phase discard handles an overfull hand). *Khắc nhập:* a foreign unit can be neither top nor material (a ruling of mine, so no merged unit has two owners). *Equips and spells* on the field are the controller's and go to the controller's graveyard as ever.
- **Engine.** `Card.SummonTo` (`summon_to`), `Unit.Foreign`, `Event.Foreign` on `summon`, `TriggerLeave`, `EvSteal`, `LeaveEffects`, `EffectAPI.TakeRandomOppHand` (`internal/engine/ownership.go`). `Game.homeOf(p, u)` names the zone owner; `destroy`, `sacrificeToGraveyard`, the summon cost, `returnToHand` and `recall` (`recallForeign`) use it, and `leaveField` raises Rời sân for the owner (`raiseLeave`), so no leave path can be missed. The `steal` event is shown to both seats in full; `ViewEvents` clears only its `hand_idx` for the non-owner, like `return` / `search`. A seed's RNG order changes only in games that use the card.
- **Lua API v52.** Card YAML `summon_to: opponent` (monsters only; load errors listed in `CLAUDE.md`), trigger `leave` with `on_leave(ctx)` (`on_destroyed`'s powers without `offer`), and `ctx.take_random_opp_hand()` (only in `on_turn_start`, returns `{id, name}` or nil). Owner-turn firing for a unit on the opponent's field is engine behaviour driven by ownership, not by the script.
- **UI.** A "Của đối thủ" / "Của bạn" pill on the slot (`CounterPills` `foreign`, token `counter.foreign`), the screen-reader text and the detail note, log lines "<ai> lấy <lá> từ tay <ai> (<nguồn>)" and "<ai> summon <lá> lên sân …"; the leave draw uses the existing `draw` line. The chip reads "Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển". Keyword `leave` ("Rời sân" / On Leave, token `keyword.leave`) with its glossary twin. Rules text in `docs/HowToPlay.md` and `HowToPlayDialog`. Agent prompt: the **Ownership and control** bullet (English only); the banter chat describes `steal` and a foreign `summon`.
- **Golden.** The owner approved the card, so `internal/cards/testdata/agent_text.golden.json` was regenerated (`UPDATE_GOLDEN=1`): the new keyword and the new card entry only.
- **Guards.** `internal/engine/ownership_test.go`, `internal/effects/trong_thuy_test.go`, `internal/cards/summon_to_test.go`, `TestForeignUnitInAgentView` (`internal/mcpserver`), `TestPromptOwnership` (`internal/agent`), `TestDescribeStealAndForeignSummon` (`internal/chat`), the vitest `steal` / foreign `summon` / `summon_to` cases, stories `Board/FieldRow` `ForeignUnit`, `ForeignUnitOnOpponentRow`.

## `RUL-022`

**Khắc nhập: two own monsters share one slot, the second as material under the first; Cây Tre Trăm Đốt ships with it (closed 2026-12-01).**

- **Owner decisions 2026-12-01.** (1) **The second card is material (nguyên liệu).** The first monster keeps its card, effects, keywords, stance, counters, bonuses, Bất tử, equips and attack state. The second card lies under it: it adds its **printed** ATK and DEF to the unit; its effects and keywords are **off** while it is material. (2) **Both leave together.** Destroyed (battle, effect, Tự huỷ): both go to the graveyard, the top runs its Bị phá, each card runs its own Xuống mộ (top first, then material), and the material is an ordinary card once in the graveyard. Thu hồi (hand or deck): both go back (to the deck, both shuffled in). Hiến tế: counts as **one** monster (the top's weight), both go to the graveyard, each with its Xuống mộ. A token as material vanishes, and so does a created card (`Card.Created`), as one does on its own.
- **Rulings.** *Max one material:* a merged unit can be neither the top nor the material of another merge (at most 2 cards per slot). *Tokens* may be top or material, with no restriction. *Material entering:* the second unit leaves its slot **without** a destroy: its equips detach to the graveyard as on any leave (`leaveField`), its counters, bonuses, mods and locks are lost, no Bị phá or Xuống mộ fires (it is not going to the graveyard) and its slot empties; event `merge` {player, card = the top, slot = the top's slot, target = the material card, target_slot = the slot it left}, public. *Stats:* effective ATK = the top's own effective ATK + the material's printed ATK (capped at 99); DEF likewise (+ printed DEF, capped at `MaxDEF`). Water immunity, Khiêu khích, Bay and the like come only from the top (the material's card is never read for them).
- **Engine.** `Unit.Material *Card` (`material` in the views, public; `StripPrinting` strips its printing). The material's printed stats are folded into the two places battle and every view already read: `atkAura` (+ `materialATK`) and `defAura` (+ `materialDEF`), so battle, views and the Mực nước recall check agree; the view's `atk_aura` / `def_aura` carry the material's part, and the "fits under 99" clamp still holds. `internal/engine/merge.go`: `effectAPI.Merge(top, material)`, `materialToGraveyard`, `materialHome`, `announceMaterialDestroy`. The leave paths each handle the material: `destroy` (a second `destroy` event, `detail` `material`, then top Bị phá, top Xuống mộ, material Xuống mộ; battle, effect destroys and Tự huỷ all end there), `returnToHand` and `recall` (a `return` event per card, one deck shuffle after both entered), `sacrificeUnit` and the summon cost (`sacrificeUnitWithMaterial`, `sacrificeToGraveyard`). A Bất tử save keeps the material. Nothing changes after game over.
- **Lua API v49.** `ctx.merge(top_slot, material_slot)`: own field, 0-based, both occupied, different, neither already merged; allowed only in `on_choice` with `ctx.trigger == "cast"`; a bad argument or any other hook is a script error and nothing moves. `own_field()` / `opp_field()` entries gain `merged` (boolean). The stats are folded in the engine, so a script reads nothing new beyond `merged`.
- **Card.** `hundred_knot_bamboo` (MYT 54, Cây Tre Trăm Đốt, epic instant, Phe Lạc Hồng, printings `normal` + `foil`, `hundred_knot_bamboo.webp`). `can_cast`: at least two own unmerged units. `on_cast`: a public step `top` (the unit that stays), then a public step `material:<top slot>` (another unmerged unit), no skip in either, then `ctx.merge`. Every option carries `label_en` and `card`.
- **UI.** The merged slot shows a second card edge behind the top (`data-material`), a "Khắc nhập" pill (`CounterPills` `merged`, token `counter.merged`), the screen-reader text "Khắc nhập: nguyên liệu <card>", and the detail panel note "Nguyên liệu: <card> (ATK a / DEF d)". Log lines "<who> khắc nhập <material> vào <top>", "Nguyên liệu <card> cùng bị tiêu diệt" (or "biến mất" for a token); the existing destroy / return lines cover the rest. Rules text in `docs/HowToPlay.md` and `HowToPlayDialog`. Agent prompt: a **Merge (material)** bullet, English only; the banter chat describes `merge`.
- **Golden.** The owner approved shipping the card, so `internal/cards/testdata/agent_text.golden.json` was regenerated (`UPDATE_GOLDEN=1`): one new card entry and nothing else.
- **Not done (deliberately).** No in-text keyword for "Khắc nhập" (as with Mực nước: a colour token, glossary twin and pinned keyword lists for a term used once); the text reads as plain words. Art records: the owner's own.
- **Guards.** `internal/engine/merge_test.go`, `internal/effects/v49_api_test.go`, `internal/effects/hundred_knot_bamboo_test.go`, `TestMergedUnitInAgentView` (`internal/mcpserver`), `TestPromptMerge` (`internal/agent`), `TestDescribeMergeEvent` (`internal/chat`), the vitest `merge` and material cases of `describeEvent`, story `Board/FieldRow` `MergedSlot`.

## `RUL-029`

**Small follow-ups of the `RUL-026` / `RUL-027` reviews, settled 2026-12-01; no behaviour changed.**

- `TestDefenseUndyingSavedNoDamage` (`internal/engine/defense_battle_test.go`): a Defense monster with Bất tử beaten in battle is saved (`protect`) and its owner loses no HP.
- The opening seal in `playLocked` (`internal/match/match.go`) now looks for an `opening_choice` among the play's events instead of assuming it is the first one.
- `redrawOpen` (`ui/src/pages/DuelPage.tsx`) reads the legal action's type `opening` instead of the id `keep`.
- `TestOpeningChoiceHiddenUntilBoth` checks the other seat's events (no `redraw`, no detail) instead of searching the JSON for the substring `redraw`; the `playOpening` doc comment and a missing blank line after `CanAct` are fixed.

## `RUL-026`, `RUL-027`, `RUL-028`

**A battle won against a Defense monster deals no HP damage, the opening hand is four cards, and both players may redraw it once at the start (closed 2026-12-01, one PR, spec `docs/superpowers/specs/2026-12-01-opening-hand-design.md`).**

- **`RUL-026`.** `resolveBattle` skips `damage(opp, diff)` only when the target is in Defense; the monster is still destroyed (Bất tử, wards, every effect as before) and an Attack-stance target keeps today's damage. When the DEF is higher the attacker's owner still loses `DEF − ATK` (owner decision). Elf Archer, Cavalier, Erlang Shen and Huntsman (−DEF on attack) now only help kill (`docs/card-design.md`).
- **`RUL-028`.** `DefaultRuleset.StartHand` is 4. Seeded tests that relied on the old deal pin `StartHand: 3` in their own Ruleset.
- **`RUL-027`.** After `order` the game stays in `PhaseSetup` in an opening step. Each undecided player has exactly `redraw` and `keep` (type `opening`) through `Apply`; an answer emits `opening_choice` {player} (no detail). When both have answered the engine resolves them first player first: a redraw returns the whole hand to the deck, shuffles with `g.rng`, draws the same number and emits `redraw`. Then turn 1 starts. `Game.CanAct(p)` replaces `Actor()` for waits and `Apply`; views carry `opening {decided, opponent_decided}`. Timeouts play `keep` (human 45 s, agent only with `-agent-turn-timeout`). `enginetest.Start` plays `keep` for both.
- **Owner answers 2026-12-01.** One PR for the three; `agent/lessons.md` is not edited and the prompt states the new Defense rule and that it overrides older lessons; the redraw is simultaneous; the dialog has two buttons.
- **Controller rulings.** Resolution is first player first whatever the answer order; the choice stays hidden until both have answered and the reasons are revealed after (the agent panel shows the placeholder `[Claude đang chọn đổi bài]` during the step, `entry_patch` / `agent_patch` after); `enginetest.Start` plays `keep` for both.
- **Replay note.** A seed's RNG order changes from the first redraw on; the deal itself differs only in size.
## `RUL-027`

Recorded with `RUL-026` above (opening redraw).

## `RUL-028`

Recorded with `RUL-026` above (the four-card opening hand).

## `RUL-020`

**One water level for the whole table, public, that cards raise and lower and that sends low-DEF monsters home when it rises; Thủy Tinh, Sơn Tinh, Sóng Thần, Văn Lang and Lạc Hầu ship with it (closed 2026-12-01).**

- **Owner decisions 2026-12-01.** (1) **Mực nước** is one integer 0..5 for the whole table, shared by both players, public, starting at 0. (2) **A rising level returns monsters:** every time it actually rises (any source), after the rise, every monster on **both** fields whose **effective DEF** is lower than the new level is Thu hồi'd to its owner's hand (the existing `Game.recall(p, slot, RecallHand)` path: random hand position, a token vanishes, equips detach). Exception: a card with `water_immune: true` (Thủy Tinh). Lowering does nothing else. A rise of 2 checks once, at the final level; a rise at 5 (clamped, no change) does nothing and emits nothing. (3) All five cards ship in the same change; art comes later (a missing image only logs).
- **Owner decision 2026-12-01 (after review): the water recedes.** At the End phase of a turn with no raise call (a clamped raise at 5 counts), after the continuous upkeep, the level drops 1 on its own (`waterRecede`, flag `Game.waterRaised` reset at the turn pass; event `water` detail `recede`, no card); it moves nothing. Why: a level of 4-5 recalls about half the monster pool (DEF < 4: 30 of 64, DEF < 5: 38 of 64 printed monsters, counted 2026-12-01), so the peak must cost repeated raises: one Thủy Tinh alone holds the level (+1 on its owner's turn, -1 on the other). Guards `TestWaterRecedesAtEndWithoutRaise`, `TestWaterHoldsWhenRaisedThisTurn`, `TestClampedRaiseStillHoldsTheTop`, `TestWaterAtZeroDoesNotRecede`, `TestTideAloneHoldsTheLevel`.
- **Rulings.** *Effective DEF* is whatever battle uses for the unit: printed DEF + `def_bonus` + active timed mods + the unit's own Trên sân DEF (`self_def`, Sơn Tinh's water DEF), in either stance (`Game.effectiveDEF` now adds `defAura`, so the rule, the battle table and the view's `def_aura` read one number, capped at `MaxDEF`). *Order:* the units are picked once, at the final level; the current player's side first, then the opponent's, each in slot order; a slot whose unit already left is skipped; the rule stops at game over. Water events never chain on themselves: a recall does not change the level.
- **Engine.** `Game.water`; `raiseWater(n, source, owner)` / `lowerWater(...)` (`internal/engine/water.go`) emit `water` {player = the effect's owner, card = the source, amount = the new level, detail `raise` / `lower`}; a clamped change emits nothing. The rule step is `waterRecalls`, so the `return` events follow the `water` event. `PlayerView.WaterLevel` (`water_level`, `omitempty`: missing = 0 for the UI) in both seats' views and, through `StripPrinting`, in the agent's `get_state`. `engine.Card.WaterImmune` (`water_immune`) rides in every card the views carry (the `/api/cards` list item does not expose it).
- **Lua API v48.** `ctx.water_level()` reads it in every hook (gates included). `ctx.raise_water(n)` / `ctx.lower_water(n)`, `n` an integer 1..5, return the new level (clamped 0..5) and are allowed in **exactly the hooks where `ctx.draw` is allowed**: `on_destroyed`, `on_graveyard`, `on_kill`, `on_summoned`, `on_turn_end`, `on_turn_start` (monsters and environments), `on_activate`, `on_cast`, `on_choice` (every trigger). They raise a script error in `can_activate`, `can_cast`, `choice_options`, `on_field`, `on_attack`, `on_heal`, the trap hooks and `cost`. `on_field` may return `{ self_def = n }` (0..99): DEF for the source unit only, read live like `atk_aura` and shown as `def_aura`. Composition: `self_def` is optional beside `{ self, others }` (both or neither, as before) and beside `grants`; `{ self_def = n }` alone is valid, `{ self = n, self_def = m }` is not; every old shape reads as before.
- **Card data.** Monster key `water_immune: true`; a spell, trap or token carrying it is a load error. It has no chip of its own: Thủy Tinh's effect text says it, as the owner's text does ("Không bị Mực nước Thu hồi").
- **Cards** (MYT 49-53, faction `lac_hong`, printings `normal` + `foil`, image `<id>.webp`; Lạc Hầu has no art yet): `thuy_tinh` (Thủy Tinh, epic 6/3, Hiến tế 1, `water_immune`; Đầu lượt: `raise_water(1)`), `son_tinh` (Sơn Tinh, epic 3/7, Khiêu khích; Mỗi lượt, gate `water_level() > 0`: `lower_water(1)`; Trên sân `self_def = water_level()`; the id is what Rising Mountain checks), `tsunami` (Sóng Thần, epic instant; `can_cast` `water_level() < 5`; `raise_water(2)`, the rule does the Thu hồi), `van_lang` (Văn Lang, epic environment, +1 ATK Phe Lạc Hồng; Mỗi lượt: a public pick `raise` / `lower`, only the legal ones, no skip), `lac_hau` (Lạc Hầu, common 1/2; Khi được Triệu hồi thường: the same pick). Both picks carry `label_en`. Văn Lang's activation needs no gate (the level is never 0 and 5 at once, so one option always exists), and Lạc Hầu's pick is forced like any trigger, with no skip: raising at 2 can send Lạc Hầu itself home (DEF 2 < 3), which is the card's cost.
- **UI.** `WaterLevel` pill "Mực nước N/5" with five pips, in the table's hint row (token group `water.*`); the log line "<Bạn / Claude> nâng Mực nước lên N (<lá>)" / "hạ Mực nước xuống N (<lá>)" (the log is Vietnamese only, as every line); the recalls log as the existing "trở về tay" / "bị Thu hồi và biến mất". No in-text keyword for "Mực nước" (a colour token, glossary twin and pinned keyword lists for a term used twice); the term reads as plain text. Rules text in `docs/HowToPlay.md` and `HowToPlayDialog` (battle bullets). Agent prompt: a **Water Level** bullet, English only. Banter chat describes the `water` event.
- **Golden.** The owner approved shipping the cards, so `internal/cards/testdata/agent_text.golden.json` was regenerated (`UPDATE_GOLDEN=1`): five new card entries and nothing else.
- **Guards.** `internal/engine/water_test.go`, `internal/effects/water_test.go` (API allow list over every hook, argument rules, `self_def` shapes), `internal/effects/water_cards_test.go`, `TestWaterImmuneParsed`, `TestShippedWaterImmune` (`internal/cards`), `TestWaterLevelInAgentView` (`internal/mcpserver`), `TestPromptWaterLevel` (`internal/agent`), `TestDescribeWaterEvents` (`internal/chat`), the vitest `water` cases of `describeEvent`, stories `Board/WaterLevel` and `Duel/DuelTable` `WaterRising`.

## `RUL-019`

**A monster's own Hiến tế cost can make some of its owner's monsters count more than 1 sacrifice, for that card only; Lac Long Quan ships with it (closed 2026-12-01).**

- **Owner decision 2026-12-01: the weight sits on the card** (not a cost that drops, not a second price). Lạc Long Quân reads "Hiến tế 2, Phe Lạc Hồng monsters count 2", so it is Hiến tế 2, or 1 when the sacrificed monster is Phe Lạc Hồng. The card ships in the same change.
- **Data.** Monster YAML `cost: { sacrifice: N, sacrifice_weight: { name | contains | faction: <...>, weight: W } }`. The match is parsed by `parsePresence` (the rules of `presence` / `sacrifice_match`), `weight` is 2-`engine.MaxSacrificeWeight` (3). Load errors, naming the file and the card: without `sacrifice` >= 2, together with `sacrifice_match` or `sacrifice_all`, a weight out of range or missing, a bad match, an unknown key. Engine: `Cost.SacrificeWeight *MatchWeight` (`Match Presence`, `Weight int`; JSON `sacrifice_weight: {match, weight}`), a pointer so `Cost` stays comparable.
- **Rule.** `sacrificeWeight(p, slot, card)` is the larger of the `RUL-014` environment weight and the card weight when `Match.Matches(unit card)`; a token always counts 1, even when a name match would take it. Max, not a product: an Egg under Dragon Sanctuary summoning a card that also weighs it 2 still counts 2. `sacrificeSets` stays the one listing path (minimal sets, no spare unit): with Lac Long Quan one Phe Lạc Hồng monster pays alone, two non-matching monsters pay, and a Lạc Hồng + another pair is never listed. Hiện diện still needs a matching monster to stay.
- **Display.** UI (`costSuffix`) `Hiến tế (2; quái Phe Lạc Hồng tính 2)`, `(2; quái "X" tính 2)`, `(2; quái tên có "X" tính 2)`, matching the plain `Hiến tế (2)`; English `Sacrifice (2; a Lac Hong faction monster counts 2)`, `(2; a "X" monster counts 2)`, `(2; a monster with "X" in its name counts 2)`. The Go faction doc (`factionDocCost`) keeps its own `Hiến tế 2 (quái Phe Lạc Hồng tính 2)`, matching its plain `Hiến tế 2`. The UI picks English when the keyword label is the English "Sacrifice" (the `afterAttackPrefix` precedent: `costParts` has no language), and the weighted condition sits outside the no-wrap chip like a named Hiến tế. `localizeCard` renames a name match. The agent prompt explains the card weight and that the listed `summon` actions already include the cheaper sets.
- **Lac Long Quan** (`lac_long_quan`, MYT 48, Lạc Long Quân, legendary 8/7 Phe Lạc Hồng): the cost above; Trên sân, `grants = { { to = { faction = "lac_hong" }, atk = 1 } }` (v40 grants reach only other own units). Printings `normal`, `foil` and `fullart`, all `lac_long_quan.webp` (owner correction 2026-12-01: no separate fullart image, as An Duong Vuong). The image is not in `data/cards/images/` yet; the loader only logs it. The agent-text golden gained the card's entry and nothing else.
- **Guards.** `internal/engine/card_sacrifice_weight_test.go`, `internal/cards/sacrifice_weight_test.go`, `TestFactionDocCostSacrificeWeight`, `internal/effects/lac_long_quan_test.go` (`TestLacLongQuanData`, `TestLacLongQuanGrantsOtherLacHong`, `TestLacLongQuanSacrificeSets`), `TestPromptCardSacrificeWeight` (`internal/agent`), the vitest `prints a card-level sacrifice weight (RUL-019)` and the `sacrifice_weight` case of `renames sacrifice name parts`, story `Card/RulesText` `WeightedSacrifice`.

## `AGT-018`

**The post-game review replaced ten games of merged lessons with one game's notes; the review prompt and `submit_lessons` now keep the old lessons (closed 2026-12-01).**

- **What happened.** `agent/lessons.history/20261201-015830.md` held the merged lessons of 10 games (1445 words, sections A-D, 37 points). The review of game 11 (`runs/20261201-015830/agent-stream.jsonl`) first submitted a merge of 1537 words, which `submit_lessons` refused ("too long: 1537 words (max 1500)"); the retry submitted only game 11's notes (338 words). The committed file then still held the 5-game merge.
- **The trap.** `reviewPrompt` asked for one merged set within 1500 words but said nothing about a merge that runs over, so the shortest way past the cap was to drop the old lessons. The refusal named only the count.
- **Owner choice 2026-12-01: prompt + guard.** (1) `reviewPrompt` (`internal/agent/launcher.go`) now says: over 1500 words, compress the old points and drop only the weakest or outdated ones; never drop all the old lessons, a set holding only this game's notes is refused. (2) The "too long" refusal says the same. (3) `submit_lessons` refuses a text under `minKeptLessonsPercent` (60) of the old word count once the old file has at least `minGuardedLessonsWords` (500) words (`lessonsShrinkRefusal`, `internal/mcpserver/tools.go`); the refusal names both counts and the word floor. The old count is clamped to `maxLessonsWords`, so a hand-edited file over the cap cannot push the floor past it; an unreadable old file guards nothing. The caps (`maxLessonsWords`, `maxLessonsBytes`) are unchanged.
- **Check against the incident.** 338 words against 1445 old is 23%: refused, with "at least 867 words". The first 1537-word merge is still refused by the cap and now told to compress.
- **Not measured.** No live review has run against the new prompt yet; the guard is the backstop if the model still drops the old set.
- **Repair.** The 11-game merge (1436 words, 39 points) was rebuilt by hand and committed with the entry that raised this item.
- **Guards.** `TestSubmitLessonsTooLongSaysCompress`, `TestSubmitLessonsRefusesLosingOldLessons`, `TestSubmitLessonsShrinkGuardNeedsOldText`, `TestSubmitLessonsShrinkFloorWithinCap` (`internal/mcpserver/tools_test.go`), `TestReviewPromptKeepsOldLessons` (`internal/agent/english_test.go`).

## `EFX-070`

**A trap can act after it fires: place a token, lock the attacker, summon a monster and move the attack onto it, put a summoned monster to sleep (Lua API v47).** Raised 2026-11-30 out of `CRD-013` / `CRD-011`, built and closed 2026-12-01 (spec `docs/superpowers/specs/2026-11-30-trap-aftermath-design.md`, plan `docs/superpowers/plans/2026-11-30-trap-aftermath.md`).

- **Owner answers 2026-11-30.** Approach A: new result keys, the trap hooks stay read-only (an acting `after_trigger` hook, approach B, is refused). Scope b: the engine plus four cards, with the `fairy_tale` faction id. "Hết lượt sau" means through the end of the locked monster's owner's next turn (`AttackLockTurn = turn + 2`). 72 Transformations follows its card text (the Monkey Clone token when the attacker is Sun Wukong). Art supplied for the four new cards.
- **What shipped.** `attacked` results gain `token` (placed through the engine placement steps after the attack's own steps; no free slot drops it), `lock_attacker` (event `lock`, applied after the cancel) and `summon = {id}`; `opp_summon` results gain `summoned = "sleep"` (Phòng thủ, `change_stance` `detail` `effect`, then the lock). `ctx.has_card("hand" | "deck", id)` answers in a trap's `can_trigger`. Cards: Spider Web (MYT 44, Tây Du), Brick House Pig (45), Brick Wall (46), Cursed Spindle (47), the last three Phe Cổ Tích (`fairy_tale`, theme token `faction.fairy_tale`).
- **Controller rulings.** (1) The `summon` source step (window `summon_source`, private, options `hand` / `deck`) **always opens when a copy exists**, even with one option, so opening it tells the attacker nothing about hand or deck. (2) A `target_def` of the trap is dropped when the attack moves onto the summoned unit. (3) `lockUnit` keeps the longer lock when a unit is already locked. (4) `lock_attacker` without `cancel` lets the attack resolve (the lock then holds from the next turn). Invalid combinations (whole result counts `{}`): `lock_attacker` with `attacker` or `destroy`; `summon` with `cancel`, a non-empty `redirect`, `attacker`, `destroy` or `ward`.
- **UI and agent.** `DecisionDialog` titles the `summon_source` window "Triệu hồi từ <trap>"; the waiting hint names no card. The prompt and the `play` description cover the token, the lock, the source step and the sleep. HowToPlay text in `docs/HowToPlay.md` and `HowToPlayDialog`.
- **Guards.** `internal/engine/trap_aftermath_test.go`, `internal/effects/v47_api_test.go`, `internal/effects/trap_aftermath_cards_test.go`, `TestPromptTraps` (`internal/agent`), story `Duel/DecisionDialog` `SummonSourceWindow`. `internal/cards/testdata/agent_text.golden.json` is regenerated only with the owner's approval.

## `AGT-016`

**The Claude agent reads and writes English only; Vietnamese stays for the human player.** Raised 2026-11-30 out of `WEB-025`, closed 2026-11-30. Spec `docs/superpowers/specs/2026-11-30-agent-english-design.md`, plan `docs/superpowers/plans/2026-11-30-agent-english.md`. It closes `EFX-074` as superseded: that item wanted scripts to return ids the client resolves; the owner chose a twin label instead.

- **Owner decisions 2026-11-30:**
  1. Every `choice_options` entry gets a `label_en` twin beside `label` (closes `EFX-074`).
  2. The engine card copy (`name`, effect text, card text) is English.
  3. The player reads the agent's own words (`reason`s, panel text, lessons) in English; the hidden-card mark `[lá ẩn]` and the banter chat stay Vietnamese.
- **Builder calls:**
  - `label_en` was optional in Task 1 (so the engine and the scripts could change in separate steps) and became required once every script had one; a missing or empty one is now the same script error as a missing `label`.
  - The golden `agent_text.golden.json` pins `LabelEN`, the English keyword labels and the English card copy, so a wording change moves it on purpose.
  - The Lua API version is **v43** (main took v42 for `EFX-060`).
  - The prompt no longer quotes the `[lá ẩn]` literal; it talks about "a hidden-card mark".
  - `agent/lessons.md` was left untouched: the next review rewrites it in English, and the prompt tells the agent that old lessons may be Vietnamese ("read them, but write in English").
  - `DecisionDialog` window titles and log sentences stay Vietnamese on purpose (UI chrome, `WEB-026`); only option labels follow the language.
  - The UI counter labels stay Vietnamese: views carry English labels and the UI maps them back by id from `/api/counters`.
- **How the agent is served:** `engine.StripPrinting` / `StripPrintingEvents` (the agent seam) put `label_en` into `label` and drop the twin, for options, the open decision and decision events, so no MCP result carries `label_en` or a Vietnamese label. The human's WebSocket view keeps both.
- **UI:** `DecisionDialog` (rows, countdown) and `describeEvent` (`mergeOptionLabels`, answer lines) choose `label_en` when `cardTextLang` is `en`; `swapSides` flips "(yours)" / "(opponent)" as it flips "(của bạn)" / "(đối thủ)".
- **Guards:**
  - `TestAgentFacingTextHasNoVietnamese` (`internal/mcpserver`): real matches through a placement, a trap window and Gust's Vietnamese-labelled choice, scanning view, legal, play results, `wait_for_my_turn` and history for Vietnamese-only letters, and for the hidden mark;
  - `TestAgentSeesEnglishOptionLabels`, `TestToolDescriptionsEnglish`;
  - `TestPromptIsEnglish`, `TestReviewPromptIsEnglish`, `TestPromptLessonsLanguageAndTurnOne` (`internal/agent`);
  - `internal/cards/english_test.go` (keywords and cards);
  - the vitest `English labels` cases and story `Duel/DecisionDialog` `EnglishMode`.
- **Review cleanups in the last task:** negative prompt guards that quoted stale Vietnamese translations were dropped (they could no longer fail); `TestPromptHeal` pins "a public `heal` event"; the tool descriptions use the prompt's "Spell/Trap slot" and `choose:trap:<slot>`; the Turn 1 `to_battle` sentence was reworded.

## `AGT-006`

**The agent has a configurable per-turn time limit.** ~~Spec section 9 asks for a configurable per-turn agent timeout; only "unlimited" exists.~~ Raised 2026-11-19 in the final review, closed 2026-11-30. Spec `docs/superpowers/specs/2026-11-30-agent-turn-timeout-design.md`.

- **Owner decisions 2026-11-30:** (2a) the server plays for the agent on expiry, like it does for the human; (3) the clock counts the whole turn from its start, it does not reset on plays.
- **How.** Flag `-agent-turn-timeout` (default `0` = unlimited; a negative value exits 2) reaches `Config.AgentTurnTimeout`; the server calls `(*Match).SetAgentTurnTimeout` right after `match.New` and the prompt names the limit (`TurnSeconds`) only when set. Two clocks live in `internal/match/agent_timeout.go`: the turn clock and a decision clock for an agent decision opened outside its turn.
- **Builder calls (accepted in review).**
  - The clock also times the coin toss: if the agent won the toss and stalls, expiry plays `order:first`.
  - Auto-play order on expiry: open agent decision (`timeoutAnswer`); else `end_turn`; in the End phase, when only discards are legal, the first legal `discard:*`; else the first legal `order:*`; else the turn is marked expired and the match plays for the agent right after the next play that leaves the agent to act.
  - An agent decision in the human turn gets the same limit from when it opens.
  - A late agent play is refused with `engine.ErrNotYourTurn` (MCP adds the Legal list) and records nothing.
  - Auto-plays are recorded as separate plays (broadcast, `log.jsonl`, callbacks) with reason `timeout`.
  - No UI countdown for the agent.
  - The clock covers the whole turn: the coin toss before the CLI is even up, and the human's own trap windows inside the agent's turn. Pick a generous value (for example 60s or more).
  - A value below 1s is refused (exit 2) rather than rounded, as is a negative one; the prompt counts whole seconds. The match exposes the limit through `Match.AgentTurnTimeout()`, which the prompt and tests read.
- **Guards:** `internal/match/agent_timeout_test.go` (`TestAgentTurnTimeoutEndsTurn`, `TestAgentTurnTimeoutAnswersOpenDecision`, `TestAgentTurnClockDoesNotReset`, `TestAgentCoinTossTimesOut`, `TestAgentCoinTossZeroLimitArmsNothing`, `TestAgentLatePlayGetsLegalError`, `TestAgentTurnTimeoutZeroArmsNothing`), `TestAgentTurnTimeoutFlag` (`cmd/arena`), `TestCreateMatchSetsAgentTurnTimeout` (`internal/server`), `TestPromptTurnTimeout` (`internal/agent`).

## `EFX-060`

**Thu hồi is one general effect, a monster leaving the field to its owner's hand or deck, and two Tây Du cards use it: Lua API v42, Princess Iron Fan and Purple-Gold Gourd.**

Raised 2026-11-29 (`EFX-060`) and 2026-11-30 (`EFX-073`) out of `CRD-010` and `CRD-013`, built and closed 2026-11-30 (spec `docs/superpowers/specs/2026-11-30-recall-design.md`).

- **What shipped.**
  - Engine: `RecallTo` (`RecallHand`, `RecallDeck`) and `Game.recall(p, slot, to)` through `leaveField` (not a destroy: no Bị phá, no Xuống mộ; equips detach; Bất tử and wards do not stop it). `hand` is the old `returnToHand` (random position, `return` with `hand_idx`); `deck` adds the card to its owner's deck and shuffles it, events `return` (detail `deck`) then `shuffle`; a token vanishes (`return`, detail `token`). Shadow Assassin's old function is now `recallAfterAttack` and calls the same path. `EffectAPI.Recall`; `TrapResult.AttackerTo` and `Draw`, applied in the attacked-trap answer.
  - Lua API v42 (v41 is `WEB-024`'s option `card`): `ctx.recall(player, slot, "hand" or "deck")`, only in `on_choice` of `per_turn` or `cast`; an `attacked` trap result may carry `attacker = "hand" | "deck"` and `draw = 1..2`.
  - Keyword `recall` "Thu hồi" is general and `InText`, coloured in effect bodies; Shadow Assassin's chip reads "Sau khi tấn công: Thu hồi"; log lines "<card> bị Thu hồi về deck" and "<card> bị Thu hồi và biến mất"; a deck return flies to the deck pile.
  - Cards: MYT 36 Princess Iron Fan / Thiết Phiến Công Chúa (rare 3/3, Mỗi lượt: Thu hồi 1 quái đối thủ; its options carry `card`) and MYT 37 Purple-Gold Gourd / Bình Hồ Lô (epic trap, attacked: the attacker goes to its owner's deck; draw 1 with Golden & Silver Horn Kings on the field, which is not shipped, `EFX-058`). Owner art with prompt records.
  - Prompt paragraph in `claude.md.tmpl` (`TestPromptRecall`).
- **Owner decisions 2026-11-30.** Thu hồi becomes one general term, to the owner's hand or, when the text says "về deck", into the deck (shuffled), never a destroy; Princess Iron Fan's text uses Thu hồi; the spec was approved ("duyệt").
- **Builder calls.**
  - A token that is recalled vanishes instead of going to a deck.
  - `ctx.recall` may target either side.
  - `draw` is capped at 2.
  - Princess Iron Fan's step has no skip: activating is already a choice.
  - The API took the number v42 after `WEB-024` landed first as v41.
  - `text_en` of both cards is builder-written, awaiting the owner's confirmation.
- **Guards.** The engine drops an invalid `attacker` combination (with `cancel`, a non-empty `redirect`, a non-zero `attacker_atk`, `target_def`, `destroy` or `ward`) as a whole bad result, and a negated trap applies neither key. Tests: `internal/engine/recall_efx_test.go` and `recall_test.go`, `internal/effects/v42_api_test.go`, `internal/effects/recall_cards_test.go`, `internal/mcpserver/recall_cards_test.go`, `TestPromptRecall` (`internal/agent`).

## `EFX-073`

**A monster can be sent into its owner's deck by effect, then the deck is shuffled.** Raised 2026-11-30 out of `CRD-013` (Bình Hồ Lô), built and closed 2026-11-30 together with `EFX-060`, whose record above holds the whole design, the owner decisions and the builder calls (`Game.recall(p, slot, RecallDeck)`, a token vanishes, the trap result `attacker = "deck"`). Purple-Gold Gourd ships with it; its `draw` clause waits on Golden & Silver Horn Kings (`EFX-058`).

## `EFX-062`

**A continuous spell can carry a script, zone counters, a Mỗi lượt activation of its own and a one-per-field rule: Lua API v45 and four cards.** Raised 2026-11-29 out of `CRD-010` (Nỏ Thần), built and closed 2026-12-01 (spec `docs/superpowers/specs/2026-11-30-spell-counters-design.md`, plan `docs/superpowers/plans/2026-11-30-spell-counters.md`).

- **What shipped.** `SpellSlot.Counters` / `.Activated`; two zone counter kinds in the one `engine.CounterKinds` table with a `Zone` flag and a per-kind max (`CounterMax`): `bolt` "Lẫy" (5) and `elixir` "Kim Đan" (3); unit kinds go only on units and zone kinds only on zones. A continuous spell with `effects` (triggers `turn_start`, `turn_end`, `per_turn`) may omit `turns` and then never expires; `one_per_field` and `counters_start` are card data. Zone `turn_start` runs after the monsters' Đầu lượt and after EFX-071's environment turn starts, before Main 1; zone `turn_end` after the monsters' Cuối lượt, before the upkeep tick; `activate:zone:<n>` once per turn per zone, gated by `can_activate`, a chain link whose negation keeps the mark. Hooks run through `engine.ZoneEffects` with no source unit. Lua: `ctx.counter` / `add_counter` / `use_counter` / `set_counter` on the zone, `ctx.zone`, `ctx.add_spell_counter(name, kind)`, `ctx.spell_counter(name, kind)`, `ctx.damage` up to 99 from a zone hook, `ctx.boost` in a `per_turn` choice. UI: zone counter pills, the "Kích hoạt" cursor stop, zone counters in the detail panel, the zone `counter` log line and the VI label mapping. Cards MYT 39-42: Divine Crossbow / Nỏ Thần, Golden Turtle / Thần Kim Quy, An Duong Vuong / An Dương Vương (Lạc Hồng) and Alchemy Furnace / Lò Luyện Đan (Tây Du), art shipped with their records.
- **Owner decisions.** Nỏ Thần enters with 1 Lẫy and fires at once (2026-11-30); Lò Luyện Đan spends its Kim Đan in `cost(ctx)`, so `use_counter` is allowed there and a negated activation still loses it (2026-11-30); `own_field()` / `opp_field()` readable in every `on_activate` (2026-12-01), which let Nỏ Thần fire with no extra "fire" step; approach: counters and hooks on the zone itself, not a new card type.
- **Builder calls.** The cards were renumbered MYT 39-42 because `EFX-071` took 38; Nỏ Thần's +2 from An Dương Vương is read from the owner's own units by name (not through a spell hook); An Dương Vương's Trên sân hook returns 0 (the bonus is only read by the crossbow); damage from a zone hook is capped at 99 (9 elsewhere); Lò Luyện Đan's builder text is "Tồn tại tối đa 3 lượt."; one activation per zone per turn (a second copy of a spell has its own mark). Mị Châu still waits on `EFX-063`, 81 Kiếp Nạn on `EFX-069`.
- **Guards.** `internal/engine/spell_counters_test.go`, `internal/engine/zone_review_test.go`, `internal/effects/v45_api_test.go`, `internal/effects/spell_counter_cards_test.go`, `internal/cards/continuous_effects_test.go`, `TestZoneCountersInAgentView` (`internal/mcpserver`), `TestPromptSpellCounters` (`internal/agent`), the vitest zone cases and the `Board/SpellZone` stories.

## `EFX-065`

**An effect can create a card into a hand, and a created card vanishes instead of reaching the graveyard or a deck: Lua API v46 and Lang Lieu.** Raised 2026-11-29 out of `CRD-010` (Lang Liêu makes a Bánh Chưng), built and closed 2026-12-01 together with `EFX-072` (spec `docs/superpowers/specs/2026-11-30-created-cards-attack-needs-design.md`, plan `docs/superpowers/plans/2026-11-30-created-cards-attack-needs.md`).

- **What shipped.** `ctx.create_card(id)` (hooks where `draw` is allowed), `EffectAPI.CreateInHand`, `Card.Created`, the public `create` event (hand_idx owner-only), the vanish in `toGraveyard`, `destroy` and a Thu hồi to the deck, `Runner.SetCards`. Lang Lieu (`lang_lieu`, MYT 43, common 2/3 Phe Lạc Hồng), art on `normal` + `foil`. UI badge "Tạo ra", log line, hand flight; prompt; HowToPlay.
- **Owner decisions.** A created card vanishes like a token (2026-11-30: "biến mất"); the card text reads "Lá này biến mất khi rời tay".
- **Builder calls.** The created copy is placed at a random hand position (Wayfinding's rule) and is public through the event; the copy carries no printing of its own (the default look). The "Tạo ra" badge reuses the "Đang ngủ" pill colours.
- **Guards.** `internal/engine/created_test.go`, `internal/effects/create_card_test.go`, `TestLangLieuCreatesCakeThatVanishes`, `TestPromptCreatedAndAsleep`, the vitest `create` cases, story `Board/Hand` `CreatedCard`.

## `EFX-072`

**A monster can be kept from attacking until a matching card stands on its owner's field (`attack_needs`, card data).** Raised 2026-11-30 out of `CRD-011` (Sleeping Beauty), built and closed 2026-12-01 with `EFX-065` (same spec).

- **What shipped.** Monster YAML `attack_needs: {name | contains | faction}` (Hiện diện's parser and matcher), `Card.AttackNeeds`, `attackAsleep` read by `attackActions`, the view flag `attack_asleep`, `/api/cards` `attack_needs`; UI "Đang ngủ" pill and the chip "Chỉ tấn công khi có X trên sân của bạn"; prompt; HowToPlay.
- **Owner decisions.** Card data, not a Lua gate (2026-11-30); Sleeping Beauty ships with `CRD-017`, not here.
- **Builder calls.** The unit never satisfies its own condition; a token counts by name, as Hiện diện. `parsePresence`'s messages now name the full key (`cost.presence`, `attack_needs`).
- **Guards.** `internal/cards/attack_needs_test.go`, `internal/engine/attack_needs_test.go`, the `rulesLines` case, story `Board/FieldRow` `AttackAsleep`.

## `EFX-071`

**An environment can carry a turn-start effect, at its owner's turn start (`turn_start`) or the opponent's (`opp_turn_start`, Đầu lượt của đối thủ): Lua API v43 and Flaming Mountains.** Raised 2026-11-30 out of `CRD-013` (Hoả Diệm Sơn), built and closed 2026-11-30 (spec `docs/superpowers/specs/2026-11-30-env-turn-start-design.md`, plan `docs/superpowers/plans/2026-11-30-env-turn-start.md`).

- **What shipped.** The trigger `opp_turn_start` (environments only, keyword "Đầu lượt của đối thủ", ember red); environments may also list `turn_start`. `turnStart` raises the current player's monsters' Đầu lượt, then its environment's `turn_start`, then the opponent's environment's `opp_turn_start`; each link is skipped once the zone holds another card or the game is over, and its `effect` event carries `zone` `env`. `engine.OppTurnStartEffects`, Lua `on_opp_turn_start` with Đầu lượt's powers (the ctx built as `on_turn_start`'s). With no unit, `add_atk`, `add_def` and `add_counter(kind)` refuse. Flaming Mountains (`flaming_mountains`, MYT 38, epic environment, Phe Tây Du: +1 ATK to Phe Tây Du, Đầu lượt của đối thủ `ctx.damage(1)`), art on three printings. Prompt and HowToPlay text.
- **Owner decisions.** Two triggers, not one trigger with a `ctx.turn_player` branch (2026-11-30); ship the card in the same change, with art.
- **Builder calls.** The printed "đối thủ mất 1 HP" reads "gây 1 sát thương cho đối thủ" (the Goblin Drummer wording), since the effect goes through the damage path and a damage ward stops it. Order: monsters first, then the owner's environment, then the opponent's. The prompt names the card in English only (`TestPromptTayDu`).
- **Guards.** `internal/cards/env_turn_start_test.go`, `internal/engine/env_turn_start_test.go` (`TestEnvTurnStartOrder`, `TestOppTurnStartDamagesPlayerWhoseTurnStarts`, `TestEnvTurnStartSkipsLeftEnvironment`, `TestEnvTurnStartStopsAtGameOver`, `TestEnvTurnStartUnitCallsRefused`), `internal/effects/env_turn_start_test.go`, `TestFlamingMountainsBurnsAtOpponentsTurnStart`, `TestPromptTurnStart`, the keyword pins and the HowToPlay `Keywords` story.

## `EFX-056`

**A Trên sân aura can pick its targets and grant Bất tử, `count_own_field` counts tokens, and an equip can add ATK by name: Lua API v40 and six MYT cards.**

Raised 2026-11-29 out of `CRD-010`, built 2026-11-30 (spec `docs/superpowers/specs/2026-11-30-aura-targets-design.md`). Closed 2026-11-30.

- **What shipped.**
  - Engine: `AuraTarget{Presence; Token; Names}`, `AuraGrant{To, ATK, Undying}` and `FieldBonus.Grants`; `grantsFor` is read in `atkAura` (granted ATK lands in `atk_aura`) and `effectiveUndying` (granted Bất tử lands in `undying_bonus`). `EffectAPI.CountOwnTokens()`.
  - Lua: `on_field` may return `grants` (1-4; `to` is a faction, `token = true`, `names` (1-6) or `name`; `atk` and/or `undying`; only other own units; any invalid entry makes the whole result 0). `ctx.count_own_field{ token = true }`.
  - Equip YAML `bonus: { name, atk }` (`EquipStats.Bonus`), read in `spellBonus`.
  - Cards, `data/cards/myt.yaml`: Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi Jingu Bang (MYT 30-33, Tây Du), Lac Lord, Bo Chinh (MYT 34-35, Lạc Hồng).
  - Every legendary has a `fullart` printing: `sylvan_sovereign`, `saint_giong`, `sun_wukong` and `jade_emperor` gained one.
  - Prompt paragraph in `claude.md.tmpl` (`TestPromptAuraGrants`).
- **Owner decisions.** Approach A (grants on the `on_field` result), 2026-11-30; ship the six cards; fullart for every legendary, existing and coming ("bổ sung thêm fullart cho các lá huyền thoại đã có và sắp làm").
- **Builder calls.**
  - A granted Bất tử is read live: it follows its source, so removing the source takes it away at once, with no stored state.
  - `self` and `others` are each optional beside `grants`, but without `grants` both stay required (`{self}` or `{others}` alone is invalid, as before); an empty `grants` list is invalid.
  - Ruyi Jingu Bang's card faction is `tay_du` (the equip is limited to Phe Tây Du); awaiting the owner's confirmation.
  - Bull Demon King names Princess Iron Fan, who is not shipped: the name simply matches nothing until she is.
  - No art files exist yet for the six cards: the loader logs the missing images until the art ships.
- **Guards.** `internal/engine/aura_grants_test.go` (`TestGrant*`), `internal/effects/aura_grants_test.go` (`TestFieldGrantsParsed`, `TestFieldGrantsInvalid`, `TestFieldOldShapesUnchanged`, `TestCountOwnFieldToken`), `TestCountOwnTokensOnlyInOnField` (`internal/engine/aura_test.go`), `internal/cards/equip_bonus_test.go` and `internal/engine/equip_bonus_test.go`, `internal/effects/aura_cards_test.go`, `TestAuraGrantInAgentView` (`internal/mcpserver/aura_cards_test.go`), `TestLegendaryHasFullart` (`internal/cards/legendary_fullart_test.go`), `TestPromptAuraGrants` (`internal/agent`).

## `AGT-015`

**Re-masking after every play was measured, found over the 2 ms line and optimised.** Raised 2026-11-29 in the `AGT-013` self-review (unmeasured), closed 2026-11-30. `remaskLocked` runs after every `playLocked` and passed every panel item and reason that still hides a name through `maskCards`, which compiled one regexp per name, id and word each time.

- **Owner threshold:** optimise only if the re-mask work per play is above 2 ms with 300 masked items.
- **Measured** (Apple M3, `go test ./internal/match -run '^$' -bench 'Remask300|MaskCardsOne' -benchmem -count 5`; 150 reasons and 150 panel items that stay masked, the agent holding 5 hand cards and 3 face-down traps, 8 hidden Vietnamese names): `BenchmarkRemask300` median **33.4 ms/op** (27.4 to 64.0), 25.3 MB and 426,667 allocs per op, far over the line; `BenchmarkMaskCardsOne` median 90.1 us/op, 1,418 allocs.
- **Decision:** optimise. Code changed in `internal/match/mask.go` only; the output is byte-identical.
- **How.** `masker` holds everything `maskCards` derives from its card inputs, built once per pass by `newMasker`; `maskCards` is `newMasker(...).apply(text)`. `currentMaskLocked` keeps one masker per distinct set of still-forced card ids for the pass. Patterns are compiled once; the Vietnamese names are folded once; `foldRune` reads a fixed fold table (Basic Latin to Latin Extended-B, and the Vietnamese letters U+1E00-U+1EFF) built once at start-up and never written, other runes fold the slow way; nothing is cached across passes. A pattern whose ASCII lowercase text is absent from the lowercase text skips the regexp, and a plain-ASCII name found with word boundaries is scanned without the regexp engine. Both shortcuts step aside (the regexp runs) for a text holding U+017F or U+212A, which `(?i)` folds to s and k, and for a text whose lowercase changes a rune's width or is invalid UTF-8. Maps that were iterated in random order (public names, words) are now sorted, so the pass is deterministic.
- **After:** `BenchmarkRemask300` median **1.65 ms/op** (1.57 to 1.83), 1.06 MB and 8,301 allocs; `BenchmarkMaskCardsOne` median 28.2 us/op, 554 allocs. A deliberately heavy load (every text names several hidden cards).
- **Guards:** `TestMaskerMatchesMaskCards` compares the masker with `maskCardsReference`, a frozen copy of the old `maskCards` and its Vietnamese helpers, over every string literal of `mask_test.go` and `remask_test.go` plus 200 seeded random mixes of names, punctuation and NUL, in 40 card states; `TestMaskerMatchesOnEdgeCases` and `TestMaskerFoldsInsideTokens` pin the shortcut limits. Benchmarks: `internal/match/remask_bench_test.go`.
- **The old output was order-dependent.** The old `maskCards` set the public names aside in map-iteration order, so hidden "King" with public "Baby Slime" and "Slime King" turned "baby slime king" into "baby slime [lá ẩn]" about 9 runs in 10 and left it unchanged otherwise. The masker sets them aside in sorted order, which is one of those outcomes (`TestMaskCardsPublicNamesOrder`). Not changed to longest-first: owner's call.
- **Folded letters inside a name:** Go's `(?i)` matches U+017F as s and U+212A as k inside a token, so the shortcuts step aside for such a text; dropping that guard under-masks ("keſs sky" keeps "keſs"). `TestMaskerFoldsInsideTokens` asserts the expected output.
- **Not done:** skipping the whole re-mask when the hidden and public card sets did not change since the last pass; unnecessary at this cost.

## `AGT-017`

**The hidden-card mask also hides a hidden card's whole `name_vi`.** ~~`match.MaskHidden` masks a hidden card's English name and id but not its `name_vi`, while the agent prompt names some cards in Vietnamese.~~ Raised 2026-11-30 in the `EFX-064` final review, closed 2026-11-30: a Vietnamese name in a `set:` reason reached the human while the trap was face down.

- **Owner decisions 2026-11-30:** (1) the one mask covers `name_vi`, the prompt stays unchanged; (2) the full name only, not its words; (3) diacritic- and case-insensitive; (4) a test pins it.
- **How.** `(*Match).SetNamesVI(map[string]string)` stores a clone under the match lock (nil = English-only); `maskCards` masks a hidden card's `name_vi` on Unicode token boundaries, keeps a public `name_vi` readable, and masks the `name_vi` of a forced `set:` card. The server builds the table once from `Config.Meta` (`namesVI`, empty names skipped) and sets it right after `match.New`.
- **Accepted cost:** a name that is also an everyday phrase ("Dò Đường", "Gió Lốc") is over-masked while the card is hidden.
- **Known limits, deferred:** a name written NFD-decomposed, and a double space or NBSP between the words of a name, are not matched.
- **Guards:** `TestMaskCardsVietnamese*`, `TestMaskHiddenUsesNamesVI` and `TestSetNamesVICopiesTable`, `TestMaskCardsVietnameseBeforeEnglishWords` (the Vietnamese pass runs before the English word pass) and `TestMaskCardsVietnameseTokenNameKept` (`internal/match/mask_test.go`), and `TestMatchMasksVietnameseName` and `TestNamesVIIncludesTokens` (`internal/server/mask_vi_test.go`). The table also carries each token's `name_vi`, so a public token's name stays readable.
## `WEB-024`

**A decision option can name the card it is about; the dialog shows it. Shipped 2026-11-30.**

Raised 2026-11-29 by the owner ("khi chọn bài trong danh sách thì hiện cả ảnh bài luôn, hiện tại chỉ có tên nên hơi khó hình dung"). Spec `docs/superpowers/specs/2026-11-30-option-card-face-design.md`. Owner approval 2026-11-30, in chat: "có gán, duyệt", covering the design and the board-unit picks.

- **Approaches.** (1) Parse the card id out of the option id (Goblin Queen's `card:<id>`): rejected, it is a convention only some scripts follow and the UI would guess. (2) An optional `card` field on the option, set by the script and validated: chosen. It is separate from `id`, so the id stays the answer and the card is display only.
- **Engine.** `engine.ChoiceOption.Card` (`json:"card,omitempty"`); `ValidateOptions` applies the option-id rules (`[a-z0-9_:-]`, at most 32) to a non-empty card. The engine-built redirect `slot:` options set `Card`.
- **Effects (Lua API v41).** `readOptions` reads an optional string `card`; a non-string drops the offer, logged. `Runner.known` (pool meta and token ids, built in `Load`) drops an offer whose card is unknown, logged (`checkOptionCards`).
- **Scripts.** 23 scripts set `card` on options that name a hand, deck, grave, revealed, board-unit or face-up spell card. Gust and Goblin Village set it only when `not spell.face_down`, so a face-down card's identity never leaks.
- **UI.** `DecisionDialog` shows the focused option's card in `CardDetail` (falling back to the source card) and a thumbnail per carded row. Trap and chain windows are unchanged.
- **Hidden information.** The card rides with the options, so a private decision's cards are hidden from the other seat with them.
- **Not done here.** The option `label` stays Vietnamese (`WEB-026`).
- Guards: `internal/engine/option_card_test.go` (`TestValidateOptionsCard`, `TestChoiceOptionCardOmitEmpty`), `TestRedirectSeveralCandidatesAsks`, `internal/effects/v41_api_test.go` (`TestOptionCardRead`, `TestOptionCardNonString`, `TestOptionCardUnknownDropped`, `TestOptionCardTokenAccepted`), `internal/effects/option_card_test.go` (`TestOptionsNameTheirCard`, `TestGustFaceDownOptionHasNoCard`, `TestEveryNamedOptionHasCard`), `TestPrivateDecisionNoHandLeak` (`internal/mcpserver`, asserts no `"card":"goblin_`), stories `Duel/DecisionDialog` `OptionCardsFollowFocus`, `BoardUnitPick`, `FaceDownOptionNoThumb`, `GoblinQueenCardStep`.

## `RUL-025`

**Five small engine and test-harness leftovers of `RUL-018`, closed 2026-11-30.** Raised out of the `RUL-018` reviews (read, not measured). None changed a game a player could see before, apart from the first.

- **A reveal's shuffle ran one answer late under a chain window.** `settle` ended a reveal only once nothing of the action was left, because an answer may hold the older queued offers aside (in a closure) while its hook's triggers go first, and the reveal must not end while one of its card's offers is held. So when the pick that closed Fortune Reading's decision raised a trigger that opened a chain window, the revealed cards stayed on the table through the window and the deck shuffled on the next answer. Fixed by keeping the held offers on `Game.held` (`answer` pushes, `restoreHeld` pops), checking them in `endRevealIfDone`, and calling `endRevealIfDone` also when `settle` stops on a decision. The held offers also feed `liveGraveSrcs` for completeness; it was not a reachable bug there, because only a new graveyard activation prunes the sources, and no new action is legal while an answer holds offers. ⚠️ The shuffle now draws the RNG before the window's link resolves rather than after, so an old log with that shape would replay differently (no replay feature yet, `RPL-001`).
- **The `hand_empty` check ran twice after a window answer.** Every `Apply` appended the end-of-action tail (checkpoint, check, checkpoint), even an answer that resumed a paused action whose tail was already pending; the second check found nothing. Now `Apply` appends the tail only when `pending` was empty when it started. The count is visible to tests through `Game.handEmptyChecks`.
- **`definesCost` ran a script's top level a third time at load.** It is folded into `triggerHooksDefined`, which now also reports the cost hook; the load runs the top level twice (`checkHooks`, then `triggerHooksDefined`). No new test: the cost load rules keep theirs.
- **`maxWait` was a test-writable `var`** (`internal/mcpserver/tools.go`). It is a `const` again; `newServer` takes the wait, and tests shorten it through `connectWait`, so a parallel test cannot race on it.
- **`cost(ctx)` calling `free_slots`:** the spec moved, not the code. Dark Elf's `cost` refuses with no free slot through it, and it is read-only and public; the chains spec § Costs now names it.

Guards: `TestRevealEndsBeforeChainWindowAfterPick`, `TestRevealKeptWhileItsOfferIsHeld`, `TestHandEmptyCheckOncePerWindowAnswer` (`internal/engine/rul25_test.go`; each fails with its fix removed), `TestChainWindowNoLeakToAgent` (`internal/mcpserver`, now through `connectWait`).

## `WEB-025`

**Settings shipped 2026-11-30: card name and text language, panel visibility, agent view.**

Spec `docs/superpowers/specs/2026-11-29-settings-design.md`, plan `docs/superpowers/plans/2026-11-29-settings.md`; the bilingual data half is `CRD-018`. Owner decisions:
- **One versioned store.** `cardfight.settings` in `localStorage` (`ui/src/utils/settingsStorage.ts`, `useSettings`), every access in try/catch: a failure means defaults, never a crash. It replaced the old `cardfight.agentView` key (read once as a legacy value). Defaults are today's look: `cardNameLang` `en`, `cardTextLang` `vi`, all four panels shown, `agentView` `basic`.
- **Scope.** Card names and card text follow the language (`localizeCard`, `ui/src/utils/localize.ts`, from the catalogue's `loc`, the keywords' `label_en` / `explain_en`, the factions' and the counters' `label_en`). The card detail panel is always shown. Toggleable: the reason bubble, agent panel, chat and log. A hidden block is not rendered at all, and `L` / `C` do nothing while theirs is hidden (`shortcutShown`).
- **Where.** A start-screen page (`#settings`) and, in a match, a dialog on **S** (not the plan's key; `K` is not a shortcut and `S` was free) or the `Cài đặt` button. A toolbar row (`Cách chơi`, `Ván mới`, `Cài đặt`) moved out of `AgentPanel` to the top of the side column, outside every hideable block.
- **`writeSettings` returns a boolean** and the form shows `persisted` (a note when the browser refused to save): the choices still apply for the session.
- **The agent is untouched.** `engine.Card.Name`, `Effect.Text`, `Card.Text`, keyword and faction labels and counter labels stay byte-identical, and `name_vi` never enters `engine.Card` or a view (`TestAgentTextUnchanged`, the Task 1 golden).
- **Left Vietnamese on purpose:** UI chrome, log sentences, the type/kind line, status pills, the `Chỉ Triệu hồi thường` chip, `DecisionDialog` options and titles, HowToPlay. Opened as `WEB-026` (full English UI), `EFX-074` (decision options) and `AGT-016` (agent card language). Inside English card text the cost-line connectives ("Phe", "tên có", "Hiến tế (1 Phe Goblin)") and the Sacrifice explanation's example stay Vietnamese-structured (`WEB-026`).
- **Known edge, unreachable today:** `DeckEditor`'s dirty snapshot sorts by display name, so switching language with the editor open would mark it dirty (the settings open only from the start screen and the duel). Noted in `WEB-026`.
- **A language switch never replays board effects** (`1730cac`); a story pins it.
- Guards: `settingsStorage.test.ts`, `localize.test.ts`, `useDuelKeys.test.ts` (`shortcutShown`, `settingsOpen`), stories `Settings/*`, `Components/SettingsDialog` `HidesPanelBehind`, `Duel/DuelTable` `PanelsLogHidden` / `PanelsAllHidden`, `Pages/DuelPage` `SettingsShortcut` / `HiddenPanelKeysInert`.
- **Smoke (2026-11-30):** built binary on a scratch `-state`, register, `/api/cards` (`loc`, `name_vi`), `/api/keywords` and `/api/factions` (`label_en`), `/api/counters` (3 entries) and the SPA path `/settings`-style fallback. No match was started (it spawns the owner's `claude` CLI and spends quota); in-match behaviour is covered by the stories.

## `CRD-018`

**Every card is bilingual in data, 2026-11-29/30.**

- **Rule:** every card and token ships `name_vi` (required by the loader) and a `text_en` beside each `text` (each `effects.list` entry and a field spell's `text:`); a text names another card only through `{card:<id>}`. Loader checks and guards are in `CLAUDE.md` ("Bilingual card data").
- **The agent's text is unchanged:** the engine copies get each placeholder resolved to the English name; `CardMeta.Loc` keeps both languages raw and is served as `loc` by `GET /api/cards`. `TestAgentTextUnchanged` and `internal/cards/testdata/agent_text.golden.json` guard it: never regenerate the golden.
- **Labels:** keywords carry `label_en` and `explain_en`, factions and counter kinds `label_en`; `GET /api/counters` (new, session-gated) serves the counter kinds `[{id, label, label_en}]`.
- **Glossary:** `data/cards/GLOSSARY.md` fixes the English terms, case-matched because the UI highlights in-text terms by exact label.
- ⚠️ **Owner review wanted:** the English wording the glossary chose (Slay, Sent to Graveyard, In Graveyard, Good / Evil and the like) was my choice, not yet read by the owner. Changing a term means editing the glossary, the labels and every `text_en` that uses it together.

## `RUL-018`

**Chains shipped 2026-11-29 (branch `rul-018-chains`), with Sealing Rune (no 63).** Spec `docs/superpowers/specs/2026-11-29-chains-design.md`, plan `docs/superpowers/plans/2026-11-29-chains.md`. Overturns the `RUL-012` decision "one trap per attack, no chains".

- **Owner decisions 2026-11-29:** a **full chain, last in first out** (over one answer or two levels); **everything starts a chain**, triggered effects included (over player actions only); **negation keeps the cost** (over undoing the whole activation); triggered effects are **queued and resolved at checkpoints** (over pausing in place); **Sealing Rune / Bùa Phong Ấn**, rare, answers every effect of an opponent's monster (activated and triggered), never a spell or a trap. Cataclysm and Stone Golem: Cataclysm destroys every monster before any Bị phá runs, so Stone Golem finds the field empty and places 2 Rubble (**choice A**, accepted: Order change 1).
- **Who answers.** Only a set trap, face down, set in an earlier turn, and only the side opposite the newest link; a side never answers its own link. A window opens only when such a trap can fire (`can_trigger`), so games without counter traps do not pause. The window is a private decision (`window: "chain"`, `trap:<zone>` + `skip`); the 45 s human timeout skips it and `wait_for_my_turn` wakes for it.
- **Rulings on the spec (plan, applied as written):** (1) the `chain` event only when a chain forms: link 1 emits it only when a window opens on it, every link 2+ does; (2) `cost(ctx)` may return `false` to stop the link as a script error does; (3) a migrated cost moves events: `activate` / `cast`, cost events, (`chain`), `effect`, hook; (4) triggers raised by a `cost` hook drain after that link's chain closes; (5) the Khi tấn công modifier moves from the `attack` event to its `effect` event (`detail` `attack`, `mod`); (6) no permission narrowed: `pay_hp`, `sacrifice_self`, `end_attacks` and `skip_battle` stay legal in `on_activate` / `on_cast` beside `cost`; (7) a fired trap stays in its zone face up until its link resolves, then goes to the graveyard (resolved or negated) with no `destroy` event; (8) an equip or continuous cast reserves its zone with `SpellSlot.Pending` and takes effect on resolve, a negated or target-less one leaves through `destroySpellZoneDetail` (`negated` / `no_target`), an environment reserves nothing; (9) the chain window's decision card is the answered link's card (public), not the blank trap card; (10) `TestCataclysmStoneGolemFindsEmptyField` pins 2 Rubble (no such test existed); (11) graveyard audit: only `elite_swordsman.lua` names `"grave"`, in a decision that already opened after the move, so no result changed; (12) Sealing Rune's text is the body only.
- **Checkpoints as built:** the end of every action (before and after the `hand_empty` check); after Khi tấn công; after the battle step; after `afterAttack`; after a Triệu hồi thường's sacrifices (before the `opp_summon` window) and before Khi được Triệu hồi thường after a trap answer; in the End phase after the self-destructs and Cuối lượt and again after the upkeep; in the Draw phase before Main 1; and, added by the builder, after each self-destruct, after an answer hook and after an End-phase discard. Triggers raised while a chain resolves go right after it, ahead of older queued ones (depth first).
- **Order changes 1-6** (a test changes only for one of these): (1) a hook finishes before the triggers it caused (Khi hồi máu, the Xuống mộ of a sacrificed unit, discard and mill), and Cataclysm destroys every monster before any Bị phá runs; (2) triggers raised while a link resolves run right after its chain; (3) a tie in battle: both leave the field before either's effects; (4) Khi tấn công's `effect` event comes after the `attack` event and before the values are read; (5) a destroyed card is in the graveyard before its effects run, and an equip's `destroy` event comes before its `equip_destroyed` `effect`; (6) `hand_empty` runs once the action's own windows are answered (added in the Task 1 review; no shipped card uses it).
- **Costs.** Six scripts moved a direct cost into the optional `cost(ctx)` hook (`dark_elf`, `dark_knight`, `dragon_tomb`, `wandering_scholar`, `battle_mage`, `blood_resurrection`). ⚠️ **Known gap:** a cost chosen through a decision (Goblin Elder, Treant, Forest Guardian, Dragon Whelp, Squire, Goblin Village, Lucky Rummage's discard, Blood Resurrection's per-pick HP) stays in the effect, so a negated activation of those cards pays nothing. Closing it needs a decision before the link enters the chain.
- **Lua API v36:** trigger `opp_effect` ("Khi đối thủ kích hoạt hiệu ứng", the 26th live keyword), `ctx.event.link` (`{kind, trigger, controller, card = {id, name, type, faction}}`), `on_trigger` may return `{ negate = true }`, and the optional `cost(ctx)` hook.
- **Sealing Rune** (`sealing_rune`, no 63, Bùa Phong Ấn, rare trap, no faction; Fortune Reading took 62): `can_trigger` is `ctx.event.link.card.type == "monster"`, `on_trigger` returns `{ negate = true }`. The pool pin is `TestBasicPoolHasSixtyThreeCardsNormalFirst`. Art `sealing_rune.webp` on `normal` + `foil` + `fullart`, record in `data/cards/art/sealing_rune.md`.
- **Deferred (reviews, not blocking):** a reveal's shuffle can run one answer later when a chain window opens as the last step of the action that ended the reveal (untested); `definesCost` re-runs a script's top level a third time at load; no test for a negated `opp_summon` window trap or a negated equip's flight; the chain strip's live region is noisy.
- **Guards:** `internal/engine/{steps,chain,cost_hook}_test.go` (LIFO of 3 links, window only with a firable trap, never in the set turn or after game over, negated activation keeps its mark, negated spell reaches the graveyard, negated trigger does nothing, a negated window trap resolves the attack as skipped, the five Review Focus cases, replay), `internal/effects/{cost_hook,chain_trap,sealing_rune}_test.go`, `TestChainWindowNoLeakToAgent` and the other `internal/mcpserver/chain_test.go` cases, `internal/match/chain_timeout_test.go`, `TestPromptChains`, `TestDescribeChainEvents`, the vitest `chain` / `negate` cases, stories `Duel/ChainStrip`, `Duel/DecisionDialog` `ChainWindow` and `Pages/DuelPage` `SealingRuneNegates`.

## `CRD-016`

**The first Tây Du wave shipped: 19 MYT cards, 3 tokens and the `tay_du` faction.** ~~None of the Tây Du cards today's engine can build exists yet.~~ Raised 2026-11-30 out of `CRD-013`, closed 2026-11-30. Spec `docs/superpowers/specs/2026-11-30-tay-du-wave-design.md`; Lua API stays v38 (no new call).

- **Cards** (`data/cards/myt.yaml`, MYT **11-29**, Phe Tây Du, art `<id>.webp` on every printing drawn 2026-11-30 from the prompts in `data/cards/art/`; 18 new scripts, Heavenly Soldier has none): Sun Wukong 11, Zhu Bajie 12, Sha Wujing 13, Flowing Sand River 14, Jade Emperor 15, Erlang Shen 16, Nezha 17, Taishang Laojun 18, Guanyin 19, Heavenly Soldier 20, Five Elements Mountain 21, Peach of Immortality 22, Heavenly Palace 23, Heaven's Net 24, 72 Transformations 25, Red Boy 26, White Bone Demon 27, Minor Demon 28, Flower-Fruit Mountain 29; tokens Monkey Clone, Celestial Hound, Heavenly Guard. The pool is 92 (BAS 63 + MYT 29).
- **Renumbered.** The plan said MYT 10-28; `EFX-064` took 10 for Promise (Lạc Hồng) first, so the wave is 11-29 and the art record headers say so.
- **Faction.** `tay_du` "Tây Du", `LabelEN` "Journey West", theme token `faction.tay_du` (red ochre on light, orange `#fb923c` on dark).
- **Heaven's Net shipped whole** (cancel a direct attack, destroy a Bay attacker: `{cancel = true, destroy = "attacker"}`, v38 from `EFX-064`; owner decision Q5). Only two cards are partial: Taishang Laojun (the summon search waits on `EFX-058`) and 72 Transformations (the extra Monkey Clone waits on `EFX-070`). **White Dragon Horse is deferred to `EFX-056`** (19 cards shipped, not 20).
- **Rulings (owner-approved 2026-11-30):**
  1. Environment ATK line (GAP B): `envBonusLine` in `ui/src/utils/rulesLines.ts` and `RulesText` draws "+1 ATK ..." when an environment has an effect body (it used to vanish on Heavenly Palace and Flower-Fruit Mountain); a passive environment is unchanged.
  2. Flowing Sand River opens on a direct attack too, redirecting it to a Sha Wujing in another slot (Knight's Challenge precedent; `can_trigger` needs one, so the window never opens for nothing). ⚠️ **Overlap with the trap-rework note:** `docs/factions/tay_du.md` says Heaven's Net is "the only trap on a direct attack"; Flowing Sand River also answers direct attacks (it moves them, it does not cancel them). The approval note is left as written.
  3. Peach of Immortality `can_cast`: HP below the maximum or Sun Wukong on the own field (at full HP with Wukong it heals 0 and draws 2).
  4. Jade Emperor places Erlang Shen or Nezha by Triệu hồi ĐB, so Erlang Shen's Khi được Triệu hồi thường (the hound) does not fire from it; accepted. The step is private and opens while a slot is free.
  5. Guanyin: public pick, one option per distinct graveyard id of Phe Tây Du (`no_special_summon` dropped), no skip; `can_activate` needs a free slot and such a monster.
  6. No limits: no Tây Du card is in `data/limits.yaml` ("ko giới hạn"; Saint Giong precedent), the Sun Wukong + Taishang Laojun + Monkey Clone draw loop included.
  7. Golden: `agent_text.golden.json` regenerated with `UPDATE_GOLDEN=1`, insertions only (zero removed lines).
- **Builder's calls (correctable):** gates follow "never for nothing" (Sun Wukong and Heavenly Palace need a free slot, Flower-Fruit Mountain HP below max, Taishang Laojun another own unit, Nezha HP > 2); Zhu Bajie "does not attack" is `not ctx.attacked` (a cancelled attack counts as made, `EFX-034`); Heaven's Net `can_trigger` is `ctx.event.target == nil` for the direct-attack half; 72 Transformations protects only a Phe Tây Du target (tokens have no faction); White Bone Demon uses Wolf Pup's private `summon` / `skip` step, opened with no copy left; the Heavenly Palace token is the first environment `per_turn` that places a token (pinned by an engine/effects test); **Five Elements Mountain uses Binding Roots' shipped wording** (same behaviour as the table); no mask words added; agent prompt lines only for Jade Emperor, Flowing Sand River, Guanyin, Sun Wukong's token and Nezha's extra attack.
- **Pins.** `TestShippedDataLoads` 92; `TestShippedCardPrices`, `TestShippedUndyingRecall`, `TestFactionLoaded`, `internal/cards/tay_du_test.go`, `internal/effects/tay_du_test.go`, MCP no-leak tests for the two private steps, `TestPromptTayDu`, `TestPromptFactions`, `TestLiveFactions`, the vitest `envBonusLine` case and a `Card/RulesText` story.
- **Left:** `CRD-013` (13 more cards; Bạch Long Mã under `EFX-056`, the two partial halves under `EFX-058` and `EFX-070`); MYT's pack stays `coming_soon` (`CRD-014`).

## `CRD-015`

**The first Lạc Hồng wave shipped: five MYT cards, the `lac_hong` faction, and `own_field()` in `on_cast`.** ~~None of the Lạc Hồng cards today's engine can build exists yet.~~ Raised and closed 2026-11-29, out of `CRD-010` (effects owner-approved that day).

- **Cards** (`data/cards/myt.yaml`, MYT 1-5, Phe Lạc Hồng, `normal` + `foil`, the two spells also `fullart`; art `<id>.webp` on every printing, painted with Gemini 2026-11-29, records in `data/cards/art/`; Lac Viet Warrior's first prompt was refused by Gemini as unsafe, so the redrawn one is fully clothed): Lac Viet Warrior (common 4/2, Hiện diện Phe Lạc Hồng, no script), Coconut Boy (common 0/4, Bị phá: rút 1 lá), Mai An Tiem (common 1/3, Cuối lượt: rút 1 lá nếu không tấn công lượt này, `ctx.attacked`), Square Rice Cake (common instant: hồi 3 HP, rút 1 lá; `can_cast` HP below the maximum, as Forest Rain), Hung King's Offering (rare instant: rút 1 lá; with `hung_king_xviii` on its owner's field, hồi 3 HP and rút thêm 1; the King is a `CRD-010` card not built yet, so it only draws 1 until then).
- **Faction.** `lac_hong` "Lạc Hồng" joins `engine.Factions` (so the catalog / deck filters, `GET /api/factions` and the agent prompt list it), theme token `faction.lac_hong` (`#fcd34d` on dark), and `lac` joins the mask's generic name words (`genericNameWords`), since Lac Long Quan, Lac Viet Warrior, Lac Lord and Lac Hau share it as BAS factions share `Dragon` or `Goblin`.
- **Lua API v34.** `ctx.own_field()` and `ctx.opp_field()` answer in `on_cast` too (the engine's `fieldUnits` and the sandbox's `fieldRead` both admit `hookCast`); both fields are public, so nothing hidden is exposed. The pins that refused them there (`TestOwnFieldOnlyInChoiceAndGate`, `TestOppFieldInChoiceAndGates`, `TestOppFieldListsOpponentUnits`) now expect an answer.
- **Pins.** `TestShippedDataLoads` counts 67 (BAS 62 + MYT 5); `TestBasicPoolHasSixtyTwoCardsNormalFirst` counts BAS only and accepts both series; `TestFactionLoaded` and `TestShippedCardPrices` list the new cards; the catalog story `FactionFilter` lists Lạc Hồng.
- **Tests:** `TestLacHongWaveData` (`internal/cards/lac_hong_test.go`), `TestCoconutBoyDrawsWhenDestroyed`, `TestMaiAnTiemDrawsOnlyWhenItDidNotAttack` (checked by mutation: it fails when the `ctx.attacked` test is dropped), `TestSquareRiceCakeGateHealAndDraw`, `TestHungKingsOfferingWithAndWithoutTheKing`, `TestHungKingsOfferingInGame` (`internal/effects/lac_hong_test.go`), `TestOwnFieldInOnCast` (`internal/engine`).
- **Left:** MYT's pack stays `coming_soon` (`CRD-014`).

## `WEB-022`

**The story `Duel/EffectsLayer` `TrapSet` failed only when its play function started late; nothing on main broke it, and the story now reads the flight's own clock.** ~~Story `Duel/EffectsLayer` `TrapSet` fails on main: an element its play function expects is not in the DOM.~~

Raised 2026-11-29 while building `EFX-055` cards 7 and 8, closed 2026-11-29.

- **The first reading was wrong.** It was recorded as "1 failed / 19 passed, three runs in a row, on `64a4c1f` and on the branch alike, so not flaky". On 2026-11-29 the same command passed every time: 3 runs at `64a4c1f` (fresh `npm ci`), 2 at `6a734e4`, 3 with all 8 cores busy (`yes` × 8), and 2 runs of the whole storybook project (443/443). Neither `EffectsLayer.tsx` nor the story changed between the two commits. So it was a race, not a regression; the tell was that the code under test had not moved.
- **The race.** The opponent's face-down `set` flight lives `EFFECT_MS` (350 ms) from its mount. The play function found it with `waitFor`, then slept `EFFECT_MS * 0.75` of wall clock and queried it again. That sleep counted from when the query first saw the flight, not from its start, so whenever the play function began more than about 90 ms after the mount (a cold run, Vite still optimising deps) the flight was already unmounted and `card-back` was `null`. Reproduced deterministically by adding a `EFFECT_MS * 0.3` sleep at the start of the play function: the same `not.toBeNull()` failure.
- **The fix (story only).** Hold the flight element, wait on its own `CSSAnimation.currentTime` reaching `EFFECT_MS * 0.75`, and assert on the held element (`data-face-down`, no `[data-card]`, a `card-back`). With the injected `0.3` and `0.6` start delays it passes; the full file passes 20/20. The layer was right: a face-down set carries no card and never flips.
- ⚠️ **The other flight stories share the pattern** (`waitFor` on an element that lives 350 ms). They only find the element, never re-query it after a wall-clock sleep, so they fail only if the play function starts after the flight has ended; not changed here.

## `CRD-006`

**A second series, `MYT` "Miền Cổ Tích", is declared with no card yet; its pack is on the shelf as "Sắp ra mắt" and cannot be bought.** ~~There is one card series; the owner wants a second, on fairy-tale and legend themes, one of them Vietnamese.~~

Raised 2026-11-28 by the owner ("series bài mới, về các chủ đề cổ tích huyền thoại", "tôi muốn có chủ đề lấy cảm hứng từ việt nam"), closed 2026-11-29. Spec `docs/superpowers/specs/2026-11-29-myt-series-design.md`.

- **Owner decisions (2026-11-29):** code and name `MYT` "Miền Cổ Tích"; four factions, Lạc Hồng, Fairy Tale (Cổ Tích), Nghìn Lẻ Một Đêm, Tây Du; its own pack, 5 cards at 100 vàng with BAS's tables; the series frame first, the factions and their cards as one TODO item each (`CRD-010`..`CRD-013`) plus the launch (`CRD-014`); the pack on the shelf now, marked "Sắp ra mắt", not for sale. Earlier (2026-11-28): about 55 cards, decks may mix series.
- **Series without cards.** `data/cards/myt.yaml` declares the series with `cards: []`. The shop used to learn series names only from card metadata, so an empty series was "unknown series". `cards.LoadSeries(dir)` reads every card file's `series:` header (code and name present, each code once, as `LoadPool`), and `shop.LoadPacks(dir, meta, series...)` takes them (`cmd/arena` passes them). Rejected: a `series_name` in the pack YAML (the name in two places) and a placeholder card (it would show in the catalog and could be pulled).
- **Coming-soon packs.** Pack YAML `coming_soon: true` (`Pack.ComingSoon`) keeps every check except "each weighted rarity has a card in the series"; `Catalog.Open` returns `shop.ErrComingSoon` before any roll. `GET /api/packs` carries `coming_soon` (omitted when false) and `cards: {}`; `POST /api/packs/{id}/open` answers 409 `{"error":"Gói sắp ra mắt"}`, charging and saving nothing.
- **UI.** `ComingSoonBadge` ("Sắp ra mắt", `data-coming-soon`) on the shelf's selected pack and under its name; `Mở gói` and Enter are off for it whatever the balance (`canOpen`); the details' card list reads "Chưa có lá nào".
- **Tests:** `TestLoadSeriesShipped`, `TestLoadSeriesRefusesDuplicateCode`, `TestLoadSeriesRefusesMissingName`, `TestEmptySeriesFileLoadsInPool` (`internal/cards/series_test.go`); `TestComingSoonPackLoadsWithoutCards`, `TestComingSoonKeepsOtherChecks`, `TestSeriesWithoutCardsStillNeedsCardsOnSale`, and `TestLoadBasBooster` now pins both shipped packs (`internal/shop`); `TestComingSoonPackListedNotForSale`, `TestOnSalePackOmitsComingSoon` (`internal/server`); story `Pages/ShopPage` `ComingSoon`, checked by mutation (it fails with the `coming_soon` gate dropped from `canOpen`).

## `EFX-055`

**Progress record of the faction-less cards; the item stays open.** Card 10 shipped 2026-11-29 as **Wandering Scholar** (`wandering_scholar`, no 56, Học Giả Lang Thang, quái 1/1 common, no faction): "Mỗi lượt: Hiến tế quái này, rút 2 lá."

- **Owner decisions 2026-11-29:** only card 10 this round ("chọn các lá làm ngay dc"); the name, stats and rarity as proposed; **no confirm step**: activating it sacrifices and draws at once.
- **⚠️ "Buildable today" needed one widening.** The TODO had card 10 as needing no engine change, but `ctx.sacrifice_self()` was `on_choice` only; that is why the entry assumed a confirm decision (Forest Guardian's shape). With no confirm step the API widened: **Lua API v29** allows `sacrifice_self()` in `on_activate` as `per_turn` (the sandbox gate and `effectAPI.sacrificeActivatingUnit`: only a field unit's `per_turn` activation, only while that very unit is still in its slot, so a second call is refused; `from_graveyard` still raises). Cost if wrong: a later per_turn card can sacrifice itself without asking, which is what an activation already means.
- The sacrifice goes through `sacrificeUnit` + `toGraveyard`: Xuống mộ fires, no `destroy`, no Bị phá, Bất tử does not stop it.
- **Guards:** `TestWanderingScholarData`, `TestWanderingScholarSacrificesAndDraws` (`internal/effects/wandering_scholar_test.go`), `TestSacrificeSelfInPerTurnActivate` (`internal/engine/selfsac_test.go`), `TestSacrificeSelfOnlyInOnChoice` (now: per_turn allowed, from_graveyard raises), `TestPromptWanderingScholar`, the pool pins `TestShippedDataLoads` / `TestBasicPoolHasSixtyCardsNormalFirst` (now `TestBasicPoolHasSixtyOneCardsNormalFirst`) (56 cards then).

**Cards 7 and 8 shipped 2026-11-29** as **Cataclysm** (`cataclysm`, no 57, Đại Thảm Hoạ, epic instant, no faction, limited to 1 copy) and **Arcane Ward** (`arcane_ward`, no 58, Khiên Phép, rare equip, no faction, no ATK). Spec `docs/superpowers/specs/2026-11-29-cataclysm-ward-design.md`.

- **Owner decisions 2026-11-29:** names, rarities and behaviour as proposed; Cataclysm at most 1 copy (`data/limits.yaml`); the ward covers **every** effect destroy (Cataclysm and Goblin Trap's `destroy` result today, any later one), whoever plays it. Earlier (2026-11-28): card 7 hits both sides and Bất tử does not save; card 8 protects even against its owner's own Cataclysm.
- **Rulings (mine):** the caster's side is destroyed first, each side in slot order, from a snapshot (a unit placed during the loop, such as Stone Golem's tokens, survives); the loop stops at game over (Thornbush's damage can end it); Cataclysm's gate needs a unit it can destroy, so it is never cast for nothing. A ward is a new public event `ward`, not `protect`, so the Bất tử shield animation never plays for it. The pool is 58 cards.
- **Lua API v30:** `ctx.destroy_all_monsters()` (only `on_cast`) and `effect_immune` on every `own_field()` / `opp_field()` entry.
- **Guards:** `internal/engine/effect_destroy_test.go` (order, Bất tử ignored, ward spares, only in cast, game over, `destroyByEffect`, views and `opp_field`), `internal/effects/destroy_all_test.go`, `internal/effects/cataclysm_ward_test.go` (data and limit, both sides destroyed, the ward survives, the gate), `TestEquipImmuneLoaded`, `TestPromptCataclysmWard`, the vitest `ward` case and story `Board/FieldRow` `EffectImmune` (both checked by mutation).
- **Ward shield (owner request 2026-11-29, "thêm 1 hiệu ứng khiên phép, song song với hiệu ứng khiên bất tử"):** `WardShield` draws a dashed azure ring outside Bất tử's orange ring and a hexagon badge in the opposite corner, so both shields read at once; it shows while the equip is attached and flashes on a `ward` event (`boardEffects` kind `ward`). It never breaks: it leaves with the equip. Guards: the `boardEffects` ward case (RED first) and story `Board/FieldRow` `WardAndUndying` (RED first).

**Cards 1 and 2 shipped 2026-11-29** as **Grave Calling** (`grave_calling`, no 59, Chiêu Hồn) and **Wayfinding** (`wayfinding`, no 60, Dò Đường), common instants, no faction. Spec `docs/superpowers/specs/2026-11-29-deck-spells-design.md`.

- **Owner decisions 2026-11-29:** names and rarities as proposed; a cast gate may read the owner's own deck, so neither is cast for nothing; the deck pick has a `Bỏ qua`. Earlier (2026-11-28): the milled monster's Xuống mộ fires; the searched environment is shown to the opponent.
- **⚠️ The gate widening.** Gates used to read only public counts (`free_slots` is refused there on purpose). `deck_cards` in `can_cast` reads a hidden zone, but only the owner's own, and a gate only shapes the owner's own `legal`, which no other seat receives. Cost if wrong: if a future feature ever showed one seat's `legal` to the other, a missing `cast:` would tell it "no monster / no environment left in that deck".
- **Rulings (mine):** `deck_cards` lists distinct ids sorted by name, never in deck order, so the list says nothing about the order; the step shows at most 15 cards by name (the 16-option limit with `Bỏ qua`), so in a deck with more than 15 distinct monsters some cannot be picked by Grave Calling (none of the shipped decks reach that); a search appends at the end of the hand (superseded 2026-11-29: it lands at a random hand position, EFX-021 precedent, see card 11 below); the move happens before the shuffle, and `mill` / `search` are logged before the `shuffle`.
- **Lua API v31:** `ctx.deck_cards{kind}`, `ctx.mill(id)`, `ctx.search(id)`.
- **Guards:** `internal/engine/deck_spells_test.go` (kinds, distinct and sorted, where it answers, the moves and their events, the opponent sees a search, refusals move nothing), `internal/effects/deck_api_test.go`, `internal/effects/deck_spells_test.go` (data, gates, private step, options cap, an in-game mill), `TestPromptDeckSpells`, the vitest `mill` / `search` cases (checked by mutation).

**Card 6 shipped 2026-11-29** as **Blood Resurrection** (`blood_resurrection`, no 61, Huyết Tế Hồi Sinh, epic instant, no faction; `data/limits.yaml` `blood_resurrection: 1`). Spec `docs/superpowers/specs/2026-11-29-blood-resurrection-design.md`.

- **Owner decisions 2026-11-29:** **Main 1 only** (it cannot be cast in Main 2, which closes the earlier question of a battle phase entered with no attack); revive **any monster** from your graveyard, **up to 2**; **5 HP paid as each one is placed**; the first revive has no skip, the second is optional (`Bỏ qua`) and is offered only while HP stays above 5, a slot is free and a monster remains; the Battle phase is lost for the turn; epic, limit 1; the name Blood Resurrection / Huyết Tế Hồi Sinh.
- **Rulings (mine):** a monster with `no_special_summon` is not offered (the gate and the steps both skip it), so the spell is never cast for nothing; every step is public (the graveyard and free slots are public); the spell is spent even when the second revive is skipped; the lost Battle phase removes `to_battle` from `legal` until the next turn start (stance changes, activations and `end_turn` stay legal).
- **Lua API v32:** `ctx.phase()` (read-only, every hook), `ctx.skip_battle()` (`on_cast` only; sets the per-turn engine flag `noBattle`; public event `battle_skip` {player, card}), `pay_hp` also in `on_choice` when the trigger is `cast`, and `ctx.grave_cards{}` with no key lists every graveyard monster (entries carry `no_special_summon`). The old rules "`pay_hp` never in `on_choice`" and "an empty `grave_cards` table is a script error" are gone.
- **Guards:** `internal/engine/battle_skip_test.go`, `TestPayHPInCastChoice` (`internal/engine`), `internal/effects/v32_api_test.go` (incl. `TestPayHPInCastChoiceSandbox`), `internal/effects/blood_resurrection_test.go` (`TestBloodResurrection*`), `TestBasicPoolHasSixtyOneCardsNormalFirst` (`internal/cards`), `TestPromptBloodResurrection` (`internal/agent`), `TestDescribeTrapEvents` (`internal/chat`, the `battle_skip` line), the vitest `describeEvent` `battle_skip` cases.

**Card 11 shipped 2026-11-29** as **Fortune Reading** (`fortune_reading`, no 62, Bói Vận Mệnh, common instant, no faction). Spec `docs/superpowers/specs/2026-11-29-fortune-reading-design.md`.

- **Owner decisions 2026-11-29:** name Fortune Reading / Bói Vận Mệnh, common; not castable with fewer than 3 cards in the deck; **both players see** the three cards; the pick is **public**; it is skippable with `Bỏ qua` (the human timeout picks skip); the UI is an **overlay** (option b), not a dialog.
- **Lua API v33:** `ctx.deck_count()`, `ctx.reveal_top(n)`, `ctx.revealed()`, `ctx.take_revealed(pos)`. The engine shuffles the owner's deck once when the decision chain of the revealing card closes, so a script cannot forget it. Taken/searched cards land at a random hand position, EFX-021 precedent (`take_revealed` and Wayfinding's `search`; the `search` event's `hand_idx` reaches the owner only).
- **Guards:** `internal/engine/reveal_test.go`, `internal/effects/v33_api_test.go`, `internal/effects/fortune_reading_test.go`, `TestFortuneReadingAgentCastsThroughMCP` (`internal/mcpserver`), `TestPromptFortuneReading` (`internal/agent`), `RevealOverlay` stories and the vitest `describeEvent` reveal cases. Four cards (3, 4, 5, 9) remained then.

**Card 5 shipped 2026-11-29** as **Sealing Rune** (`sealing_rune`, no 63, Bùa Phong Ấn, rare trap), together with chains; the record is under `RUL-018`. Cards 9 and 3 / 4 against effects are unblocked by chains: card 9 still needs its own effect (the opponent draws 1) and a gate that also answers a spell or trap link, cards 3 and 4 still need their turn-wide flags. Three cards (3, 4, 9) remain.

**Cards 3 and 4 shipped 2026-11-30** as **Guardian Veil** (`guardian_veil`, no 64, Màn Chắn Thiêng) and **Warding Charm** (`warding_charm`, no 65, Bùa Hộ Thân), rare traps, no faction, no limit. Spec `docs/superpowers/specs/2026-11-30-turn-wards-design.md`. Card 9 is the only card left.

- **Owner decisions 2026-11-30:**
  - Q1: each card answers an attack and any opponent chain link, so a trap may list `attacked` and `opp_effect` together (one script for both).
  - Q2: Guardian Veil covers battle and effect destroys; Warding Charm covers battle and effect damage; HP costs are not damage.
  - Q3: the ward lasts until the end of the turn it fired in.
  - Q4: with Guardian Veil the attack still happens (the unit stays, the damage applies); both cards together stop both.
  - Q5: names Guardian Veil / Warding Charm, rare, no limit.
- **Builder calls (mine):** a damage ward does nothing for an amount of 0 (the usual `damage` 0 event, no `ward` event); the damage-ward `ward` event carries no card and no slot (`detail` `damage`, `amount` prevented); the ward flags are set in the trap's link `resolve`, so a negated trap sets nothing; a result that also cancels, redirects, changes `target_def` or destroys makes `ward` invalid; the pills live on the `PlayerStrip` (the damage ward has no slot to mark); `agent_text.golden.json` was regenerated (+30 / -0, only the two cards).
- **Lua API v39:** `ward` in `attacked` and `opp_effect` trap results, and the pair `attacked` + `opp_effect` on one trap. No `ctx` call was added.
- **Where:** `battleDestroy` checks the destroy ward before Bất tử (a kept unit spends no save, fires no Bị phá / Xuống mộ / Tiêu diệt and opens no battle-destroy window), `destroyByEffect` after the equip immunity, `damageFrom` for damage. Tự huỷ, Hiến tế, Thu hồi and HP costs are untouched.
- **Guards:** `internal/engine/wards_test.go`, `internal/effects/v39_api_test.go`, `internal/effects/wards_cards_test.go`, `TestTrapTwoTriggersAttackedAndOppEffect` / `TestTrapOtherTriggerPairsRejected` (`internal/cards`), `TestWardTrapNoLeakToAgent` (`internal/mcpserver`), `TestPromptWards` (`internal/agent`), `TestBasicPoolHasSixtyFiveCardsNormalFirst` (BAS 65) and `TestShippedDataLoads` 94 (after `CRD-016`), the vitest ward cases and story `Board/PlayerStrip` `Wards`.
- **Card 9 shipped 2026-12-01 as Nullify** (`nullify`, no 66, Hư Không Hoá, epic trap, no faction, limit 2 in `data/limits.yaml` (owner raised it from 1 on review, 2026-12-01); closes `EFX-055`). Owner decisions: it answers **any** link (monster, spell or trap card, no gate); it negates the link, then the answered link's controller (the opponent of Nullify's owner) draws 1; the draw happens when Nullify resolves, so a negated Nullify neither negates nor gives the draw; an empty deck draws nothing and never loses.
- **Lua API v50:** an `opp_effect` trap's `on_trigger` result gains `opp_draw = 1..2` (`ChainTrapResult.OppDraw`): after the result is applied (negate first, then the ward) the opponent of the trap's owner draws that many through the normal draw path. Valid alone or with `negate` / `ward`; any other value (0, 3, a non-integer, a non-number) makes the whole result invalid and counts as `{}` (logged). It is not a key of `attacked` / `opp_summon` / `ally_battle_destroyed` results, where an unknown key keeps its existing meaning. No `ctx` call was added. Script: `{ negate = true, opp_draw = 1 }`, no `can_trigger`.
- **Printings and art:** `normal` + `foil` + `fullart` (the epic convention), image `nullify.webp` is not made yet (a missing image only logs).
- **Log order (owner, on review 2026-12-01):** with a negate, the opponent's draw waits for the answered link's `negate` event: `answerChain` chains it onto that link's `onNegate`, so the log reads "bị vô hiệu" then the draw. Guard: the order check in `TestOppDrawAfterNegate`.
- **Guards:** `internal/effects/nullify_test.go`, `TestChainTrapResultOppDraw` (`internal/effects/v50_api_test.go`), `TestOppDrawAfterNegate` (`internal/engine`), `TestNullifyNoHandLeak` (`internal/mcpserver`), `TestPromptNullify` (`internal/agent`), `TestLimitsNullify` (`internal/cards`).

## `AGT-014`

**The panel item of a `set:` `tool_use` masks the card being set even where a copy of its name is public, as the stored `set:` reason already did.** ~~The panel shows the `reason` of the agent's `set:` `tool_use` unmasked when a copy of the set card is public.~~ Raised in the `AGT-013` self-review, closed 2026-11-29; pre-existing since `AGT-010`, never seen in a real match.

- `setCardOf` (`internal/agent/stream.go`) reads a play `tool_use` with `action_id` `set:<hand>`: its card guard id, and the hand index. `pump` passes it to `PublishAgentMasked(render, set ...SetCard)`, which resolves it under the match lock to the agent's hidden card (by id among its hand and face-down cards; with no id, the hand card at that index) and forces that card's mask for the item, on publish and on every re-mask.
- **The forced rule changed for reasons too:** a forced card now stays forced while the agent still hides a card with its id, in hand **or** face down (it was face down only). The item is published before the `set:` applies, when the card is still in hand; a reason is masked after, when it is face down, so for reasons nothing changes except that a fired trap with another copy still in hand keeps it masked.
- ⚠️ **Fallback limit:** without a card guard the hand index is read when the stream line arrives. If the `play` has already applied by then, the index may name a different card (over-masking, harmless) and the set card is not forced. The prompt asks the agent to always pass `card` (`AGT-011`), so the guard path is the normal one.
- **Guards:** `TestSetItemMaskedWithPublicCopy` (by card guard, by hand index), `TestPlainItemKeepsPublicName` (`internal/match/set_item_test.go`), `TestSetCardOf` (`internal/agent/stream_test.go`), and the `AGT-013` re-mask tests (`TestSetReasonStaysMaskedWhileFaceDown`).

## `AGT-013`

**What the human already read is re-masked against the current state: a hidden card name the agent wrote is shown once that card is public, and every name after game over.** Raised and closed 2026-11-29 from the owner: "việc ẩn tên lá bài trên panel đang quá chặt kể cả lá dc public ra sân nhưng xem thì vẫn ẩn". Spec `docs/superpowers/specs/2026-11-29-review-restart-remask-design.md`, plan `docs/superpowers/plans/2026-11-29-review-restart-remask.md`.

- **The defect.** `AGT-010` masked each panel item when it was published and each `play` reason when it was stored, and never again. The agent writes "Gọi Dark Knight" (text, or the `reason` of its `tool_use`) before its `play` applies, so the line read "Gọi [lá ẩn]" with Dark Knight on the field a second later, and after game over too.
- **⚠️ Not the cause:** the masking rules. The one masked reason in the owner's latest match (`runs/20261128-192710`, "Chuẩn bị vật hiến tế cho [lá ẩn] lượt sau") named a Dark Knight that was drawn and never played, so it was correctly hidden. The complaint is the panel's stale lines, not a wrong word rule.
- **The fix.** The match keeps the raw text: `Entry.raw` (plus `Entry.forced`, the cards a `set:` reason masks while they stay face down) and, per agent item that still hides a name, its render function (`PublishAgentMasked`). After every `playLocked` it re-masks those against the view now (`remaskLocked`, `currentMaskLocked`), patches `m.entries` and the backlog (replaced, never mutated), and broadcasts `entry_patch` / `agent_patch {index}`. The WS forwards them (`patchMsg`); the UI reducer replaces that reason / item. `log.jsonl` keeps the reason as written then (append-only).
- **Accepted trade-off.** An old "để dành X" shows X once X is public: the human learns the agent held X then.
- **Guards:** `internal/match/remask_test.go` (`TestReasonUnmaskedOnceSummoned`, `TestRemaskNoPatchWhenUnchanged`, `TestReasonUnmaskedAtGameOver`, `TestSetReasonStaysMaskedWhileFaceDown`, `TestAgentItemUnmaskedOnceSummoned`), `TestPatchMessages` (`internal/server`), the `matchState` `agent_patch` / `entry_patch` cases.

## `AGT-005`

**A post-game review that ends without saving lessons can be restarted from the panel.** ~~After game over `Restart` returns "game is over", so a review that crashed loses that match's lessons.~~ Raised 2026-11-19, closed 2026-11-29.

- `submit_lessons` marks the match after a successful write (`Match.MarkLessonsSaved` / `LessonsSaved`).
- A review process that ends while the lessons are not saved reports `stopped`, its `stderr_tail` ending "review ended without submit_lessons: lessons not saved", instead of `done`; the panel already offers Restart for every `stopped`.
- `Restart` after game over (`restartReviewLocked`) resumes the session with the review prompt as a review run. It refuses after Stop, while a process or the automatic review runs, without a session id ("no session to review", as the automatic review), and once the lessons are saved.
- Self-review (the opus reviewer could not be dispatched: auto mode refused a hook-rewritten `Agent` call) found that a Restart between game over and the automatic review taking `l.mu` spawned a review that `review()` then waited for as the play process before spawning a second one: `restartReviewLocked` now also needs `reviewEnd` (`TestRestartBeforeAutomaticReviewRefused`).
- **Guards:** `TestRestartAfterGameOverRerunsReview`, `TestRestartBeforeAutomaticReviewRefused`, `TestRestartAfterGameOverWithoutSessionRefused`, `TestReviewSpawnedOnGameOver` (`done` once saved), `TestSubmitLessonsTooLong` (the mark).

## `WEB-021`

**The shop screen is redesigned around picking a pack: a shelf, the price up front, the details in a dialog.** ~~The shop shows every pack's odds table and card list on the screen, under small tiles.~~

Raised and closed 2026-11-28 by the owner: "tối giản lại thông tin, thiết kế trông bắt mắt hơn, trình bày thoáng và rộng hơn", the card details on demand in a popup or tooltip, the focus on choosing a pack, its showcase and its price, and arrow keys plus Enter. Design canvas approved the same day (https://claude.ai/artifact/KWuph2KNYAbCKn6stjJujQ: the shelf, the details dialog, the short-balance state).

- **Shelf** (`PackShelf`, replaces `PackTile`):
  - the selected pack large with a gold ring and a slow bob (none under reduced motion);
  - up to four of its rarest cards with art fanned out behind it (`packShowcase`: legendary first, pack order, only cards with a normal-printing image);
  - its neighbours dimmed on either side (hidden on a narrow screen);
  - `Gói trước` / `Gói sau` buttons and one dot per pack (a button named after the pack).
- **Info:** series chip, pack name, size, the price with a coin (labelled `Giá: N vàng`), `Mở gói` and `Chi tiết`. The balance is a pill in the header (labelled `Số dư: N vàng`, red when short), and a short balance disables `Mở gói` with `Thiếu N vàng để mở gói này`.
- **Details** (`PackDetailDialog`): two tabs, `Tỉ lệ ra bài` and `Lá trong gói (N)`.
  - `OddsTable` keeps its accessible tables and adds a decorative bar per row: the rarity colour, gold for printings, `data-odds-bar`.
  - In `PackCardList`, a card the catalogue holds shows its face (normal printing) beside its name on hover or keyboard focus: an Ark `HoverCard`, `data-card-preview`, the name `tabIndex=0`. A card the catalogue lacks stays plain text.
- **Keys** (`ShopPage`):
  - `←`/`→` wrap through the packs;
  - Enter opens the selected pack, but not on a focused button or link, a repeat, or a short balance;
  - `I` opens the details, and `I` or Esc closes them;
  - Esc leaves the shop.

  While the details or the opening are up, they own the keys.
- **Rulings (mine):**
  - the bars sit inside the existing tables, so the percentages stay table cells;
  - the rarity headings stay panel text with a colour dot, because coloured headings failed axe contrast;
  - the page background is the canvas's near-black `#0b0c11` with a faint gold glow behind the shelf.
- **Guards:** vitest `packShowcase` / `wrapIndex` (`ui/src/utils/packShowcase.test.ts`); stories `Pages/ShopPage`:
  - `OnePack`: the details hold the odds and the card list, and Esc closes the dialog before leaving;
  - `DetailsByKey`, `TwoPacks`, `ArrowsAndEnter`, `EnterOnButtonKeepsItsClick`, `NotEnoughGold`, `Showcase`;
  - `CardPreviewInDetails`: the odds bars, the face on hover, and only catalogued names focusable. Closing on pointer leave was checked with a real mouse (Playwright), since user-event's synthetic hover does not close an Ark hover card inside a modal;
  - `BasPackLook`: the shipped art, and the four legendaries fanned out;
  - the earlier opening, price and balance stories.

  `PackTile` and its stories are gone (`WEB-015`'s Enter-on-a-tile is replaced by the page-wide keys).

- **Follow-up the same day (owner):**
  - **New art and a drawn wrapper.** The art is now a full-bleed painting with no packaging (record `data/cards/art/pack_bas_booster.md`, the old one under "Đã thay"). `PackWrapper` draws the wrapper in the UI, on the shelf and in `TornPack`: a clip-path zigzag crimp top and bottom, ridged seal strips, darker sides and a sheen. The selected pack's gold ring became a `drop-shadow`, so it follows the zigzag.
  - **Removed:** the printing rule line under the odds, and the `Thiếu N vàng để mở gói này` line. The disabled `Mở gói` is enough.
  - **Keyboard scrolling:** `↑`/`↓` and PageUp/PageDown now scroll the page, and the details body while they are open. Focus on a tab used to swallow them, which story `DetailsScrollByKeys` showed: it failed with the handler disabled.
  - **Fits one screen:** the pack size followed the window height (`PACK_W`). Reverted the same day (owner: the shrunk pack looked bad): the pack is back to its first size (18rem, at most 70vw; neighbours 9rem), its corners rounded (`rounded="xl"`) and a short window scrolls instead.
## `CRD-009`

**The shipped decks are now one per faction, Rồng, Goblin, Rừng and Hiệp sĩ, built from the current pool.** ~~The shipped decks are stale: both predate factions, spells and traps.~~

Raised 2026-11-28 by the owner ("build sẵn deck bas1"), closed 2026-11-28.

- **Owner decisions (2026-11-28):**
  - remove Aggro and Balanced and build from scratch;
  - Rồng and Goblin first, then Rừng and Hiệp sĩ the same day;
  - fill with mercenaries (no faction) where the faction runs short;
  - avoid copies that brick a hand;
  - matches stay the human against Claude: no self-play.
- **The decks** (`data/decks/dragon.yaml` "Rồng", `goblin.yaml` "Goblin", `forest.yaml` "Rừng", `knight.yaml` "Hiệp sĩ"):
  - Each has 30 cards.
  - Rồng: Dragon Egg walls turn into Whelps; Matriarch fetches more Eggs; Dragon Sanctuary makes an Egg pay Hiến tế 2 alone. 19 Phe Rồng cards, 11 mercenaries.
  - Goblin: a wide cheap board, with Baby Goblin, Scout, Warrior, Drummer and Goblin Axe; Queen then King close. 22 Phe Goblin cards, 8 mercenaries.
  - Rừng: walls (Stone Golem, Dark Elf, Thornbush, Treant) and Wolf Pup; healers (Forest Guardian, Forest Cleric, Forest Rain, Seed of Life) feed Sylvan Sovereign; Binding Roots, Forest Labyrinth and Vine Trap stop attacks. 24 Phe Rừng cards, 6 mercenaries.
  - Hiệp sĩ: cost-free Squire, Knight's Page and Cavalier. A Squire with 2 counters becomes Elite Swordsman or Dark Knight, from the hand or the deck, so both stay in the deck. Knight Commander closes. 19 Phe Hiệp sĩ cards, 11 mercenaries.
- **Anti-brick (my calls):** a card that needs a setup is a single copy:
  - Legendary Dragon (Hiến tế 2);
  - Dragon Heart (needs a Whelp on the field);
  - Dragon Tomb (needs a Dragon in the graveyard);
  - Goblin King (needs a Queen on the field);
  - Goblin Rally (needs an empty field);
  - Goblin Village;
  - Sylvan Sovereign (Hiến tế 2);
  - Forest Rain (only castable below full HP);
  - Binding Roots and Seed of Life;
  - Forest Labyrinth (limited to 1 anyway);
  - Knight Commander (one Elite Swordsman and one Dark Knight sacrificed, never Triệu hồi ĐB);
  - Knighting Ceremony (needs a Squire);
  - Declaration of War;
  - Knight's Shield.
- **Opening-hand odds:** the chance that a 5-card hand holds no monster summonable at once without a cost is 2.1% for Rồng (15 such monsters), 0.6% for Goblin (18), 0.9% for Hiệp sĩ (17) and 0.2% for Rừng (20). Hypergeometric, computed, not played; Celestial Dragonkin is not counted, since it needs a Dragon on the field.
- **Deck strength is unmeasured.** No match has been played with either deck yet. Any claim that one beats the other needs a count of hand-played matches.
- **References moved:**
  - `TestShippedDataLoads` and `TestDeckExpansionOrderUnchanged` (`internal/cards`) now pin `dragon` / `forest` / `goblin` / `knight` and their expansion order;
  - `docs/HowToPlay.md` names the new decks;
  - server tests and UI stories keep their own fixture keys (`aggro`, `balanced`), which never read `data/decks`.

## `CRD-007`

**The BAS pack shows its own art in the shop.** ~~The BAS pack has no art in the shop: its tile shows the default striped back.~~

Raised 2026-11-28 by the owner ("bổ sung art cho series bas1", clarified as the pack's picture in the shop), closed 2026-11-28.

- **No code change.** Packs already took an `image:` (`internal/shop/shop.go`, `GET /api/packs`), and `PackTile` already drew it over the striped back. `data/packs/bas_booster.yaml` now names `pack_bas_booster.webp` (in `data/cards/images/`).
- **The image:** Gemini, the four BAS factions round a rune circle on a foil wrapper. Gemini returned a white margin and its ✦ mark: the mark is removed with ffmpeg `delogo`, and the margin made transparent by a flood fill from the image border through near-white pixels only, so white inside the art stays (the steps are in the record).
- **Where its prompt lives (my call):** `data/cards/art/pack_bas_booster.md`, beside the card records; the art README now names the `pack_<pack_id>.md` convention.
- **The opening animation uses it too:** `TornPack` draws the same `pack.image` for the whole pack and both torn halves, and `ShopPage` passes the pack from `GET /api/packs`, so the art shows from the shop tile through the tear.
- **Left open:** the new series' pack (`CRD-006`).

## `EFX-050`

**A monster can trigger at its owner's turn start (`turn_start`, "Đầu lượt", hook `on_turn_start`, Lua API v28); Goblin Drummer is the first card.** ~~Effects cannot trigger at a phase start.~~

Split from `EFX-039` on 2026-11-27, built 2026-11-28. No spec: the owner's three answers were the design.
- **Owner decisions (2026-11-28):** only the owner's own turn start (not every phase, not the opponent's turn start); the hook has **Cuối lượt's powers** (`draw`, `summon_token`, one-argument `add_counter`, `heal`, `damage`, the getters; no `offer`); ship one card with it, Goblin Drummer (picked over Moss Spirit and Knight Quartermaster).
- **Rules:** monsters only (the loader already refuses a non-spell trigger on a spell or trap). After the draw (a deck-out loss comes first) and before Main 1, for the current player's field units that list it, in slot order; tokens never fire; a unit an earlier hook removed is skipped; game over stops the rest and Main 1 never opens. Events: `effect` (`detail` `turn_start`), then what the hook does. Engine: `turnStart` in `drawPhase`, the optional `engine.TurnStartEffects` (absent = nothing fires, no event), `hookTurnStart` allowed where `hookTurnEnd` is (`AddCounter`, `Heal`, `Damage`; `Draw` and `SummonToken` by their deny lists).
- **Rulings (mine):** the card number is 55 and the Lua API v28, because Vine Trap (`EFX-034`, no 54, v27) merged first; the label "Đầu lượt" and its explain; no `ctx.attacked` (meaningless before Main 1); the theme colour `keyword.turn_start` dawn orange (`#9a4a0a` / `#fdba74`), close to Bất tử's flame orange, easy to change; Goblin Drummer's stats and text are my proposal the owner picked (1/2 common, "Gây 1 sát thương cho đối thủ."); it joins Goblin Rally's id list, which a test pins to every Goblin monster but King and Queen. Art `goblin_drummer.webp` (normal, foil), record `data/cards/art/goblin_drummer.md`.
- Guards: `internal/engine/turn_start_test.go` (order after the draw, Cuối lượt's powers, lethal damage stops Main 1, tokens and the missing interface, deck-out first; mutation-checked), `internal/effects/turn_start_test.go`, `internal/effects/goblin_drummer_test.go`, `TestTurnStartLoadsOnMonsterOnly` and the keyword pins (`internal/cards`), `TestKeywordsEndpoint` (25), `TestGoblinRallyIDsMatchPool`, `TestPromptTurnStart`, the HowToPlay `Keywords` chip list.

## `WEB-020`

**The two continuous-spell UI gaps are closed.** ~~Two continuous-spell UI gaps.~~

Raised 2026-11-28 by the final review of `RUL-015`, closed 2026-11-28.

- **`sideLockName`:** vitest cases now cover the found name, the unlocked side and the fallback. The fallback read "lá Liên tục của đối thủ", wrong on Claude's locked side where the locking card is yours; it is now "lá Liên tục", true on either side. It still runs only if the server is wrong.
- **Detail countdown:** `cardAt` gives a continuous zone the note "Liên tục · còn N lượt" (`continuousNote`, `ui/src/utils/spell.ts`), the same count as the strip's "N lượt" pill; story `Duel/DuelTable` `ContinuousZoneDetail`.

## `RUL-017`

**The continuous-spell loose ends from the `RUL-015` review are closed.** ~~Continuous spells shipped with small loose ends the `RUL-015` review found.~~

Raised 2026-11-28 by the final review of `RUL-015`, closed 2026-11-28. None changed play.

- **Upkeep `cost` event:** it now carries `detail` `"upkeep"` beside `card` and `zone`; a summon cost and `pay_hp` keep `"hp"`. The `EvCost` comment, the agent prompt, CLAUDE.md and the vitest fixture say so. `TestContinuousUpkeepPaysWithCostEvent` and `TestTwoContinuousPayInZoneOrder` assert it.
- **End-phase pause:** `TestContinuousUpkeepOnceAcrossDiscardPause` (a hand over the limit) and `TestContinuousUpkeepOnceAcrossDecisionPause` (a discarded card's Xuống mộ decision, then a second discard) each assert one payment of 3 and `turns_left` 2. Both passed at once: they pin behaviour that was already right.
- **Gust end to end:** `TestGustLiftsForestLabyrinth` (`internal/effects`): seat 1, locked in turn 4, casts the shipped Gust on the Labyrinth, and `to_battle` then lists an attack.
- **`turns: 1`:** kept valid; the `parseContinuous` comment notes that it locks nothing (cast in T, it expires at the End of T). My call: no minimum, since no card uses 1.
- **Stale wording:** the `cardYAML.Text` comment and the "has text but is not …" error now name continuous, `"is an %s spell"` reads "is a %s spell", `docs/TECHNICAL_OVERVIEW.md` lists `continuous`, and the CLAUDE.md TypeEmblem sentence names `LuHourglass` / "Lá Phép Liên tục".

## `EFX-053`

**The equip trigger shipped with small loose ends the `EFX-048` review found.** Raised 2026-11-28 by the final review of `EFX-048` (deferred minors), closed 2026-11-28. None changed play.

- **Messages named the wrong thing.**
  - `on_equip_destroyed` runs under the `on_destroyed` ctx (its permissions), so a refused call logged "… not in on_destroyed". `newCtx` now names `shown` in every refusal: `on_equip_destroyed` for that hook, the hook itself otherwise (`TestOnEquipDestroyedErrorsNameTheHook`, RED then GREEN).
  - The `offer` refusal now lists `on_equip_destroyed` and the `equip_destroyed` trigger (`TestOfferRefusalListsEquipTrigger`, RED then GREEN).
  - A `cast` (or any other) effect on an equip loaded with `trigger "cast" is for equips only`. The check is split: `equip_destroyed` elsewhere reads `is for equips only`, another trigger on an equip reads `is an equip spell and its effects may only use trigger "equip_destroyed", not …`. `TestEquipTriggerValidated` now asserts each case's message (RED then GREEN), and `TestSpellKindValidated`, which pinned the old wrong text for a `cast` equip, was moved to the new one.
- **The hook ran mid-detach.** `leaveField` called `onEquip` while later equips still pointed `EquipTo` at the emptied slot, so a hook that placed a unit there saw it wear them. It now detaches every equip (`EquipTo = -1`) before the first hook, then runs the hooks and destroys in zone order (`TestEquipHookSeesNoLaterEquipOnTheSlot`, RED then GREEN: the placed unit read ATK 3 from a zone-1 equip).
- **Test gaps filled** (each passed at once: the behaviour already shipped):
  - order step 3, the monster's own Bị phá and Xuống mộ after the equip hooks (`TestEquipTriggerBeforeMonsterEffects`);
  - an `offer` from the equip hook opens a public decision for the equip's owner, the equip as its card, and `on_choice` gets trigger `equip_destroyed` and no source unit (`SelfSlot() == -1`; `TestEquipTriggerOfferOpensDecision`). On the way the test first read the choice API's raw `slot` field, which is 0 there and means nothing: the source unit is `src`, read through `SelfSlot`;
  - the token case of `TestSeedOfLifeOnlyOnForest` (a Slime token in slot 0 is never a target);
  - Sylvan Sovereign answering the Seed's heal (`TestSeedOfLifeHealFeedsSovereign`);
  - `equipCall.logLen` is now asserted: the hook runs right after its own `effect` event.

## `EFX-052`

**`attackLocked` answered true at turn 0 for a unit that was never locked.** Raised 2026-11-27 by the final review of `EFX-038`, closed 2026-11-28. `g.turn <= u.AttackLockTurn` was `0 <= 0` in `PhaseSetup`; unreachable (no unit exists before turn 1). Now `u.AttackLockTurn > 0 && g.turn <= u.AttackLockTurn`. `TestAttackLockedNeverAtTurnZero`, RED then GREEN.

## `AGT-012`

**The hidden-card mask and the hand-card guard shipped with small loose ends the `AGT-010`/`AGT-011` review found.** Raised and closed 2026-11-28.

- **The guard could be bypassed.** `cardMismatch` skipped an action id not in `legal`, and the check and `m.Play` took the lock separately, so a summon window answer could move the hand in between. `match.PlayGuarded` now runs the guard under the lock on the view and `legal` at apply time. An id not legal then is refused by `Apply` as before (`TestPlayGuardedRefusesAndChangesNothing`, RED then GREEN). The race itself has no deterministic test.
- **A hidden name was masked inside a longer public name.** Hidden "Slime" turned a public "Baby Slime" into "Baby [lá ẩn]". Public names are now set aside before masking and restored after; a forced card (the one a `set:` sets) is never set aside (`TestMaskCardsKeepsLongerPublicName`, RED then GREEN; the forced tests caught the first version).
- **Short words got through.** The cut went from 4 to 3 letters, so "Pup" (Wolf Pup), "Elf", "Egg", "Axe" and "War" are masked as name words. The 3-letter words in names are exactly those five. `TestMaskHiddenKeepsPublicAndGeneric` changed its "Pup" case accordingly.
- **A weak test.** `TestMaskHiddenOffAfterGameOver` now asserts the name was masked before game over.
- **The agent read its own reasons masked.** `Entry` keeps the raw reason in an unexported field. `seatReason` hands it to the agent's seat: its `History`, `WaitForTurn` events, and the entries `Play`/`PlayGuarded` return to it. The human's `History`, WS entries, `log.jsonl` and the chat prompt stay masked (`TestAgentReadsOwnReasonRaw`, RED then GREEN). `TestMaskHiddenFaceDown` and `TestSetReasonMaskedWithPublicCopy` now read the human's `History` instead of the agent's `Play` result.
- **Dead stoplist entries** `rồng`, `rừng`, `hiệp` were removed: names are ASCII English.
- **Prompt wording:** `hand_idx` ≥ 0, with -1 for actions that use no hand card (`TestPromptHandCard`).
- **`agent/lessons.md`:**
  - item 1 now points at `card`/`name` and the guard;
  - item 3 names Knight's Page instead of Squire;
  - item 12's formula is spelled out;
  - a trailing newline was added (956 words, under the cap).
- **Ruling (mine), no change:** the per-item cost. `MaskHidden` returns before building a view when the text is blank, so a `tool_use` item builds it once, not twice. One regex per name per call stays; it is negligible at a few items per turn.

## `AGT-011`

**The agent played by a stale hand index; its `legal` now names the card and `play` can guard it.** Raised and closed 2026-11-28 (spec `docs/superpowers/specs/2026-11-28-agent-hidden-cards-design.md`, plan `docs/superpowers/plans/2026-11-28-agent-hidden-cards.md`).

- **Measured:** in `runs/20261128-032359`, one tool error (`illegal action: "set:3"`) and one legal but wrong summon: turn 4, `summon:3:1:defense` placed Cavalier where the agent meant Slime. The agent's own lessons note "hand_idx đổi sau mỗi lá chơi/rút".
- **Shipped (MCP only; engine and UI unchanged):**
  - Every action with a `hand_idx` in the agent's `legal` (`wait_for_my_turn`, `get_state`, `legal_actions`, `play`) carries `card` and `name` (`agentAction`, `withCards`).
  - `play` takes an optional `card`. With a hand action, a different card at that index is refused before anything is applied. The error names the card held and the legal ids for the card meant (`cardMismatch`). An action with no hand index ignores it.
  - The prompt says to pick by `card` / `name` and to always pass `card` with `summon:`, `cast:`, `set:` and `discard:`.
- Guards: `TestLegalNamesHandCard`, `TestHumanLegalHasNoCardField` (a regression pin; it passed before the change), `TestPlayCardGuardRefusesMismatch`, `TestPlayCardGuardMatchPlays`, `TestPlayCardGuardIgnoredWithoutHandIdx`, `TestPromptHandCard`.

## `AGT-010`

**The agent named its own hidden cards in text the human reads; the server now masks them.** Raised and closed 2026-11-28 (same spec and plan).

- **Measured:** 3 leaks in 31 turns over the owner's two matches, found by replaying `log.jsonl` against every agent text and reason in `agent-stream.jsonl`:
  - "Mình úp Vine Trap để huỷ đòn đánh của Warrior…" (written before the set);
  - "giữ Archer trong tay";
  - "Cavalier vừa vào sân … thay vì Slime".
  Naming the card the very next `play` uses was not counted.
- **Owner decision:** two layers, a server-side mask and a tighter prompt.
- **Shipped:**
  - `match.MaskHidden` / `maskLocked` (`internal/match/mask.go`) mask hidden full names and distinctive words with `[lá ẩn]`, keeping public names and generic faction words, and stop at game over.
  - `playLocked` masks each reason after `Apply`.
  - `pump` publishes stream items through `maskItem`.
  - The loop section of the prompt now limits the sentences before a `play` to the card that play uses, never a card being set, and says hidden names are masked.
- **Rulings (mine):**
  - Agent text written before its `play` is masked against the state then, so "Mình summon X…" reads "Mình summon [lá ẩn]…" until the summon lands. That is the price of the guarantee; the prompt makes it rare.
  - Own face-down cards are found by side, not by a non-nil hand: an empty hand let a face-down name through, caught by `TestHiddenFaceDownWithEmptyHand`.
  - The deck's contents are not masked (non-goal).
- **Fixed after the final review (one pass, each RED then GREEN):**
  - C1: the card guard's refusal named the agent's hand card ids before " Legal:", which the panel keeps. The details now come after it (`TestPlayCardGuardRefusesMismatch`).
  - C2: `maskItem` kept a `tool_use` input's `card` field, so every guarded `set:` sent the face-down trap's id to the browser. It is now dropped (`TestMaskItemDropsCardGuard`).
  - C1/M3: hidden card ids are masked as whole tokens (`TestMaskCardsIDs`).
  - I1: masking an everyday word that is also a name word pointed at the card ("Vào battle đánh thẳng", 5 times in the two runs, would read "Vào [lá ẩn] đánh thẳng" beside a hidden Battle Mage). Game vocabulary joined the stoplist (`TestMaskCardsKeepsGameWords`).
  - I2: a `set:` reason naming the set card was readable when another copy was public. The set card is now forced (`TestSetReasonMaskedWithPublicCopy`, `TestMaskCardsForcedOverPublic`).
  - I3: the pump wiring had no test. Added `TestPumpMasksHiddenCardsKeepsRawLog`, with `FAKECLAUDE_TEXT` in the fake CLI; it fails with the wiring removed.
  - The deferred minors became `AGT-012`.
- Guards: `TestMaskHiddenHandNamesAndWords`, `TestMaskHiddenKeepsPublicAndGeneric`, `TestMaskHiddenFaceDown`, `TestMaskHiddenOffAfterGameOver`, `TestHiddenFaceDownWithEmptyHand`, `TestMaskItemText`, `TestMaskItemToolUseReason`, `TestPromptHiddenCards`, `TestChatPromptMasksAgentReason`.

## `AGT-002`

**The `AGT-001` template fix, measured: the agent no longer calls a non-existent `end_turn` tool.** Raised 2026-11-19, closed 2026-11-28.

- **Baseline (2026-11-19, E2E 1):** 5 calls to `mcp__cardfight__end_turn`, a tool that does not exist, in 8 turns.
- **Measured (2026-11-28):** the owner's two real matches, `runs/20261128-032359` (12 turns, won by the agent) and `runs/20261128-033522` (19 turns, lost). Counted from the `tool_use` blocks of `agent-stream.jsonl`: every call names a real tool (`wait_for_my_turn` 15 + 18, `play` 30 + 26, `submit_lessons` 2 + 2, `get_history` 1 + 1). **0 calls to a non-existent tool in 31 turns.** Target met.
- **What the count found instead:** one tool error, `illegal action: "set:3"` (match 1), and one legal but wrong summon (match 1, turn 4: `summon:3:1:defense` placed Cavalier where the agent meant Slime). Both are stale hand indexes, filed as `AGT-011`. The same two matches showed the agent naming its own hidden cards, filed as `AGT-010`.

## `EFX-054`

**Cancelled attacks shipped with small loose ends the `EFX-034` review found.** Raised 2026-11-28 by the final review of `EFX-034` (deferred minors), closed 2026-11-28. None changed play: Vine Trap returns a fixed result.

- **An empty redirect voided a cancel.** `triggerResult` (`internal/effects/sandbox.go`) refused `{cancel = true, redirect = {}}`, because `intArray` returns a non-nil empty slice, while `{cancel = true, attacker_atk = 0}` was accepted. A script building its redirect list conditionally would have lost its cancel and spent the trap for nothing. Fixed: only a non-empty redirect voids a cancel, and a cancel then carries no redirect (`TestOnTriggerResult`, RED then GREEN).
- **No agent-view test.** Added `TestVineTrapCancelInAgentView` (`internal/mcpserver/vine_trap_test.go`): the agent sets Vine Trap, fires it through `play`, the result carries `attack_cancel` and no `attack`, and `get_state` shows the human's Raider in defense, `attacked`, with the agent's HP untouched. It passed at once: it fills a coverage gap, the behaviour already shipped with `EFX-034`. `trapGame` became `trapGameWith(trapID, ...)` to share the setup.
- **The banter chat never saw the attack.** `internal/chat/prompt.go` had no line for `declare`, `trap` or `attack_cancel`, so with Vine Trap the chat Claude saw no trace of the attack. Added the three verbs; all three events are public in the human's view (a fired trap is revealed). `TestDescribeTrapEvents`, RED then GREEN.

## `EFX-048`

**An equip can carry the trigger Khi quái được gắn bị phá, which runs when its monster is destroyed. Seed of Life ships.** ~~An equip cannot carry a trigger: nothing fires when the equipped monster is destroyed.~~

Raised 2026-11-27 for Hạt giống sự sống (`EFX-034`), closed 2026-11-28. Spec `docs/superpowers/specs/2026-11-28-equip-trigger-design.md`, plan `docs/superpowers/plans/2026-11-28-equip-trigger.md`.

- **Owner answers ("duyệt", 2026-11-28, on the design in chat):**
  - a new keyword, `equip_destroyed` = "Khi quái được gắn bị phá", rather than reusing "Bị phá", which on an equip would read as "when this card is destroyed";
  - it fires only through `g.destroy`: battle, Tự huỷ, Goblin Trap's destroy;
  - it never fires on a Bất tử save, Hiến tế, Thu hồi or a return to hand, the equip leaving alone, or after game over;
  - order: the monster's destroy → the equip's effect → the equip to the graveyard → the monster's Bị phá and Xuống mộ;
  - an equip with an effect may grant no stat;
  - the card is named Seed of Life / Hạt Giống Sự Sống.

  The owner supplied the art the same day, and Gemini's ✦ mark was cropped out.
- **What shipped (Lua API v26):**
  - the keyword, with the colour token `keyword.equip_destroyed`;
  - the loader rules;
  - `engine.EquipEffects` and `leaveField`'s `onEquip` callback, used only by `destroy` (`fireEquipDestroyed`);
  - the Lua hook `on_equip_destroyed`;
  - Seed of Life (no 53, `ctx.heal(4)`);
  - the prompt line, the rules text, and the UI fixture and colour.
- **My rulings:**
  - The engine reuses the Bị phá API kind (`hookDestroyed`, trigger `equip_destroyed`, no source unit), and the runner builds the Lua ctx under the `on_destroyed` name. Permissions therefore equal `on_destroyed`'s by construction, and no list can drift. The cost: a refused call names `on_destroyed` in its error.
  - The in-game tests use Elf Archer as the wearer. Wolf Pup's own private Bị phá decision would interleave with the equip's effect.
- **Fixed after the final review:** the effect body hid the card's `text`, so "Chỉ gắn cho quái Phe Rừng." showed nowhere in the UI. `GET /api/cards` now serves an equip's `equip` data, the catalog's `cardOf` keeps it, and `equipLimitLine` prints the limit from `equip.faction` before the effect. Guards: `TestAPICardsEquipData`, the `rulesLines` and `cardOf` vitest cases, story `Card/RulesText` `EquipTrigger`. The review's minors became `EFX-053`.
- **Guards:**
  - `internal/cards/equip_trigger_test.go`, `internal/engine/equip_trigger_test.go`, `internal/effects/equip_trigger_test.go` and `internal/effects/seed_of_life_test.go`;
  - `TestPromptEquipDestroyed`;
  - the `rulesLines` case;
  - stories `Card/RulesText` `EquipTrigger` and the HowToPlay `Keywords` chip list.

## `WEB-019`

**`CounterPills`' doc comment names all three pills the row draws.** ~~`CounterPills`' doc comment is stale: it says the row draws nothing without counters.~~

Raised 2026-11-27 by the final review of `EFX-038`, closed 2026-11-28.

- **What was wrong:** the row has drawn the `+N lượt đánh` pill since `EFX-019`, and the `Bị trói` pill since `EFX-038`. The `Bị trói` pill also covers the side lock of `RUL-015`. The comment still said the row "draws nothing without counters".
- **The fix:** the comment now lists the counter pills, "+N lượt đánh" and "Bị trói", and says the row draws nothing only when all three are absent. Wording only, no behaviour change, so no test.

## `RUL-015`

**Continuous spells (Liên tục) ship: a Phép/Bẫy zone, a lifetime in the owner's turns, an HP upkeep and the side attack lock. Forest Labyrinth ships with them.** ~~There are no continuous spells: a spell is instant, equip or environment.~~

Raised 2026-11-27 by the owner, who borrowed Yu-Gi-Oh!'s "continuous" kind of spell (concept only; never its cards or texts). Closed 2026-11-27 together with the side half of `EFX-046`. Spec `docs/superpowers/specs/2026-11-27-continuous-spells-design.md`, plan `docs/superpowers/plans/2026-11-27-continuous-spells.md`.

- **Owner decisions (2026-11-27, before the design):**
  - **How turns count.** The owner's own turns count, the cast turn included. At each own End phase the card pays the upkeep, then ticks down by 1; at 0 it goes to the graveyard. Cast in turn T with 3 turns, it pays at the End of T, T+2 and T+4 (9 HP in all) and locks the opponent's turns T+1 and T+3.
  - **An upkeep that cannot be paid.** When HP ≤ the upkeep, the card is destroyed and no HP is lost.
  - **Mê cung's numbers.** Upkeep 3 HP and at most 1 copy per deck. At 2 HP, and not counting the cast turn, it locked 3 enemy turns for 6 HP. Healing (Mưa rừng, Tu sĩ rừng) refunded that almost at once while Thần rừng turned the heals into damage, so the owner chose 3 HP and the copy limit together.
  - **Removal.** Only Gió lốc (Gust) and Làng goblin's destroy branch can remove it early.
- **Owner answers to the design ("duyệt", 2026-11-27):**
  - data, not a script;
  - the name Forest Labyrinth / Mê Cung Rừng Rậm;
  - an hourglass emblem;
  - the upkeep paid after the Cuối lượt effects, before the discard.

  The owner supplied the art the same day. Gemini's ✦ mark was cropped out of the bottom 152px.
- **What shipped:**
  - `spell: continuous` with `continuous: {turns, upkeep_hp?, lock_opponent_attacks}` and `text`;
  - `cast:<h>` into the lowest free zone (`EquipTo: -1`, `turns_left`);
  - `attacksLocked` read live by `attackActions` and the views (`attacks_locked`);
  - `continuousUpkeep` in the End phase: a `cost` event with card and zone, `destroy` with detail `upkeep` / `expired`;
  - `data/limits.yaml` gets its first entry;
  - the agent prompt, the UI (emblem, "N lượt" pill, "Bị trói" across the locked side, three log lines) and the rules text.
- **My rulings:**
  - **Lasting effect:** `lock_opponent_attacks: true` is required, being the only lasting effect today. A continuous spell with no lasting effect would do nothing.
  - **The lock and other actions:** the side lock leaves `to_battle`, stance changes and activations legal, as the per-unit lock does.
  - **Naming the lock in the UI:** the client names the first locking spell on the other side (`sideLockName`), with a generic fallback.
  - **Order with several spells:** zone order. One upkeep can starve the next.
- **Fixed after the final review:** the deck builder used 3 for every card because the server did not expose `data/limits.yaml`. With `forest_labyrinth: 1` that let a player build a deck the server refused on save. `GET /api/cards` now serves `limit` (`Config.Limits`), and the builder reads it (`catalogLimit`). Guards: `TestAPICardsLimit`, story `Decks/DeckEditor` `CapByServerLimit`. The review's minors became `RUL-017`, `WEB-020` and `AGT-009`.
- **Seen on the way:** on this machine Python's `write_text` writes CRLF. The repo is `eol=lf`, and the prompt tests read `claude.md.tmpl` from disk, so one broke until the file was written back with LF. The index was never affected.
- **Guards:**
  - `internal/cards/continuous_test.go` and `internal/engine/continuous_test.go`;
  - `internal/effects/forest_labyrinth_test.go`;
  - `TestContinuousLockInAgentView` and `TestPromptContinuousSpells`;
  - the vitest `describeEvent` and `spell` cases;
  - stories `Board/SpellZone` `Continuous`, `Board/FieldRow` `SideLocked`, `Pages/DuelPage` `ForestLabyrinthLifecycle`, and `Card/CardTypeFrames`.

## `EFX-046`

**A "cannot attack" lock exists for one unit and for a whole side.** ~~Nothing can stop a monster from attacking: attack legality reads only stance, `Attacked` and `ExtraAttacks`.~~

Raised 2026-11-27 for Rễ quấn and Mê cung rừng rậm (`EFX-034`), closed 2026-11-27.

- **Per unit:** shipped with `EFX-038` (record above): `Unit.AttackLockTurn`, `attack_locked`, the `lock` event, Binding Roots.
- **Per side:** shipped with `RUL-015` (record above): `attacksLocked`, `attacks_locked`, Forest Labyrinth.
- **How both work:** only through `LegalActions`, so the UI and MCP read `legal`, and the agent prompt explains both.

## `EFX-038`

**Effects can read the opponent's field and lock a picked opponent monster out of attacking. Binding Roots ships.** ~~Effects cannot target a picked or opposing card.~~

Split from `EFX-036` on 2026-11-26, closed 2026-11-27. It closes together with the per-unit half of `EFX-046`. Spec `docs/superpowers/specs/2026-11-27-binding-roots-design.md`, plan `docs/superpowers/plans/2026-11-27-binding-roots.md`.

- **Owner answers (2026-11-27):**
  - "B": build the targeting, the per-unit attack lock and the card Rễ quấn together, so a playable card ships. `EFX-038` alone would have shipped only a read with no action on the picked unit.
  - "duyệt": the spec was approved, including that a locked unit keeps its activations. A locked Battle Mage still deals its 2 damage. A locked Dark Knight may still pay 2 HP for an extra attack it cannot use, and the prompt warns the agent.
  - The owner supplied the art the same day.
- **What shipped (Lua API v21):**
  - `ctx.opp_field()`: the opponent's units, public, in the same hooks as `own_field()`.
  - `attack_locked` on every entry of both field reads.
  - `ctx.lock_attack(slot)`: only in a cast's `on_choice`, and only on an opponent unit.
  - `Unit.AttackLockTurn = turn + 1`. It is read by `attackActions` and the views (`attack_locked`).
  - Event `lock`.
  - The "Bị trói" pill, the detail note and the log line.
  - The agent prompt's **Bị trói** paragraph.
  - The rules text in `HowToPlay.md` and `HowToPlayDialog`.
- **The lock:**
  - **Scope:** it blocks every attack: monster targets, direct, Bay's direct and `ExtraAttacks`. A stance change and activations stay legal.
  - **Duration:** it expires by itself after the opponent's next turn, because turns count per player turn. Nothing resets it.
  - **Lifetime:** it belongs to the `*Unit`. Any leave drops it, and a Bất tử save keeps it.
- **Card:** `binding_roots`, no 47, Binding Roots / Rễ Quấn, rare instant spell, Phe Rừng. The text is the owner's: "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ." Art `binding_roots.webp` on `normal` + `foil`, record `data/cards/art/binding_roots.md`. The image was converted with `ffmpeg` (libwebp), because this machine has no `cwebp`.
- **My rulings:**
  - **API:** the script picks and the engine locks, the Gust / Dragon Heart pattern. An engine-built target step was rejected: a second decision mechanism that no other card needs yet.
  - **Gate and options:** `can_cast` needs one unlocked opponent unit. The pick lists unlocked units only and has no skip.
  - **Targets:** tokens and defence-stance monsters are valid. Khiêu khích does not limit the pick.
  - **"Bị nhắm đến":** effect targeting never counts as it.
  - **Name:** the English name avoids an existing game's spell name.
  - **Log line:** it names no owner, like `protect` / `return`.
- **Left open:** the side lock (Mê cung rừng rậm) stays in `EFX-046` and needs `RUL-015`. Other actions on an opponent unit (destroy, return, stance change) wait for a card that needs them. The final review's deferred minors became `EFX-051` (three lock tests), `EFX-052` (`attackLocked` at turn 0) and `WEB-019` (a stale `CounterPills` comment).
- **Fixed after the final review:** the slot and detail text said "đến hết lượt tới", which is wrong during the locked turn itself. It now reads "cho đến khi lượt của chủ nó kết thúc", which holds in both turns, and the agent prompt says the same. A reviewer's estimate that the pills overflow the slot was measured with story `AttackLockedCrowded` and did not hold; the story stays as a guard.
- **Seen on the way:** story `Duel/EffectsLayer` `TrapSet` failed in every isolated run on this machine, with this branch's `ui/src` and with the base commit's. It passed once inside a full `vitest run`. That makes it a pre-existing timing flake, not part of this work.
- **Guards:**
  - `internal/engine/attack_lock_test.go`, `internal/effects/lock_api_test.go` and `internal/effects/binding_roots_test.go`;
  - `TestBindingRootsLockInAgentView` (`internal/mcpserver`) and `TestPromptBindingRoots` (`internal/agent`);
  - the vitest `lock` case;
  - stories `Board/FieldRow` `AttackLocked` and `Pages/DuelPage` `BindingRootsLock`.

## `RUL-012`

**Trap cards, first cut: set face down, hidden from the opponent, fire through a private response window on an attack declared on the owner (Lua API v17).**

Raised 2026-11-26 by the owner, closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-trap-cards-design.md`. It ships with one card, Ancient Oath (Lời Thề Cổ Xưa, no 35 after Knight's Shield took 34 in `EFX-047`, rare, Rồng).
- **What shipped:** `type: trap` with exactly one `attacked` effect ("Khi bị tấn công"); action `set:<hand>` (Main 1 / Main 2, a free Phép/Bẫy zone); hidden face-down zones; a private `window: "trap"` decision (`trap:<zone>` / `skip`) that pauses the attack after a `declare` event; the `trap` event, the graveyard with no `destroy` / `discard`, and the attack resuming with `attacker_mod`; the 45 s human timeout in `internal/match`; Lua hooks `can_trigger` / `on_trigger`, `ctx.event` and `face_down` in `spell_cards()`; agent prompt, `play` description, UI (Úp, face-down strips, dialog with countdown, hint, log lines).
- **Owner decisions (2026-11-27):** (1) the window opens only when a set trap can fire, so the opponent can read the pause as "a set card fits this attack" and the owner accepted that; (2) a human trap window answers `Bỏ qua` after 45 s (the `EFX-040` ruling), the agent seat has no timeout (`AGT-006`); (3) the proving card is Ancient Oath only, the other faction traps stay with their items; (4) a trap never fires in the turn it was set; the name Ancient Oath / Lời Thề Cổ Xưa was approved too.
- **My rulings:** `set:<hand>` takes the lowest free zone instead of `set:<hand>:<zone>` (the zone has no rules meaning and it spares the UI and the agent a step); the trigger id is `attacked`, label "Khi bị tấn công"; the card text is my wording of the owner's sentence; `ctx.spell_cards()` lists a face-down card with a blank id and name for **both** sides (it feeds public decisions, Gust labels it "Lá úp (ô N)"); the engine builds the window options itself (a script offers nothing); `Event.TargetSlot` carries the target slot on `declare` (deep-copied, `TestDeclareEventCopiesTargetSlot`); the timeout's write errors go to `slog`, not a return value nobody reads.
- **Rejected:** a response window whenever any trap is set (leaks less, but freezes every attack for 45 s); chains and several traps per attack (first cut); a timer inside the engine (it stays clock-free, the match owns the timer).
- **Left open:** other trigger events (summon, spell cast: `EFX-039`), chains, traps that cancel or redirect an attack or change a stance (the hooks are read-only), a timeout for decisions other than the trap window (`EFX-040`), and the other faction traps (`EFX-033`..`EFX-035`).
- Guards: `internal/engine/trap_test.go` (set, hidden, window, fire, skip, resume, no leak), `internal/effects/trap_test.go`, `internal/effects/ancient_oath_test.go`, `internal/cards/trap_test.go`, `internal/mcpserver/trap_test.go` (`TestTrapFaceDownNoLeakToAgent`, `TestAgentAnswersTrapWindowThroughMCP`, `TestGustLabelsFaceDownTrapWithoutName`), `internal/match/trap_timeout_test.go`, `internal/server/trap_deadline_test.go` (`TestStateDecisionDeadline`), `TestPromptTraps` (`internal/agent`), stories `Duel/DecisionDialog` `TrapWindow`, `Duel/EffectsLayer` and `Pages/DuelPage` trap stories.

## `RUL-013`

**Keyword Bay: a flying monster may attack the opponent's HP directly even while they have monsters, never past Khiêu khích; Celestial Dragonkin ships.**

Raised 2026-11-27 for Thiên long nhân (`EFX-032`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-flying-design.md`.
- **Owner answers (2026-11-27):** the card is named Celestial Dragonkin (`Thiên Long Nhân`); build the card together with the rule; balance stays 3/3 with Hiện diện (Phe Rồng), per the earlier owner note.
- **What shipped:** card data `flying: true` (monsters only; a token, spell or trap with it is a load error), live keyword `flying` "Bay" with the `keyword.flying` colour token, the `/api/cards` field, the `Bay` chip after Khiêu khích, and the attack listing: a Bay attacker gets `attack:<i>:direct` when the defender has monsters and no taunt monster. The direct attack uses the existing direct path (damage = effective ATK, Thu hồi as today, Tiêu diệt never fires).
- **Card:** `celestial_dragonkin`, no 44 (39 at first; the five ready cards took 39-43 first), 3/3, rare, Rồng, `cost: {presence: {faction: dragon}}`, no effects, no script; printings `normal` and `foil`, art `celestial_dragonkin.webp` on both (owner's Gemini image, added 2026-11-27; record `data/cards/art/celestial_dragonkin.md`).
- **My rulings:** the direct attack is an extra option listed after the monster targets (it never replaces them); an equip-granted taunt (`EFX-047`) caps Bay like a printed one; Ancient Oath's gate needs a target, so it does not fire on a direct attack.
- **Agent prompt and rules text:** a **Bay** bullet and a Celestial Dragonkin line in `claude.md.tmpl`; `HowToPlay.md` and `HowToPlayDialog.tsx` carry the same rule and keyword line.
- **Guards:** `internal/engine/flying_test.go`, `TestFlyingParsed`, the keyword pins, the `/api/cards` flying assertions, `TestCelestialDragonkinData`, `TestCelestialDragonkinInGame`, `TestPromptFlying`.

## `EFX-037`

**Lua calls are bounded by a VM instruction budget, not a 50 ms wall-clock deadline.** ~~Effect and engine tests fail under heavy machine load: the 50 ms per-call Lua deadline expires and the effect is dropped.~~

Raised 2026-11-26 while closing `WEB-004` (a change that touched no effect code). Measured on the owner's machine with other sessions running `tsc -b`: `go test ./cmd/... ./internal/... -race` failed 10 tests at load average ~68 (`TestSlimeOffersAndSummons`, `TestDragonEggSteps`, `TestInfiniteLoopCutByDeadline`, `TestDarkKnightExtraAttack`, ...) and 1 test at ~47 (`TestEliteAuraOthers`); each passed when rerun alone. The same deadline runs in a real match, so a starved server dropped an effect.
Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-lua-instruction-budget-design.md`). gopher-lua's `mainLoopWithContext` polls `L.ctx.Done()` once before every VM instruction, in a `select` with a `default`; nested Lua calls and `pcall` re-enter the same loop through `L.mainLoop`, and nothing in gopher-lua watches the context on another goroutine (only the unopened `channel` library reads `Done()`). So a context whose `Done()` counts calls is an exact instruction counter.
- `budgetContext` (`internal/effects/budget.go`): `instructionBudget = 1_000_000`, per call and for the top-level run at load (the top level and the hook of one call share it). It returns an open channel until the count exceeds the budget, then a closed one, and `Err()` is `effects: instruction budget exceeded`. It wraps a parent context carrying the wall-clock backstop. The shipped scripts use a few thousand instructions at most. The same script stops at the same instruction on any machine.
- `callTimeout` goes from 50 ms to **1 s** and is only a backstop. ⚠️ Neither bound cuts one long builtin call (`string.rep`, pattern functions, `table.sort`): unchanged, already in the threat model.
- Extra `Done()` callers only make the budget stricter, never looser. The counter is atomic.
- Tests: `TestInfiniteLoopCutByDeadline` (both loops stop by the budget error, well under the backstop), `TestBudgetStopPointDeterministic` (same stop point on three runs), `TestBudgetUnderCompletes` (200,000 iterations finish; 5,000,000 and a loop inside `pcall` are cut), `TestBudgetContextCounts`, `TestLoadTopLevelBounded`.
- Mutation: setting `instructionBudget` to `1 << 60` fails all four budget tests and both loop cases (they only stop at the 1 s backstop); reverted by editing back.

## `EFX-036`

**Closed 2026-11-26 as an umbrella: the effect-API gaps it tracked are split into `EFX-038`, `EFX-039` and `EFX-040`.** ~~Effects cannot target a picked or opposing card, cannot trigger on a summon or at a phase start, and a pending decision never times out.~~

Raised 2026-11-26 when `EFX-002` was closed as an umbrella: these were the parts of its "Remaining" list that no other code covers (chains and the response window are `RUL-012`). Nothing was built or measured.
**Split 2026-11-26 (owner: split first, build each part only when taken on):** targeting a picked or opposing card is `EFX-038`; summon and phase-start triggers are `EFX-039`; the decision timeout is `EFX-040`, with its shape decided: 45 s, auto `Bỏ qua`, human seat only (the agent has its own per-turn timeout). Open question kept in `EFX-040`: a decision with no `Bỏ qua` option (Dark Elf's slot step, the stance steps) takes its first option, or never times out.

## `EFX-002`

**Closed 2026-11-26 as an umbrella: the effect work it tracked is split into its own codes.** ~~Only one card has an effect, and Spell/Trap card types do not exist.~~ By the close, ten cards carried a script.

Raised 2026-11-19 out of spec section 10. `EFX-001` shipped the first effect: Goblin Scout's "when destroyed: draw 1" (`on_destroyed`, `ctx.draw`).
**Choices shipped 2026-11-22** (spec `docs/superpowers/specs/2026-11-22-slime-choice-effect-design.md`, plan `docs/superpowers/plans/2026-11-22-slime-choice-effect.md`): Slime's "when destroyed: may summon a Slime con token" runs through engine-owned pending decisions (`ctx.offer`, `choice_options`, `on_choice`, `ctx.free_slots`, `ctx.summon_token`; Lua API v2). While one is open only its decider acts (`choose:<id>`, `view.actor`), on either seat's turn; decisions are public. The human answers in a dialog that waits for the replay, the agent through `play`. Tokens vanish when destroyed.
Token cards (data, art, frame) shipped 2026-11-22.
Remaining: Spell/Trap card types, chains and response windows, costs, effects that target (the opponent's cards or a picked card), more triggers (summon, phase start/end, attack), and decision timeouts.
**Split 2026-11-26 (owner):** Spell is now `RUL-011` (phase 1) and Trap is `RUL-012` (phase 2, with the response window). The faction (Phe) tag is `CRD-005`. The per-faction plans are `EFX-032` (Rồng), `EFX-033` (Goblin), `EFX-034` (Rừng) and `EFX-035` (Hiệp sĩ). This entry keeps only the leftovers: effects that target an opponent's card, more triggers, and decision timeouts.

**Design note for Spell/Trap.** Reference: YGOPro's model (ocgcore embeds Lua; each card script registers Effect objects in `initial_effect` with type, trigger code such as `EVENT_DESTROYED`, condition, cost, target and operation, and the core runs a chain with forced/optional triggers and response windows). Today's model is simpler: one hook function per trigger (`on_destroyed(ctx)`), called directly, no chain. Moving to registered effect objects plus an engine-side chain queue is the expected path once effects need choices, responses or costs. Learn from the structure only; never copy YGOPro scripts or code.
**Owner decision (2026-11-22): keep a fresh Lua state per effect call**, not one per match (YGOPro's way). Scripts stay stateless; any effect state that must last across calls (once-per-turn flags, counters) is stored by the engine and exposed through the host API. This keeps calls isolated (nothing leaks between them), replay from the seed exact and hidden information out of script memory.
**Closed 2026-11-26 (owner: "đóng mã").** What was left of "Remaining" now lives under its own codes: Spell `RUL-011`, Trap with chains and the response window `RUL-012`, the faction tag `CRD-005`, the faction plans `EFX-032`..`EFX-035`, and the effect-API gaps (targeting, summon / phase triggers, decision timeouts) `EFX-036`. Two "Remaining" triggers had already shipped: attack (`on_attack`, `EFX-019`) and turn end (`on_turn_end`, `EFX-011`). The Spell/Trap design note and the fresh-Lua-state decision above stay here as the record.

## `RUL-002`

**Closed 2026-11-26 as an umbrella: each rule got its own code when taken on.** ~~The rule set starts minimal and is to be extended gradually.~~

Raised 2026-11-19 out of spec section 10. Each added rule gets its own code when it is taken on.
**Closed 2026-11-26 (owner: "đóng mã").** The entry held no work of its own; the rules it anticipated shipped or are open under their own codes (`RUL-003`..`RUL-012`). A new rule takes a new `RUL` code.

## `EFX-024`

**No effect could restore HP: the Lua API had `pay_hp` but nothing that heals.**

Raised 2026-11-26 by the owner, who wanted effects that heal at a cost (`EFX-025`, `EFX-026`). Read from the code: the sandbox exposed no heal; the engine had `damage` and `PayHP` only.
Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-heal-design.md`, plan `docs/superpowers/plans/2026-11-26-heal.md`). Owner decisions:
- **HP is capped at `Ruleset.StartHP` (30)**, read from the Ruleset, never hard-coded; healing never goes above it, so it cannot drag a match on forever.
- **Heal is allowed in every acting hook** (`on_destroyed`, `on_graveyard`, `on_kill`, `on_turn_end`, `on_activate`, `on_choice`), not only `on_activate` / `on_choice` as the first draft said; the read-only hooks (`choice_options`, `can_activate`, `on_field`, `on_attack`) raise.
- **`ctx.max_hp()` was added** (read-only, every hook) so a script can see the cap, for example a `can_activate` that refuses at full HP (the `EFX-025` proposal).
- Heal restores the card owner's HP only, never the opponent's.

**Owner decision on battle order (2026-11-26, supersedes the earlier controller ruling that Bị phá / Xuống mộ run before the battle damage):** in a battle, the HP damage is computed and applied first, then the destroyed monsters' Bị phá and Xuống mộ effects run. `resolveAttack` now calls `damage` before `battleDestroy` (diff > 0: damage, destroy, Tiêu diệt; diff < 0: damage, destroy; a tie deals no damage). If the damage ends the game, the destroyed card still leaves the field and reaches the graveyard (`destroy` event), but its Bị phá / Xuống mộ do not run (the existing `!g.over` gates), so a heal from them never saves a player from a lethal battle. Bất tử is unchanged (a saved defender: damage applies, no destroy). A heal in `on_choice` of a decision such an effect offered still runs after the battle has resolved. `TestBattleDamageBeforeBiPhaHealLethal`, `TestBattleDamageBeforeBiPhaHealSurvives` (defender side), `TestBattleDamageBeforeAttackerBiPhaHeal`, `TestBattleDamageBeforeAttackerXuongMoHeal`, `TestBattleDamageBeforeAttackerHealLethal` (attacker side) and `TestBattleDamageBeforeDestroyEvents` pin it; `TestAttackModEvents` and `TestDecisionOpensAfterAttackResolves` were updated to the new event order.

Shipped: Lua API v8 (`ctx.heal(n)`, `n` 1-99, returns the HP gained; `ctx.max_hp()`); `effectAPI.Heal` / `MaxHP` and `Game.MaxHP`; event `heal` (player = owner, card, `amount` = HP gained), emitted only when the gain is above 0 and public in every view; it is not negative damage, so `damage`, `hp_zero`, Bất tử and game over never see it. The agent prompt explains the event, the owner-only rule, the battle order and the cap (`{{.StartHP}}`, `TestPromptHeal`). UI: a log line (`log.heal`), a "+N" rising from the HP box (`stat.heal`, also under reduced motion), the rules guide text, and the story `OpponentHealReplay`. Still open: the cards that use it, `EFX-025` and `EFX-026`.

## `CRD-004`

**`undying: -1` failed to load with "undying -1 out of range 1-9", but 0 is valid (it means no Bất tử).**

Raised 2026-11-26 in the final review of `EFX-012`. Cosmetic: the value was refused correctly; only the message was misleading.
Closed 2026-11-26: the load error now reads `undying -1 out of range 0-9 (0 = none)`, matching the accepted range. `TestUndyingParsed` asserts the new wording for both `-1` and `10`.

## `CRD-005`

**Cards had no faction (Phe), so a deck theme existed only through name matching ("Goblin" in the name).**

Raised 2026-11-26 by the owner, after counting how many distinct decks the pool allows (21 cards, a deck needs at least 10 distinct ones, so the four themed decks would share about half their cards). The owner first called a deck theme an archetype (the Yu-Gi-Oh! term), then named it **Phe** (faction): "Tộc" fits races only, Hiệp sĩ is a calling. It is `faction` in code and data, never "archetype". Only the idea of a deck theme was borrowed; never copy that game's card names, texts or art.
Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-faction-design.md`, plan `docs/superpowers/plans/2026-11-26-faction.md`). Owner decisions:
- **Membership:** Rồng: Dragon Egg, Dragon Whelp, Legendary Dragon. Goblin: Goblin Scout, Goblin Warrior, Goblin Queen, Goblin King. Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup. Hiệp sĩ: Squire, Elite Swordsman, Dark Knight. No faction: Slime, Shadow Assassin, Battle Mage, Ancient Guardian, Phoenix Warrior; a later faction may take some in.
- **No "Đánh thuê" concept (2026-11-26):** a card with no faction simply has none. "Đánh thuê" was only a temporary word and is gone from the game, UI, agent prompt and docs: no `Phe:` line, no label and no filter option for a card without a faction; the `Phe` filter lists `Tất cả` plus the API's factions only.
- **One faction per card:** a single value, never a list. Tokens have none.
- **Series theme:** the first series (`BAS`) is a Fantasy World; its display name is now "Thế giới Huyền ảo" (code `BAS` stays). Every faction, card and spell in it must fit that world.
- **No tag on the card face, only the detail panels.** Two face placements were built (a tag on the face, then a smaller one under the name) and reverted; the faction shows as a `Phe:` line (`FactionLine`) in every detail panel and as a `Phe` filter in the catalog and the deck builder.

Shipped: the card-data field `faction` (`engine.Factions`, `cards.LiveFactions`, load errors for an unknown id or a token with one); `GET /api/factions`; `faction` in `GET /api/cards`, the views and MCP; a `faction` key in Hiện diện, `sacrifice_match`, `count_own_field` and `hand_cards` (exactly one of name/contains/faction; faction match = same faction, tokens never match); cost labels `Phe X`; Goblin King now counts `faction = "goblin"` and Goblin Queen costs `Hiến tế (1 Phe Goblin)`; the agent prompt lists the factions from `engine.Factions`; the rules guide (`docs/HowToPlay.md` and `HowToPlayDialog`) has a Phe section.

## `EFX-022`

**Elf Archer (3/1, common) had no effect.** Its DEF 1 dies to almost anything, so the effect had to reward attacking.

Raised 2026-11-26 by the owner, who asked for proposals and no code; the card came in with `CRD-003`. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-elves-design.md`, plan `docs/superpowers/plans/2026-11-26-elves.md`). Owner decisions:
- **Option A:** "Khi tấn công: quái bị tấn công -3 DEF trong trận này." Rejected, so they are not raised again: B (Trên sân +1 ATK per other "Elf") and C (a Tầm xa rule, engine + keyword work, too much for a common card).
- Built with Lua only: `on_attack` returns `{ target_def = -3 }`, the Dark Knight pattern (`data/cards/effects/elf_archer.lua`).

Controller notes, so they are not misread as bugs:
- It matters only against a monster in defense; an attack-stance target fights on ATK alone and a DEF 1 Archer still dies.
- A win over a defense-stance monster still deals ATK-DEF to its owner, with DEF already reduced by the 3.

Shipped: the script, the `basic.yaml` effect text (`TestElfArcherTextMatchesData`), the agent prompt (`TestPromptElves`), the rules guide (`docs/HowToPlay.md` + `HowToPlayDialog`). Guards: `TestElfArcherBreaksDefenseWall`, `TestElfArcherNoEffectOnAttackStance`.

## `EFX-023`

**Dark Elf (2/5, common) had no effect, and no API could bring back the very graveyard card that was activated.** `ctx.summon_card("grave", id, ...)` takes the oldest copy with that id, so with several copies in the graveyard it would move another one than the one the player activated.

Raised 2026-11-26 by the owner, who asked for proposals and no code; the card came in with `CRD-003`. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-elves-design.md`, plan `docs/superpowers/plans/2026-11-26-elves.md`). Owner decisions:
- **Option A:** "Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ." Rejected: B (Bị phá, the opponent loses 2 HP; needs a new damage API) and C (Trên sân +1 ATK for other Elves; `others` has no name filter).
- **`ctx.summon_self(slot, stance)` was added (Lua API v9)** instead of reusing `summon_card`, so exactly the activated card moves. Allowed in `on_activate` as `from_graveyard` and in `on_choice` of a decision that activation offered; a script error elsewhere. The engine tracks the card across graveyard shifts (`dropGraveMark`) and refuses when it already left. Placement is Triệu hồi ĐB; the `summon` event carries `from: "grave"`, no shuffle.
- **One free slot summons directly**, with no decision; several free slots open a public slot decision with no skip, since the cost is already paid (the free slots are public, so dropping the offer when the field filled reveals nothing).
- **Both spams are legal by design and pinned by tests** ("cho đốt máu để kéo lên"): every Dark Elf in the graveyard activates once (copies), and a revived one used as Hiến tế returns to the graveyard at a new unmarked index and can be revived again (the sacrifice loop). HP is the only limit: each revival costs 3 HP and `pay_hp` refuses at HP <= 3. Rejected: once per turn per card name, and no sacrificing a revived Dark Elf. ⚠️ Do not "fix" either spam; a change to `graveUsed` must fail `TestDarkElfTwoCopiesEachOnce` or `TestDarkElfSacrificeLoop`.

Controller notes: activating with a full field or HP <= 3 is legal and pays nothing, but it still burns the once-per-turn mark (the spec allowed it). `TestDarkElfHP3Refused` pins the mark on the real engine; `TestDarkElfNoSlotNoPay` pins only the script (nothing paid, nothing summoned, no offer). The revived Dark Elf is in defense and cannot change stance that turn.

Shipped: `ctx.summon_self` (effects sandbox + engine), `data/cards/effects/dark_elf.lua`, the `basic.yaml` text, the agent prompt (`TestPromptElves`), the rules guide, the story `Pages/DuelPage` `DarkElfFromGraveyard` and the MCP view test `TestDarkElfReviveInAgentView`. Guards: `TestSummonSelf*` (effects and engine), `TestDarkElfRevivesOneSlotDirect`, `TestDarkElfRevivesChoosesSlot`.

## `EFX-025`

**Forest Guardian (3/4, rare) had no effect.**

Raised 2026-11-26 by the owner, who asked for effects that heal at a cost; it needed `EFX-024`. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-healers-design.md`, plan `docs/superpowers/plans/2026-11-26-healers.md`). Owner decisions:
- **Option A:** "Mỗi lượt: hiến tế lá này, hồi 4 HP."
- **Full-HP gate:** `can_activate` refuses while HP is at the cap (`owner_hp() < max_hp()`), so the once-per-turn use and the card are never spent for 0 HP.
- A public decision `heal` / `skip`; `heal` is `ctx.sacrifice_self()` then `ctx.heal(4)`, partial at the cap (at 28 HP it heals 2).

Shipped: `data/cards/effects/forest_guardian.lua`, the `basic.yaml` text (`TestHealersTextMatchesData`), the agent prompt (`TestPromptHealers`), the rules guide (`docs/HowToPlay.md` + `HowToPlayDialog`). Guards: `TestForestGuardianHeals4`, `TestForestGuardianPartialHealAt28`, `TestForestGuardianGateFullHP`, `TestForestGuardianSkip`.

## `EFX-026`

**Treant (3/7, rare) had no effect, and no API could sacrifice a unit other than the source or list the owner's field.**

Raised 2026-11-26 by the owner, who asked for effects that heal at a cost; it needed `EFX-024` and a new sacrifice API. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-healers-design.md`, plan `docs/superpowers/plans/2026-11-26-healers.md`). Owner decisions:
- **Option A:** "Mỗi lượt: hiến tế 1 quái khác của bạn, hồi HP bằng DEF của quái đó."
- **Full-HP gate:** `can_activate` needs another own unit and HP below the cap, so activating never wastes the use.
- **`ctx.sacrifice(slot)` was added (Lua API v10):** sacrifices another own unit through the shared `sacrificeUnit` path and returns its printed DEF. Only in `on_choice` of a `per_turn` decision; self, an empty or out-of-range slot are script errors. Xuống mộ fires before the heal, no Bị phá, a token vanishes, and **Bất tử does not stop it** (sacrificing a Phoenix Warrior heals 6).
- **`ctx.own_field()` was added (Lua API v10):** read-only `{slot, id, name, def}` for the owner's units, tokens included; only in `choice_options`, `on_choice` and `can_activate`. It lets the decision list one option per unit with its DEF, and the gate count units.
- A public decision `slot:<n>` ("<name> (DEF <def>)") per other own unit plus `skip`; `heal(def)` runs when the DEF is at least 1.

Shipped: `ctx.sacrifice` and `ctx.own_field` (effects sandbox + engine), `data/cards/effects/treant.lua`, the `basic.yaml` text, the agent prompt (`TestPromptHealers`), the rules guide. Guards: `TestSacrificeSlot*` and `TestOwnField*` (effects and engine), `TestTreant*`. Note for `EFX-034`: tokens now feed Treant, so any new Rừng token or Wolf Pup is fodder without new API.

## `EFX-027`

**Ancient Guardian (5/8, epic) had no cost and no effect.**

Raised 2026-11-26 by the owner. Closed 2026-11-26. Owner chose option A: Hiến tế 1, Khiêu khích, Bất tử (1). Data only (`cost: { sacrifice: 1 }`, `taunt: true`, `undying: 1` in `data/cards/basic.yaml`); every rule already shipped (`RUL-005`, `RUL-006`, `EFX-012`). Shipped with `EFX-029`, the owner's balance answer: as written it would out-defend the legendary Phoenix Warrior.
Shipped-card pins moved with the data: `TestShippedTaunt` (Goblin Warrior and Ancient Guardian), `TestShippedUndyingRecall`, `TestShippedCardPrices` (Ancient Guardian costs Hiến tế 1). `TestGoblinScoutTextMatchesBehaviour` now picks its killer among free, plain cards, since Ancient Guardian was the one it used to pick.

## `EFX-029`

**Phoenix Warrior went from Bất tử (1) to Bất tử (2).**

Raised 2026-11-26 by the owner as the balance answer to `EFX-027`: with two battle saves per turn the legendary Phoenix (Hiến tế 2) stays the hardest card to kill, and Ancient Guardian stays the cheap wall. Closed 2026-11-26. Data only: `undying: 2`. `TestShippedUndyingRecall` and the Treant test that sacrifices a Phoenix pin the new value; `CLAUDE.md` describes it.

## `EFX-028`

**Battle Mage (4/5, rare) had no effect, and no API could damage the opponent from a script or stop a unit attacking.**

Raised 2026-11-26 by the owner. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-battle-mage-design.md`, plan `docs/superpowers/plans/2026-11-26-battle-mage.md`). Owner decisions:
- **Option A:** "Mỗi lượt: gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công."
- **Either stance, turn 1 allowed:** activation is legal in Attack or Defense and from the first turn; the only gate is `can_activate = not ctx.attacked`.
- **`ctx.damage(n)` was added (Lua API v11):** damages the opponent only, `n` 1-9, through the engine's damage path (so `damage`, `hp_zero` and game over work as in battle, and it can win the game); the `damage` event carries `card`; returns the HP removed, 0 after game over. Allowed in `on_activate`, `on_choice`, `on_destroyed`, `on_graveyard`, `on_kill` and `on_turn_end`; a script error in the read-only hooks.
- **`ctx.end_attacks()` was added (Lua API v11):** `per_turn` `on_activate` only; sets `Unit.Attacked` and clears `ExtraAttacks`, so no attack is left that turn.
- **`ctx.attacked` is now readable in `can_activate`** as well as `on_turn_end`.

Shipped: `ctx.damage` / `ctx.end_attacks` (effects sandbox + engine), `data/cards/effects/battle_mage.lua`, the `basic.yaml` text, the agent prompt (`TestPromptBattleMage`), the rules guide, the log line "<dealer> gây N sát thương (<card>)" and the story `Pages/DuelPage` `BattleMageDamage`. Guards: `internal/effects/{battle_mage,effect_damage}_test.go`, `internal/engine/effect_damage_test.go`, `TestBattleMageDamageInAgentView`.

## `EFX-030`

**Wolf Pup (2/2, common) had no effect.**

Raised 2026-11-26 by the owner. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-wolf-golem-design.md`, plan `docs/superpowers/plans/2026-11-26-wolf-golem.md`). Owner decisions:
- **Option B, as Bị phá:** "Bị phá: Triệu hồi ĐB 1 Wolf Pup khác từ deck." The owner first chose Xuống mộ, then switched: Xuống mộ also fires on an End-phase discard and on a Hiến tế sacrifice, which would have made the pup a self-replacing free sacrifice. Bị phá fires only when it is destroyed on the field; sacrifice and discard do not trigger it. Chains are bounded by the 3-copy deck limit.
- **Private, one step (2026-11-26):** the decision is `private` and holds slot and stance together (`attack:<slot>`, `defense:<slot>`) plus `skip` (`Bỏ qua`). It opens whenever a slot is free, even with no Wolf Pup left in the deck (then only `Bỏ qua`), so the opponent learns nothing about the deck. This closed the option leak the old TODO accepted as a possibility (a public decision, as Slime and the first Dragon Egg, would reveal whether a pup is still in the deck). The dead pup's own slot is already empty, so it counts as free.

⚠️ **The old TODO advice was wrong:** it said `on_destroyed` should call `ctx.offer()` only when `ctx.has_card("deck", "wolf_pup")`. `has_card` works only in the choice hooks of a private decision (a script error elsewhere), so the check lives in `choice_options`, and `on_destroyed` gates on free slots only.

Shipped: `data/cards/effects/wolf_pup.lua`, the `basic.yaml` text, the agent prompt (`TestPromptWolfGolem`), the rules guide (`docs/HowToPlay.md` + `HowToPlayDialog`). Existing API only; a deck take reshuffles the deck and logs `shuffle`.

## `EFX-031`

**Stone Golem (2/6, rare) had no effect.**

Raised 2026-11-26 by the owner. Closed 2026-11-26 (same spec and plan as `EFX-030`). Owner decisions:
- **Option A:** "Bị phá: Triệu hồi ĐB 2 token "Đá vụn" 0/2 ở thế Phòng thủ (nếu còn ô trống)." Compulsory, no decision, because the text names the stance. `on_destroyed` summons `rubble_token` into up to 2 of `ctx.free_slots(ctx.owner)`, lowest first; the Golem's own slot is already empty, so it counts. One free slot gives one token, none gives nothing. `summon_token` is allowed in `on_destroyed` itself.
- **Token printings: all four** (`normal`, `fullart`, `colorless`, `manga`), so the token follows any printing of the Golem.
- **No art for now (2026-11-26):** `rubble_token` has no image and no `data/cards/art/rubble_token.md` record yet; the art-less card face is used until the owner supplies art.

Đá vụn vanishes when destroyed (no discard), never fires effects and is free Hiến tế fodder (Treant heals 2 per token).

Shipped: `data/cards/effects/stone_golem.lua`, the `rubble_token` entry in `basic.yaml` `tokens:`, the agent prompt (`TestPromptWolfGolem`), the rules guide.

## `EFX-021`

**A card Thu hồi returned went to the end of its owner's hand, so the opponent knew its hand index and could follow it.**

Raised 2026-11-26 in the final review of `EFX-014`. Closed 2026-11-26 (spec `docs/superpowers/specs/2026-11-26-recall-random-position-design.md`). Owner decisions:
- **Option A:** the returned card is inserted at a random position, `g.rng.IntN(len(hand)+1)`, one draw per return. Not a whole-hand shuffle: the other cards keep their order and their known places.
- **`hand_idx` on `return`:** the event carries the insert index, kept only in the owner's own view (`ViewEvents` clears it for the other seat); `log.jsonl` keeps it. The agent's own `return` carries it, the opponent's does not.
- **`WEB-017` folded in** (same change, below). **No log line** for the position.
- **RNG cost:** the extra `g.rng` draw shifts every later draw, so an old `log.jsonl` stops replaying from its first return. There is no replay feature yet (`RPL-001`), so nothing breaks today.

Shipped: `recall` in `internal/engine/battle.go`, `ViewEvents`, the agent prompt (`TestPromptRecallPosition`), `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, the rules guide (`docs/HowToPlay.md` + `HowToPlayDialog`). Guards: `TestRecallInsertsAtHandIdxKeepingOrder`, `TestRecallLandsBeforeTheEndForSomeSeed`, `TestRecallIdxDeterministicPerSeed`, `TestRecallEmptyHandIdxZero`, `TestViewEventsHandIdxOwnerOnly`, `TestRecallHandIdxHiddenFromAgent`.

## `WEB-017`

**Draw and Thu hồi flights landed on the newest hand copy of the card id, so two copies of one card arriving in the same step landed on the same card.**

Raised 2026-11-26 in the final review of `EFX-014`. Closed 2026-11-26 with `EFX-021`, because a random return position makes "the end of the hand" wrong for every return. Each own-hand flight now aims at its arrival index from `handArrivals` (draw = end, return = insert at `hand_idx`, earlier arrivals in the same step shift right; a missing `hand_idx` counts as the end), and `EffectsLayer` takes a `handLength` prop. The false `drawDelays` comment (draws and returns never share a step) was rewritten. Guards: the `handArrivals` vitest cases (`lands a return at hand_idx 0 in a hand of 3`, `shifts an earlier drawn card right when the return goes in before it`, `keeps a drawn card in place when the return goes in after it`, `gives two copies of one id in a step two different indexes`, `treats a missing hand_idx as the end of the hand`, `keeps the draw stagger on the draw and zero on the return`, `walks three arrivals in one step: draw, return at 0, return at 1`) and the story `Duel/EffectsLayer` `KillDrawThenReturn`.

## `EFX-012`

**Phoenix Warrior (7/6, legendary) had no cost and no effect; the owner wanted "Hiến tế 1. Mỗi lượt, không thể bị phá huỷ 1 lần."**

Raised 2026-11-25 by the owner. Owner decisions (2026-11-25): Hiến tế 2; only battle destruction is stopped (attacking or attacked; never self-destruct, sacrifice or effects); the use resets at every turn (either seat's); HP damage still applies, the attacker's Tiêu diệt and the Phoenix's Bị phá / Xuống mộ do not fire; an event and per-unit "used" state are needed. "Mỗi lượt" already named an activated effect, so the owner named a new keyword **Bất tử** (2026-11-26).
Closed 2026-11-26 with `EFX-014` (spec `docs/superpowers/specs/2026-11-26-undying-recall-design.md`, plan `docs/superpowers/plans/2026-11-26-undying-recall.md`). Shipped: card data `undying: N` (1-9, engine rule, no script), `battleDestroy` + event `protect`, `Unit.UndyingUsed` (`undying_used`, reset for both seats at every turn start), keyword `undying` Bất tử, chip `Bất tử (N)`, and the field shield the owner asked for (shown while a save is left, gone once spent). Phoenix Warrior: `cost: { sacrifice: 2 }`, `undying: 1`.

## `EFX-014`

**Shadow Assassin (5/2, common) had no effect; the owner wanted "sau khi tấn công, thu hồi lên tay".**

Raised 2026-11-25 by the owner. Owner decisions (2026-11-25): compulsory; it returns once a battle or a direct attack has resolved (damage applied) and it is still on the field, whatever the outcome; not after a `targeted` self-destruct (no battle), not on a tie or a loss (it is gone). Returning is not a destroy; bonuses and counters are lost; the card counts toward the hand limit (it may pass 5; the End-phase discard handles it). Keyword **Thu hồi** named by the owner (2026-11-26).
Closed 2026-11-26 with `EFX-012` (same spec and plan). Shipped: card data `recall: true`, `recall` at the end of `resolveAttack` (after Tiêu diệt and `after_attack`), event `return` (public), keyword `recall` Thu hồi; the UI flies the card from its slot to the hand and keeps it hidden there until it lands. Shadow Assassin: `recall: true`.

## `EFX-018`

**Elite Swordsman (6/4, epic, Thiện) has no effect; the owner chose two, to make up for its lower ATK than Dark Knight's.**

Raised 2026-11-25 by the owner. Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25), `EFX-009` (keyword) and the private choice of `EFX-008`/`EFX-010` (both built 2026-11-25).
- **Bị phá: Triệu hồi đặc biệt 1 Squire from hand, graveyard or deck.** Like Dragon Egg, plus a **new zone: the owner's graveyard** (`summon_card` takes `hand`/`deck` only today; the graveyard is public, so that source needs no privacy, but hand vs deck does). Several Squires: the first match per zone, as `summon_card` does. A deck take reshuffles.
- **Trên sân: +1 ATK to the owner's other monsters** (own field only, the Elite itself excluded, tokens included: confirmed by the owner 2026-11-25). ⚠️ `on_field` (`EFX-007`) can raise only the unit's own ATK; an aura **given to other units** is new: the engine must sum, for each unit, the bonuses granted by every aura source on its field (two Elites give +2), and the views must show it (`atk_aura` today means "this unit's own aura"). Decide whether one `atk_aura` field carries the sum from all sources.
→ `internal/engine/effects.go` (`atkAura`, `SummonCard` zones), `data/cards/effects/dragon_egg.lua` (pattern).
Closed 2026-11-25 with `EFX-019` (spec `docs/superpowers/specs/2026-11-25-elite-knight-design.md`, plan `docs/superpowers/plans/2026-11-25-elite-knight.md`). Shipped: `summon_card` / `has_card` accept `"grave"` (oldest match, no shuffle, `from: "grave"`, `dropGraveMark`); `on_field` may return `{self, others}` (aura to other own units, tokens receive); `elite_swordsman.lua`.

## `EFX-019`

**Dark Knight (8/4, epic, Ác) has no effect; the owner chose two.**

Raised 2026-11-25 by the owner: "khi đánh quái đối phương -2 ATK/-2 DEF; mỗi lượt, tiêu 2 máu để đánh thêm 1 lần nữa". Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25).
- **When it attacks a monster, that monster gets −2 ATK / −2 DEF for that battle only.** **Owner decision (2026-11-25):** the reduction applies only while the ATK/DEF difference of the battle is computed, then the target is back to its printed stats. Example: a 6/4 target attacked by the Knight fights as 4/2; after the damage is computed it is 6/4 again (if it survives). Stats floor at 0. Not on a direct attack; if the target self-destructs on `targeted`, there is no battle and nothing changes. It is a battle-time modifier, not a stored debuff: no new `Unit` field, no event needed beyond the battle (the log line should say the target fought at −2/−2). ⚠️ It must combine with the target's own `ATKBonus` / `atk_aura` (subtract from the effective value) and with the Knight's own aura if any.
- **Mỗi lượt: pay 2 HP to attack one more time.** **Owner decision (2026-11-25): the HP is paid first**, as an activation in Main 1 (or Main 2, where it is useless) before the attack it buys; it grants this Knight one extra attack in this turn's Battle (an "extra attacks left" count on the unit, cleared at turn end; `Unit.Attacked` alone cannot express two attacks). The payment follows Trả máu: legal only while HP > 2, never ends the game, emits a `cost` event. Once per turn (`Unit.Activated`).
→ `internal/engine/battle.go`, `internal/engine/actions.go` (attack legality, activation phases), `internal/engine/types.go` (`Unit`).
Closed 2026-11-25 with `EFX-018` (spec and plan as above). Shipped: keyword `attack` "Khi tấn công" with the read-only `on_attack` hook (`{target_atk, target_def}`, battle-only, floor 0, `mod` on the `attack` event); `Unit.ExtraAttacks`, `ctx.pay_hp`, `ctx.grant_extra_attack`, `ctx.owner_hp`; Lua API v7; `dark_knight.lua`.

## `WEB-001`

**The UI is now React (`ui/`), embedded in the binary via `internal/web`; the vanilla `web/` is gone.**

Raised 2026-11-19 out of spec section 10; closed 2026-11-20 with phase 2 of the UI rebuild (spec `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md`). `WEB-003` (never exercised in a real browser) stayed open until checked against the new UI; closed 2026-11-25.

## `WEB-003`

**The browser UI has been played end to end in a real browser.**

Raised 2026-11-19: E2E 1 ran with a WebSocket driver because nobody could click, so panel rendering, button enabling and reload behaviour were unchecked, and the final-review UI fixes ("Ván mới", WS give-up after 3 failures, agent_status exit code/stderr, error message kept) were checked only with a fake-DOM Node script (15/15). Closed 2026-11-25: the owner played a full match against Claude in Chrome on the React UI at `8de4653` (`make build`, accounts and deck builder included) and reported it working. ⚠️ Owner-reported, not instrumented: no automated browser test exists, and the agent's own attempt that day was blocked by a Chrome extension (`Cannot access a chrome-extension:// URL of different extension`), so nothing here is a recorded per-feature checklist.

## `WEB-006`

**Every card now has art: all 21 cards and `slime_token` declare `image:` on every printing.**

Raised 2026-11-20 with the React UI (`WEB-001`). The full-art printing and the card image route work, but no printing declares `image:`, so every card renders art-less. Draw or pick one image per card into `data/cards/images/` and add `image: <file>` under one of its `printings:` in the card YAML (never at card level: the loader rejects unknown keys). Owner-made or freely licensed (CC) only — never artwork from existing games. Closed 2026-11-25 when Stone Golem, the last card without art, got its image (`stone_golem.webp` for `normal`, `foil`, `fullart`). Each image has its prompt in `data/cards/art/<card_id>.md`; manga images not yet used by a printing are kept there too.

## `CRD-002`

**The YAML loader is strict: an unknown field (typo `atck: 5`) is a load error, and a card name must be 1-30 characters after trimming.**

Raised 2026-11-19 in the Task 6 review, as "an unknown field silently loads as ATK 0, and an empty `name` is accepted". ⚠️ The first half was already fixed and the entry was never updated: `decodeStrict` (`KnownFields(true)`) came with the card printings change (`6efb354`, `COL-001`) and covers card, deck and `limits.yaml` files. The second half was still true on 2026-11-25: tokens checked 1-30 characters, cards checked nothing. Closed 2026-11-25: cards now trim the name and require 1-30 characters, the same rule as tokens (longest shipped name: 16). Tests: `TestCardNameRequired` (empty, blank, 31 characters), `TestCardNameTrimmedAndThirtyAccepted`, `TestUnknownCardFieldRejected` (pins the `atck` case).
→ `internal/cards/cards.go`.

## `SRV-001`

**A match replaced by a forced "Ván mới" now leaves the server map, and a closed match refuses plays and chat.**

Raised 2026-11-19 in the final fix wave: the old match stayed in `s.matches` with its log closed, so a stale tab could still apply human plays (the engine changed, then the log write failed) and the match was never freed. Closed 2026-11-25: `Match.Close` sets `closed` (a second `Close` is a no-op), `Play` and `AddChat` then return `match.ErrClosed` before touching the game or the chat, and `handleCreate`'s forced path deletes the old match from `s.matches`. ⚠️ Removing it exposed a second defect the map had been hiding: match ids are the creation second (`20060102-150405`) de-duplicated only against the map, so a forced replacement in the same second reused the old id and its `runs/<id>/` directory. The id loop now also skips any id whose run dir exists. Tests: `TestClosedMatchRejectsPlayAndChat` (no entry or chat line added, double `Close` returns nil), `TestCreateMatchForceReplacesUnfinished` (old match gone from the map, a new id, `Play` on the old one is `ErrClosed`). Mutation: dropping the `Play` guard fails the first; dropping the run-dir check fails the second with the same id. A finished, idle match replaced without force still stays in the map on purpose (viewable).
→ `internal/match/match.go`, `internal/server/server.go` (`handleCreate`, `runDirExists`).

## `SRV-002`

**A forced "Ván mới" stops the old agent outside the server lock, and a stop that times out no longer blocks the new match.**

Raised 2026-11-19 in the final re-review: `handleCreate` held `s.mu` across `launcher.Stop`, which kills the agent and waits up to 10 s for it to exit, so every match lookup (`s.Match`, used by WS and MCP) waited too; when `Stop` timed out the server answered 500 and the old match stayed current but unrestartable. Closed 2026-11-25: `takeForced` decides under `s.mu` (409s, or takes the old match out of the map and `current`, detaching its chat), then `handleCreate` calls `Stop` and `Close` without `s.mu`. A new `createMu`, taken before `s.mu`, serialises creates, so a second POST during the stop waits and then gets 409 for the new match instead of starting a third. A `Stop` error is only logged: the old match is already closed and out of the map (`SRV-001`), so a stuck agent can no longer play it. Tests: `TestForceStopDoesNotBlockLookups` (a `Stop` held open; `s.Match` answers within 1 s; a second create stays pending, then 409; 2 starts), `TestForceStopErrorStillCreates` (200, old match gone and `ErrClosed`). Both failed before the change: the lookup blocked, and the error case answered 500.
→ `internal/server/server.go` (`handleCreate`, `takeForced`).

## `SRV-003`

**`/mcp/{id}` now requires the match's own bearer token, which only that match's agent `.mcp.json` holds.**

Raised 2026-11-19 in the final review: the spec §7 `.mcp.json` token was never built, so any local process that guessed the match id (the creation second) could play the agent's seat and, after game over, rewrite `agent/lessons.md` through `submit_lessons`. Closed 2026-11-25: `match.New` draws 32 bytes from `crypto/rand` (`MCPToken`, 64 hex chars); the workdir writes it into `.mcp.json` (0600) as `"headers": {"Authorization": "Bearer <token>"}`; the handler answers 404 for an unknown id and 401 (`WWW-Authenticate: Bearer`) unless the header is exactly that token (`CheckMCPToken`, `subtle.ConstantTimeCompare`). The token is never logged. The header format was checked against the CLI itself (`claude` 2.1.332): `claude mcp add --scope project --transport http … --header "Authorization: Bearer …"` writes exactly that `headers` object. ⚠️ Not yet seen in a real match: a match against Claude is the first end-to-end proof that the CLI sends it (the agent would fail every tool call with 401 otherwise). Tests: `TestMCPTokenPerMatch` (format, two matches differ, wrong/short/long/upper-case rejected), `TestHandlerHTTP` (no header, wrong token, no `Bearer `, `Basic` all 401; the right token works), the workdir test (exactly the `Authorization` header). Mutation: disabling the check fails `TestHandlerHTTP`. Loopback + the Host allowlist stay the boundary; the token travels in clear over plain HTTP, so going off loopback still needs real auth and TLS.
→ `internal/match/match.go`, `internal/mcpserver/tools.go`, `internal/agent/workdir.go`.

## `SRV-004`

**`WaitForTurn` no longer answers `still_waiting` when the state changed as its timer fired.**

Raised 2026-11-19 in the Task 7 review: when `m.changed` and the 45 s timer were both ready, `select` could take the timer, which returned `still_waiting` without looking at the game, although it was the agent's turn (or the game was over). Harmless (the agent calls again), one extra tool call. Closed 2026-11-25: the timer branch only sets `timedOut` and goes back through the loop, which checks game over and `Actor()` first and returns `still_waiting` only when neither holds. Test: `TestWaitForTurnTimerRechecksState` uses the test hook `beforeWaitSelect` to make the human end the turn and let a 1 ms timer fire before the `select`, so both channels are ready; over 40 runs it failed on the first run before the fix (`still_waiting`) and passes after. `TestWaitForTurnTimeout` still gets `still_waiting` when nothing changes.
→ `internal/match/match.go` (`WaitForTurn`).

## `SRV-005`

**`TestNoLeakAcrossTools` now fails on a leaked hand card; before, it could not.**

Raised 2026-11-22 in the EFX-001 final review: the fixture decks were named `<SECRET-%03d>` / `<AGENT-%03d>`, and the tool results go through `json.Marshal`, which escapes `<` and `>` to `\u003c` / `\u003e`, so `strings.Contains(txt, "<SECRET-001>")` could never match. Measured 2026-11-25: with `get_state` mutated to return the human seat's view (`m.View(1 - me)`), the old test still passed. Closed 2026-11-25: the fixture names are `SECRETx%03d` / `AGENTx%03d` (nothing to escape), and the test now checks a control: every card in the agent's own hand must appear in its `get_state` result, so the search is proven able to match (with the old `<AGENT-…>` names that control fails at once). With the same mutation the test now fails with `get_state leaks human hand card SECRETx003`. `TestNoLeakDuringSetup` was never affected (it searches the bare substring `SECRET`).
→ `internal/mcpserver/tools_test.go` (`setupRules`, `setupToss`, `TestNoLeakAcrossTools`).

## `AGT-004`

**Stopping the agent now kills `claude`'s whole process tree, and `Wait` no longer hangs on a stdout a grandchild still holds.**

Raised 2026-11-19 in the Task 10 review: `Process.Kill` ended only the direct child, so a wrapper install (Windows `claude.cmd` -> `node.exe`, or any script wrapper) orphaned the real process, whose inherited stdout kept the pipe open; `cmd.Wait` never returned and `Stop` waited its full 10 s, then failed. Unmeasured at the time (no grandchild seen on the owner's machine). Closed 2026-11-25 with all three layers, owner's choice: (1) `cmd.WaitDelay` = 2 s on the agent (the chat already had it); (2) a new package `internal/proctree`: on unix the child gets its own process group (`Setpgid`) and Kill sends `SIGKILL` to the group; (3) on Windows the started child is assigned to a Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, Kill calls `TerminateJobObject`, and a failed job setup falls back to killing the child alone (logged). The launcher (Stop, Restart, Close, the review timeout) and the chat runner's timeout (`cmd.Cancel`) kill through it. Measured with a new `FAKECLAUDE_GRANDCHILD` mode (fakeclaude starts `sleep 30` sharing its stdout): `TestStopKillsGrandchildHoldingStdout` failed on the old launcher with `agent process did not exit after kill (after 10.0s)` and passes in 0.5 s now, grandchild gone; `TestKillEndsGrandchild` (`internal/proctree`) fails when `Setpgid` is turned off. ⚠️ The Windows path is compiled and vetted (`GOOS=windows go vet`) but never run: no Windows machine, and a grandchild created in the instant between `Start` and the job assignment is not covered.
→ `internal/proctree/`, `internal/agent/launcher.go`, `internal/chat/runner.go`.

## `WEB-005`

**The match id from `location.hash` reached the WS URL unescaped in the old `app.js`; the React UI builds it with `encodeURIComponent` (`ui/src/consts/endpoints.ts`).**

Raised 2026-11-19; closed 2026-11-20 by the UI rewrite (`app.js` is deleted).

## `RUL-001`

**The 5-card hand limit is now enforced: in the End phase a hand above `Ruleset.MaxHand` (5) must `discard:<hand>` down to 5 before the turn passes.**

Raised 2026-11-19 out of spec section 10; closed 2026-11-19 with the turn-phase state machine (`draw → main1 → battle → main2 → end`) in `internal/engine/phase.go`; spec `docs/superpowers/specs/2026-11-19-turn-phases-design.md`. The same change added the stance rule: a unit that attacked this turn cannot change stance (like one just summoned or already changed); a unit that was attacked and survived still can, in Main 2.

## `WEB-002`

**`match.Play` stamped the acting seat's `reason` on every event of one apply; it now stamps only the first (the action's own event).**

Raised 2026-11-19 from E2E 1 as a WebSocket-only defect, with the claim that `log.jsonl` was correct. ⚠️ That claim was wrong: the stamping happened in `match.Play` itself, so `log.jsonl`, the WS `entries` and `get_history` all showed the agent's `end_turn` reason on the human's following `turn_start`/`draw`. Fixed 2026-11-19 in `internal/match/match.go`; `TestPlayReasonOnlyOnActionEntry` checks the returned entries, `History` and `log.jsonl` (exactly 1 `reason` field after one `end_turn` that produced 3 events).

## `AGT-001`

**The agent tried `mcp__cardfight__end_turn`, which is not a tool; `internal/agent/claude.md.tmpl` now says outright that `end_turn` / `end_battle` / `summon:…` / `stance:…` / `attack:…` are `action_id`s, not tools, and to always call `play(action_id="end_turn", reason="…")`.**

Raised 2026-11-19 from E2E 1 (`docs/notes/claude-cli-spike.md`): 5 such calls in one 8-turn match, each answered with an error before the agent fell back to `play(action_id="end_turn")`. Fixed 2026-11-19 by template wording only; the opponent is also now named "đối thủ (người chơi N)". ⚠️ Unmeasured: no real match has been run since the change, so the 5-call count is not yet re-measured.

## `RUL-004`

**A monster summoned this turn may now attack the same turn (turn 1 still has no battle).**

Raised 2026-11-20 by the owner; closed 2026-11-20 by flipping the `Ruleset.SummonedCanAttack` default to `true` in `internal/engine/types.go`. Tests: `TestSummonedCanAttackSameTurnByDefault`, `TestTurn1StillNoBattle`, `TestRulesetCanDisableSameTurnAttack`; the UI fixtures' `legalFor` mirrors it, and `claude.md.tmpl`, `agent/strategy.md` and `docs/HowToPlay.md` state the new rule. The stance rule is unchanged: a just-summoned unit still cannot change stance.

## `WEB-008`

**The game log now highlights card names, the two players and damage.**

Raised 2026-11-20 by the owner; closed 2026-11-20. `describeEvent` returns `segments` (`plain` / `card` / `me` / `opponent` / `damage`) beside the unchanged `text`, and `GameLog` renders each as a bold span with `data-kind`, coloured by the `log.*` tokens (all clear 4.5:1 on `panel.bg`). Move verbs are left plain. Tests: segments join back to `text` for every event; story `Highlighted` checks card spans are weight >= 600.

## `WEB-007`

**The agent panel now shows a persistent model badge and has a basic / advanced view toggle.**

Raised 2026-11-20 by the owner; closed 2026-11-20. The header badge shows the latest `init` item's model; the `role="switch"` toggle (default basic, remembered under `cardfight.agentView`) shows only the agent's `text` plus each `play` call's `reason` (bold) with its raw `action_id`, hiding `thinking`, `tool_result`, `init`, `result` and other tool calls. `WEB-004` stays open because advanced still shows `tool_result`.

## `WEB-009`

**The board now animates hits, destroys and draws, and the player's own attacks get the replay arrow too.**

Raised 2026-11-20 by the owner; closed 2026-11-20. `boardEffects(step, you)` (`ui/src/utils/boardEffects.ts`) reads a step's `attack` / `damage` / `destroy` / `draw` entries and its `before` view (slots by card id, a duplicate id takes the first slot not used yet) into effects; `ReplayState.lastApplied` is the step just put on screen by any path (a flush animates only its last step; a snapshot animates nothing). `EffectsLayer` plays them over `DuelTable` for 350 ms (`EFFECT_MS`) with theme keyframes `boardShake` / `boardRise` / `boardFly`: a hit shakes the slot or HP box and HP damage rises as "-N" (a monster slot shakes without a number: monsters take no HP damage), a destroyed card flies to its owner's graveyard, a drawn card flies from the deck to the hand (face down for Claude). The player's arrow reuses `ReplayArrow` and leaves after 1.5 s (`ARROW_MS`) like Claude's, whose arrow keeps the `replayMarks` path. The layer is `pointer-events: none`, takes no focus and never delays a key; `prefers-reduced-motion` keeps only the arrows. Stories `Duel/EffectsLayer` (`Hit`, `Destroy`, `Draw`, `PlayerAttackArrow`, `ReducedMotion`) assert each keyframe really runs, then the element leaves; `DuelPage/Interactive` sends `end_turn` while the player's arrow is still up; `OnlyLastAppliedStepAnimates` checks a skipped draw never plays.

## `WEB-012`

**The UI now has a "Cách chơi" rules guide with illustrations, opened from the start screen and during a match.**

Raised 2026-11-22 by the owner; closed 2026-11-22. `HowToPlayDialog` (`ui/src/components/help/`) is a Chakra dialog with six tabs (Cơ bản, Một lượt, Summon & thế, Battle, Hiệu ứng, Phím tắt) whose illustrations are the real `CardFace` and `PhaseBar`: a table sketch, both stances, a field with an empty slot, the Goblin Scout effect at detail size, and one worked example per row of the battle table (`examples.ts`, numbers fixed by hand so the arithmetic stays true; the catalogue only lends art). The UI still evaluates no rules. Entries: `Cách chơi` on the start screen (the catalogue is fetched the first time it opens), `Cách chơi` in the agent panel and the `H` key on the duel table; the duel keys are off while it is open and Esc returns focus to the table. Stories `Help/HowToPlayDialog/*`, `Pages/DuelPage/HowToPlay`, `Pages/StartPage/HowToPlay`. ⚠️ The guide repeats `docs/HowToPlay.md`: change both when a rule changes.

## `WEB-011`

**`V` is a keyboard view mode: the cursor can inspect every visible card (your hand, your field, Claude's field) on any turn.**

Raised 2026-11-20 by the owner; closed 2026-11-20. `CursorMode` gains `{ kind: "view"; back }`; its stops are `cursorStops(view, [])`, arrows move as in browse, `Enter` does nothing (no `send`), `Esc` or `V` return to `back` (the browse position, the menu's card, or the attacker of a target pick), and `legalChanged` keeps the mode. `toTableProps` returns `viewing`, which makes `DuelTable` show "Đang xem bài · V/Esc để quay lại" (otherwise a small "V: xem bài" reminder); the detail panel already follows the card under the cursor. A click in view mode only moves the cursor. The opponent's hand is never a stop, so nothing hidden is revealed. Stories `DuelPage/ViewModeInspectsOpponent` and `Duel/DuelTable/Viewing`.

## `WEB-010`

**A summon now animates: the card flies from the hand to its field slot.**

⚠️ Superseded in part by `RUL-003`: the field no longer compacts and the summon event carries `slot`, so `to` now comes from `entry.slot`; the view-diffing below is history.
Raised 2026-11-20 by the owner; closed 2026-11-20. `boardEffects` turns a `summon` entry into `{ kind: "summon", owner, to, card, handIdx?, handCount? }`: `to` is the slot of the owner's new view that holds the card and held something else before (the field compacts, so never the end by assumption), else the last slot holding it; none found, no effect. `handIdx` / `handCount` (your summon only) place it in your hand before the summon. `EffectsLayer` flies your card face up from that point of the hand row, Claude's face down from its hand counter, turning face up only for the second half as it lands (the card is public once on the field), with theme keyframes `boardSummon`; the destination slot fades in under it (`boardLand`, `FieldZone` `arriving`, driven by the same `effects`). 350 ms, never locks keys; `prefers-reduced-motion` flies nothing and fades nothing. Stories `Duel/EffectsLayer` `Summon`, `OpponentSummon`, `ReducedMotionSummon`.

## `RUL-003`

**Each field slot has a fixed id and the player picks the empty slot a summon goes to.**

Raised 2026-11-20 by the owner (slot position will matter for `EFX-002`); closed 2026-11-20. Spec `docs/superpowers/specs/2026-11-20-summon-slots-design.md`. Engine: a side's field is always `MaxField` slots, the index is the slot id, an empty slot is `null` in the view JSON and a destroyed unit leaves its slot empty (nothing shifts); summons are `summon:<hand>:<slot>:<stance>` (`hand_idx` + `field_idx`), listed only for empty slots, and the `summon` event carries `slot`. Agent prompt, `play` tool description, `strategy.md` and the docs name the new ids. UI ("stance, then slot"): the hand card's menu has one entry per stance (plus `discard`); with one empty slot the stance sends at once, with more the cursor enters `CursorMode` `slot` on the first empty slot, `←`/`→` walk only the empty slots (`field_idx` of that card's legal summons, never inferred), `Enter` summons there, `Esc` goes back to the stance menu; the mouse clicks a lit empty slot. Every cursor stop skips empty slots, view mode included. `boardEffects` / `replayMarks` take a summon's slot from the event (this replaces `WEB-010`'s view diffing); the log says "vào ô N" (1-based). Stories `Pages/DuelPage` `SummonPicksSlot`, `SummonSingleSlot`, `Duel/DuelTable/SlotPicking`, `Board/FieldRow/FieldWithGap`. Not yet measured with the real agent in a match (`AGT-002`-style).

## `AGT-008`

**The player can banter with Claude in a chat box beside the table, and the chat never reaches the agent that plays.**

Raised 2026-11-20 by the owner; closed 2026-11-21. Spec `docs/superpowers/specs/2026-11-21-banter-chat-design.md`, plan `docs/superpowers/plans/2026-11-21-banter-chat.md`. A separate "chat Claude" replies (`internal/chat`): one `claude -p` per reply with `--model haiku --tools "" --strict-mcp-config` and an empty MCP config, `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, cwd `runs/<id>/chat/`, no `--resume`; its prompt holds only the human seat's `History`, the agent's public `reason`s and the chat (player text framed as untrusted), never the agent's `View` or hand. It replies to the player and comments at most once per turn on a notable event, with 3 replies per turn, one call at a time, a 30 s timeout and silence on error. The playing agent's args, prompt and MCP tools are unchanged and it never receives chat (`TestChatNeverReachesPlayingAgent`). WS: `{type:"chat",text}` (≤ 200 characters) and `{type:"chat_enabled",on}` in; `chat` lines and `chat_status {on,busy,left}` out, both in the snapshot; `runs/<id>/chat.jsonl` (0o600). UI: `ChatPanel` in the side panel under the agent (your lines and Claude's in different colours, plain text only, a `role="switch"` on/off that a click never focuses); `C` focuses the input, Enter sends, Esc returns to the table, and no duel key acts while typing. The input and send button are disabled with a reason ("Claude đang gõ…", "Hết lượt chat, chờ lượt sau", "Chat đang tắt") while the chat is busy, capped or off, and the server refuses sends then. Flags `-chat` (default on) and `-chat-model` (default `haiku`). Stories `Panel/ChatPanel` (`Empty`, `Conversation`, `Disabled`, `Busy`, `Capped`, `LongMessage`) and `Pages/DuelPage` `ChatTypingKeepsTableKeysOff`, `ChatSend`. ⚠️ The real `claude` CLI has not yet produced a chat reply: `--system-prompt`, the prompt on stdin with `--output-format text` and `--setting-sources project` are unverified, and a wrong flag only means silence; the owner should play one match and send one line.

## `COL-001`

**Cards have a series, a collector number, a rarity and per-card printings; the global `K` skin toggle is gone.**

Raised 2026-11-20 by the owner; closed 2026-11-21 (spec `docs/superpowers/specs/2026-11-21-card-printings-design.md`). A card file names its series, `no`, `rarity` and `printings` (`normal`, `fullart`, `foil`, `colorless`, `manga`, each with an optional image); a deck line may name a printing. The engine carries `printing` on each card for the human seat only: the agent never sees it. The UI draws each card in its own printing's face and takes art only from that exact printing; the detail panel shows `BAS-001`, the rarity and the printing. The 20 cards still have only `normal` and no art (`WEB-006`); the shop and the collection are `COL-003`, the deck builder `COL-002`.

## `COL-003`

**There is a card shop: one free pack per series, with published odds, opened with a keyboard-playable animation; nothing is kept.**

Raised 2026-11-20 by the owner; narrowed and closed 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-pack-opening-design.md`, plan `docs/superpowers/plans/2026-11-22-pack-opening.md`). `data/packs/*.yaml` + `internal/shop` roll on the server from the same table the shop shows (a 20,000-pack distribution test holds it to the published weights); `GET /api/packs`, `POST /api/packs/{id}/open` (reveal order: rarity low to high). The UI at `#shop` zooms, tears (Enter, click or a drag), deals, flips one by one or all at once (`A` / `Lật hết`), gives legendaries and special printings their own beat, and settles into an overview with the card detail; every animation is a theme keyframe and becomes a fade under reduced motion. No collection, currency, pity or duplicate rule: that is `COL-004`.

## `COL-005`

**There is a card catalog page: every card and token in one filterable grid, with the gaps (no art, no effect) flagged.**

Raised 2026-11-23 by the owner; closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-card-catalog-design.md`, plan `docs/superpowers/plans/2026-11-23-card-catalog.md`). `GET /api/cards` now also carries `script` and `art_record`; the UI at `#cards` (`Tra cứu bài` on the start screen, beside `Cửa hàng`) filters by name/id, rarity, art, effect and token, orders by series and collector number, and opens the highlighted card in a detail panel (every printing, effect, script file, art record). Keyboard: `/` search, arrows, Enter, Esc. Read-only: it never writes card data.

## `EFX-001`

**Effects are Lua (gopher-lua) scripts; the first effect, Goblin Scout's "Khi bị phá: rút 1 lá.", is live.**

Raised 2026-11-19 out of spec section 10; closed 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-first-card-effect-design.md`). Lua won over YAML and Starlark because it can express any later effect without a new schema. `internal/effects` runs a script per hook in a fresh sandboxed state behind `engine.Effects`; a card names `effect.script` and `effect.text`, the view and `/api/cards` carry `text`, an `effect` event (`detail: "destroyed"`) precedes the actions, and the UI shows the text at detail size plus a log line. Owner decision: the sandbox guards against accidents, not a malicious script author (scripts are owner-written repo files), so long-running builtins are not capped; see `CLAUDE.md`. Still open here: `EFX-002`.

## `EFX-007`

**"Trên sân" (`on_field`) continuous effects; Goblin King: "+1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân)."**

Raised and closed 2026-11-24 by the owner (spec `docs/superpowers/specs/2026-11-24-on-field-keyword-design.md`, plan `docs/superpowers/plans/2026-11-24-on-field-keyword.md`). Lua API v4: read-only hook `on_field(ctx)` returns an ATK bonus 0-99 (anything else counts 0 and is logged), read live by battle and the views (`atk_aura`) through the optional `engine.FieldEffects`; `ctx.count_own_field({name|contains, exclude_self})` counts the owner's own field only. Effective ATK = `card.atk + ATKBonus + aura`, max 99. Owner convention: an effect that counts cards counts the card itself unless its text says "ngoại trừ bản thân". The UI shows both bonuses as one "+N". Review follow-ups done 2026-11-24: views cap `atk_aura` so the shown sum never exceeds 99; on_field errors log at most once per card per minute; `TestMCPViewCarriesAura` checks both seats.

## `EFX-006`

**Dragon Egg hatches: "Bị phá: Triệu hồi Dragon Whelp từ tay hoặc deck."**

Raised and closed 2026-11-24 by the owner (spec `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`, plan `docs/superpowers/plans/2026-11-24-dragon-egg-hatch.md`). Lua API v3: `ctx.has_card(zone, id)` and `ctx.summon_card(zone, id, slot, stance)` act only on the owner's own hand/deck; `summon_card` only in `on_choice`, takes the first match, reshuffles the deck with the match RNG after a deck take, ignores cost and the turn's summon. Rule change in the same item: anything an effect summons (cards and tokens, Slime con included) may attack in the turn it appears but cannot change stance in it. The decision's `Từ tay` option reveals a Whelp in hand (accepted by the owner). Decks `aggro`/`balanced` unchanged: the owner rebuilds them later. Review follow-ups done 2026-11-24: a deck take's `summon` event carries `from: "deck"` and the UI flies it from the deck pile; engine tests for a card summoned in its owner's Battle, a lone free slot and a refused summon; story fixtures updated; the agent prompt explains Dragon Egg and effect-summoned cards; `TestDragonEggOptionsFitTheLimit` guards the 16-option limit.

## `EFX-005`

**Activated effects are built: "Mỗi lượt" (a field monster) and "Dưới mộ" (a card in the graveyard) run when their owner chooses to activate them.**

Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-activated-effects-design.md`, plan `docs/superpowers/plans/2026-11-23-activated-effects.md`). Hook `on_activate`, legal actions `activate:field:<slot>` and `activate:grave:<idx>` (own Main 1 / Main 2, no decision open, once per turn), event `activate`, `Unit.Activated` and a per-player graveyard set; `add_atk` only for `per_turn`, `offer` allowed. The UI has "Kích hoạt" in the field menu and a graveyard viewer (`G` or a click on a pile; the opponent's is read-only); the guide and the keyword list (nine) are updated. No shipped card uses it yet.

## `EFX-004`

**Tiêu diệt (`kill`) is built and live: an attacking monster that destroys a defender and survives fires its effect; Legendary Dragon gains +1 ATK.**

Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-kill-trigger-design.md`, plan `docs/superpowers/plans/2026-11-23-kill-trigger.md`). Hook `on_kill`, `ctx.add_atk(1-9)` (only in `on_kill`), `Unit.ATKBonus` / `atk_bonus` in the views (effective ATK = `card.atk` + bonus, capped at 99), event `buff`. Order: battle, the defender's Bị phá then Xuống mộ, the attacker's Tiêu diệt, `after_attack` self-destruct. The UI shows the effective ATK with a "+N" mark, a `buff` log line, the keyword chip (`keyword.kill`) and the rules guide.

## `ACC-001`

**There are accounts: register and log in, with every API and WebSocket gated by a session.**

Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-accounts-design.md`, plan `docs/superpowers/plans/2026-11-25-accounts.md`). Users and sessions live in SQLite (`state/cardfight.db`, flag `-state`, opened through kuery `bun/db`); passwords are argon2id and session tokens are stored only as their SHA-256. Login sets the cookie `cf_session` (`HttpOnly`, `SameSite=Strict`, 30 days, never `Secure` on loopback). `requireSession` answers 401 `{"error":"Chưa đăng nhập"}` on every `/api/` route except `/api/auth/*`, and refuses a `/ws/` upgrade; `/mcp/` stays ungated on purpose (loopback + Host allowlist). UI: `LoginPage` (Đăng nhập / Đăng ký), the app loads `GET /api/auth/me` once and shows the login screen without a session, any later 401 drops back to it, and the start screen shows the name with `Đăng xuất`. Nothing is owned per account yet: that is `COL-004`.

## `COL-004`

**Opened cards are kept per account, packs have a price and the account a balance, and the catalog shows what you own (part A).**

Raised 2026-11-20 by the owner; split from `COL-003` 2026-11-22; narrowed to part A and closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-collection-design.md`, plan `docs/superpowers/plans/2026-11-25-collection.md`). `internal/collection` stores each account's printings and wallet in SQLite; opening a pack is one transaction (`Buy`): balance >= price else 402 `Không đủ tiền để mở gói` with nothing saved, then the price is charged and every pull adds 1. `GET /api/packs` carries `price`, the open answer `balance`, `GET /api/collection` `{balance, cards}`. UI: the shop shows `Giá` and `Số dư`; the catalog has a `Sở hữu` filter, `×N` on tiles and `Đang có: N` per printing. Earning and pricing stay open in `COL-006`; the deck builder (`COL-002`) builds from this collection.
→ `internal/collection`, `internal/server/packs.go`, `ui/src/pages/ShopPage.tsx`, `ui/src/pages/CardsPage.tsx`.

## `COL-002`

**Each account builds named decks from the cards it owns and plays them; before, decks were two hand-written YAML files (`data/decks/aggro.yaml`, `balanced.yaml`).**

Raised 2026-11-20 by the owner; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-deck-builder-design.md`, plan `docs/superpowers/plans/2026-11-25-deck-builder.md`). Owner decision A: a deck may only use owned cards. One rule set, `cards.BuildDeck`, serves the YAML decks and the account decks: ids in the pool (never tokens), a printing the card has, exactly 30 cards, at most 3 copies of a card with printings added together (or the `data/limits.yaml` limit), banned cards refused; Vietnamese messages naming the card (`Deck cần đúng 30 lá (đang có N)`, `<Tên>: tối đa N bản`, `<Tên> bị cấm`). `internal/decks` stores decks in SQLite (migration `0003_decks`) and checks ownership per card and printing (`<Tên> (<bản in>): bạn chỉ có N bản`) on save and again at match start. API `/api/my-decks*` (409 `Tên deck đã có`, 404 for another account's deck); `GET /api/decks` lists them as `my:<id>` and `POST /api/matches` takes one for the human seat only (Claude keeps the shipped decks). UI: `Bộ deck` on the start screen opens `#decks` (list, `Tạo deck`, `Sửa`, `Xoá` with a confirm) and the editor (catalog grid with `Sở hữu` = `Đã có`, printing picker, deck column with `−`/`+`, `N / 30`, the first broken rule live, `Lưu` only when legal, Ctrl+S, unsaved-leave confirm, a draft per account and deck in `localStorage`); your picker on the start screen lists your decks marked `của tôi`. ⚠️ The UI mirror of the rules (`ui/src/utils/deckRules.ts`) uses 3 copies for every card because the server does not expose `data/limits.yaml`; a lower limit is still enforced by the server, whose message shows on save. Tests: `internal/cards/deck_test.go`, `internal/decks/decks_test.go`, `internal/server/decks_test.go`, `ui/src/utils/deckRules.test.ts`, stories `Decks/Editor`, `Pages/DecksPage`, `Pages/StartPage` `MyDecks`.
→ `internal/cards/deck.go`, `internal/decks`, `internal/server/decks.go`, `ui/src/pages/DecksPage.tsx`, `ui/src/components/decks`.

## `EFX-013`

**Goblin Warrior (3/3, common) has Khiêu khích.**

Raised 2026-11-25 by the owner, out of three proposals (Bị phá: special-summon a Goblin Scout from deck; Khiêu khích; Trên sân: +1 DEF per other Goblin). **Data only:** `taunt: true` in `data/cards/basic.yaml` (`RUL-006`, shipped, no card had it yet). It shields Goblin King and Queen. Check the keyword chip on its rules line and the agent seeing `taunt` (`TestPromptExplainsDecisions`-style); no engine change.
Closed 2026-11-25: `taunt: true` in `data/cards/basic.yaml`; `TestShippedTaunt` pins that it is the only shipped taunt card. No engine or UI change (the rules line and the agent read `taunt`).

## `EFX-015`

**Elite Swordsman (6/4, epic) and Dark Knight (8/4, epic) cost Hiến tế 1.**

Raised 2026-11-25 by the owner. **Data only:** `cost: { sacrifice: 1 }` on both cards (`RUL-005`, shipped). A Squire evolution path to them (Thiện → Elite Swordsman, Ác → Dark Knight) is `EFX-016`.
Closed 2026-11-25: `cost: { sacrifice: 1 }` on both; `TestShippedCardPrices` (was `TestShippedCardsHaveNoCost`) pins every shipped price.

## `CRD-003`

**Bat Swarm, Shield Bearer and Iron Fortress are replaced by forest-themed monsters: Elf Archer, Dark Elf and Treant.**

Raised 2026-11-25 by the owner. The new cards (names, stats, rarity, effects, art) are not designed yet: owner decision. Read from the repo at `c34a640`, not measured.

| card | no | stats | rarity | used by |
| --- | ---: | --- | --- | --- |
| `bat_swarm` | 4 | 3/1 | common | decks `aggro`, `balanced` |
| `shield_bearer` | 6 | 2/5 | common | deck `balanced` |
| `iron_fortress` | 14 | 3/7 | rare | deck `balanced` |

None is in `data/packs/bas_booster.yaml` or has an art file. ⚠️ **Removing them touches more than the YAML:** both decks (a deck line naming a missing card is a load error, and the decks are 30 cards; the owner rebuilds them anyway, `EFX-006`), `internal/cards/cards_test.go`, and UI fixtures and stories that use them by id (`ui/src/fixtures/cards.ts`, `fixtures/scenarios.ts`, `help/examples.ts`, `utils/boardEffects.test.ts`, the `FieldRow`, `CardFace`, `Catalog`, `DuelTable`, `EffectsLayer`, `ReplayArrow` and `DuelPage` stories). The fixtures are standalone data, so they may keep the old ids or switch to the new cards. **Owner decision (2026-11-25): the new cards take the freed collection numbers 4, 6 and 14.** Every new card needs its art prompt in `data/cards/art/<id>.md` when art lands.
Closed 2026-11-25. Owner chose the proposal: each new card keeps the old one's number, stats and rarity, with no effect yet: `elf_archer` (#4, 3/1, common), `dark_elf` (#6, 2/5, common), `treant` (#14, 3/7, rare). Decks `aggro` and `balanced` swap the ids one for one (still 30 cards). UI fixtures and stories keep the old ids (standalone data). No art yet; each card gets `data/cards/art/<id>.md` when its image lands.

## `RUL-011`

**Spell cards: Lá Phép are cast from the hand in Main 1 / Main 2, in three kinds (instant, equip, environment), with a Phép/Bẫy row of 3 zones and one environment zone per side.**

Raised 2026-11-26 by the owner (spells are how each faction gets thicker without more monsters); closed 2026-11-26 in two phases. Spec `docs/superpowers/specs/2026-11-26-spell-cards-design.md`, plans `docs/superpowers/plans/2026-11-26-spells-1a.md` and `docs/superpowers/plans/2026-11-26-spells-1b.md`.

**1a (instant spells).** `type: spell` + `spell: instant`, the `cast:<hand>` action, Lua `on_cast` / `can_cast` (API v12), keyword `cast` ("Kích hoạt"), and Lục túi (no 22). The spell goes to the graveyard with no `discard` / `destroy` event; every monster path skips spells (`TestSpellNeverSummoned`).

**1b (zones, equip, environment).**
- Card data: `spell: equip` with `equip: {atk}` and `spell: environment` with `environment: {atk, faction?}` (1-9, optional faction id); neither takes effects or a script. Display text lives in the new `text:` field (`Card.Text`, ruling R1: the spec named no location, so a rename is a data-field change if the owner prefers the effects list).
- Engine (`internal/engine/field_spells.go`): `Ruleset.SpellSlots` (default 3; 0 means the default, ruling R4), `SideView.spells` (`{card, equip_to}` per zone) and `SideView.env`, both public. `cast:<hand>:<slot>` (the target monster's slot) for an equip (one action per own monster, tokens included, while a zone is free; `FieldIdx` = the target), `cast:<hand>` for an environment. The bonus is computed from the zones on every read and enters `atk_aura`, so battle and views agree, capped at 99 (`TestEquipATKInBattle`, `TestSpellBonusCapped`).
- `leaveField` is the only writer of nil into a monster slot (battle destroy, self-destruct, sacrifice, Thu hồi all go through it). It detaches the unit's equips in ascending zone order: a `destroy` event (`Event.Zone`), then the graveyard. **Ruling R2:** the monster's own leave event comes before its equips' destroy events. A Bất tử save keeps the equip. A new unit in a freed slot starts with none (`TestSummonIntoFreedSlotHasNoEquip`).
- **Environment replace order (ruling R3):** `cast` (new) -> `destroy` (old, `zone: env`) -> the new card takes the zone; one environment per side, both sides count for their faction filter.
- **Ruling R5:** the equip `cast` event carries `Target` (the equipped monster's card, public), because the log line needs it.
- Lua API v13: `ctx.spell_cards()` (read-only, any hook) and `ctx.destroy_spell(player, zone)` (`on_choice` with trigger `cast` only; one path `destroySpellZone` shared with `leaveField` and environment replacement). Gió lốc (no 25, instant) uses them: gate `#spell_cards() > 0`, a public decision with no skip, ids `p<player>:<zone>`.
- Cards: Kiếm sắt (no 23, equip +2 ATK), Rừng cổ thụ (no 24, environment +1 ATK to Rừng monsters), Gió lốc (no 25).
- UI: spell strips 120x40 under your monsters and above Claude's, environment card at 0.75 scale beside the monster row (**ruling R7**: 1280x720 has no room for full card rows; the pile-to-row gap dropped from 32px to 12px). **Ruling R6:** a filled spell/env zone is a cursor stop only when nothing is legal and in `V` mode, like an opponent's monster. Equip casts collapse into one "Dùng" menu entry, then a target step over the legal monsters (Esc goes back). `cast` flies the card from the hand to its zone (Claude's face down until it lands); `destroy` with a zone flies it to the graveyard; reduced motion fades.
- Agent: prompt section "Lá Phép" and the `play` description cover equip, environment, the view fields and Gió lốc's public choice.

**Left over, not a defect of this item:** `AGENT_MOVES` (the replay bubble) does not include `cast`, as since 1a; no test pins equip-before-Bị phá order; there is no story of Claude destroying an equipped monster.

## `RUL-010`

**A deck holds at most 3 copies of a card, and a limit list can lower a card to 2, 1 or ban it.**

Raised 2026-11-25 by the owner; closed 2026-11-25. `cards.MaxCopies` = 3, counted per card id across a deck's lines (a foil line and a normal line of the same card add up). `data/limits.yaml` (`limits: {<id>: 1 | 2 | ban}`, strict, unknown ids and other values refused, missing file = no limits) is read by `LoadLimits` and passed to `LoadDecks`, which refuses a deck over the cap or holding a banned card, so startup stops with the deck file named. The shipped list is empty; both shipped decks already hold at most 3. Not shown in the UI yet: the deck builder (`COL-002`) will need it. Tests `internal/cards/limits_test.go`.

## `RUL-008`

**Match opening is a real choice: a coin toss picks a winner who plays `order:first` or `order:second`; the opening hands are then dealt card by card, and every deck shuffle is animated.**

Closed 2026-11-24 (spec `docs/superpowers/specs/2026-11-24-coin-toss-setup-design.md`, plan `docs/superpowers/plans/2026-11-24-coin-toss-setup.md`). `engine.New` stops in `PhaseSetup` (turn 0, no hands) after `game_start`, `shuffle` ×2, `coin_toss`; the toss winner (a seed's old first player) is the only actor, with exactly `order:first` / `order:second` (type `order`); the answer logs `order` and `first_player`, deals alternately from the first player, then turn 1. `summon_card` from the deck logs `shuffle` after `summon`. Claude chooses through `play` (no new tool). UI: `CoinToss` overlay (flip, then `Đi trước` / `Đi sau` or `Claude đang chọn…`), a `shuffle` board effect on the deck pile, draws staggered by `DRAW_STAGGER_MS`. Tests start games with `enginetest.Start`.

## `RUL-007`

**Hiện diện (presence) is built and live: a card whose cost has presence can be summoned only while a monster with the named text is on its owner's own field.**

Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-presence-design.md`, plan `docs/superpowers/plans/2026-11-23-presence.md`). Card YAML `cost: { presence: { name | contains: "<text>" } }` (cards only); monsters and tokens in either stance count, nothing is consumed, and with Hiến tế at least one matching monster must stay outside the sacrifice set. `GET /api/keywords` serves a tenth keyword `presence` (emerald); the cost line shows `Hiện diện ("Goblin Queen")` or `Hiện diện (tên có "Goblin")` first, and the rules guide states the rule. Goblin King needs "Goblin Queen".

## `RUL-006`

**Khiêu khích (taunt) is built and live: while a defender has a taunt monster on the field, only taunt monsters can be attack targets.**

Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-taunt-design.md`, plan `docs/superpowers/plans/2026-11-23-taunt.md`). Card YAML `taunt: true` (cards only, never tokens); either stance counts, several taunt monsters leave any of them targetable, direct attacks are unchanged. `GET /api/keywords` serves a sixth keyword `taunt`; the UI draws a blue chip on the first rules line and the rules guide states the rule. No card has Khiêu khích yet (the owner sets them).

## `RUL-005`

**Summon costs (Hiến tế, Trả máu) and self-destruct (Tự huỷ) are built and live.**

Raised 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`); closed 2026-11-23 (plan `docs/superpowers/plans/2026-11-23-summon-costs.md`). A card (never a token) may carry `cost: {sacrifice: 1-3, hp: 1-99}` and `self_destruct: [after_attack | own_turn_end | opponent_turn_end | hand_empty | targeted]`. HP is paid only when HP is above the cost (it never ends the game and is not damage); sacrifice takes any own monsters, tokens included, and the new card may use a slot freed by them. Summon ids gain a sacrifice set: `summon:<hand>:<slot>:<stance>:<s1>,<s2>`. Events `cost`, `sacrifice` (sacrificed monsters trigger Xuống mộ only) and `self_destruct` (then `destroy`). All five keywords are live and `self_destruct` carries `conditions` labels in `GET /api/keywords`. UI: cost / self-destruct lines on the card face, a sacrifice step in the summon flow, log lines, and the rules guide. **No shipped card has a price yet** (the owner sets them), so nothing in a real match uses this until a card does.

## `EFX-003`

**Effects carry a keyword trigger: Bị phá (`destroyed`) and Xuống mộ (`graveyard`), shown as chips with a hover explanation.**

Raised 2026-11-23 by the owner; closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-effect-keywords-design.md`, plan `docs/superpowers/plans/2026-11-23-effect-keywords.md`). A card's `effect.trigger` names the keyword and `effect.text` is the body only; the new Lua hook `on_graveyard` fires when a non-token card reaches the graveyard, by destruction or by an End-phase discard. Goblin Scout is now Xuống mộ (it also draws when discarded); Slime stays Bị phá. Keyword definitions live in Go (`internal/cards/keywords.go`, a `live` flag kept Hiến tế, Trả máu and Tự huỷ out of sight until `RUL-005`); `GET /api/keywords` feeds the UI and the agent prompt. The End phase now pauses until every open decision is answered. UI: `EffectText` chip + tooltip in the detail panel, the log line `Hiệu ứng <tên>: <Từ khoá>: <nội dung>`, a "Từ khoá" tab and trigger table in the rules guide.

## `EFX-017`

**A card can carry several effects: `effects: {script, list: [{trigger, text}, ...]}`, one script defining one hook per listed trigger.**

Raised 2026-11-25 as the shared prerequisite of `EFX-011`, `EFX-016`, `EFX-018` and `EFX-019`; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-multi-effects-design.md`, plan `docs/superpowers/plans/2026-11-25-multi-effects.md`). Card YAML `effects:` replaces `effect:` (the old key fails at load); `engine.Card.Effects` + `HasTrigger`, JSON `effects: [{trigger, text}]` on `/api/cards` and in the views. Every hook gets `ctx.trigger`; API permissions key on the trigger (`add_atk` only for `kill` / `per_turn`, so a shared `on_activate` for `per_turn` + `from_graveyard` can branch); `view.decision.trigger` says which effect offered. Load rules: every listed trigger's hook defined, no hook of an unlisted trigger, a trigger at most once per card. The UI shows each effect as its own " · " part. Guards: `internal/effects/multi_test.go`, `internal/cards/cards_test.go`.

## `EFX-009`

**Summons made by an effect follow their own rules but had no name; now the keyword "Triệu hồi ĐB".**

Raised 2026-11-25 with `EFX-008`; closed 2026-11-25. Owner decisions: a keyword of its own, coloured mid-sentence, the label abbreviated to **Triệu hồi ĐB** so effect texts stay short (the explain spells out "Triệu hồi đặc biệt"). `special_summon` in `internal/cards/keywords.go` with `InText` (`in_text` in `/api/keywords`): not a trigger; its explain carries the `placeEffectUnit` rules once (free slot only, no turn summon, no cost, may attack but not change stance that turn, owner picks the stance when none is written). Colour token `keyword.special_summon` (fuchsia). `EffectText` colours every exact occurrence of an in-text label in an effect body with the same tooltip (`effectTerms`). Slime: `có thể Triệu hồi ĐB 1 Slime con (ATK 1 / DEF 1).`; Dragon Egg: `Triệu hồi ĐB Dragon Whelp từ tay hoặc deck.` The agent prompt, HowToPlay and the rules dialog state the rules once instead of per card. Engine unchanged. Stories `Card/EffectText/SpecialSummonInText`, `SpecialSummonOnDarkPanel`.

## `WEB-016`

**On a detail card face, long rules text squeezed the art (Goblin King: two rules parts, the art visibly smaller).**

Raised and closed 2026-11-25 by the owner. Two parts: Goblin King's text is shorter (`+1 ATK cho mỗi "Goblin" khác trên sân của bạn.`; "khác" now means "ngoại trừ bản thân" in the counting convention: keyword explain, agent prompt, rules guide), and every detail face (normal, foil, full art, manga) draws its rules in `FitText` (`ui/src/components/card/FitText.tsx`): capped at `RULES_MAX_H` (45cqw, about a third of the card), the font steps down by 5% until the text fits, floor 70%; text still too tall at the floor lifts the cap rather than being cut or scrolled. Refits on resize. Stories `Components/Card/CardFace/LongRules`, `ShortRulesFullSize`.

## `WEB-015`

**In the shop, Enter on a pack tile only picked the pack; opening it needed a Tab to `Mở gói`.**

Raised and closed 2026-11-25 by the owner. `PackTile` takes `onOpen`: Enter (not a repeat) picks the tile's pack and opens it; a click still only picks it, and `Mở gói` stays. Story `Pages/ShopPage/EnterOnTileOpens`.

## `WEB-014`

**The catalog detail panel opens a card's Lua script and art prompt record in a viewer dialog with copy buttons.**

Raised 2026-11-25 by the owner; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-catalog-source-viewer-design.md`, plan `docs/superpowers/plans/2026-11-25-catalog-source-viewer.md`). Server: read-only `GET /api/cards/{id}/script` and `GET /api/cards/{id}/art` (`text/plain; charset=utf-8`, file name from loaded card data, opened through `os.Root`, 256 KiB cap, JSON 404 on any miss, behind the session gate; a token has an art record but no script; `Config.EffectsDir`). UI: the script name and `Có ghi chép prompt` in the detail are buttons, and `S` / `P` open the same `SourceDialog` (`ui/src/components/catalog/`), which fetches on open, shows a script as one code box and a record as prose plus one code box per fenced block (`splitFences`, an unclosed fence stays text), each with `Sao chép` / `Đã chép`; no copy button where `navigator.clipboard` is missing (plain HTTP). Esc closes only the dialog and the catalog keys stand down while it is open. Stories `Components/Catalog/SourceDialog/*`, `Pages/CardsPage/SourceViewer`, `PromptKey`.

## `EFX-008`

**Goblin Queen has no effect; the owner wants "Mỗi lượt: triệu hồi 1 Goblin từ tay", a summon that does not use the turn's normal summon.**

Raised 2026-11-25 by the owner, together with its cost `RUL-009` and the keyword question `EFX-009`. Nothing built; every point below is read from the code at `9ba4df8`, not measured.

**What exists.** `per_turn` (`EFX-005`) runs `on_activate` once per turn in Main 1/2. `ctx.summon_card(zone, id, slot, stance)` (`EFX-006`) already summons from the hand without using the turn's summon, ignores costs, and the unit may attack but not change stance that turn. `ctx.offer()` is allowed in `on_activate`. So the shape is: `on_activate` offers, `choice_options` lists the choices, `on_choice` calls `summon_card("hand", …)`.

⚠️ **The option list does not fit the 16-option limit as Slime/Dragon Egg build it.** One option per (Goblin card id in hand) × free slot × stance, plus skip. Goblin ids today: `goblin_scout`, `goblin_warrior`, `goblin_queen`, `goblin_king`. With 3 distinct Goblins in hand and 3 free slots that is 3 × 3 × 2 + 1 = **19**; with 4 it is 25. `engine.ValidateOptions` drops the whole offer above 16 (`TestDragonEggOptionsFitTheLimit` guards the same limit for the Egg).
**Owner decision (2026-11-25): three steps, one after the other: pick the card, then the slot, then the stance** (each step its own decision; skip offered at the first step). Each list stays small: at most 5 hand cards + skip, 3 slots, 2 stances. How a later step learns the earlier answers (the decision carries no state today, and scripts are stateless, `EFX-001`) is a design point: e.g. encode the answers so far in the next offer, or let the engine hold a pending multi-step choice.

⚠️ **Hidden information.** Decisions are public today (`EFX-002`): both seats see the options. Listing the Goblins in hand would show the opponent every Goblin the owner holds.
**Owner decision (2026-11-25): the opponent may learn only the Goblin that is summoned, never the other Goblins in hand.** So the card-picking step's **options must be private to the decider**: the opponent's view (WS and MCP) shows that a decision is open and whose it is, but not its options; the answer then reveals only the chosen card, which the summon reveals anyway. This is a deliberate exception to "decisions are public": write it in CLAUDE.md's **Hidden information** and guard it with a test like `TestDecisionNoHandLeak` (no MCP result names a human hand card other than the one summoned). The slot and stance steps can stay public. ⚠️ Dragon Egg's options still reveal "Whelp in hand: yes/no" publicly (`EFX-006`); whether to move it to the private form too is a separate call.

**Owner decision (2026-11-25): "Goblin" = the card's name contains "Goblin"** (case-sensitive substring, Hiện diện's `contains`). `has_card`/`summon_card` work by card id, so hard-coding the four ids is out (it would silently miss a new Goblin card); a new read-only call is needed, e.g. `ctx.hand_ids({contains = "Goblin"})`, listing the distinct matching ids in the owner's own hand. It reads the hand, so its result may only reach the decider (see above).

**Interactions to settle.** The Queen may summon a Goblin King from hand: effect summons ignore Hiện diện, and the Queen is on the field anyway, so it is consistent. A second Goblin Queen in hand counts as a Goblin (summoning it ignores its own Hiến tế cost). Once per turn is per Queen unit (`Unit.Activated`), so two Queens give two summons.

→ `internal/effects/sandbox.go` (`summon_card`, `has_card`), `internal/engine/decision.go` (`ValidateOptions`), `data/cards/effects/dragon_egg.lua` (the nearest pattern), spec `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`.
Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). Goblin Queen: `Mỗi lượt`, Triệu hồi ĐB 1 "Goblin" (not King, Queen) from hand, cost `Hiến tế (1 "Goblin")`; three steps (private card step + `Bỏ qua`, public slot, public stance). Shipped as Lua API v5: `ctx.offer{ step, private }` (also in `on_choice`, opens before other queued offers), `ctx.step`, `ctx.hand_cards{ name|contains, except }` (returns `{id, name}`, not `hand_ids`); `has_card` / `hand_cards` only in a private decision's hooks. Engine: `Decision.private`, the non-decider sees `options: []`, the answer `decision` event carries `label`. Guards: `TestGoblinQueenFlow`, `TestPrivateDecisionHiddenFromOpponent`, `TestPrivateDecisionNoHandLeak`.

## `EFX-010`

**Dragon Egg's options tell the opponent whether the owner's hand and deck hold a Dragon Whelp; the owner wants that choice private.**

Raised 2026-11-25 by the owner. Today this is the documented exception in CLAUDE.md's **Hidden information** (`EFX-006`): `Từ tay` / `Từ deck` present or absent, and "no decision while a slot is free" means neither holds one.
**Wanted:** the opponent learns only the Whelp that is summoned and where it came from (the `summon` event's `from: "deck"` and the hand/deck counts already show the source). Reuse the private-decision mechanism `EFX-008` needs (options visible to the decider only, in WS and MCP), so build `EFX-008`'s first. **Owner decision (2026-11-25): with no Whelp in hand or deck, the Egg still opens a (private) decision whose only option is `Bỏ qua`**, so "no decision" never tells the opponent the Whelp is missing. **Owner decision (2026-11-25): a full field also shows the lone `Bỏ qua`, and the decision opens only after the Egg has left the field**, so its slot counts as free for the Whelp. That order already holds today: the Egg is removed when destroyed and the offer opens after the action resolves (`openNextDecision`), so `free_slots` sees the Egg's slot empty. The field can then be full only if an earlier queued decision filled that slot; keep a test that pins "Egg's slot is offered". ⚠️ Today an empty option list drops the offer, so the lone-`Bỏ qua` case needs the script (or the engine) to return it explicitly. Remove the exception from CLAUDE.md when done; `TestDecisionNoHandLeak`-style test.
→ `data/cards/effects/dragon_egg.lua`, `internal/engine/decision.go`, `internal/engine/view.go` (`viewDecision`), CLAUDE.md § Hidden information.
Closed 2026-11-25 with `EFX-008` (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). Dragon Egg: Bị phá opens a private source step (`Từ tay` / `Từ deck` only when present, plus `Bỏ qua`) whenever a slot is free, even with no Whelp, then a public slot and stance step; the CLAUDE.md exception is replaced by the private-decision rule. `TestDragonEggOptionsFitTheLimit` is replaced by `TestDragonEggStepOptions`; also `TestDragonEggNoWhelpStillAsks`, `TestDragonEggSkip`.

## `RUL-009`

**Hiến tế takes any own monsters; Goblin Queen's cost "Hiến tế (1 "Goblin")" needs it to take only monsters whose name matches.**

Raised 2026-11-25 with `EFX-008`. Nothing built; read from the code, not measured.

**What exists.** `cost.sacrifice: 1-3` (`RUL-005`) is a bare count; the sacrifice sets are enumerated in `internal/engine/actions.go` and any own monster or token qualifies. Hiện diện (`RUL-007`) already has the name matcher (`Presence.Matches`, `name` = equality, `contains` = substring, case-sensitive).

**Shape to decide.** For example `cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } }`, reusing Hiện diện's YAML and matcher, and shown as `Hiến tế (1 "Goblin")`. Every legal sacrifice set then holds only matching monsters; `legal` lists only those, so the UI's sacrifice step and the agent need no new rule code. The rules text, the keyword explain, the agent prompt and HowToPlay change with it.

⚠️ **Not the same as Hiện diện.** Hiện diện requires a matching monster to *stay*; this one *spends* it. With both on one card (none today), the sacrificed Goblin must not be the one that meets the presence: the existing "at least one matching monster stays outside the set" rule covers it, but needs a test.

→ `internal/cards/cards.go` (`Cost`), `internal/engine/actions.go` (sacrifice sets), `internal/engine/types.go` (`Presence`), spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`.
Closed 2026-11-25 with `EFX-008` (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). `cost.sacrifice_match: {name | contains}` (needs `sacrifice`, same matcher as Hiện diện); legal sacrifice sets hold only matching monsters, tokens count; shown `Hiến tế (1 "Goblin")` / `Hiến tế (1 đúng tên "X")`. Guards: `TestSacrificeMatchOnlyMatchingSets`, `TestSacrificeMatchTokens`, `TestSacrificeMatchWithPresence`.

## `EFX-016`

**Squire (3/2, common) evolves: Thiện → Elite Swordsman, Ác → Dark Knight.**

Raised 2026-11-25 by the owner; closed 2026-11-25 with `EFX-011` (spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`). Squire lists `turn_end` (+1 Thiện counter when it did not attack, `ctx.attacked`), `kill` (+1 Ác counter) and `per_turn` (with 2 of either kind, sacrifice itself and Triệu hồi ĐB Elite Swordsman or Dark Knight from hand or deck; the activation is gated by `can_activate` and the choice is private). The two kinds coexist, each capped at 2. Guards: `TestSquire*` (`internal/effects/squire_test.go`).

## `EFX-011`

**Dragon Whelp (7/5, epic) grows toward a Legendary Dragon: Tiêu diệt adds a counter (max 2); with 2, sacrifice it to special-summon one.**

Raised 2026-11-25 by the owner: "Mỗi lần tiêu diệt quái được cộng dồn 1 token (max 2). Hy sinh lá này với 2 token có thể triệu hồi Legendary Dragon từ tay hoặc deck." **Owner decision (2026-11-25): a counter** ("token" in the request was a slip; tokens are summoned monsters); the gain is passive (Tiêu diệt), the sacrifice is the activated effect.
Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`). Shipped: per-unit counters (`Unit.Counters`, `engine.CounterKinds` Trưởng thành / Thiện / Ác, `engine.MaxCounters` 2, `counters` in the views, a `counter` event, lost when the unit leaves the field); the trigger `turn_end` "Cuối lượt" (End phase start, after both self-destruct passes, the current player's field in slot order, tokens skipped); Lua API v6 (`ctx.counter`, `ctx.add_counter`, `ctx.attacked`, `ctx.self_slot`, `ctx.sacrifice_self()`, hooks `on_turn_end` and `can_activate`); self-sacrifice through the shared `sacrificeUnit` path (Xuống mộ, no Bị phá). The Whelp lists `kill` and `per_turn` and Triệu hồi ĐB Legendary Dragon from hand or deck through a private choice. UI: `CounterPills` on the board and in the detail, a log line, keyword colour lime, a "Counter và Cuối lượt" section in the rules dialog and `docs/HowToPlay.md`. Guards: `TestWhelp*`, `internal/engine/{counters,turnend,selfsac}_test.go`, `internal/effects/counters_test.go`, `internal/mcpserver/counters_test.go`, `TestPromptCountersAndEvolutions`.

## `WEB-018`

**The source viewer highlights Lua, renders prompt records as Markdown, and copies with a small icon.**

Raised 2026-11-26 by the owner (screenshots of Goblin King's script and record): the Lua was plain grey text, the record showed raw Markdown (`#`, `**`, backticks), and each code box spent a whole row on a "Sao chép" text button. Closed 2026-11-26.
- **Lua:** `highlight.js` core with only the Lua grammar registered (`highlightCode`, `ui/src/utils/highlight.ts`); token colours are Chakra palette tokens on the dark panel (`CODE_COLOURS` in `SourceDialog`). highlight.js escapes the source, so the injected HTML holds only its own `hljs-*` spans (`highlight.test.ts` pins the escaping).
- **Records:** `react-markdown` + `remark-gfm`; raw HTML is not rendered (story `RawHtmlIgnored`); fenced blocks become the same code boxes, coloured when their language is registered. The hand-written `splitFences` and its tests were removed. ⚠️ An unclosed fence now runs to the end of the record (CommonMark) instead of staying prose; story `UnclosedFence` pins the new behaviour.
- **Copy:** an `IconButton` (`LuCopy`, `LuCheck` for 1.5 s after a copy) in the code box's top-right corner, `aria-label` `Sao chép` / `Đã chép`, still hidden without `navigator.clipboard`.
- Dependencies added: `highlight.js` 11.11.1, `react-markdown` 10.1.0, `remark-gfm` 4.0.1.
Gates: `tsc -b`, eslint, vitest unit 394, storybook 364 (SourceDialog 8), `storybook build`.

## `WEB-004`

**The agent panel no longer shows the payload of the agent's tool results, and the prompt asks the agent not to name unplayed cards.** ~~The agent panel shows `tool_result` text (up to 500 chars of `wait_for_my_turn` JSON) and the agent's reasoning, so the human can read the agent's hand.~~

Raised 2026-11-19 in the final review. A design question, not a bug: the spec wants the agent's thinking visible and its anti-goal covers leaks toward the agent only. Decide whether to redact the agent's hand from the panel.

Closed 2026-11-26, owner chose option A of three (A: never forward a result's payload; B: forward it with the hand and private options deleted; C: keep it as a debugging view and refuse). B was rejected because every new secret field in a view would have to be added to a delete list, and a forgotten one leaks silently; A cannot leak a field it never sends.
- **Server:** `ParseLine` (`internal/agent/stream.go`) forwards a successful `tool_result` with empty text. A tool error keeps its message before ". Legal:" (the legal ids can name hand or deck cards, e.g. a private step's `choose:pick:<card id>`), with every `choose:` id masked as `choose:…`, at most 200 runes (`errorSummary`). `runs/<id>/agent-stream.jsonl` still holds the full stream.
- **UI:** `AgentPanel` shows "kết quả (ẩn: có thể chứa bài trên tay)" for a result and the error text for an error; basic view still hides both.
- **Prompt:** `claude.md.tmpl` tells the agent the opponent reads every word it writes and every `reason`, and never to name, count or place an unplayed hand or deck card, private options included. ⚠️ This is a request to the model, not a filter: the agent's free text is not checked. Measure it in a real match before relying on it.
- Tests: `TestParseLineToolResultHidesPayload` (a hand, a private choose id and a Legal list in success and error results; nothing of them in the forwarded JSON), `TestParseLineFixture` (the recorded `pong` result arrives empty), the workdir prompt test (the two new prompt sentences), stories `Panel/AgentPanel` `Advanced` / `Basic` / `Toggle`.

## `WEB-013`

**A dropped match socket now checks the session, and a lost session drops to the login screen.** ~~A WebSocket refused with 401 mid-match shows the duel's socket error instead of the login screen.~~

Raised 2026-11-25 in the final review of `ACC-001`. The browser cannot read a refused upgrade's status, so `DuelPage` just sees the socket fail (logged out in another tab, or the 30-day session expired). Wanted: on a WS failure call `getMe()` and, on `null` (401), drop to the login screen (the same path as the REST 401 handler in `ui/src/apis/http.ts`).
→ `ui/src/pages/DuelPage.tsx`, `ui/src/App.tsx`, `ui/src/apis/auth.ts`.

Closed 2026-11-26 as the entry wanted, with no server change (the server already refuses `/ws/` with 401 before the upgrade).
- `notifyUnauthorized` (`ui/src/apis/http.ts`) is now the one path for "session gone"; the two REST 401 checks call it.
- `checkSession(me = getMe)` (`ui/src/apis/auth.ts`): true while the session holds; false after `notifyUnauthorized` on a 401; **null when the check itself fails** (server down, network), which logs nobody out. ⚠️ That third case matters: a server restart drops every socket, and a check that treated an error as "logged out" would throw every player to the login screen.
- `useMatch` calls it on every `lost` connection event (at most once per drop; the link gives up after three), through a ref so a new function per render never reconnects the socket. Injectable as `deps.checkSession`.
- Tests: `apis/auth.test.ts` (401 → handler, valid → nothing, failure → nothing), story `Pages/DuelPage` `DropChecksSession` (a drop checks once, reconnecting does not). Mutation: removing the call in `useMatch` fails the story.

## `COL-007`

**The BAS pack costs 100 vàng, and a new account starts with 1000 vàng: ten packs to build a first deck.**

Raised and closed 2026-11-26 by the owner, as the first piece split off `COL-006` ("tách col6, làm phần giá gói trước").
- **Price:** `data/packs/bas_booster.yaml` `price: 100` (was 0). `TestLoadBasBooster` pins it.
- **Starter wallet:** `collection.StarterBalance = 1000`; `GrantStarter(ctx, db, userID)` inserts the wallet with `ON CONFLICT (user_id) DO NOTHING`, so an existing wallet is never topped up and a second call pays nothing. It runs through a new `auth.Service.OnRegister` hook **inside the transaction that inserts the user** (`Register` now uses `RunInTx`), so an account and its starter wallet exist together or not at all; a hook error rolls the user back and the name stays free. `cmd/arena` wires `authSvc.OnRegister = col.GrantStarter`.
- ⚠️ **Accounts created before this change are not topped up** (the owner asked for new accounts, "từ bây giờ"): their wallet stays as it is, and one at 0 cannot open a pack until earning (`COL-006`) or a manual grant exists.
- **UI:** the shop reads `Giá: 100 vàng` / `Số dư: 1000 vàng`. `PackOpening` takes `canOpenAgain` (`ShopPage` passes `balance >= price`, true while the balance is unknown): "Mở tiếp" is disabled with "Không đủ vàng để mở tiếp" and Enter in the overview does nothing. This closes the minor left by `COL-004` ("Mở tiếp skips the balance check"); the server still answers 402 to anything that slips through.
- Tests: `TestGrantStarter` (1000 once, existing wallet kept), `TestRegisterRunsOnRegister` (hook gets the new id inside the tx), `TestRegisterHookErrorRollsBack` (no user left, name free), `TestLoadBasBooster`, story `Shop/PackOpening` `NextPackUnaffordable` (mutation: removing the Enter guard fails it), `Pages/ShopPage` balance story with the `vàng` unit. `docs/HowToPlay.md` states the price and the starter gift.

## `EFX-020`

**Three Bất tử / Thu hồi orderings that were right in `internal/engine/battle.go` are now pinned by tests; no engine code changed.**

Raised 2026-11-26 in the final review of `EFX-012` / `EFX-014`, closed the same day. Every ordering already held: the tests passed on first run, so this is test debt, not a bug.
- **A saved defender, attacker's `after_attack` still runs:** `TestUndyingSavedDefenderAttackerStillSelfDestructs` (`undying_test.go`): `protect`, then `self_destruct(after_attack)`, then `destroy`; the defender stays with `UndyingUsed` 1, the attacker is in the graveyard.
- **A recaller that self-destructs `after_attack` does not return:** `TestRecallNotAfterSelfDestruct` (`recall_test.go`): no `return` event, card in the graveyard, hand size unchanged.
- **A battle that ends the game leaves the recaller on the field:** `TestRecallNotAfterGameOverInBattle`, the battle twin of `TestRecallNotAfterGameOver` (direct attack).
- **The reset through real turns:** `TestUndyingResetsAcrossRealTurns` passes real `end_turn` actions through `Apply` and checks `undying_used` is back at 0 at the opponent's turn start and again at the owner's next turn. `TestUndyingResetsEveryTurnStart` (the direct `drawPhase()` call) is kept.
- **Mutations (each reverted by editing back; `git diff` of `battle.go` and `phase.go` empty after):** skip `afterAttack` when the defender was saved fails the first test; dropping the same-`*Unit` check in `recall` fails `TestRecallNotAfterSelfDestruct`; dropping the `g.over` guard in `recall` fails `TestRecallNotAfterGameOverInBattle`; removing the `UndyingUsed = 0` reset in `drawPhase` fails `TestUndyingResetsAcrossRealTurns`.

## `AGT-007`

**The agent prompt's rule numbers now come from the match's `engine.Ruleset`; `claude.md.tmpl` no longer states them as fixed text.**

Raised 2026-11-19 in the final review, closed 2026-11-26. It was correct only while every match used `DefaultRuleset`.
- **Templated:** deck size (`DeckSize`), opening hand (`StartHand`), the hand limit at End (`MaxHand`, twice), field slots and their ids (`MaxField`, ids `0..MaxField-1`), Phép/Bẫy slots (`SpellSlots`, twice), whether the first player draws on turn 1 (`FirstPlayerDrawsTurn1`) and whether a monster may attack the turn it is summoned (`SummonedCanAttack`). HP already came from `MaxHP()`.
- **Plumbing:** `engine.Game.Rules()` and `match.Match.Rules()` return the Ruleset (`SpellSlots` already defaulted by `engine.New`); `PrepareWorkdir` passes it as `Rules` plus `SlotIDs`.
- **Both conditional sentences match the engine:** `FirstPlayerDrawsTurn1` gates the turn-1 draw in `phase.go`, `SummonedCanAttack` gates the attack in `actions.go`.
- Test: `TestWorkdirRulesFromRuleset` renders a non-default Ruleset (HP 25, hand 4, field 4, deck 20, hand limit 6, 2 spell slots, first player draws, no attack on summon) and checks every number and both sentences, and that no default number or sentence remains. The default render is unchanged.

## `EFX-041`

**An equip spell can be limited to one faction and can grant Bất tử.**

Raised 2026-11-27 for Giáp vảy rồng (`EFX-032`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-equip-grants-design.md`, plan `docs/superpowers/plans/2026-11-27-equip-grants.md`.
- **Data:** `equip: {atk?, undying?, faction?}`; at least one of `atk` / `undying`, each 1-9; `faction` an id from `engine.Factions`. `atk` is now absent in the view JSON for an undying-only equip.
- **Engine:** a faction-limited equip lists `cast:<hand>:<slot>` only for own units of that faction (tokens never match). A unit's Bất tử saves are `card.undying` + the `undying` of its attached equips; battle reads the sum. Unit views carry `undying_bonus` (omitted when 0). When the equip leaves, the grant leaves and `undying_used` stays as counted.
- **UI:** `effectiveUndying(unit)` feeds the field shield, the `hết Bất tử lượt này` note and the `Bất tử (N)` chip for a unit on the field; hand, catalog, deck builder and graveyard keep the printed value. Story `Duel/DuelTable` `EquipGrantsUndying`.
- **Agent prompt and rules text:** the Trang bị bullet in `claude.md.tmpl` names the Phe limit and `undying_bonus`; `HowToPlay.md` and `HowToPlayDialog.tsx` say the same sentence.
- **Left open:** when it closed no card used it yet; Giáp vảy rồng (Dragon Scale Armor, no 39) and Rìu Goblin (Goblin Axe, no 41) shipped 2026-11-27 using it. Granting `taunt` / `recall` was kept out ("ship only `undying` now"; `taunt` came later with `EFX-047`).

## `EFX-044`

**An environment spell can carry a once-per-turn ability (`activate:env`), and Goblin Village ships (Lua API v18).**

Raised 2026-11-27 for Làng goblin (`EFX-033`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-env-activate-design.md`, plan `docs/superpowers/plans/2026-11-27-env-activate.md`.
- **Data:** an environment may list `effects` with only the trigger `per_turn` (script, optional `can_activate`); `text:` stays required on an environment. A passive environment is unchanged.
- **Engine:** legal action `activate:env` (type `activate`), owner only, own Main 1 / Main 2, no decision open, once per turn. The mark (`SideView.env_activated`, omitted when false) resets at the owner's turn start, when a new environment replaces the old and when the zone is destroyed. Events: `activate` with `zone: "env"`, then `effect` (`detail` `per_turn`).
- **Lua API v18** (stacked on the traps' v17, `RUL-012`): `ctx.destroy_spell` is allowed in `on_choice` of a `per_turn` decision as well as a cast (checked in the sandbox and in `EffectAPI.DestroySpell`); `ctx.sacrifice` no longer refuses a decision with no source unit (an environment's decision), while the unit-only calls (`sacrifice_self` and the like) fail cleanly there.
- **Card:** Goblin Village (`goblin_village`, no 36 after Ancient Oath took 35 in `RUL-012`, spell, environment, epic, Phe Goblin), art `goblin_village.webp`. A public first step `summon` / `destroy` / `skip`, each branch listed only while it can run. Summon is Goblin Queen's private steps without King and Queen. Destroy picks an own Goblin (`sac:<slot>`, labelled "<name> (ô N)" so two same-name Goblins differ), then an opponent spell; the sacrifice happens when the spell is picked, so skipping costs nothing. One ability per activation, not each once.
- **UI:** your own environment is a cursor stop with "Kích hoạt" while `activate:env` is legal, and the zone is dimmed while `env_activated`. The card draws its effect once: the UI skips `text` when an effect body exists (`hasEffectBody`), so the loader-required `text:` does not show twice. Stories `Pages/DuelPage` `EnvironmentActivate` / `EnvironmentActivated`.
- **Agent prompt and rules text:** `claude.md.tmpl` names `activate:env`, `env_activated` and Goblin Village's branches (`TestPromptFieldSpells`); `HowToPlay.md` and `HowToPlayDialog.tsx` say the same.
- **Rejected:** relaxing the loader so an environment with effects needs no `text` (a second rule for one case; the UI rule is one line).
- **Guards:** `TestDestroySpellInPerTurnChoice`, `TestDestroySpellStillRaisesElsewhere`, `TestGoblinVillage*` (`internal/effects`), `TestDestroySpellOnlyInCastOrPerTurnChoice`, `TestEnvChoiceSacrificesOwnUnit`, `TestEnvActivateUnitCallsFail` (`internal/engine`), `TestGoblinVillagePrivateStepNoLeak` (`internal/mcpserver`), vitest `cursor` and `rulesLines`.

## `EFX-045`

**A trigger on healing (`heal`, "Khi hồi máu"), and Sylvan Sovereign ships (Lua API v20).**

Raised 2026-11-27 for Thần rừng (`EFX-034`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-heal-trigger-design.md`, plan `docs/superpowers/plans/2026-11-27-heal-trigger.md`.
- **Keyword:** `heal`, label "Khi hồi máu", theme token `keyword.heal` (sea green `#047857`, on dark `#6ee7b7`); the 20th keyword. Monsters only.
- **Engine:** `TriggerHeal = "heal"`, `hookHeal` and the optional interface `engine.HealEffects` (asserted like `CastGate`). `effectAPI.Heal` fires it after a heal that gained at least 1 HP, once for each own non-token unit that lists the trigger, in slot order, each with an `effect` event (`detail` `heal`); it stops at game over and runs only when the effects implement the interface. A heal of 0 (full HP, game over) fires nothing, so there is no loop.
- **Lua API v20** (stacked after `EFX-039`'s v19, `on_summoned`): hook `on_heal(ctx, amount)` (`amount` an integer, the HP actually gained). Only `ctx.damage` acts there; the read-only getters answer (`owner_hp`, `max_hp`, `max_field`, `hand_count`, `spell_cards`, `counter`, `free_slots`); everything else raises, `heal` included, so a heal never sets off another.
- **Card:** Sylvan Sovereign (`sylvan_sovereign`, no 38, "Thần Rừng", 7/7 legendary, Phe Rừng, Hiến tế 2): "đối thủ mất số HP bằng số HP bạn vừa hồi." No art yet. Owner decision 2026-11-27: damage equals the HP healed, no cap; two Sovereigns add up; nerf later if needed.
- **UI:** no code change: the log reads the heal line, then the `effect` line led by the keyword, then "<dealer> gây N sát thương (Sylvan Sovereign)". Vitest `describeEvent` "effect line of the heal trigger reads 'Khi hồi máu'"; story `Pages/DuelPage` `SovereignHealDamage`.
- **Agent prompt and rules text:** `claude.md.tmpl` has a Sylvan Sovereign line (`TestPromptHealers`); `HowToPlay.md` and `HowToPlayDialog.tsx` add the keyword and the card.
- **Guards:** `TestHealTrigger*` (`internal/engine/heal_trigger_test.go`), `TestOnHealAllowList`, `TestOnHealLoadRules`, `TestSylvanSovereign*`, `TestTwoSovereignsAddUp`, `TestSovereignStopsAtGameOver`, `TestSovereignOpponentHealNothing` (`internal/effects/sylvan_sovereign_test.go`), `TestSovereignDamageInAgentView` (`internal/mcpserver`), pool pin `TestBasicPoolHasThirtySevenCardsNormalFirst`.

## `EFX-047`

**An equip spell can grant Khiêu khích, and Knight's Shield ships.**

Raised 2026-11-27 for Khiên hiệp sĩ (`EFX-035`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-equip-taunt-design.md`, plan `docs/superpowers/plans/2026-11-27-equip-taunt.md`.
- **Data:** `equip: {atk?, undying?, taunt?, faction?}`; at least one of `atk` / `undying` / `taunt`; `taunt` is a boolean, `true` only. In the view JSON `taunt` is absent when false.
- **Engine:** a unit counts as a taunt monster when its card has `taunt` or any attached equip grants it (`effectiveTaunt`); the attack-target rule reads that. When the equip leaves, the grant leaves. Unit views carry `taunt_granted` only when the taunt comes from an equip and the card does not print it.
- **Card:** Knight's Shield (`knights_shield`, no 34, `BAS-034`, spell, equip, rare, Phe Hiệp sĩ): "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích." Art `knights_shield.webp` on `normal` and `foil` (record `data/cards/art/knights_shield.md`).
- **UI:** `effectiveTaunt(unit)` feeds the Khiêu khích chip of a unit's detail on the field; hand, catalog and deck builder keep the printed value. Stories `Duel/DuelTable` `EquipGrantsTaunt` and `EquipTauntInHand`.
- **Agent prompt and rules text:** the Trang bị bullet in `claude.md.tmpl` names the granted Khiêu khích and `taunt_granted`; `HowToPlay.md` and `HowToPlayDialog.tsx` say the same sentence.
- **Guards:** `TestEquipTauntLoaded`, `TestEquipNeedsAGrant`, `TestKnightsShieldShipped`, and the engine tests `TestEquipTauntRestrictsTargets`, `TestEquipTauntGoneWhenEquipDestroyed`, `TestEquipTauntGoneWhenUnitLeaves`, `TestEquipTauntOnPrintedTauntNoFlag`, `TestEquipTauntInBothViews`, `TestEquipTauntOnToken` (`internal/engine/field_spells_test.go`).

## `EFX-042`

**A spell's cast can pay HP, add a counter to a chosen own unit, and read the owner's field in its gate (Lua API v16).**

Raised 2026-11-27 for Long mộ and Tim rồng (`EFX-032`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-spell-cast-cost-design.md`. No card ships in this change.
- **`ctx.pay_hp(n)` in `on_cast`:** same rules as in `on_activate` (integer 1-99, owner HP above `n`, a `cost` event). A script error everywhere else, `on_choice` of a cast included: the cost belongs to the cast, not to a later answer. A card keeps the spell from being thrown away with its own gate (`can_cast` = `ctx.owner_hp() > n`).
- **`ctx.add_counter(kind, slot)`:** only in `on_choice` of a `cast` decision; the slot must hold one of the owner's units (tokens count). An empty or out-of-range slot, a non-integer slot, an unknown kind or any other hook is a script error. At the cap nothing changes and no event is emitted. The one-argument form is unchanged (`kill` / `turn_end`, the source unit) and still raises in a cast choice. Engine side: `EffectAPI.AddCounterAt(kind, slot)` enforces hook, trigger and own slot itself, so the sandbox guard is not the only one.
- **`ctx.own_field()` in `can_cast`:** read-only, the field is public (Tim rồng's gate needs a Dragon Whelp there).
- **Rejected:** a separate `add_counter_at` name (one more name for the same action); paying HP in `on_choice` (a player could pay after seeing the options and skipping).
- **Left open:** Long mộ also needs a graveyard read in `can_cast`: `EFX-049`.
- Guards: `TestPayHPInOnCast`, `TestPayHPRaisesInCastChoice` (renamed `TestPayHPInCastChoice` in Lua API v32, EFX-055 card 6), `TestPayHPOnlyInActivateAndCast`, `TestAddCounterSlotInCastChoice`, `TestAddCounterSlotArgsValidated`, `TestAddCounterSlotRaisesOutsideCastChoice`, `TestOwnFieldInCanCast`, `TestOwnFieldOnlyInChoiceAndGate` (`internal/effects`), plus `TestPayHPRaisesInCanCast` (`internal/effects`) and the engine tests `TestPayHPInCast`, `TestPayHPRefusedInCastChoice`, `TestAddCounterAtInCastChoice`, `TestAddCounterAtRefused`, `TestOwnFieldInCastGate` (`internal/engine/cast_test.go`).

## `EFX-043`

**"Triệu hồi thường" is an in-text term, and the `summon` event of a normal summon says so (`normal: true`).**

Raised 2026-11-27 for Baby Goblin and Bẫy goblin (`EFX-033`), closed 2026-11-27. Spec `docs/superpowers/specs/2026-11-27-normal-summon-design.md`. No card uses the term yet.
- **Keyword:** `normal_summon`, label "Triệu hồi thường", `InText: true`, theme token `keyword.normal_summon` (steel blue `#334e68`, on dark `#9fb3c8`), right after `special_summon`. Its explain says what is and is not one: a hand summon with the turn's summon, cost paid; Triệu hồi ĐB, tokens and effect summons never are. `EffectText`, the rules guide and the agent prompt pick it up from `/api/keywords`.
- **Engine:** `Event.Normal bool` (JSON `normal`, omitted when false), set only on the `summon` event of `summon:*` (with or without a sacrifice / cost). Effect summons (`placeEffectUnit`) and tokens never set it, so `from` is no longer the only clue. It is in both the owner's and the opponent's view.
- **Left for later:** `EFX-039`'s on-summon trigger and the summon window of `RUL-012` read this marker; neither is built here.
- Guards: `TestNormalSummonMarked`, `TestNormalSummonWithSacrificeMarked`, `TestEffectSummonsNotNormal`, `TestNormalMarkerInBothViews` (`internal/engine/normal_summon_test.go`); vitest `effectTerms` "colours Triệu hồi thường and Triệu hồi ĐB in one body"; story `Card/EffectText` `NormalAndSpecialSummon`.

## `EFX-039`

**A monster can trigger on its own Triệu hồi thường (`summoned`, hook `on_summoned`); Baby Goblin is the first card.**

Raised 2026-11-26 as one half of `EFX-036`'s split, built 2026-11-27 for Baby Goblin (`EFX-033`). Spec `docs/superpowers/specs/2026-11-27-summon-trigger-design.md`, plan `docs/superpowers/plans/2026-11-27-summon-trigger.md`.
- **Owner decisions (2026-11-27):** only the on-summon trigger is built now (the phase-start trigger moved to `EFX-050`, no card needs it); Baby Goblin's effect is optional (`Bỏ qua`); the label is "Khi được Triệu hồi thường".
- **Rules:** monsters only (a load error on a spell, a trap or a token). Only a Triệu hồi thường (`summon:*`) fires it, after the existing summon order (hand, HP, sacrificed leave, `summon`, sacrificed to the graveyard): an `effect` event (`detail` `summoned`), then `on_summoned`, only while the game is not over and the same unit is still in its slot. Triệu hồi ĐB (`summon_card`, `summon_self`), tokens and any effect placement never fire it, so a Baby Goblin placed by another one does not chain. `on_summoned` may `offer`, `draw`, `summon_token`, `heal`, `damage`. Engine side: the optional interface `engine.SummonEffects`, asserted like `CastGate`.
- **Rulings:** name_vi "Goblin Con"; three private steps like Dragon Egg (source, slot, stance; the first opens while a slot is free even with no pup anywhere, so the opponent learns nothing); the card is no 37 and the Lua API is v19 because Goblin Village (`EFX-044`, no 36, v18) merged first; an offer made from `on_summoned` carries no source unit, so `ctx.self_slot` is unavailable in its choice hooks (controller ruling; Baby Goblin does not need it).
- **Left open:** the phase-start trigger (`EFX-050`, shipped 2026-11-28 as `turn_start`) and a summon response window for Bẫy goblin (`RUL-012`, `EFX-033`); Baby Goblin's art is owner-made (`baby_goblin.webp`, both printings).
- Guards: `TestBabyGoblinTextMatchesData`, `TestBabyGoblinSummonsFromHand`, `TestBabyGoblinSummonsFromDeck`, `TestBabyGoblinSkip`, `TestBabyGoblinNoChain`, `TestBabyGoblinOpensWithNoneLeft`, `TestBabyGoblinNoSlotNoOffer` (`internal/effects/baby_goblin_test.go`), `TestBabyGoblinPrivateStepNoLeak` (`internal/mcpserver`), `TestPromptBabyGoblin` (`internal/agent`).

## `RUL-014`

**An environment can make its owner's monsters of one card id count as more than 1 sacrifice; Dragon Sanctuary makes a Dragon Egg count as 2.**

Raised 2026-11-27 for Thánh địa loài rồng (`EFX-032`), closed 2026-11-27. No spec: the TODO entry's proposals were taken as the design.
- **Data:** `environment: {sacrifice_weight: {id, weight}}` (`engine.SacrificeWeight`), engine-owned, no script. `weight` 2-`MaxSacrificeWeight` (3); `id` must name a monster card of the pool (a spell, a token or an unknown id is a load error).
- **Rules:** only the **owner's** environment weighs, and only the owner's monsters with that card id (never a token, even one with the same id). `sacrifice_match` and Hiện diện filter first, so an Egg still counts only where it matches.
- **Rulings (the TODO's proposals):** over-pay is allowed (an Egg alone pays Hiến tế 1, the extra point is lost); the listing keeps only **minimal** sets (total >= cost, dropping any one unit falls short), by size then lexicographic, which with every weight 1 is exactly the old `combinations(candidates, cost)` order, so nothing else changed.
- **UI:** the stance menu shows the card's printed Hiến tế, not the slot count; the hint reads `Chọn quái để hiến tế (cần N vật hiến tế)` when a set can be smaller than the cost; a choice completes when it equals a legal set (minimal sets never contain one another).
- **Card:** Dragon Sanctuary (no 45, `dragon_sanctuary`, Thánh Địa Loài Rồng), epic Môi trường, Phe Rồng: +1 ATK to Phe Rồng monsters on both fields, Dragon Egg weighs 2. Art `dragon_sanctuary.webp` (normal, foil, fullart), record `data/cards/art/dragon_sanctuary.md`.
- **Left open:** a card needing both named sacrifices and weights (`RUL-016`).
- Guards: `TestSacrificeWeight*` (`internal/engine/sacrifice_weight_test.go`), `TestEnvironmentSacrificeWeightLoaded`, `TestEnvironmentSacrificeWeightValidated` (`internal/cards/spell_test.go`), `TestPromptSacrificeWeight` (`internal/agent`), vitest `a weighted unit completes the choice alone (RUL-014)` and `a weighted sacrifice (RUL-014) still shows the card's Hiến tế cost`, story `Pages/DuelPage` `SacrificeWeighted`.

## `RUL-016`

**A Hiến tế cost can name each monster it takes (`sacrifice_all`), and a card can refuse every Triệu hồi ĐB (`no_special_summon`); Knight Commander is the first.**

Raised 2026-11-27 for Thống Lĩnh Hiệp sĩ (`EFX-035`), closed 2026-11-27. No spec: the TODO entry's proposals were taken as the design.
- **Data:** `cost: {sacrifice_all: [{name|contains|faction}, ...]}`, 1-3 entries, each parsed like `sacrifice_match`. It replaces `sacrifice` and `sacrifice_match` (a load error with either); the loader sets `Cost.Sacrifice` to its length, so every reader of the count (menus, the agent, Hiện diện checks) keeps working. Engine side `Cost.SacrificeAll` is a `*[]Presence` so `Cost` stays comparable (tests compare costs with `==`); read it through `Cost.Requirements()`.
- **Rules:** a set is legal only when each requirement takes a **distinct** unit it matches (`fillsRequirements` tries every assignment, at most 3!). A token matches only by the name it carries, never by faction. Hiện diện still applies on top.
- **`no_special_summon: true`** (the TODO's proposal: a flag, not implied by the cost, since Triệu hồi ĐB ignores costs): monsters only; `summon_card` and `summon_self` refuse the card with `ErrBadSummon` (a script error, nothing moves).
- **Rulings:** sacrifice weights (`RUL-014`) do not apply to a named cost: a weighted unit fills one requirement (the TODO said combine only if a card needs both). The flag has no keyword of its own: the UI chip reads `Chỉ Triệu hồi thường` and explains itself with the `normal_summon` term. Only `Hiến tế` sits in the no-wrap chip and the requirements follow as wrapping text (like Hiện diện), because the full `Hiến tế (1 đúng tên "Elite Swordsman" + 1 đúng tên "Dark Knight")` overflowed the rules box (an axe contrast failure in the story).
- **UI:** the cost reads `Hiến tế (1 đúng tên "A" + 1 đúng tên "B")`; the sacrifice step hint spells the requirements out; the engine lists only the legal pairs, so the step needs no other change.
- **Card:** Knight Commander (no 46, `knight_commander`, Thống Lĩnh Hiệp Sĩ), legendary 9/8, Phe Hiệp sĩ: `sacrifice_all` Elite Swordsman + Dark Knight, `no_special_summon`; Khi tấn công the attacked monster −2 ATK / −2 DEF (Dark Knight's) and Trên sân +1 ATK to every other own monster (Elite's), texts identical to theirs. Art `knight_commander.webp` (normal, foil, fullart), record `data/cards/art/knight_commander.md`.
- Guards: `TestSacrificeAllOnlyNamedPairs`, `TestSacrificeAllNeedsDistinctUnits`, `TestSacrificeAllEveryMatchingPair`, `TestSacrificeAllOverlappingRequirements`, `TestSacrificeAllIgnoresWeights`, `TestSacrificeAllSummonApplies`, `TestNoSpecialSummonRefusedBySummonCard` (`internal/engine/sacrifice_all_test.go`), `TestSacrificeAllParsed`, `TestSacrificeAllInvalid`, `TestNoSpecialSummonOnSpellRejected` (`internal/cards/sacrifice_all_test.go`), `TestKnightCommanderData`, `TestKnightCommanderSummonedOverEliteAndDarkKnight`, `TestKnightCommanderWeakensTarget` (`internal/effects/knight_commander_test.go`), `TestAPICardsRulesFields`, `TestPromptNamedSacrifice`, vitest `prints a named sacrifice one requirement each (RUL-016)`, stories `Card/RulesText` `NamedSacrificeNoSpecial` and `Pages/DuelPage` `SacrificeNamed`.

## `EFX-049`

**A script can read the owner's public graveyard in every hook (`ctx.grave_cards{}`, Lua API v22); Dragon Tomb / Long mộ ships with it.**

Raised 2026-11-27 out of `EFX-042` for Long mộ (`EFX-032`), closed 2026-11-27.
- **Owner decision (2026-11-27):** a new call `ctx.grave_cards{}`, not a wider `has_card("grave", ...)` (which takes only an id, so it cannot filter by faction). `has_card` and `hand_cards` keep their private-decision restriction. The owner also chose to ship Long mộ in the same change.
- **Shape:** exactly one of `name` / `contains` / `faction` (the `hand_cards` filter; an empty table, another key or an unknown faction is a script error). Returns `{id, name}` for each matching **monster** in the owner's own graveyard (`Presence.Matches`, so never a spell or trap), one per distinct id, oldest first, as a fresh table. Read-only and allowed in every hook, gates included, because the graveyard is public. Engine side `EffectAPI.GraveCards(match)`.
- **Dragon Tomb** (no 48, `dragon_tomb`, Long Mộ, rare instant spell, Phe Rồng): "Trả 3 HP: Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn."
  - `can_cast`: HP above 3, a free slot (`#own_field() < max_field()`; `free_slots` raises in a gate) and a Phe Rồng monster in the graveyard, so it is never cast for nothing.
  - `on_cast` pays 3 HP, then two **public** steps with no skip (the HP is already paid): `card` lists one option per distinct id (label = name), `place:<id>` lists `attack:<slot>` / `defense:<slot>` per free slot; `summon_card("grave", id, ...)` takes the oldest copy. Rulings (mine): rarity rare as proposed in the TODO, two printings (normal, foil) like the other faction instants, public steps since the graveyard and the slots are public.
  - Art `dragon_tomb.webp` (normal, foil), record `data/cards/art/dragon_tomb.md`; it closed `EFX-032`.
- Guards: `TestGraveCardsEveryHook`, `TestGraveCardsArgsValidated` (`internal/effects/grave_cards_test.go`), `TestGraveCardsOwnMatchingMonsters` (`internal/engine/grave_cards_test.go`), `TestDragonTombData`, `TestDragonTombGate`, `TestDragonTombRevivesFromGraveyard` (`internal/effects/dragon_tomb_test.go`), `TestPromptDragonTomb` (`internal/agent`).

## `AGT-009`

**The prompt's `attacks_locked` sentence now carries the Dark Knight warning the per-unit Bị trói text already had.**

Raised 2026-11-28 by the final review of `RUL-015`, closed 2026-11-28. The clause "kích hoạt Dark Knight khi bên bạn đang `attacks_locked` là phí 2 HP vì đòn đánh thêm không dùng được" was added to the side-lock sentence in `internal/agent/claude.md.tmpl` (the Bị trói bullet, where the side lock is explained). Guard: `TestPromptContinuousSpells` pins it.

## `EFX-040`

**Every open decision of the human seat times out after 45 s: `Bỏ qua` when offered, else its first option.**

Split from `EFX-036` on 2026-11-26, partly shipped by `RUL-012` (the trap window timer), closed 2026-11-28.
- **Owner decisions:** 45 s, human seat only (2026-11-26; the agent has its own timeout, `AGT-006`); a decision with no `Bỏ qua` takes its **first option** (2026-11-28; the alternative was never timing it out).
- **How:** the trap window timer in `internal/match` now arms for any decision whose decider is the human (`humanTrapWindowLocked` no longer checks `window: "trap"`; the key is that decision's `open` event, so a multi-step effect gets a fresh 45 s per step). On fire, `timeoutAnswer` picks `skip` if offered, else the first option, and the match plays it through `playLocked` with reason `timeout` (logged, replayable). `DecisionTimeout` is the constant (45 s); `TrapWindowTimeout` stays as its alias. `decision_deadline` now reaches the UI for every decision, and `DecisionDialog` counts down for all of them: "Tự bỏ qua sau Ns", or "Tự chọn \"<first option>\" sau Ns" when there is no `Bỏ qua`. The engine is untouched (clock-free).
- **Ruling (mine):** the option order is the engine's or the script's, so the timeout answer is deterministic for a given state.
- Guards: `TestDecisionTimerPlainDecisionSkips`, `TestDecisionTimerNoSkipPicksFirst`, `TestTimeoutAnswer` (`internal/match/trap_timeout_test.go`, which replace `TestTrapTimerNotForOtherDecisions`), stories `Duel/DecisionDialog` `PlainDecisionCountdown`, `NoSkipCountdown`.

## `EFX-051`

**The three attack-lock cases the `EFX-038` review left untested now have tests.**

Raised 2026-11-27 by the final review of `EFX-038` (deferred minors), closed 2026-11-28. No code changed; the behaviour was already correct.
- **Leave and come back:** `TestLockAttackGoneAfterRecallAndResummon` locks a `recall: true` unit, lets the lock run out, attacks (Thu hồi returns it), summons it again through `Apply`, and checks the new unit starts unlocked (`AttackLockTurn` 0, no `attack_locked` in either view) and attacks the next turn.
- **A plain locked flyer:** `TestLockAttackCoversExtraAndFlyingDirect` now first checks that a locked flyer that has not attacked has no `attack:0:*` (not even direct past the monster), with a control that the same flyer unlocked has `attack:0:direct`.
- **The gate end to end:** `TestBindingRootsInGame` holds two copies; after the first locks the only Ogre, the second copy has no `cast:<idx>` (the real `OppField` in `hookCastGate` with the Lua gate).
- **Checked by mutation:** the flyer test fails when `attackLocked` skips flyers, and the gate test fails when Binding Roots's `can_cast` returns true (both reverted).

## `WEB-023`

**Slot first, then stance, everywhere: the engine owns the placement steps, and the hand summon picks the slot before the stance.**

Raised 2026-11-29 by the owner ("trong màn chơi đổi lại chọn riêng ô trước rồi stance sau, ko chọn kết hợp như hiện tại", then "đổi thành ô trước cho đồng nhất"), decided 2026-11-29 (the engine owns placement), closed 2026-11-30. Spec `docs/superpowers/specs/2026-11-30-engine-placement-design.md`.
- **Before:** each placing script built its own combined `attack:<slot>` / `defense:<slot>` list (ids differing per card: Dragon Egg's `stance:<id>:<n>`, Dragon Matriarch's `hand:<ô>` / `deck:<ô>`, Dragon Tomb's `place:<id>`, Blood Resurrection's `place1:<id>`), up to 2 × free slots options; the hand summon asked the stance, then the slot.
- **Engine (Lua API v35):** `ctx.summon_card(zone, id [, {stance}])`, `ctx.summon_self([{stance}])` and `ctx.summon_token(player, {id} [, {stance}])` name what to place; `internal/engine/placement.go` queues a `placement` as an offer and opens a decision with `window: "place"`: `slot:<n>` "Ô n+1" (skipped with one free slot), then `attack` / `defense` (skipped when the stance is given). Allowed where an offer may open (`placeHookOK`). The card leaves its zone only when it lands (`landPlacement`, through `placeEffectUnit`), so a card gone meanwhile moves nothing and a deck take shuffles once. No free slot when the step opens: dropped. The next step goes to the front of the queue, like a script's follow-up offer. The long forms still work.
- **Owner decisions 2026-11-30:** the placement steps are public and have no skip (a script's own Bỏ qua comes before them: Slime's new `summon` / `skip`, Wolf Pup's private step); Stone Golem and Goblin Rally ask for the slot too, their stance stays fixed defense; all 16 placing scripts migrate in one PR.
- **Scripts migrated (16, not the 11 the entry counted):** Slime, Wolf Pup, Knight's Page, Stone Golem, Dark Elf, Goblin Rally, Dragon Matriarch, Dragon Egg, Baby Goblin, Elite Swordsman, Goblin Queen, Squire, Dragon Whelp, Dragon Tomb, Blood Resurrection, Goblin Village. Blood Resurrection now pays its 5 HP at the card pick, then places.
- **UI:** `DecisionDialog` titles a placement "Đặt <card>". The hand summon has one `Summon` entry (`summonEntryLabel`): sacrifice step (if any), slot step (skipped with one slot), then a stance pick in the same menu (`menu.pick`, rows `Tấn công` / `Phòng thủ`); Esc steps back one level. The mouse follows the same steps.
- **Agent:** the prompt's new bullet "Đặt quái bằng hiệu ứng" names the window, `choose:slot:<ô>` then `choose:attack` / `choose:defense`; the card lines were updated.
- **Ruling (mine):** a placement opens with the card's real face as the decision card even when it came from a private step: once it lands it is public anyway, and the slot step only opens after the private pick answered.
- **Left:** `TestMonsterIDsFitPlaceStepCap` and `TestGoblinQueenSoldierIDsFitStepCap` still pass but no script builds those step ids now. `WEB-024` (card faces on options) can hang on the placement decision card.
- Guards: `internal/engine/placement_test.go` (`TestPlaceCardSlotThenStance`, `TestPlaceOneFreeSlotSkipsTheSlotStep`, `TestPlaceFixedStanceSkipsTheStanceStep`, `TestPlaceWithNothingToChooseLandsAtOnce`, `TestPlaceWithNoFreeSlotDrops`, `TestPlaceCardGoneMovesNothing`, `TestPlaceCardRefusals`, `TestPlaceTokenAsksForTheSlot`, `TestPlaceTokenOnlyOnOwnField`, `TestPlaceCardRefusedOutsideOfferHooks`), `internal/effects/place_api_test.go`, the rewritten card tests (`internal/effects/place_helpers_test.go`), `TestPromptPlacementWindow` (`internal/agent`), the vitest `cursor` / `pointer` summon cases, stories `Duel/DecisionDialog` `PlaceWindow`, `Board/ActionMenu` `Summon`, `Pages/DuelPage` `SummonPicksSlot` / `SummonSingleSlot` / `Interactive`.

## `EFX-059`

**DEF can change, and an ATK or DEF change can end at a set turn: Lua API v37 and four Lạc Hồng cards.**

Raised 2026-11-29 out of `CRD-010`, built 2026-11-30 (spec `docs/superpowers/specs/2026-11-30-def-mods-design.md`, branch `feat/def-mods`). Closed 2026-11-30.

- **Engine.** `Unit.DEFBonus` (permanent, `def_bonus`) and `Unit.Mods` (timed, `{ATK, DEF, UntilTurn}`, view `mods`); a mod is active while `g.turn <= UntilTurn`, so nothing resets it; `Boost` takes an absolute last turn and the Lua side maps `"turn"` to this turn and `"opp_turn"` to the next. The defending value in battle is `max(effectiveDEF + Khi tấn công TargetDEF + trap TargetDEF, 0)`; a trap's `target_def` (1..9) is ignored for a direct attack and, by the engine and by the Lua validation, together with `cancel` or a `redirect`. Mods and the bonus go when the unit leaves and survive a Bất tử save. `atk_aura` includes active mods' ATK; `def_aura` carries the DEF side, both capped so the sum stays under 99. An effect stance change (`set_stance`) sets no `StanceChanged`, so the owner may still change stance that turn, and emits `change_stance` with `detail` `effect`.
- **Lua API v37.** `add_def`, `add_atk` in `turn_start`, `bonus`, `boost`, `set_stance`, `equipped`, `target_def`. ⚠️ The `boost` duration key is `lasts`: the spec first said `until`, which is a Lua keyword (`{until = "turn"}` is a syntax error), so scripts would have needed `["until"]`; renamed in the fix round and `until` is now an unknown key.
- **Cards** (MYT 6-9, art 2026-11-30, records in `data/cards/art/`): Saint Giong, Golden Bamboo, Fifty Up Fifty Down, Rising Mountain. Owner decisions 2026-11-30: the four cards only; Núi Dâng's Sơn Tinh clause is built now and Sơn Tinh waits on `RUL-020`; 50 Lên Non runs one step per unit, no skip, tokens included, and offers the next occupied slot when a slot emptied between steps; buffs fold into the "+N" pill, with the duration in the detail; Thánh Gióng has no limit beyond +8 per stat; Tre Đằng Ngà "no equip" means no attached equip, and its gate needs a Phe Lạc Hồng unit.
- **Builder calls, awaiting the owner:** the English name of no 8 is "Fifty Up, Fifty Down" (the loader caps `name` at 30 characters and the spec's was 45); `names_test.go` accepts a `name_vi` word that starts with a digit; `agent_text.golden.json` was regenerated (it adds only the four cards); art is not made yet, so these printings have no `image:`.
- **UI.** DEF shows in the same "+N" pill (`data-def-bonus`), the detail reads "DEF 7 (4+3)" and notes timed mods from `view.turn`; log lines for a timed buff and the effect stance change (that event has no source card, so the line names only the changed card). Mod notes are not on the slot's hidden text (the field zone has no turn).
- **Left, moved onto their owners in `TODO.md`:** DEF from an environment or an equip (Đền Hùng `EFX-066`, the Nine-* equips `EFX-061`, Lò Luyện Đan `EFX-062`, Lâu Đài Phép `CRD-011`); no test ran red-first for the engine and API layers (mutation checks stand in).
- **Guards:** listed in CLAUDE.md under **DEF changes and the four Lạc Hồng cards**.

## `EFX-064`

**A trap answers "your monster was destroyed in battle" and can destroy a monster by effect: Lua API v38 and Lời Hẹn Ước.**

Raised 2026-11-29 out of `CRD-010`, built 2026-11-30 (spec `docs/superpowers/specs/2026-11-30-trap-destroy-design.md`, branch `feat/trap-destroy`). Closed 2026-11-30.

- **Engine.** Trigger `ally_battle_destroyed` (traps only), a third trap window modelled on the summon window: a private `window: "trap"` decision, the fired trap is link 1 of a chain (an `opp_effect` trap may negate it). It opens at the end of a battle's `values` step for the owner of a monster the battle really destroyed, while the killer is still the same `*Unit` in its slot and the game goes on, **before** the victim's Bị phá / Xuống mộ and before the attacker's Tiêu diệt, `after_attack` and Thu hồi, which wait and then run as today. Either seat can get it: an attacker that dies in its own turn opens its owner's window. Results: `destroy = "killer"` for the new trigger, `destroy = "attacker"` for attacked traps (alone or with `cancel`; void with a redirect, `attacker_atk` or `target_def`). Both go through `destroyByEffect`, so Arcane Ward keeps the unit with a `ward` event; an attacker warded against `destroy = "attacker"` alone stays and its attack then resolves. `ctx.event.attacker.flying` joins the attacked hooks (Lua API v38).
- **Card.** Promise / Lời Hẹn Ước (`promise`, MYT no 10, rare trap, Lạc Hồng, no limit; art `promise.webp` on normal + foil + fullart, record in `data/cards/art/promise.md`): `{destroy = "killer"}`, no gate. The keyword `ally_battle_destroyed` "Khi quái của bạn bị phá trong chiến đấu" is the 27th live one (token `keyword.ally_battle_destroyed`, crimson-rose).
- **Owner decisions 2026-11-30:** Q1 a tie (both destroyed) opens nothing; Q2 the window may open in its owner's own turn; Q3 it opens before Bị phá; Q4 a Bất tử save opens nothing for the saved side; Q5 only Promise ships, Táo Độc and Thiên La Địa Võng ship with their factions (`CRD-017`, `CRD-016`).
- **Builder calls, awaiting the owner:** a tie where Bất tử saved one side opens the window for the side that died (it was really destroyed by a surviving monster; pinned by `TestBattleDestroyTieWithSaveOpensForTheDead`, revert if Q1 meant any tie); `destroy = "attacker"` against Arcane Ward lets the attack resolve; the attacked-trap destroy runs in the follow-up step after the cancel, so the cancel comes first; `agent_text.golden.json` was regenerated twice (the keyword, then the card), each diff adding only that.
- **UI and agent.** `DecisionDialog` titled "Phản hồi quái bị phá", naming "<victim> bị <killer> phá" from the last attack and the last own destroy event (an equip's destroy, which has a zone, is skipped); the table hint names no card. The prompt and the `play` description cover the window, including in the agent's own turn.
- **Guards:** listed in CLAUDE.md under **Battle-destroy traps and Lời Hẹn Ước**.

## `CRD-010`

**The MYT faction Lạc Hồng is complete: all 34 approved cards shipped (36 card rows, the three wedding gifts counted apart).** Raised 2026-11-29 out of `CRD-006`, the list and every effect approved by the owner 2026-11-29, closed 2026-12-01.

- **What shipped, by item.** `CRD-015` (the first wave, MYT 1-5), `EFX-059` (Saint Giong, Golden Bamboo, Fifty Up Fifty Down, Rising Mountain), `EFX-064` (Promise), `EFX-056` (Lac Lord, Bo Chinh), `EFX-062` (Divine Crossbow, Golden Turtle, An Duong Vuong), `EFX-065` (Lang Lieu), `RUL-019` (Lac Long Quan), `RUL-020` (Thuy Tinh, Son Tinh, Tsunami, Van Lang, Lac Hau), `RUL-022` (Hundred-Knot Bamboo), `EFX-058` (Kinh Duong Vuong, Cao Lo, Hung King XVIII), `RUL-021` (Trong Thuy), `EFX-066` (Hung Temple), `EFX-061` (the three wedding gifts, Iron Horse, Mi Nuong), `EFX-063` (My Chau), `EFX-057` (Au Co and the egg sac's hatch), `EFX-067` (Cuoi). The three tokens (egg sac, Lac Viet Child, Pearl) carry art.
- **The list** stays in `docs/factions/lac_hong.md` (generated rows, the counts and the owner's approval); its "planned" tables were removed once empty.
- **Decks.** One shipped deck per play style, `CRD-020`.

## `CRD-017`

**The Cổ Tích cards today's engine can build have shipped: Rừng sâu, then the palace.** Raised 2026-11-30 out of `CRD-011`; Rừng sâu (MYT 72-78, Wolf Cub token) shipped earlier on 2026-12-04, the palace closed it the same day (spec `docs/superpowers/specs/2026-12-04-palace-cards-design.md`). No engine change.

- **The palace (MYT 79-88, Phe `fairy_tale`, art on every printing, records in `data/cards/art/`):** Fairy Godmother (legendary 2/6, Hiến tế 1; Mỗi lượt a private step over the hand's Cinderella / Snow White / Sleeping Beauty), Evil Queen (legendary 5/6, Hiến tế 2; Mỗi lượt, HP above 2: `cost` pays 2, then 3 damage), Cinderella (epic 3/4; Khi được Triệu hồi thường a private `hand` / `deck` step for Prince Charming), Prince Charming (rare 4/4; Mỗi lượt, gate a free slot and a sleeper in the graveyard: a public pick revives Sleeping Beauty or Snow White), Sleeping Beauty (epic 6/6, Hiến tế 1, `attack_needs: { name: "Prince Charming" }`), Snow White (rare 2/4; a `dwarf_token` 1/1 in Phòng thủ on every empty own slot), Frog Prince (common 1/1; Mỗi lượt the Cinderella step, then `sacrifice_self` and the Prince), Glass Slipper (rare equip, Phe Cổ Tích only: Bất tử 1, `bonus` +3 ATK on Cinderella), Poisoned Apple (rare trap: destroys the attacker while the Evil Queen is on its owner's field) and Magic Mirror (rare trap: −1 ATK to the attacker per own Phe Cổ Tích monster, tokens not counted, at most −9).
- **Owner decisions.** The card list and effects (2026-11-30); Glass Slipper ships with its +3 now (2026-12-04, option (a): the loader already accepts a name bonus on an equip with Undying and no base ATK, pinned by `TestEquipBonusWithoutBaseATK`).
- **Builder calls.** Sleeping Beauty joins the wave (two card texts name it); the Dwarfs go in Phòng thủ with no slot step; private steps open whenever a slot is free, even with nothing to pick.
- **Art.** Gemini refused the first prompts for Cinderella, Prince Charming and Snow White ("interests of third-party content providers"); the shipped prompts drop the tale names and film-like details (see each record).
- **Guards.** `internal/effects/palace_test.go` (incl. `TestSnowWhiteDwarfsInGame`), `TestEquipBonusWithoutBaseATK`, `TestPromptPalace`, the pool / faction / price pins, the agent-text golden (+100 lines, additions only).

## `AGT-020`

**The agent can look up every lesson file and a log of its past games with `search_lessons`.** Raised 2026-12-03 out of `AGT-019`, built and closed the same day (spec `docs/superpowers/specs/2026-12-03-search-lessons-design.md`, plan `docs/superpowers/plans/2026-12-03-search-lessons.md`).

- **What shipped.** MCP tool `search_lessons(query)` (read-only, any time): an empty query lists the files of `agent/lessons/` with word counts (`ScopedLessons.Files`: general, as-*, vs-*, games); a file name returns that file; any other text returns the lines containing it, case-insensitive, as `[<file>] <line>`, at most 40 lines / 8 KiB (`maxSearchLines`, `maxSearchBytes`) with a note when cut. `Lessons` gains `Files()`; `match.LessonFile`, `match.GamesFile`. The game log `agent/lessons/games.md`: `Launcher.review` appends `<id>: as <agent deck> vs <human deck> (<faction>) - won|lost|draw, turn N, <reason>` once per match (`AppendGame`, idempotent, one line only); `match.LessonScopes` gains `VsDeck`. `submit_lessons` cannot write `games`. One prompt line points the agent at the tool.
- **Owner decisions 2026-12-03.** The game summaries ship now; the tool works in play and in the review.
- **Boundary.** The tool reads only the lesson files and the game log: never `log.jsonl`, the stream or another seat's view.
- **Guards.** `TestLessonsFilesOrder`, `TestLessonsGamesFile`, `TestGameOverLogsGameLine`, `TestPromptSearchLessons` (`internal/agent`), `TestSearchLessons*`, `TestToolsListed` (`internal/mcpserver`), `TestCreateMatchSetsLessonScopes` (`internal/server`).

## `RUL-024`

**The two chain test gaps left by `RUL-018` are pinned.** Raised 2026-11-30 out of the `RUL-018` reviews (read, not measured), closed 2026-12-03. Test only: no code changed.

- **Negated `opp_summon` window trap.** `TestNegatedWindowTrapSummonAsSkipped` (`internal/engine/chain_test.go`, reusing `summonChainFake` from `trap_aftermath_test.go`): the summoner's `opp_effect` trap negates the fired summon trap; its `on_trigger` never runs, the `negate` event names it at link 1, the summoned monster stays (a `return` result is not applied), its Khi được Triệu hồi thường runs after the chain, and the trap reaches the graveyard. `TestNegatedAftermathAppliesNothing`'s `sleep` case (`EFX-070`) already covered the stance and lock only.
- **Negated or targetless equip / continuous flight.** Three `boardEffects` cases: a cast to a reserved zone, then `destroy` with `detail` `negated` or `no_target`, fly from that zone to the graveyard.
- **Checked by mutation.** Applying the summon trap's result on negate fails the engine test (the monster left); dropping the zoned flight for `no_target` fails the UI case. Both mutations were reverted.

## `EFX-069`

**A continuous spell can count its owner's destroyed monsters: trigger `ally_destroyed`, `ctx.retire()`, counter `tribulation`. Eighty-One Tribulations ships with it.** Raised 2026-11-30 out of `CRD-013`, built and closed 2026-12-03 (spec `docs/superpowers/specs/2026-12-03-ally-destroyed-design.md`, plan `docs/superpowers/plans/2026-12-03-ally-destroyed.md`, Lua API v56).

- **What shipped.** Trigger `ally_destroyed` = "Khi quái của bạn bị phá" / "When Your Monster Is Destroyed" (continuous spells only; keyword, GLOSSARY, theme token `keyword.ally_destroyed`). `Game.destroy` raises it (`raiseAllyDestroyed`, deferred, so after the card's Bị phá / Xuống mộ and its material) for the field's side: one link per firing continuous spell, zone order, resolving only while the same spell is in its zone; `effect` event detail `ally_destroyed` with the zone. Optional `engine.AllyDestroyedEffects{OnAllyDestroyed(api, owner, card, zone, destroyed AttackSide)}`; the hook runs with the engine's Cuối lượt permissions on the zone (`hookTurnEnd`, the equip-hook precedent). Lua `on_ally_destroyed(ctx)` with `ctx.event.destroyed = {slot, id, name, faction}`; `ctx.retire()` (only there, no argument) moves the spell to its owner's graveyard through `toGraveyard` with the public event `retire` {player, card, zone} and no `destroy`. Counter kind `tribulation` ("Nạn", zone, max 9). Card: Eighty-One Tribulations / 81 Kiếp Nạn (`eighty_one_tribulations`, MYT 71, epic continuous spell, Phe Tây Du, never expires). UI: log line "<lá> của <ai> vào mộ", the zone-to-graveyard flight, the rules text in HowToPlay; English prompt line.
- **Owner decisions 2026-12-03.** (1) Destroys only: battle, effect, Tự huỷ; never Hiến tế, Thu hồi, a Mực nước recall, a Bất tử save or a ward. (2) "Your monster" = a unit standing on your field (the controller's side), not the cards you own. (3) Reaching 9 sends the spell to the graveyard with no destroy event. (4) The card ships with art.
- **Builder calls.** Tokens and created cards fire the trigger with faction `""` (the script filters by faction); a merged unit counts once (its top card).
- **Guards.** `internal/engine/ally_destroyed_test.go`, `internal/cards/ally_destroyed_test.go`, `internal/effects/v56_api_test.go`, `internal/effects/eighty_one_tribulations_test.go` (incl. a Cataclysm game), `TestPromptAllyDestroyed`, `TestCountersRoute`, `TestKeywordsEndpoint`, the vitest `retire` cases, the HowToPlay `Keywords` chip list.

## `AGT-019`

**The agent's lessons are split by scope, so the prompt grows with decks and factions, not with games.** Raised 2026-12-02 by the owner ("có cách nào chia nhỏ lession ra cho dù sau này 100, 1000 ván vẫn có thể tra cứu ko"), built and closed 2026-12-03 (spec `docs/superpowers/specs/2026-12-03-lessons-scopes-design.md`, plan `docs/superpowers/plans/2026-12-03-lessons-scopes.md`). Before: one `agent/lessons.md` at 1490 of 1500 words after 15 games.

- **What shipped.** `agent/lessons/general.md`, `as-<agent deck key>.md`, `vs-<faction id>.md` (`agent.ScopedLessons`, replacing `FileLessons`). The server sets `match.LessonScopes{AsDeck, VsFaction}` at creation (`VsFaction` = `match.MainFaction` of the human deck: most cards' faction, ties by `engine.Factions` order, `mixed` with none). The workdir merges the three files under `### General` / `### Playing this deck (<key>)` / `### Against <Faction> decks`; a match without scopes reads `general` only. `submit_lessons` takes `general`, `as_deck`, `vs_faction` (empty keeps the file, all empty or a field without a scope is refused), checks every field before writing any, caps each file and keeps the `AGT-018` shrink guard per file (guarded once the old file holds a third of its cap). History: `agent/lessons.history/<match-id>-<scope>.md`.
- **Owner decisions 2026-12-03.** Caps: `general` 1200 words, `as_deck` / `vs_faction` 600 (prompt at most 2400 words of lessons). `search_lessons` later, filed as `AGT-020`. The 15-game file was split by hand (28 general, Knight 7, Dragon 1, Forest 1, vs Dragon / Goblin / Forest / Knight 1 each, vs Lac Hong 3) and removed.
- **Guards.** `TestMainFaction`, `TestLessonScopesFiles`, `TestMatchLessonScopes` (`internal/match`), `TestLessons*`, `TestShippedLessonsScopes`, `TestPrepareWorkdirMergesLessonScopes`, `TestPrepareWorkdirScopeWithoutFile`, `TestReviewPromptScopes` (`internal/agent`), `TestSubmitLessons*` (`internal/mcpserver`), `TestCreateMatchSetsLessonScopes` (`internal/server`).

## `CRD-023`

**Ancient Guardian left the Lạc Hồng decks, for cost-free bodies.** Raised 2026-12-01 by the owner ("giảm ancient guardian trong deck, quá nhiều quái hiến tế") from the 2026-12-01 bo3 (`runs/20261201-231918`, `-233157`, `-234556`, game 2: the human paid Hiến tế with Sơn Tinh, Coconut Boy and Hung King XVIII, so the walls and the gift targets went first); closed 2026-12-03 with `CRD-024`.

- **Kén Rể** (`lac_hong_water`): − Ancient Guardian ×1, + Hung Temple ×1 (the `CRD-024` environment). Hiến tế monsters 4 to 3 (Thuy Tinh ×2, Hung King XVIII).
- **Cổ Loa** (`lac_hong_crossbow`): − Ancient Guardian ×2, + Mai An Tiem ×2 (1/3, no cost; the stall deck rarely attacks, so it draws most turns). Hiến tế monsters 3 to 1 (An Duong Vuong).
- **Con Rồng Cháu Tiên** (`lac_hong_swarm`) is unchanged: no Ancient Guardian, and Âu Cơ pays her Hiến tế 1 with the swarm's tokens (owner approved the builder's call 2026-12-03). **Phù Đổng** has no Hiến tế monster.
- **Unmeasured:** no game has been played with the new lists.
- **Guard.** `TestShippedDataLoads` loads every shipped deck at 30 cards.

## `CRD-024`

**Kén Rể runs two environments, so one Gust no longer stops the water engine.** Raised 2026-12-01 by the owner ("thêm lá môi trường deck kén rể, chỉ 1 lá môi trường dễ bị phá"); Claude's lessons named Gust on Văn Lang as the answer. Closed 2026-12-03 with `CRD-023`.

- **What changed.** `lac_hong_water` adds Hung Temple ×1 (the Ancient Guardian slot, `CRD-023`) beside Văn Lang ×1; Wayfinding fetches either. Hung Temple gives +1 DEF to Phe Lạc Hồng, which keeps Coconut Boy and Sơn Tinh above a rising Mực nước one level longer, and shuffles a dead Lạc Hồng monster back.
- **Options not taken.** A second Văn Lang (the same card lost the same way); a new Lạc Hồng environment (a card-design item, not needed for this).
- **Unmeasured:** no game has been played with the new list.

## `CRD-020`

**Four shipped Lạc Hồng decks, one per play style, with faction-less BAS cards as mercenaries.** Raised and closed 2026-12-01 on the owner's request ("build dc bao nhiêu deck lạc hồng, có thể kết hợp bài của series bas1 nếu dc"), each 30 cards, at most 3 copies, the limit list kept.

- **Con Rồng Cháu Tiên** (`lac_hong_swarm`): Au Co, Lac Lord, Bo Chinh, Slime (tokens feed the auras), Fifty Up Fifty Down, Kinh Duong Vuong for Lac Long Quan, Cuoi, Promise; Blood Resurrection, Guardian Veil, Gust.
- **Kén Rể** (`lac_hong_water`): Son Tinh, Thuy Tinh, Tsunami, Van Lang, Lac Hau, Mi Nuong and the three gifts, Hung King XVIII with Hung King's Offering and Square Rice Cake (Lễ vật), Coconut Boy, Rising Mountain; Ancient Guardian, Wayfinding, Sealing Rune, Guardian Veil.
- **Cổ Loa** (`lac_hong_crossbow`): Divine Crossbow ×2, Cao Lo, Golden Turtle, An Duong Vuong, My Chau, one Trong Thuy, walls (Coconut Boy, Son Tinh, Ancient Guardian); Battle Mage, the wards, Nullify, Sealing Rune, Gust, Lucky Rummage.
- **Phù Đổng** (`lac_hong_growth`): Saint Giong ×2, Lac Viet Warrior, Cuoi, Mai An Tiem, Lang Lieu, Golden Bamboo, Iron Horse, Hundred-Knot Bamboo, Hung Temple, Promise; Shadow Assassin, Wayfinding, Blood Resurrection, Guardian Veil, Lucky Rummage.
- **Builder calls.** No Iron Sword or Arcane Ward in Phù Đổng (Golden Bamboo gives +5 only to a monster with no equip); Mị Châu stays in Cổ Loa although she exposes the set wards (they still fire); Trọng Thủy at one copy. Unmeasured in play.
- **Guard.** `TestShippedDataLoads` loads all eight shipped decks at 30 cards.

## `CRD-019`

**The four shipped decks (`data/decks/`) take the shared `EFX-055` cards for their play styles.** Raised and closed 2026-12-01 on the owner's request ("deck cho rồng, rừng, hiệp sĩ, goblin, có thay đổi và bổ sung các lá sau cho phù hợp lối chơi deck ko"), each deck kept at 30 cards. The reasons come from `agent/lessons.md` (5 matches, all played before cards 56-65 existed), so the changes are hypotheses, **unmeasured** in play.

- **Rồng:** + Grave Calling, Wayfinding, Arcane Ward; − Slime ×2, Iron Sword. Grave Calling mills Legendary Dragon for Dragon Tomb (no Hiến tế 2; lesson: Legendary Dragon arrives around turn 12), Wayfinding fetches Dragon Sanctuary, Arcane Ward guards the big Dragon; an equip on a body that dies loses both cards (lesson 22).
- **Rừng:** + Cataclysm, Warding Charm, Grave Calling, a third Shadow Assassin; − Thornbush ×2, Forest Cleric ×1, Slime. Lessons 21 and 23: chump blockers and 2-HP heals do not stop 20+ damage turns, the deck lacks ATK ≥ 5; Cataclysm resets a lost board the deck rebuilds (Wolf Pup, Dark Elf, Stone Golem), Warding Charm survives one burst turn, Grave Calling puts Dark Elf in the graveyard early.
- **Goblin:** + Cataclysm, Sealing Rune; − Iron Sword, Slime. Cataclysm then Goblin Rally (castable only with no own monster) is the combo; Sealing Rune stops the growing monsters (lesson 19).
- **Hiệp sĩ:** + Blood Resurrection, Arcane Ward, Fortune Reading, Guardian Veil; − Slime ×2, Iron Sword, Lucky Rummage. Blood Resurrection brings back Elite Swordsman and Dark Knight together (Knight Commander's sacrifices; lesson 16: Commander too hard), Arcane Ward on Dark Knight, Fortune Reading digs without a discard (lesson 20), Guardian Veil keeps a Squire alive.
- **Left out:** Wandering Scholar and second copies of the new traps.
- **Guard.** `TestDeckExpansionOrderUnchanged` re-pinned (a seed from before no longer replays a shipped deck; there is no replay feature yet, `RPL-001`).

## `AGT-023`

**The agent concedes a game that is lost, not only one that is certainly lost.** Raised 2026-12-04 by the owner ("trận vừa rồi claude mất thế liên tục vài lượt nhưng ko quyết định đầu hàng sớm") after `runs/20261204-001638`, closed the same day. The agent's HP went 23 → 25 → 21 → 23 → 13 → 19 → 6 → 8 → 0 over turns 20-27, its field emptied by the Mực nước every opponent turn, and it never played `concede`.

- **Why it never conceded.** The `RUL-023` prompt allowed it only when the loss was **certain** (lethal on board next turn and no answer, or a deck-out), and nothing told it to check that each turn; turn 26 (HP 6 against two big attackers) probably met the bar.
- **Owner decision 2026-12-04:** loosen the rule (option "thua thế kéo dài"), accepting that it may concede a game it could still turn.
- **What shipped (prompt only, `internal/agent/claude.md.tmpl` "Conceding").** Two cases, checked at the start of each of its turns before it plays: (1) the certain loss, now with an explicit lethal count (the opponent's on-board ATK against its HP); (2) a lost position that has lasted: **2 of its turns in a row** with its field emptied by the opponent's turn, HP at or below the opponent's last-turn damage or on-board ATK, and no card it holds, has set, can activate from the graveyard or can draw that turn that changes it. Otherwise it plays on; one bad turn is not enough. The `reason` names the case and the numbers.
- **Ruling (controller).** The owner's option said "2-3 turns"; the prompt uses 2, the shorter end, since the other two conditions already require no way back. Unmeasured: no game has been played with the new text yet.
- **Guard.** `TestPromptConcede` (`internal/agent`).

## `AGT-022`

**The agent knows its own decklist.** Raised 2026-12-04 by the owner ("claude ko hề dc đọc trước deck mình có những lá bài nào") after `runs/20261204-001638`, where the agent cast Wayfinding "to see which Environment cards my deck holds".

- **Owner decisions 2026-12-04.** (1) Both a prompt section and a read-only MCP tool. (2) Masking extends to the deck: the agent's deck cards join the hidden set, and the prompt tells it never to name an unplayed card from its deck.
- **Prompt** (`internal/agent/claude.md.tmpl` "Your deck", `decklistText` in `workdir.go`). One line per distinct card, ``- <count> × <name> (`<id>`)``, sorted by name then id, English names only, plus the total and the rule: the order is random and hidden, the list is only what the deck holds, plan with it, never name an unplayed card from it. The prompt grows by about one line per distinct card (~15-20 lines for a shipped deck) plus 6. `my_decklist` is in the Tools list.
- **Which list.** `match.New` records `Match.AgentStartDeck` (the agent's deck + hand at creation; the server creates matches in setup with no hands dealt, so it is the whole deck). It is fixed for the match, so a workdir prepared later (a restart) lists the same starting deck, never the deck as it is then.
- **MCP tool `my_decklist`** (`internal/mcpserver/my_decklist.go`). No input, any time (play and review). Returns `{start, start_total, in_deck, in_deck_total, note}`: the starting list and what the agent's deck holds now (`Match.AgentDeckNow`), counts per id (printings counted together, no printing field), sorted. It reads only `m.Agent`; the human seat has no MCP tools.
- **Order never leaks.** `engine.(*Game).DeckContents(p)` is the only way out of `g.decks`, and it returns a copy sorted by name, id, then printing (so even identical cards in two printings come out in a fixed order).
- **Masking** (`internal/match/mask.go`). `maskLocked` and `currentMaskLocked` add `DeckContents(m.Agent)` to the hidden cards, with the same rules as the hand (a public copy keeps the name readable, generic words and `name_vi` as before). The forced-card check of a `set:` reason still uses hand + face-down only, so a deck copy does not keep a revealed set card masked. A card that leaves the deck to a public zone is unmasked by the existing `remaskLocked` pass; after game over nothing is masked. The human seat's deck is never masked.
- **Effect on the panel.** Every distinctive word of every card in the agent's deck is now masked in the agent's commentary while the card is unseen, so early-game commentary shows more `[lá ẩn]` than before.
- **Guards.** `TestDeckContentsSortedNeverInOrder` (`internal/engine`); `TestDeckCardMaskedUntilPublic`, `TestDeckCardPublicCopyAndHumanDeck`, `TestDeckCardUnmaskedAtGameOver`, `TestDeckCardAgentItemMasked`, `TestAgentDecklist` (`internal/match`); `TestMyDecklist`, `TestMyDecklistAfterGameOver`, `TestToolsListed` (`internal/mcpserver`); `TestPromptDecklist` (`internal/agent`).
- **Unmeasured:** no game has been played with the decklist in the prompt.

## `EFX-090`

**While a card stands, the opponent's heals become damage.** Raised 2026-12-05 out of `CRD-028` for Bitter Fruit / Trái Đắng, closed 2026-12-07.

- **What was there.** Every effect heal (`ctx.heal`, `ctx.heal_opponent`) went through one engine function, `effectAPI.healSeat`; nothing could change what a heal did.
- **Owner decisions 2026-12-07.** (1) The loss is **damage**: it goes through the damage path (a damage ward stops it, a future Nightmare Room `EFX-089` would add to it, 0 HP ends the game, the `damage` event carries Bitter Fruit as its card). The healed seat is damaged; Bitter Fruit's owner deals it. (2) The amount is what the heal would **really** gain, capped by the missing HP: at full HP nothing happens (no damage, no event); missing 2 with a heal of 4 is 2 damage. (3) No heal happens: no `heal` event, and Khi hồi máu (`on_heal`, `EFX-045`; Sylvan Sovereign) does not fire.
- **Rulings (controller).** Card data, not a script (engine design rule): `continuous: { turns: 5, opp_heal_to_damage: true }`. Read live from the zones: active while a continuous spell of the **other** player with the flag stands (not `Pending`, not face-down); destroying it or its expiry lifts it at once. Two copies convert a heal once. A player's own Bitter Fruit never touches their own heals. The check sits in `healSeat`, so every heal source converts (spell cast, monster effects, Borrowed Luck's "your opponent heals 2" cast by the Fruit's owner).
- **Built.** `engine.ContinuousStats.OppHealToDamage` (`opp_heal_to_damage`), `Game.healCurse(p)` (`internal/engine/field_spells.go`), the conversion in `healSeat` after `heal_bonus` and the cap: `damageFrom(p, gained, spell)`, return 0. `internal/cards`: a continuous spell without effects needs `turns` and at least one lasting effect (`lock_opponent_attacks: true` and/or `opp_heal_to_damage: true`); a spell with effects may carry the key too; `continuous:` on any other card stays a load error.
- **Lua API.** No new call and no version bump (stays v62): `ctx.heal` / `ctx.heal_opponent` keep their signature and return the HP gained, which is 0 for a converted heal (`docs/lua-api.md`).
- **Log.** No new detail: the existing effect-damage line reads "<dealer> gây N sát thương (Trái Đắng)", which says who dealt it and why.
- **Card.** Bitter Fruit / Trái Đắng, **MYT 99**, rare, faction-less continuous spell, 5 turns, no upkeep, no script, printings `normal` + `foil`, image `bitter_fruit.webp` (art added 2026-12-07, record in `data/cards/art/bitter_fruit.md`).
- **Moved:** `TestShippedDataLoads` (167, MYT 99), the agent-text golden (regenerated with `UPDATE_GOLDEN=1`, the card being owner-approved in `CRD-028`; the diff adds only `bitter_fruit`), `make faction-docs` and `docs/factions/shared.md` (the row left the planned list: 2 cards left), the register in `docs/card-design.md`, `docs/HowToPlay.md` + `HowToPlayDialog`, the agent prompt (`internal/agent/claude.md.tmpl`).
- **Not done:** unmeasured in play; balance with the other burn cards and Battle Mage (`CRD-025`).
- **Guards.** `internal/engine/bitter_fruit_test.go` (conversion and cap, full HP, own heals, `heal_bonus`, damage ward, lethal, no `on_heal`, two copies, `Pending`, destroyed, cast and expired, every heal source), `TestContinuousHealCurse` (cards), `internal/effects/bitter_fruit_test.go` (data, Borrowed Luck under the Fruit, own Forest Rain), `TestBitterFruitDamageInAgentView` (mcpserver), `TestPromptBitterFruit` (agent).

## `EFX-085`

**Summon limits by faction; Law of One and Single Banner.** Raised 2026-12-05 out of `CRD-028`, closed 2026-12-07. Spec: `docs/superpowers/specs/2026-12-07-faction-limits-design.md`.

- **Built.** Card data `continuous.faction_limit` (`ContinuousStats.FactionLimit`, `one_each` / `one_faction`), no Lua (engine design rule: the same rule with another value). `fieldRefuses` checks every standing limit, so every summon path that already asked about one-per-field copies refuses a summon over it. When the cast resolves, the engine queues `purge` steps (caster's side first): a public decision per monster, no skip, sent through `sacrificeToGraveyard`.
- **Refused approach.** A Lua script per card: it needed a new "send an opponent unit to the graveyard" call and a summon gate hook on every path. The `EFX-081` opponent-decided step was not needed: each side picks its own monsters in an engine-built window, like the placement window.
- **Owner answers 2026-12-07.** Both cards to BAS 69, 70 (not MYT). The purge is "Sent to graveyard" like a sacrifice (Xuống mộ fires, no Bị phá, Bất tử does not stop it). Single Banner purges too. A forbidden summon is not in `legal`; a control change (`RUL-021`) is not blocked.
- **My calls.** Tokens count as faction-less (free under `one_each`, one group with faction-less under `one_faction`). A purge step stops once no spell with that limit stands. Purge steps open with nil effects (`openNextDecision` handles them before the drop), so engine tests need no Lua.
- **Moved.** `TestShippedDataLoads` (180), `TestBasicPoolHasSixtySixCardsNormalFirst` (BAS 70), agent-text golden (cards approved in `CRD-028`), `make faction-docs`, `docs/factions/shared.md`, `docs/card-design.md` register, `docs/HowToPlay.md` + `HowToPlayDialog`.
- **Art.** Gemini, 2026-12-07; records `data/cards/art/law_of_one.md`, `data/cards/art/single_banner.md`.
- **Guards.** `TestFactionLimitOneEachBlocksSummons`, `TestFactionLimitOneFactionBlocksSummons`, `TestFactionLimitOneEachPurgesWhenItLands`, `TestFactionLimitOneFactionPurgesUntilOne`, `TestFactionLimitTokensAreFactionless` (engine), `TestContinuousFactionLimit`, `TestShippedFactionLimitSpells` (cards), `TestPromptFactionLimit`, story `Duel/DecisionDialog` `PurgeWindow`.

## `EFX-081`

**A step the opponent decides; Scales of Fate.** Raised 2026-12-05 out of `CRD-028`, closed 2026-12-07. Spec: `docs/superpowers/specs/2026-12-07-opponent-decides-design.md`.

- **What was there.** Every `ctx.offer` was decided by the card's owner. Thu hồi về deck from a spell already worked (`ctx.recall(player, slot, "deck")` in `on_choice` of a cast decision, `EFX-073`), so the entry's second half needed nothing new.
- **Built.** `ctx.offer{ decider = "opponent" }` (Lua API v67): `EffectAPI.OfferOpponent(step)`, `offer.byOpponent`, `Decision.ByOpponent` (`by_opponent`), `Decider` = the other seat; the open and answer `decision` events carry the decider; `choice_options` / `on_choice` run with the card's owner. Public only: `private = true` with it is a script error. The agent prompt explains `by_opponent`; the decision dialog adds "Lá của Claude: bạn chọn." (`data-by-opponent`).
- **Refused approaches.** An engine-built window for Scales alone (more code, and `EFX-085` would need another). One multi-select step (owner): the 16-option cap cannot list combinations; it would need a new decision kind.
- **Owner answers 2026-12-07.** One monster per step; counts re-read each step; MYT, art from the owner.
- **Card.** Scales of Fate / Cán Cân Định Mệnh, MYT 110, epic instant, faction-less, `scales_of_fate.lua`: `can_cast` the opponent has more monsters; each step lists the opponent's monsters (`pick:<slot>`, no skip) and Thu hồi về deck the pick (no Bị phá, no Xuống mộ, no Bất tử save; a token vanishes) until the opponent has no more than the caster. Art (Gemini, 2026-12-07), record `data/cards/art/scales_of_fate.md`.
- **Moved.** `TestShippedDataLoads` (178), agent-text golden (card approved in `CRD-028`), `make faction-docs`, `docs/factions/shared.md`, `docs/card-design.md` register; positional `offerRec` literals in `internal/effects` tests gained the third field.
- **Guards.** `TestOfferOpponentDecider`, `TestOfferOpponentAnswerRunsForOwner` (engine), `TestOfferDeciderOpponent` (sandbox), `TestScalesOfFateData`, `TestScalesOfFateOpponentRecallsUntilEven`, `TestPromptOpponentDecides`, story `Duel/DecisionDialog` `OpponentCardStep`.

## `EFX-080`

**Negate monsters' effects and keywords, until the end of a turn or while a card stands.** Raised 2026-12-05 out of `CRD-028` for Royal Edict / Chiếu Chỉ and Silencing Seal / Ấn Phong Ấn, closed 2026-12-07.

- **What was there.** Sealing Rune and Nullify negate one chain link; nothing turned a face-up monster's effects off for a while, and every reader of a keyword (`Card.Taunt`, `Flying`, `Undying`, `Recall`, `SelfDestruct`, `AttackNeeds`, `WaterImmune`, the triggers, `fieldBonus`) read the card directly.
- **Owner decisions.** 2026-12-05: "vô hiệu hiệu ứng" also turns off the **keywords** (Khiêu khích, Bay, Bất tử, Thu hồi, Tự huỷ and the rest); 4 HP and 3 turns stand. 2026-12-07: (1) a negated monster produces **no aura at all**: no Trên sân ATK/DEF for itself (`self`, `self_def`) or for others (`others`, `grants`); it keeps its printed ATK/DEF and what other sources give it. (2) **Leave effects still run**: a negated monster that is destroyed, sacrificed or returned fires its Bị phá, Xuống mộ and Rời sân (negation only covers it while on the field); Dưới mộ from the graveyard later works. (3) **Royal Edict covers later arrivals**: for the rest of the turn every monster on the opponent's field is negated, including ones that arrive after the cast (a side flag read live, not a snapshot). (4) **Royal Edict's drawback blocks battle damage only**: the caster's opponent takes no battle damage that turn (direct attacks and battle excess); effect damage still hits.
- **Rulings (controller).** One predicate, `Game.negated(p, slot)`, true while a Royal Edict covers p's side this turn or any resolved, face-up continuous spell with `negate_monsters` stands in either zone; read live (a Seal leaving lifts it at once). Every reader of a field monster's effects or keywords consults it. Equip-granted keywords and stats come from the equip and stay. Tokens follow the same rule. Face-down monsters do not exist, so "mặt ngửa" means every field monster. A negated monster's `per_turn` is not listed. Royal Edict is a script (`ctx.negate_opponent_monsters()`, Lua API v63, on_cast only); Silencing Seal is continuous data (`negate_monsters: true`) plus a cast HP cost.
- **Rulings (builder).**
  - **Stored bonuses stay** (the owner's recommendation): `atk_bonus` / `def_bonus`, timed mods, counters and used Bất tử saves are not the monster's effect running. A Khắc nhập material's printed stats stay; so do environments.
  - **`attack_needs`** is a keyword: a negated unit has no condition and may attack.
  - **Also off:** `exposes_sets` (Mị Châu stops exposing), `deflect` (Chú Cuội), a token's `hatch` (no egg counter while negated). Its own Tiêu diệt is off; an attached equip's Tiêu diệt still fires (the equip's effect).
  - **Stays:** summon rules of the card being placed (`tag_limit`, `one_per_field`, `summon_free`, sacrifice weights, Hiện diện) and ownership (`foreign`, `summon_to`): they are not effects of a field monster.
  - **The field decides** for Royal Edict: a unit the caster owns standing on the opponent's field is negated too.
  - **Cast HP cost as data** (`continuous.cast_hp`, 1-99), not a script: a continuous spell has no cast gate or `cost` hook today, and adding one for a fixed number would be a new script surface where the engine design rule says data. `cast:<h>` is listed only while HP is above it; it is paid right after the `cast` event, before the link, as a `cost` event (`detail` `"hp"`, card, zone), so a negated cast has still paid, like Typhoon's `cost` hook.
  - **Royal Edict's gate:** `can_cast` needs an opponent monster on the field, so it is never cast for its drawback alone (the rule Forest Rain set). Its English text says "no battle damage", matching owner decision (4); the Vietnamese text stays as fixed ("không nhận sát thương").
  - **The prevented battle damage** reuses the `ward` event with `detail` `"battle"`, `amount` and the spell as `card`; `Game.damage` is the battle-only damage path (every caller is a battle or a direct attack), so the check sits there and `damageFrom` (effect damage) is untouched.
- **Built.** `internal/engine/negate.go` (`negated`, `unitNegated`, `sideNegated`, `silencingSeal`, `edictActive`, `noBattleDamage`, `EffectAPI.NegateOpponentMonsters`, `ErrBadNegate`); `Game.edict [2]edictFlag` (until-turn + card, no reset, like the wards); readers routed: `fieldBonus`, `effectiveUndying` / `Taunt` / `Flying` / `WaterImmune`, `recallAfterAttack`, `raiseAttack`, `kill`, `hasSD` (now takes the side), `attackAsleep`, `activateActions`, `fireSummoned`, `onHealTriggers`, `turnEnd`, `raiseTurnStartUnits`, `raiseControllerTurnStart`, `exposed`, `hatchUnits`, `openDeflect`; `Game.damage` prevents battle damage under an edict. `ContinuousStats.NegateMonsters` / `CastHP`; `fieldCastActions` / `castField` gate and pay. Event `negate_monsters`; unit view `negated`; `SideView.no_battle_damage`; a negated unit's `undying_bonus` / `*_granted` count only what its equips give. `internal/cards`: `negate_monsters` is a lasting effect of its own, `cast_hp` 1-99 (with or without effects). `internal/effects`: `ctx.negate_opponent_monsters()`. Chat verb for the event.
- **Lua API v63.** `ctx.negate_opponent_monsters()`: no arguments, instant spell `on_cast` only, a script error elsewhere or after game over (`docs/lua-api.md`).
- **UI.** "Bị vô hiệu" pill (`counter.negated`, `CounterPills`), the slot's hidden text and the field detail's note (`NEGATED_NOTE`, `ui/src/utils/negation.ts`); the field detail drops a negated unit's printed keyword chips (`negatedCard`) and adds back what its equips grant; `effectiveTaunt` / `Flying` / `Undying` read `negated`; a "Không nhận sát thương chiến đấu" pill on the covered side's `PlayerStrip`; log lines "<ai> vô hiệu hiệu ứng mọi quái của <ai> đến hết lượt (<lá>)" and "<ai> không nhận N sát thương chiến đấu lượt này (<lá>)". Story `Board/FieldRow` `NegatedUnit`. Rules text in `docs/HowToPlay.md` + `HowToPlayDialog`.
- **Agent.** The prompt (`internal/agent/claude.md.tmpl`) has a **Negated monsters** bullet: what turns off, what stays (printed stats, gains, equips, leave effects), Silencing Seal hits both sides, Royal Edict's battle-damage drawback (attack only to destroy).
- **Cards.** Royal Edict / Chiếu Chỉ, **MYT 100**, epic instant, faction-less, script `royal_edict.lua`; Silencing Seal / Ấn Phong Ấn, **MYT 101**, epic continuous, faction-less, `continuous: { turns: 3, cast_hp: 4, negate_monsters: true }`, no script. Printings `normal` + `foil` + `fullart` (as Typhoon), images `royal_edict.webp` / `silencing_seal.webp` with records in `data/cards/art/`.
- **Moved:** `TestShippedDataLoads` (169, MYT 101), the agent-text golden (regenerated with `UPDATE_GOLDEN=1`, both cards owner-approved in `CRD-028`; the diff adds only `royal_edict` and `silencing_seal`), `make faction-docs` and `docs/factions/shared.md` (both rows left the planned lists: 4 cards left in the anti-meta group), the register in `docs/card-design.md`, `docs/mechanics.md` (**Negated monsters**), `docs/lua-api.md` (v63).
- **Not done:** unmeasured in play; balance with the other `CRD-028` cards.
- **Guards.** `internal/engine/negate_test.go` (auras on both sides, printed stats and equip grants kept, printed keywords off and views, taunt and Bay, Seal leaving, Pending / face-down Seal, Bất tử, Thu hồi and Tự huỷ after attack, targeted and hand_empty Tự huỷ, attack_needs, per_turn listing, battle / turn / heal / summon triggers, leave effects run, Royal Edict side and arrivals and turn end, battle damage blocked both ways but effect damage hits, guards, the cast HP cost, Deflect, hatch), `TestContinuousNegateMonstersAndCastHP` (cards), `internal/effects/negate_monsters_test.go` (sandbox, data, both cards in game), `internal/mcpserver/negate_test.go` (agent state `negated` / `no_battle_damage`, history event), `TestPromptNegation` (agent), `TestDescribeTrapEvents` (chat), vitest `negation.test.ts` and the `describeEvent` cases, story `Board/FieldRow` `NegatedUnit`, the `HowToPlayDialog` story.

## `EFX-089`

**While a card stands, every effect damage the opponent takes is followed by more.** Raised 2026-12-05 out of `CRD-028` for Nightmare Room / Phòng Ác Mộng, closed 2026-12-08.

- **What was there.** Battle damage and effect damage both went through `damageFrom` (`internal/engine/battle.go`); battle damage passed no source card (`Game.damage`, the battle-only path), every effect damage passed its card. HP costs (`pay_hp`, summon HP costs, `cast_hp`, upkeep) subtract `g.hp` directly and never reached it.
- **Owner decisions 2026-12-08.** (1) Copies stack: each Room in its owner's zones adds its own +1 (two copies, +2 per damage event). (2) What counts: every effect damage the opponent actually takes, from any source (spells, monster effects, traps, Bitter Fruit's converted heal, the opponent's own effects). Not counted: battle damage (direct and excess), HP paid as a cost (Typhoon, Volcanic Burst, Silencing Seal), damage a ward stopped, and the +1 itself (no loop). (3) One extra per damage event, after the base lands; if the base ended the game, nothing more.
- **Rulings (controller).** Card data, not a script (engine design rule): `continuous: { turns: 5, opp_effect_damage_bonus: 1 }`. Read live from the zones like `healCurse` (resolved, face up; destroyed or expired lifts it at once). It hits the Room owner's opponent only: the owner's own damage to themselves is not raised. The bonus is its own `damage` event (card = Nightmare Room, player = the victim), through the damage path, flagged so it raises no other Room; a ward that is up would stop it too.
- **Rulings (builder).**
  - **Where it hooks.** `damageFrom` now applies the base through a new `takeDamage` (ward check, HP loss, `damage` event, `hp_zero`), then, when the base had a source card, removed HP and did not end the game, calls `effectDamageBonus(victim)` (`internal/engine/field_spells.go`). Each standing Room deals its amount through `takeDamage`, so the "flag" is the path itself: the extra never re-enters `damageFrom` and cannot loop, even with a Room on each side. In practice the ward never stops the extra (a ward up would already have stopped the base, and nothing sets one in between), but it is checked.
  - **"Effect damage" = a damage with a source card.** Every `damageFrom` call site was checked: `Game.damage` (battle, nil source), `effectAPI.Damage` / `LoseHP` (the card), `healSeat` (Bitter Fruit), the battle-destroy trap result (the trap). No HP cost goes there, so none is raised.
  - **Return values: Lua API v68 (owner decision 2026-12-08).** The first build kept `ctx.damage` / `ctx.lose_hp` returning the base only, to avoid a bump; the owner chose the other way. `damageFrom` now returns the HP the victim lost in total, every Room's extra included and capped by the HP they had, so `Damage` / `LoseHP` and both Lua calls return it: `ctx.damage(2)` under one Room returns 3, under two 4, and 0 when a ward stopped the base (no extra follows). The only shipped script that reads the value, Sylvan Sovereign, tests `== 0`, which a ward or game over still gives.
  - **Several Rooms** deal in zone order, one event each; game over stops the rest.
  - **Range.** `opp_effect_damage_bonus` is 1-9 (`maxEffect`), with or without a script; a key on any other card type is the existing `continuous:` load error.
- **Card.** Nightmare Room / Phòng Ác Mộng, **MYT 111**, epic, faction-less continuous spell, 5 turns, no upkeep, no script, printings `normal` + `foil` + `fullart` (as Typhoon and Silencing Seal), image `nightmare_room.webp` (art shipped with the card, `data/cards/art/nightmare_room.md`).
- **Log and UI.** No new detail: the extra reads as the existing effect-damage line ("<ai> gây 1 sát thương (Phòng Ác Mộng)"). The rules text (`docs/HowToPlay.md` + `HowToPlayDialog`, asserted in its story) gained one sentence; `ui/src/types/game.ts` lists the key.
- **Moved:** `TestShippedDataLoads` (181, MYT 111), the agent-text golden (regenerated with `UPDATE_GOLDEN=1`, the card being owner-approved in `CRD-028` with its text fixed; the diff adds only `nightmare_room`), `make faction-docs` and `docs/factions/shared.md` (the burn group is complete), the register in `docs/card-design.md`, `docs/mechanics.md` (Continuous spells, Turn wards), `docs/lua-api.md` (v68: return values), the `internal/effects/sandbox.go` version note, the agent prompt (`internal/agent/claude.md.tmpl`).
- **Not done:** unmeasured in play; stall decks' answer to burn and pings was `CRD-036`, refused 2026-12-09 (burn is a strategy).
- **Guards.** `internal/engine/nightmare_room_test.go` (two events, copies stack, battle damage direct and excess, HP cost, ward, lethal base, the extra as the winning hit, no loop, `Pending`, destroyed, cast and expired, own damage, the opponent's own damage, Bitter Fruit, the v68 return: 3 / 4 / 0 and capped at the HP left), `TestContinuousEffectDamageBonus` (cards), `internal/effects/nightmare_room_test.go` (data; Volcanic Burst's cost unchanged and its 5 raised to 6; a script reading `ctx.damage`'s total), `TestNightmareRoomDamageInAgentView` (mcpserver), `TestPromptNightmareRoom` (agent), the `HowToPlayDialog` story.

## `CRD-025`

**Battle Mage stays as printed; stall decks get an answer instead.** Raised 2026-12-01, refused 2026-12-08 by the owner ("không đổi lá").

- **The evidence.** The 2026-12-01 bo3, Lạc Hồng (human) against Hiệp sĩ (Claude), `runs/20261201-231918`, `-233157`, `-234556`. Game 2, 26 turns: Claude never attacked past the Taunt walls and won on Battle Mage pings alone, 17 activations, 34 damage, the human dealt 0. At DEF 5 the Mage also sits above the Mực nước until level 5. One game; no win rate for Battle Mage decks was measured.
- **Options weighed.** Change the card (once per turn per player, a HP cost, a field requirement) or give stall decks an answer. On 2026-12-05 the owner tied the question to the burn cards of `CRD-028`, which feed the same stall-and-burn plan; all six shipped by 2026-12-08, Nightmare Room (`EFX-089`) last, which makes each ping 3.
- **Owner decision 2026-12-08.** Do not change Battle Mage; give stall decks an answer. That answer became `CRD-036`, refused by the owner on 2026-12-09 before anything was designed (burn is a deck strategy).
- **Reopen as a new item when:** a measured win rate for Battle Mage decks over N games puts it above the pool, or play shows stall decks cannot win against it at all.

## `EFX-086`

**A trap answers the opponent's draw or search effect; Bottomless Well ships.** Raised 2026-12-05 out of `CRD-028` (owner-approved card, text fixed), closed 2026-12-08.

- **What was there.** `opp_effect` traps answer every opponent link without its kind; nothing said which lines draw. Mill (`EFX-084`) was `ctx.mill_opp` in acting hooks only, and trap hooks are read-only.
- **Owner decisions 2026-12-08.** (1) At activation, by a data label: each effect line that draws or searches carries a label in the card data, and the trap fires in the chain window when the opponent activates a labelled line, like `opp_effect`, so the mill resolves before the draw and may change what they draw. (2) Counted: drawing from the deck and searching a named or chosen card from the deck to the hand, by an effect. Not counted: graveyard to hand, stealing from the opponent's hand, the turn's normal draw. (3) After the first build (2026-12-08): the label applies only when the **activator** draws or searches. A line by which only the activator's opponent draws loses it; a line by which the activator draws, alone or together with the opponent, keeps it. (4) Accepted as built: the trigger answers triggered draws as `opp_effect` answers triggered links, and the mill is the `opp_mill` result key on every chain result.
- **Rulings (controller).** A new trap-only trigger `opp_draw_effect` ("Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài"), `can_trigger` / `on_trigger`, raised from the same place as `opp_effect`, only for a labelled line. The mill reuses `EFX-084`'s rule on the activator, 3 cards, a short deck mills what remains. Lua API v70. Label every shipped draw or search line, with a check so a future card cannot forget it. The label never leaks a hand card; the agent prompt says a draw or search can be answered.
- **Rulings (builder).**
  - **The label** is `draws: true` on an `effects.list` line (`effectYAML.Draws` -> `engine.Effect.Draws`, `json:"-"`: no view, `/api/cards`, MCP result or the agent-text golden carries it, so a hand card's label cannot leak; the activated line's label shows only through the trap that answers it). A link is a draw link when its card's line with the link's trigger carries it (`link.draws`). A label on an `on_field` line is a load error (never a link).
  - **What got the label** (29 cards, 30 lines): every line by which the activator draws (`ctx.draw(ctx.owner, …)`), searches (`ctx.search`) or takes a revealed card (`ctx.take_revealed`), or whose trap / hand-trap result draws for its owner (`draw`, `summon_draw`). Shared Fortune and Clean Slate keep it (the caster draws beside the opponent), Night Owl keeps it (its owner's later `summon_draw`). Heaven's Bounty (`ctx.draw(1 - ctx.owner, 3)` only) and Nullify (`opp_draw` only) lost it under decision (3); the first build had labelled them ("the line draws, whoever draws"). Taishang Laojun carries two (`summoned` search, `per_turn` draw 2); Trong Thuy only `leave` (its `turn_start` steal is not counted); Au Co only `graveyard` (its search), not `summoned`. Not labelled: `create_card`, `take_random_opp_hand`, `grave_to_deck`, mills, Hush Crow's `deck_lock`.
  - **The consistency check** is a test, not a loader rule (the loader does not read Lua source): `TestShippedDrawsLabelsMatchScripts` (`internal/cards`) strips Lua comments and fails when a script draws or searches and its card has no labelled line, or a card has a labelled line and its script does not; it also pins the count (29). It is per card: with several lines the author picks the right one. `drawsLabelExceptions` lists, with the reason, the cards whose script draws only for the opponent: `heavens_bounty`, `nullify`; a listed card that is labelled, or whose script no longer draws, fails too.
  - **Which links** (accepted by the owner, decision 4). Exactly `opp_effect`'s: every link the opponent controls, triggered ones included (Bị phá, Xuống mộ, Đầu lượt, Cuối lượt, Rời sân, Tiêu diệt, a fired trap, a hand trap), not only activations; the brief's "turn_start auto effects do not open a chain window" is not the engine's model (`raise` -> checkpoint -> `push` opens the window for every link). The Draw phase is no link, so it never opens. A side never answers its own link; a trap set this turn never fires.
  - **Both triggers on one card.** No data can load one: a trap lists one effect, and the only pair stays `attacked` + `opp_effect`, so `opp_draw_effect` is always alone (load error otherwise). The engine still handles it (`chainTrapTrigger`): one `trap:<zone>` option; it fires as `opp_effect` when that gate is open, else as `opp_draw_effect`; the trap's link carries the trigger it fired with (`effect` detail, `chain` trigger).
  - **The mill is a result key** (accepted by the owner, decision 4), as Backfire's damage (`EFX-091`): trap hooks stay read-only. `opp_mill = 1..5` (`ChainTrapResult.OppMill`) is valid in every chain result (`opp_effect`, `opp_draw_effect`, `from_hand`); the engine applies it in `applyChainResult` through `Game.millTop`, the body of `MillOpponent` moved out: public `mill` events, Xuống mộ fires, a short deck mills what it holds and never loses. Order inside a result: ward, `deck_lock`, `summon_draw`, `opp_mill`, `opp_draw`.
  - **Deck-out.** Milling never loses (`EFX-084`). If the mill empties the deck, the answered draw then meets an empty deck and loses by `RUL-032`; a search finds nothing to take.
  - **Engine interface.** `engine.DrawChainTrapEffects{CanTriggerDrawChain, OnTriggerDrawChain}` beside `ChainTrapEffects`, implemented by `effects.Runner` (ctx.trigger `opp_draw_effect`, the same `ctx.event.link`). The label is not in `ctx.event`.
- **Card.** Bottomless Well / Giếng Không Đáy, **MYT 114**, trap, rare, faction-less, trigger `opp_draw_effect`, text "đối thủ đưa 3 lá trên cùng deck xuống mộ." (rendered with the keyword label it reads exactly as the approved text), no gate, `on_trigger` returns `{ opp_mill = 3 }`; printings `normal` + `foil` (as Backfire), image `bottomless_well.webp` (art shipped with the card, `data/cards/art/bottomless_well.md`).
- **Log and UI.** No new log line: "<ai> kích hoạt bẫy Bottomless Well", the effect line with the keyword label, then one "<ai> đưa <lá> từ deck xuống mộ" per card (vitest case in `describeEvent.test.ts`). The keyword `opp_draw_effect` renders as a chip like `opp_effect`; theme colour `keyword.opp_draw_effect` (indigo, a darker neighbour of `opp_effect`), fixture entry. `docs/HowToPlay.md` + `HowToPlayDialog` gained the Bottomless Well line (story `TrapCards`).
- **Wording after decision (3).** The keyword's explanation (Go, `GLOSSARY.md`, the UI fixture; the agent-text golden regenerated again, only that string differs from the first build), the agent prompt, `docs/HowToPlay.md` + `HowToPlayDialog` and the docs say "an effect by which they draw or search" and name Heaven's Bounty and Nullify as not counted.
- **Moved:** `TestShippedDataLoads` (184, MYT 114), the keyword pins (36 live with `opp_third_summon`), `data/cards/GLOSSARY.md`, every shipped-card test that compares `engine.Effect` values (they now carry `Draws: true` where labelled), the agent-text golden (regenerated with `UPDATE_GOLDEN=1`, the card being owner-approved in `CRD-028` with its text fixed; the diff adds only `bottomless_well` and the `opp_draw_effect` keyword: the labels do not reach agent text), `make faction-docs` and `docs/factions/shared.md` (the deck-out group is complete), the register and the checklist in `docs/card-design.md`, `docs/mechanics.md` (keywords, traps, chains), `docs/lua-api.md` (v70), `docs/ui-keys.md`, the `internal/effects/sandbox.go` version note, the agent prompt (`internal/agent/claude.md.tmpl`).
- **Not done:** unmeasured in play; no shipped graveyard-to-hand call exists yet (`CRD-034`), so that exclusion is untested beyond "unlabelled lines never open it".
- **Guards.** `internal/engine/draw_trap_test.go` (mill before the draw, the draw reads the new top, event order, the trap spent; not offered against a Nullify-style trap whose result only makes the Well's owner draw, and offered once that line is labelled (`TestDrawTrapNotOnAnOpponentOnlyDraw`); not offered on an unlabelled line, the owner's own line, a closed gate, a trap set this turn; short deck mills 2 then the draw loses; no window on the Draw phase; a card with both triggers), `internal/cards/draws_label_test.go` (label parses, `on_field` refused, trap-only trigger and no pair, keyword, script/label consistency with the exceptions list), `internal/effects/bottomless_well_test.go` (`opp_mill` parse 1..5 and refusals, v70 hooks: trigger, event, read-only, data, Borrowed Luck answered with 3 milled before the draw while Fireball is not), `TestDrawsLabelNeverInAgentResults` (mcpserver), `TestPromptBottomlessWell` (agent), vitest `describeEvent`, story `HowToPlayDialog/TrapCards`.

## `EFX-093`

**A "Chỉ Triệu hồi thường" monster gets one named way in; Oath of Two Blades ships.** Raised 2026-12-08 by the owner out of `CRD-034` (Knight Commander comes too late), closed 2026-12-08.

- **What was there.** `no_special_summon` (`RUL-016`) refused every Triệu hồi ĐB, so Knight Commander came only by its Normal Summon over an Elite Swordsman and a Dark Knight, both on the field. `summon_by_tag` (`EFX-061`) already let a tagged card's `summon_card` bring in a monster, but such a monster can never be Normal Summoned. `ctx.sacrifice(slot)` worked only in a `per_turn` choice; a cast gate could not read the hand.
- **Owner decisions 2026-12-08.** (1) The numbers stand: 5 HP (castable only while HP is above 5), epic, no Battle phase that turn. (2) When Elite Swordsman (or Dark Knight) is both in the hand and on the field, the player chooses which copy, per material. (3) When Knight Commander is both in the hand and the deck, the player chooses hand or deck.
- **Rulings (controller).** `special_by_tag: <tag>` is card data, a load error unless beside `no_special_summon` and with a known tag; a `summon_card` run by a card with that tag may Special Summon the monster, every other Special Summon is still refused by `specialSummonRefusal`. New tag `oath` (Lời thề). `ctx.sacrifice(slot)` allowed in `on_choice` of a cast (field material; hand material by `ctx.discard`). Gate: HP above 5, both materials across hand and field, a Commander in hand or deck, a slot after the materials leave. Order: pay 5 HP, materials to the graveyard, Special Summon, no Battle phase. Lua API v71.
- **Rulings (builder).**
  - **The refusal** reads the source card's tags: `NoSpecialSummon && (SpecialByTag == "" || source == nil || !source.Tags contains SpecialByTag)`. `summon_self`, trap and hand-trap summons pass no source (nil), so they still refuse it; Blood Resurrection's gate still skips the Commander because `grave_cards` keeps `no_special_summon` true. `special_by_tag` is also a load error with `summon_to` or `summon_by_tag`, and on a spell or trap.
  - **`ctx.has_card` in `can_cast` (v71).** The gate needs the hand (materials, Commander), and `has_card` answered only in private choice hooks and a trap gate. It now answers in `can_cast` too (the owner's own hand and deck), on the same ground as `deck_cards` there: only the owner sees its `legal`. This widening was not in the brief; the gate the brief asks for cannot be written without it. The owner approved it on 2026-12-08.
  - **The cost hook** pays the 5 HP and calls `skip_battle` (`cost`, `RUL-018`), as Typhoon and Blood Resurrection do: a negated cast has still paid both. So the `battle_skip` event comes right after the `cost` event, before the materials leave, not last as the brief's order lists; the flag only matters at `to_battle`, so play is the same. `skip_battle` stays a script error in a cast's `on_choice`.
  - **"No prompt with one source" yields to the private-step invariant.** Opening a private step must never depend on hidden cards (`CLAUDE.md`, Hidden information). So: a material step opens only while the **field** (public) holds that material, listing its field slots plus `hand` when the hand holds one; with no field copy the hand copy goes without a step (it is discarded in the next step's answer, keeping the order). The Commander step (hand, deck, both hidden) **always** opens, with one option when only one zone holds it, as the trap `summon` source step does. Consequences: a one-option material step when the field holds the material and the hand does not, and a one-option Commander step whenever only one zone holds it. Both are confirms the opponent cannot read anything from; the controller's "no prompt" would have told the opponent whether the hand held a second copy.
  - **A full field.** The hand copy of the first material is offered only while the other material is on the field to free a slot, and the second material's hand copy only while a slot is free, so the Commander always has a slot when the gate passed. With nothing left to take a step lists only `skip`.
  - **Leaving.** A field material leaves by `ctx.sacrifice` (Xuống mộ fires, no Bị phá, as every sacrifice), a hand material by `ctx.discard` (Xuống mộ fires). Neither Elite Swordsman nor Dark Knight has a Xuống mộ or Rời sân effect, so nothing fires today.
  - **The Commander** lands by the short-form `summon_card` (public slot and stance steps): a Special Summon, no Khi được Triệu hồi thường, its Trên sân aura as usual; a deck take shuffles.
  - **Main 2.** No phase limit (unlike Blood Resurrection): cast in Main 2 the lost Battle phase costs nothing, since the battle is over and the Commander could not attack this turn anyway; the agent prompt says so. The owner kept Main 2 open on 2026-12-08 (no Main 1 limit).
- **Card.** Oath of Two Blades / Lời Thề Song Kiếm, **BAS 77** (BAS 71-76 are reserved for `EFX-092` / `CRD-037`), epic instant, faction knight, tags `[oath]`, printings `normal` + `foil` + `fullart` like the other BAS epics, image `oath_of_two_blades.webp` (art 2026-12-08, record `data/cards/art/oath_of_two_blades.md`). Text: the trigger label "Kích hoạt:" is printed in front of every cast line, so the line reads "Chỉ dùng khi HP của bạn trên 5: trả 5 HP, gửi …" and renders as "Kích hoạt: Chỉ dùng khi HP của bạn trên 5: trả 5 HP, …"; the approved text had "Kích hoạt:" in the middle, which would have printed twice. Every approved word is kept, cards named by `{card:<id>}`. Knight Commander gains `special_by_tag: oath`; its rules line reads "Chỉ Triệu hồi thường, hoặc Triệu hồi ĐB bằng lá Lời thề" (UI chip, faction doc).
- **Numbering.** `TestBasicPoolHasSixtySixCardsNormalFirst` required BAS numbers without a gap; it now skips the reserved BAS 71-76 (`reservedBAS`), until those cards ship. Later on 2026-12-08 `EFX-092` renumbered the series (a new card joins the end of its faction's block) and dropped the gap: Oath of Two Blades is now **BAS 51**, the end of the Hiệp sĩ block (see `EFX-092`).
- **Moved:** `TestShippedDataLoads` (185), the BAS count (71), the faction pin, the tag pins (`TestLiveTags`, `TestTagsRoute`), `data/cards/GLOSSARY.md` (tag `oath`), the agent-text golden (regenerated with `UPDATE_GOLDEN=1`, owner-approved card; the diff adds only `oath_of_two_blades`: `special_by_tag` and tags are not agent text), `make faction-docs`, `docs/factions/knight.md` and `shared.md` (Oath shipped), the register in `docs/card-design.md`, `docs/mechanics.md`, `docs/lua-api.md` (v71), the `internal/effects/sandbox.go` version note, `/api/cards` (`special_by_tag`), the UI type, `cardOf` and the rules chip, `docs/HowToPlay.md` + `HowToPlayDialog` (the "Chỉ Triệu hồi thường" exception and the Oath line), the agent prompt.
- **Not done:** unmeasured in play; no art; `CRD-034` stays open (1 of its 10 cards shipped here).
- **Guards.** `internal/engine/special_by_tag_test.go` (refusal by source tag; `summon_card` long and short form from hand and deck by an oath card; another card's `summon_card` and a `summon_self` revive refused; Normal Summon unchanged; `Sacrifice` in a cast choice and still refused in `on_cast` and other triggers; `HasCard` in a cast gate, not in `can_activate`), `internal/cards/special_by_tag_test.go` (parse, load errors, faction doc line), `internal/effects/sacrifice_cast_test.go` (v71 sandbox guards), `internal/effects/oath_of_two_blades_test.go` (data; all from hand; Commander from deck; hand-or-deck choice; materials from field; mixed both ways; the player's material choice; full field; gate cases HP 5, no Commander, a missing material; Battle phase skipped; event order; Blood Resurrection still cannot revive the Commander), `TestOathStepsNoLeak` (mcpserver), `TestAPICardsRulesFields` (server), `TestPromptOathOfTwoBlades` (agent), vitest `rulesLines`.

## `CRD-014`

**The MYT pack goes on sale.** Raised 2026-11-29 out of `CRD-006`; closed 2026-12-09.

- **What shipped.** `data/packs/myt_booster.yaml` lost `coming_soon: true` and gained `image: pack_myt_booster.webp` (art made by the owner, record `data/cards/art/pack_myt_booster.md`, beside `pack_bas_booster`). Size 5, both slot tables, the printing table and the price (100 vàng) are the BAS ones, unchanged. `POST /api/packs/myt_booster/open` now charges and opens like BAS.
- **The pool.** 117 MYT cards (tokens excluded; 9 MYT tokens are declared and never rolled), numbered 1..117 with no gap, a normal printing first on every card. By rarity: 26 common, 45 rare, 36 epic, 10 legendary, so every rarity the slot tables weigh has a card and the loader's per-rarity check passes now that `coming_soon` no longer skips it. By faction: Lạc Hồng 37, Tây Du 33, Cổ Tích 22, faction-less 25; the roll table takes the faction-less cards like any other MYT card. (118 since EFX-083, Barren Waste, 46 rare.)
- **Kept.** The `coming_soon` path (loader, 409 `Gói sắp ra mắt`, `ComingSoonBadge`) stays for future packs; no shipped pack uses it today. The `ShopPage` `ComingSoon` story now uses a made-up pack (`next_booster`) instead of the MYT pack.
- **Missing art file.** Neither the loader nor any test checks that a pack's `image` exists on disk (only a bare file name is validated); without the file the shelf shows a broken image, since the pattern fallback runs only when `image` is empty.
- **Guards.** `TestMythPoolHas118CardsNormalFirst` (`internal/cards`: count, numbering, normal first, one card per weighed rarity), `TestLoadBasBooster` (MYT for sale, its image, the BAS tables), `TestMythBoosterOpens` (`internal/shop`: 2000 opens, only MYT cards, never a token, faction-less cards and all four rarities rolled), `TestPackNeverRollsToken` (now covers MYT).

## `CRD-036`

Refused 2026-12-09 by the owner: "bỏ qua, deck burn là 1 chiến thuật". Raised 2026-12-08 out of `CRD-025`; nothing was designed or measured. Four shapes were offered (a lasting −1 to each effect damage taken, a trap destroying the pinging monster, effect damage turned into healing, a per-turn cap on effect damage as a rule), with a faction-less MYT card as the home; the owner declined all of them. The existing answers stay: Warding Charm, Sealing Rune / Nullify, Silencing Seal and Royal Edict, Gust and Typhoon. The refusal and what would reopen it are in `TODO.md` § Decided against.

## `WEB-026`

**Closed 2026-12-10.** The UI language is its own setting, `uiLang`, and the whole UI follows it except HowToPlay (`WEB-032`). PR 1 (2026-12-09) shipped the chrome and every page; PR 2 shipped the duel table, the game log, the rules lines, the decision dialogs and the Sacrifice explanation. Specs: `docs/superpowers/specs/2026-12-09-english-ui-design.md`, plan `docs/superpowers/plans/2026-12-09-english-ui-table.md`.

- **Owner decisions 2026-12-09.** (1) `uiLang` is a separate setting (`vi` | `en`), default `vi`. (2) i18next + react-i18next, not a hand-written `t()`. (3) The server adds a machine `code` beside the Vietnamese `error`, and the UI translates by code. (4) HowToPlay is split out to `WEB-032`. (5) Two PRs: PR 1 infrastructure, chrome and pages; PR 2 the duel table, log, rules lines and decision dialog. (6) Reuse the agent's English game terms (the spec glossary). (7) The language may switch mid-match and inside `DeckEditor`, whose snapshot is sorted by card id. **Follow-ups the same day:** reword the Sacrifice `explain_en` and regenerate the agent-text golden for that one line only, in PR 2 (approved for that change only); and `name_en` for packs and shipped decks, in PR 1.
- **Libraries.** `i18next` 27.2.11 and `react-i18next` 18.0.3, exact pins. Resources in `ui/src/i18n/{index,vi,en}.ts`; `vi.ts` is the source and holds today's strings word for word.
- **Store.** `cardfight.settings` is version 2; a version-1 object reads with `uiLang: "vi"` and every other field kept. `<html lang>` is set at startup and on every change.
- **Error codes.** Bodies are `{error, code, params?}`; `error` is byte-identical to before. 33 server codes, pinned by `TestErrorCodesStable`. Five codes are client-only: `pack_empty`, `pack_malformed`, `pack_open_timeout`, `deck_full` and `unknown`. The client keeps errors as objects and translates at render (`errorText`); in `vi` the server text shows for `pack_open_failed`, `match_start_failed` and `agent_start_failed` (no regression), in `en` the generic text (the detail is lost).
- **`name_en`.** 2 packs and 13 shipped decks. Optional in the loaders (1-40 characters trimmed, so fixtures keep loading), required of shipped data by `TestShippedNamesEN`, served beside `name`, picked by `localName`. It never reaches the agent (`TestNameENStaysOutOfAgent`); the agent-text golden is untouched in PR 1.
- **`DeckEditor`'s dirty snapshot** now sorts by card id, so a language switch no longer marks it dirty (the edge noted under `WEB-025` is closed).
- **Still Vietnamese:** HowToPlay (`WEB-032`), series names, the chat replies and the WebSocket error frames.
- **PR 2 (2026-12-10).** The duel table, `describeEvent` (the log), `rulesLines`, `actionLabel`, the notes and pills, the decision and opening dialogs, the coin toss, the agent panel and the chat panel chrome read `t(...)` from `ui/src/i18n` (`duel`, `log`, `rules`, `pills`, `notes`, `spoken` namespaces). `vi.ts` keeps every old string word for word; the one deliberate vi edit is `settings.cardLang.hint`, which lost "Nút bấm và câu log vẫn là tiếng Việt." and in `en` now reads "Applies at once, even mid-match."
- **The language rule.** Chrome (sentences, labels, aria labels, hints, pills, notes, log sentences, dialog titles, countdowns) follows `uiLang`. Card text and every served term (rules lines and their cost connectives `Phe` / `tên có`, effect lines, option labels, keyword, faction, tag, counter and condition labels) follows `cardTextLang`. Card names follow `cardNameLang`. A served term inside a chrome sentence is never re-typed: it comes from the catalogue the page already localized, so an English UI over Vietnamese card text reads `Summon (Hiến tế 2)`.
- **Owner answers to PR 2, 2026-12-10 ("theo đề xuất").** Q1: a served term inside a chrome sentence follows `cardTextLang`. Q2: the countdowns and "Claude's card: you choose" moved from `cardTextLang` to `uiLang` (the `DecisionDialog` `EnglishMode` story's countdown expectation became Vietnamese; its option labels stay English). Q3: cost-line connectives are card text, `cardTextLang`. Q4: the WebSocket `{"type":"error"}` frames and the chat sentinels stay untranslated. Q5: `settings.uiLangHint` is kept word for word.
- **The log in English.** Lines are past tense ("Claude drew Slime", "You summoned Slime to slot 2"), so one key serves both seats; where the side changes the wording (`của bạn` / `của Claude` → "Your X" / "Claude's X") there are two whole-sentence keys (`…Mine` / `…Claude`). `{{who}}`, `{{card}}` and the like are slots filled with styled segments (`fill` / `slot` in `ui/src/utils/segments.ts`); `segments.map(s => s.text).join("")` is the sentence in both languages. Plurals: `vi` has `_other` only, `en` `_one` + `_other`; the param is `count` only on plural keys.
- **Hidden marks.** The wire is unchanged: `match.HiddenMark` (`[lá ẩn]`) and `match.OpeningSealText` stay Vietnamese. `agentText` (`ui/src/utils/agentText.ts`) renders them as `[hidden card]` and `[Claude is choosing in the opening step]` in the agent panel (text, tool call and tool-result error lines), the log's reason line and the reason bubble. It is display only: never applied to state, the wire or the chat, and the seal is replaced only on exact equality.
- **The golden.** The agent-text golden differs from `ed5de2d8` by exactly one line, the `sacrifice` `explain` (owner approved 2026-12-09): the example `Sacrifice (1 Goblin faction)` became `Sacrifice (1 Goblin)`. The Vietnamese `Explain` is unchanged.
- **Ruling.** `attackLockNote` in vi now shows the served faction label instead of the raw faction id. The old text was a raw-id bug and no shipped card has a faction lock today; one vi note differs from before for faction locks. The named-sacrifice hint (`DuelTable.tsx`) takes the same fix: it now passes the factions to `costParts`, so a faction inside `sacrifice_all` shows its served label instead of the raw id (no shipped card has one).
- **Storybook preview.** The preview resets `DEFAULT_SETTINGS` before every story: resetting only `uiLang` let a leaked `cardTextLang` break `RulesText` in full runs.
- **Known gaps.** `FLAG_CHIP_MAX` is tuned on vi text; an English keyword with no catalogue entry shows its raw id; the `waterImmune` "Water Level" literal has no served label.
- **Guards (PR 2).** `ui/src/i18n/strayVietnamese.test.ts` (a new Vietnamese literal outside `ui/src/i18n` fails it; `STRAY_ALLOWED` lists the six kept on purpose), `TestSacrificeExplainMatchesCostLine` (`internal/cards`), `agentText.test.ts` (including "marks mirror the server", which pins both marks to the Go source), the `describeEvent` and `rulesLines` English cases, and the PR 2 English stories (each ends with a live switch back to `vi`, which catches stale text).
- **Guards.** `ui/src/i18n/resources.test.ts` (key parity, plural, placeholders, no empty value, every server code has a text), `TestErrorCodesStable`, `TestNoBareErrorBodies`, `TestShippedNamesEN`, `TestDeckNameENLoads`, `TestPackNameENLoads`, `TestDecksServeNameEN`, `TestPacksServeNameEN`, `TestNameENStaysOutOfAgent`, `settingsStorage.test.ts`, `localize.test.ts`, and the English stories via `uiLangStory` (`ui/src/fixtures/uiLang.ts`).
