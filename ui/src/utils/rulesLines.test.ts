import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import type { Card } from "@/types";
import { card, FACTIONS, KEYWORDS } from "@/fixtures";
import { localizeKeywords, localizeTags } from "./localize";
import { conditionLabel, costParts, equipGrantLine, flagLines, hasRules, keywordLabel, rulesLines } from "./rulesLines";

describe("equipGrantLine (CRD-022)", () => {
	const gift: Card = {
		id: "nine_spur_rooster",
		name: "Nine-Spur Rooster",
		atk: 0,
		def: 0,
		type: "spell",
		spell: "equip",
		text: "x",
		equip: { atk: 2, def: 2, faction: "lac_hong", immune_effect_destroy: true },
		effects: [{ trigger: "kill", text: "rút 1 lá." }],
	};
	it("prints an effect equip's stats and protections, which its hidden text would have named", () => {
		expect(equipGrantLine(gift)).toBe("Quái được gắn: +2 ATK / +2 DEF; không bị phá huỷ bởi hiệu ứng.");
		expect(equipGrantLine({ ...gift, equip: { atk: 2, def: 2, water_immune: true } })).toBe("Quái được gắn: +2 ATK / +2 DEF; không bị Mực nước Thu hồi.");
		expect(rulesLines(gift, KEYWORDS, FACTIONS)).toContain("Quái được gắn: +2 ATK / +2 DEF; không bị phá huỷ bởi hiệu ứng.");
	});
	it("prints nothing for an equip that grants nothing or whose text is drawn", () => {
		expect(equipGrantLine({ ...gift, equip: {} })).toBeUndefined();
		expect(equipGrantLine({ ...gift, effects: undefined })).toBeUndefined();
	});
});

const vanilla: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 };
const full: Card = {
	...vanilla,
	cost: { sacrifice: 2, hp: 3 },
	self_destruct: ["after_attack", "targeted"],
	effects: [{ trigger: "graveyard", text: "rút 1 lá." }],
};

