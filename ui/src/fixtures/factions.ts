import type { Faction } from "@/types";

/** The factions as GET /api/factions sends them, in order. */
export const FACTIONS: Faction[] = [
  { id: "dragon", label: "Rồng", color: "faction.dragon" },
  { id: "goblin", label: "Goblin", color: "faction.goblin" },
  { id: "forest", label: "Rừng", color: "faction.forest" },
  { id: "knight", label: "Hiệp sĩ", color: "faction.knight" },
  { id: "lac_hong", label: "Lạc Hồng", color: "faction.lac_hong" },
  { id: "tay_du", label: "Tây Du", color: "faction.tay_du" },
  { id: "fairy_tale", label: "Cổ Tích", color: "faction.fairy_tale" },
];
