# Lua instruction budget (EFX-037) and splitting EFX-036

Date: 2026-11-26. Owner decisions taken in chat on 2026-11-26.

## EFX-037: bound a script by VM instructions, not wall time

**Problem.** Every script call runs under a 50 ms wall-clock deadline (`callTimeout`,
`internal/effects/effects.go` `start`). On a heavily loaded machine an ordinary hook misses
that deadline:
- the effect is dropped, both in tests and in a real match;
- tests then fail at random with "context deadline exceeded".

**Finding.** gopher-lua's `mainLoopWithContext` calls `L.ctx.Done()` once before every VM
instruction. It does this in a `select` with a `default` branch.

**Design (owner approved):**
- A small `context.Context` implementation, the instruction budget.
  - It counts calls to `Done()`.
  - It returns an open channel until the count exceeds `instructionBudget`.
  - After that it returns a closed channel, and `Err()` reports the budget as spent.
  - The error text names the budget, e.g. `effects: instruction budget exceeded`.
  - It wraps a parent context that carries a wall-clock backstop.
- `instructionBudget = 1_000_000`, per call and for the top-level run at load.
  - The shipped scripts use a few thousand instructions at most.
  - The budget is deterministic: the same script stops at the same instruction on any machine.
- Wall-clock backstop: `callTimeout` goes from 50 ms to **1 s**. It stays a safety net only.
  Neither bound cuts one long builtin call (`string.rep`, pattern functions, `table.sort`). That
  is unchanged and is already in the threat model.
- Script errors are handled as today: a hit budget is a script error and the effect stops,
  logged with the card id. Load still fails the same way.
- The budget's `Done()` is called from the single goroutine running that `LState`.
  - The counter needs no lock. Use an atomic anyway if the race detector or a parent
    context's goroutine touches it.
  - If something else calls `Done()` (e.g. `context.AfterFunc`, gopher-lua internals), the
    count only gets stricter, never looser. Document this.
- Tests:
  - `TestInfiniteLoopCutByDeadline`: an infinite loop stops by the budget (error mentions the
    budget), well under the backstop.
  - The same loop stops at the same point each run, for example by counting side effects
    before the stop, or by a loop that runs exactly the budget.
  - A script just under the budget completes.
  - The load-time top-level run is also bounded.

## EFX-036: split into three codes

Owner decision: split the umbrella first and build each part only when taken on. In
`TODO.md`, `EFX-036` closes as split, like `EFX-002` was, and three open items replace it:
- `EFX-038`: targeting a picked or opposing card. Nothing needs it yet.
- `EFX-039`: summon and phase-start triggers. Nothing needs them yet.
- `EFX-040`: decision timeout. The owner decided its shape:
  - after **45 s** an open decision auto-answers **`Bỏ qua`** (`skip`);
  - it applies to the **human** seat only, since the agent has its own per-turn timeout.
  - Open question, recorded in the entry: a decision with no `Bỏ qua` option (Dark Elf's
    slot step, stance steps). Pick the first option, or never time out?

`docs/decisions.md` records the split under `EFX-036`, and `EFX-037` under its own code.

## Docs

- `CLAUDE.md`: the sandbox **Deadline** bullet changes to "1,000,000 VM instructions per
  call (deterministic), plus a 1 s wall-clock backstop".
- `docs/TECHNICAL_OVERVIEW.md` where it says 50 ms.
- `README.md` only if it states the deadline.
