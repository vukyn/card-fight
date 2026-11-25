# Bất tử and Thu hồi (EFX-012, EFX-014) — design

Status: approved approach A on 2026-11-26. Codes `EFX-012` (Phoenix Warrior) and `EFX-014` (Shadow Assassin) in `TODO.md`.

## Intent

The owner wants two cards to get their effects:

- **Phoenix Warrior** (7/6, legendary): Hiến tế 2, and once per turn it is not destroyed in battle.
- **Shadow Assassin** (5/2, common): after its attack has resolved it returns to its owner's hand.

Both are passive rules that never ask the player anything. They ship as two new keywords, **Bất tử** and **Thu hồi** (owner's names, 2026-11-26).

## Approaches

- **A. Engine-owned keywords in the card data (chosen).** `undying: N` and `recall: true` in the card YAML, ruled by the engine in `resolveAttack`, shown as keyword chips like Khiêu khích. No Lua change. The fixed text cannot vary per card. A different use count is data (`undying: 2`).
- **B. New Lua hooks** (`on_battle_destroy` returning a bool, `ctx.return_to_hand`). It is flexible, but it widens the sandbox API and triggers, which is an owner decision. Every card would also need a script for logic that never varies, and the engine's order would depend on scripts.

**Rule for later cards (owner, 2026-11-26):** a card that uses the same rule with a different number or scope stays data. A card with a variable extra, such as "when saved, draw 1", gets an optional Lua hook at the engine-owned moment (the pattern Tiêu diệt uses: the engine decides when, Lua does the extra). That hook is added only when such a card exists.

## Card data

- `undying: N`, an integer 1-9, cards only (never tokens). Omitted means 0, so no Bất tử.
- `recall: true`, cards only. Omitted or false means no Thu hồi.
- Phoenix Warrior gets `cost: { sacrifice: 2 }` (owner decision 2026-11-25) and `undying: 1`. Shadow Assassin gets `recall: true`.
- The engine `Card` gains `Undying int` (`json:"undying,omitempty"`) and `Recall bool` (`json:"recall,omitempty"`), carried into `GET /api/cards`, the views and MCP like `taunt`.
- Validation follows `taunt`: strict decode, a load error naming the file and card for an out-of-range `undying`.

## Bất tử (`undying`)

- **What it stops:** only destruction **in battle**, for the attacker or the defender, through either branch of the battle table. Self-destruct (`RUL-005`, `targeted` included), sacrifice, and every non-battle destroy are never stopped.
- **Uses:** `Unit.UndyingUsed int` (`json:"undying_used,omitempty"`) counts the saves made this turn. A save is possible while `UndyingUsed < Card.Undying`.
- **Reset:** the count resets for **both** players' units at every `turn_start`. This is the owner's "resets at the end of every turn", so the card can be saved once in the opponent's turn and once in its owner's.
- **What happens in place of the destroy:**
  - The unit stays in its slot.
  - The engine emits `protect` (player = owner, card, slot) and increments `UndyingUsed`.
  - No `destroy` event fires, and no Bị phá or Xuống mộ.
  - Battle damage to HP still applies exactly as the table says.
- **Effect on the attacker:**
  - When the defender was saved, the attacker's Tiêu diệt does **not** fire (the defender was not destroyed).
  - The attacker's `after_attack` self-destruct still runs, since the attack resolved.
- **Tie, both in attack stance with equal ATK:** each side is checked on its own. A saved Phoenix stays and the other unit is destroyed.
- **Implementation:** one helper, `battleDestroy(owner, idx) (saved bool)`, replaces the `g.destroy` calls inside the battle switch of `resolveAttack`. The `kill` call is guarded on the defender really having left the field.

## Thu hồi (`recall`)

**The rule:** once a battle or a direct attack has resolved, meaning the damage step ran, the recaller returns to its owner's hand if it is still in its slot (same `*Unit`) and the game is not over. Whether it won or lost the battle does not matter.

| Case | Returns? |
| --- | --- |
| Direct attack, the opponent takes damage | yes |
| It destroys its target and survives | yes |
| The target is in defense with higher DEF and survives; the owner takes the difference; the Assassin survives | yes |
| The target was saved by Bất tử, and the Assassin survives | yes |
| Tie, both destroyed | no (it is gone) |
| It loses and is destroyed | no |
| Its target self-destructs on `targeted` | **no**: no battle took place |

**Order inside `resolveAttack`:** battle → the defender's Bị phá / Xuống mộ → the attacker's Tiêu diệt → `after_attack` self-destruct → **Thu hồi**. A recaller that self-destructed is gone, so it does not return. It is never combined with `after_attack` on a shipped card. The `targeted` branch never calls Thu hồi; that is why the existing `afterAttack` path cannot be reused as-is.

**Returning:**
- The slot empties.
- The card goes to the end of the owner's hand.
- The engine emits `return` (player = owner, card, slot).
- It is not a destroy and not a sacrifice: no Bị phá, no Xuống mộ.
- `ATKBonus`, counters and `UndyingUsed` are lost with the unit.
- The card counts toward the hand limit (End-phase discard).
- It can come back only through a normal summon (or an effect).

**Public:** the `return` event names the card to both seats; it was on the field. After that the card is hidden like any hand card.

**Interactions:**
- `hand_empty` is checked after the action as today.
- An extra attack (`extra_attacks`) is lost, because the unit left the field.

## Keywords (`internal/cards/keywords.go`)

Two live keywords, each with a new theme colour token `keyword.undying` / `keyword.recall`. The two colours should differ from the existing keyword colours; the builder picks them.

- `undying`, label **Bất tử**: "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá."
- `recall`, label **Thu hồi**: "Sau khi quái này đánh xong (đã tính sát thương) mà vẫn còn trên field, nó trở về tay người sở hữu. Không tính là bị phá."

The builder may polish the wording. It must keep these facts.

## UI

- **Chips:** `RulesText` / `rulesLines` show the chips first, after Khiêu khích, in that order: **Bất tử (N)** and **Thu hồi**. The explain tooltip comes from `/api/keywords`. The same goes for `cardOf.ts`, `PackOpening` and the keyword fixtures, everywhere `taunt` is listed today.
- **Log:** `describeEvent` gains `protect` ("<lá> Bất tử: không bị phá") and `return` ("<lá> trở về tay").
- **Board effects:**
  - `protect` plays on the saved slot's shield: it flashes when a save is left, and breaks and fades out on the last save. The attack's own shake still plays. This was changed after the final review, because a second shake looked the same as a bounce.
  - `return` plays a flight from the slot to the owner's hand anchor. It reuses `Flight`, face up because the card is public.
- **Shield (owner, 2026-11-26):** a field unit with a save left (`card.undying > (undying_used ?? 0)`) shows a shield effect on its slot, on either seat. The shield goes once the last save is used, so a player reads "no shield" as "this one can be destroyed now". A save plays the hit shake and the shield fades out when the last save is spent. It is drawn from the view only and evaluates no rule. It comes back at the next turn start, when the view resets `undying_used`.
- **Field marker:** a unit whose `undying_used` has reached `undying` shows that it has no save left this turn. Use the card detail note, as with `activated`. Unused uses show nothing.

## Agent and docs

- The agent prompt reads the live keyword list, so it gets both keywords automatically.
- `claude.md.tmpl` and `agent/strategy.md` gain a line wherever `taunt` is explained.
- Update `docs/HowToPlay.md` together with `HowToPlayDialog.tsx`, plus `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md` (an invariant-style paragraph like Khiêu khích) and `TODO.md` (mark `EFX-012` and `EFX-014` done).

## Tests (what must be pinned)

**Engine, one test per row of the Thu hồi table, plus:**
- Phoenix saved as the attacker, as the defender, and in a tie.
- Damage still applied when saved.
- No Tiêu diệt when the defender was saved.
- A second battle destroy in the same turn really destroys it.
- The count resets on the next `turn_start`.
- Self-destruct and sacrifice are not stopped.

**Data and wiring:**
- Cards load `undying` and `recall`; a token with either is an error; out-of-range `undying` is an error.
- Shipped cards: only Phoenix has `undying`, only the Assassin has `recall`.
- Views carry `undying_used`. The MCP view leaks nothing new.

**UI:**
- Unit tests for `rulesLines`, `describeEvent` and `boardEffects`.
- A story for each chip and each animation.

## Non-goals

- Lua hooks for these keywords.
- A Bất tử that stops non-battle destruction.
- A choice to decline either effect.
