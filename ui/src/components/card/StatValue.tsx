import { VisuallyHidden } from "@chakra-ui/react";
import type { CardSize } from "./faceProps";

/** "ATK 5" at detail size; the bare number on the table, with the label kept for screen readers. */
export function StatValue({ label, value, size }: { label: "ATK" | "DEF"; value: number; size: CardSize }) {
	if (size === "detail") return <>{`${label} ${value}`}</>;
	return (
		<>
			<VisuallyHidden>{`${label} `}</VisuallyHidden>
			{value}
		</>
	);
}
