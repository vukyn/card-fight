import type { Card, CardInfo } from "@/types";

/** The in-play card shape the faces draw, from a catalogue entry. */
export function cardOf(info: CardInfo): Card {
	// Only the rule fields a face draws; absent ones stay absent, as in a live view.
	return {
		id: info.id,
		name: info.name,
		atk: info.atk,
		def: info.def,
		...(info.effects && info.effects.length > 0 && { effects: info.effects }),
		// An equip or environment spell has no effects: its rules are this plain text.
		...(info.text?.trim() && { text: info.text }),
		// An equip's data: its faction limit is printed when its rules are an effect (EFX-048).
		...(info.equip && { equip: info.equip }),
		// An environment's ATK bonus: printed as its own line when its rules are an effect (CRD-016).
		...(info.environment && { environment: info.environment }),
		...(info.cost && { cost: info.cost }),
		...(info.taunt && { taunt: true }),
		...(info.flying && { flying: true }),
		...(info.undying && { undying: info.undying }),
		...(info.recall && { recall: true }),
		...(info.self_destruct && info.self_destruct.length > 0 && { self_destruct: info.self_destruct }),
		// Summon and attack rules printed from the card data: a monster with no effect (River Serpent) has only these.
		...(info.no_special_summon && { no_special_summon: true }),
		...(info.special_by_tag && { special_by_tag: info.special_by_tag }),
		...(info.summon_to && { summon_to: info.summon_to }),
		...(info.special_only && { special_only: true }),
		...(info.summon_opp && { summon_opp: info.summon_opp }),
		...(info.tag_limit && { tag_limit: info.tag_limit }),
		...(info.summon_free && { summon_free: info.summon_free }),
		...(info.follow_summon && { follow_summon: info.follow_summon }),
		...(info.summon_by_tag && { summon_by_tag: info.summon_by_tag }),
		...(info.one_per_field && { one_per_field: true }),
		...(info.attack_needs && { attack_needs: info.attack_needs }),
		...(info.deflect && { deflect: true }),
		...(info.hatch && { hatch: info.hatch }),
		...(info.token && { token: true }),
		...(info.type === "spell" && { type: "spell" as const, ...(info.spell && { spell: info.spell }) }),
		...(info.type === "trap" && { type: "trap" as const }),
	};
}
