import type {
  Action,
  ActionType,
  GameEvent,
  PlayerView,
  Scenario,
  SideView,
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
  return { hp: 30, deck_count: 24, hand_count: 3, field: [], discard: [], ...over };
}

function view(over: Partial<PlayerView> & { me: SideView; opponent: SideView }): PlayerView {
  return { you: 0, turn: 3, current: 0, phase: "main1", over: false, ...over };
}

function ev(seq: number, over: Partial<GameEvent>): GameEvent {
  return { seq, turn: 1, player: 0, type: "turn_start", ...over };
}

const hand3 = ["goblin_scout", "knight", "long_name_hero"].map(card);
const hand6 = [
  "goblin_scout",
  "slime",
  "knight",
  "dragon_whelp",
  "legendary_dragon",
  "long_name_hero",
].map(card);

const baseLog: GameEvent[] = [
  ev(1, { type: "game_start" }),
  ev(2, { type: "first_player", player: 0 }),
  ev(3, { type: "summon", card: card("wolf_pup") }),
  ev(4, { turn: 2, type: "summon", player: 1, card: card("shield_bearer"), reason: "Phòng thủ chắc trước đã." }),
];

const summonActs = [
  act("summon:0:attack", "summon", { hand_idx: 0, stance: "attack" }),
  act("summon:0:defense", "summon", { hand_idx: 0, stance: "defense" }),
  act("summon:1:attack", "summon", { hand_idx: 1, stance: "attack" }),
  act("summon:1:defense", "summon", { hand_idx: 1, stance: "defense" }),
];

const myField = [unit("wolf_pup", "attack"), unit("stone_golem", "defense")];
const foeField = [unit("shield_bearer", "defense"), unit("archer", "attack")];

function make(
  name: string,
  v: PlayerView,
  legal: Action[],
  extra: Partial<Scenario> = {},
): Scenario {
  return {
    name,
    view: v,
    legal,
    log: baseLog,
    catalog: CATALOG,
    agentStatus: "running",
    agentItems: [
      { kind: "init", text: "claude" },
      { kind: "thinking" },
      { kind: "text", text: "Đối thủ có Shield Bearer, mình giữ thế phòng thủ." },
      { kind: "tool_use", tool: "mcp__cardfight__play", input: { action_id: "end_turn", reason: "Chưa có đòn lợi." } },
    ],
    ...extra,
  };
}

export const SCENARIOS: Record<
  | "myMain1"
  | "myBattle"
  | "myEndDiscard"
  | "claudeTurnAttack"
  | "gameOverWin"
  | "gameOverLose"
  | "agentStopped"
  | "fieldFull"
  | "fieldEmpty",
  Scenario
> = {
  myMain1: make(
    "Lượt của bạn - Main 1",
    view({
      me: side({ hand: hand3, hand_count: 3, field: [unit("wolf_pup", "attack")] }),
      opponent: side({ field: [unit("shield_bearer", "defense")] }),
    }),
    [
      ...summonActs,
      act("stance:0", "change_stance", { field_idx: 0, stance: "defense" }),
      act("to_battle", "to_battle"),
      act("end_turn", "end_turn"),
    ],
  ),
  myBattle: make(
    "Lượt của bạn - Chiến đấu",
    view({
      phase: "battle",
      me: side({ hand: hand3, field: myField }),
      opponent: side({ field: foeField }),
    }),
    [
      act("attack:0:0", "attack", { attacker_idx: 0, target_idx: 0 }),
      act("attack:0:1", "attack", { attacker_idx: 0, target_idx: 1 }),
      act("end_battle", "end_battle"),
      act("end_turn", "end_turn"),
    ],
  ),
  myEndDiscard: make(
    "Cuối lượt - phải bỏ bài",
    view({
      turn: 3,
      phase: "end",
      me: side({ hand: hand6, hand_count: 6, field: myField }),
      opponent: side({ field: foeField }),
    }),
    hand6.map((_, i) => act(`discard:${i}`, "discard", { hand_idx: i })),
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
    [],
    {
      log: [
        ...baseLog,
        ev(5, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("wolf_pup"), reason: "Archer mạnh hơn Wolf Pup." }),
        ev(6, { turn: 4, player: 1, type: "damage", amount: 2, card: card("archer") }),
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
    [],
    { agentStatus: "done" },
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
    [],
    { agentStatus: "done" },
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
    [],
    {
      agentStatus: "stopped",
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
    [
      act("stance:0", "change_stance", { field_idx: 0, stance: "defense" }),
      act("stance:1", "change_stance", { field_idx: 1, stance: "attack" }),
      act("to_battle", "to_battle"),
      act("end_turn", "end_turn"),
    ],
  ),
  fieldEmpty: make(
    "Sân trống - lượt 1",
    view({
      turn: 1,
      phase: "main1",
      me: side({ hand: hand3 }),
      opponent: side({ hand_count: 3 }),
    }),
    [
      ...summonActs.slice(0, 2),
      act("summon:1:attack", "summon", { hand_idx: 1, stance: "attack" }),
      act("summon:1:defense", "summon", { hand_idx: 1, stance: "defense" }),
      act("end_turn", "end_turn"),
    ],
    { log: [ev(1, { type: "game_start" }), ev(2, { type: "first_player", player: 0 })] },
  ),
};