describe("rulesLines", () => {
	it("draws an equip's Khi quái được gắn bị phá effect instead of its text (EFX-048)", () => {
		const seed: Card = {
			id: "seed_of_life",
			name: "Seed of Life",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "equip",
			equip: { faction: "forest" },
			text: "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP.",
			effects: [{ trigger: "equip_destroyed", text: "hồi 4 HP." }],
		};
		// The faction limit lives in `text`, which the effect replaces: it comes back from `equip.faction`.
		expect(rulesLines(seed, KEYWORDS, FACTIONS)).toEqual(["Chỉ gắn cho quái Phe Rừng.", "Khi quái được gắn bị phá: hồi 4 HP."]);
		// An equip whose rules are plain text keeps it as is (its sentence already names the limit).
		const axe: Card = { ...seed, id: "goblin_axe", effects: undefined, equip: { atk: 2, faction: "goblin" }, text: "Chỉ gắn cho quái Phe Goblin. +2 ATK." };
		expect(rulesLines(axe, KEYWORDS, FACTIONS)).toEqual(["Chỉ gắn cho quái Phe Goblin. +2 ATK."]);
	});

	it("shows an environment's ATK bonus beside its effect (CRD-016)", () => {
		const palace: Card = {
			id: "heavenly_palace",
			name: "Heavenly Palace",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "environment",
			environment: { atk: 1, faction: "tay_du" },
			text: "+1 ATK cho quái Phe Tây Du. Mỗi lượt: rút 1 lá.",
			effects: [{ trigger: "per_turn", text: "rút 1 lá." }],
		};
		expect(rulesLines(palace, KEYWORDS, FACTIONS)).toEqual(["+1 ATK cho quái Phe Tây Du.", "Mỗi lượt: rút 1 lá."]);
		expect(rulesLines({ ...palace, environment: { atk: 2 } }, KEYWORDS, FACTIONS)[0]).toBe("+2 ATK cho mọi quái.");
		// A passive environment draws its text as is; one without a bonus (Goblin Village shape) gets no line.
		const passive: Card = { ...palace, effects: undefined, text: "+1 ATK cho quái Phe Tây Du." };
		expect(rulesLines(passive, KEYWORDS, FACTIONS)).toEqual(["+1 ATK cho quái Phe Tây Du."]);
		const village: Card = { ...palace, environment: undefined };
		expect(rulesLines(village, KEYWORDS, FACTIONS)).toEqual(["Mỗi lượt: rút 1 lá."]);
		// An aura-less environment arrives from /api/cards with a zeroed `environment` (CRD-011): no "+0 ATK" line.
		const dark: Card = { ...palace, environment: { atk: 0, def: 0 } };
		expect(rulesLines(dark, KEYWORDS, FACTIONS)).toEqual(["Mỗi lượt: rút 1 lá."]);
	});

	it("shows an environment's DEF bonus beside its effect, alone or with ATK (EFX-066)", () => {
		const temple: Card = {
			id: "den_hung",
			name: "Hung Temple",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "environment",
			environment: { atk: 0, def: 1, faction: "lac_hong" },
			text: "+1 DEF cho quái Phe Lạc Hồng. Mỗi lượt: hồi 2 HP.",
			effects: [{ trigger: "per_turn", text: "hồi 2 HP." }],
		};
		expect(rulesLines(temple, KEYWORDS, FACTIONS)).toEqual(["+1 DEF cho quái Phe Lạc Hồng.", "Mỗi lượt: hồi 2 HP."]);
		expect(rulesLines({ ...temple, environment: { atk: 2, def: 1 } }, KEYWORDS, FACTIONS)[0]).toBe("+2 ATK, +1 DEF cho mọi quái.");
	});

	it("names an environment's stance and own-side filters (CRD-011)", () => {
		const castle: Card = {
			id: "castle",
			name: "Castle",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "environment",
			environment: { atk: 0, def: 2, stance: "defense", own_only: true },
			text: "x",
			effects: [{ trigger: "per_turn", text: "hồi 2 HP." }],
		};
		expect(rulesLines(castle, KEYWORDS, FACTIONS)[0]).toBe("+2 DEF cho quái Phòng thủ của bạn.");
		expect(rulesLines({ ...castle, environment: { atk: 1, stance: "attack", faction: "lac_hong" } }, KEYWORDS, FACTIONS)[0]).toBe(
			"+1 ATK cho quái Tấn công Phe Lạc Hồng.",
		);
	});

	it("gives cost, self-destruct and effect lines in order", () => {
		expect(rulesLines(full, KEYWORDS)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"Xuống mộ: rút 1 lá.",
		]);
	});
	it("puts the cost first, then the taunt line", () => {
		expect(rulesLines({ ...full, taunt: true }, KEYWORDS)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Khiêu khích",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"Xuống mộ: rút 1 lá.",
		]);
		expect(rulesLines({ ...vanilla, taunt: true }, undefined)).toEqual(["Khiêu khích"]);
	});
	it("puts Bất tử (N) and Thu hồi right after taunt, all after the cost", () => {
		expect(rulesLines({ ...full, taunt: true, undying: 1, recall: true }, KEYWORDS)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Khiêu khích",
			"Bất tử (1)",
			"Sau khi tấn công: Thu hồi",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"Xuống mộ: rút 1 lá.",
		]);
		expect(rulesLines({ ...vanilla, undying: 2 }, undefined)).toEqual(["Bất tử (2)"]);
		expect(rulesLines({ ...vanilla, recall: true }, undefined)).toEqual(["Sau khi tấn công: Thu hồi"]);
		const english = KEYWORDS.map((keyword) => (keyword.id === "recall" ? { ...keyword, label: "Recall" } : keyword));
		expect(rulesLines({ ...vanilla, recall: true }, english, undefined, undefined, "en")).toEqual(["After attacking: Recall"]);
	});
	it("puts Bay right after taunt", () => {
		expect(rulesLines({ ...full, taunt: true, flying: true, undying: 1 }, KEYWORDS).slice(0, 4)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Khiêu khích",
			"Bay",
			"Bất tử (1)",
		]);
		expect(flagLines({ ...vanilla, flying: true }, undefined)).toEqual([{ id: "flying", text: "Bay" }]);
		expect(hasRules({ ...vanilla, flying: true })).toBe(true);
	});
	it("gives nothing for a vanilla card", () => {
		expect(rulesLines(vanilla, KEYWORDS)).toEqual([]);
		expect(rulesLines(vanilla, undefined)).toEqual([]);
	});
	it("gives only the cost that is set", () => {
		expect(rulesLines({ ...vanilla, cost: { hp: 4 } }, KEYWORDS)).toEqual(["Trả máu (4)"]);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1 } }, KEYWORDS)).toEqual(["Hiến tế (1)"]);
	});
	it("keeps the known labels without a keyword catalogue", () => {
		expect(rulesLines(full, undefined)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"rút 1 lá.",
		]);
	});
	it("prints Hiện diện first, with the name or the name part", () => {
		expect(rulesLines(card("goblin_king"), KEYWORDS)).toContain('Hiện diện ("Goblin Queen")');
		expect(rulesLines({ ...vanilla, cost: { presence: { contains: "Goblin" }, sacrifice: 1 } }, KEYWORDS)).toEqual([
			'Hiện diện (tên có "Goblin") · Hiến tế (1)',
		]);
		expect(rulesLines({ ...vanilla, cost: { presence: { name: "Goblin Queen" } } }, undefined)).toEqual(['Hiện diện ("Goblin Queen")']);
		expect(costParts({ ...vanilla, cost: { hp: 2, presence: { name: "X" } } })[0]).toEqual({ id: "presence", text: '("X")' });
	});
	it("prints Hiến tế by name or by name part", () => {
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } } }, KEYWORDS)).toEqual(['Hiến tế (1 tên có "Goblin")']);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1, sacrifice_match: { name: "X" } } }, KEYWORDS)).toEqual(['Hiến tế (1 "X")']);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 2 } }, KEYWORDS)).toEqual(["Hiến tế (2)"]);
	});
	it("prints a named sacrifice one requirement each (RUL-016)", () => {
		const commander: Card = {
			...vanilla,
			cost: { sacrifice: 2, sacrifice_all: [{ name: "Elite Swordsman" }, { name: "Dark Knight" }] },
			no_special_summon: true,
		};
		expect(rulesLines(commander, KEYWORDS)).toEqual(['Hiến tế (1 "Elite Swordsman" + 1 "Dark Knight")', "Chỉ Triệu hồi thường"]);
		expect(flagLines({ ...vanilla, no_special_summon: true }, undefined)).toEqual([{ id: "normal_summon", text: "Chỉ Triệu hồi thường" }]);
		expect(hasRules({ ...vanilla, no_special_summon: true })).toBe(true);
		// EFX-093: one tag's cards may still Special Summon it.
		const oath = [{ id: "oath", label: "Lời thề", label_en: "Oath" }];
		expect(flagLines({ ...vanilla, no_special_summon: true, special_by_tag: "oath" }, undefined, undefined, oath)).toEqual([
			{ id: "normal_summon", text: "Chỉ Triệu hồi thường, hoặc Triệu hồi ĐB bằng lá Lời thề" },
		]);
		// RUL-021: a summon-to-opponent card names where it lands and who controls it.
		expect(flagLines({ ...vanilla, no_special_summon: true, summon_to: "opponent" }, undefined)).toEqual([
			{ id: "normal_summon", text: "Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển" },
		]);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1, sacrifice_all: [{ faction: "knight" }] } }, KEYWORDS, FACTIONS)).toEqual(["Hiến tế (1 Phe Hiệp sĩ)"]);
		// RUL-031: a Special-Summon-only card, and the summon onto the opponent's field by sacrificing theirs.
		expect(flagLines({ ...vanilla, special_only: true, summon_opp: { sacrifice: 2 } }, undefined)).toEqual([
			{ id: "special_summon", text: "Chỉ Triệu hồi ĐB" },
			{ id: "special_summon", text: "Triệu hồi ĐB từ tay lên sân đối thủ (đối thủ điều khiển) bằng cách hiến tế 2 quái của đối thủ" },
		]);
		expect(hasRules({ ...vanilla, summon_opp: { sacrifice: 1 } })).toBe(true);
		expect(hasRules({ ...vanilla, special_only: true })).toBe(true);
		// EFX-076: the Cự Thú group.
		const tags = [{ id: "kaiju", label: "Cự Thú", label_en: "Kaiju" }];
		expect(flagLines({ ...vanilla, tag_limit: "kaiju", summon_free: { opp_tag: "kaiju" } }, undefined, undefined, tags)).toEqual([
			{ id: "special_summon", text: "Mỗi sân chỉ 1 quái Cự Thú" },
			{ id: "special_summon", text: "Nếu sân đối thủ có quái Cự Thú: có thể Triệu hồi ĐB lá này từ tay lên sân bạn, không tốn gì" },
		]);
		expect(hasRules({ ...vanilla, summon_free: { opp_tag: "kaiju" } })).toBe(true);
	});
	it("prints Xuống theo quân (CRD-040)", () => {
		const soldier: Card = { ...vanilla, name: "Heavenly Soldier", follow_summon: { faction: "tay_du" } };
		expect(flagLines(soldier, KEYWORDS, FACTIONS)).toEqual([
			{ id: "follow_summon", text: "Xuống theo quân: khi một quái Phe Tây Du khác (không phải Heavenly Soldier) được triệu hồi lên sân bạn, có thể Triệu hồi ĐB lá này từ tay" },
		]);
		expect(hasRules({ ...vanilla, follow_summon: { faction: "tay_du" } })).toBe(true);
	});
	it("prints a card-level sacrifice weight (RUL-019)", () => {
		const weighted = (match: { name?: string; contains?: string; faction?: string }): Card => ({
			...vanilla,
			cost: { sacrifice: 2, sacrifice_weight: { match, weight: 2 } },
		});
		expect(rulesLines(weighted({ faction: "lac_hong" }), KEYWORDS, FACTIONS)).toEqual(["Hiến tế (2; quái Phe Lạc Hồng tính 2)"]);
		expect(rulesLines(weighted({ name: "X" }), KEYWORDS)).toEqual(['Hiến tế (2; quái "X" tính 2)']);
		expect(rulesLines(weighted({ contains: "X" }), undefined)).toEqual(['Hiến tế (2; quái tên có "X" tính 2)']);
		const english = KEYWORDS.map((keyword) => (keyword.id === "sacrifice" ? { ...keyword, label: "Sacrifice" } : keyword));
		const factionsEN = FACTIONS.map((faction) => (faction.id === "lac_hong" ? { ...faction, label: "Lac Hong" } : faction));
		expect(rulesLines(weighted({ faction: "lac_hong" }), english, factionsEN, undefined, "en")).toEqual(["Sacrifice (2; a Lac Hong faction monster counts 2)"]);
		expect(rulesLines(weighted({ name: "X" }), english, undefined, undefined, "en")).toEqual(['Sacrifice (2; a "X" monster counts 2)']);
		expect(rulesLines(weighted({ contains: "X" }), english, undefined, undefined, "en")).toEqual(['Sacrifice (2; a monster with "X" in its name counts 2)']);
	});
	it("prints an attack condition chip (EFX-072)", () => {
		expect(flagLines({ ...vanilla, attack_needs: { name: "Prince Charming" } }, undefined)).toEqual([
			{ id: "attack_needs", text: 'Chỉ tấn công khi có "Prince Charming" trên sân của bạn' },
		]);
		expect(flagLines({ ...vanilla, attack_needs: { faction: "knight" } }, undefined, FACTIONS)).toEqual([
			{ id: "attack_needs", text: "Chỉ tấn công khi có Phe Hiệp sĩ trên sân của bạn" },
		]);
		expect(hasRules({ ...vanilla, attack_needs: { contains: "Prince" } })).toBe(true);
	});
	it("prints the deflect and hatch chips (EFX-067, EFX-057)", () => {
		expect(flagLines({ ...vanilla, deflect: true }, undefined)).toEqual([
			{ id: "deflect", text: "Khi bị tấn công lần đầu mỗi lượt: có thể chuyển đòn sang 1 quái khác của bạn" },
		]);
		const sac: Card = { ...vanilla, token: true, hatch: { at: 2, count: 2, into: { id: "lac_viet_child_token", name: "Lac Viet Child", atk: 1, def: 1 } } };
		expect(flagLines(sac, undefined)).toEqual([
			{ id: "hatch", text: "Đầu lượt của bạn: +1 Trứng; đủ 2 Trứng thì nở thành 2 Lac Viet Child" },
		]);
		expect(hasRules({ ...vanilla, deflect: true })).toBe(true);
		expect(hasRules(sac)).toBe(true);
	});
	it("prints the summon-by-tag and one-per-field chips (EFX-061)", () => {
		const card: Card = { ...vanilla, summon_by_tag: "offering", one_per_field: true };
		const tags = [{ id: "offering", label: "Lễ vật" }];
		expect(flagLines(card, undefined, undefined, tags)).toEqual([
			{ id: "summon_by_tag", text: "Chỉ lên sân bằng hiệu ứng của lá Lễ vật" },
			{ id: "one_per_field", text: "Mỗi sân 1 lá" },
		]);
		expect(flagLines(card, undefined, undefined, [{ id: "offering", label: "Tặng phẩm" }])[0].text).toBe("Chỉ lên sân bằng hiệu ứng của lá Tặng phẩm");
		expect(rulesLines(card, undefined, undefined, tags)).toEqual(["Chỉ lên sân bằng hiệu ứng của lá Lễ vật", "Mỗi sân 1 lá"]);
		// Without the catalogue the line has no label, never the raw id.
		expect(flagLines(card, undefined)[0].text).toBe("Chỉ lên sân bằng hiệu ứng của một lá cùng nhóm");
		expect(hasRules({ ...vanilla, summon_by_tag: "offering" })).toBe(true);
		expect(hasRules({ ...vanilla, one_per_field: true })).toBe(true);
	});
	it("names a tag in English when the card text is English, from a catalogue localized or not", () => {
		const english = localizeKeywords(KEYWORDS, "en");
		const raw = [
			{ id: "kaiju", label: "Cự Thú", label_en: "Kaiju" },
			{ id: "oath", label: "Lời thề", label_en: "Oath" },
			{ id: "offering", label: "Lễ vật", label_en: "Offering" },
		];
		const card: Card = { ...vanilla, tag_limit: "kaiju", summon_free: { opp_tag: "kaiju" }, no_special_summon: true, special_by_tag: "oath", summon_by_tag: "offering" };
		const want = [
			"Normal Summon only, or Special Summon by a card with the Oath tag",
			"Only 1 Kaiju monster per field",
			"If the opponent's field has a monster with the Kaiju tag: you may Special Summon this card from your hand onto your field at no cost",
			"Can enter the field only by the effect of a card with the Offering tag",
		];
		expect(flagLines(card, english, undefined, raw, "en").map((flag) => flag.text)).toEqual(want);
		expect(flagLines(card, english, undefined, localizeTags(raw, "en"), "en").map((flag) => flag.text)).toEqual(want);
		// A tag without an English label keeps its Vietnamese one.
		expect(flagLines({ ...vanilla, tag_limit: "kaiju" }, english, undefined, [{ id: "kaiju", label: "Cự Thú" }], "en")[0].text).toBe("Only 1 Cự Thú monster per field");
		expect(flagLines(vanilla, undefined)).toEqual([]);
	});
	it("prints a faction match by the faction's label", () => {
		const presence: Card = { ...vanilla, cost: { presence: { faction: "goblin" } } };
		const sacrifice: Card = { ...vanilla, cost: { sacrifice: 1, sacrifice_match: { faction: "goblin" } } };
		expect(rulesLines(presence, KEYWORDS, FACTIONS)).toEqual(["Hiện diện (Phe Goblin)"]);
		expect(rulesLines(sacrifice, KEYWORDS, FACTIONS)).toEqual(["Hiến tế (1 Phe Goblin)"]);
		expect(rulesLines({ ...vanilla, cost: { presence: { faction: "forest" } } }, KEYWORDS, FACTIONS)).toEqual(["Hiện diện (Phe Rừng)"]);
	});
	it("falls back to the faction id when the lookup lacks it", () => {
		expect(rulesLines({ ...vanilla, cost: { presence: { faction: "goblin" } } }, KEYWORDS, [])).toEqual(["Hiện diện (Phe goblin)"]);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1, sacrifice_match: { faction: "goblin" } } }, KEYWORDS)).toEqual(["Hiến tế (1 Phe goblin)"]);
	});
	it("shows an unknown condition id as it is", () => {
		expect(rulesLines({ ...vanilla, self_destruct: ["mystery"] }, KEYWORDS)).toEqual(["Tự huỷ: mystery"]);
	});
});

