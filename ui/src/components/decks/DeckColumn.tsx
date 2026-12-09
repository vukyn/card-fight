import type { RefObject } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, chakra, Flex, HStack, Input, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, DeckCard } from "@/types";
import { DECK_MAX, DECK_MIN, printingLabel } from "@/utils";

export interface DeckColumnProps {
	name: string;
	onNameChange(name: string): void;
	nameRef?: RefObject<HTMLInputElement | null>;
	/** Lines in display order (card name, then printing). */
	lines: DeckCard[];
	cards: Record<string, CardInfo>;
	/** Why one more copy of a line cannot go in; undefined when it can. */
	addBlockOf(line: DeckCard): string | undefined;
	onAdd(line: DeckCard): void;
	onRemove(line: DeckCard): void;
	/** The selected line (↑↓ while the column has the keyboard); -1 for none. */
	selected: number;
	onSelect(index: number): void;
	/** The column has the keyboard (Tab): it is ringed and the selected line shows. */
	active: boolean;
	/** The first broken rule (deck or name), or undefined when the deck can be saved. */
	problem?: string;
	onSave(): void;
	saving?: boolean;
	/** The server refused the last save: its message. */
	saveError?: string;
	/** The last save went through and nothing changed since. */
	saved?: boolean;
}

/** The deck being built: name, `N / 30`, the first broken rule, its lines with `−` / `+`, and `Lưu`. */
export function DeckColumn({ name, onNameChange, nameRef, lines, cards, addBlockOf, onAdd, onRemove, selected, onSelect, active, problem, onSave, saving = false, saveError, saved = false }: DeckColumnProps) {
	const { t } = useTranslation();
	const size = lines.reduce((sum, line) => sum + line.count, 0);
	return (
		<Stack
			as="section"
			aria-label={t("decks.column.ariaLabel")}
			gap="3"
			p="3"
			rounded="md"
			borderWidth="1px"
			borderColor={active ? "cursor.ring" : "table.zoneLine"}
			data-active={active || undefined}
			{...(active && { outline: "2px solid", outlineColor: "cursor.ring" })}
		>
			<Stack gap="1">
				<chakra.label htmlFor="deck-name" fontSize="xs" fontWeight="600" color="panel.muted">
					{t("decks.column.name")}
				</chakra.label>
				<Input id="deck-name" ref={nameRef} size="sm" maxLength={40} value={name} placeholder={t("decks.column.namePlaceholder")} onChange={(event) => onNameChange(event.target.value)} />
			</Stack>
			<HStack justify="space-between">
				<Text data-deck-count fontSize="lg" fontWeight="800" color={size >= DECK_MIN && size <= DECK_MAX ? "panel.fg" : "panel.muted"}>
					{size} / {DECK_MAX}
				</Text>
				<Button size="sm" onClick={onSave} disabled={problem !== undefined || saving} bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} data-native-keys>
					{t("common.save")}
				</Button>
			</HStack>
			<Text role="status" fontSize="xs" color={problem ? "stat.atk" : "panel.muted"} minH="4">
				{problem ?? (saved ? t("decks.column.saved") : t("decks.column.valid"))}
			</Text>
			{saveError && (
				<Box role="alert" px="2" py="1.5" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
					<Text fontSize="xs" color="stat.atk" fontWeight="600">
						{t("decks.column.saveFailed")}
					</Text>
					<Text fontSize="xs" color="panel.fg">
						{saveError}
					</Text>
				</Box>
			)}
			{lines.length === 0 ? (
				<Text fontSize="sm" color="panel.muted">
					{t("decks.column.empty")}
				</Text>
			) : (
				<chakra.ul listStyleType="none" display="flex" flexDirection="column" gap="1" maxH="60vh" overflowY="auto">
					{lines.map((line, index) => {
						const card = cards[line.card_id];
						const label = `${card?.name ?? line.card_id} (${printingLabel(line.printing)})`;
						const blocked = addBlockOf(line);
						const current = active && index === selected;
						return (
							<chakra.li
								key={`${line.card_id}:${line.printing}`}
								data-deck-line={`${line.card_id}:${line.printing}`}
								aria-current={current ? "true" : undefined}
								onClick={() => onSelect(index)}
								rounded="sm"
								px="1.5"
								py="1"
								bg={current ? "whiteAlpha.200" : "transparent"}
								outline={current ? "2px solid" : "none"}
								outlineColor="cursor.ring"
							>
								<Flex align="center" gap="2">
									<Text flex="1" minW="0" fontSize="sm" color="panel.fg" truncate title={label}>
										{card?.name ?? line.card_id}{" "}
										<Text as="span" color="panel.muted" fontSize="xs">
											{printingLabel(line.printing)}
										</Text>
									</Text>
									<Button size="2xs" variant="outline" color="panel.fg" aria-label={t("decks.column.removeOne", { label })} onClick={() => onRemove(line)} data-native-keys>
										−
									</Button>
									<Text fontSize="sm" fontWeight="700" w="6" textAlign="center">
										{line.count}
									</Text>
									<Button size="2xs" variant="outline" color="panel.fg" aria-label={t("decks.column.addOne", { label })} title={blocked} disabled={blocked !== undefined} onClick={() => onAdd(line)} data-native-keys>
										+
									</Button>
								</Flex>
							</chakra.li>
						);
					})}
				</chakra.ul>
			)}
		</Stack>
	);
}
