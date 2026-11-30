import type { CounterKindInfo } from "@/types";

/** The counter kinds as GET /api/counters sends them, in catalogue order. */
export const COUNTERS: CounterKindInfo[] = [
  { id: "growth", label: "Trưởng thành", label_en: "Growth" },
  { id: "good", label: "Thiện", label_en: "Good" },
  { id: "evil", label: "Ác", label_en: "Evil" },
];
