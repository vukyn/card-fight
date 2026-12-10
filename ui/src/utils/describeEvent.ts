import type { TFunction } from "i18next";
import type { ChoiceOption, CounterKindInfo, Decision, GameEvent, Keyword, PlayerId } from "@/types";
import { FALLBACK_LABEL, OTHER_SUFFIXES, OWN_SUFFIXES, phaseLabel } from "@/consts";
import { i18n } from "@/i18n";
import { effectLine } from "./effectLine";
import { counterLabel } from "./localize";
import { fill, slot } from "./segments";
import type { Lang } from "./settingsStorage";
import { modDuration } from "./unitMods";

export type SegmentKind = "plain" | "card" | "me" | "opponent" | "damage" | "heal";

/** A run of log text the UI may style by `kind`. */
export interface Segment {
	text: string;
	kind: SegmentKind;
}

export interface EventLine {
	text: string;
	/** Same characters as `text`, split into styled runs: `segments.map(s => s.text).join("") === text`. */
	segments: Segment[];
	/** `phase` is a separator, `hidden` is not shown at all. */
	kind: "line" | "phase" | "hidden";
}

/**
 * Labels of decision options seen so far, keyed by source card, asking trigger and option id. A decision is
 * closed by the time its answer is logged, so the log keeps the labels the views showed.
 */
export type OptionLabels = Readonly<Record<string, string>>;

const labelKey = (cardId: string, trigger: string | undefined, optionId: string) => `${cardId}|${trigger ?? ""}|${optionId}`;

/** Adds the options of `decision` to `labels`; returns `labels` itself when nothing is new. */
export function mergeOptionLabels(labels: OptionLabels, decision: Decision | undefined, lang: Lang = "vi"): OptionLabels {
	if (!decision) return labels;
	const shown = (option: ChoiceOption) => optionLabel(option, lang);
	const fresh = decision.options.filter((option) => labels[labelKey(decision.card.id, decision.trigger, option.id)] !== shown(option));
	if (fresh.length === 0) return labels;
	return { ...labels, ...Object.fromEntries(fresh.map((option) => [labelKey(decision.card.id, decision.trigger, option.id), shown(option)])) };
}

/** The label of an option in the text language: `label_en` for English when the server sent it, else `label`. */
export function optionLabel(option: { label: string; label_en?: string }, lang: Lang): string {
	return lang === "en" && option.label_en ? option.label_en : option.label;
}

/**
 * Option labels are written once, from the deciding seat's view (the own suffix = the decider's own). Swaps those
 * two suffixes so the other seat reads them from its own side; a label without them is unchanged.
 */
export function swapSides(label: string): string {
	for (const [at, own] of OWN_SUFFIXES.entries()) {
		if (label.endsWith(own)) return label.slice(0, -own.length) + OTHER_SUFFIXES[at];
	}
	for (const [at, other] of OTHER_SUFFIXES.entries()) {
		if (label.endsWith(other)) return label.slice(0, -other.length) + OWN_SUFFIXES[at];
	}
	return label;
}

const plain = (text: string): Segment => ({ text, kind: "plain" });
const card = (text: string): Segment => ({ text, kind: "card" });

/** The log text of an `effect` event: the effect that fired (`detail` is its trigger), or every effect when none matches. */
function effectParts(e: GameEvent, keywords: Keyword[] | undefined): Segment[] {
	const effects = e.card?.effects ?? [];
	const fired = effects.filter((effect) => effect.trigger === e.detail);
	const shown = (fired.length > 0 ? fired : effects).filter((effect) => effect.text);
	if (shown.length === 0) return [];
	return [plain(`: ${shown.map((effect) => effectLine(effect.trigger, effect.text, keywords)).join(" · ")}`)];
}

/** How a game ended (`game_over` details with their own label under `log.gameOverReason`). */
const GAME_OVER_DETAILS = ["hp_zero", "deck_out", "concede"];

/** What `describeEvent` reads besides the event. All of it is optional. */
export interface LogContext {
	/** Labels of the decision options seen so far, for answer lines; an unknown option shows its raw id. */
	labels?: OptionLabels;
	/** Keyword catalogue: names an effect line's trigger and a self-destruct's condition. Without it the line shows the body alone. */
	keywords?: Keyword[];
	/** Counter kinds, for the counter lines' label. */
	counters?: CounterKindInfo[];
	/** The text language: option, counter and keyword labels follow it (the sentence follows `t`). Default `vi`. */
	textLang?: Lang;
	/** The interface language's `t`; the sentence follows it. Default: the app's i18n. */
	t?: TFunction;
}

