import type { Faction } from "@/types";

/** The factions as GET /api/factions sends them, in order. */
export const FACTIONS: Faction[] = [
  { id: "dragon", label: "Rồng", label_en: "Dragon", color: "faction.dragon" },
  { id: "goblin", label: "Goblin", label_en: "Goblin", color: "faction.goblin" },
  { id: "forest", label: "Rừng", label_en: "Forest", color: "faction.forest" },
  { id: "knight", label: "Hiệp sĩ", label_en: "Knight", color: "faction.knight" },
  { id: "lac_hong", label: "Lạc Hồng", label_en: "Lac Hong", color: "faction.lac_hong" },
  { id: "tay_du", label: "Tây Du", label_en: "Journey West", color: "faction.tay_du" },
  { id: "fairy_tale", label: "Cổ Tích", label_en: "Fairy Tale", color: "faction.fairy_tale" },
];
