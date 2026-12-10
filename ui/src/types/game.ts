// Mirrors the JSON the Go server sends (internal/engine, internal/match, internal/agent).

export type PlayerId = 0 | 1;
export type Stance = "attack" | "defense";
export type Phase = "setup" | "draw" | "main1" | "battle" | "main2" | "end";

export type PrintingStyle = "normal" | "fullart" | "foil" | "colorless" | "manga";
export type Rarity = "common" | "rare" | "epic" | "legendary";
/** A Hiện diện-shaped match: exactly one of a full `name`, a name part (`contains`) or a `faction` id. */
export type Presence = { name?: string; contains?: string; faction?: string };

/** One effect of a card. */
export interface CardEffect {
  trigger: string;
  text: string;
}

export interface Card {
  id: string;
  name: string;
  atk: number;
  def: number;
  /** The card's effects in display order: `trigger` is a keyword id (`destroyed`, `graveyard`), `text` the body alone; absent for a card with no effect. */
  effects?: CardEffect[];
  /** Summon cost; absent for a free card. `sacrifice` own monsters to give up, `hp` to pay, `presence` a monster (by `name` or a `contains` part) that must already be on your field. */
  cost?: {
    sacrifice?: number;
    sacrifice_match?: { name?: string; contains?: string; faction?: string };
    /** One requirement per sacrificed monster, each filled by a distinct unit (RUL-016); `sacrifice` is then its length. */
    sacrifice_all?: { name?: string; contains?: string; faction?: string }[];
    /** An own monster that `match` names (never a token) counts `weight` toward this card's `sacrifice` only (RUL-019). */
    sacrifice_weight?: { match: { name?: string; contains?: string; faction?: string }; weight: number };
    hp?: number;
    presence?: { name?: string; contains?: string; faction?: string };
  };
  /** "Chỉ Triệu hồi thường": never Triệu hồi ĐB, only a normal summon with its cost paid (RUL-016). Absent when false. */
  no_special_summon?: boolean;
  /** EFX-093: beside no_special_summon, a card with this tag may still Special Summon it. Absent otherwise. */
  special_by_tag?: string;
  /** RUL-021: "opponent" = the normal summon lands on the opponent's field, under their control. Absent otherwise. */
  summon_to?: "opponent";
  /** RUL-031: Special Summon from the hand onto the opponent's field by sacrificing `sacrifice` of their monsters. */
  summon_opp?: { sacrifice: number };
  /** RUL-031: never Normal Summoned. Absent when false. */
  special_only?: boolean;
  /** EFX-076: a field holding a unit with this tag refuses the card (one per field). */
  tag_limit?: string;
  /** EFX-076: free Special Summon to your own field while the opponent's field holds `opp_tag`. */
  summon_free?: { opp_tag: string };
  /** CRD-040 (Xuống theo quân): from the hand, Special Summon it beside another own monster of `faction` that lands on your field. */
  follow_summon?: { faction: string };
  /** Tag id: the card enters only through an effect of a card with this tag (EFX-061). */
  summon_by_tag?: string;
  /** One copy per field (EFX-061 monsters, EFX-062 continuous spells). */
  one_per_field?: boolean;
  /** EFX-072: the unit attacks only while another unit on its owner's field matches (Hiện diện's matcher). */
  attack_needs?: { name?: string; contains?: string; faction?: string };
  /** EFX-067: once per turn, its owner may move an attack on it to another own monster. */
  deflect?: boolean;
  /** EFX-057: a token that gains an egg at its owner's turn start and hatches into `count` of `into` at `at`. */
  hatch?: { at: number; count: number; into: { id: string; name: string; atk: number; def: number } };
  /** EFX-065: an effect created this card into a hand; it vanishes instead of reaching the graveyard. */
  created?: boolean;
  /** Faction (Phe) id from GET /api/factions; absent for a card with no faction and for tokens. */
  faction?: string;
  /** Tag (Nhóm) ids from GET /api/tags, shown in the detail panel only; absent when the card has none (EFX-058). */
  tags?: string[];
  /** The monster taunts: while it is on the field, only taunt monsters can be attacked. Absent when false. */
  taunt?: boolean;
  /** The monster flies (Bay): it may attack directly while the opponent has monsters but no taunt. Absent when false. */
  flying?: boolean;
  /** A rising Mực nước never recalls this monster (RUL-020). */
  water_immune?: boolean;
  /** Bất tử: how many times per turn the unit survives being destroyed in battle. Absent when 0. */
  undying?: number;
  /** Thu hồi: the unit returns to its owner's hand once its attack has resolved. Absent when false. */
  recall?: boolean;
  /** Self-destruct condition ids (see the `self_destruct` keyword's `conditions`); absent when the card never self-destructs. */
  self_destruct?: string[];
  /** Which printing this copy is; absent on old data, which reads as `normal`. */
  printing?: PrintingStyle;
  /** A token an effect created (e.g. `Baby Slime`): never in a deck or pack, vanishes when destroyed; drawn with the token frame. */
  token?: boolean;
  /**
   * `spell` for a Lá Phép, `trap` for a Lá Bẫy (neither shows ATK/DEF; atk/def are 0). `/api/cards` sends `monster` for a
   * monster or token; duel views omit it for a monster. The opponent's face-down trap arrives as `{type: "trap"}` alone
   * (no id, name or printing).
   */
  type?: "monster" | "spell" | "trap";
  /**
   * The spell's kind; present only when `type` is `spell`. `instant` resolves at once when cast, `equip` stays on a
   * monster, `environment` stays on the field.
   */
  spell?: "instant" | "equip" | "environment" | "continuous";
  /** Display rules text of an equip or environment spell (they have no `effects`); plain text, no keywords. */
  text?: string;
  /** An equip spell's grants: `atk` more ATK (already inside that unit's `atk_aura`) and/or `undying` more Bất tử (see `Unit.undying_bonus`) and/or `taunt` (Khiêu khích, see `Unit.taunt_granted`) and/or `def` (already inside `def_aura`) and/or `flying` (Bay, see `Unit.flying_granted`); `faction` limits which Phe it may go on. With `opponent` (EFX-068) it goes on an opponent's monster: `atk` is then negative and `lock_attack_while` names what locks that monster's attacks while it stands on the caster's field. */
  equip?: { atk?: number; undying?: number; def?: number; taunt?: boolean; flying?: boolean; faction?: string; immune_effect_destroy?: boolean; water_immune?: boolean; opponent?: boolean; lock_attack_while?: Presence; /** CRD-031: +atk per other own monster of `faction`, at most `max` (already inside the unit's ATK). */ per_ally?: { faction: string; atk: number; max: number } };
  /** An environment spell's bonus: every unit on both fields (only its owner's with `own_only`, only in `stance` when set; CRD-011) matching `faction` (every unit without one) gets `atk` (already inside `atk_aura`) and `def` (EFX-066, already inside `def_aura`; absent when none). */
  environment?: { atk: number; def?: number; faction?: string; stance?: "attack" | "defense"; own_only?: boolean; /** CRD-033: the owner heals this much more on every effect heal. */ heal_bonus?: number; /** EFX-083: while it stands, the side with more monsters cannot attack. */ lock?: "larger_side" };
  /** A continuous (Liên tục) spell's data (RUL-015): it lives `turns` of its owner's turns, costs `upkeep_hp` at each own End phase, with `lock_opponent_attacks` no unit of the other side can attack while it stands, and with `opp_heal_to_damage` (EFX-090) every heal of the other side becomes damage; with `opp_effect_damage_bonus` (EFX-089) each effect damage the other side takes is followed by that much more; `cast_hp` (EFX-080) is paid to cast it, and with `negate_monsters` every monster on both fields is negated while it stands. */
  continuous?: { turns: number; upkeep_hp?: number; lock_opponent_attacks?: boolean; opp_heal_to_damage?: boolean; opp_effect_damage_bonus?: number; cast_hp?: number; negate_monsters?: boolean };
}

