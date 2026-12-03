# Lessons scopes Implementation Plan

**Goal:** split the agent's lessons into `general`, `as-<deck>` and `vs-<faction>` files (AGT-019).
**Spec:** `docs/superpowers/specs/2026-12-03-lessons-scopes-design.md`

1. `internal/match`: `LessonScopes{AsDeck, VsFaction}`, `Files() (general, as, vs string)` (stems, "" when unset),
   `MainFaction([]engine.Card) string`, `Match.SetLessonScopes` / `LessonScopes`. Tests first.
2. `internal/agent`: `ScopedLessons{Dir}` with `Read(scope)` / `Write(matchID, scope, text)` (files in `Dir/lessons/`,
   history `Dir/lessons.history/<id>-<scope>.md`, key check). Replaces `FileLessons`. Tests first.
3. `internal/mcpserver`: `Lessons` interface takes a scope; `submit_lessons` takes the three fields with per-file caps
   and shrink guard, validate-all then write-all. Tests first.
4. `internal/agent`: workdir merges the three files under headings; review prompt shows the three with caps. Tests first.
5. `internal/server` sets the scopes at match creation; `cmd/arena` wires `ScopedLessons`.
6. Migration of `agent/lessons.md`; docs (CLAUDE.md invariant, TECHNICAL_OVERVIEW, README, TODO, decisions).
