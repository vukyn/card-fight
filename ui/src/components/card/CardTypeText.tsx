import { Text, type TextProps } from "@chakra-ui/react";
import type { Card } from "@/types";
import { cardTypeLine } from "@/utils";

/**
 * A spell's or trap's type in words ("PHÉP · Trang bị", "BẪY") for the panels beside a detail face,
 * which shows the type only as colour, shape and the emblem's icon. Nothing for a monster.
 */
export function CardTypeText({ card, ...props }: { card: Card } & TextProps) {
	const line = cardTypeLine(card);
	if (!line) return null;
	return (
		<Text data-card-type fontSize="sm" color="panel.fg" fontWeight="600" {...props}>
			{line}
		</Text>
	);
}
