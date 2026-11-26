import type {
  Action,
  ActionType,
  GameEvent,
  PlayerId,
  PlayerView,
  Scenario,
  SideView,
  SpellSlot,
  Stance,
  Unit,
} from "@/types";
import { CATALOG, card } from "./cards";

function act(id: string, type: ActionType, over: Partial<Action> = {}): Action {
  return {
    id,
    type,
    hand_idx: -1,
    field_idx: -1,
    attacker_idx: -1,
    target_idx: -1,
    grave_idx: -1,
    direct: false,
    stance: "",
    ...over,
  };
}

function unit(id: string, stance: Stance, over: Partial<Unit> = {}): Unit {
  return {
    card: card(id),
    stance,
    summoned_turn: 1,
    attacked: false,
    stance_changed: false,
    ...over,
  };
}

function side(over: Partial<SideView> = {}): SideView {
  return { hp: 30, deck_count: 24, hand_count: 3, discard: [], ...over, field: slots(...(over.field ?? [])), spells: spellSlots(...(over.spells ?? [])) };
}

function view(over: Partial<PlayerView> & { me: SideView; opponent: SideView }): PlayerView {
  // Without a decision, the actor is whoever's turn it is.
  return { you: 0, turn: 3, current: 0, phase: "main1", over: false, ...over, actor: over.actor ?? over.current ?? 0 };
}

function ev(seq: number, over: Partial<GameEvent>): GameEvent {
  return { seq, turn: 1, player: 0, type: "turn_start", ...over };
}

const hand3 = ["goblin_scout", "knight", "long_name_hero"].map((id) => card(id));
const hand6 = [
  "goblin_scout",
  "slime",
  "knight",
  "dragon_whelp",
  "legendary_dragon",
  "long_name_hero",
].map((id) => card(id));

const baseLog: GameEvent[] = [
  ev(1, { type: "game_start" }),
  ev(2, { type: "first_player", player: 0 }),
  ev(3, { type: "summon", card: card("wolf_pup") }),
  ev(4, { turn: 2, type: "summon", player: 1, card: card("shield_bearer"), reason: "Phòng thủ chắc trước đã." }),
];

/** Monster slots per side in the default ruleset (engine `Ruleset.MaxField`). */
export const MAX_FIELD = 3;

/**
 * A side's fixed field as the server sends it: exactly `MAX_FIELD` slots, the index is the slot
 * id and `null` is an empty slot. Units fill slots from 0; pass `null` to leave a gap.
 */
export function slots(...units: (Unit | null)[]): (Unit | null)[] {
  return Array.from({ length: Math.max(MAX_FIELD, units.length) }, (_, index) => units[index] ?? null);
}

/** Phép/Bẫy slots per side (engine `Ruleset.SpellSlots`). */
export const MAX_SPELLS = 3;

/** A side's Phép/Bẫy row as the server sends it: exactly `MAX_SPELLS` zones, `null` an empty one. */
export function spellSlots(...cards: (SpellSlot | null)[]): (SpellSlot | null)[] {
  return Array.from({ length: Math.max(MAX_SPELLS, cards.length) }, (_, index) => cards[index] ?? null);
}

/** A copy of `field` with `slot` set to `unit` (`null` empties it); nothing else moves. */
export function withSlot(field: (Unit | null)[], slot: number, unit: Unit | null): (Unit | null)[] {
  return field.map((current, index) => (index === slot ? unit : current));
}
/** Hand limit checked in the end phase (engine `Ruleset.MaxHand`). */
const MAX_HAND = 5;

/**
 * The complete legal list for the seat to act, mirroring internal/engine/actions.go
 * (`LegalActions`, `mainActions`, `attackActions`, `discardActions`, `choiceActions`), so no
 * fixture shows a partial `legal`. Empty when the game is over or this seat is not the actor;
 * only the decision's `choose` actions while one is open.
 */
