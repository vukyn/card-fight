import type { Skin } from "@/types";

/** Card skins in toolbar / cycle order; the first one is the default. */
export const SKINS: { id: Skin; label: string }[] = [
	{ id: "parchment", label: "Giấy cổ" },
	{ id: "fullart", label: "Ảnh tràn viền" },
];

export const DEFAULT_SKIN: Skin = "parchment";
