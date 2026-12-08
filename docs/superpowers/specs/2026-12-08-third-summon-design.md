# Third summon window: Omen Comet and Falling Stars (EFX-078, EFX-079)

Owner decisions 2026-12-08 ("làm efx79", answers 1-6 to the proposal). Lua API v68.

## Why

`CRD-028` designed two answers to a turn that floods the board: Omen Comet / Sao Chổi Điềm Dữ (Nibiru role, a hand
trap) and Falling Stars / Mưa Sao Băng (a trap). Both wait on two engine items:

- `EFX-078`: nothing counts the turn player's summons, and nothing opens a window when the count reaches 3. The
  RUL-030 hand-trap window opens only after a chain link, and a plain summon is not a link.
- `EFX-079`: nothing sacrifices every monster on both fields. `destroy_all_monsters` destroys (Bị phá fires).

`EFX-079` has no card without `EFX-078`, so the owner chose to build both and ship both cards (answer 1: "gộp").

## Goals

1. **Summon count** (answer 2). `Game.summons[p]` counts every unit the turn player `p` lands this turn:
   - a Triệu hồi thường;
   - every Special Summon `noteSpecialSummon` already sees (tokens, `summon_card`, `summon_self`, placements, a summon
     trap's landing, `summon_opp`, `summon_free`); each unit counts 1, so Snow White's four Dwarf tokens count 4.
   - Only the turn player's summons count (`p == g.current`); the non-turn player's summons (Omen Comet's own) do not.
   - Reset in the Draw phase with `specialSummons` and `handTrapUsed`.
   - The **first** time the count reaches 3 or more in a turn, the third-summon window is due. Once per turn: a batch
     crossing 3 (2 → 5) makes it due once; later summons that turn never make it due again.
2. **Third-summon window** (answer 3). Window name `third_summon`. When due, it opens for the **non-turn player** at
   the first checkpoint where the chain is empty, no decision is open, no trigger is queued and the game is not over:
   - after the summon's own `opp_summon` window and its Khi được Triệu hồi thường / Xuống mộ triggers have settled;
   - a 3rd summon inside a chain or an effect (a token batch) waits until that chain has resolved;
   - a 3rd summon during an attack step opens at the next checkpoint like any other; the window is routed by its own
     `Window` value, never by the attack-trap path.
   - **Opens on public facts only**, the RUL-030 rule: the answerer has a firable `opp_third_summon` trap, or has a
     non-empty hand and an unused hand-trap mark. Opening it never tells the turn player what the hand holds.
   - Options: `trap:<zone>` for each firable face-down `opp_third_summon` trap (set in an earlier turn, script loaded,
     gate open), `hand:<idx>` for each hand monster with `from_hand` whose gate opens on this window (one per card id,
     lowest index, as RUL-030), then `skip`. Private like the chain window: the turn player sees `options: []`; the
     answer is published as `trap` / `hand`, never the hand index.
   - **Skip-only windows are auto-skipped by the server for both seats** (`autoSkipLocked`), as RUL-030.
   - Answering a hand card spends the once-per-turn hand-trap mark (the same mark as RUL-030) and sends the card to the
     graveyard first (its Xuống mộ is raised), then the card's effect becomes the first link of a new chain, which the
     turn player may answer through the ordinary chain window. Answering a trap reveals it and starts a chain the same
     way. One answer per window; the window then closes.
   - After the chain resolves, the turn player goes on with their turn (Main phase actions, attacks, End).
3. **Trap trigger `opp_third_summon`** (keyword "Khi đối thủ Triệu hồi lá thứ 3", EN "On Opponent's Third Summon"):
   a set trap answering the third-summon window. Registered beside `opp_summon` / `ally_battle_destroyed`: engine and
   cards trigger constants, the trap allow-list, the trigger-to-hook map and gate, the keyword catalogue, the UI
   keyword fixture and colour, HowToPlay chips, GLOSSARY, the agent prompt.
4. **`ctx.event` in the window** (hook `can_trigger` and the effect hook of both kinds): `{kind = "third_summon",
   count = <the turn player's summon count>}`. A chain-window `from_hand` event gains `kind = "chain"` so a script
   can tell the two apart; nothing else in it changes.
5. **Result keys** (engine-applied, the hooks stay read-only as every trap's; precedent `EFX-070`). Valid only in a
   third-summon link; anywhere else they are a script error for that effect:
   - `sacrifice_board = true` (`EFX-079`, answer 4): every unit on both fields leaves through `sacrificeUnit` /
     `sacrificeToGraveyard`: Xuống mộ is raised, no Bị phá, Bất tử does not save, tokens vanish, created cards vanish,
     attached equips go to their owners' graveyards (no `equip_destroyed`), a foreign unit goes to its owner's
     graveyard. Owner's field first, then the opponent's, slot order, each target re-checked before it leaves; stop on
     game over. Face-down Phép/Bẫy and environments stay.
   - `summon_self = true` (hand link only): the card is Special Summoned from its owner's graveyard to its owner's
     field, attack stance, first free slot; nothing happens if it is no longer in the graveyard or the field is full.
   - `opp_token = "<token id>"` (hand link only): one token of that id lands on the opponent's field, attack stance,
     first free slot (skipped when full). It is a Special Summon by the card's owner (`noteSpecialSummon(owner)`), so it
     fires the turn player's `opp_special_summon` reactions like any token the owner gives away; it does not add to the
     turn player's summon count.
   - `destroy_summoned = true` (trap link only, answer 5): destroy every unit the turn player controls whose
     `summoned_turn` is the current turn, through the effect-destroy path (Bị phá fires; wards and immunity apply; Bất tử does not save, as for every destroying effect).
     A unit summoned this turn that changed control or left the field is not hit; a `summon_opp` unit the turn player
     landed on the answerer's own field is not hit (the turn player does not control it).
   - Order inside one result: `sacrifice_board`, then `summon_self`, then `opp_token`.
6. **Cards** (answer 6, art by the owner, prompts given 2026-12-08):
   - Omen Comet / Sao Chổi Điềm Dữ: MYT 111, faction-less, epic, monster 6/2, `special_only: true`, effect trigger
     `from_hand`. Text VI: "Trong lượt đối thủ, khi đối thủ Triệu hồi lá thứ 3 trong lượt (tính cả Triệu hồi ĐB và
     token): hiến tế mọi quái trên sân cả hai bên, rồi Triệu hồi ĐB lá này lên sân bạn; đối thủ nhận 1
     {card:star_shard_token}." EN: "During your opponent's turn, when they summon their third monster of the turn
     (Special Summons and tokens included): sacrifice every monster on both fields, then Special Summon this card to
     your field; your opponent gets 1 {card:star_shard_token}." Gate: `ctx.event.kind == "third_summon"`. Result:
     `{sacrifice_board = true, summon_self = true, opp_token = "star_shard_token"}`.
   - Falling Stars / Mưa Sao Băng: MYT 112, faction-less, rare, trap, trigger `opp_third_summon`. Text VI: "Phá mọi
     quái đối thủ đã Triệu hồi trong lượt này." EN: "Destroy every monster your opponent summoned this turn." Result:
     `{destroy_summoned = true}`.
   - Token Star Shard / Mảnh Sao (`star_shard_token`) 6/2 in `myt.yaml` `tokens:`.
   - Normal + foil printings for both cards, normal + fullart for the token; art records in `data/cards/art/`.
   - If an image is missing at ship time, the card ships and the missing image only logs (as Bitter Fruit).

## Non-goals

- No window for the turn player's own summons or for the non-turn player's summons.
- No Lua acting call `ctx.sacrifice_all_monsters()`: the hooks that answer a window are read-only, so the board
  sacrifice is a result key. A future acting card can add the call then.
- No change to the RUL-030 chain window beyond `ctx.event.kind`.
- No change to the 45 s human decision timer: the third-summon window is timed like any decision (timeout = skip).

## Constraints

- Engine design rule: the window and its results are engine-owned; scripts only gate and return keys.
- Hidden information: the window opens on public facts; no hand index in any public event, the agent panel or MCP
  history (`publicAnswer`, `maskItem`).
- Everything goes through `Apply` / `LegalActions`; a seed + log replays a match.
- Card data rules: `name_vi`, `text_en`, `{card:<id>}`; card ids <= 27 chars.
- Lua API v68: `docs/lua-api.md` header and the `sandbox.go` changelog paragraph.
- Agent-text golden: regenerated only with the owner's approval (asked with this spec).

## Approaches

1. **Result keys on read-only hooks + a new engine window (chosen).** Same shape as RUL-030 and EFX-070; the
   sandbox gains no acting power in a trap hook.
2. A new acting hook for `from_hand` with `ctx.sacrifice_all_monsters()` / `summon_self` / long `summon_token`.
   Rejected: it widens what every hand trap may do mid-chain, and three calls must each learn a new hook.
3. Raise the 3rd summon as a queued link (like `opp_special_summon`). Rejected: a queued link cannot open a decision,
   so neither a hand card nor a set trap could answer it.

## Left to the builder

- Struct and file names (`third_summon.go` suggested), the due flag's exact place in `settle` / `stepCheckpoint`.
- Keyword colour token.
- The test seeds and fixtures.
