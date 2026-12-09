# Barren Waste: an attack lock read from the board (EFX-083, CRD-028)

Owner-approved 2026-12-09 (six decisions, all final; approach A).

## Why

`EFX-083`: the only side attack lock is Forest Labyrinth's (`RUL-015`, `lock_opponent_attacks`), a fixed lock on the
opponent while a continuous spell stands. Barren Waste / Đồng Hoang, the last designed card of `CRD-028` § "3. Khoá"
(`docs/factions/shared.md`), needs a lock that depends on the board: "Quái của bên có nhiều quái hơn không được tấn
công. Cuối lượt: nếu hai bên có số quái bằng nhau, phá lá này." The owner's engine design rule holds: the same rule
with another number is card data, so this is an environment key the engine reads, not a script.

## Goals

### Card data and loader

- New key on an environment: **`environment: {lock: larger_side}`**.
  - `internal/cards`: `envYAML.Lock *string` (`yaml:"lock"`).
  - `internal/engine`: `EnvStats.Lock string` (`json:"lock,omitempty"`), constant `EnvLockLargerSide = "larger_side"`.
  - The only accepted value is `larger_side`; any other value (an empty string included) is a load error naming
    `environment.lock`.
  - An environment with `lock` and **neither aura (`atk` / `def`) nor `effects`** loads. `lock` counts as what the block
    grants, like `atk` / `def` do today. A block holding only `faction`, `stance`, `own_only`, `sacrifice_weight` or
    `heal_bonus` without `atk` / `def` is still an error (unchanged). `lock` may sit beside an aura (no shipped card does).
  - `lock` on a non-environment is already refused (`environment` on a non-environment spell).

### Engine

- **The lock.** `attacksLocked(p)` (`internal/engine/field_spells.go`) is true when, as today, the other side has a
  resolved continuous spell with `LockOpponentAttacks`, **or** when either player's environment zone holds a card with
  `Environment.Lock == EnvLockLargerSide` and `p` has **strictly more** monsters on the field than the opponent.
  - **Symmetric:** it binds the environment's owner too (decision 3).
  - **Count** (decision 2): every unit in `g.fields[p]`, tokens included, face-down or not, whatever its stance; a new
    helper `unitCount(p PlayerID) int` beside `fieldEmpty`.
  - **Read live**, never stored: `attackActions` already calls `attacksLocked` each time `legal` is listed, so a
    monster leaving or arriving mid-Battle flips the lock for the next declaration at once. An attack already declared
    is not undone.
  - Two Barren Wastes (one in each zone) lock exactly as one.
  - The view's `attacks_locked` (`view.go`) follows with no code change; its comment names both sources.
- **The self-destroy at turn end** (decision 1): at every turn end, both players' turns, the turn it was played
  included, if `unitCount(0) == unitCount(1)` (0-0 counts as equal), every environment with the lock is destroyed:
  the current player's first, then the opponent's.
  - **Destroy = the normal path**: `destroySpellZoneDetail(owner, -1, "even")`, so a `destroy` event (zone `env`,
    detail `"even"`) and the card to its owner's graveyard, exactly as any environment destroy. No environment has a
    Bị phá / Rời sân trigger, so nothing else fires (Xuống mộ marks and graveyard counters see the card arrive as usual).
  - **Not a link:** it is a rule check like the continuous upkeep, not a Cuối lượt effect, so it opens no chain window
    and `opp_effect` traps cannot answer it; there is no effect event before the destroy.
  - Game over stops it.
- **Where in the End phase (my call, decision 4).** A new step in the `PhaseEnd` sequence of `enterPhase`
  (`internal/engine/phase.go`), **after the continuous upkeep and its checkpoint, before `waterRecede`**:

  ```
  self-destructs → turnEnd (monster + zone turn_end links) → checkpoint → continuousUpkeep → checkpoint
  → envLockCheck (new) → waterRecede → endPhase (discard, pass)
  ```

  Reason: every Cuối lượt link (monster and continuous-spell `turn_end`) has resolved by then, together with any
  decision it opened (`then` keeps the remaining steps pending until the checkpoint clears), so the counts are the
  board the turn really ends on; the upkeep cannot change a monster count, and nothing after the check (water, the
  hand discard) touches the field. Like the upkeep it runs once, on entering End, not on `resumeEnd`. Queued offers/placements and the third-summon window open in settle after the check, and a unit placed then does not re-trigger it (`resumeEnd` re-runs only `endPhase`); no shipped card reaches this.

