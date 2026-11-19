import type { Card, CardInfo } from "@/types";

/*
 * `image` is a ready-to-use URL, as phase 2's GET /api/cards will send it (`/cards/img/<file>`).
 * These SVG fixtures are served by Storybook only (.storybook/public); the real image route
 * accepts png/jpg/jpeg/webp.
 */
const raw: CardInfo[] = [
  { id: "goblin_scout", name: "Goblin Scout", atk: 2, def: 1, image: "/fixtures/goblin.svg" },
  { id: "slime", name: "Slime", atk: 1, def: 2, image: "/fixtures/missing-image.svg" },
  { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2, image: "/fixtures/wolf.svg" },
  { id: "bat_swarm", name: "Bat Swarm", atk: 3, def: 1 },
  { id: "goblin_warrior", name: "Goblin Warrior", atk: 3, def: 3 },
  { id: "shield_bearer", name: "Shield Bearer", atk: 2, def: 5 },
  { id: "archer", name: "Archer", atk: 4, def: 2 },
  { id: "stone_golem", name: "Stone Golem", atk: 2, def: 6, image: "/fixtures/golem.svg" },
  { id: "knight", name: "Knight", atk: 5, def: 4, image: "/fixtures/knight.svg" },
  { id: "berserker", name: "Berserker", atk: 6, def: 3 },
  { id: "dragon_whelp", name: "Dragon Whelp", atk: 7, def: 5, image: "/fixtures/dragon.svg" },
  { id: "legendary_dragon", name: "Legendary Dragon", atk: 9, def: 7 },
  {
    id: "long_name_hero",
    name: "Hiệp Sĩ Rồng Lửa Bất Khuất Của Vùng Núi Phương Bắc",
    atk: 8,
    def: 6,
  },
];

export const CATALOG: Record<string, CardInfo> = Object.fromEntries(
  raw.map((c) => [c.id, c]),
);

export function card(id: string): Card {
  const c = CATALOG[id];
  if (!c) throw new Error(`unknown fixture card ${id}`);
  return { id: c.id, name: c.name, atk: c.atk, def: c.def };
}
