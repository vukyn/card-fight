/** One effect keyword from GET /api/keywords; `color` names the theme token pair `<color>.bg` / `<color>.fg`. */
export interface Keyword {
  id: string;
  label: string;
  color: string;
  explain: string;
}
