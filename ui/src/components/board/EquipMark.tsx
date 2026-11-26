import { Flex, Text } from "@chakra-ui/react";
import { LuSword } from "react-icons/lu";

export interface EquipMarkProps {
	/** The Phép/Bẫy zone (0-based) holding the equip; shown 1-based, the same on the spell and on its monster. */
	zone: number;
}

/**
 * The link between an equip spell and its monster: the same small badge (a sword and the spell's
 * zone number) sits on the spell's zone and on the monster's slot. Sight only; both zones say it
 * in their accessible names.
 */
export function EquipMark({ zone }: EquipMarkProps) {
	return (
		<Flex
			aria-hidden
			data-equip-mark={zone}
			align="center"
			gap="0.5"
			h="18px"
			px="1.5"
			rounded="full"
			bg="card.spell"
			color="card.spellInk"
			borderWidth="1px"
			borderColor="card.spellRim"
			boxShadow="0 1px 4px rgba(0, 0, 0, 0.5)"
			flexShrink={0}
			css={{ "& svg": { width: "10px", height: "10px", strokeWidth: 2.5 } }}
		>
			<LuSword />
			<Text as="span" fontSize="2xs" fontWeight="800" lineHeight="1">
				{zone + 1}
			</Text>
		</Flex>
	);
}
