// Mirrors the JSON the Go server sends (internal/engine, internal/match, internal/agent).

export type PlayerId = 0 | 1;
export type Stance = "attack" | "defense";
export type Phase = "draw" | "main1" | "battle" | "main2" | "end";

export interface Card {
  id: string;
  name: string;
  atk: number;
  def: number;
}

/** Catalog entry from GET /api/cards. */
export interface CardInfo extends Card {
  /** Ready-to-use image URL (e.g. `/cards/img/<file>`), used as-is; absent when the card has no art. */
  image?: string;
}

export interface Unit {
  card: Card;
  stance: Stance;
  summoned_turn: number;
  attacked: boolean;
  stance_changed: boolean;
}

export interface SideView {
  hp: number;
  deck_count: number;
  hand_count: number;
  /** Fixed slots (engine `Ruleset.MaxField` long); the index is the slot id, `null` an empty slot. */
  field: (Unit | null)[];
  discard: Card[];
  /** Only present on the viewer's own side. */
  hand?: Card[];
}

export interface PlayerView {
  you: PlayerId;
  turn: number;
  current: PlayerId;
  phase: Phase;
  me: SideView;
  opponent: SideView;
  over: boolean;
  winner?: PlayerId;
}

export type ActionType =
  | "summon"
  | "change_stance"
  | "to_battle"
  | "attack"
  | "end_battle"
  | "end_turn"
  | "discard";

/** One legal move; unused index fields are -1 (never omitted). */
export interface Action {
  id: string;
  type: ActionType;
  hand_idx: number;
  field_idx: number;
  attacker_idx: number;
  target_idx: number;
  direct: boolean;
  stance: Stance | "";
}

/** match.Entry: engine event with the acting seat's optional reason. */
export interface GameEvent {
  seq: number;
  turn: number;
  player: PlayerId;
  type: string;
  card?: Card;
  target?: Card;
  amount?: number;
  detail?: string;
  /** Field slot a summon went into (0-based slot id). */
  slot?: number;
  reason?: string;
}

/** agent_status payload state (internal/agent Status.State). */
export type AgentStatus = "running" | "stopped" | "done";

/** Full agent_status payload. */
export interface AgentState {
  state: AgentStatus;
  exit_code: number;
  stderr_tail?: string;
}

/** internal/agent StreamItem. */
export type AgentItemKind =
  | "thinking"
  | "text"
  | "tool_use"
  | "tool_result"
  | "result"
  | "init";

export interface AgentItem {
  kind: AgentItemKind;
  text?: string;
  tool?: string;
  input?: Record<string, unknown>;
  session_id?: string;
}

export type Skin = "parchment" | "fullart";

export interface Scenario {
  name: string;
  view: PlayerView;
  legal: Action[];
  log: GameEvent[];
  catalog: Record<string, CardInfo>;
  agent: AgentState;
  agentItems: AgentItem[];
  /**
   * Fixture-only: whether the seat to act already summoned this turn. The engine keeps this
   * out of the view, but `legal` depends on it.
   */
  summoned?: boolean;
}
