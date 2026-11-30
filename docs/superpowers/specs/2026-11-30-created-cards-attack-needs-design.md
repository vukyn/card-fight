# Created cards and attack conditions (`EFX-065`, `EFX-072`)

Approved by the owner 2026-11-30.

## EFX-065: a card created into the hand

**Intent.** Lang Liêu (Lạc Hồng): "Khi được Triệu hồi thường: thêm 1 lá Bánh Chưng vào tay." No effect can put a card that
is not in a deck into a hand.

**Approaches.** The created card goes to the graveyard like any card (no new rule), or **vanishes like a token (chosen,
owner 2026-11-30)**: what an effect creates leaves nothing behind.

**Rules.**
- Lua `ctx.create_card(id)`: in every hook where `draw` is allowed; `id` a loaded non-token card of the pool (any other
  id or argument is a script error). Returns the hand index (owner's own view only matters to the script).
- Engine `EffectAPI.CreateInHand(c Card) (int, error)`: copies `c` with `Created = true`, inserts it at a random hand
  position (`insertInHand`, Wayfinding's rule), emits `create` {player, card, hand_idx}: the card is public, `hand_idx`
  reaches the owner only (`ViewEvents`). After game over it does nothing.
- **A created card never reaches the graveyard.** `toGraveyard` and `destroy` drop it (no Xuống mộ, no Bị phá), as a
  token; a Thu hồi to the deck drops it too. Views carry `created: true` on it.
- UI: a "Tạo ra" pill on a created hand card, the log line "<ai> tạo 1 lá <lá>", the card flies into the hand at its
  `hand_idx` like a search.
- **Lang Lieu** (`lang_lieu`, MYT 43, common 2/3, Phe Lạc Hồng): Khi được Triệu hồi thường, `create_card("square_rice_cake")`;
  text "thêm 1 lá {card:square_rice_cake} vào tay. Lá này biến mất khi rời tay."; art on `normal` + `foil`.

## EFX-072: an attack that needs a card on the field

**Approaches.** Card data with the Hiện diện matcher (**chosen**), or a Lua `can_attack` gate (a script and a trigger
per card).

**Rules.**
- Card YAML (monsters only): `attack_needs: {name | contains | faction}` (exactly one key, parsed like Hiện diện).
  `engine.Card.AttackNeeds *Presence`.
- While no other unit on the owner's field matches, `attackActions` lists no attack for that unit (monster, direct,
  Bay, extra). Stance changes and activations stay legal. Read live.
- Views carry `attack_asleep: true` (omitted when false) while the condition is unmet; the UI shows a "Đang ngủ"
  pill. Cards serve `attack_needs`; the detail chip reads "Chỉ tấn công khi có "X" trên sân của bạn" (name / tên có /
  Phe X, as Hiện diện).
- No card ships with it here: Sleeping Beauty ships with `CRD-017`; the engine is proven with a test card.

Lua API v46 (v45 went to EFX-062 first). Prompt, HowToPlay (md + dialog), docs.
