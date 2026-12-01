# Hatch and deflect Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans.

**Spec:** `docs/superpowers/specs/2026-12-01-hatch-deflect-design.md`

## Review Focus
- Hatch when the field is full apart from the egg: the egg's own slot is free for the first child.
- Hatch and a deck-out loss or game over at turn start: nothing hatches after game over.
- Deflect onto a unit that leaves before the attack resumes: the resume guard drops the attack.
- Deflect with a trap redirect already applied: asked only if the attack still targets the deflecting unit.
- Deflect skip still uses the turn; a second attack on Cuội that turn opens nothing.

### Task 1: hatch (engine + cards + effects tokenCard)
### Task 2: deflect (engine + cards)
### Task 3: Âu Cơ, Chú Cuội (data, scripts, art, pins, tests)
### Task 4: UI, prompt, docs
