import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import type { Card, SideView } from "@/types";
import { cardTypeLine, continuousNote, frameType, isSpell, sideLockName, sideLockNote, spellKindLabel, typeName } from "@/utils/spell";

const rummage: Card = { id: "lucky_rummage", name: "Lucky Rummage", atk: 0, def: 0, type: "spell", spell: "instant" };
const sword: Card = { id: "iron_sword", name: "Iron Sword", atk: 0, def: 0, type: "spell", spell: "equip" };
const forest: Card = { id: "ancient_forest", name: "Ancient Forest", atk: 0, def: 0, type: "spell", spell: "environment" };
const bareSpell: Card = { id: "bare", name: "Bare", atk: 0, def: 0, type: "spell" };
const net: Card = { id: "thorn_net", name: "Lưới gai", atk: 0, def: 0, type: "trap" };
const slime: Card = { id: "slime", name: "Slime", atk: 1, def: 2 };
const knight: Card = { id: "knight", name: "Knight", atk: 4, def: 4, type: "monster" };

describe("spell", () => {
	it("names every spell kind", () => {
		expect((["instant", "equip", "environment", "continuous"] as const).map(spellKindLabel)).toEqual(["Dùng ngay", "Trang bị", "Môi trường", "Liên tục"]);
	});

	it("frames a spell and a trap by type, a monster not at all", () => {
		expect(frameType(rummage)).toBe("spell");
		expect(frameType(sword)).toBe("spell");
		expect(frameType(net)).toBe("trap");
		expect(frameType(slime)).toBeUndefined();
		expect(frameType(knight)).toBeUndefined();
		expect(isSpell(rummage)).toBe(true);
		expect(isSpell(net)).toBe(false);
		expect(isSpell(slime)).toBe(false);
	});

	it("type name: the type, plus the kind for a non-default spell", () => {
		expect(typeName(rummage)).toBe("Lá Phép");
		expect(typeName(bareSpell)).toBe("Lá Phép");
		expect(typeName(sword)).toBe("Lá Phép Trang bị");
		expect(typeName(forest)).toBe("Lá Phép Môi trường");
		expect(typeName({ ...forest, spell: "continuous" })).toBe("Lá Phép Liên tục");
		expect(typeName(net)).toBe("Lá Bẫy");
		expect(typeName(slime)).toBeUndefined();
	});

	it("type line, for text lists (never a face): type and kind", () => {
		expect(cardTypeLine(rummage)).toBe("PHÉP · Dùng ngay");
		expect(cardTypeLine(sword)).toBe("PHÉP · Trang bị");
		expect(cardTypeLine(forest)).toBe("PHÉP · Môi trường");
		expect(cardTypeLine(bareSpell)).toBe("PHÉP");
		expect(cardTypeLine(net)).toBe("BẪY");
		expect(cardTypeLine(slime)).toBeUndefined();
	});

	describe("sideLockNote (EFX-083)", () => {
		const side = (over: Partial<SideView> = {}): SideView => ({ hp: 30, deck_count: 20, hand_count: 5, field: [null, null, null], discard: [], spells: [null, null, null], ...over });
		const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment", environment: { atk: 0, lock: "larger_side" } };
		const labyrinth: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } };
		const rule = "Không được tấn công: bên này nhiều quái hơn (Barren Waste)";

		it("reads a lock environment as a count rule on either side, owner or not", () => {
			expect(sideLockNote(side({ attacks_locked: true }), side({ env: barren }))).toBe(rule);
			expect(sideLockNote(side({ attacks_locked: true, env: barren }), side())).toBe(rule);
		});

		it("keeps the Forest Labyrinth text", () => {
			const other = side({ spells: [{ card: labyrinth, equip_to: -1, turns_left: 2 }, null, null] });
			expect(sideLockNote(side({ attacks_locked: true }), other)).toBe("Bị trói: không tấn công được khi Forest Labyrinth còn trên sân");
		});

		it("is undefined while the side is not locked", () => {
			expect(sideLockNote(side(), side({ env: barren }))).toBeUndefined();
		});
	});

	describe("sideLockName (WEB-020)", () => {
		const labyrinth: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } };
		const side = (over: Partial<SideView> = {}): SideView => ({ hp: 30, deck_count: 20, hand_count: 5, field: [null, null, null], discard: [], spells: [null, null, null], ...over });

		it("names the locking continuous spell on the other side", () => {
			const other = side({ spells: [{ card: sword, equip_to: 0 }, { card: labyrinth, equip_to: -1, turns_left: 2 }, null] });
			expect(sideLockName(side({ attacks_locked: true }), other)).toBe("Forest Labyrinth");
		});

		it("names an environment with lock larger_side, read from either side's env (EFX-083)", () => {
			const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment", environment: { atk: 0, lock: "larger_side" } };
			expect(sideLockName(side({ attacks_locked: true }), side({ env: barren }))).toBe("Barren Waste");
			expect(sideLockName(side({ attacks_locked: true, env: barren }), side())).toBe("Barren Waste");
		});

		it("the continuous spell wins when both exist (EFX-083)", () => {
			const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment", environment: { atk: 0, lock: "larger_side" } };
			const other = side({ env: barren, spells: [{ card: labyrinth, equip_to: -1, turns_left: 2 }, null, null] });
			expect(sideLockName(side({ attacks_locked: true }), other)).toBe("Forest Labyrinth");
		});

		it("an environment lock names nothing without attacks_locked (EFX-083)", () => {
			const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment", environment: { atk: 0, lock: "larger_side" } };
			expect(sideLockName(side(), side({ env: barren }))).toBeUndefined();
		});

		it("is undefined while the side is not locked", () => {
			const other = side({ spells: [{ card: labyrinth, equip_to: -1, turns_left: 2 }, null, null] });
			expect(sideLockName(side(), other)).toBeUndefined();
		});

		it("falls back to a name that fits either side when no locking card is found", () => {
			expect(sideLockName(side({ attacks_locked: true }), side())).toBe("lá Liên tục");
		});
	});

	it("continuousNote: the kind and the turns left, only for a continuous spell (WEB-020)", () => {
		const labyrinth: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous" };
		expect(continuousNote({ card: labyrinth, equip_to: -1, turns_left: 2 })).toBe("Liên tục · còn 2 lượt");
		expect(continuousNote({ card: labyrinth, equip_to: -1 })).toBe("Liên tục");
		expect(continuousNote({ card: sword, equip_to: 0 })).toBeUndefined();
	});
});

