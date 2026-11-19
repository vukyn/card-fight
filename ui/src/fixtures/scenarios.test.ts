import { describe, expect, it } from "vitest";
import { MAX_FIELD, SCENARIOS } from "./scenarios";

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

  it("main phase offers both summons for every hand card while a summon is still allowed", () => {
    for (const [name, s] of all) {
      const { view } = s;
      const myMain = !view.over && view.current === view.you && (view.phase === "main1" || view.phase === "main2");
      if (!myMain || s.summoned || view.me.field.length >= MAX_FIELD) continue;
      (view.me.hand ?? []).forEach((_, h) => {
        for (const stance of ["attack", "defense"]) {
          const found = s.legal.some((a) => a.type === "summon" && a.hand_idx === h && a.stance === stance);
          expect(found, `${name}: summon ${h} ${stance}`).toBe(true);
        }
      });
    }
  });

  it("every unit that may change stance has its stance action", () => {
    for (const [name, s] of all) {
      const { view } = s;
      const myMain = !view.over && view.current === view.you && (view.phase === "main1" || view.phase === "main2");
      if (!myMain) continue;
      view.me.field.forEach((u, i) => {
        const may = !u.stance_changed && !u.attacked && u.summoned_turn !== view.turn;
        expect(s.legal.some((a) => a.type === "change_stance" && a.field_idx === i), `${name}: stance ${i}`).toBe(may);
      });
    }
  });

  it("a direct attack is offered only against an empty field", () => {
    for (const [name, s] of all) {
      for (const a of s.legal.filter((action) => action.type === "attack")) {
        expect(a.direct, `${name}/${a.id}`).toBe(s.view.opponent.field.length === 0);
      }
    }
    expect(SCENARIOS.myBattleDirect.legal.some((a) => a.direct)).toBe(true);
  });

  it("nothing is legal outside your turn", () => {
    for (const [name, s] of all) {
      if (s.view.over || s.view.current !== s.view.you) expect(s.legal, name).toEqual([]);
    }
  });

  it("a hidden Claude draw is in some log", () => {
    const hidden = all.some(([, s]) => s.log.some((e) => e.type === "draw" && e.player !== s.view.you && !e.card));
    expect(hidden).toBe(true);
  });
});
