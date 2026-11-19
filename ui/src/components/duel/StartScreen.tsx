import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";

/** One entry of GET /api/decks: `key` is what POST /api/matches takes, `name` is shown. */
export interface DeckOption {
	key: string;
	name: string;
}

export interface StartScreenProps {
	decks: DeckOption[];
	/** Key of your chosen deck. */
	humanDeck: string;
	/** Key of Claude's chosen deck. */
	agentDeck: string;
	/** Which control the keyboard cursor is on. */
	focused: "human" | "agent" | "start";
	/** Why the last start failed (server message). */
	error?: string;
}

/** The deck picker shown before a match: your deck, Claude's deck, then start. */
export function StartScreen({ decks, humanDeck, agentDeck, focused, error }: StartScreenProps) {
	return (
		<Flex
			as="main"
			aria-label="Chọn deck"
			minH="100dvh"
			align="center"
			justify="center"
			px="4"
			color="panel.fg"
			bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)"
		>
			<Stack
				gap="6"
				w="full"
				maxW="lg"
				p="8"
				rounded="2xl"
				bg="panel.bg"
				borderWidth="1px"
				borderColor="table.zoneLine"
				boxShadow="0 24px 64px rgba(0, 0, 0, 0.55)"
			>
				<Stack gap="1" textAlign="center">
					<Heading as="h1" size="2xl" fontWeight="800" letterSpacing="tight">
						Card Fight
					</Heading>
					<Text fontSize="sm" color="panel.muted">
						Đấu bài 1 chọi 1 với Claude
					</Text>
				</Stack>

				<DeckPicker label="Deck của bạn" decks={decks} value={humanDeck} focused={focused === "human"} />
				<DeckPicker label="Deck của Claude" decks={decks} value={agentDeck} focused={focused === "agent"} />

				<Button
					size="lg"
					data-focused={focused === "start" || undefined}
					aria-current={focused === "start" ? "true" : undefined}
					bg="cursor.ring"
					color="cursor.ink"
					fontWeight="700"
					_hover={{ bg: "cursor.ring" }}
					{...(focused === "start" && {
						outline: "3px solid",
						outlineColor: "cursor.ring",
						outlineOffset: "3px",
						boxShadow: "0 0 18px {colors.cursor.ring}",
					})}
				>
					Bắt đầu đấu với Claude
				</Button>

				{error && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							Không bắt đầu được ván
						</Text>
						<Text fontSize="sm" color="panel.fg">
							{error}
						</Text>
					</Box>
				)}

				<Text fontSize="xs" color="panel.muted" textAlign="center">
					<Kbd size="sm">↑↓</Kbd> chọn ô · <Kbd size="sm">←→</Kbd> đổi deck · <Kbd size="sm">Enter</Kbd> bắt đầu
				</Text>
			</Stack>
		</Flex>
	);
}

/** One deck choice: every deck as a chip, the chosen one filled; the row ringed when focused. */
function DeckPicker({ label, decks, value, focused }: { label: string; decks: DeckOption[]; value: string; focused: boolean }) {
	return (
		<Stack gap="2" data-focused={focused || undefined}>
			<Text fontSize="sm" fontWeight="600" color={focused ? "cursor.ring" : "panel.fg"}>
				{label}
			</Text>
			<HStack
				role="radiogroup"
				aria-label={label}
				aria-current={focused ? "true" : undefined}
				gap="2"
				p="1.5"
				rounded="lg"
				flexWrap="wrap"
				bg="blackAlpha.400"
				borderWidth="1px"
				borderColor={focused ? "cursor.ring" : "table.zoneLine"}
				{...(focused && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
			>
				{decks.map((deck) => {
					const chosen = deck.key === value;
					return (
						<Box
							key={deck.key}
							data-deck={deck.key}
							role="radio"
							aria-checked={chosen}
							flex="1"
							minW="24"
							px="3"
							py="2"
							rounded="md"
							textAlign="center"
							fontSize="sm"
							fontWeight={chosen ? "700" : "500"}
							bg={chosen ? "cursor.ring" : "transparent"}
							color={chosen ? "cursor.ink" : "panel.fg"}
						>
							{chosen && (
								<Box as="span" aria-hidden me="1">
									▸
								</Box>
							)}
							{deck.name}
						</Box>
					);
				})}
			</HStack>
		</Stack>
	);
}
