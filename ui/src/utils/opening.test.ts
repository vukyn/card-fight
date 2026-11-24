import { describe, expect, it } from "vitest";
import type { GameEvent, PlayerView } from "@/types";
import { openingFrom } from "./opening";

const view = (you: 0 | 1) => ({ you }) as unknown as PlayerView;
const ev = (seq: number, type: string, player: 0 | 1, detail?: string): GameEvent => ({ seq, turn: 0, player, type, detail });

describe("openingFrom", () => {
	it("is undefined without a coin_toss in the log", () => {
		expect(openingFrom(view(0), [ev(1, "game_start", 0)])).toBeUndefined();
	});

	it("names the toss winner from your seat", () => {
		expect(openingFrom(view(0), [ev(1, "coin_toss", 0)])).toEqual({ winner: "me" });
		expect(openingFrom(view(0), [ev(1, "coin_toss", 1)])).toEqual({ winner: "opponent" });
		expect(openingFrom(view(1), [ev(1, "coin_toss", 1)])).toEqual({ winner: "me" });
	});

	it("fills the order once it is logged", () => {
		expect(openingFrom(view(0), [ev(1, "coin_toss", 1), ev(2, "order", 1, "second")])).toEqual({ winner: "opponent", order: "second" });
		expect(openingFrom(view(0), [ev(1, "coin_toss", 0), ev(2, "order", 0, "first")])).toEqual({ winner: "me", order: "first" });
	});
});