/** One card in a Phép/Bẫy slot; `equip_to` is the monster slot an equip is attached to (the owner's, or the opponent's with `equip_opp`), -1 for any other card. */
export interface SpellSlot {
  card: Card;
  equip_to: number;
  /** EFX-068: the equip sits in its owner's zone but is attached to the opponent's monster in `equip_to`. */
  equip_opp?: true;
  /** A set trap, face down: the owner's view still names it, the opponent's carries only `{type: "trap"}`. Absent when face up. */
  face_down?: true;
  /** EFX-063: a face-down card shown to both seats (Mị Châu, Hoả Nhãn Kim Tinh); the opponent's copy then carries the card. */
  exposed?: true;
  /** A continuous spell's remaining lifetime in its owner's End phases (RUL-015); absent on every other card. */
  turns_left?: number;
  /** A continuous spell's counters (Lẫy, Kim Đan), public; absent when none (EFX-062). */
  counters?: Counter[];
  /** The spell's "Mỗi lượt" effect was used this turn (display only); absent when false (EFX-062). */
  activated?: boolean;
}

/**
 * Catalog entry from GET /api/cards. A real card has a series, number and rarity; a token
 * (`token: true`) has none of them and is never in a deck or a pack.
 */
export type CardInfo = Card & {
  /**
   * Every printing of the card; `image` is a ready-to-use URL (`/cards/img/<file>`), absent when it has no art.
   * `focus_y` (0-100, % from the top) is where the art's subject sits; absent = the face's default (`CardArt`).
   */
  printings: { style: PrintingStyle; image?: string; focus_y?: number }[];
  /** Bare `.lua` file name of the card's effect script; absent when the card has no effect. */
  script?: string;
  /** True when the card's art prompt is recorded; omitted when it is not. */
  art_record?: boolean;
  /** Vietnamese name (`name_vi` in the card data); shown only in the catalog detail, absent when not declared. */
  name_vi?: string;
  /** Copies a deck may hold when `data/limits.yaml` lowers it below 3 (0 = banned); absent otherwise (`catalogLimit`). */
  limit?: number;
  /**
   * Raw bilingual text templates (`{card:<id>}` placeholders kept): `effects[i]` parallels `effects[i]`, `text` the
   * field spell's display text. Absent on tokens and on cards with no text (`localizeCard`).
   */
  loc?: { effects?: { vi: string; en: string }[]; text?: { vi: string; en: string } };
} & (
    | {
        token?: false;
        series: { code: string; name: string };
        /** Number within the series; with the series code it makes the collector's code. */
        no: number;
        rarity: Rarity;
      }
    | { token: true; series?: undefined; no?: undefined; rarity?: undefined }
  );

