import { useTranslation } from "react-i18next";
import { Button, chakra, Flex, HStack, Stack, Text } from "@chakra-ui/react";
import type { MyDeckSummary } from "@/types";

export interface DeckListProps {
	decks: MyDeckSummary[];
	onCreate(): void;
	onEdit(deck: MyDeckSummary): void;
	onDelete(deck: MyDeckSummary): void;
}

/** The account's decks: name and size with `Sửa` / `Xoá` each, and `Tạo deck`. Buttons keep their own Tab / Enter. */
export function DeckList({ decks, onCreate, onEdit, onDelete }: DeckListProps) {
	const { t } = useTranslation();
	return (
		<Stack gap="4">
			<HStack justify="space-between">
				<Text fontSize="sm" color="panel.muted">
					{t("decks.list.rules")}
				</Text>
				<Button onClick={onCreate} bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }}>
					{t("decks.createTitle")}
				</Button>
			</HStack>
			{decks.length === 0 ? (
				<Flex align="center" justify="center" minH="32" px="4" textAlign="center" borderWidth="1px" borderStyle="dashed" borderColor="whiteAlpha.300" rounded="md">
					<Text fontSize="sm" color="panel.muted">
						{t("decks.list.empty")}
					</Text>
				</Flex>
			) : (
				<chakra.ul listStyleType="none" display="flex" flexDirection="column" gap="2" aria-label={t("decks.list.ariaLabel")}>
					{decks.map((deck) => (
						<chakra.li key={deck.id} data-my-deck={deck.id} px="4" py="3" rounded="md" borderWidth="1px" borderColor="table.zoneLine" bg="blackAlpha.300">
							<HStack justify="space-between" gap="3">
								<Stack gap="0" minW="0">
									<Text fontWeight="700" color="panel.fg" truncate>
										{deck.name}
									</Text>
									<Text fontSize="xs" color="panel.muted">
										{t("decks.list.size", { size: deck.size })}
									</Text>
								</Stack>
								<HStack gap="2" flexShrink={0}>
									<Button size="sm" variant="outline" color="panel.fg" aria-label={t("decks.list.editAria", { name: deck.name })} onClick={() => onEdit(deck)}>
										{t("decks.list.edit")}
									</Button>
									<Button size="sm" variant="outline" color="stat.atk" aria-label={t("decks.list.deleteAria", { name: deck.name })} onClick={() => onDelete(deck)}>
										{t("decks.delete")}
									</Button>
								</HStack>
							</HStack>
						</chakra.li>
					))}
				</chakra.ul>
			)}
		</Stack>
	);
}
