# The agent's hidden cards stay hidden, and its hand indexes stay right (`AGT-010`, `AGT-011`) — design

Date: 2026-11-28. Status: approved by the owner ("duyệt", 2026-11-28). The owner asked for both fixes on 2026-11-28 ("làm cả 3").

## Intent

The owner played two matches against Claude on 2026-11-28 (`runs/20261128-032359`, `runs/20261128-033522`). Two problems showed up.

1. **`AGT-010`: the agent named its own hidden cards in text the human reads.** A scan of both runs compared each text against the agent's hand and face-down zones at that moment:
   - match 2, turn 12, in the agent panel, before setting the trap: "Mình úp Vine Trap để huỷ đòn đánh của Warrior…";
   - match 2, turn 14: "…và giữ Archer trong tay" (Elf Archer in hand);
   - match 1, turn 4: "Cavalier vừa vào sân thế phòng thủ thay vì Slime" (Slime in hand).

   Announcing the card about to be played ("Mình summon Knight's Page…", then the summon) is not counted as a leak.

   The prompt already forbids naming unplayed hand cards and one's own set trap, but that is a request, not a guarantee. The loop prompt even asks for 1–3 sentences before every `play`, which invites a plan that names the card.
2. **`AGT-011`: the agent played by a stale hand index.** In match 1:
   - `set:3` was refused as illegal;
   - `summon:3:1:defense` placed Cavalier where the agent meant Slime, which was legal but wrong.

   The agent's own lessons note it: "hand_idx đổi sau mỗi lá chơi/rút".

## Owner decisions (2026-11-28)

- Fix both.
- `AGT-010` gets two layers:
  - the server masks hidden card names in everything the human sees;
  - the prompt rule is tightened.

## Goals

- No text the human can read names a card in the agent's hand, or a card it set face down, while the game is on. This covers:
  - the agent panel;
  - the log's reasons;
  - what the banter chat Claude is told.
- A summon, cast or set by the agent cannot silently use a different card than the one it meant.

## Non-goals

- Masking deck contents. The reported leaks were hand and face-down cards. A card named in public effect text (Knight's Page fetches Squire) is already public.
- Catching every nickname ("DK" for Dark Knight). The mask works on card names. The prompt covers the rest.
- Changing what the agent knows or can do. Only what the human sees changes.

## Anti-goals

- Masking a card the human can already see (on either field, in a graveyard, in a face-up zone). The commentary about the table must stay readable.
- Losing the raw record. `runs/<id>/agent-stream.jsonl` keeps the agent's text as written.
- Masking after game over. Post-game commentary and the review may name anything.

## Design

### `AGT-010`: the mask

**What is hidden.** While the game is not over, the hidden names are:
- the names of the cards in the agent's hand;
- the names of its face-down Phép/Bẫy cards.

Both are read from the engine under the match lock (`View(Agent)`: `me.hand`, and `me.spells` with `face_down`).

**What is masked in a text:**
- every case-insensitive occurrence of a hidden full name;
- every **distinctive word** of a hidden name, matched as a whole word, case-insensitive. A word is distinctive when:
  - it has at least 4 letters;
  - it is not a generic faction word (`Dragon`, `Goblin`, `Forest`, `Knight`, `Rồng`, `Rừng`, `Hiệp`);
  - it does not appear in the name of any card currently public on the table: both fields, both graveyards, face-up spell zones, environments.

  This catches "Archer" for Elf Archer and "Vine" for Vine Trap. It leaves "Goblin" and the names of public cards alone.

Each masked span becomes `[lá ẩn]`. The commentary is Vietnamese, so an English word in it is almost always a card name; the word rule rarely hits anything else.

**Where it applies:** one function, `match.(*Match).MaskHidden(text string) string`, at two places.
1. **A `play` reason** (`playLocked`). The reason is masked against the state **after** the action is applied:
   - the card just summoned or cast is public by then, so "Summon Knight's Page…" stays readable;
   - a card just set face down stays hidden.

   The entry stores the masked reason, so the WS entries, `History`, `log.jsonl` and the banter chat's prompt all get the masked text.
2. **The agent panel** (`Launcher.pump` → `PublishAgent`). Each stream item's human-visible text is masked against the state when it is published:
   - `text`;
   - `result`;
   - the `reason` inside a `tool_use` input.

   Agent text comes *before* its `play`, so "Mình summon Forest Cleric…" reads "Mình summon [lá ẩn]…" until the summon lands. This is the price of a guarantee, and the prompt change below makes it rare.

**After game over** `MaskHidden` returns the text unchanged.

**The prompt.** In the loop section (`## Vòng lặp`):
- the sentences before a `play` may name only the card that very `play` uses, and never a card being set face down;
- plans speak of "một lá"/"một quái".

The existing rules at the trap section stay. The prompt also says that names of hidden cards are masked in what the opponent sees, so they are wasted words.

### `AGT-011`: hand indexes

Two changes, both in `internal/mcpserver`. The engine and the UI do not change.
1. **`legal` names the card.** Every legal action the agent receives that carries a `hand_idx` also carries `card` (the card id) and `name`. A mismatch is then visible in the very list it picks from. The MCP layer adds them from the agent's own view; the human's `legal` is untouched.
2. **`play` takes an optional `card`.** When it is set and the action has a `hand_idx`, `play` refuses unless the hand card at that index has that id. The error names the action ids for that card in the current `legal`. It is a guard, not a new way to play. The prompt says to always pass `card` with `summon:`, `cast:` and `set:`.

An action without a `hand_idx` ignores `card`. A missing `card` keeps today's behaviour.

## Guards (tests)

- `internal/match`:
  - the mask covers a hand name, a face-down name and a distinctive word;
  - it leaves a public name and a generic word;
  - it does nothing after game over;
  - a `play` reason that names a set trap is stored masked, while the card just summoned stays readable.
- `internal/agent`:
  - the panel item for a text naming a hand card is masked, and the stream log keeps it raw;
  - the prompt carries the new rule (`TestPrompt…`).
- `internal/mcpserver`:
  - `legal` carries `card` and `name` on hand actions only;
  - `play` with a mismatching `card` is refused with the right ids;
  - a matching `card` plays;
  - `TestNoLeakAcrossTools` still passes.
- `internal/chat`: a masked reason reaches the chat prompt masked.

## What is left to the builder

- The exact stoplist and the 4-letter threshold, adjusted if a test shows a better cut.
- The `card` param name in the tool schema.
- Where the masking helper lives inside `internal/match`.
