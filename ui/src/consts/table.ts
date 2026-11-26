/** Monster slots per side; hard-coded until the server sends the ruleset (spec 6b.5). */
export const FIELD_SLOTS = 3;

/** Phép/Bẫy slots per side (engine `Ruleset.SpellSlots`); the server always sends that many. */
export const SPELL_SLOTS = 3;

/** How long an attack arrow (and the ring of Claude's replayed move) stays after it was shown. */
export const ARROW_MS = 1500;

/** Length of one board effect (hit, destroy, draw); the effect is removed when it ends. */
export const EFFECT_MS = 350;

/** Gap between the starts of two draws in one step (the opening deal), so cards leave one by one. */
export const DRAW_STAGGER_MS = 160;

/** Length of the deck-shuffle effect on a deck pile. */
export const SHUFFLE_MS = 700;