/** A counter pile on a unit (Trưởng thành, Thiện, Ác); the server sends the kinds in catalogue order and omits empty ones. */
export interface Counter {
  kind: string;
  label: string;
  count: number;
}

/** A timed ATK/DEF change on a unit; active through `until_turn` (EFX-059). */
export interface UnitMod {
  atk?: number;
  def?: number;
  until_turn: number;
}

export interface Unit {
  card: Card;
  stance: Stance;
  summoned_turn: number;
  attacked: boolean;
  /** True once this unit used its "Mỗi lượt" effect this turn (display only; `legal` decides). */
  activated?: boolean;
  /** Bất tử saves used this turn (display only); the shield shows while it is below `card.undying + undying_bonus`. Absent when 0. */
  undying_used?: number;
  /** Bất tử an attached equip grants on top of `card.undying` (display only). Absent when 0. */
  undying_bonus?: number;
  /** An attached equip makes this unit a Khiêu khích monster though its card has none (display only). Absent when false. */
  taunt_granted?: boolean;
  /** True when the unit has Bay only through an attached equip (EFX-061), not printed. */
  flying_granted?: boolean;
  /** CRD-022: a rising Mực nước never recalls the unit, only through an attached equip (Nine-Tusk Elephant); display only. */
  water_immune_granted?: boolean;
  /** An attached equip (Arcane Ward) keeps this unit from being destroyed by effects (EFX-055; display only). Absent when false. */
  effect_immune?: boolean;
  stance_changed: boolean;
  /** ATK gained by effects (Tiêu diệt); kept while the unit stays on the field. Absent when 0. */
  atk_bonus?: number;
  /** Trên sân ATK bonus, computed by the server from the field for this view. Absent when 0.
   * Effective ATK = `card.atk` + `atk_bonus` + `atk_aura`, max 99 (see `unitBonus`). */
  atk_aura?: number;
  /** DEF gained by effects (EFX-059); kept while the unit stays on the field. Absent when 0. */
  def_bonus?: number;
  /** Active timed DEF, computed by the server for this view. Absent when 0.
   * Effective DEF = `card.def` + `def_bonus` + `def_aura` (see `unitDefBonus`). */
  def_aura?: number;
  /** Active timed ATK/DEF changes (their ATK is already inside `atk_aura`, their DEF inside `def_aura`); absent when none. */
  mods?: UnitMod[];
  /** Counters on this unit; absent when it has none. */
  counters?: Counter[];
  /** Extra attacks the unit may make this turn; absent when 0. */
  extra_attacks?: number;
  /** An effect locked the unit out of attacking until the end of its owner's next turn (EFX-046). Absent when false. */
  attack_locked?: boolean;
  /** EFX-068: the attack lock comes from an opponent's equip and holds while its caster has a monster matching this on their field. */
  attack_lock_while?: Presence;
  /** EFX-072: the card's `attack_needs` is unmet now, so it cannot attack ("Đang ngủ"). */
  attack_asleep?: boolean;
  /** The second card of a merged slot (RUL-022, Khắc nhập): public, its printed ATK/DEF are inside `atk_aura` / `def_aura`, its effects are off. Absent when the slot holds one card. */
  material?: Card;
  /** RUL-021: the card is owned by the other player than the one whose field it stands on (controlled by this side, owned by the other). Absent when false. */
  foreign?: boolean;
  /**
   * EFX-080: the unit's effects and printed keywords are off (Silencing Seal, Royal Edict). Its equips' grants stay, and
   * the server then reports them as granted (`undying_bonus`, `taunt_granted`, `flying_granted`, `water_immune_granted`). Absent when false.
   */
  negated?: boolean;
}