export function legalFor(v: PlayerView, summoned = false): Action[] {
  if (v.over || v.actor !== v.you) return [];
  if (v.decision) return v.decision.options.map((option) => act(`choose:${option.id}`, "choose"));
  const { me, opponent } = v;
  const hand = me.hand ?? [];
  const acts: Action[] = [];
  switch (v.phase) {
    case "setup":
      // Only the coin-toss winner (the actor) chooses the order (engine `LegalActions` in setup).
      return [act("order:first", "order"), act("order:second", "order")];
    case "main1":
    case "main2": {
      // Summons: one per hand card, empty slot and stance, in that order (engine `mainActions`).
      const free = me.field.flatMap((u, i) => (u === null ? [i] : []));
      if (!summoned) {
        hand.forEach((c, h) => {
          if (c.type === "spell") return;
          for (const slot of free) {
            for (const stance of ["attack", "defense"] as const) {
              acts.push(act(`summon:${h}:${slot}:${stance}`, "summon", { hand_idx: h, field_idx: slot, stance }));
            }
          }
        });
      }
      me.field.forEach((u, i) => {
        if (!u || u.stance_changed || u.attacked || u.summoned_turn === v.turn) return;
        acts.push(act(`stance:${i}`, "change_stance", { field_idx: i }));
      });
      // Casts: an instant or environment spell is "cast:<h>"; an equip one per own monster while a
      // Phép/Bẫy zone is free (engine `castActions` / `fieldCastActions`). Spells are never summoned.
      const spellFree = me.spells.some((zone) => zone === null);
      hand.forEach((c, h) => {
        if (c.type !== "spell") return;
        // Gió lốc's `can_cast`: some Phép/Bẫy or environment card is on either field.
        if (c.id === "gust" && ![me, opponent].some((zoneSide) => zoneSide.env || zoneSide.spells.some(Boolean))) return;
        if (c.spell !== "equip") {
          acts.push(act(`cast:${h}`, "cast", { hand_idx: h }));
          return;
        }
        if (!spellFree) return;
        me.field.forEach((u, slot) => {
          if (u) acts.push(act(`cast:${h}:${slot}`, "cast", { hand_idx: h, field_idx: slot }));
        });
      });
      if (v.phase === "main1" && v.turn > 1) acts.push(act("to_battle", "to_battle"));
      break;
    }
    case "battle": {
      const direct = opponent.field.every((u) => u === null);
      me.field.forEach((u, i) => {
        // Default ruleset: a unit summoned this turn may attack (turn 1 has no battle).
        if (!u || u.stance !== "attack" || u.attacked) return;
        if (direct) {
          acts.push(act(`attack:${i}:direct`, "attack", { attacker_idx: i, direct: true }));
          return;
        }
        opponent.field.forEach((target, j) => {
          if (!target) return;
          acts.push(act(`attack:${i}:${j}`, "attack", { attacker_idx: i, target_idx: j }));
        });
      });
      acts.push(act("end_battle", "end_battle"));
      break;
    }
    case "end":
      // The end phase only waits on you while the hand is over the limit.
      if (hand.length <= MAX_HAND) return [];
      return hand.map((_, h) => act(`discard:${h}`, "discard", { hand_idx: h }));
    default:
      return [];
  }
  acts.push(act("end_turn", "end_turn"));
  return acts;
}

const myField = [unit("wolf_pup", "attack"), unit("stone_golem", "defense")];
const foeField = [unit("shield_bearer", "defense"), unit("archer", "attack")];

function make(name: string, v: PlayerView, extra: Partial<Scenario> = {}): Scenario {
  return {
    name,
    view: v,
    legal: legalFor(v, extra.summoned),
    log: baseLog,
    catalog: CATALOG,
    agent: { state: "running", exit_code: 0 },
    agentItems: [
      { kind: "init", text: "claude" },
      { kind: "thinking" },
      { kind: "text", text: "Đối thủ có Shield Bearer, mình giữ thế phòng thủ." },
      { kind: "tool_use", tool: "mcp__cardfight__play", input: { action_id: "end_turn", reason: "Chưa có đòn lợi." } },
    ],
    ...extra,
  };
}

