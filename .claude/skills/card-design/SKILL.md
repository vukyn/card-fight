---
name: card-design
description: Use when designing new card-fight cards — a new faction or series wave, one new card, or reworking a proposed list ("thiết kế lá", "chốt lá phe X", "làm CRD-0xx, chốt lá trước", "thêm lá"). Proposes cards from the story first, marks what today's Lua engine builds, checks every card against the register of mechanics so nothing repeats, and writes the approved list to TODO.md.
---

# Designing cards

The method, the checklist, the proposal format and the **register of every mechanic in use** live in
`docs/card-design.md`. Read it in full before proposing anything; this skill only says when and in what order.

## Steps

1. **Read** `docs/card-design.md`, the faction's entry in `TODO.md` and its card list in `docs/factions/` (theme, owner decisions), the open engine
   items in `TODO.md` (`EFX-*`, `RUL-*`), and the Lua API section of `CLAUDE.md` (what each hook may call).
2. **Draft from the story.** Pick two to four play styles, then cards that carry the legend's best-known
   moments. Write each effect as the legend asks, then mark it ✓ only after checking the exact hook
   permissions in `CLAUDE.md`; otherwise name the existing engine item, or say what is new.
3. **Run the checklist** in `docs/card-design.md` on the draft, and look every trap, environment and equip up
   in the register. Fix repeats and dead cards before showing the list, not after the owner finds them.
4. **Propose** in the table format of `docs/card-design.md`: one table per style, the counts, the ✓ list. Ask
   the owner to approve or change; answer every point of each round and re-count.
5. **On approval, write the planned list to `docs/factions/<faction id>.md` (outside the `<!-- cards:begin/end -->` markers, under `## Planned cards`) and `TODO.md`** in one commit with the register update: the card list, the faction entry, the wave item
   for the ✓ cards, one engine item per new capability, the new card names added to reused engine items.
   Run the writing-todo audit. Add any new mistake the owner caught to the log in `docs/card-design.md`.

Building the wave is a separate task (spec, plan, TDD); this skill ends when the list is in `TODO.md`.
