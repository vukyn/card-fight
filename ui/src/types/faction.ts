/** One faction (Phe) from GET /api/factions; `color` names the theme token pair `<color>.text` / `<color>.textOnDark`. */
export interface Faction {
  id: string;
  label: string;
  /** English label (`label_en`); absent from older servers. */
  label_en?: string;
  color: string;
}
