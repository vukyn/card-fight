# Agent lessons split by scope (AGT-019)

## Intent

`agent/lessons.md` is one file with one 1500-word cap for every deck and matchup. After 15 games it sits at 1490
words: every new game crowds out an old lesson. The owner wants lessons to keep scaling to 100 or 1000 games.

## Approaches

1. **Scope files picked by the server (chosen).** `general` + `as-<agent deck>` + `vs-<human deck's faction>`; the
   prompt grows with decks and factions, not games.
2. One file with a bigger cap: the prompt grows with games; refused.
3. A lookup tool (`search_lessons`) only: the agent must guess what to look up; kept for later as its own item.

## Design

- **Files** under `<agent dir>/lessons/`: `general.md` (rules, action syntax, habits), `as-<deck key>.md` (how to play
  the shipped deck the agent holds, e.g. `as-knight.md`), `vs-<faction id>.md` (how that faction plays and how to beat
  it). Keys match `^[a-z0-9_]{1,40}$`.
- **Scope of a match**: `match.LessonScopes{AsDeck, VsFaction}`, set by the server at match creation: `AsDeck` = the
  agent's deck key, `VsFaction` = the human deck's main faction (`match.MainFaction`: the faction most of its cards carry,
  ties by `engine.Factions` order, faction-less cards not counted; `mixed` when no card has one). A zero scope (tests)
  means only `general`.
- **Prompt**: the workdir builder merges `general` + `as-<AsDeck>` + `vs-<VsFaction>` under three headings.
- **`submit_lessons`** takes `general`, `as_deck`, `vs_faction` (each optional; empty = keep that file; all empty is an
  error). Caps per file (owner 2026-12-03): `general` 1200 words, `as_deck` / `vs_faction` 600 words; 16 KiB each; game
  over only; the `AGT-018` shrink guard applies per file once the old file holds a third of its cap. Every field is
  checked before any file is written. A field whose scope the match lacks is refused.
- **History**: the first write of a match per scope keeps the old text in
  `<agent dir>/lessons.history/<match-id>-<scope>.md` (gitignored, unchanged directory).
- **Review prompt**: shows the three current texts with their caps and asks for one call with all three fields.
- **Migration** (owner 2026-12-03): the 15-game `agent/lessons.md` is split by hand into the scope files and removed.
- **Boundary unchanged**: lessons stay model-written text fed back into a prompt; no file or log is exposed to the agent.

## Not now

`search_lessons(query)` (a later item, new code in `TODO.md`).
