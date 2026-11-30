/** One effect keyword from GET /api/keywords; `color` names the theme token pair `<color>.text` / `<color>.textOnDark`. */
export interface Keyword {
  id: string;
  label: string;
  /** English label (`label_en`); absent from older servers. */
  label_en?: string;
  color: string;
  explain: string;
  /** English explanation (`explain_en`); absent from older servers. */
  explain_en?: string;
  /** A term used inside effect text (not a trigger): its label is coloured wherever it appears in an effect body. */
  in_text?: boolean;
  /** Only `self_destruct`: the conditions a card can name, in display order. */
  conditions?: { id: string; label: string; label_en?: string }[];
}
