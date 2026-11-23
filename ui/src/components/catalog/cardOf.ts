import type { Card, CardInfo } from "@/types";

/** The in-play card shape the faces draw, from a catalogue entry. */
export function cardOf(info: CardInfo): Card {
	return { id: info.id, name: info.name, atk: info.atk, def: info.def, ...(info.text && { text: info.text, trigger: info.trigger }), ...(info.token && { token: true }) };
}
