import { CARD_BOX } from "@/components/card";

/** Side of a square field slot: a board card's height plus room for the cursor ring. */
export const ZONE_SIZE = CARD_BOX.board.h + 8;

/** A Phép/Bẫy zone: a low strip as wide as a monster slot, so the row lines up with the monsters. */
export const SPELL_ZONE = { w: ZONE_SIZE, h: 40 };

/** How much smaller than a board card the environment zone draws its card. */
export const ENV_SCALE = 0.75;

/** The environment zone: as tall as a monster slot, narrow enough to sit beside the row. */
export const ENV_ZONE = { w: Math.round(CARD_BOX.board.w * ENV_SCALE) + 8, h: ZONE_SIZE };
