/** One effect keyword from GET /api/keywords; `color` names the theme token pair `<color>.text` / `<color>.textOnDark`. */
export interface Keyword {
  id: string;
  label: string;
  color: string;
  explain: string;
  /** Only `self_destruct`: the conditions a card can name, in display order. */
  conditions?: { id: string; label: string }[];
}