/** Claude's turn 4 up to its draw; the draw is hidden from you (no `card`). */
const claudeTurn4: GameEvent[] = [
  ...baseLog,
  ev(5, { turn: 3, type: "end_turn" }),
  ev(6, { turn: 4, player: 1, type: "turn_start" }),
  ev(7, { turn: 4, player: 1, type: "draw" }),
];

export const SCENARIOS: Record<
  | "myMain1"
  | "myBattle"
  | "myBattleDirect"
  | "myEndDiscard"
  | "claudeTurnAttack"
  | "claudeTurnDirect"
  | "gameOverWin"
  | "gameOverLose"
  | "agentStopped"
  | "fieldFull"
  | "fieldEmpty"
  | "fieldGap",
  Scenario
> = {
  myMain1: make(
    "Lượt của bạn - Main 1",
    view({
      me: side({
        hand: hand3,
        hand_count: 3,
        // The golem already changed stance this turn, so it has no legal action.
        field: [unit("wolf_pup", "attack"), unit("stone_golem", "defense", { stance_changed: true })],
      }),
      opponent: side({ field: [unit("shield_bearer", "defense")] }),
    }),
  ),
  myBattle: make(
    "Lượt của bạn - Chiến đấu",
    view({
      phase: "battle",
      me: side({ hand: hand3, field: myField }),
      opponent: side({ field: foeField }),
    }),
  ),
  myBattleDirect: make(
    "Lượt của bạn - đánh trực tiếp",
    view({
      phase: "battle",
      me: side({ hand: hand3, field: myField }),
      opponent: side({ hp: 18, field: [], discard: [card("shield_bearer")] }),
    }),
  ),
  myEndDiscard: make(
    "Cuối lượt - phải bỏ bài",
    view({
      turn: 3,
      phase: "end",
      me: side({ hand: hand6, hand_count: 6, field: myField }),
      opponent: side({ field: foeField }),
    }),
  ),
  claudeTurnAttack: make(
    "Lượt của Claude - đang tấn công",
    view({
      turn: 4,
      current: 1,
      phase: "battle",
      me: side({ hand: hand3, field: myField }),
      opponent: side({ field: foeField, hand_count: 4 }),
    }),
    {
      log: [
        ...claudeTurn4,
        ev(8, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("wolf_pup"), reason: "Archer mạnh hơn Wolf Pup." }),
        // e.player of a damage event is the victim.
        ev(9, { turn: 4, player: 0, type: "damage", amount: 2 }),
      ],
    },
  ),
  claudeTurnDirect: make(
    "Lượt của Claude - đánh trực tiếp",
    view({
      turn: 4,
      current: 1,
      phase: "battle",
      me: side({ hp: 26, hand: hand3, field: [], discard: [card("wolf_pup")] }),
      opponent: side({ field: foeField, hand_count: 4 }),
    }),
    {
      log: [
        ...claudeTurn4,
        ev(8, { turn: 4, player: 1, type: "attack", card: card("archer"), reason: "Sân bạn trống, đánh thẳng." }),
        ev(9, { turn: 4, player: 0, type: "damage", amount: 4 }),
      ],
    },
  ),
  gameOverWin: make(
    "Kết thúc - bạn thắng",
    view({
      turn: 7,
      over: true,
      winner: 0,
      me: side({ hp: 12, hand: hand3, field: myField }),
      opponent: side({ hp: 0, field: [] }),
    }),
    { agent: { state: "done", exit_code: 0 } },
  ),
  gameOverLose: make(
    "Kết thúc - bạn thua",
    view({
      turn: 8,
      current: 1,
      over: true,
      winner: 1,
      me: side({ hp: 0, hand: hand3, field: [] }),
      opponent: side({ hp: 9, field: foeField }),
    }),
    { agent: { state: "done", exit_code: 0 } },
  ),
  agentStopped: make(
    "Agent đã dừng",
    view({
      turn: 6,
      current: 1,
      phase: "main1",
      me: side({ hand: hand3, field: myField }),
      opponent: side({ field: foeField }),
    }),
    {
      agent: {
        state: "stopped",
        exit_code: 1,
        stderr_tail: "Error: MCP server cardfight disconnected\n    at StreamableHTTPClientTransport.send\nclaude exited with status 1",
      },
      agentItems: [
        { kind: "init", text: "claude" },
        { kind: "result", text: "(dừng đột ngột)" },
      ],
    },
  ),
  fieldFull: make(
    "Sân đầy 3/3",
    view({
      me: side({
        hand: hand3,
        field: [unit("wolf_pup", "attack"), unit("stone_golem", "defense"), unit("knight", "attack")],
      }),
      opponent: side({
        field: [unit("shield_bearer", "defense"), unit("archer", "attack"), unit("dragon_whelp", "attack")],
      }),
    }),
  ),
  fieldEmpty: make(
    "Sân trống - lượt 1",
    view({
      turn: 1,
      phase: "main1",
      me: side({ hand: hand3 }),
      opponent: side({ hand_count: 3 }),
    }),
    { log: [ev(1, { type: "game_start" }), ev(2, { type: "first_player", player: 0 })] },
  ),
  // Slots keep their place: a destroyed unit leaves a gap and nothing shifts.
  fieldGap: make(
    "Sân có ô trống xen giữa",
    view({
      me: side({ hand: hand3, field: [null, unit("wolf_pup", "attack"), null] }),
      opponent: side({ field: [unit("shield_bearer", "defense"), null, unit("archer", "attack")] }),
    }),
  ),
};

