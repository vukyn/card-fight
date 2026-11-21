import { Box } from "@chakra-ui/react";
import { ParchmentFace } from "./ParchmentFace";
import { CARD_RADIUS, type FaceProps } from "./faceProps";

// A wide rainbow band, translucent so the card stays readable under it.
const SHEEN =
	"linear-gradient(115deg, transparent 0%, rgba(255, 90, 90, 0.14) 20%, rgba(255, 220, 90, 0.14) 35%, rgba(90, 255, 160, 0.14) 50%, rgba(90, 170, 255, 0.14) 65%, rgba(190, 110, 255, 0.14) 80%, transparent 100%)";

/**
 * "Foil": the normal face under a slow rainbow sheen (`foilSheen` keyframes live in the theme).
 * Reduced motion keeps the sheen but parks it, so nothing moves.
 */
export function FoilFace(props: FaceProps) {
	return (
		<Box position="relative" w="100%" h="100%">
			<ParchmentFace {...props} />
			<Box
				aria-hidden
				data-sheen
				pointerEvents="none"
				position="absolute"
				inset="0"
				rounded={CARD_RADIUS[props.size]}
				bgImage={SHEEN}
				bgSize="250% 250%"
				bgPos="0% 50%"
				animationName="foilSheen"
				animationDuration="5s"
				animationTimingFunction="linear"
				animationIterationCount="infinite"
				css={{ "@media (prefers-reduced-motion: reduce)": { animation: "none", backgroundPosition: "50% 50%" } }}
			/>
		</Box>
	);
}
