import { describe, expect, it } from "vitest";
import type { GameEvent, PlayerView, Unit } from "@/types";
import { card } from "@/fixtures";
import { replayMarks } from "./replayMarks";
import type { Step } from "./replay";

const unit = (id: string): Unit => ({ card: card(id), stance: "attack", summoned_turn: 1, attacked: false, stance_changed: false });
const side = (field: (Unit | null)[]) => ({ hp: 30, deck_count: 20, hand_count: 3, field, discard: [], spells: [null, null, null] });
const view = (mine: string[], theirs: string[]): PlayerView => ({
	you: 0,
	turn: 4,
	current: 1,
	actor: 1,
	phase: "battle",
	over: false,
	me: side(mine.map(unit)),
	opponent: side(theirs.map(unit)),
});
const ev = (seq: number, over: Partial<GameEvent>): GameEvent => ({ seq, turn: 4, player: 1, type: "attack", ...over });

describe("replayMarks", () => {
	it("a field spell Claude cast points at the zone it went to", () => {
		const sword = card("iron_sword");
		const cast = ev(1, { type: "cast", card: sword, target: card("archer"), detail: "equip", zone: "2", slot: 0, reason: "Tăng ATK." });
		const step: Step = { entries: [cast], view: view([], ["archer"]), legal: [], before: view([], ["archer"]) };
		expect(replayMarks(step)).toEqual({ event: cast, usedCard: sword, from: { row: "oppSpells", idx: 2 } });
		const env = ev(1, { type: "cast", card: card("ancient_forest"), detail: "environment", zone: "env" });
		expect(replayMarks({ ...step, entries: [env] })?.from).toEqual({ row: "oppEnv", idx: 0 });
	});

	it("an attack points from the attacker to its target in the view before the step", () => {
		const before = view(["wolf_pup", "knight"], ["slime", "archer"]);
		// The target died: it is missing from the step's own view.
		const step: Step = {
			entries: [ev(1, { card: card("archer"), target: card("knight"), reason: "Hạ hiệp sĩ." }), ev(2, { type: "destroy", card: card("knight"), player: 0 })],
			view: view(["wolf_pup"], ["slime", "archer"]),
			legal: [],
			before,
		};
		expect(replayMarks(step)).toEqual({
			event: step.entries[0],
			usedCard: card("archer"),
			from: { row: "oppField", idx: 1 },
			to: { row: "myField", idx: 1 },
		});
	});

	it("Claude's declared attack points from the attacker to its target before any battle", () => {
		const before = view(["wolf_pup", "knight"], ["slime", "archer"]);
		const declare = ev(1, { type: "declare", card: card("archer"), slot: 1, target: card("knight"), target_slot: 1, reason: "Hạ hiệp sĩ." });
		const step: Step = { entries: [declare, ev(2, { type: "decision", player: 0, card: { type: "trap" } as never, detail: "open", trigger: "attacked" })], view: before, legal: [], before };
		expect(replayMarks(step)).toEqual({ event: declare, usedCard: card("archer"), from: { row: "oppField", idx: 1 }, to: { row: "myField", idx: 1 } });
		const direct = ev(1, { type: "declare", card: card("archer"), slot: 1, detail: "direct" });
		expect(replayMarks({ ...step, entries: [direct] })?.to).toBe("hp");
	});

	it("Claude's set points at its zone and names no card", () => {
		const set = ev(1, { type: "set", card: { type: "trap" } as never, zone: "1" });
		const step: Step = { entries: [set], view: view([], []), legal: [], before: view([], []) };
		expect(replayMarks(step)).toEqual({ event: set, usedCard: undefined, from: { row: "oppSpells", idx: 1 } });
	});

	it("a direct attack points at your HP", () => {
		const step: Step = { entries: [ev(1, { card: card("archer") })], view: view([], ["archer"]), legal: [], before: view([], ["archer"]) };
		expect(replayMarks(step)?.to).toBe("hp");
	});

	it("duplicate ids resolve to the first matching slot", () => {
		const before = view(["slime", "slime"], ["archer", "archer"]);
		const step: Step = { entries: [ev(1, { card: card("archer"), target: card("slime") })], view: before, legal: [], before };
		const marks = replayMarks(step);
		expect(marks?.from).toEqual({ row: "oppField", idx: 0 });
		expect(marks?.to).toEqual({ row: "myField", idx: 0 });
	});

	it("a summon rings the new card where it now stands, with no arrow", () => {
		const step: Step = { entries: [ev(1, { type: "summon", card: card("knight") })], view: view([], ["slime", "knight"]), legal: [], before: view([], ["slime"]) };
		expect(replayMarks(step)).toMatchObject({ from: { row: "oppField", idx: 1 }, usedCard: card("knight") });
		expect(replayMarks(step)?.to).toBeUndefined();
	});

	it("a summon rings its event slot, even beside a twin", () => {
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("knight"), slot: 2 })],
			view: { ...view([], []), opponent: side([unit("knight"), null, unit("knight")]) },
			legal: [],
			before: { ...view([], []), opponent: side([unit("knight"), null, null]) },
		};
		expect(replayMarks(step)?.from).toEqual({ row: "oppField", idx: 2 });
	});

	it("the bubble shows the agent's first action, never the human's own end_turn", () => {
		const before = view([], ["slime"]);
		const step: Step = {
			entries: [
				ev(1, { type: "end_turn", player: 0 }),
				ev(2, { type: "draw", player: 1 }),
				ev(3, { type: "summon", card: card("knight"), reason: "Ra hiệp sĩ." }),
			],
			view: view([], ["slime", "knight"]),
			legal: [],
			before,
		};
		expect(replayMarks(step)?.event).toBe(step.entries[2]);
	});

	it("without an agent action the bubble falls back to the step's last agent reason", () => {
		const step: Step = {
			entries: [ev(1, { type: "end_turn", player: 0 }), ev(2, { type: "draw", player: 1, reason: "a" }), ev(3, { type: "draw", player: 1, reason: "b" })],
			view: view([], []),
			legal: [],
		};
		expect(replayMarks(step)?.event).toBe(step.entries[2]);
		expect(replayMarks({ entries: [ev(1, { type: "end_turn", player: 0 })], view: view([], []), legal: [] })?.event).toBeUndefined();
	});

	it("an unknown card draws nothing and an empty step has no marks", () => {
		const step: Step = { entries: [ev(1, { card: card("archer"), target: card("knight") })], view: view([], []), legal: [], before: view([], []) };
		expect(replayMarks(step)).toMatchObject({ from: undefined, to: undefined });
		expect(replayMarks({ entries: [], view: view([], []), legal: [] })).toBeUndefined();
	});

	it("an effect stance change is not an agent move: no mark on its unit", () => {
		const eff = ev(1, { type: "change_stance", card: card("archer"), detail: "effect" });
		const step: Step = { entries: [eff], view: view([], ["archer"]), legal: [], before: view([], ["archer"]) };
		expect(replayMarks(step)).toEqual({ event: undefined, usedCard: undefined, from: undefined });
		const own = ev(1, { type: "change_stance", card: card("archer") });
		expect(replayMarks({ ...step, entries: [own] })).toMatchObject({ event: own, usedCard: card("archer"), from: { row: "oppField", idx: 0 } });
	});
});
