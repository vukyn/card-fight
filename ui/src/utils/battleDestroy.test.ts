import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import { battleDestroyLine } from "./battleDestroy";
import type { Card, GameEvent } from "@/types";

const named = (id: string, name: string): Card => ({ id, name, atk: 1, def: 1, type: "monster" });
const ev = (over: Partial<GameEvent>): GameEvent => ({ seq: 1, turn: 1, player: 0, type: "attack", ...over });
const berserker = named("berserker", "Berserker");
const whelp = named("dragon_whelp", "Dragon Whelp");

describe("battleDestroyLine", () => {
	it("the decider's defender died: the attacker is the killer", () => {
		const log = [ev({ type: "attack", player: 1, card: berserker, target: whelp }), ev({ type: "destroy", player: 0, card: whelp })];
		expect(battleDestroyLine(log, 0)).toBe("Dragon Whelp bị Berserker phá");
	});
	it("the decider's attacker died: the defender is the killer", () => {
		const log = [ev({ type: "attack", player: 0, card: whelp, target: berserker }), ev({ type: "destroy", player: 0, card: whelp })];
		expect(battleDestroyLine(log, 0)).toBe("Dragon Whelp bị Berserker phá");
	});
	it("uses the last events only", () => {
		const log = [
			ev({ type: "attack", player: 1, card: named("old", "Old"), target: named("older", "Older") }),
			ev({ type: "destroy", player: 0, card: named("older", "Older") }),
			ev({ type: "attack", player: 1, card: berserker, target: whelp }),
			ev({ type: "destroy", player: 0, card: whelp }),
		];
		expect(battleDestroyLine(log, 0)).toBe("Dragon Whelp bị Berserker phá");
	});
	it("an equipped victim: the equip's own destroy (a zone) is skipped", () => {
		const sword = named("iron_sword", "Iron Sword");
		const log = [
			ev({ type: "attack", player: 1, card: berserker, target: whelp }),
			ev({ type: "destroy", player: 0, card: whelp }),
			ev({ type: "destroy", player: 0, card: sword, zone: "0" }),
		];
		expect(battleDestroyLine(log, 0)).toBe("Dragon Whelp bị Berserker phá");
	});
	it("is undefined without the events", () => {
		expect(battleDestroyLine([], 0)).toBeUndefined();
	});
});

describe("battleDestroyLine in English", () => {
	it("reads the line", () => {
		const log = [ev({ type: "attack", player: 1, card: berserker, target: whelp }), ev({ type: "destroy", player: 0, card: whelp })];
		expect(battleDestroyLine(log, 0, i18n.getFixedT("en"))).toBe("Dragon Whelp was destroyed by Berserker");
	});
});