export interface SideView {
  hp: number;
  deck_count: number;
  hand_count: number;
  /** Fixed slots (engine `Ruleset.MaxField` long); the index is the slot id, `null` an empty slot. */
  field: (Unit | null)[];
  discard: Card[];
  /** The Phép/Bẫy slots, always `Ruleset.SpellSlots` (3) long; the index is the zone, `null` an empty zone. */
  spells: (SpellSlot | null)[];
  /** The environment zone's card; absent when the zone is empty. */
  env?: Card;
  /** True once the environment used its "Mỗi lượt" effect this turn (display only; `legal` decides). Absent when false. */
  env_activated?: boolean;
  /** The other side's continuous spell locks this side's attacks (RUL-015, EFX-046): no unit here has an attack in `legal`. Absent when false. */
  attacks_locked?: boolean;
  /** Turn wards a trap set on this side, one entry per kind: "destroy" (units are not destroyed this turn) or "damage" (no damage this turn). Absent when none. */
  wards?: ("destroy" | "damage")[];
  /** EFX-080: a Royal Edict keeps this side from taking battle damage for the rest of the turn. Absent when false. */
  no_battle_damage?: boolean;
  /** Only present on the viewer's own side. */
  hand?: Card[];
  /** Top deck cards a spell turned face up for both seats, top first, while the reveal is open (EFX-055); absent when none. */
  revealed?: { pos: number; card: Card }[];
}

/** One answer to an open decision; `choose:<id>` is its legal action. */
export interface ChoiceOption {
  id: string;
  label: string;
  /** English twin of `label` (AGT-016); shown when the text language is English. */
  label_en?: string;
  /** The card id this option names (a catalogue or token id); absent on Bỏ qua, step labels and a face-down card. */
  card?: string;
}

/** A choice a card effect asked a player to make. Public: both seats see the same one. */
export interface Decision {
  decider: PlayerId;
  /** The card whose effect asks. */
  card: Card;
  /** Keyword id of the effect that asks; absent when the server did not say. */
  trigger?: string;
  options: ChoiceOption[];
  /** The opponent decides privately: `options` is empty and nothing is shown to the other seat. */
  private?: boolean;
  /** EFX-081: the decider is the opponent of `card`'s owner (Scales of Fate); the card and its effect stay the owner's. */
  by_opponent?: boolean;
  /**
   * An engine-built response window instead of a card's effect: `trap` asks the defender whether to fire a set
   * trap against the attack just declared (`card` is then a blank `{type: "trap"}`); `redirect` picks a redirected
   * attack's new target; `place` (WEB-023) asks where an effect's summon lands, the slot (`slot:<n>`) then the stance
   * (`attack` / `defense`), with `card` the card being placed; `chain` (RUL-018, `trigger` `opp_effect`, private)
   * asks whether to answer the chain's newest link with a set trap (`card` is that link's card); `third_summon` (EFX-078, trigger `opp_third_summon`, private) asks the non-turn player whether to answer the turn player's third summon of the turn with a set trap or a hand card (`card` is a blank trap); `summon_source` (EFX-070, private) asks the trap's owner where its summon comes from (`hand` / `deck`; `card` is the fired trap). Absent for an
   * effect's decision.
   */
  window?: "trap" | "redirect" | "place" | "chain" | "third_summon" | "summon_source" | "deflect" | "purge";
}

/** One link of the open chain (RUL-018); every link's card is public. */
export interface ChainLink {
  player: PlayerId;
  card: Card;
  /** What entered the chain, e.g. a cast spell, an activated effect or a trap. */
  kind: string;
  /** Keyword id of the effect that entered it. */
  trigger?: string;
}

