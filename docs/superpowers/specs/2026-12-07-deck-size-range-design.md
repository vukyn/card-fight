# A deck holds 20 to 30 cards (RUL-033)

Owner decisions 2026-12-07. Small change.

## Why

The owner wants thin decks: "deck mỏng thì dễ lấy chủ lực lên hơn, ko cần nhiều đánh thuê". A deck may hold 20 to
30 cards; each seat picks its own size ("2 bên thoải mái xài deck miễn số lá trong khoảng cho phép"). `cards.MaxCopies`
(3) and the limit list stay.

## Approaches

- **Chosen (owner): the engine checks the range too.** `Ruleset.DeckSize` becomes `DeckMin` (20) and `DeckMax` (30);
  `engine.New` refuses each seat's deck outside `[DeckMin, DeckMax]`; `cards.BuildDeck` reads the same two numbers.
- Refused: only `BuildDeck` checks the minimum, the engine only the maximum. Fewer test edits, but the engine would
  accept a 5-card deck from code.

## Built

- **Engine.** `Ruleset{DeckMin: 20, DeckMax: 30}` (json `deck_min`, `deck_max`), `DeckSize` removed. `engine.New`:
  `ErrBadDeck` "player %d deck has %d cards, want %d-%d". The two seats may differ.
- **Deck rule.** `cards.BuildDeck`: below 20 `Deck cần ít nhất 20 lá (đang có N)`, above 30 `Deck tối đa 30 lá (đang
  có N)`. Account decks (save and `Resolve`) and the YAML loader go through it unchanged.
- **UI** (owner: keep `N / 30`). `deckRules.ts`: `DECK_MIN = 20`, `DECK_MAX = 30` (replace `DECK_SIZE`); `deckProblem`
  gives the same two messages; `+` stops at 30 (`Deck đã đủ 30 lá`, unchanged). `DeckColumn` counter stays `N / 30`,
  bright when the size is legal (20-30). `DeckList` hint: "Deck 20-30 lá, …".
- **Tests.** Test fixtures that set `DeckSize = n` set `DeckMin` and `DeckMax` to n (mechanical).
- **Docs.** `docs/HowToPlay.md` + `HowToPlayDialog` (rule change: both), `README.md`, `CLAUDE.md` layout line,
  `docs/TECHNICAL_OVERVIEW.md` error example, `docs/decisions.md`, `TODO.md` close `RUL-033`.

## Not in this change

- Rebuilding the shipped decks thinner: `CRD-035` (they stay 30, still legal).
- A thin deck decks out sooner (about 16 own turns at 20 cards, `RUL-032` effect draws lose too): noted, not changed.
- The agent prompt prints no deck size; `my_decklist` already reports the agent's own deck as it is.