describe("rulesLines with several effects", () => {
	const three: Card = {
		...vanilla,
		cost: { sacrifice: 1 },
		effects: [
			{ trigger: "destroyed", text: "rút 1 lá." },
			{ trigger: "graveyard", text: "x." },
			{ trigger: "kill", text: "+1 ATK." },
		],
	};
	it("gives one line per effect, in list order, after the cost", () => {
		expect(rulesLines(three, KEYWORDS)).toEqual(["Hiến tế (1)", "Bị phá: rút 1 lá.", "Xuống mộ: x.", "Tiêu diệt: +1 ATK."]);
	});
	it("counts an effects-only card as having rules", () => {
		expect(hasRules({ ...vanilla, effects: [{ trigger: "kill", text: "+1 ATK." }] })).toBe(true);
		expect(hasRules(vanilla)).toBe(false);
	});
	it("counts a field spell's plain text as rules, and lists it as one line", () => {
		const sword = { ...vanilla, type: "spell" as const, spell: "equip" as const, text: "Quái được trang bị +2 ATK.", equip: { atk: 2 } };
		expect(hasRules(sword)).toBe(true);
		expect(hasRules({ ...sword, text: "  " })).toBe(false);
		expect(rulesLines(sword, KEYWORDS)).toEqual(["Quái được trang bị +2 ATK."]);
	});

	it("an environment whose effect repeats its text shows the effect once", () => {
		const env = { ...vanilla, type: "spell" as const, text: "Mỗi lượt, chọn 1.", effects: [{ trigger: "per_turn", text: "Chọn 1." }] };
		expect(rulesLines(env, KEYWORDS)).toHaveLength(1);
		expect(rulesLines({ ...env, effects: undefined }, KEYWORDS)).toEqual(["Mỗi lượt, chọn 1."]);
	});
});

