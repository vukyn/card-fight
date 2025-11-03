## Card Fight — Technical Overview

This document orients new contributors and can be embedded in an LLM context to describe the project’s behavior and structure.

### High-level Summary

-   Two-player turn-based card game in Go with a terminal UI.
-   Each turn: start-of-turn draw (deck-out loss if draw fails), actions (summon, stance, inspect), optional battle phase (skip on turn 1), finish turn.
-   Win by reducing opponent HP to 0 or via deck-out.

### Key Rules (engine behavior)

-   Turn count starts at 1 after coin toss; `game.IsFirstTurn()` checks `turnCount == 1`.
-   Start-of-turn:
    -   Current player `ResetTurnFlags()`; game `UnlockBattlePhase()`.
    -   Draw 1; if deck is empty when drawing, immediate loss (deck-out).
-   Summon:
    -   1 per turn; field max 3; choose stance (Attack/Defense).
    -   Summoned card gets `SummonedThisTurn=true` and cannot change stance that turn.
-   Stance change:
    -   1 per card per turn; blocked if `SummonedThisTurn`.
-   Battle Phase:
    -   Cannot battle on the first turn of the game.
    -   Attacker must be in Attack stance and not yet attacked.
    -   Target any opponent field card; else direct attack if none exist.
    -   Damage = `ResolveBattle(attacker, defender, defenderStance)`.
    -   If both cards are in Attack stance and have equal ATK, both are destroyed (moved to respective discards) and no HP changes.
        -   If damage > 0: opponent HP -= damage; defender is defeated → moved to opponent discard.
        -   If damage < 0: current player HP -= -damage.
        -   If damage = 0: no HP change.
    -   Each card can attack once per turn.
    -   Option 8 locks further battles for the turn.

### Codebase Layout

-   `internal/core/card/constants/card.go`: Card caps and `Stance` enum with `StanceNames` map.
-   `internal/core/card/models/card.go`: `Card { Name, ATK, DEF }`.
-   `internal/core/deck/models/deck.go`: `Deck` with `AddCard`, `DrawCard`, `Shuffle`, `Count`.
-   `internal/core/player/constants/player.go`: `MAX_HP`, `MAX_PLAYER_HAND_SIZE`, `FIRST_HAND_SIZE`, `MAX_FIELD_SIZE`.
-   `internal/core/player/models/player.go`:
    -   `Player` state: `hp`, `deck`, `hand`, `discard`, `field []FieldUnit`, flags.
    -   `FieldUnit { Card, Stance, HasAttacked, StanceChanged, SummonedThisTurn }`.
    -   APIs: `DrawCard`, `DrawFirstHand`, `AddCardToFieldWithStance`, `RemoveCardFromFieldAt`, `RemoveCardFromHandAt`, `CanSummon`, `ResetTurnFlags`, `MarkSummoned`, `ReduceHP`.
-   `internal/game/constants/game.go`: `MAX_PLAYERS`, `DEFAULT_HP`.
-   `internal/game/models/game.go`:
    -   `GameState`: players, indices, `turnCount`, logs, `battleLocked`, `gameOver`, `winnerReason`.
    -   Helpers: `GetCurrentPlayer*`, `AdvanceNextPlayer`, `IncreaseTurnCount`, `SetTurnCount`, `IsFirstTurn`, `Lock/UnlockBattlePhase`, `IsBattleLocked`, `DeclareWinner`.
    -   `PrintGameState(withDetails)` shows players, HP, deck count, hands, field with stance/flags.
-   `internal/game/game.go` (UI + flow): menu loop, colored options, turn upkeep, actions, battle resolution, and win checks.
-   `internal/game/helper.go`: console helpers for input, clear screen.
-   `internal/data/card.go`: default card pool.
-   `main.go`: entry point.

### Control Flow Summary

1. `NewGame(debug)` → add two players with default decks.
2. `RunGame(game)` → main menu → start game.
3. Name input → `DrawFirstHand` each → coin toss → `turnCount=1`.
4. Turn loop per current player:
    - Upkeep (reset flags, unlock battle, draw with deck-out check).
    - Show colored menu (availability computed from state/flags).
    - Execute actions; log events.
    - Battle: attacker selection, target or direct, apply damage, discard defeated, mark attacker.
    - End battle phase to prevent further battles.
    - Finish turn → `AdvanceNextPlayer()` and `IncreaseTurnCount()` via `AdvanceTurn`.
5. Game ends when `DeclareWinner` is called.

### Menu Options (UI)

-   1 View hand
-   2 Get current deck count
-   3 Inspect hand card
-   4 Inspect field card
-   5 Summon from hand (1/turn; field <= 3; choose stance)
-   6 Change stance (once per card; not if `SummonedThisTurn`)
-   7 Battle Phase (skip if first turn; attacker must be ATK; once per card)
-   8 End Battle Phase (locks further battles this turn)
-   9 Finish turn
-   [Debug] 10 Print game state, 11 Print game log
-   12 Inspect opponent field (list with indices, then select to view details)
-   13 Inspect opponent deck count (number only)
-   14 Inspect your discard pile (list with indices, then select to view details)
-   15 Inspect opponent discard pile (list with indices, then select to view details)

### Damage and ResolveBattle

-   `ResolveBattle(attacker, defender, stance)` returns signed int32:
    -   defender stat used: `DEF` if stance is Defense, else `ATK`.
    -   positive → defender overpowered; negative → attacker overpowered.

### Extending the Game

-   Add new cards: update `internal/data/card.go` pool (ATK/DEF caps enforced at init).
-   New actions/phases: add flags to `FieldUnit` or `GameState` and extend the menu switch.
-   Alternate victory conditions: extend `DeclareWinner` usage; add post-action checks.

### Known Constraints

-   Two players only (`MAX_PLAYERS=2`).
-   Terminal UI relies on ANSI colors (works in Git Bash/compatible terminals).
-   Simple damage/defeat rule based solely on ATK/DEF deltas.

### Build/Run

-   `go run ./...`
-   Start the game, follow prompts in terminal.
