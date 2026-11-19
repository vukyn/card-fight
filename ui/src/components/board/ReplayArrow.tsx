import { useId } from "react";
import { Box } from "@chakra-ui/react";

export interface ReplayArrowProps {
	/** Source and target boxes in viewport coordinates (getBoundingClientRect). */
	from: DOMRect;
	to: DOMRect;
}

// Distance kept between the arrow tip and the target's centre, so the head stays readable on the card.
const TIP_GAP = 18;
// How far the curve bows sideways, as a share of the arrow's length.
const BOW = 0.18;

/** Presentational overlay: a curved arrow from one box to another, drawn over the whole viewport. */
export function ReplayArrow({ from, to }: ReplayArrowProps) {
	const markerId = `replay-arrow-${useId().replace(/[^a-zA-Z0-9_-]/g, "")}`;
	const x1 = from.left + from.width / 2;
	const y1 = from.top + from.height / 2;
	const x2Centre = to.left + to.width / 2;
	const y2Centre = to.top + to.height / 2;
	const dx = x2Centre - x1;
	const dy = y2Centre - y1;
	const length = Math.hypot(dx, dy) || 1;
	const x2 = x2Centre - (dx / length) * TIP_GAP;
	const y2 = y2Centre - (dy / length) * TIP_GAP;
	// Control point: the midpoint pushed out along the normal.
	const cx = (x1 + x2) / 2 - (dy / length) * length * BOW;
	const cy = (y1 + y2) / 2 + (dx / length) * length * BOW;

	return (
		<Box
			as="svg"
			aria-hidden
			data-testid="replay-arrow"
			position="fixed"
			inset="0"
			w="100vw"
			h="100vh"
			pointerEvents="none"
			zIndex="overlay"
			color="replay.arrow"
			overflow="visible"
		>
			<defs>
				<marker id={markerId} viewBox="0 0 10 10" refX="5" refY="5" markerWidth="5" markerHeight="5" orient="auto-start-reverse">
					<path d="M 0 0 L 10 5 L 0 10 z" fill="currentColor" />
				</marker>
			</defs>
			<circle cx={x1} cy={y1} r="6" fill="currentColor" opacity="0.85" />
			<path
				d={`M ${x1} ${y1} Q ${cx} ${cy} ${x2} ${y2}`}
				fill="none"
				stroke="currentColor"
				strokeWidth="5"
				strokeLinecap="round"
				markerEnd={`url(#${markerId})`}
				style={{ filter: "drop-shadow(0 0 6px rgba(0, 0, 0, 0.6))" }}
			/>
		</Box>
	);
}