const englishKeywords = KEYWORDS.map((keyword) => ({
	...keyword,
	label: keyword.label_en ?? keyword.label,
	conditions: keyword.conditions?.map((condition) => ({ ...condition, label: condition.label_en ?? condition.label })),
}));
const englishFactions = FACTIONS.map((faction) => ({ ...faction, label: faction.label_en ?? faction.label }));

describe("English cost line shapes", () => {
	const line = (cost: Card["cost"]) => rulesLines({ ...vanilla, cost }, englishKeywords, englishFactions, undefined, "en");
	it("reads the sacrifice filters", () => {
		expect(line({ sacrifice: 1, sacrifice_match: { faction: "goblin" } })).toEqual(["Sacrifice (1 Goblin)"]);
		expect(line({ sacrifice: 1, sacrifice_match: { name: "X" } })).toEqual(['Sacrifice (1 "X")']);
		expect(line({ sacrifice: 1, sacrifice_match: { contains: "X" } })).toEqual(['Sacrifice (1 with "X" in its name)']);
	});
	it("reads the presence conditions", () => {
		expect(line({ presence: { faction: "goblin" } })).toEqual(["Presence (Goblin)"]);
		expect(line({ presence: { name: "X" } })).toEqual(['Presence ("X")']);
		expect(line({ presence: { contains: "X" } })).toEqual(['Presence (with "X" in its name)']);
	});
});

