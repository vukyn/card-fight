import type { CursorPos, SpellRow } from "./DuelTable";

export type AnchorOwner = "me" | "opponent";

/** Selectors of the table parts overlays point at, read from the `data-*` attributes the board renders. */
export const ANCHOR = {
	/** A field slot (empty or not) of `myField` / `oppField`. */
	field: (row: Extract<CursorPos["row"], "myField" | "oppField">, idx: number) => `[data-region="${row}"] [data-zone="${idx}"]`,
	/** A Phép/Bẫy zone (idx 0-2) or the environment zone (idx 0) of `mySpells` / `oppSpells` / `myEnv` / `oppEnv`. */
	spell: (row: SpellRow, idx: number) => `[data-region="${row}"] [data-spell-zone="${idx}"]`,
	hp: (owner: AnchorOwner) => `[data-who="${owner}"] [data-hp]`,
	pile: (owner: AnchorOwner, kind: "deck" | "discard") => `[data-region="${owner === "me" ? "myField" : "oppField"}"] [data-pile="${kind}"]`,
	/** Your hand row, or the opponent's hand counter (its hand is never drawn). */
	hand: (owner: AnchorOwner) => (owner === "me" ? '[data-region="hand"]' : '[data-who="opponent"] [data-hand-count]'),
	/** The card at index `idx` of your hand row. */
	handAt: (idx: number) => `[data-region="hand"] [data-hand-idx="${idx}"]`,
};
