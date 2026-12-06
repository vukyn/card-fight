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
	return (
		<Stack gap="4">
			<HStack justify="space-between">
				<Text fontSize="sm" color="panel.muted">
					Deck 20-30 lá, tối đa 3 bản mỗi lá, chỉ dùng lá bạn có.
				</Text>
				<Button onClick={onCreate} bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }}>
					Tạo deck
				</Button>
			</HStack>
			{decks.length === 0 ? (
				<Flex align="center" justify="center" minH="32" px="4" textAlign="center" borderWidth="1px" borderStyle="dashed" borderColor="whiteAlpha.300" rounded="md">
					<Text fontSize="sm" color="panel.muted">
						Bạn chưa có deck nào. Mở gói ở Cửa hàng để có thêm lá, rồi Tạo deck.
					</Text>
				</Flex>
			) : (
				<chakra.ul listStyleType="none" display="flex" flexDirection="column" gap="2" aria-label="Deck của tôi">
					{decks.map((deck) => (
						<chakra.li key={deck.id} data-my-deck={deck.id} px="4" py="3" rounded="md" borderWidth="1px" borderColor="table.zoneLine" bg="blackAlpha.300">
							<HStack justify="space-between" gap="3">
								<Stack gap="0" minW="0">
									<Text fontWeight="700" color="panel.fg" truncate>
										{deck.name}
									</Text>
									<Text fontSize="xs" color="panel.muted">
										{deck.size} lá
									</Text>
								</Stack>
								<HStack gap="2" flexShrink={0}>
									<Button size="sm" variant="outline" color="panel.fg" aria-label={`Sửa ${deck.name}`} onClick={() => onEdit(deck)}>
										Sửa
									</Button>
									<Button size="sm" variant="outline" color="stat.atk" aria-label={`Xoá ${deck.name}`} onClick={() => onDelete(deck)}>
										Xoá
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
