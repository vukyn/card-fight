# Measure, and if needed cut, the re-mask cost (`AGT-015`)

## Intent

After every play, `remaskLocked` (`AGT-013`) re-masks every reason and agent-panel item that
still holds `[lá ẩn]`. Each item goes through `maskCards`, which compiles one regexp per hidden
name, id and word (`wordPattern`) and, since `AGT-017`, folds every hidden and public
`name_vi`. A long match can hold a few hundred such items, and all of this runs under the match
lock inside `playLocked`. The cost has never been measured.

## Owner decision (2026-11-30)

Measure first. Optimise only if one play costs **more than 2 ms** of re-mask work with **300
masked panel items**. The measurement setup: a hand of 5, 3 face-down cards, and the
Vietnamese name table on.

- **At or under 2 ms:** record the numbers in `docs/decisions.md` under `AGT-017`'s neighbour
  `AGT-015` and close the item. No code change, except that the benchmark stays.
- **Over 2 ms:** build the mask once per re-mask pass and reuse it for every item, then measure
  again.

## Behaviour (only if optimising)

- A **masker** holds everything `maskCards` derives from (hidden, public, forced, names table):
  the compiled patterns, the folded names, and the public set-aside lists. It is built once per
  `remaskLocked` / `currentMaskLocked` call.
- An item whose forced card differs (a `set:` item, `AGT-014`) gets its own masker, cached by
  forced card id within that pass.
- **Output is byte-identical to today** for every input. Every existing mask, re-mask and
  `AGT-017` test must pass unchanged.
- `maskCards` stays as the one-shot entry point; it builds a masker and applies it.
- Nothing is cached across passes. The state changes after every play, so a cache keyed on it
  would buy little and risk serving a stale mask.

## Guards

- `BenchmarkRemask300` in `internal/match`: the scenario above, reporting ns per play.
- **If optimised:** an equivalence test. Run the new path and `maskCards` over a corpus of
  texts (every existing test input plus random mixes of hidden and public names, both
  languages) and require identical output.