describe("English Xuống theo quân (CRD-040)", () => {
	it("reads the follow line", () => {
		const soldier: Card = { ...vanilla, name: "Heavenly Soldier", follow_summon: { faction: "tay_du" } };
		expect(flagLines(soldier, englishKeywords, englishFactions, undefined, "en")).toEqual([
			{ id: "follow_summon", text: "Follow the Army: when another Journey West faction monster (not Heavenly Soldier) is summoned onto your field, you may Special Summon this card from your hand" },
		]);
	});
});

describe("connectives follow lang, not the keyword label", () => {
	const sacrifice = (faction: string): Card => ({ ...vanilla, cost: { sacrifice: 1, sacrifice_match: { faction } } });
	it("puts English connectives around Vietnamese labels", () => {
		expect(rulesLines(sacrifice("goblin"), KEYWORDS, FACTIONS, undefined, "en")).toEqual(["Hiến tế (1 Goblin)"]);
	});
	it("puts Vietnamese connectives around English labels", () => {
		expect(rulesLines(sacrifice("goblin"), englishKeywords, englishFactions, undefined, "vi")).toEqual(["Sacrifice (1 Phe Goblin)"]);
	});
});

describe("flag lines in English", () => {
	const en = i18n.getFixedT("en");
	it("words the summon restrictions and the recall prefix", () => {
		const lines = (card: Card) => rulesLines(card, englishKeywords, englishFactions, undefined, "en");
		expect(lines({ ...vanilla, no_special_summon: true })).toEqual(["Normal Summon only"]);
		expect(lines({ ...vanilla, recall: true })).toEqual([en("rules.afterAttack", { recall: "Recall" })]);
		expect(lines({ ...vanilla, recall: true })).toEqual(["After attacking: Recall"]);
		expect(lines({ ...vanilla, one_per_field: true })).toEqual([en("rules.onePerField")]);
	});
});

