import { useTranslation } from "react-i18next";
import { Text } from "@chakra-ui/react";

/** The "Sắp ra mắt" mark of a pack on the shelf that cannot be bought yet (`coming_soon`, CRD-006). */
export function ComingSoonBadge() {
	const { t } = useTranslation();
	return (
		<Text
			as="span"
			data-coming-soon
			px="3"
			py="1"
			rounded="full"
			bg="cursor.ring"
			color="cursor.ink"
			fontSize="xs"
			fontWeight="800"
			letterSpacing="wider"
			textTransform="uppercase"
			boxShadow="0 4px 12px rgba(0, 0, 0, 0.5)"
			whiteSpace="nowrap"
		>
			{t("shop.comingSoon")}
		</Text>
	);
}
