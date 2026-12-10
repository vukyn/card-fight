import { Fragment, type ReactNode } from "react";
import { Box, Button, Flex, HStack, Kbd, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";

export interface PhaseButton {
	/** Shortcut letter, e.g. "T"; also the button's identity. */
	key: string;
	label: string;
	enabled: boolean;
	focused: boolean;
}

export interface PlayerStripProps {
	who: "me" | "opponent";
	label: string;
	hp: number;
	/** Cards in hand; shown as a face-down count for the opponent. */
	handCount?: number;
	isTurn: boolean;
	buttons?: PhaseButton[];
	/** Extra status shown before the hand count, e.g. the agent's state. */
	status?: ReactNode;
	/** The HP box is a legal target: a direct attack, offered when the defender's field is empty, or for a Bay attacker past monsters when no taunt monster stands. */
	hpTarget?: boolean;
	/** The keyboard cursor stands on the HP box. */
	hpCursor?: boolean;
	/** Turn wards active on this side (a trap's "no destroy" / "no damage" for the turn): one pill each. */
	wards?: ("destroy" | "damage")[];
	/** A Royal Edict keeps this side from taking battle damage this turn (EFX-080); one more pill. */
	noBattleDamage?: boolean;
	/** Whether `L` opens the log; its key hint goes while the log is hidden (settings). Default true. */
	logKey?: boolean;
}

const KEY_HINTS = [
	{ keys: "←↑→↓", text: "duel.board.keyMove" },
	{ keys: "Enter", text: "duel.board.keySelect" },
	{ keys: "Esc", text: "duel.board.keyCancel" },
	{ keys: "L", text: "duel.board.keyLog" },
] as const;

/** A player's row: HP, whose turn it is, and either the opponent's hand count or your key hints and phase buttons. */
export function PlayerStrip({ who, label, hp, handCount, isTurn, buttons = [], status, hpTarget = false, hpCursor = false, logKey = true, wards = [], noBattleDamage = false }: PlayerStripProps) {
	const { t } = useTranslation();
	const hints = logKey ? KEY_HINTS : KEY_HINTS.filter((hint) => hint.keys !== "L");
	return (
		<Flex
			as="section"
			aria-label={label}
			data-who={who}
			data-turn={isTurn || undefined}
			align="center"
			gap="4"
			px="3"
			py="2"
			rounded="xl"
			bg="blackAlpha.400"
			borderWidth="1px"
			borderColor={isTurn ? "cursor.ring" : "transparent"}
		>
			<HStack gap="2" flexShrink={0}>
				<Text fontWeight="600" color="panel.fg">
					{label}
				</Text>
				<Flex
					// Anchor for overlays that point at a player's HP (a replayed direct attack).
					data-hp
					data-target={hpTarget || undefined}
					role={hpTarget ? "group" : undefined}
					aria-label={hpTarget ? t("duel.board.hpTarget", { label, hp }) : undefined}
					aria-current={hpCursor ? "true" : undefined}
					align="baseline"
					gap="1"
					px="2.5"
					py="0.5"
					rounded="md"
					bg="blackAlpha.600"
					borderWidth="1px"
					borderColor="stat.atk"
					// Same language as a targetable field slot: a red glow around the box.
					boxShadow={hpTarget ? "0 0 0 2px {colors.stat.atk}, 0 0 16px {colors.stat.atk}" : undefined}
				>
					<Text as="span" fontSize="xs" fontWeight="600" color="stat.atk">
						HP
					</Text>
					<Text as="span" fontSize="lg" fontWeight="800" color="panel.fg" fontVariantNumeric="tabular-nums">
						{hp}
					</Text>
				</Flex>
				{isTurn && (
					<Text
						fontSize="xs"
						fontWeight="700"
						px="2"
						py="0.5"
						rounded="full"
						bg="cursor.ring"
						color="cursor.ink"
					>
						{t("duel.board.currentTurn")}
					</Text>
				)}
			</HStack>

			{wards.map((ward) => (
				<WardPill key={ward} ward={ward} />
			))}
			{noBattleDamage && <WardPill ward="battle" />}

			<Box flex="1" />

			{status}

			{who === "opponent" && handCount !== undefined && <HandCount count={handCount} />}

			{who === "me" && (
				<>
					{/* Below xl the buttons leave the hint a sliver: it wraps a word per line, grows the
					    strip and pushes the opponent's HP box (a direct-attack target) off the top. */}
					<Text as="p" fontSize="xs" color="panel.muted" display={{ base: "none", xl: "block" }}>
						{hints.map((hint, index) => (
							<Fragment key={hint.keys}>
								{index > 0 && " · "}
								<Kbd size="sm">{hint.keys}</Kbd> {t(hint.text)}
							</Fragment>
						))}
					</Text>
					{buttons.length > 0 && (
						<HStack gap="2" flexShrink={0}>
							{buttons.map((button) => (
								<Button
									key={button.key}
									size="sm"
									variant={button.focused ? "solid" : "outline"}
									disabled={!button.enabled}
									aria-current={button.focused ? "true" : undefined}
									aria-keyshortcuts={button.key}
									data-key={button.key}
									bg={button.focused ? "cursor.ring" : "blackAlpha.500"}
									color={button.focused ? "cursor.ink" : "panel.fg"}
									borderColor={button.focused ? "cursor.ring" : "table.zoneLine"}
									{...(button.focused && {
										outline: "3px solid",
										outlineColor: "cursor.ring",
										outlineOffset: "2px",
										boxShadow: "0 0 12px {colors.cursor.ring}",
									})}
									_hover={{ bg: button.focused ? "cursor.ring" : "blackAlpha.700" }}
								>
									{button.label} ({button.key})
								</Button>
							))}
						</HStack>
					)}
				</>
			)}
		</Flex>
	);
}

/** The opponent's hand as a small face-down fan plus its count. */
function HandCount({ count }: { count: number }) {
	const { t } = useTranslation();
	const shown = Math.min(count, 5);
	return (
		// Anchor for the opponent's draw flying into its hand.
		<HStack data-hand-count gap="2" flexShrink={0}>
			<Flex aria-hidden>
				{Array.from({ length: shown }, (_, index) => (
					<Box
						key={index}
						w="18px"
						h="26px"
						ms={index === 0 ? "0" : "-10px"}
						rounded="3px"
						bg="cardBack.bg"
						borderWidth="1.5px"
						borderColor="cardBack.edge"
						transform={`rotate(${(index - (shown - 1) / 2) * 6}deg)`}
					/>
				))}
			</Flex>
			<Text fontSize="sm" color="panel.fg">
				{t("duel.board.handCount", { count })}
			</Text>
		</HStack>
	);
}

const WARD_PILL = {
	destroy: { label: "duel.board.wardDestroy", hint: "duel.board.wardDestroyHint" },
	damage: { label: "duel.board.wardDamage", hint: "duel.board.wardDamageHint" },
	// EFX-080: Royal Edict's drawback on the side it negated.
	battle: { label: "duel.board.wardBattle", hint: "duel.board.wardBattleHint" },
} as const;

/** One turn ward as a pill; the hint is the tooltip and the accessible text. */
function WardPill({ ward }: { ward: keyof typeof WARD_PILL }) {
	const { t } = useTranslation();
	const label = t(WARD_PILL[ward].label);
	const hint = t(WARD_PILL[ward].hint);
	return (
		<Flex
			data-ward={ward}
			title={hint}
			align="center"
			px="2"
			py="0.5"
			rounded="full"
			bg="counter.ward.bg"
			color="counter.ward.fg"
			fontSize="xs"
			fontWeight="700"
			whiteSpace="nowrap"
			flexShrink={0}
		>
			{label}
			<Text as="span" srOnly>
				{`: ${hint}`}
			</Text>
		</Flex>
	);
}
