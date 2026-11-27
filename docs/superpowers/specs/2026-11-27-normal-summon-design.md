# Normal summon: in-text keyword and a marked summon event (EFX-043)

Status: approved by the owner 2026-11-27 ("duyệt").

## Intent

Card text has "Triệu hồi ĐB" (`special_summon`, `EFX-009`) but no named counterpart. Planned cards
need one: Baby Goblin ("Khi được Triệu hồi thường") and Bẫy goblin ("Khi đối thủ Triệu hồi thường")
(`EFX-033`). The engine must also tell a normal summon from an effect's, for the later on-summon
trigger (`EFX-039`) and summon window (`RUL-012`). **No card ships in this change.**

## Goals

1. **Engine marker.** `Event.Normal bool` (JSON `normal`, omitted when false). Only the `summon:*`
   action's `summon` event (`internal/engine/actions.go`) sets it. Every path through
   `placeEffectUnit` (Triệu hồi ĐB, `summon_card` from hand / deck / grave, `summon_self`,
   `summon_token`) never sets it. Public in both seats' views (a summon is public).
   `Event.Detail` stays the stance; it cannot carry the marker.
2. **Keyword** in `internal/cards/keywords.go`, right after `special_summon`: id `normal_summon`,
   label `Triệu hồi thường`, colour `keyword.normal_summon`, `Live: true`, `InText: true`, explain:
   "Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện).
   Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường."
3. **Colour token** `keyword.normal_summon`: steel blue, `text` `#334e68`, `textOnDark` `#9fb3c8`.
4. `EffectText` colours it in bodies with no new code (it reads `in_text` keywords); the rules
   guide's "Từ khoá" tab and the agent prompt get it from the keyword list.
5. Docs: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both) state the term beside Triệu hồi ĐB;
   `CLAUDE.md` (keywords paragraph, in-text terms, the event field); `TODO.md` closes `EFX-043`.
6. UI types: `GameEvent.normal?: boolean` in `ui/src/types/game.ts`; the keyword fixture gains the
   entry.

## Non-goals

- The on-summon trigger (`EFX-039`) and the summon window (`RUL-012`).
- Any change to the log line or animations.

## Approaches

- **Chosen:** a dedicated boolean on the event, set by the one normal path. Explicit, and absent
  everywhere else by default.
- `Detail = "normal"` (the TODO's first idea): rejected, `Detail` already holds the stance and the
  log reads it.
- Infer "normal" from an empty `From`: rejected, a token and an effect's hand take also have an
  empty `From`.

## Left to the builder

- Test names and where they live; keyword order tests and the in-text test in
  `internal/server/keywords_test.go` (now two in-text terms) need updating.
