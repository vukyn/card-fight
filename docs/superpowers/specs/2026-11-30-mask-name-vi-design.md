# Mask hidden cards' Vietnamese names (`AGT-017`)

## Intent

`match.MaskHidden` (`AGT-010`, `AGT-012`, `AGT-013`, `AGT-014`) hides the agent's hidden cards
(hand and face-down Phép/Bẫy) from what the human reads. It masks the English name, the id and
the distinctive English name words. It never masks `name_vi`. The agent writes its `reason`s and
panel text in Vietnamese, and the prompt names about fifteen cards by their Vietnamese name
(Lời Hẹn Ước, Núi Dâng, Bùa Phong Ấn, Màn Chắn Thiêng, Bẫy Dây Leo, ...). So a reason like
"Úp Lời Hẹn Ước để chờ" reaches the human while Promise is still face down.

Unmeasured: `runs/` holds 4 old matches, with no `set:` play and no Vietnamese card name in any
reason. The fix is cheap and closes a hidden-information leak, so it ships without a measurement.

## Owner decisions (2026-11-30)

1. **The mask covers `name_vi`.** The prompt keeps naming cards in Vietnamese.
2. **Full name only.** A hidden card's `name_vi` is masked as a whole name. Its single words are
   not masked: Vietnamese syllables such as "bẫy", "lượt", "của" or "thân" are common words, and
   masking them would garble ordinary sentences.
3. **Diacritic-insensitive.** "Loi Hen Uoc", "lời hẹn ước" and "LỜI HẸN ƯỚC" are masked like
   "Lời Hẹn Ước". Matching folds both sides with kuery `text.FoldVN` rules: đ/Đ become d, accents
   are stripped, and case is ignored.
4. **A pin test** for the reported case: Promise face down, reason "Lời Hẹn Ước".

## Behaviour

- **What is masked.** Each hidden card's `name_vi` as a whole token, with the same rules as the
  English full name:
  - a `name_vi` that is also a public card's `name_vi` is not masked, unless the card is forced;
  - a forced card (the `set:` card, `AGT-014`) has its `name_vi` masked even when a copy is public;
  - a public `name_vi` that contains a hidden one is set aside first, so it stays readable. This
    mirrors `AGT-012`'s "Baby Slime" rule.
- **Token boundary.** A match counts only when the runes on both sides are not letters or
  digits (`\p{L}`, `\p{N}`), or are the ends of the text. Go's `\b` is ASCII-only, so
  `wordPattern` cannot be reused: `\bƯớc` never matches.
- **Replacement.** The matched span of the **original** text is replaced by `[lá ẩn]`
  (`HiddenMark`). The text keeps its own diacritics everywhere else.
- **Where.** Everywhere `maskCards` already runs: play reasons in `playLocked`, panel items
  through `maskItem` / `PublishAgentMasked`, and the re-mask in `remaskLocked`. The agent's own
  seat still reads raw text. The re-mask needs no change, because it re-masks only text that
  already holds `[lá ẩn]`.
- **Source of the names.** `name_vi` stays out of `engine.Card` (`WEB-025` invariant). The match
  gets an `id → name_vi` table from the server's `cards.CardMeta` (`Config.Meta`) through a
  setter on `*Match`, called right after `match.New` in `internal/server`. With no table set
  (most existing tests), only English names are masked, as today.

## Approaches considered

- **Mask `name_vi` (chosen).** It works whatever the agent writes.
- **Stop the prompt naming cards in Vietnamese.** Rejected: it is only a request, and the agent
  writes in Vietnamese anyway, so it can translate a name itself.
- **Mask Vietnamese name words too.** Rejected: see owner decision 2.

## Accepted cost

A hidden card whose `name_vi` is also an everyday phrase is masked in that phrase. Examples:
Wayfinding "Dò Đường" in "dò đường trước", Gust "Gió Lốc". This only happens while that card is
hidden. Leaning to over-mask is the safe side.

## Guards to add

In `internal/match/mask_test.go`:
- `TestMaskCardsVietnameseName` (the pin): Promise face down, reason "Úp Lời Hẹn Ước chờ đòn"
  reads "Úp [lá ẩn] chờ đòn";
- the folded and case variants: "loi hen uoc", "LỜI HẸN ƯỚC";
- a public `name_vi` stays readable;
- a forced `set:` card is masked with a public copy;
- the Unicode boundary: "Lời Hẹn Ướcx" is not masked; "(Lời Hẹn Ước)" and an Ước at the very
  end of the text are;
- an English-only match (no table set) is unchanged.

In `internal/server`: the server wires the table, so a real match masks a `name_vi` in a reason.
