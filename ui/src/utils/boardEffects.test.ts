import { describe, expect, it } from "vitest";
import type { GameEvent, PlayerView, SideView, Unit } from "@/types";
import { card } from "@/fixtures";
import { DRAW_STAGGER_MS } from "@/consts";
import { arrivalIndexes, boardEffects, drawDelays, handArrivals, type BoardEffect } from "./boardEffects";
import type { Step } from "./replay";

const unit = (id: string): Unit => ({ card: card(id), stance: "attack", summoned_turn: 1, attacked: false, stance_changed: false });
const side = (over: Partial<SideView> = {}): SideView => ({ hp: 30, deck_count: 20, hand_count: 3, field: [], discard: [], spells: [null, null, null], ...over });
const view = (me: Partial<SideView>, opponent: Partial<SideView>): PlayerView => ({
	you: 0,
	turn: 3,
	current: 0,
	actor: 0,
	phase: "battle",
	over: false,
	me: side(me),
	opponent: side(opponent),
});
const ev = (seq: number, over: Partial<GameEvent>): GameEvent => ({ seq, turn: 3, player: 0, type: "attack", ...over });

describe("boardEffects", () => {
	describe("spell zones", () => {
		const sword = card("iron_sword");
		const forest = card("ancient_forest");

		it("your equip flies from its place in your hand to its Phép/Bẫy zone", () => {
			const before = view({ field: [unit("knight")], hand: [card("wolf_pup"), sword, card("archer")] }, {});
			const step: Step = {
				entries: [ev(1, { type: "cast", card: sword, target: card("knight"), detail: "equip", zone: "1", slot: 0 })],
				view: view({ field: [unit("knight")], hand: [card("wolf_pup"), card("archer")], spells: [null, { card: sword, equip_to: 0 }, null] }, {}),
				legal: [],
				before,
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "cast", owner: "me", to: { row: "mySpells", idx: 1 }, card: sword, handIdx: 1, handCount: 3 }]);
		});

		it("Claude's set flies face down from its hand to its Phép/Bẫy zone, with no card to show", () => {
			const blank = { type: "trap" } as GameEvent["card"];
			const step: Step = {
				entries: [ev(1, { type: "set", player: 1, card: blank, zone: "2" })],
				view: view({}, { spells: [null, null, { card: { type: "trap" } as never, equip_to: -1, face_down: true }] }),
				legal: [],
				before: view({}, {}),
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "set", owner: "opponent", to: { row: "oppSpells", idx: 2 }, faceDown: true }]);
		});

		it("your set flies face up from its place in your hand to its zone", () => {
			const oath = card("ancient_oath");
			const before = view({ hand: [card("wolf_pup"), oath] }, {});
			const step: Step = {
				entries: [ev(1, { type: "set", card: oath, zone: "0" })],
				view: view({ hand: [card("wolf_pup")], spells: [{ card: oath, equip_to: -1, face_down: true }, null, null] }, {}),
				legal: [],
				before,
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "set", owner: "me", to: { row: "mySpells", idx: 0 }, card: oath, faceDown: false, handIdx: 1, handCount: 2 }]);
		});

		it("a fired trap flies from its zone to its owner's graveyard, revealed", () => {
			const oath = card("ancient_oath");
			const step: Step = {
				entries: [ev(1, { type: "trap", player: 1, card: oath, zone: "1" })],
				view: view({}, {}),
				legal: [],
				before: view({}, { spells: [null, { card: { type: "trap" } as never, equip_to: -1, face_down: true }, null] }),
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "destroy", from: { row: "oppSpells", idx: 1 }, owner: "opponent", card: oath }]);
		});

		// WEB-027 (RUL-018 Ruling 7): a trap answering a chain stays face up in its zone until its link is done.
		it("a trap answering a chain stays in its zone while its link waits, then flies when the link resolves", () => {
			const rune = { ...card("ancient_oath"), type: "trap" as const };
			const faceUp = { card: rune, equip_to: -1 };
			const revealed: Step = {
				entries: [ev(1, { type: "trap", card: rune, zone: "1" })],
				view: view({ spells: [null, faceUp, null] }, {}),
				legal: [],
				before: view({ spells: [null, { ...faceUp, face_down: true as const }, null] }, {}),
			};
			expect(boardEffects(revealed, 0)).toEqual([]);
			for (const type of ["effect", "negate"] as const) {
				const done: Step = { entries: [ev(2, { type, card: rune })], view: view({}, {}), legal: [], before: view({ spells: [null, faceUp, null] }, {}) };
				expect(boardEffects(done, 0)).toEqual([{ kind: "destroy", from: { row: "mySpells", idx: 1 }, owner: "me", card: rune }]);
			}
		});

		it("a trap fired and resolved in one step flies once, on its trap event", () => {
			const rune = { ...card("ancient_oath"), type: "trap" as const };
			const step: Step = {
				entries: [ev(1, { type: "trap", card: rune, zone: "0" }), ev(2, { type: "effect", card: rune })],
				view: view({}, {}),
				legal: [],
				before: view({ spells: [{ card: rune, equip_to: -1, face_down: true }, null, null] }, {}),
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "destroy", from: { row: "mySpells", idx: 0 }, owner: "me", card: rune }]);
		});

		it("Claude's environment flies from its hand to its environment zone; an instant spell flies nowhere", () => {
			const before = view({}, {});
			const step: Step = {
				entries: [
					ev(1, { type: "cast", player: 1, card: forest, detail: "environment", zone: "env" }),
					ev(2, { type: "cast", player: 1, card: card("gust"), detail: "instant" }),
				],
				view: view({}, { env: forest }),
				legal: [],
				before,
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "cast", owner: "opponent", to: { row: "oppEnv", idx: 0 }, card: forest }]);
		});

		// RUL-024: a reserved equip or continuous zone whose cast was negated, or whose equip target left, flies from
		// that zone to the graveyard (destroy detail "negated" / "no_target"), after its cast flight.
		it.each([
			["a negated equip", "equip", "negated"],
			["a targetless equip", "equip", "no_target"],
			["a negated continuous spell", "continuous", "negated"],
		])("%s flies from its reserved zone to the graveyard (RUL-018)", (_name, kind, detail) => {
			const step: Step = {
				entries: [
					ev(1, { type: "cast", player: 1, card: sword, detail: kind, zone: "2", ...(kind === "equip" ? { target: card("knight"), slot: 0 } : {}) }),
					ev(2, { type: "destroy", player: 1, card: sword, zone: "2", detail }),
				],
				view: view({}, { field: [unit("knight")] }),
				legal: [],
				before: view({}, { field: [unit("knight")] }),
			};
			expect(boardEffects(step, 0)).toEqual([
				{ kind: "cast", owner: "opponent", to: { row: "oppSpells", idx: 2 }, card: sword },
				{ kind: "destroy", from: { row: "oppSpells", idx: 2 }, owner: "opponent", card: sword },
			]);
		});

		it("a negated environment only flies in: the old environment stays shown, so nothing leaves its zone (WEB-027)", () => {
			const before = view({}, { env: card("ancient_oath") });
			const step: Step = {
				entries: [
					ev(1, { type: "cast", player: 1, card: forest, zone: "env", detail: "environment" }),
					ev(2, { type: "destroy", player: 1, card: forest, zone: "env", detail: "negated" }),
				],
				view: view({}, { env: card("ancient_oath") }),
				legal: [],
				before,
			};
			expect(boardEffects(step, 0)).toEqual([{ kind: "cast", owner: "opponent", to: { row: "oppEnv", idx: 0 }, card: forest }]);
		});

		it("a negated environment over an empty zone still flies from the zone to the graveyard", () => {
			const step: Step = {
				entries: [
					ev(1, { type: "cast", player: 1, card: forest, zone: "env", detail: "environment" }),
					ev(2, { type: "destroy", player: 1, card: forest, zone: "env", detail: "negated" }),
				],
				view: view({}, {}),
				legal: [],
				before: view({}, {}),
			};
			expect(boardEffects(step, 0)).toEqual([
				{ kind: "cast", owner: "opponent", to: { row: "oppEnv", idx: 0 }, card: forest },
				{ kind: "destroy", from: { row: "oppEnv", idx: 0 }, owner: "opponent", card: forest },
			]);
		});

		it("a spell destroyed in its zone flies from that zone to its owner's graveyard, after its monster's own flight", () => {
			const before = view({}, { field: [unit("knight")], spells: [{ card: sword, equip_to: 0 }, null, null], env: forest });
			const step: Step = {
				entries: [
					ev(1, { type: "destroy", player: 1, card: card("knight") }),
					ev(2, { type: "destroy", player: 1, card: sword, zone: "0" }),
					ev(3, { type: "destroy", player: 1, card: forest, zone: "env" }),
				],
				view: view({}, {}),
				legal: [],
				before,
			};
			expect(boardEffects(step, 0)).toEqual([
				{ kind: "destroy", from: { row: "oppField", idx: 0 }, owner: "opponent", card: card("knight") },
				{ kind: "destroy", from: { row: "oppSpells", idx: 0 }, owner: "opponent", card: sword },
				{ kind: "destroy", from: { row: "oppEnv", idx: 0 }, owner: "opponent", card: forest },
			]);
		});
	});

	it("a retired spell (EFX-069) flies from its zone to its owner's graveyard like a zoned destroy", () => {
		const sword = card("iron_sword");
		const before = view({}, { spells: [null, { card: sword, equip_to: -1 }, null] });
		const step: Step = {
			entries: [ev(1, { type: "retire", player: 1, card: sword, zone: "1" })],
			view: view({}, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([{ kind: "destroy", from: { row: "oppSpells", idx: 1 }, owner: "opponent", card: sword }]);
	});

	describe("foreign units (RUL-021)", () => {
		const thuy = card("knight");
		const foreignUnit = (): Unit => ({ ...unit("knight"), foreign: true });

		it("a destroyed foreign unit flies from its controller's row to its owner's graveyard", () => {
			// Seat 1 controls it on seat 1's row (opponent); its owner is seat 0 (me).
			const before = view({}, { field: [foreignUnit()] });
			const step: Step = { entries: [ev(1, { type: "destroy", player: 1, card: thuy, foreign: true })], view: view({}, {}), legal: [], before };
			expect(boardEffects(step, 0)).toEqual([{ kind: "destroy", from: { row: "oppField", idx: 0 }, owner: "me", card: thuy }]);
		});

		it("a sacrificed foreign unit goes to its owner's graveyard too", () => {
			const before = view({ field: [foreignUnit()] }, {});
			const step: Step = { entries: [ev(1, { type: "sacrifice", player: 0, card: thuy, slot: 0, foreign: true })], view: view({}, {}), legal: [], before };
			expect(boardEffects(step, 0)).toEqual([{ kind: "destroy", from: { row: "myField", idx: 0 }, owner: "opponent", card: thuy }]);
		});

		it("a returned foreign unit leaves the controller's row and flies to its owner's hand", () => {
			const before = view({}, { field: [foreignUnit()] });
			const step: Step = { entries: [ev(1, { type: "return", player: 0, card: thuy, slot: 0, hand_idx: 1, foreign: true })], view: view({}, {}), legal: [], before };
			expect(boardEffects(step, 0)).toEqual([{ kind: "return", owner: "me", from: { row: "oppField", idx: 0 }, card: thuy, handIdx: 1 }]);
		});
	});

	it("a direct attack arrows to the opponent's HP and hits it by the damage amount", () => {
		const before = view({ field: [unit("wolf_pup"), unit("knight")] }, {});
		const step: Step = {
			entries: [ev(1, { card: card("knight"), detail: "direct" }), ev(2, { type: "damage", player: 1, amount: 5 })],
			view: view({ field: [unit("wolf_pup"), unit("knight")] }, { hp: 25 }),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "arrow", from: { row: "myField", idx: 1 }, to: "hp-opp" },
			{ kind: "hit", at: "hp-opp", amount: 5 },
		]);
	});

	it("a heal rises on the owner's HP box, either seat", () => {
		const before = view({}, {});
		const step: Step = {
			entries: [ev(1, { type: "heal", player: 1, amount: 3, card: card("knight") }), ev(2, { type: "heal", player: 0, amount: 2, card: card("knight") })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "heal", at: "hp-opp", amount: 3 },
			{ kind: "heal", at: "hp-me", amount: 2 },
		]);
	});

	it("an attack on a monster arrows to its slot and hits that slot", () => {
		const before = view({ field: [unit("knight")] }, { field: [unit("wolf_pup"), unit("archer")] });
		const step: Step = {
			entries: [ev(1, { card: card("knight"), target: card("archer") })],
			view: before,
			legal: [],
			before,
		};
		const effects = boardEffects(step, 0);
		expect(effects).toContainEqual({ kind: "arrow", from: { row: "myField", idx: 0 }, to: { row: "oppField", idx: 1 } });
		expect(effects).toContainEqual(expect.objectContaining({ kind: "hit", at: { row: "oppField", idx: 1 } }));
	});

	it("Claude's attack on your monster points from its field to yours", () => {
		const before = view({ field: [unit("wolf_pup")] }, { field: [unit("shield_bearer"), unit("archer")] });
		const step: Step = {
			entries: [ev(1, { player: 1, card: card("archer"), target: card("wolf_pup") })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)[0]).toEqual({ kind: "arrow", from: { row: "oppField", idx: 1 }, to: { row: "myField", idx: 0 } });
	});

	it("a Bất tử save marks the saved slot; a Thu hồi return flies the card from its slot", () => {
		const before = view({ field: [unit("knight")] }, { field: [null, null, unit("archer")] });
		const step: Step = {
			entries: [
				ev(1, { type: "protect", player: 1, card: card("archer"), slot: 2 }),
				ev(2, { type: "return", player: 0, card: card("knight"), slot: 0 }),
			],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "protect", at: { row: "oppField", idx: 2 } },
			{ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight") },
		]);
	});
	it("a Thu hồi to the deck flies to the deck pile then shuffles; a token vanishes without a flight (EFX-073)", () => {
		const before = view({ field: [unit("knight")] }, { field: [] });
		const base = { view: before, legal: [], before };
		const deck: Step = {
			...base,
			entries: [ev(1, { type: "return", player: 0, card: card("knight"), slot: 0, detail: "deck" }), ev(2, { type: "shuffle", player: 0 })],
		};
		expect(boardEffects(deck, 0)).toEqual([
			{ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight"), to: "deck" },
			{ kind: "shuffle", owner: "me" },
		]);
		const token: Step = { ...base, entries: [ev(1, { type: "return", player: 0, card: card("knight"), slot: 0, detail: "token" })] };
		expect(boardEffects(token, 0)).toEqual([]);
	});
	it("a search flies into the hand like a draw, face up for both seats; a mill flies nothing (EFX-055)", () => {
		const before = view({ field: [] }, { field: [] });
		const step: Step = {
			entries: [
				ev(1, { type: "search", player: 1, card: card("archer") }),
				ev(2, { type: "mill", player: 0, card: card("knight") }),
				ev(3, { type: "search", player: 0, card: card("knight") }),
			],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "draw", owner: "opponent", card: card("archer") },
			{ kind: "draw", owner: "me", card: card("knight") },
		]);
	});
	it("a search carries its hand_idx, sent to its owner only (EFX-021 precedent)", () => {
		const before = view({ field: [] }, { field: [] });
		const step: Step = { entries: [ev(1, { type: "search", player: 0, card: card("knight"), hand_idx: 1 })], view: before, legal: [], before };
		expect(boardEffects(step, 0)).toEqual([{ kind: "draw", owner: "me", card: card("knight"), handIdx: 1 }]);
	});
	it("a created card flies into the hand like a search, at its hand_idx (EFX-065)", () => {
		const before = view({ field: [] }, { field: [] });
		const step: Step = {
			entries: [ev(1, { type: "create", player: 0, card: card("knight"), hand_idx: 2 }), ev(2, { type: "create", player: 1, card: card("archer") })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "draw", owner: "me", card: card("knight"), handIdx: 2 },
			{ kind: "draw", owner: "opponent", card: card("archer"), handIdx: undefined },
		]);
	});
	it("an Arcane Ward save marks the warded slot (EFX-055)", () => {
		const before = view({ field: [unit("knight")] }, { field: [null, unit("archer")] });
		const step: Step = {
			entries: [ev(1, { type: "ward", player: 1, card: card("archer"), slot: 1 }), ev(2, { type: "ward", player: 0, card: card("knight"), slot: 0 })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "ward", at: { row: "oppField", idx: 1 } },
			{ kind: "ward", at: { row: "myField", idx: 0 } },
		]);
	});
	it("a damage ward has no card or slot and plays nothing; a turn ward still yields its ward effect entry", () => {
		const before = view({ field: [unit("knight")] }, { field: [] });
		const step: Step = {
			entries: [ev(1, { type: "ward", player: 0, amount: 4, detail: "damage" }), ev(2, { type: "ward", player: 0, card: card("knight"), slot: 0, detail: "turn" })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([{ kind: "ward", at: { row: "myField", idx: 0 } }]);
	});
	it("a return carries the hand index its owner was told; without it the field is absent", () => {
		const before = view({ field: [unit("knight")] }, { field: [] });
		const make = (extra: Partial<GameEvent>): Step => ({
			entries: [ev(1, { type: "return", player: 0, card: card("knight"), slot: 0, ...extra })],
			view: before,
			legal: [],
			before,
		});
		expect(boardEffects(make({ hand_idx: 0 }), 0)).toEqual([{ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight"), handIdx: 0 }]);
		expect(boardEffects(make({}), 0)[0]).toMatchObject({ kind: "return", handIdx: undefined });
	});
	it("mutual destroy resolves both slots from before", () => {
		const before = view({ field: [unit("wolf_pup"), unit("knight")] }, { field: [unit("archer"), unit("wolf_pup")] });
		const step: Step = {
			entries: [
				ev(1, { card: card("wolf_pup"), target: card("wolf_pup") }),
				ev(2, { type: "destroy", player: 1, card: card("wolf_pup") }),
				ev(3, { type: "destroy", player: 0, card: card("wolf_pup") }),
			],
			view: view({ field: [unit("knight")], discard: [card("wolf_pup")] }, { field: [unit("archer")], discard: [card("wolf_pup")] }),
			legal: [],
			before,
		};
		const destroys = boardEffects(step, 0).filter((effect) => effect.kind === "destroy");
		expect(destroys).toEqual([
			{ kind: "destroy", from: { row: "oppField", idx: 1 }, owner: "opponent", card: card("wolf_pup") },
			{ kind: "destroy", from: { row: "myField", idx: 0 }, owner: "me", card: card("wolf_pup") },
		]);
	});

	it("two destroyed cards with one id take two different slots", () => {
		const before = view({}, { field: [unit("wolf_pup"), unit("wolf_pup")] });
		const step: Step = {
			entries: [
				ev(1, { type: "destroy", player: 1, card: card("wolf_pup") }),
				ev(2, { type: "destroy", player: 1, card: card("wolf_pup") }),
			],
			view: view({}, { discard: [card("wolf_pup"), card("wolf_pup")] }),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0).map((effect) => (effect.kind === "destroy" ? effect.from.idx : -1))).toEqual([0, 1]);
	});

	it("opponent draw has no card face", () => {
		const before = view({}, {});
		// Even if a card leaked into the entry, the opponent's draw stays face down.
		const step: Step = { entries: [ev(1, { type: "draw", player: 1, card: card("archer") })], view: before, legal: [], before };
		expect(boardEffects(step, 0)).toEqual([{ kind: "draw", owner: "opponent", card: undefined }]);
	});

	it("your draw carries the drawn card", () => {
		const before = view({}, {});
		const step: Step = { entries: [ev(1, { type: "draw", player: 0, card: card("knight") })], view: before, legal: [], before };
		expect(boardEffects(step, 0)).toEqual([{ kind: "draw", owner: "me", card: card("knight") }]);
	});

	it("reads seats from `you`: seat 1 sees seat 0's draw as the opponent's", () => {
		const before = { ...view({}, {}), you: 1 as const };
		const step: Step = { entries: [ev(1, { type: "draw", player: 0 })], view: before, legal: [], before };
		expect(boardEffects(step, 1)).toEqual([{ kind: "draw", owner: "opponent", card: undefined }]);
	});

	it("a shuffle shakes that seat's deck", () => {
		const before = view({}, {});
		const step: Step = { entries: [ev(1, { type: "shuffle", player: 1 })], view: before, legal: [], before };
		expect(boardEffects(step, 0)).toEqual([{ kind: "shuffle", owner: "opponent" }]);
	});

	it("a deck summon then its shuffle keep the log order", () => {
		const before = view({}, {});
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("knight"), detail: "attack", slot: 0 }), ev(2, { type: "shuffle", player: 0 })],
			view: view({ field: [unit("knight"), null, null] }, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0).map((effect) => effect.kind)).toEqual(["summon", "shuffle"]);
	});

	it("an opening deal keeps one draw per card, in order", () => {
		const before = view({}, {});
		const entries = [0, 1, 0, 1, 0, 1].map((player, index) => ev(index + 1, { type: "draw", player: player as 0 | 1 }));
		const step: Step = { entries, view: before, legal: [], before };
		expect(boardEffects(step, 0).map((effect) => (effect.kind === "draw" ? effect.owner : effect.kind))).toEqual([
			"me",
			"opponent",
			"me",
			"opponent",
			"me",
			"opponent",
		]);
	});

	it("a step without `before` animates nothing", () => {
		const step: Step = { entries: [ev(1, { type: "draw", player: 0, card: card("knight") })], view: view({}, {}), legal: [] };
		expect(boardEffects(step, 0)).toEqual([]);
	});

	it("your summon flies from its hand position", () => {
		const before = view({ hand: [card("archer"), card("knight"), card("wolf_pup")], field: [unit("shield_bearer"), null, null] }, {});
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("knight"), detail: "attack", slot: 1 })],
			view: view({ hand: [card("archer"), card("wolf_pup")], field: [unit("shield_bearer"), unit("knight"), null] }, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "summon", owner: "me", to: { row: "myField", idx: 1 }, card: card("knight"), handIdx: 1, handCount: 3 },
		]);
	});

	it("an effect summon from the deck flies from the deck, even with the same card in hand", () => {
		const before = view({ hand: [card("archer"), card("knight")], field: [null, null, null] }, {});
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("knight"), detail: "attack", slot: 0, from: "deck" })],
			view: view({ hand: [card("archer"), card("knight")], field: [unit("knight"), null, null] }, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "summon", owner: "me", to: { row: "myField", idx: 0 }, card: card("knight"), from: "deck" },
		]);
	});

	it("an effect summon from the graveyard flies from the graveyard", () => {
		const before = view({ hand: [card("archer")], field: [null, null, null] }, {});
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("knight"), detail: "attack", slot: 0, from: "grave" })],
			view: view({ hand: [card("archer")], field: [unit("knight"), null, null] }, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([{ kind: "summon", owner: "me", to: { row: "myField", idx: 0 }, card: card("knight"), from: "grave" }]);
	});

	it("claude's effect summon from the deck flies from its deck", () => {
		const before = view({}, {});
		const step: Step = { entries: [ev(1, { type: "summon", player: 1, card: card("archer"), slot: 1, from: "deck" })], view: before, legal: [], before };
		expect(boardEffects(step, 0)).toEqual([{ kind: "summon", owner: "opponent", to: { row: "oppField", idx: 1 }, card: card("archer"), from: "deck" }]);
	});

	it("claude summon starts face down from its hand", () => {
		const before = view({}, { hand_count: 4, field: [null, null, null] });
		const step: Step = {
			entries: [ev(1, { type: "summon", player: 1, card: card("archer"), detail: "defense", slot: 0 })],
			view: view({}, { hand_count: 3, field: [unit("archer"), null, null] }),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([{ kind: "summon", owner: "opponent", to: { row: "oppField", idx: 0 }, card: card("archer") }]);
	});

	it("summon lands in the event slot", () => {
		// The event names the slot; the views are never diffed for it. Here the after view does not
		// even hold the card (a later state), and an empty slot left of it is skipped.
		const before = view({}, { field: [null, unit("wolf_pup"), null] });
		const step: Step = {
			entries: [ev(1, { type: "summon", player: 1, card: card("wolf_pup"), slot: 2 })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([{ kind: "summon", owner: "opponent", to: { row: "oppField", idx: 2 }, card: card("wolf_pup") }]);
	});

	it("duplicate ids keep their hand position", () => {
		const before = view({ hand: [card("wolf_pup")], field: [unit("wolf_pup"), null, null] }, {});
		const step: Step = {
			entries: [ev(1, { type: "summon", card: card("wolf_pup"), slot: 2 })],
			view: view({ hand: [], field: [unit("wolf_pup"), null, unit("wolf_pup")] }, {}),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([expect.objectContaining({ kind: "summon", to: { row: "myField", idx: 2 }, handIdx: 0, handCount: 1 })]);
	});

	it("a summon without `before` animates nothing", () => {
		const step: Step = { entries: [ev(1, { type: "summon", card: card("knight"), slot: 0 })], view: view({ field: [unit("knight")] }, {}), legal: [] };
		expect(boardEffects(step, 0)).toEqual([]);
	});

	it("a summon without a slot flies nowhere", () => {
		const before = view({ hand: [card("knight")] }, {});
		const step: Step = { entries: [ev(1, { type: "summon", card: card("knight") })], view: view({ field: [unit("knight")] }, {}), legal: [], before };
		expect(boardEffects(step, 0)).toEqual([]);
	});

	it("attack and destroy find units across empty slots", () => {
		const before = view({ field: [null, unit("knight"), null] }, { field: [null, null, unit("archer")] });
		const step: Step = {
			entries: [ev(1, { card: card("knight"), target: card("archer") }), ev(2, { type: "destroy", player: 1, card: card("archer") })],
			view: view({ field: [null, unit("knight"), null] }, { field: [null, null, null], discard: [card("archer")] }),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "arrow", from: { row: "myField", idx: 1 }, to: { row: "oppField", idx: 2 } },
			{ kind: "hit", at: { row: "oppField", idx: 2 }, amount: 0 },
			{ kind: "destroy", from: { row: "oppField", idx: 2 }, owner: "opponent", card: card("archer") },
		]);
	});

	it("a card missing from the previous view draws no arrow, hit or flight", () => {
		const before = view({}, {});
		const step: Step = {
			entries: [ev(1, { card: card("knight"), target: card("archer") }), ev(2, { type: "destroy", player: 1, card: card("archer") })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([]);
	});

	it("a sacrifice flies the card to the graveyard from its slot, and a self-destruct adds nothing of its own", () => {
		const before = view({ field: [unit("wolf_pup"), unit("knight")] }, { field: [unit("archer")] });
		const step: Step = {
			entries: [
				ev(1, { type: "sacrifice", player: 0, card: card("knight"), slot: 1 }),
				ev(2, { type: "self_destruct", player: 1, card: card("archer"), detail: "after_attack" }),
				ev(3, { type: "destroy", player: 1, card: card("archer") }),
			],
			view: view({ field: [unit("wolf_pup"), null] }, { field: [null] }),
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "destroy", from: { row: "myField", idx: 1 }, owner: "me", card: card("knight") },
			{ kind: "destroy", from: { row: "oppField", idx: 0 }, owner: "opponent", card: card("archer") },
		]);
	});
});

