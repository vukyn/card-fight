# Healing — design (`EFX-024`)

Approved by the owner on 2026-11-26.

## Intent

No effect can restore HP today. The Lua API has `pay_hp`, but nothing heals. The owner wants effects that heal at a cost:
- Forest Guardian, `EFX-025`;
- Treant, `EFX-026`.

This builds the healing mechanism only. No card uses it yet.

**Anti-goal:** healing that drags a match on forever. HP is capped.

## Decisions

### Engine

- **HP cap:** `Ruleset.StartHP` (30). Read the value from the Ruleset; never hard-code 30.
- `EffectAPI.Heal(n int) int`:
  - heals the owner of the running effect;
  - raises HP to at most the cap;
  - returns the HP actually gained, 0 when already at the cap.
- Event `heal`:
  - fields: player = owner, `amount` = HP gained, `card` = the source card;
  - **no event when the gain is 0**.
- `EffectAPI.MaxHP() int` returns the cap. It is public, like `OwnerHP`.
- **Battle order (owner decision 2026-11-26; supersedes the first draft, where Bị phá / Xuống mộ effects ran before the damage):** in a battle the HP damage is applied first, then the destroyed monsters' Bị phá / Xuống mộ run. If the damage ends the game those effects do not run, so a heal from them never saves a player from a lethal battle; if the player survives, the heal lands after the damage (capped at the maximum).
- **Healing is not negative damage.** It never touches `damage`, `hp_zero`, Bất tử or game over. The game-over check is unchanged.

### Lua (API v8)

- `ctx.heal(n)`:
  - `n` is an integer 1-99; any other value is a script error.
  - It returns the HP gained.
- **Hooks that may call it (owner: every acting hook):**
  - the trigger hooks: Bị phá, Xuống mộ, Tiêu diệt, Cuối lượt, Mỗi lượt, Dưới mộ;
  - `on_choice`.
- It is a script error in the read-only hooks: `on_field`, `on_attack`, `can_activate`, `choice_options`.
- `ctx.max_hp()` is read-only and callable in every hook, like `ctx.owner_hp()`. It is for gating, e.g. `can_activate` refusing at full HP (`EFX-025`).

### UI

- The log has a line for the `heal` event: `<player> hồi N HP (<card>)`.
- The HP box shows a green `+N` rise, mirroring the `damage` effect but in a heal colour.
- The theme gets a heal colour token.
- The rules text (`docs/HowToPlay.md` + `HowToPlayDialog`) gains one sentence: an effect may restore HP, never above 30.

### Agent

The prompt explains:
- the `heal` event;
- the 30 cap.

### Docs

- `CLAUDE.md`: narrow API v8 (`heal`, `max_hp`) and the guard test names.
- `docs/TECHNICAL_OVERVIEW.md`.
- Close `EFX-024` in `TODO.md` and `docs/decisions.md`.

## Approaches

1. **`ctx.heal` on the effect API, capped in the engine (chosen).**
   - The cap lives in one place.
   - It mirrors `pay_hp`.
2. **Negative damage through the damage path.** Rejected: Bất tử, `hp_zero` and game over would see it.
3. **Heal only in `on_activate` / `on_choice`.** This was the TODO's minimum. The owner widened it to every acting hook.

## Left to the builder

- The exact heal colour and animation timing.
- The log wording around the card name.
