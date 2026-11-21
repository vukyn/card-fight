import { Box } from "@chakra-ui/react";
import { ParchmentFace } from "./ParchmentFace";
import { CARD_RADIUS, type FaceProps } from "./faceProps";

/** "Không màu": the normal face in greyscale, art included. */
export function ColorlessFace(props: FaceProps) {
	return (
		<Box w="100%" h="100%" rounded={CARD_RADIUS[props.size]} filter="grayscale(1)">
			<ParchmentFace {...props} />
		</Box>
	);
}
