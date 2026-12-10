import { Box, Flex, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";

/** The top of the Mực nước scale (RUL-020); the engine clamps the shared level to 0..5. */
export const WATER_MAX = 5;

export interface WaterLevelProps {
	/** The shared Mực nước; the server omits it at 0. */
	level?: number;
}

/**
 * The table's Mực nước (RUL-020): one public level for both players, as a pill with five pips lit up to the level.
 * Pure display; the engine owns the rule (a rising level sends low-DEF monsters back to hand).
 */
export function WaterLevel({ level = 0 }: WaterLevelProps) {
	const { t } = useTranslation();
	const shown = Math.min(Math.max(Math.trunc(level), 0), WATER_MAX);
	return (
		<Flex
			data-water-level={shown}
			role="img"
			aria-label={t("duel.board.waterLevel", { level: shown, max: WATER_MAX })}
			align="center"
			gap="2"
			px="2.5"
			py="0.5"
			rounded="full"
			bg="water.bg"
			color="water.fg"
			fontSize="xs"
			fontWeight="700"
			whiteSpace="nowrap"
			flexShrink={0}
		>
			<Text as="span" aria-hidden>
				{t("duel.board.waterLevel", { level: shown, max: WATER_MAX })}
			</Text>
			<Flex aria-hidden gap="1" align="center">
				{Array.from({ length: WATER_MAX }, (_, index) => (
					<Box key={index} data-pip={index < shown ? "on" : "off"} w="2" h="2" rounded="full" bg={index < shown ? "water.pipOn" : "water.pipOff"} />
				))}
			</Flex>
		</Flex>
	);
}
