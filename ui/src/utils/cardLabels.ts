import { i18n } from "@/i18n";
import type { PrintingStyle, Rarity } from "@/types";

/** Every rarity, lowest first. */
export const RARITIES: Rarity[] = ["common", "rare", "epic", "legendary"];

/** A rarity's name in the interface language. */
export const rarityLabel = (rarity: Rarity): string => i18n.t(`cards.rarity.${rarity}`, { defaultValue: rarity });

/** A printing style's name in the interface language. */
export const printingLabel = (style: PrintingStyle): string => i18n.t(`cards.printing.${style}`, { defaultValue: style });
