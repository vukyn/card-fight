"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { CatalogFilters, CatalogGrid } from "@/components/catalog";
import { ConfirmDialog } from "@/components/duel/ConfirmDialog";
import { errorText, type DeckProblem } from "@/i18n/errors";
import { useDeckEditorKeys, type DeckEditorZone } from "@/hooks";
import type { CardInfo, DeckCard, Faction, Keyword, MyDeck, PrintingStyle, SaveDeckRequest, Tag } from "@/types";
import {
	addBlock,
	addCopy,
	clampCursor,
	clearDeckDraft,
	deckDraftKey,
	deckSnapshot,
	deckProblem,
	catalogSeries,
	DEFAULT_FILTER,
	defaultPrinting,
	filterCatalog,
	readDeckDraft,
	catalogLimit,
	removeCopy,
	sortCatalog,
	sortLines,
	writeDeckDraft,
	type CatalogFilter,
	type DeckRuleContext,
	type OwnedCounts,
} from "@/utils";
import { DeckCardDetail } from "./DeckCardDetail";
import { DeckColumn } from "./DeckColumn";

/** Grid columns in the editor (the deck column takes the room the catalog's last two had). */
export const EDITOR_COLUMNS = 4;

/** `Sở hữu` starts on `Đã có`, and tokens never show: neither can go in a deck. */
const EDITOR_FILTER: CatalogFilter = { ...DEFAULT_FILTER, owned: "yes", token: "hide" };

export interface DeckEditorProps {
	/** The catalogue by id. */
	cards: Record<string, CardInfo>;
	/** The account's owned copies per card and printing. */
	owned: OwnedCounts;
	keywords?: Keyword[];
	/** Factions (Phe) for the filter and the faction names in costs. */
	factions?: Faction[];
	/** Tag catalogue for the detail's `Nhóm` line. */
	tags?: Tag[];
	/** The deck being edited; absent for a new deck. */
	deck?: MyDeck;
	/** Saves (POST for a new deck, PUT otherwise); rejects with the server's message. */
	onSave(body: SaveDeckRequest, id: number | undefined): Promise<{ id: number }>;
	/** Leave the editor (after the unsaved-changes confirm when needed). */
	onLeave(): void;
	/** Account name: unsaved changes are kept as a draft under it. Absent: no draft. */
	draftOwner?: string;
	/** Stories only: where drafts live (defaults to `localStorage`). */
	storage?: Storage;
}

const nameProblem = (name: string): DeckProblem | undefined => {
	const length = [...name.trim()].length;
	return length < 1 || length > 40 ? { code: "deck_bad_name", params: {} } : undefined;
};

/**
 * The deck editor: catalog filters and grid, the highlighted card with its printing choice, and
 * the deck column. Only legal decks save; unsaved changes stay in a per-account draft.
 */
