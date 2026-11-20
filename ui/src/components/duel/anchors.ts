import type { CursorPos } from "./DuelTable";

export type AnchorOwner = "me" | "opponent";

/** Selectors of the table parts overlays point at, read from the `data-*` attributes the board renders. */
export const ANCHOR = {
	/** A field slot (empty or not) of `myField` / `oppField`. */
	field: (row: Extract<CursorPos["row"], "myField" | "oppField">, idx: number) => `[data-region="${row}"] [data-zone="${idx}"]`,
	hp: (owner: AnchorOwner) => `[data-who="${owner}"] [data-hp]`,
	pile: (owner: AnchorOwner, kind: "deck" | "discard") => `[data-region="${owner === "me" ? "myField" : "oppField"}"] [data-pile="${kind}"]`,
	/** Your hand row, or the opponent's hand counter (its hand is never drawn). */
	hand: (owner: AnchorOwner) => (owner === "me" ? '[data-region="hand"]' : '[data-who="opponent"] [data-hand-count]'),
	/** A card of your hand by id; the last match is the newest card. */
	handCard: (id: string) => `[data-region="hand"] [data-card="${CSS.escape(id)}"]`,
};
