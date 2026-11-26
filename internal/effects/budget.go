package effects

import (
	"context"
	"errors"
	"sync/atomic"
)

// instructionBudget is how many VM instructions one script run may execute: the top-level
// run and the hook call share it. The shipped scripts use a few thousand at most. Unlike a
// wall-clock limit it is deterministic: the same script stops at the same instruction on
// any machine, however loaded.
const instructionBudget = 1_000_000

// errBudgetExceeded is the error a run reports once it spent its instruction budget.
var errBudgetExceeded = errors.New("effects: instruction budget exceeded")

// budgetContext is a context.Context that counts VM instructions. gopher-lua polls
// ctx.Done() once before every instruction, in a select with a default branch, so each
// Done() call stands for one instruction: Done returns an open channel until the count
// exceeds the budget, then a closed one, and Err reports errBudgetExceeded. Cancellation or
// a deadline of the parent context (the wall-clock backstop) shows through unchanged.
//
// Anything else that calls Done() also spends budget, so extra callers only make the limit
// stricter, never looser. The counter is atomic, so a stray reader on another goroutine is
// safe.
type budgetContext struct {
	context.Context // parent: carries the backstop deadline
	calls           atomic.Int64
	limit           int64
	open            chan struct{} // never closed, never sent on
	spent           chan struct{} // closed from the start
}

func newBudgetContext(parent context.Context, limit int64) *budgetContext {
	spent := make(chan struct{})
	close(spent)
	return &budgetContext{Context: parent, limit: limit, open: make(chan struct{}), spent: spent}
}

// Done counts one instruction. Once the budget is spent it returns a closed channel; while
// it is open, the parent's channel is returned only after the parent ended.
func (b *budgetContext) Done() <-chan struct{} {
	if b.calls.Add(1) > b.limit {
		return b.spent
	}
	// Open channel unless the parent already ended (backstop deadline or cancel).
	if b.Context.Err() != nil {
		return b.Context.Done()
	}
	return b.open
}

// Err reports why Done closed: the budget, else the parent's reason.
func (b *budgetContext) Err() error {
	if b.calls.Load() > b.limit {
		return errBudgetExceeded
	}
	return b.Context.Err()
}
