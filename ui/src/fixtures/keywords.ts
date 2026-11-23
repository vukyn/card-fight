import type { Keyword } from "@/types";

/** The live keywords as GET /api/keywords sends them. */
export const KEYWORDS: Keyword[] = [
  { id: "destroyed", label: "Bị phá", color: "keyword.destroyed", explain: "Kích hoạt khi quái này bị phá trên field." },
  {
    id: "graveyard",
    label: "Xuống mộ",
    color: "keyword.graveyard",
    explain: "Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End.",
  },
];
