import type { Card, CardEffect, CardInfo, Decision, PlayerId, PlayerView, PrintingStyle, Rarity, SideView } from "@/types";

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
  ["phoenix_warrior", "Phoenix Warrior", 7, 6, "legendary"],
  ["forest_guardian", "Forest Guardian", 3, 4, "rare"],
  ["ancient_guardian", "Ancient Guardian", 5, 8, "epic"],
  ["elite_swordsman", "Elite Swordsman", 6, 4, "epic", "/fixtures/knight.svg"],
  ["squire", "Squire", 3, 2, "common"],
  ["dragon_egg", "Dragon Egg", 0, 6, "rare"],
  ["goblin_queen", "Goblin Queen", 6, 5, "epic"],
  ["shadow_assassin", "Shadow Assassin", 5, 2, "common"],
  ["goblin_king", "Goblin King", 8, 6, "legendary"],
  ["dark_knight", "Dark Knight", 8, 4, "epic"],
  ["battle_mage", "Battle Mage", 4, 5, "rare"],
  ["elf_archer", "Elf Archer", 3, 1, "common"],
  ["dark_elf", "Dark Elf", 2, 5, "common"],
  ["treant", "Treant", 3, 7, "rare"],
  ["lucky_rummage", "Lucky Rummage", 0, 0, "common"],
  ["iron_sword", "Iron Sword", 0, 0, "common"],
  ["ancient_forest", "Ancient Forest", 0, 0, "rare"],
  ["gust", "Gust", 0, 0, "rare"],
  ["ancient_oath", "Ancient Oath", 0, 0, "rare"],
  ["sylvan_sovereign", "Sylvan Sovereign", 7, 7, "legendary"],
];

/** Spell kind per fixture card, as the server sends it (`type: "spell"`, atk/def 0); every other card is a monster. */
const SPELL_OF: Record<string, NonNullable<Card["spell"]>> = {
  lucky_rummage: "instant",
  iron_sword: "equip",
  ancient_forest: "environment",
  gust: "instant",
};

/** Trap fixture cards, as the server sends them (`type: "trap"`, atk/def 0). */
const TRAPS: ReadonlySet<string> = new Set(["ancient_oath"]);

/** Field spell data per fixture card, as the server sends it: display `text` (no effects) and the bonus. */
const FIELD_SPELL: Record<string, Pick<Card, "text" | "equip" | "environment">> = {
  iron_sword: { text: "Quái được trang bị +2 ATK.", equip: { atk: 2 } },
  ancient_forest: { text: "Mọi quái Phe Rừng trên sân +1 ATK.", environment: { atk: 1, faction: "forest" } },
};

/** Effect per fixture card, as the server sends it: the trigger keyword id and the body alone. */
const EFFECTS: Record<string, CardEffect[]> = {
  sylvan_sovereign: [{ trigger: "heal", text: "đối thủ mất số HP bằng số HP bạn vừa hồi." }],
  goblin_scout: [{ trigger: "graveyard", text: "rút 1 lá." }],
  goblin_queen: [{ trigger: "per_turn", text: 'Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay.' }],
  dragon_whelp: [
    { trigger: "kill", text: "+1 counter Trưởng thành (tối đa 2)." },
    { trigger: "per_turn", text: "Khi có 2 counter Trưởng thành: hiến tế lá này, Triệu hồi ĐB Legendary Dragon từ tay hoặc deck." },
  ],
  squire: [
    { trigger: "turn_end", text: "Nếu lượt này không tấn công: +1 counter Thiện (tối đa 2)." },
    { trigger: "kill", text: "+1 counter Ác (tối đa 2)." },
    { trigger: "per_turn", text: "Khi có 2 counter Thiện hoặc Ác: hiến tế lá này, Triệu hồi ĐB Elite Swordsman (Thiện) hoặc Dark Knight (Ác) từ tay hoặc deck." },
  ],
  elite_swordsman: [
    { trigger: "destroyed", text: "Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck." },
    { trigger: "on_field", text: "+1 ATK cho mọi quái khác của bạn." },
  ],
  dark_knight: [
    { trigger: "attack", text: "quái bị tấn công −2 ATK / −2 DEF trong trận đó." },
    { trigger: "per_turn", text: "trả 2 HP: được tấn công thêm 1 lần." },
  ],
  elf_archer: [{ trigger: "attack", text: "quái bị tấn công −3 DEF trong trận này." }],
  dark_elf: [{ trigger: "from_graveyard", text: "trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ." }],
  forest_guardian: [{ trigger: "per_turn", text: "hiến tế lá này, hồi 4 HP." }],
  treant: [{ trigger: "per_turn", text: "hiến tế 1 quái khác của bạn, hồi HP bằng DEF của quái đó." }],
  slime: [{ trigger: "destroyed", text: "có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1)." }],
  lucky_rummage: [{ trigger: "cast", text: "Bỏ 1 lá trên tay, rồi rút 2 lá." }],
  gust: [{ trigger: "cast", text: "Phá 1 lá Phép/Bẫy trên sân." }],
  ancient_oath: [{ trigger: "attacked", text: "Nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công −3 ATK trong trận đó." }],
};

