import { describe, expect, it } from "vitest";
import { SCENARIOS } from "./scenarios";

const all = Object.entries(SCENARIOS);

describe("duel fixtures", () => {
  it("every legal action refers to an existing card", () => {
    for (const [name, s] of all) {
      const { me, opponent } = s.view;
      for (const a of s.legal) {
        const where = `${name}/${a.id}`;
        if (a.type === "summon" || a.type === "discard") {
          expect(a.hand_idx, where).toBeGreaterThanOrEqual(0);
          expect(a.hand_idx, where).toBeLessThan(me.hand?.length ?? 0);
        }
        if (a.type === "change_stance") {
          expect(a.field_idx, where).toBeGreaterThanOrEqual(0);
          expect(a.field_idx, where).toBeLessThan(me.field.length);
        }
        if (a.type === "attack") {
          expect(a.attacker_idx, where).toBeLessThan(me.field.length);
          if (!a.direct) expect(a.target_idx, where).toBeLessThan(opponent.field.length);
        }
      }
    }
  });

  it("opponent hand is never revealed", () => {
    for (const [name, s] of all) expect(s.view.opponent.hand, name).toBeUndefined();
  });

  it("myEndDiscard requires discard only", () => {
    const s = SCENARIOS.myEndDiscard;
    expect(s.view.phase).toBe("end");
    expect(s.view.me.hand).toHaveLength(6);
    expect(s.legal.length).toBeGreaterThan(0);
    expect(s.legal.every((a) => a.type === "discard")).toBe(true);
  });

  it("turn 1 has no to_battle", () => {
    for (const [name, s] of all) {
      if (s.view.turn === 1) expect(s.legal.some((a) => a.type === "to_battle"), name).toBe(false);
    }
  });

  it("turn parity matches first player 0", () => {
    const acting = new Set(["summon", "attack", "change_stance", "to_battle", "end_battle", "end_turn", "discard"]);
    const seatOf = (turn: number) => (turn % 2 === 1 ? 0 : 1);
    for (const [name, s] of all) {
      expect(s.view.current, name).toBe(seatOf(s.view.turn));
      for (const e of s.log) {
        if (acting.has(e.type)) expect(e.player, `${name}#${e.seq}`).toBe(seatOf(e.turn));
      }
    }
  });
});
