import type { CardInfo, DeckCard, PrintingStyle } from "@/types";
import type { OwnedCounts } from "./catalog";
import type { DeckProblem } from "@/i18n/errors";

/*
 * The deck rules as the UI sees them, mirroring the server (`cards.BuildDeck` + the ownership
 * check in `internal/decks`) only to disable `+` / Enter and show the first broken rule live.
 * The server stays the authority: its 400 message is what a refused save shows.
 */

/** Fewest cards in a deck (`Ruleset.DeckMin`, RUL-033). */
export const DECK_MIN = 20;

/** Most cards in a deck (`Ruleset.DeckMax`, RUL-033); the counter reads `N / DECK_MAX`. */
export const DECK_MAX = 30;

/**
 * Copies of one card, printings added together. The server lowers it per card from
 * `data/limits.yaml` and serves that as the card's `limit` on `GET /api/cards` (`catalogLimit`).
 */
export const DEFAULT_COPY_LIMIT = 3;

/** The copy limit of each card as the catalogue carries it: its `limit` (0 = banned), else `DEFAULT_COPY_LIMIT`. */
export function catalogLimit(cards: Record<string, CardInfo>): (id: string) => number {
	return (id) => cards[id]?.limit ?? DEFAULT_COPY_LIMIT;
}

export interface DeckRuleContext {
	/** The catalogue by id (tokens included: a token is never legal in a deck). */
	cards: Record<string, CardInfo>;
	/** The account's owned copies per card and printing. */
	owned: OwnedCounts;
	/** Copy limit of a card; 0 = banned. Defaults to `DEFAULT_COPY_LIMIT`. */
	limit?: (id: string) => number;
}

const problem = (code: string, params: DeckProblem["params"]): DeckProblem => ({ code, params });
const limitOf = (ctx: DeckRuleContext, id: string) => (ctx.limit ? ctx.limit(id) : DEFAULT_COPY_LIMIT);
const ownedOf = (ctx: DeckRuleContext, id: string, printing: PrintingStyle) => ctx.owned[id]?.[printing] ?? 0;

/** Cards in the deck. */
export function deckSize(lines: DeckCard[]): number {
	return lines.reduce((sum, line) => sum + line.count, 0);
}

/** Copies of one card in the deck, every printing added together. */
export function copiesOf(lines: DeckCard[], id: string): number {
	return lines.reduce((sum, line) => (line.card_id === id ? sum + line.count : sum), 0);
}

/** The card a deck may hold under that id; tokens and unknown ids are none. */
function deckCard(ctx: DeckRuleContext, id: string): CardInfo | undefined {
	const card = ctx.cards[id];
	return card && !card.token ? card : undefined;
}

/**
 * The first rule the deck breaks, in the server's order (unknown card or token, count < 1,
 * printing the card lacks, size, then per line ban and copy limit, then ownership), or
 * undefined for a legal deck.
 */
export function deckProblem(lines: DeckCard[], ctx: DeckRuleContext): DeckProblem | undefined {
	for (const line of lines) {
		const card = deckCard(ctx, line.card_id);
		if (!card) return problem("deck_unknown_card", { card: line.card_id });
		if (line.count < 1) return problem("deck_bad_count", { card: line.card_id });
		if (!card.printings.some((printing) => printing.style === line.printing)) return problem("deck_no_printing", { card: line.card_id, printing: line.printing });
	}
	const size = deckSize(lines);
	if (size < DECK_MIN) return problem("deck_too_small", { min: DECK_MIN, count: size });
	if (size > DECK_MAX) return problem("deck_too_large", { max: DECK_MAX, count: size });
	for (const line of lines) {
		const limit = limitOf(ctx, line.card_id);
		if (limit === 0) return problem("deck_banned", { card: line.card_id });
		if (copiesOf(lines, line.card_id) > limit) return problem("deck_over_limit", { card: line.card_id, limit });
	}
	for (const line of lines) {
		const have = ownedOf(ctx, line.card_id, line.printing);
		if (line.count > have) return problem("deck_not_owned", { card: line.card_id, printing: line.printing, have });
	}
	return undefined;
}

/** Why one more copy of this card in this printing cannot go in, or undefined when it can. */
export function addBlock(lines: DeckCard[], id: string, printing: PrintingStyle, ctx: DeckRuleContext): DeckProblem | undefined {
	const card = deckCard(ctx, id);
	if (!card) return problem("deck_unknown_card", { card: id });
	if (deckSize(lines) >= DECK_MAX) return problem("deck_full", { max: DECK_MAX });
	const limit = limitOf(ctx, id);
	if (limit === 0) return problem("deck_banned", { card: id });
	if (copiesOf(lines, id) >= limit) return problem("deck_over_limit", { card: id, limit });
	const have = ownedOf(ctx, id, printing);
	const inDeck = lines.find((line) => line.card_id === id && line.printing === printing)?.count ?? 0;
	if (inDeck >= have) return problem("deck_not_owned", { card: id, printing, have });
	return undefined;
}

/** One more copy of a card in a printing: that line grows, or a new line opens at the end. */
export function addCopy(lines: DeckCard[], id: string, printing: PrintingStyle): DeckCard[] {
	if (!lines.some((line) => line.card_id === id && line.printing === printing)) return [...lines, { card_id: id, printing, count: 1 }];
	return lines.map((line) => (line.card_id === id && line.printing === printing ? { ...line, count: line.count + 1 } : line));
}

/** One copy fewer; the line goes when its last copy does. */
export function removeCopy(lines: DeckCard[], id: string, printing: PrintingStyle): DeckCard[] {
	return lines.flatMap((line) => (line.card_id === id && line.printing === printing ? (line.count > 1 ? [{ ...line, count: line.count - 1 }] : []) : [line]));
}

/** Lines by card name, then printing in the card's own printing order. Returns a new array. */
export function sortLines(lines: DeckCard[], cards: Record<string, CardInfo>): DeckCard[] {
	const printingIndex = (line: DeckCard) => cards[line.card_id]?.printings.findIndex((printing) => printing.style === line.printing) ?? -1;
	return [...lines].sort((a, b) => {
		const byName = (cards[a.card_id]?.name ?? a.card_id).localeCompare(cards[b.card_id]?.name ?? b.card_id);
		return byName !== 0 ? byName : printingIndex(a) - printingIndex(b);
	});
}

/** The printing Enter adds by default: the card's first owned printing, else its first. */
export function defaultPrinting(card: CardInfo, owned: OwnedCounts): PrintingStyle {
	const first = card.printings.find((printing) => (owned[card.id]?.[printing.style] ?? 0) > 0);
	return (first ?? card.printings[0])?.style ?? "normal";
}