/**
 * Log text for one event, seen from seat `you`. Pure display; no rules. Each sentence is one `log.*` key whose
 * `{{who}}`, `{{card}}` ... slots are filled with styled segments; the words around them are the key's.
 */
export function describeEvent(e: GameEvent, you: PlayerId, ctx: LogContext = {}): EventLine {
	const { labels = {}, keywords, counters, textLang = "vi", t = i18n.t.bind(i18n) } = ctx;
	const tr = (key: string, params: Record<string, unknown> = {}): string => t(key as never, params as never) as unknown as string;
	const mine = e.player === you;
	const seat = (isMine: boolean): Segment => ({ text: tr(isMine ? "log.you" : "log.claude"), kind: isMine ? "me" : "opponent" });
	const who = seat(mine);
	/** The seat as the owner of a card: `Your` / `Claude's` in English. */
	const owner: Segment = { text: tr(mine ? "log.youOf" : "log.claudeOf"), kind: mine ? "me" : "opponent" };
	const name = card(e.card?.name ?? "?");
	const target = card(e.target?.name ?? "?");
	const amount = e.amount ?? 0;
	/** A keyword's served label (it follows the text language); without the catalogue Vietnamese has built-in ones. */
	const keywordName = (id: string): string => keywords?.find((keyword) => keyword.id === id)?.label ?? (textLang === "vi" ? (FALLBACK_LABEL[id] ?? id) : id);
	/** The key for the side: wording that changes with the owner (`Your X` / `Claude's X`) has one key each. */
	const own = (key: string) => `log.${key}${mine ? "Mine" : "Claude"}`;
	/** A sentence: the key's text with each slot swapped for its segment. */
	const say = (key: string, slots: Record<string, Segment> = {}, params: Record<string, unknown> = {}): Segment[] =>
		fill(tr(key, { ...Object.fromEntries(Object.keys(slots).map((slotName) => [slotName, slot(slotName)])), ...params }), slots);
	/** A raw id or the source card in brackets after the sentence: punctuation, not wording. */
	const paren = (...inner: Segment[]): Segment[] => [plain(" ("), ...inner, plain(")")];
	const detail = (): Segment[] => (e.detail ? [plain(` (${e.detail})`)] : []);
	const withCard = (): Segment[] => (e.card ? paren(name) : []);
	const line = (...segments: Segment[]): EventLine => ({
		text: segments.map((segment) => segment.text).join(""),
		segments,
		kind: "line",
	});
	switch (e.type) {
		case "game_start":
			return line(...say("log.gameStart"));
		case "first_player":
			return line(...say("log.firstPlayer", { who }));
		case "shuffle":
			return line(...say("log.shuffle", { who }));
		case "coin_toss":
			return line(...say("log.coinToss", { who }));
		case "redraw":
			// The opening redraw (RUL-027); `opening_choice` only says who answered, never what.
			return line(...say("log.redraw", { who }));
		case "opening_choice":
			return line(...say("log.openingChoice", { who }));
		case "order":
			return line(...say(e.detail === "second" ? "log.orderSecond" : "log.orderFirst", { who }));
		case "draw":
			return line(...(e.card ? say("log.draw", { who, card: card(e.card.name) }) : say("log.drawHidden", { who })));
		case "mill":
			// An effect sent a monster from the deck to the graveyard (EFX-055, Grave Calling); public.
			return line(...say("log.mill", { who, card: name }));
		case "grave_to_deck":
			// An effect shuffled a monster from the graveyard into its owner's deck (EFX-066, Hung Temple); public.
			return line(...say("log.graveToDeck", { who, card: name }));
		case "grave_to_hand":
			// An effect took a card from its owner's graveyard into the hand (EFX-092); the card is public, the hand position is never shown.
			return line(...say("log.graveToHand", { who, card: name }));
		case "search":
			// An effect put a card from the deck into the hand, shown to both seats (EFX-055, Wayfinding).
			return line(...say("log.search", { who, card: name }));
		case "steal": {
			// A unit's owner took a random card from its controller's hand (RUL-021); the card is public to both seats.
			const from: Segment = { text: tr(mine ? "log.fromClaude" : "log.fromYou"), kind: mine ? "opponent" : "me" };
			return line(...say(e.target ? "log.stealTarget" : "log.steal", { who, card: name, from, target }));
		}
		case "hatch":
			// One key for both seats, with the owner as a possessive slot (`Bạn` / `Your`): English puts it before the
			// card, Vietnamese after, so the word order is per language, and the placeholder-parity guard needs one `who` in both.
			// A hatching token left the field to hatch (EFX-057); the placements follow.
			return line(...say("log.hatch", { who: owner, card: name }));
		case "retire":
			// A continuous spell left its zone for the graveyard on its own effect, not destroyed (EFX-069).
			return line(...say("log.retire", { who: owner, card: name }));
		case "expose":
			// A face-down card became visible to the opponent (EFX-063); public.
			return line(...say("log.expose", { who: owner, card: name }));
		case "create":
			// An effect created a card into the hand (EFX-065, Lang Liêu); the card is public.
			return line(...say("log.create", { who, card: name }));
		case "reveal":
			// An effect turned a deck card face up for both seats (EFX-055, Fortune Reading); `detail` is its position.
			return line(...say("log.reveal", { who, card: name }));
		case "turn_start":
			return line(...say("log.turnStart", { who }, { turn: e.turn }));
		case "summon": {
			// Slots are shown 1-based.
			const slotNumber = e.slot !== undefined ? e.slot + 1 : undefined;
			const placed = slotNumber !== undefined;
			// A summon onto the opponent's field (RUL-021): `player` is the field's controller, the summoner the other seat.
			if (e.foreign) {
				const key = `log.summonOn${mine ? "Yours" : "Theirs"}${placed ? "Slot" : ""}`;
				return line(...say(key, { who: seat(!mine), card: name }, { slot: slotNumber }), ...detail());
			}
			const key = `log.summon${e.from === "grave" ? "Grave" : ""}${placed ? "Slot" : ""}`;
			return line(...say(key, { who, card: name }, { slot: slotNumber }), ...detail());
		}
		case "change_stance":
			// An effect's stance change (EFX-059) always goes to defense and carries no stance in `detail`.
			if (e.detail === "effect") return line(...say("log.stanceEffect", { card: name }));
			return line(...say("log.stance", { who, card: name }, { stance: e.detail ?? "" }));
		case "attack": {
			const trapMod = e.attacker_mod ? String(e.attacker_mod).replace("-", "\u2212") : undefined;
			const key = `log.attack${e.target ? "" : "Direct"}${trapMod ? "Trap" : ""}`;
			return line(...say(key, { who, card: name, target }, { mod: trapMod }));
		}
		case "declare":
			// The attack waits for the defender's trap window; the battle's own `attack` line follows if it goes on.
			return line(...say(e.target ? "log.declare" : "log.declareDirect", { who, card: name, target }));
		case "set":
			// The other seat's copy carries a blank card: a set card is never named to the opponent.
			return line(...(mine && e.card?.name ? say("log.set", { who, card: card(e.card.name) }) : say("log.setHidden", { who })));
		case "trap":
			return line(...say("log.trap", { who, card: name }));
		case "attack_cancel":
			// A trap cancelled the declared attack (EFX-034): no `attack` line follows. `detail` "defense" = the
			// attacker was sent to Phòng thủ.
			return line(...say(e.detail === "defense" ? "log.attackCancelDefense" : "log.attackCancel", { card: name }));
		case "hand_trap":
			// A Từ tay card answered from the hand (RUL-030); the card is named, never its hand position.
			return line(...say("log.handTrap", { who, card: name }));
		case "deck_lock":
			// Hush Crow (RUL-030): `player` is the locked side.
			return line(...say("log.deckLock", { who }));
		case "negate_monsters":
			// Royal Edict (EFX-080): `player` is the caster; the other side's monsters are negated until the end of the turn.
			return line(...say(own("negateMonsters"), { who }), ...withCard());
		case "battle_skip":
			// A spell took away its caster's Battle phase for the turn (EFX-055, Blood Resurrection); public.
			return line(...say("log.battleSkip", { who }), ...withCard());
		case "damage": {
			const hit = { text: tr("log.damageAmount", { count: amount }), kind: "damage" } satisfies Segment;
			// e.player is the victim. A `card` marks effect damage (battle damage has none): its owner, the other seat, deals it.
			if (e.card) return line(...say("log.dealt", { who: seat(e.player !== you), amount: hit }), ...paren(name));
			return line(...say("log.took", { who, amount: hit }), ...detail());
		}
		case "heal":
			// e.player is the one healed; `card` is the source.
			return line(...say("log.healed", { who, amount: { text: tr("log.hp", { amount }), kind: "heal" } }), ...withCard());
		case "destroy":
			// A negated or targetless field spell never took effect (RUL-018); a negated environment leaves the old one in place.
			// Both name the owner, like the zone destroy line below (WEB-027).
			if (e.detail === "negated") return line(...say(own("negated"), { card: name }));
			if (e.detail === "no_target") return line(...say(own("noTarget"), { card: name }));
			// A continuous spell leaving at its owner's End phase (RUL-015): its lifetime ran out, or its upkeep was not paid.
			if (e.detail === "expired") return line(...say("log.expired", { card: name }));
			if (e.detail === "upkeep") return line(...say("log.upkeepUnpaid", { card: name }));
			// An environment that locks the larger side destroyed itself at a turn end with equal monster counts (EFX-083).
			if (e.detail === "even") return line(...say("log.evenCount", { card: name }));
			// The material of a merged unit going to the graveyard with its top (RUL-022).
			if (e.detail === "material") return line(...say(e.card?.token ? "log.materialVanished" : "log.materialDestroyed", { card: name }));
			// A spell leaving its zone carries the zone; a token leaves no card behind.
			if (e.zone) return line(...say(own("destroyedZone"), { card: name }));
			return line(...say(e.card?.token ? "log.vanished" : "log.destroyed", { card: name }));
		case "buff": {
			const stat = e.detail === "def" ? "Def" : "Atk";
			if (e.until_turn === undefined) return line(...say(`log.buff${stat}`, { card: name }, { amount }));
			return line(...say(`log.buff${stat}For`, { card: name }, { amount, duration: modDuration(e.until_turn, e.turn, t) }));
		}
		case "counter": {
			// `detail` is the counter kind, `amount` the new count. A spell zone's pile (`zone`) reads as its total.
			const kind = counterLabel(e.detail ?? "", counters, textLang);
			return line(...say(e.zone ? "log.counterTotal" : "log.counterAdded", { card: name }, { kind, amount }));
		}
		case "cost": {
			// A continuous spell's upkeep carries the spell (RUL-015); a summon's HP cost carries none.
			const paid: Segment = { text: tr("log.costHp", { amount }), kind: "damage" };
			return line(...say("log.paid", { who, amount: paid }), ...(e.card ? paren(plain(e.card.name)) : []));
		}
		case "sacrifice":
			// A foreign unit (RUL-021) is the controller's to sacrifice but the other player's card.
			if (e.foreign) return line(...say(mine ? "log.sacrificeTheirs" : "log.sacrificeYours", { who, card: name }));
			return line(...say("log.sacrifice", { who, card: name }));
		case "protect":
			return line(...say("log.protect", { card: name }, { keyword: keywordName("undying") }));
		case "ward":
			// A trap's turn ward (EFX-055): a unit kept from being destroyed, or damage kept off the player this turn.
			if (e.detail === "turn") return line(...say("log.wardTurn", { card: name }));
			if (e.detail === "damage") return line(...say("log.wardDamage", { who }, { count: amount }));
			// A Royal Edict on this side (EFX-080) kept a battle's damage off the player; `card` is the spell.
			if (e.detail === "battle") return line(...say("log.wardBattle", { who }, { count: amount }), ...withCard());
			// An attached equip (Arcane Ward) kept the unit from an effect destroy (EFX-055); `player` is its owner.
			return line(...say("log.wardEffect", { card: name }));
		case "merge":
			// Khắc nhập (RUL-022): `card` is the top that stays, `target` the material that lies under it.
			return line(...say("log.merge", { who, card: name, target }));
		case "lock":
			// An effect locked the unit out of attacking (EFX-046); `player` is its owner.
			return line(...say("log.lock", { card: name }));
		case "return":
			// Thu hồi to the deck or of a token (EFX-073); a plain return is the hand.
			if (e.detail === "deck") return line(...say("log.returnDeck", { card: name }, { keyword: keywordName("recall") }));
			if (e.detail === "token") return line(...say("log.returnToken", { card: name }, { keyword: keywordName("recall") }));
			return line(...say("log.returnHand", { card: name }));
		case "water":
			// The Mực nước changed (RUL-020): `player` owns the effect, `amount` is the new level, `card` the source. The recalls it causes log as `return`.
			// The End-phase drop (detail "recede") has no card and no owner's effect.
			if (e.detail === "recede") return line(...say("log.waterRecede", {}, { amount }));
			return line(...say(e.detail === "lower" ? "log.waterLower" : "log.waterRaise", { who }, { amount }), ...paren(name));
		case "self_destruct": {
			const id = e.detail ?? "";
			const reason = keywords?.find((keyword) => keyword.id === "self_destruct")?.conditions?.find((condition) => condition.id === id)?.label ?? id;
			return line(...say("log.selfDestruct", { card: name }, { reason }));
		}
		case "decision": {
			// A trap window's card is blank: the line names the window, never a card.
			if (e.detail === "open" && e.trigger === "attacked" && !e.card?.name) return line(...say("log.waitAttack", { who }));
			// A chain window (RUL-018) answers the newest link's effect.
			if (e.detail === "open" && e.trigger === "opp_effect") return line(...say("log.waitEffect", { who, card: name }));
			// The third-summon window (EFX-078) has a blank card too.
			if (e.detail === "open" && e.trigger === "opp_third_summon") return line(...say("log.waitThirdSummon", { who }));
			if (e.detail === "open") return line(...say("log.waitDecision", { who, card: name }));
			const id = e.detail ?? "";
			const written = (textLang === "en" && e.label_en) || e.label || (e.card && labels[labelKey(e.card.id, e.trigger, id)]) || id;
			// Labels are written from the decider's view; the other seat reads them flipped.
			return line(...say("log.chose", { who, label: plain(mine ? written : swapSides(written)) }));
		}
		case "activate":
			// Field activations carry the slot; graveyard ones `grave:<idx>`; an environment's `zone: "env"`.
			return line(...say(e.detail?.startsWith("grave:") ? "log.activateGrave" : "log.activate", { who, card: name }));
		case "cast":
			// `detail` is the spell kind. A field spell names where it went (an equip's `target` is its monster);
			// an instant's effect line follows and shows what it does.
			if (e.detail === "equip") return line(...say(e.foreign ? "log.equipForeign" : "log.equip", { who, card: name, target }));
			if (e.detail === "environment") return line(...say("log.environment", { who, card: name }));
			return line(...say("log.cast", { who, card: name }));
		case "effect":
			// Khi tấn công's modifier rides on its own `effect` event (RUL-018).
			return line(
				...say("log.effect", { card: name }),
				...effectParts(e, keywords),
				...(e.detail === "attack" && e.mod ? [plain(` ${tr("log.effectMod", { mod: e.mod.replaceAll("-", "\u2212") })}`)] : []),
			);
		case "chain":
			// A link entered a chain a window opened on; `link` is its 1-based depth.
			return line(...say("log.chain", { card: name }, { link: e.link ?? "?" }));
		case "negate":
			return line(...say("log.negate", { card: name }, { link: e.link ?? "?" }));
		case "to_battle":
			return line(...say("log.toBattle", { who }));
		case "discard":
			return line(...(e.card ? say("log.discard", { who, card: card(e.card.name) }) : say("log.discardHidden", { who })));
		case "phase_start": {
			const text = `\u2014 ${phaseLabel(e.detail ?? "", t)} \u2014`;
			return { text, segments: [plain(text)], kind: "phase" };
		}
		case "phase_end":
			return { text: "", segments: [], kind: "hidden" };
		case "end_battle":
			return line(...say("log.endBattle", { who }));
		case "end_turn":
			return line(...say("log.endTurn", { who }));
		case "concede":
			// RUL-023: the game_over line that follows says who won.
			return line(...say("log.concede", { who }));
		case "game_over": {
			if (!e.detail) return line(...say("log.gameOverNone"));
			const reason = GAME_OVER_DETAILS.includes(e.detail) ? tr(`log.gameOverReason.${e.detail}`) : e.detail;
			return line(...say("log.gameOverBecause", {}, { reason }));
		}
		default:
			return line(plain(e.type + (e.detail ? ` ${e.detail}` : "")));
	}
}
