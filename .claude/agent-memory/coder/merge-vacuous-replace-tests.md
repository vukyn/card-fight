---
name: merge-vacuous-replace-tests
description: After merging main into a branch that edited shared test fixtures, upstream tests built with strings.Replace on those fixtures can silently stop mutating; also origin/main can move mid-merge
metadata:
  type: feedback
---

When integrating origin/main into a long branch, re-check two things before reporting done:

1. Upstream tests that build cases with `strings.Replace(fixture(), "<literal>", ...)` against a
   fixture the branch changed (card-fight: the branch added `text_en` to `trapCard`). If the
   literal no longer matches, Replace is a no-op and the case tests the unmodified fixture —
   `TestOppEffectTrapOnly` "two" only showed up because it expected an error.
2. `git log HEAD..origin/main` right before committing: parallel sessions merged two PRs into
   card-fight main while the first merge was being resolved (2026-11-30), so a second merge was needed.

**Why:** both failures are silent — a passing test or a "merged" branch that is already stale.
**How to apply:** after resolving, grep upstream's new tests for Replace/literal fixture edits on
files the branch touched; re-fetch and compare origin/main before the final commit.
