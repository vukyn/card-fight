import type { CardInfo, Keyword } from "@/types";
import { CATALOG_VI } from "./cards";
import { KEYWORDS } from "./keywords";

/**
 * The catalogue for the settings language preview: `CATALOG_VI` with Goblin Scout's bilingual effect (`loc`),
 * as the server serves it, so switching the text language changes the preview.
 */
export const SETTINGS_CATALOG: Record<string, CardInfo> = {
  ...CATALOG_VI,
  goblin_scout: { ...CATALOG_VI.goblin_scout, loc: { effects: [{ vi: "rút 1 lá.", en: "draw 1 card." }] } },
};

/** `KEYWORDS` with the English label of `Xuống mộ` (the glossary's), for the same preview. */
export const SETTINGS_KEYWORDS: Keyword[] = KEYWORDS.map((keyword) =>
  keyword.id === "graveyard" ? { ...keyword, label_en: "Sent to Graveyard" } : keyword,
);
