# Factions (Phe) — design (`CRD-005`)

Approved by the owner on 2026-11-26. The membership list and the name "Phe" were approved earlier the same day (see `TODO.md` `CRD-005`).

## Intent

Today a deck theme exists only through name matching ("Goblin" in a card's name). Rừng cannot be matched at all, because Elf Archer, Dark Elf and Treant share no name part. A faction gives each card one theme. Effects and deck building can read it. It is also the ground for the per-faction plans `EFX-032`..`EFX-035`.

**Non-goals:**
- Spells (`RUL-011`).
- New cards.
- Deck-building rules that depend on faction (for example "a deck must be one faction").

**Anti-goal:** borrowing Yu-Gi-Oh! wording. In code and data the term is `faction`, never "archetype".

## Decisions

### Data

- Card YAML takes `faction: <id>`. Ids: `dragon`, `goblin`, `forest`, `knight`. Labels: Rồng, Goblin, Rừng, Hiệp sĩ.
  - The value is single: one faction per card, never a list.
  - An unknown id is a load error that names the file and the card.
  - Tokens have no faction field. The token decoder is strict, so a token carrying one is rejected.
- A card with no faction simply has none (owner decision, 2026-11-26: there is no "Đánh thuê" concept; that was only a temporary word). No `Phe:` line, no label, no filter option. The field is omitted in YAML and JSON.
- Membership:
  - Rồng: Dragon Egg, Dragon Whelp, Legendary Dragon.
  - Goblin: Goblin Scout, Goblin Warrior, Goblin Queen, Goblin King.
  - Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup.
  - Hiệp sĩ: Squire, Elite Swordsman, Dark Knight.
  - No faction: Slime, Shadow Assassin, Battle Mage, Ancient Guardian, Phoenix Warrior.
- The faction list lives in Go: ids and labels in `internal/engine` (like `CounterKinds`), the colour token in `internal/cards/factions.go`.
  - `GET /api/factions` returns `[{id, label, color}]` in list order, for the 4 factions.
  - The UI keeps no faction labels of its own. It owns no faction copy at all.
- `engine.Card.Faction` (`json:"faction,omitempty"`) reaches `GET /api/cards`, every view, MCP results and so the agent.

### Effects read the faction

- `engine.Presence` gains `Faction string json:"faction,omitempty"`.
  - Exactly one of `name` / `contains` / `faction` must be set.
  - `Matches` takes the card, not the name: `Matches(c Card) bool`. A faction match is `c.Faction == pr.Faction`. A token never matches a faction.
- Four places share `Presence`, so all of them accept `faction`:
  - cost `presence`;
  - cost `sacrifice_match`;
  - `ctx.count_own_field{faction = "goblin", exclude_self}`;
  - `ctx.hand_cards{faction = "goblin", except}`.
- An unknown faction id is a load error in YAML and a script error in Lua.
- Display:
  - presence: `Hiện diện (Phe Goblin)`;
  - sacrifice_match: `Hiến tế (1 Phe Goblin)`.
- **Goblin King and Goblin Queen move to the faction (owner: yes).** Behaviour today is identical, because the same 4 cards are matched.
  - King script: `count_own_field({ faction = "goblin", exclude_self = true })`. Text: `+1 ATK cho mỗi quái Phe Goblin khác trên sân của bạn.`
  - Queen cost: `sacrifice_match: { faction: goblin }`. Shown as `Hiến tế (1 Phe Goblin)`.
  - Queen script: `hand_cards{ faction = "goblin", except = { "Goblin King", "Goblin Queen" } }`. Text: `Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay.`

### Series and pack names (owner: ok)

- `series.name` changes from "Cơ bản" to **"Thế giới Huyền ảo"**. Code `BAS` stays.
- The pack name changes from "Gói Cơ bản" to **"Gói Thế giới Huyền ảo"**. Its id `bas_booster` stays.
- Tests that quote the old names follow.
- Unrelated "Cơ bản" labels stay: the rules dialog tab, and the agent panel's Cơ bản/Nâng cao switch.

### UI

- Each faction gets a theme colour pair `faction.<id>.text` / `.textOnDark`.
  - The colour token is what `GET /api/factions` names.
  - The four colours must be distinct from one another.
- Catalog (`#cards`):
  - a `Phe` filter: Tất cả, Rồng, Goblin, Rừng, Hiệp sĩ (the API's factions only);
  - the detail shows `Phe: <label>`, and no Phe line for a card without a faction.
- Deck builder grid: the same `Phe` filter. `DeckEditor` already reuses `CatalogFilters`.
- **No faction tag on the card face** (owner decision, 2026-11-26). The faction stays in the data and shows only in the detail panels, as `Phe: <label>`, in the faction colour:
  - the catalog detail, the deck editor detail, and the duel side panel (`CardDetail`, which the duel table, the decision dialog and the pack-opening overview share);
  - a token, or any card without a faction, has no Phe line;
  - one shared `FactionLine` component renders it (nothing when there is no faction); the labels come from `GET /api/factions`, falling back to the id.
- The rules line (`rulesLines`) renders the faction cost labels above.

### Agent

- The prompt explains:
  - the `faction` field;
  - the 4 factions;
  - that a card without one belongs to no faction;
  - that `presence` / `sacrifice_match` may name a `faction`.
- The Goblin Queen and Goblin King lines follow the new texts.

### Docs

Update `CLAUDE.md`, `docs/HowToPlay.md` + `HowToPlayDialog` (edit both), `docs/TECHNICAL_OVERVIEW.md`, and close `CRD-005` in `TODO.md`.

## Approaches considered

1. **A single `faction` field plus a `faction` key in `Presence` (chosen).** It reuses the one matching type, so every name-match site gains the faction at once.
2. **Tags (a list per card).** Rejected: the owner fixed one faction per card.
3. **A separate `FactionMatch` type beside `Presence`.** Rejected: it would add a second matcher, and four call sites would branch on it.

## Left to the builder

- The exact colours.
- The order of the filter controls.