export interface PlayerView {
  you: PlayerId;
  turn: number;
  /** Whose turn it is (turn labels only). */
  current: PlayerId;
  /** Who must act now: the decider while a decision is open, else `current`. */
  actor: PlayerId;
  /** The open decision, if any. */
  decision?: Decision;
  /** The opening step (RUL-027): whether each side answered `redraw` / `keep`, never the answer. Absent outside the step; `actor` is not reliable during it. */
  opening?: { decided: boolean; opponent_decided: boolean };
  /** The open chain, bottom link first; absent when no chain is open (RUL-018). */
  chain?: ChainLink[];
  /** The Mực nước, 0..5, one public level for both players (RUL-020); omitted at 0. */
  water_level?: number;
  /** RUL-023: this seat may play `concede` now (any phase after the order choice, the game not over). Absent when not. */
  can_concede?: boolean;
  phase: Phase;
  me: SideView;
  opponent: SideView;
  over: boolean;
  winner?: PlayerId;
}

export type ActionType =
  | "summon"
  /** RUL-031: Special Summon a hand monster onto the opponent's field by sacrificing their monsters (`summon_opp:<hand>:<slot>:<stance>:<sacrificed slots>`). */
  | "summon_opp"
  /** EFX-076: a free Special Summon to your own field while the opponent holds the card's tag (`summon_free:<hand>:<slot>:<stance>`). */
  | "summon_free"
  | "change_stance"
  | "to_battle"
  | "attack"
  | "end_battle"
  | "end_turn"
  | "discard"
  | "choose"
  | "activate"
  /** Cast a spell from the hand (`cast:<hand>`); only in your own Main 1 / Main 2. */
  | "cast"
  /** Set a trap face down from the hand (`set:<hand>`) in the lowest free Phép/Bẫy zone; no zone step. */
  | "set"
  /** The coin-toss winner's choice in the setup phase: `order:first` / `order:second`. */
  | "order"
  /** The opening redraw (RUL-027): `redraw` / `keep`, both players at once. */
  | "opening";

/** One legal move; unused index fields are -1 (never omitted). */
export interface Action {
  id: string;
  type: ActionType;
  hand_idx: number;
  field_idx: number;
  attacker_idx: number;
  target_idx: number;
  /** Graveyard slot of an `activate:grave` action; -1 otherwise. */
  grave_idx: number;
  direct: boolean;
  stance: Stance | "";
  /** Hand-free field slots the summon gives up as its sacrifice; present only on a summon that costs monsters. */
  sacrifice?: number[];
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
  /** Decision events: keyword id of the effect that asked (absent from older servers). */
  trigger?: string;
  /** Decision answers: label of the chosen option, sent by the server (the open event has none). */
  label?: string;
  /** English twin of `label` (AGT-016). */
  label_en?: string;
  /** `summon` events: the unit landed on the opponent's field (RUL-021); `player` is the field's controller. An equip `cast`: its target is the caster's opponent's monster (EFX-068). */
  foreign?: boolean;
  /** Field slot a summon went into (0-based slot id). */
  slot?: number;
  /** `return` events: where the card went in its owner's hand; sent only to that owner (EFX-021). */
  hand_idx?: number;
  /** Where an effect summon took the card from; "deck" or "grave" (EFX-006); absent for a hand summon. */
  from?: "deck" | "grave";
  /** `summon` events of `summon:*`: true for a normal summon (hand, the turn's summon, cost paid); never for effect summons or tokens (EFX-043). */
  normal?: boolean;
  /** `chain` / `negate` events: the link's 1-based depth in the chain (RUL-018). */
  link?: number;
  /** `effect` events with `detail` "attack": ATK/DEF change the target takes for this battle, e.g. "-2/-2" (Dark Knight). */
  mod?: string;
  /** Spell zone of a field spell's `cast` / `destroy` event, a `set` or a fired `trap`: a Phép/Bẫy slot "0".."2" or "env"; absent everywhere else. */
  zone?: string;
  /** `declare` events: the defender's field slot (absent on a direct attack, which has `detail` "direct"). */
  target_slot?: number;
  /** `attack` events: what a trap changed the attacker's ATK by for this battle (negative); absent when 0. */
  attacker_mod?: number;
  /** `buff` events of a timed change: the last turn it is active (EFX-059); absent for a permanent one. */
  until_turn?: number;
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
