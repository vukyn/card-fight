import type { PrintingStyle, Rarity } from "@/types";

export const RARITY_LABEL: Record<Rarity, string> = {
	common: "Thường",
	rare: "Hiếm",
	epic: "Sử thi",
	legendary: "Huyền thoại",
};

export const PRINTING_LABEL: Record<PrintingStyle, string> = {
	normal: "Thường",
	fullart: "Tràn viền",
	foil: "Foil",
	colorless: "Không màu",
	manga: "Manga",
};
