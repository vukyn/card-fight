# search_lessons Implementation Plan

**Spec:** `docs/superpowers/specs/2026-12-03-search-lessons-design.md`

1. `internal/match`: `LessonScopes.VsDeck`; the server sets it from `human_deck`. Test first.
2. `internal/agent`: `ScopedLessons.Files()`, `Read("games")`, `Write` refuses `games`, `AppendGame(matchID, line)`
   (idempotent). Tests first.
3. `internal/mcpserver`: `Lessons` gains `Files()`; tool `search_lessons` (list / file / lines, 40 lines, 8 KiB). Tests first.
4. `internal/agent`: the launcher appends the game line at game over; prompt line. Tests first.
5. Docs: CLAUDE.md invariant, TECHNICAL_OVERVIEW, README, TODO, decisions.