describe("keyword fixtures mirror the server's label_en", () => {
	const go = readFileSync(join(__dirname, "../../../internal/cards/keywords.go"), "utf8");
	const server = new Map([...go.matchAll(/ID: "(\w+)", Label: "([^"]*)", LabelEN: "([^"]*)"/g)].map((match) => [match[1], match[3]]));
	it("carries label_en on every keyword and condition", () => {
		const fixtures = KEYWORDS.flatMap((keyword) => [keyword, ...(keyword.conditions ?? [])]);
		expect(server.size).toBeGreaterThan(30);
		for (const item of fixtures) expect(item.label_en, item.id).toBe(server.get(item.id));
	});
});

describe("the rules fallback words mirror the server", () => {
	const go = readFileSync(join(__dirname, "../../../internal/cards/keywords.go"), "utf8");
	const glossary = readFileSync(join(__dirname, "../../../data/cards/GLOSSARY.md"), "utf8");
	const labelEn = (id: string) => go.match(new RegExp(`ID: "${id}", Label: "[^"]*", LabelEN: "([^"]*)"`))?.[1];
	it("en.ts keyword words equal the server's label_en", () => {
		const en = i18n.getFixedT("en");
		expect(en("rules.undying")).toBe(labelEn("undying"));
		expect(en("rules.taunt")).toBe(labelEn("taunt"));
		expect(en("rules.flying")).toBe(labelEn("flying"));
	});
	it("en.ts Egg equals the glossary's counter label", () => {
		expect(glossary).toMatch(/\| `egg` \| Trứng \| Egg \|/);
		expect(i18n.getFixedT("en")("rules.hatch", { count: 1, amount: 1, name: "X" })).toContain("+1 Egg; at 1 Egg it");
	});
	it("equip grant uses the served keyword label over the fallback", () => {
		const gift: Card = { ...vanilla, type: "spell", spell: "equip", equip: { taunt: true, undying: 2 }, effects: [{ trigger: "kill", text: "x" }] };
		expect(equipGrantLine(gift, "en", englishKeywords)).toBe("Equipped monster: Undying (2); Taunt.");
		expect(equipGrantLine(gift, "en", englishKeywords.map((keyword) => (keyword.id === "taunt" ? { ...keyword, label: "Provoke" } : keyword)))).toContain("Provoke");
		expect(equipGrantLine(gift, "vi")).toBe("Quái được gắn: Bất tử (2); Khiêu khích.");
	});
});