describe("English", () => {
	const en = i18n.getFixedT("en");
	const side = (over: Partial<SideView> = {}): SideView => ({ hp: 30, deck_count: 20, hand_count: 5, field: [null, null, null], discard: [], spells: [null, null, null], ...over });
	const labyrinth: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } };

	it("the lock note and the count lock note", () => {
		const other = side({ spells: [{ card: labyrinth, equip_to: -1, turns_left: 2 }, null, null] });
		expect(sideLockNote(side({ attacks_locked: true }), other, en)).toBe("Bound: cannot attack while Forest Labyrinth stays on the field");
		const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment", environment: { atk: 0, lock: "larger_side" } };
		expect(sideLockNote(side({ attacks_locked: true }), side({ env: barren }), en)).toBe("Cannot attack: this side has more monsters (Barren Waste)");
	});

	it("the fallback lock name", () => {
		expect(sideLockName(side({ attacks_locked: true }), side(), en)).toBe("Continuous Spell");
	});

	it("continuousNote counts turns in the singular and the plural", () => {
		expect(continuousNote({ card: labyrinth, equip_to: -1, turns_left: 1 }, en)).toBe("Continuous · 1 turn left");
		expect(continuousNote({ card: labyrinth, equip_to: -1, turns_left: 2 }, en)).toBe("Continuous · 2 turns left");
		expect(continuousNote({ card: labyrinth, equip_to: -1 }, en)).toBe("Continuous");
	});

	it("the type name and the kind", () => {
		expect(typeName(sword, en)).toBe("Equip Spell");
	});
});
