import { Text } from "@chakra-ui/react";
import type { Tag } from "@/types";
import { tagLabel } from "@/utils";

export interface TagLineProps {
	/** Tag ids of the card; absent or empty renders nothing. */
	tagIds?: string[];
	/** Tag catalogue for the labels (already in the text language); without it the ids show. */
	tags?: Tag[];
}

/** The `Nhóm: <label>` line of a detail panel. A card with no tags has no line; never drawn on a card face. */
export function TagLine({ tagIds, tags }: TagLineProps) {
	if (!tagIds || tagIds.length === 0) return null;
	return (
		<Text data-tags={tagIds.join(" ")} fontSize="sm" color="panel.fg">
			Nhóm:{" "}
			<Text as="span" fontWeight="700">
				{tagIds.map((id) => tagLabel(id, tags)).join(", ")}
			</Text>
		</Text>
	);
}