describe("English attack condition (EFX-072)", () => {
	const needs = (attack_needs: Card["attack_needs"]) => flagLines({ ...vanilla, attack_needs }, englishKeywords, englishFactions, undefined, "en").map((chip) => chip.text);
	const knight = englishFactions.find((faction) => faction.id === "knight")?.label ?? "knight";
	it("reads each form as a monster the field must hold", () => {
		expect(needs({ name: "Prince Charming" })).toEqual(['Can attack only while your field has a "Prince Charming" monster']);
		expect(needs({ contains: "Prince" })).toEqual(['Can attack only while your field has a monster with "Prince" in its name']);
		expect(needs({ faction: "knight" })).toEqual([`Can attack only while your field has a ${knight} faction monster`]);
	});
	it("keeps the Vietnamese name-part form", () => {
		expect(flagLines({ ...vanilla, attack_needs: { contains: "Prince" } }, undefined).map((chip) => chip.text)).toEqual(['Chỉ tấn công khi có tên có "Prince" trên sân của bạn']);
	});
});

describe("keyword labels without a catalogue", () => {
	it("falls back to the built-in Vietnamese label only in vi", () => {
		expect(keywordLabel("sacrifice", undefined)).toBe("Hiến tế");
		expect(keywordLabel("sacrifice", undefined, "vi")).toBe("Hiến tế");
		expect(keywordLabel("sacrifice", undefined, "en")).toBe("sacrifice");
		expect(keywordLabel("sacrifice", [], "en")).toBe("sacrifice");
	});
	it("prefers the served label in every language", () => {
		expect(keywordLabel("sacrifice", [{ id: "sacrifice", label: "Sacrifice" } as never], "en")).toBe("Sacrifice");
	});
	it("does the same for self-destruct conditions", () => {
		expect(conditionLabel("after_attack", undefined, "en")).toBe("after_attack");
		expect(conditionLabel("after_attack", undefined)).toBe("sau khi đánh");
	});
});