export function DeckEditor({ cards, owned, keywords, factions, tags, deck, onSave, onLeave, draftOwner, storage }: DeckEditorProps) {
	const { t } = useTranslation();
	const [deckId, setDeckId] = useState(deck?.id);
	const draftKey = draftOwner !== undefined ? deckDraftKey(draftOwner, deckId) : undefined;
	// A draft left for this deck wins over the saved lines, with a notice.
	const [draft] = useState(() => (draftKey ? readDeckDraft(draftKey, storage) : undefined));
	const [baseline, setBaseline] = useState(() => deckSnapshot(deck?.name ?? "", deck?.cards ?? []));
	const [restored, setRestored] = useState(() => draft !== undefined && deckSnapshot(draft.name, draft.cards) !== baseline);
	const [name, setName] = useState(() => (restored && draft ? draft.name : (deck?.name ?? "")));
	const [rawLines, setLines] = useState<DeckCard[]>(() => (restored && draft ? draft.cards : (deck?.cards ?? [])));
	// Shown by the current card names: a language switch re-sorts the lines and never touches the baseline.
	const lines = useMemo(() => sortLines(rawLines, cards), [rawLines, cards]);
	const [filter, setFilter] = useState<CatalogFilter>(EDITOR_FILTER);
	const [cursor, setCursor] = useState(0);
	const [zone, setZone] = useState<DeckEditorZone>("grid");
	const [line, setLine] = useState(0);
	const [chosen, setChosen] = useState<Record<string, PrintingStyle>>({});
	const [saving, setSaving] = useState(false);
	const [saveError, setSaveError] = useState<unknown>();
	const [saved, setSaved] = useState(false);
	const [confirmLeave, setConfirmLeave] = useState(false);
	const searchRef = useRef<HTMLInputElement | null>(null);
	const nameRef = useRef<HTMLInputElement | null>(null);

	// The copy limit comes from the server's `limit` per card (data/limits.yaml), so `+` stops where a save would be refused.
	const ctx: DeckRuleContext = useMemo(() => ({ cards, owned, limit: catalogLimit(cards) }), [cards, owned]);
	const all = useMemo(() => Object.values(cards), [cards]);
	const visible = useMemo(() => sortCatalog(filterCatalog(all, filter, owned)), [all, filter, owned]);
	const index = clampCursor(cursor, visible.length);
	const highlighted = index >= 0 ? visible[index] : undefined;
	const lineIndex = clampCursor(line, lines.length);
	const dirty = deckSnapshot(name, lines) !== baseline;
	const nameOf = (id: string) => (cards[id] && !cards[id].token ? cards[id].name : id);
	const show = (found: DeckProblem | undefined) => (found ? errorText(found, nameOf) : undefined);
	const problemFound = deckProblem(lines, ctx) ?? nameProblem(name);
	const problem = show(problemFound);

	// Unsaved changes live in the draft; a clean editor leaves none behind.
	useEffect(() => {
		if (!draftKey) return;
		if (dirty) writeDeckDraft(draftKey, { name, cards: lines }, storage);
		else clearDeckDraft(draftKey, storage);
	}, [draftKey, dirty, name, lines, storage]);

	const printingOf = (card: CardInfo) => {
		const pick = chosen[card.id];
		return pick && card.printings.some((entry) => entry.style === pick) ? pick : defaultPrinting(card, owned);
	};

	const edit = (next: DeckCard[]) => {
		setLines(next);
		setSaveError(undefined);
		setSaved(false);
	};

	const add = (id: string, printing: PrintingStyle) => {
		if (addBlock(lines, id, printing, ctx) !== undefined) return;
		edit(addCopy(lines, id, printing));
	};
	const addHighlighted = () => highlighted && add(highlighted.id, printingOf(highlighted));
	const remove = (target: DeckCard) => edit(removeCopy(lines, target.card_id, target.printing));

	const cyclePrinting = (delta: -1 | 1) => {
		if (!highlighted || highlighted.printings.length === 0) return;
		const styles = highlighted.printings.map((entry) => entry.style);
		const at = styles.indexOf(printingOf(highlighted));
		const next = styles[(at + delta + styles.length) % styles.length];
		setChosen((current) => ({ ...current, [highlighted.id]: next }));
	};

	const save = async () => {
		if (problem !== undefined || saving) return;
		setSaving(true);
		setSaveError(undefined);
		const body: SaveDeckRequest = { name: name.trim(), cards: lines };
		try {
			const result = await onSave(body, deckId);
			if (draftKey) clearDeckDraft(draftKey, storage);
			setDeckId(result.id);
			setName(body.name);
			setBaseline(deckSnapshot(body.name, lines));
			setRestored(false);
			setSaved(true);
		} catch (failure) {
			setSaveError(failure);
		} finally {
			setSaving(false);
		}
	};

	const leave = () => {
		if (dirty) setConfirmLeave(true);
		else onLeave();
	};

	const changeFilter = (next: CatalogFilter) => {
		setFilter(next);
		setCursor((current) => clampCursor(current, filterCatalog(all, next, owned).length));
	};

	useDeckEditorKeys({
		zone,
		setZone,
		count: visible.length,
		columns: EDITOR_COLUMNS,
		cursor: index,
		setCursor,
		lineCount: lines.length,
		line: lineIndex,
		setLine,
		addHighlighted,
		addLine: () => lineIndex >= 0 && add(lines[lineIndex].card_id, lines[lineIndex].printing),
		removeLine: () => lineIndex >= 0 && remove(lines[lineIndex]),
		cyclePrinting,
		save: () => void save(),
		focusSearch: () => searchRef.current?.focus(),
		focusName: () => nameRef.current?.focus(),
		leave,
		blocked: confirmLeave,
	});

	// Keep the highlighted tile on screen while arrows walk the grid.
	const cursorId = highlighted?.id;
	useEffect(() => {
		if (cursorId === undefined) return;
		document.querySelector<HTMLElement>(`[data-catalog-tile="${CSS.escape(cursorId)}"]`)?.scrollIntoView?.({ block: "nearest" });
	}, [cursorId]);

	return (
		<Stack gap="4">
			<HStack justify="space-between" data-native-keys>
				<Heading as="h2" size="lg" fontWeight="700">
					{deck ? t("decks.editTitle", { name: deck.name }) : t("decks.createTitle")}
				</Heading>
				<Button variant="outline" onClick={leave}>
					{t("decks.backToList")}
				</Button>
			</HStack>
			{restored && (
				<HStack role="status" gap="3" px="3" py="2" rounded="md" borderWidth="1px" borderColor="cursor.ring" bg="blackAlpha.400" data-native-keys>
					<Text fontSize="sm" flex="1">
						{t("decks.draftRestored")}
					</Text>
					<Button
						size="xs"
						variant="outline"
						onClick={() => {
							setName(deck?.name ?? "");
							edit(deck?.cards ?? []);
							setRestored(false);
						}}
					>
						{t("decks.discardDraft")}
					</Button>
				</HStack>
			)}
			<Flex gap="5" align="start">
				<Box as="section" aria-label={t("catalog.filterRegion")} w="48" flexShrink={0} position="sticky" top="4">
					<CatalogFilters filter={filter} onChange={changeFilter} total={all.length} shown={visible.length} searchRef={searchRef} factions={factions} series={catalogSeries(all)} />
				</Box>
				<Box flex="1" minW="0" borderRadius="md" outline={zone === "grid" ? "2px solid" : "none"} outlineColor="cursor.ring" outlineOffset="4px" data-zone="grid">
					<CatalogGrid
						cards={visible}
						owned={owned}
						cursor={index}
						columns={EDITOR_COLUMNS}
						onPick={(picked) => {
							setCursor(picked);
							setZone("grid");
							const card = visible[picked];
							if (card) add(card.id, printingOf(card));
						}}
					/>
				</Box>
				<Box as="aside" aria-label={t("catalog.detailRegion")} w="64" flexShrink={0} position="sticky" top="4">
					{highlighted ? (
						<DeckCardDetail
							card={highlighted}
							keywords={keywords}
							factions={factions}
							tags={tags}
							owned={owned}
							printing={printingOf(highlighted)}
							onChoose={(style) => setChosen((current) => ({ ...current, [highlighted.id]: style }))}
							blocked={show(addBlock(lines, highlighted.id, printingOf(highlighted), ctx))}
							onAdd={addHighlighted}
						/>
					) : (
						<Text fontSize="sm" color="panel.muted">
							{t("decks.noMatch")}
						</Text>
					)}
				</Box>
				<Box w="72" flexShrink={0} position="sticky" top="4">
					<DeckColumn
						name={name}
						onNameChange={(next) => {
							setName(next);
							setSaveError(undefined);
							setSaved(false);
						}}
						nameRef={nameRef}
						lines={lines}
						cards={cards}
						addBlockOf={(target) => show(addBlock(lines, target.card_id, target.printing, ctx))}
						onAdd={(target) => add(target.card_id, target.printing)}
						onRemove={remove}
						selected={lineIndex}
						onSelect={(picked) => {
							setLine(picked);
							setZone("deck");
						}}
						active={zone === "deck"}
						problem={problem}
						onSave={() => void save()}
						saving={saving}
						saveError={saveError === undefined ? undefined : errorText(saveError, nameOf)}
						saved={saved && !dirty}
					/>
				</Box>
			</Flex>
			<Text fontSize="xs" color="panel.muted">
				<Kbd size="sm">←↑↓→</Kbd> {t("decks.keyPick")} · <Kbd size="sm">Enter</Kbd> {t("decks.keyAdd")} · <Kbd size="sm">[ ]</Kbd> {t("decks.keyPrinting")} · <Kbd size="sm">Tab</Kbd> {t("decks.keyZone")} · <Kbd size="sm">⌫</Kbd>{" "}
				{t("decks.keyRemove")} · <Kbd size="sm">/</Kbd> {t("decks.keySearch")} · <Kbd size="sm">N</Kbd> {t("decks.keyName")} · <Kbd size="sm">Ctrl+S</Kbd> {t("decks.keySave")} · <Kbd size="sm">Esc</Kbd> {t("decks.keyBack")}
			</Text>
			<ConfirmDialog
				open={confirmLeave}
				title={t("decks.leaveTitle")}
				body={t("decks.leaveBody")}
				confirmLabel={t("decks.leaveConfirm")}
				cancelLabel={t("decks.leaveStay")}
				onConfirm={() => {
					setConfirmLeave(false);
					if (draftKey) clearDeckDraft(draftKey, storage);
					onLeave();
				}}
				onCancel={() => setConfirmLeave(false)}
			/>
		</Stack>
	);
}
