---
name: worktree-ui-node-modules
description: card-fight worktrees have no ui/node_modules and npm registry fails (self-signed cert); clone the main checkout's node_modules with cp -Rc, a symlink breaks the storybook vitest project
metadata:
  type: feedback
---

A fresh card-fight worktree has no `ui/node_modules`, and `npx`/`npm ci` fail with
`SELF_SIGNED_CERT_IN_CHAIN` on this machine. When the lockfiles match (`cmp` both
`ui/package-lock.json`), copy the main checkout's tree as an APFS clone:
`cp -Rc ../card-fight/ui/node_modules ui/node_modules` (fast, no extra space).

A symlink instead is enough for `tsc -b`, `vitest --project unit` and `build-storybook`, but the
storybook vitest project then fails every suite with "Failed to import test file
.../node_modules/@storybook/addon-vitest/..." (Vite will not serve files outside the root).

Note `npx vitest run` with no `--project` also runs the storybook project; the unit gate is
`npm test` (`--project unit`). Delete the clone and `ui/storybook-static` before handing back.

**Why:** cost 2026-12-10 (CRD-040) a wasted run and a false "46 suites failed" before the cause showed.
**How to apply:** any UI gate in a card-fight worktree; check `ls ui/node_modules` first.