### Card

| card | id | no | kind · rarity | data |
| --- | --- | --- | --- | --- |
| Barren Waste / Đồng Hoang | `barren_waste` | MYT 118 | environment · rare · faction-less | `environment: {lock: larger_side}`, no `effects`, no script |

- `text`: "Quái của bên có nhiều quái hơn không được tấn công. Cuối lượt: nếu hai bên có số quái bằng nhau, phá lá
  này." (the approved text minus "Không aura.", which is a design note: an environment card shows no aura line).
- `text_en`: "Monsters of the side with more monsters cannot attack. At the end of each turn, if both sides have the
  same number of monsters, destroy this card."
- MYT 118 is the last number (MYT max today is 117, Bottomless Well), faction-less cards are last, so nothing
  renumbers. Printings normal + foil, both `image: barren_waste.webp` (the owner's image is already in
  `data/cards/images/`, drawn 2026-12-09). Not added to any shipped deck.
- Art record `data/cards/art/barren_waste.md`, status "đã vẽ", in the commit that adds the image.

### UI

- `ui/src/types/game.ts`: `environment.lock?: "larger_side"`.
- `sideLockName` (`ui/src/utils/spell.ts`) names the locking card: the continuous spell first (unchanged), else the
  environment with `lock` in either side's env zone; the fallback name stays.
- `describeEvent`: a `destroy` with detail `"even"` reads "<lá> bị phá: số quái hai bên bằng nhau".
- The environment's text is drawn as its rules (no `effects`, so `envBonusLine` stays undefined); no new chip.

### Docs and records

- `docs/HowToPlay.md` + `HowToPlayDialog` (a rule change edits both): one Barren Waste line beside Forest Labyrinth.
- `internal/agent/claude.md.tmpl`: one Barren Waste line beside Forest Labyrinth (when `attacks_locked` comes from it,
  how to lift it: match the count or drop below it); a `workdir_test.go` assertion.
- `docs/mechanics.md` (environment data `lock`, side lock, the End-phase order), `docs/card-design.md` register row
  planned → shipped, `docs/factions/shared.md` (row ✓ shipped (MYT 118), the stale "2 cards left" line fixed),
  `docs/decisions.md` records `EFX-083` and `CRD-028`, `TODO.md` closes both, `make faction-docs`, the agent-text
  golden regenerated (owner approved 2026-12-09). `data/cards/GLOSSARY.md`: no new keyword or counter, unchanged.
- `CRD-028` closes with Barren Waste: the "protect / bait the answer" role (and any other role in its table with no
  card) is **not pursued** (owner's choice, 2026-12-09); the record says so.

## Non-goals

- No Lua hook, no `turn_end` for environments, no Lua API bump.
- No other lock kinds (`smaller_side`, opponent-only); the loader refuses them until a card needs one.
- Barren Waste in a shipped deck or a pack weight change.

## Constraints

- Hidden information: the count is public (face-down monsters are counted, never named), so the lock reveals nothing.
- Deterministic: no random draw.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b &&
  npx eslint .` (2 known errors CardArt.tsx, ShopPage.tsx; 1 known warning GameLog.tsx), `npx vitest run --project
  unit`, `make build`, the TODO audit at 0 errors.

## Approaches

- **A, card data (chosen):** one environment key, two engine reads (lock, turn-end check). Small, no API surface.
- B, a Lua `turn_end` hook for environments plus a scripted lock: rejected, a new trigger and an API bump for a rule
  that is data.
- C, a continuous spell: rejected, the card is an environment by design (it takes its owner's environment zone,
  costs no Phép/Bẫy slot and has no turn count).

## Left to the builder

- The step's function name (`envLockCheck` suggested) and file (`field_spells.go` beside `attacksLocked`).
- The exact load-error wording.