/**
 * A match fresh from `engine.New`, still in the setup phase: decks shuffled, the coin tossed for
 * `winner`, no hand dealt. `log` is what the snapshot carries.
 */
export function setupMatch(winner: PlayerId): { view: PlayerView; log: GameEvent[] } {
  return {
    view: view({
      turn: 0,
      phase: "setup",
      current: winner,
      me: side({ deck_count: 30, hand_count: 0, hand: [] }),
      opponent: side({ deck_count: 30, hand_count: 0 }),
    }),
    log: [
      ev(1, { turn: 0, type: "game_start", player: winner }),
      ev(2, { turn: 0, type: "shuffle", player: 0 }),
      ev(3, { turn: 0, type: "shuffle", player: 1 }),
      ev(4, { turn: 0, type: "coin_toss", player: winner }),
      ev(5, { turn: 0, type: "phase_start", player: winner, detail: "setup" }),
    ],
  };
}

/** The step the server sends once `chooser` played `order:<order>`: the deal, then turn 1 for the first player. */
export function orderStep(chooser: PlayerId, order: "first" | "second"): { entries: GameEvent[]; view: PlayerView } {
  const first = (order === "first" ? chooser : 1 - chooser) as PlayerId;
  const second = (1 - first) as PlayerId;
  const myCards = [...hand3];
  const entries: GameEvent[] = [
    ev(6, { type: "order", player: chooser, detail: order }),
    ev(7, { type: "first_player", player: first }),
    ...[first, second, first, second, first, second].map((player, index) =>
      ev(8 + index, { type: "draw", player, card: player === 0 ? myCards.shift() : undefined }),
    ),
    ev(14, { type: "turn_start", player: first }),
    ev(15, { type: "phase_end", player: first, detail: "setup" }),
    ev(16, { type: "phase_start", player: first, detail: "draw" }),
    ev(17, { type: "phase_end", player: first, detail: "draw" }),
    ev(18, { type: "phase_start", player: first, detail: "main1" }),
  ];
  return {
    entries,
    view: view({ turn: 1, phase: "main1", current: first, me: side({ deck_count: 27, hand: hand3 }), opponent: side({ deck_count: 27, hand_count: 3 }) }),
  };
}
