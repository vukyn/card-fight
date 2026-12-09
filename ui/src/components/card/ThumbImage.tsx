import { useState } from "react";
import { Image, type ImageProps } from "@chakra-ui/react";
import { thumbUrl } from "@/utils";

export interface ThumbImageProps extends Omit<ImageProps, "src" | "onError"> {
	/** The full art URL (`/cards/img/<file>`). */
	src: string;
}

/**
 * A plain image of a card's art at a small size: it loads the art's thumbnail (`thumbUrl`) and
 * falls back to the full art when the thumbnail fails. Faces use `CardArt` instead.
 */
export function ThumbImage({ src, ...rest }: ThumbImageProps) {
	// Remember WHICH thumbnail failed, so a new src gets its own attempt without an effect.
	const [failedThumb, setFailedThumb] = useState<string>();
	const small = thumbUrl(src);
	const current = small && small !== failedThumb ? small : src;
	return <Image {...rest} src={current} onError={() => current === small && setFailedThumb(small)} />;
}