describe("handArrivals", () => {
	it("maps your draws onto the last cards of your hand, staggered by every draw before them", () => {
		// Opening deal: you, Claude, you, Claude; your hand ends with those 2 cards.
		const effects: BoardEffect[] = [
			{ kind: "draw", owner: "me", card: card("knight") },
			{ kind: "draw", owner: "opponent" },
			{ kind: "draw", owner: "me", card: card("slime") },
			{ kind: "draw", owner: "opponent" },
		];
		expect(handArrivals(effects, 2)).toEqual([
			{ idx: 0, delay: 0 },
			{ idx: 1, delay: 2 * DRAW_STAGGER_MS },
		]);
	});

	it("a graveyard card shuffled into the deck flies from the graveyard pile to the deck pile (EFX-066)", () => {
		const before = view({ field: [] }, { field: [] });
		const step: Step = {
			entries: [ev(1, { type: "grave_to_deck", player: 1, card: card("archer") }), ev(2, { type: "shuffle", player: 1 })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "graveToDeck", owner: "opponent", card: card("archer") },
			{ kind: "shuffle", owner: "opponent" },
		]);
		const flight: BoardEffect = { kind: "graveToDeck", owner: "me", card: card("archer") };
		expect(handArrivals([flight], 3)).toEqual([]);
	});
	it("a graveyard card taken into the hand arrives like a searched one, at its hand_idx (EFX-092)", () => {
		const before = view({ field: [] }, { field: [] });
		const step: Step = {
			entries: [ev(1, { type: "grave_to_hand", player: 1, card: card("archer") }), ev(2, { type: "grave_to_hand", player: 0, card: card("slime"), hand_idx: 1 })],
			view: before,
			legal: [],
			before,
		};
		expect(boardEffects(step, 0)).toEqual([
			{ kind: "draw", owner: "opponent", card: card("archer"), handIdx: undefined, from: "grave" },
			{ kind: "draw", owner: "me", card: card("slime"), handIdx: 1, from: "grave" },
		]);
		// still a hand arrival
		expect(handArrivals([{ kind: "draw", owner: "me", card: card("slime"), handIdx: 1, from: "grave" }], 3)).toEqual([{ idx: 1, delay: 0 }]);
	});

	it("leaves the cards already in your hand alone", () => {
		expect(handArrivals([{ kind: "draw", owner: "me", card: card("knight") }], 4)).toEqual([{ idx: 3, delay: 0 }]);
	});

	it("counts a Thu hồi return as a card arriving in the hand", () => {
		const back: BoardEffect = { kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight") };
		expect(handArrivals([back], 3)).toEqual([{ idx: 2, delay: 0 }]);
		expect(drawDelays([{ ...back, owner: "opponent" }], "opponent")).toEqual([0]);
	});

	it("does not count a Thu hồi to the deck as a hand arrival (EFX-073)", () => {
		const toDeck: BoardEffect = { kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight"), to: "deck" };
		expect(handArrivals([toDeck], 3)).toEqual([]);
		expect(drawDelays([toDeck], "me")).toEqual([]);
	});

	it("is empty without a draw of yours", () => {
		expect(handArrivals([{ kind: "draw", owner: "opponent" }, { kind: "shuffle", owner: "me" }], 3)).toEqual([]);
	});
});

describe("handArrivals with a Thu hồi at a hand index", () => {
	const back = (handIdx?: number): BoardEffect => ({ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight"), handIdx });
	const draw = (id: string): BoardEffect => ({ kind: "draw", owner: "me", card: card(id) });

	it("lands a return at hand_idx 0 in a hand of 3", () => {
		expect(handArrivals([back(0)], 3)).toEqual([{ idx: 0, delay: 0 }]);
	});

	it("shifts an earlier drawn card right when the return goes in before it", () => {
		const effects = [draw("slime"), back(1)];
		// Hand of 4 after the step: 2 old cards, then the draw at 2, the return inserted at 1 pushes it to 3.
		expect(handArrivals(effects, 4)).toEqual([
			{ idx: 3, delay: 0 },
			{ idx: 1, delay: 0 },
		]);
		const indexes = arrivalIndexes(effects, 4);
		expect(indexes.get(effects[0])).toBe(3);
		expect(indexes.get(effects[1])).toBe(1);
	});

	it("keeps a drawn card in place when the return goes in after it", () => {
		const effects = [draw("slime"), back(3)];
		expect(handArrivals(effects, 4).map((arrival) => arrival.idx)).toEqual([2, 3]);
	});

	it("gives two copies of one id in a step two different indexes", () => {
		const effects = [back(0), back(0)];
		const indexes = arrivalIndexes(effects, 3);
		expect(new Set(indexes.values()).size).toBe(2);
		expect([...indexes.values()].sort()).toEqual([0, 1]);
	});

	it("treats a missing hand_idx as the end of the hand", () => {
		expect(handArrivals([draw("slime"), back()], 4).map((arrival) => arrival.idx)).toEqual([2, 3]);
	});

	it("keeps the draw stagger on the draw and zero on the return", () => {
		const effects: BoardEffect[] = [{ kind: "draw", owner: "opponent" }, draw("slime"), back(0)];
		expect(drawDelays(effects, "me")).toEqual([DRAW_STAGGER_MS, 0]);
		expect(handArrivals(effects, 3)).toEqual([
			{ idx: 2, delay: DRAW_STAGGER_MS },
			{ idx: 0, delay: 0 },
		]);
	});

	it("lands a searched card at its hand_idx like a return, keeping the draw stagger (EFX-021 precedent)", () => {
		const searched: BoardEffect = { kind: "draw", owner: "me", card: card("knight"), handIdx: 0 };
		expect(handArrivals([searched], 3)).toEqual([{ idx: 0, delay: 0 }]);
		const effects: BoardEffect[] = [draw("slime"), { ...searched, handIdx: 1 }];
		// Hand of 4 after the step: the plain draw takes 2, the search inserted at 1 pushes it to 3.
		expect(handArrivals(effects, 4)).toEqual([
			{ idx: 3, delay: 0 },
			{ idx: 1, delay: DRAW_STAGGER_MS },
		]);
	});

	it("walks three arrivals in one step: draw, return at 0, return at 1", () => {
		const effects = [draw("slime"), back(0), back(1)];
		// Hand of 5 after the step (2 old cards): draw -> 2; return@0 shifts it to 3; return@1 shifts draw to 4, return@0 stays.
		expect(handArrivals(effects, 5)).toEqual([
			{ idx: 4, delay: 0 },
			{ idx: 0, delay: 0 },
			{ idx: 1, delay: 0 },
		]);
	});
});
