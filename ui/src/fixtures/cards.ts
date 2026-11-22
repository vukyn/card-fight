import type { Card, CardInfo, Decision, PlayerId, PlayerView, PrintingStyle, Rarity, SideView } from "@/types";

/*
 * Printings carry a ready-to-use image URL, as GET /api/cards sends it (`/cards/img/<file>`).
 * These SVG fixtures are served by Storybook only (.storybook/public); the real image route
 * accepts png/jpg/jpeg/webp. Today's real catalogue has no art at all; a fixture row with an image
 * gives it to every printing (so a story can show each face with art), a row without one has no art.
 */
export const STYLES: PrintingStyle[] = ["normal", "fullart", "foil", "colorless", "manga"];

type Row = [id: string, name: string, atk: number, def: number, rarity: Rarity, image?: string];

const rows: Row[] = [
  ["goblin_scout", "Goblin Scout", 2, 1, "common", "/fixtures/goblin.svg"],
  ["slime", "Slime", 1, 2, "common", "/fixtures/missing-image.svg"],
  ["wolf_pup", "Wolf Pup", 2, 2, "common", "/fixtures/wolf.svg"],
  ["bat_swarm", "Bat Swarm", 3, 1, "common"],
  ["goblin_warrior", "Goblin Warrior", 3, 3, "rare"],
  ["shield_bearer", "Shield Bearer", 2, 5, "rare"],
  ["archer", "Archer", 4, 2, "rare"],
  ["stone_golem", "Stone Golem", 2, 6, "rare", "/fixtures/golem.svg"],
  ["knight", "Knight", 5, 4, "epic", "/fixtures/knight.svg"],
  ["berserker", "Berserker", 6, 3, "epic"],
  ["dragon_whelp", "Dragon Whelp", 7, 5, "epic", "/fixtures/dragon.svg"],
  ["legendary_dragon", "Legendary Dragon", 9, 7, "legendary"],
  ["long_name_hero", "Hiệp Sĩ Rồng Lửa Bất Khuất Của Vùng Núi Phương Bắc", 8, 6, "legendary"],
];

/** Effect text per fixture card, as the server sends it on a card with an effect. */
const TEXTS: Record<string, string> = {
  goblin_scout: "Khi bị phá: rút 1 lá.",
  slime: "Khi bị phá: có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn.",
};

const raw: CardInfo[] = rows.map(([id, name, atk, def, rarity, image], index) => ({
  id,
  name,
  atk,
  def,
  ...(TEXTS[id] && { text: TEXTS[id] }),
  series: { code: "BAS", name: "Basic" },
  no: index + 1,
  rarity,
  // Every style is listed; only the images differ, so any printing a story picks resolves.
  printings: STYLES.map((style) => ({ style, image })),
}));

export const CATALOG: Record<string, CardInfo> = Object.fromEntries(
  raw.map((c) => [c.id, c]),
);

/** A fixture card as it appears in a view; `printing` picks which printing this copy is. */
export function card(id: string, printing?: PrintingStyle): Card {
  const c = CATALOG[id];
  if (!c) throw new Error(`unknown fixture card ${id}`);
  const base: Card = { id: c.id, name: c.name, atk: c.atk, def: c.def, ...(c.text && { text: c.text }) };
  return printing ? { ...base, printing } : base;
}

/** Slime's token as `slime.lua` summons it: not in the catalogue, so it has no art. */
export const SLIME_TOKEN: Card = { id: "slime_token", name: "Slime con", atk: 1, def: 1, token: true };

/**
 * Slime's open decision as the engine builds it from `slime.lua`: per free slot an attack and a
 * defense option, then skip.
 */
export function slimeDecision(decider: PlayerId, freeSlots: number[]): Decision {
  return {
    decider,
    card: card("slime"),
    options: [
      ...freeSlots.flatMap((slot) => [
        { id: `attack:${slot}`, label: `Tấn công, ô ${slot + 1}` },
        { id: `defense:${slot}`, label: `Phòng thủ, ô ${slot + 1}` },
      ]),
      { id: "skip", label: "Bỏ qua" },
    ],
  };
}

function restyleSide(side: SideView, printing: PrintingStyle): SideView {
  const dress = (c: Card): Card => ({ ...c, printing });
  return {
    ...side,
    field: side.field.map((unit) => (unit ? { ...unit, card: dress(unit.card) } : unit)),
    discard: side.discard.map(dress),
    hand: side.hand?.map(dress),
  };
}

/** The same view with every card (hand, field, discard) printed in one style. */
export function restyleView(view: PlayerView, printing: PrintingStyle): PlayerView {
  return { ...view, me: restyleSide(view.me, printing), opponent: restyleSide(view.opponent, printing) };
}
