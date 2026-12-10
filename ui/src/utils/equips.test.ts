import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import type { Card, SpellSlot, Unit } from "@/types";
import { attackLockNote, equippedUnit, equipsOn } from "./equips";

const spell = (id: string): Card => ({ id, name: id, atk: 0, def: 0, type: "spell", spell: "equip" });
const zone = (id: string, to: number, opp = false): SpellSlot => ({ card: spell(id), equip_to: to, ...(opp ? { equip_opp: true as const } : {}) });
const unit = (name: string): Unit => ({ card: { id: name, name, atk: 4, def: 4 }, stance: "attack", stance_changed: false, attacked: false, summoned_turn: 1 }) as Unit;

describe("equipsOn (EFX-068)", () => {
	it("lists own equips, then the other side's equips cast on the unit", () => {
		const mine = [zone("sword", 1), zone("headband", 1, true), null];
		const theirs = [null, zone("headband2", 1, true), zone("axe", 1)];
		expect(equipsOn(mine, theirs, 1)).toEqual([
			{ zone: 0, opp: false, name: "sword" },
			{ zone: 1, opp: true, name: "headband2" },
		]);
	});
});

describe("equippedUnit", () => {
	it("finds the unit on the right side", () => {
		const side = { field: [unit("Mine"), null] };
		const other = { field: [unit("Theirs"), null] };
		expect(equippedUnit(zone("sword", 0), side, other)?.card.name).toBe("Mine");
		expect(equippedUnit(zone("headband", 0, true), side, other)?.card.name).toBe("Theirs");
		expect(equippedUnit(zone("x", -1), side, other)).toBeUndefined();
	});
});

describe("attackLockNote", () => {
	it("names the equip lock's condition, else the turn lock", () => {
		expect(attackLockNote({ attack_locked: true, attack_lock_while: { name: "Tang Sanzang" } })).toBe("Bị trói: không tấn công được khi chủ lá trang bị còn Tang Sanzang trên sân");
		expect(attackLockNote({ attack_locked: true })).toBe("Bị trói: không tấn công được cho đến khi lượt của chủ nó kết thúc");
		expect(attackLockNote({})).toBeUndefined();
	});
});

describe("attackLockNote in English", () => {
	const en = i18n.getFixedT("en");
	const bound = (while_: object) => attackLockNote({ attack_locked: true, attack_lock_while: while_ }, en);
	it("names the condition: a faction, a name part, a name", () => {
		expect(bound({ faction: "Goblin" })).toBe("Bound: cannot attack while the equip's owner still has a Goblin faction monster on the field");
		expect(bound({ contains: "Tang" })).toBe('Bound: cannot attack while the equip\'s owner still has a monster with "Tang" in its name on the field');
		expect(bound({ name: "Tang Sanzang" })).toBe("Bound: cannot attack while the equip's owner still has Tang Sanzang on the field");
	});
	it("the turn lock", () => {
		expect(attackLockNote({ attack_locked: true }, en)).toBe("Bound: cannot attack until its owner's turn ends");
		expect(attackLockNote({}, en)).toBeUndefined();
	});
});
