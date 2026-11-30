# Traps that act after they fire (`EFX-070`)

Date 2026-11-30. Lua API v47 (renumbered from v45 at rebase: EFX-062 took v45, EFX-065 v46). Owner answers 2026-11-30: approach A (new result keys, the hooks stay
read-only), scope b (the engine plus four cards, the Cổ Tích faction id with them), "hết lượt sau" =
through the end of the locked monster's owner's next turn, 72 Transformations follows its card text,
art supplied for the four new cards.

## Intent

A trap's `on_trigger` is read-only: it returns a result table and the engine applies it. Four fixed
cards need a trap to do more than change the attack: place a token, lock the attacker, summon a
monster and move the attack onto it, put a summoned monster to sleep. They are added as result keys,
the way `cancel`, `redirect`, `destroy`, `ward`, `attacker` and `draw` were, so the sandbox opens no
acting call in a trap hook.

Non-goals: an acting `after_trigger` hook (approach B, refused); the rest of `CRD-011` (Cổ Tích) and
`CRD-017`; changing `lock_attack` of a spell (still `turn + 1`).

## Result keys

### `attacked` traps (`engine.TrapResult`)

- **`token = "<token id>"`** (`TrapResult.Token`): after the result is applied, the trap's owner places
  that token through the engine placement steps (`WEB-023`: public slot step when several slots are
  free, then the stance step; no skip). It is queued like any placement and opens after the attack's
  own steps. No free slot when it opens: it drops silently. The id must be a declared token
  (`Runner.known`), else the whole result is invalid (logged, counts as `{}`). Allowed with every
  other key.
- **`lock_attacker = true`** (`TrapResult.LockAttacker`): if the attacker is still the same unit in its
  slot and the game is not over, it is locked out of attacking through the end of its owner's next
  turn: `AttackLockTurn = turn + 2` (the attack is declared in its owner's turn T; T+1 is the trap
  owner's turn, T+2 its owner's next one). Event `lock` as for Binding Roots. Applied after the
  cancel. Invalid (whole result `{}`) with `attacker` (Thu hồi) or `destroy`, where no unit is left to
  lock.
