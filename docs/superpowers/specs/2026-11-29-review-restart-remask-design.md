# Re-runnable post-game review (AGT-005) and re-masking on reveal (AGT-013)

Approved by the owner 2026-11-29 ("duyệt"). Two independent fixes, one branch.

## AGT-013: a card name revealed later is unmasked in what the human already read

**Why.** The owner, 2026-11-29: "việc ẩn tên lá bài trên panel đang quá chặt kể cả lá dc public ra
sân nhưng xem thì vẫn ẩn". `AGT-010` masks each agent panel item once, when it is published, and each
`play` reason once, when it is stored. The agent writes "Gọi Dark Knight" (its text, or the `reason`
of its `tool_use`) **before** the `play` call applies, so the card is still in its hand and the line
reads "Gọi [lá ẩn]" forever, even a second later with Dark Knight on the field, and even after game
over.

**Goal.** What the human reads is masked against the **current** state, not the state when it was
written: once a name is public (or the game is over), every earlier panel item and reason that hid it
shows it.

**Design.**
- The match keeps the raw text of every masked reason (`Entry.raw`, already there) plus the cards the
  reason was forced to mask (`set:`; review I2 of `AGT-010`), and, for every agent panel item, a render
  function that rebuilds the item from a mask function.
- After every state change (`playLocked`, which the human, the agent and the decision timer all use),
  the match re-masks every reason and item whose current text still holds `HiddenMark`. A forced card
  stays forced only while it is still one of the agent's face-down cards.
- Each one that changed is patched in place: in `m.entries` (so `History` and the chat prompt read the
  new text), in the update backlog (so a reconnect's snapshot reads it; the backlog slice is replaced,
  never mutated, since subscribers may hold it), and broadcast: `Update{Kind: "entry_patch"}` carrying
  the entry, `Update{Kind: "agent_patch", Index: n}` carrying the item (n = its position among agent
  items).
- WS: `{"type":"entry_patch","seq":N,"reason":"..."}`, `{"type":"agent_patch","index":n,"item":{...}}`.
  The UI reducer replaces that log entry's reason / that agent item; nothing else.
- `log.jsonl` keeps the reason as masked when it was written (append-only); `agent-stream.jsonl` keeps
  the raw line, as today.

**Trade-off (accepted).** An old line "để dành X" shows X once X is public, so the human learns the agent
held X then. X is public by then; this is the "too strict" fix the owner asked for.

**Non-goals.** No change to what counts as hidden or public, to the word rules, or to the agent's own
seat (it already reads raw).

## AGT-005: a crashed post-game review can be re-run

**Why.** After game over `Restart` answers "game is over", so a review that crashed (or exited without
saving) loses that match's lessons.

**Design.**
- The match records that `submit_lessons` saved for it (`Match.MarkLessonsSaved` / `LessonsSaved`,
  set by the MCP tool after a successful `Write`).
- A review process that ends while the lessons are not saved reports `stopped` (exit code as is,
  `stderr_tail` naming the missing lessons) instead of `done`, so the panel offers its restart button
  (`DuelPage` already passes `onRestart` for every `stopped`).
- `Restart` after game over: refused when the run was stopped, a process is running, the review is
  pending or running, there is no session id, or the lessons are already saved; otherwise it resumes the
  session with the review prompt (`reviewPrompt`) as a review run (`reviewing = true`). Before game over
  it is unchanged.

**Non-goals.** No automatic retry; no review without a session id.
