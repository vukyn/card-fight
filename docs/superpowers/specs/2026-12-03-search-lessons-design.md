# search_lessons and the game log (AGT-020)

## Intent

Since `AGT-019` the prompt holds only `general` + `as-<deck>` + `vs-<faction>`; what the agent learned with another deck
or against another faction is out of reach, and nothing records which games were played.

## Approaches

1. **One read-only MCP tool over the lesson files plus a one-line-per-game file (chosen).**
2. Put every file in the prompt: the prompt grows with decks and factions again; refused by `AGT-019`.
3. A per-scope tool (`read_lessons(scope)`) only: no keyword lookup across files.

## Design (owner 2026-12-03: game summaries now; the tool in play and in the review)

- **`search_lessons(query)`** (MCP, read-only, any time): empty query lists the files of `agent/lessons/` with word
  counts (`games` included); a query equal to a file stem returns that file; otherwise the lines containing the query
  (case-insensitive) across files, in the order `general`, `as-*`, `vs-*`, `games`, each prefixed with its stem. At most
  40 lines or 8 KiB, with a note when cut. It returns lesson text only, never a log.
- **`agent/lessons/games.md`**: at game over the launcher appends one line per match (idempotent by match id):
  `<match-id>: as <agent deck> vs <human deck> (<faction label>) - won|lost, turn N, <reason>`. `match.LessonScopes` gains
  `VsDeck` (the human deck key). `submit_lessons` cannot write it; it is not in the prompt.
- **Prompt**: one line telling the agent to call `search_lessons` for an unfamiliar card, faction or deck.
- ⚠️ `games.md` is tracked and changes after each game, like the lesson files.
