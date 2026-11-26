/** One faction (Phe) from GET /api/factions; `color` names the theme token pair `<color>.text` / `<color>.textOnDark`. */
export interface Faction {
  id: string;
  label: string;
  color: string;
}