- **`summon = { id = "<card id>" }`** (`TrapResult.Summon`): the trap's owner Triệu hồi ĐB the first
  monster with that id from their hand or deck, then the attack moves onto it (as a one-slot
  redirect: a battle with the new unit even on a direct attack; Khiêu khích is ignored; the trap's
  `attacker_atk` still applies). Steps, all opened while the attack stays paused:
  1. **source**: a **private** step (as Elite Swordsman's) listing `hand` "Từ tay" / `deck` "Từ deck"
     for each zone that holds a copy. It always opens when a copy exists, even with one option, so
     opening it tells the attacker nothing about hand or deck (CLAUDE.md private-step rule; the
     `summon` event's `from` then reveals only where the card came from);
  2. the engine placement steps (slot when several are free, then stance);
  3. the card lands (`summon` event, `from: "deck"` with a `shuffle` for a deck take), the attack is
     retargeted to the new unit and resumes under the usual resume guard.
  Nothing to summon when the link resolves (no copy left, no free slot): the attack resumes as if
  the trap had no `summon`. Invalid (whole result `{}`) with `cancel`, a non-empty `redirect`,
  `attacker`, `destroy` or `ward`; the id must be a known non-token monster card.

### `opp_summon` traps (`engine.SummonTrapResult`)

- **`summoned = "sleep"`** (`engine.SummonTrapSleep`): if the summoned unit is still in its slot and
  the game is not over, it goes to Phòng thủ (`change_stance`, `detail` `effect`, no event when already
  in defense; `StanceChanged` not set) and is locked through the end of its owner's next turn
  (`AttackLockTurn = turn + 2`, event `lock`). Its Khi được Triệu hồi thường still runs.

A negated trap applies none of these.

## Sandbox (v47)

- The `on_trigger` result parser accepts the three new keys with the rules above; `summoned` accepts
  `"sleep"`.
- **`ctx.has_card("hand" | "deck", id)` answers in `can_trigger`** of a trap (owner's own zones;
  elsewhere unchanged: private choice hooks only). Precedent: `deck_cards` in `can_cast` (the window
  opening already says "a set card fits this"). Brick Wall's gate needs it.

## Cards

| card | data | script |
| --- | --- | --- |
| 72 Transformations (MYT 25, shipped) | text gains "Nếu đó là Tôn Ngộ Không, đặt thêm 1 token Khỉ Phân Thân." / "If it is Sun Wukong, also place 1 Monkey Clone token." | `{cancel = true}` plus `token = "monkey_clone_token"` when `ctx.event.target.id == "sun_wukong"` |
| Spider Web / Tơ Nhện (`spider_web`, MYT 44, common trap, Phe Tây Du) | "Khi bị tấn công: huỷ đòn, và quái tấn công bị trói đến hết lượt sau." | no gate (any attack, direct included); `{cancel = true, lock_attacker = true}` |
| Brick House Pig / Heo Nhà Gạch (`brick_house_pig`, MYT 45, common monster 1/6, Phe Cổ Tích) | `taunt: true`, no effect | none |
| Brick Wall / Bức Tường Gạch (`brick_wall`, MYT 46, rare trap, Phe Cổ Tích) | "Khi bị tấn công: Triệu hồi ĐB Heo Nhà Gạch từ tay hoặc deck, rồi chuyển đòn sang nó." | gate: a free slot (`#own_field() < max_field()`) and `has_card` hand or deck; `{summon = {id = "brick_house_pig"}}` |
| Cursed Spindle / Con Thoi Nguyền Rủa (`cursed_spindle`, MYT 47, epic trap, Phe Cổ Tích) | trigger `opp_summon`: "quái đó ngủ, chuyển sang thế Phòng thủ và bị trói đến hết lượt sau." | no gate; `{summoned = "sleep"}` |

English texts follow `data/cards/GLOSSARY.md`. Art (owner, 2026-11-30): `<id>.webp` on `normal` +
`foil`, the three traps also `fullart`; records in `data/cards/art/`. MYT numbers 44-47 (were 39-42; renumbered at
the rebase onto EFX-062 and EFX-065, which took 39-43).

**Phe Cổ Tích**: `engine.Factions` gains `fairy_tale` "Cổ Tích" / "Fairy Tale"; theme token
`faction.fairy_tale` (text and textOnDark); the UI fixture and `docs/factions/fairytale.md` (shipped
block, `make faction-docs`) follow. Nothing else of `CRD-011`.

## Agent, UI, docs

- Prompt (`claude.md.tmpl`): one line per new trap behaviour (token, lock of the attacker, summon and
  redirect, sleep), English.
- UI: no new component; existing log lines (`lock`, `change_stance`, `summon`, placement window). The
  `lock` line for a two-turn lock reads as today.
- `docs/HowToPlay.md` + `HowToPlayDialog`: a line under traps. `CLAUDE.md` API bullet v47,
  `docs/decisions.md` record, `TODO.md` closes `EFX-070`, `docs/card-design.md` register, faction docs
  "needs" columns.

## Calls left to the builder

Names of Go fields and helpers; where the source/placement steps hook into `pendingAttack` (the
redirect window is the model); the faction colours.

## Review focus

1. Brick Wall when the Pig is in both hand and deck: the private source step must not show the
   opponent either option.
2. Brick Wall when the field fills or the Pig leaves between the window and the resolve: the attack
   resumes unchanged, nothing moves.
3. Spider Web on an extra attack (Dark Knight): cancel spends it, the lock covers the next turn.
4. A negated Spider Web / Cursed Spindle / Brick Wall (Sealing Rune can't, it answers monsters only;
   a future `opp_effect` trap could): nothing applies.
5. 72 Transformations with a full field: the cancel still happens, the token drops.