/** Faction per fixture card, as the server sends it (every other card, and every token, has no faction). */
const FACTION_OF: Record<string, string> = {
  goblin_scout: "goblin",
  goblin_warrior: "goblin",
  goblin_queen: "goblin",
  goblin_king: "goblin",
  wolf_pup: "forest",
  elf_archer: "forest",
  dark_elf: "forest",
  stone_golem: "forest",
  forest_guardian: "forest",
  treant: "forest",
  dragon_egg: "dragon",
  dragon_whelp: "dragon",
  ancient_oath: "dragon",
  legendary_dragon: "dragon",
  squire: "knight",
  elite_swordsman: "knight",
  dark_knight: "knight",
  ancient_forest: "forest",
};

/** Summon cost per fixture card, as the server sends it. */
const COSTS: Record<string, NonNullable<Card["cost"]>> = {
  goblin_king: { presence: { name: "Goblin Queen" } },
  goblin_queen: { sacrifice: 1, sacrifice_match: { faction: "goblin" } },
};

const raw: CardInfo[] = rows.map(([id, name, atk, def, rarity, image], index) => ({
  id,
  name,
  atk,
  def,
  ...(EFFECTS[id] && { effects: EFFECTS[id] }),
  ...(COSTS[id] && { cost: COSTS[id] }),
  ...(FACTION_OF[id] && { faction: FACTION_OF[id] }),
  ...(SPELL_OF[id] && { type: "spell" as const, spell: SPELL_OF[id] }),
  ...(TRAPS.has(id) && { type: "trap" as const }),
  ...FIELD_SPELL[id],
  series: { code: "BAS", name: "Basic" },
  no: index + 1,
  rarity,
  // Every style is listed; only the images differ, so any printing a story picks resolves. A spell
  // has the real data's printings only (normal and foil, no art yet).
  printings: SPELL_OF[id] || TRAPS.has(id) ? [{ style: "normal" as const }, { style: "foil" as const }] : STYLES.map((style) => ({ style, image })),
}));

/**
 * Slime's token as GET /api/cards lists it: no series, number or rarity, and the owner's real art
 * (served by Storybook from data/cards/images at /cards/img). Same printings as the real data.
 */
const SLIME_TOKEN_INFO: CardInfo = {
  id: "slime_token",
  name: "Baby Slime",
  atk: 1,
  def: 1,
  token: true,
  printings: [
    { style: "normal", image: "/cards/img/slime_token.webp" },
    { style: "fullart", image: "/cards/img/slime_token.webp" },
    { style: "colorless", image: "/cards/img/slime_token.webp" },
    { style: "manga", image: "/cards/img/slime_token_manga.webp" },
  ],
};

/** The printings a token has (no foil: a foil source makes a normal token). */
export const TOKEN_STYLES: PrintingStyle[] = SLIME_TOKEN_INFO.printings.map((printing) => printing.style);

export const CATALOG: Record<string, CardInfo> = Object.fromEntries(
  [...raw, SLIME_TOKEN_INFO].map((c) => [c.id, c]),
);

/** A fixture card as it appears in a view; `printing` picks which printing this copy is. */
export function card(id: string, printing?: PrintingStyle): Card {
  const c = CATALOG[id];
  if (!c) throw new Error(`unknown fixture card ${id}`);
  const base: Card = { id: c.id, name: c.name, atk: c.atk, def: c.def, ...(c.effects && { effects: c.effects }), ...(c.cost && { cost: c.cost }), ...(c.faction && { faction: c.faction }), ...(c.self_destruct && { self_destruct: c.self_destruct }), ...(c.token && { token: true }), ...(c.type === "spell" && { type: "spell" as const, ...(c.spell && { spell: c.spell }) }), ...(c.type === "trap" && { type: "trap" as const }), ...(c.text && { text: c.text }), ...(c.equip && { equip: c.equip }), ...(c.environment && { environment: c.environment }) };
  return printing ? { ...base, printing } : base;
}

/** Slime's token as `slime.lua` summons it from a normal Slime; `card("slime_token", style)` gives other printings. */
export const SLIME_TOKEN: Card = card("slime_token", "normal");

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

/** Vietnamese names (`name_vi`) for a few fixture cards, as the real data declares them. */
export const NAME_VI: Record<string, string> = {
  wolf_pup: "Sói Con",
  goblin_scout: "Goblin Trinh Sát",
  knight: "Hiệp Sĩ",
  long_name_hero: "Hiệp Sĩ Rồng Lửa",
  shield_bearer: "Lính Mang Khiên",
  archer: "Cung Thủ",
};

/** `CATALOG` with `name_vi` on the cards of `NAME_VI`: for stories of the card-name language setting. */
export const CATALOG_VI: Record<string, CardInfo> = Object.fromEntries(
  Object.values(CATALOG).map((c) => [c.id, NAME_VI[c.id] ? { ...c, name_vi: NAME_VI[c.id] } : c]),
);
