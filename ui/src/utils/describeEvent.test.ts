import { describe, expect, it } from "vitest";
import type { Card, GameEvent } from "@/types";
import { i18n } from "@/i18n";
import { describeEvent, mergeOptionLabels, swapSides } from "@/utils/describeEvent";
import { KEYWORDS } from "@/fixtures/keywords";

const DIACRITIC = /[àáạảãâầấậẩẫăằắặẳẵèéẹẻẽêềếệểễìíịỉĩòóọỏõôồốộổỗơờớợởỡùúụủũưừứựửữỳýỵỷỹđ]/i;

const slime: Card = { id: "slime", name: "Slime", atk: 1, def: 2 };
const wolf: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 };
const oath: Card = { id: "ancient_oath", name: "Ancient Oath", atk: 0, def: 0, type: "trap", effects: [{ trigger: "attacked", text: "Quái tấn công −3 ATK." }] };
const rummage: Card = { id: "lucky_rummage", name: "Lucky Rummage", atk: 0, def: 0, type: "spell", spell: "instant", effects: [{ trigger: "cast", text: "Bỏ 1 lá trên tay, rồi rút 2 lá." }] };

const sword: Card = { id: "iron_sword", name: "Iron Sword", atk: 0, def: 0, type: "spell", spell: "equip", text: "Quái được trang bị +2 ATK.", equip: { atk: 2 } };
const barren: Card = { id: "barren_waste", name: "Barren Waste", atk: 0, def: 0, type: "spell", spell: "environment" };
const labyrinth: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", text: "Tồn tại tối đa 3 lượt.", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } };
const edict: Card = { id: "royal_edict", name: "Royal Edict", atk: 0, def: 0, type: "spell", spell: "instant", effects: [{ trigger: "cast", text: "Đến hết lượt, vô hiệu hiệu ứng mọi quái mặt ngửa của đối thủ." }] };
const moth: Card = { id: "moth_spirit", name: "Moth Spirit", atk: 0, def: 2, effects: [{ trigger: "from_hand", text: "Từ tay, khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó." }] };
const forest: Card = { id: "ancient_forest", name: "Ancient Forest", atk: 0, def: 0, type: "spell", spell: "environment", text: "Mọi quái Phe Rừng trên sân +1 ATK.", environment: { atk: 1, faction: "forest" } };

function ev(over: Partial<GameEvent>): GameEvent {
	return { seq: 1, turn: 1, player: 0, type: "turn_start", ...over };
}

describe("describeEvent", () => {
	it.each<[string, GameEvent, 0 | 1, string]>([
		["summon, mine", ev({ type: "summon", card: slime, detail: "attack" }), 0, "Bạn summon Slime (attack)"],
		["summon, theirs", ev({ type: "summon", player: 1, card: slime, detail: "defense" }), 0, "Claude summon Slime (defense)"],
		["summon without detail", ev({ type: "summon", card: slime }), 0, "Bạn summon Slime"],
		["summon into a slot", ev({ type: "summon", card: slime, detail: "attack", slot: 1 }), 0, "Bạn summon Slime vào ô 2 (attack)"],
		["summon into slot 0", ev({ type: "summon", player: 1, card: slime, slot: 0 }), 0, "Claude summon Slime vào ô 1"],
		["summon from the graveyard", ev({ type: "summon", card: slime, detail: "attack", slot: 1, from: "grave" }), 0, "Bạn summon Slime từ mộ vào ô 2 (attack)"],
		["attack line no longer carries the modifier", ev({ type: "attack", card: slime, target: wolf, mod: "-2/-2" }), 0, "Bạn: Slime tấn công Wolf Pup"],
		["a chain link", ev({ type: "chain", player: 1, card: oath, detail: "trap", trigger: "attacked", link: 2 }), 0, "Ancient Oath vào chuỗi (mắt 2)"],
		["a negated link", ev({ type: "negate", card: oath, link: 1 }), 0, "Mắt 1 (Ancient Oath) bị vô hiệu"],
		["a negated environment", ev({ type: "destroy", card: forest, zone: "env", detail: "negated" }), 0, "Ancient Forest của bạn bị vô hiệu"],
		["a negated equip", ev({ type: "destroy", card: sword, zone: "0", detail: "negated" }), 0, "Iron Sword của bạn bị vô hiệu"],
		["an equip with no target", ev({ type: "destroy", card: sword, zone: "0", detail: "no_target" }), 0, "Iron Sword của bạn không còn mục tiêu"],
		["Claude's negated equip", ev({ type: "destroy", player: 1, card: sword, zone: "0", detail: "negated" }), 0, "Iron Sword của Claude bị vô hiệu"],
		["effect of attack carries the modifier", ev({ type: "effect", card: { ...slime, effects: [{ trigger: "attack", text: "Mục tiêu -2/-2." }] }, detail: "attack", mod: "-2/-2" }), 0, "Hiệu ứng Slime: Mục tiêu -2/-2. (với −2/−2)"],
		["draw without card", ev({ type: "draw", player: 1 }), 0, "Claude rút 1 lá"],
		["draw with card", ev({ type: "draw", card: slime }), 0, "Bạn rút Slime"],
		["discard", ev({ type: "discard", card: slime }), 0, "Bạn bỏ Slime"],
		["cast, mine", ev({ type: "cast", card: rummage, detail: "instant" }), 0, "Bạn dùng Lucky Rummage"],
		["cast, theirs", ev({ type: "cast", player: 1, card: rummage, detail: "instant" }), 0, "Claude dùng Lucky Rummage"],
		["cast an equip", ev({ type: "cast", card: sword, target: wolf, detail: "equip", zone: "0", slot: 1 }), 0, "Bạn trang bị Iron Sword cho Wolf Pup"],
		["cast an equip, theirs", ev({ type: "cast", player: 1, card: sword, target: slime, detail: "equip", zone: "2", slot: 0 }), 0, "Claude trang bị Iron Sword cho Slime"],
		["cast an equip on the opponent's monster (EFX-068)", ev({ type: "cast", card: sword, target: slime, detail: "equip", zone: "0", slot: 0, foreign: true }), 0, "Bạn trang bị Iron Sword cho Slime của đối phương"],
		["cast an environment", ev({ type: "cast", player: 1, card: forest, detail: "environment", zone: "env" }), 0, "Claude đặt môi trường Ancient Forest"],
		["a spell destroyed from its zone", ev({ type: "destroy", card: sword, zone: "1" }), 0, "Iron Sword của bạn bị phá"],
		["an environment destroyed", ev({ type: "destroy", player: 1, card: forest, zone: "env" }), 0, "Ancient Forest của Claude bị phá"],
		["set, theirs: never a name", ev({ type: "set", player: 1, card: { type: "trap" } as Card, zone: "0" }), 0, "Claude úp một lá"],
		["set, mine", ev({ type: "set", card: oath, zone: "1" }), 0, "Bạn úp Ancient Oath"],
		["declare on a monster", ev({ type: "declare", player: 1, card: wolf, slot: 0, target: slime, target_slot: 2 }), 0, "Claude: Wolf Pup tuyên bố tấn công Slime"],
		["declare direct", ev({ type: "declare", player: 1, card: wolf, slot: 0, detail: "direct" }), 0, "Claude: Wolf Pup tuyên bố tấn công trực tiếp"],
		["trap fired, mine", ev({ type: "trap", card: oath, zone: "0" }), 0, "Bạn kích hoạt bẫy Ancient Oath"],
		["trap fired, theirs", ev({ type: "trap", player: 1, card: oath, zone: "2" }), 0, "Claude kích hoạt bẫy Ancient Oath"],
		["attack under a trap", ev({ type: "attack", player: 1, card: wolf, target: slime, attacker_mod: -3 }), 0, "Claude: Wolf Pup tấn công Slime (ATK −3 do bẫy)"],
		["attack cancelled to defense", ev({ type: "attack_cancel", player: 1, card: wolf, slot: 0, detail: "defense" }), 0, "Đòn tấn công của Wolf Pup bị huỷ; Wolf Pup chuyển sang thế Phòng thủ"],
		["battle phase skipped, mine", ev({ type: "battle_skip", card: slime }), 0, "Bạn bỏ Battle phase lượt này (Slime)"],
		["battle phase skipped, theirs", ev({ type: "battle_skip", player: 1, card: slime }), 0, "Claude bỏ Battle phase lượt này (Slime)"],
		["attack cancelled", ev({ type: "attack_cancel", card: slime, slot: 1 }), 0, "Đòn tấn công của Slime bị huỷ"],
		["trap window opens", ev({ type: "decision", card: { type: "trap" } as Card, detail: "open", trigger: "attacked" }), 0, "Chờ Bạn phản hồi đòn tấn công"],
		["chain window opens", ev({ type: "decision", player: 1, card: slime, detail: "open", trigger: "opp_effect" }), 0, "Chờ Claude phản hồi hiệu ứng Slime"],
		["third-summon window opens", ev({ type: "decision", player: 1, card: { type: "trap" } as Card, detail: "open", trigger: "opp_third_summon" }), 0, "Chờ Claude phản hồi Triệu hồi lá thứ 3"],
		["trap window answered", ev({ type: "decision", card: { type: "trap" } as Card, detail: "trap:0", trigger: "attacked", label: "Ancient Oath" }), 0, "Bạn chọn: Ancient Oath"],
		["cast effect line", ev({ type: "effect", card: rummage, detail: "cast" }), 0, "Hiệu ứng Lucky Rummage: Bỏ 1 lá trên tay, rồi rút 2 lá."],
		["discard hidden card", ev({ type: "discard", player: 1 }), 0, "Claude bỏ 1 lá"],
		["activate from the field", ev({ type: "activate", card: slime, slot: 1 }), 0, "Bạn kích hoạt Slime"],
		["activate a spell zone", ev({ type: "activate", card: slime, zone: "1" }), 0, "Bạn kích hoạt Slime"],
		["activate a spell zone, theirs", ev({ type: "activate", player: 1, card: slime, zone: "0" }), 0, "Claude kích hoạt Slime"],
		["activate an environment", ev({ type: "activate", card: slime, zone: "env" }), 0, "Bạn kích hoạt Slime"],
		["activate from the graveyard", ev({ type: "activate", player: 1, card: slime, detail: "grave:0" }), 0, "Claude kích hoạt Slime từ mộ"],
		["heal, mine", ev({ type: "heal", card: slime, amount: 4 }), 0, "Bạn hồi 4 HP (Slime)"],
		["heal, theirs", ev({ type: "heal", player: 1, card: slime, amount: 2 }), 0, "Claude hồi 2 HP (Slime)"],
		["protect", ev({ type: "protect", player: 1, card: slime, slot: 0 }), 0, "Slime Bất tử: không bị phá"],
		["return", ev({ type: "return", card: slime, slot: 1 }), 0, "Slime trở về tay"],
		["recall to the deck (EFX-073)", ev({ type: "return", card: slime, slot: 1, detail: "deck" }), 0, "Slime bị Thu hồi về deck"],
		["recall of a token (EFX-073)", ev({ type: "return", card: slime, slot: 1, detail: "token" }), 0, "Slime bị Thu hồi và biến mất"],
		["steal, mine (RUL-021)", ev({ type: "steal", player: 0, card: { ...slime, name: "Wolf" }, target: { ...slime, name: "Thuy" } }), 0, "Bạn lấy Wolf từ tay Claude (Thuy)"],
		["steal, theirs (RUL-021)", ev({ type: "steal", player: 1, card: { ...slime, name: "Wolf" }, target: { ...slime, name: "Thuy" } }), 0, "Claude lấy Wolf từ tay bạn (Thuy)"],
		["summon onto the opponent's field (RUL-021)", ev({ type: "summon", player: 1, card: slime, slot: 2, foreign: true, detail: "attack" }), 0, "Bạn summon Slime lên sân đối thủ vào ô 3 (attack)"],
		["foreign summon onto mine (RUL-021)", ev({ type: "summon", player: 0, card: slime, slot: 0, foreign: true }), 0, "Claude summon Slime lên sân của bạn vào ô 1"],
		["sacrifice of a foreign unit (RUL-021)", ev({ type: "sacrifice", player: 0, card: slime, slot: 0, foreign: true }), 0, "Bạn hiến tế Slime (lá của đối thủ)"],
		["sacrifice of a foreign unit, theirs", ev({ type: "sacrifice", player: 1, card: slime, slot: 0, foreign: true }), 0, "Claude hiến tế Slime (lá của bạn)"],
		["merge (RUL-022)", ev({ type: "merge", player: 0, card: slime, slot: 0, target: { ...slime, name: "Bamboo" }, target_slot: 1 }), 0, "Bạn khắc nhập Bamboo vào Slime"],
		["merge, theirs", ev({ type: "merge", player: 1, card: slime, slot: 0, target: { ...slime, name: "Bamboo" }, target_slot: 1 }), 0, "Claude khắc nhập Bamboo vào Slime"],
		["material destroyed with its top", ev({ type: "destroy", player: 1, card: { ...slime, name: "Bamboo" }, slot: 0, detail: "material" }), 0, "Nguyên liệu Bamboo cùng bị tiêu diệt"],
		["token material vanishes", ev({ type: "destroy", player: 1, card: { ...slime, name: "Bamboo", token: true }, slot: 0, detail: "material" }), 0, "Nguyên liệu Bamboo biến mất"],
		["lock", ev({ type: "lock", player: 1, card: slime, slot: 0, detail: "attack" }), 0, "Slime bị trói: không tấn công được lượt tới"],
		["mill (EFX-055)", ev({ type: "mill", player: 1, card: slime }), 0, "Claude đưa Slime từ deck xuống mộ"],
		["reveal mine (EFX-055)", ev({ type: "reveal", player: 0, card: slime, detail: "0" }), 0, "Bạn lật lá đầu deck: Slime"],
		["reveal theirs (EFX-055)", ev({ type: "reveal", player: 1, card: slime, detail: "1" }), 0, "Claude lật lá đầu deck: Slime"],
		["grave to deck, mine (EFX-066)", ev({ type: "grave_to_deck", player: 0, card: slime }), 0, "Bạn xáo Slime từ mộ vào deck"],
		["grave to deck, theirs (EFX-066)", ev({ type: "grave_to_deck", player: 1, card: slime }), 0, "Claude xáo Slime từ mộ vào deck"],
		["grave to hand, mine (EFX-092)", ev({ type: "grave_to_hand", player: 0, card: slime, hand_idx: 2 }), 0, "Bạn lấy Slime từ mộ lên tay"],
		["grave to hand, theirs (EFX-092)", ev({ type: "grave_to_hand", player: 1, card: slime }), 0, "Claude lấy Slime từ mộ lên tay"],
		["search (EFX-055)", ev({ type: "search", player: 0, card: slime }), 0, "Bạn lấy Slime từ deck lên tay"],
		["create (EFX-065)", ev({ type: "create", player: 0, card: slime }), 0, "Bạn tạo 1 lá Slime trên tay"],
		["expose (EFX-063)", ev({ type: "expose", player: 1, card: slime, zone: "0" }), 0, "Slime của Claude bị lộ"],
		["hatch (EFX-057)", ev({ type: "hatch", player: 0, card: slime, slot: 1 }), 0, "Slime của Bạn nở"],
		["retire (EFX-069)", ev({ type: "retire", player: 1, card: slime, zone: "0" }), 0, "Slime của Claude vào mộ"],
		["water rises, mine (RUL-020)", ev({ type: "water", player: 0, card: slime, amount: 2, detail: "raise" }), 0, "Bạn nâng Mực nước lên 2 (Slime)"],
		["water rises, theirs", ev({ type: "water", player: 1, card: slime, amount: 5, detail: "raise" }), 0, "Claude nâng Mực nước lên 5 (Slime)"],
		["water lowers (RUL-020)", ev({ type: "water", player: 0, card: slime, amount: 1, detail: "lower" }), 0, "Bạn hạ Mực nước xuống 1 (Slime)"],
		["water recedes (RUL-020)", ev({ type: "water", player: 0, amount: 2, detail: "recede" }), 0, "Nước rút: Mực nước xuống 2"],
		["water lowers to 0", ev({ type: "water", player: 1, card: slime, amount: 0, detail: "lower" }), 0, "Claude hạ Mực nước xuống 0 (Slime)"],
		["ward (EFX-055)", ev({ type: "ward", player: 1, card: slime, slot: 0 }), 0, "Slime miễn phá huỷ bởi hiệu ứng: không bị phá"],
		["turn ward keeps a unit", ev({ type: "ward", player: 1, card: slime, slot: 0, detail: "turn" }), 0, "Slime không bị phá (lượt này)"],
		["turn ward on damage, mine", ev({ type: "ward", player: 0, amount: 4, detail: "damage" }), 0, "Bạn không nhận 4 sát thương"],
		["turn ward on damage, theirs", ev({ type: "ward", player: 1, amount: 3, detail: "damage" }), 0, "Claude không nhận 3 sát thương"],
		["edict negates, mine (EFX-080)", ev({ type: "negate_monsters", player: 0, card: edict }), 0, "Bạn vô hiệu hiệu ứng mọi quái của Claude đến hết lượt (Royal Edict)"],
		["edict negates, theirs (EFX-080)", ev({ type: "negate_monsters", player: 1, card: edict }), 0, "Claude vô hiệu hiệu ứng mọi quái của bạn đến hết lượt (Royal Edict)"],
		["hand trap, mine (RUL-030)", ev({ type: "hand_trap", player: 0, card: moth }), 0, "Bạn dùng Moth Spirit từ tay"],
		["hand trap, theirs (RUL-030)", ev({ type: "hand_trap", player: 1, card: moth }), 0, "Claude dùng Moth Spirit từ tay"],
		["deck lock, mine (RUL-030)", ev({ type: "deck_lock", player: 0 }), 0, "Bạn không thêm được lá từ deck lên tay đến hết lượt"],
		["deck lock, theirs (RUL-030)", ev({ type: "deck_lock", player: 1 }), 0, "Claude không thêm được lá từ deck lên tay đến hết lượt"],
		["edict blocks battle damage, theirs (EFX-080)", ev({ type: "ward", player: 1, amount: 3, detail: "battle", card: edict }), 0, "Claude không nhận 3 sát thương chiến đấu lượt này (Royal Edict)"],
		["edict blocks battle damage, mine (EFX-080)", ev({ type: "ward", player: 0, amount: 5, detail: "battle", card: edict }), 0, "Bạn không nhận 5 sát thương chiến đấu lượt này (Royal Edict)"],
		["game_start", ev({ type: "game_start" }), 0, "Bắt đầu ván"],
		["first_player", ev({ type: "first_player", player: 1 }), 0, "Claude đi trước"],
		["shuffle, mine", ev({ type: "shuffle" }), 0, "Bạn xào bài"],
		["shuffle, theirs", ev({ type: "shuffle", player: 1 }), 0, "Claude xào bài"],
		["coin_toss", ev({ type: "coin_toss", player: 1 }), 0, "Claude thắng tung đồng xu"],
		["order first", ev({ type: "order", detail: "first" }), 0, "Bạn chọn đi trước"],
		["order second", ev({ type: "order", player: 1, detail: "second" }), 0, "Claude chọn đi sau"],
		["redraw, mine", ev({ type: "redraw" }), 0, "Bạn đổi bài đầu trận"],
		["redraw, theirs", ev({ type: "redraw", player: 1 }), 0, "Claude đổi bài đầu trận"],
		["opening choice, theirs", ev({ type: "opening_choice", player: 1 }), 0, "Claude đã chọn"],
		["turn_start", ev({ type: "turn_start", turn: 3 }), 0, "Lượt 3 - Bạn"],
		["change_stance", ev({ type: "change_stance", card: slime, detail: "defense" }), 0, "Bạn đổi Slime sang defense"],
		["attack unit", ev({ type: "attack", card: slime, target: wolf }), 0, "Bạn: Slime tấn công Wolf Pup"],
		["attack direct", ev({ type: "attack", card: slime }), 0, "Bạn: Slime tấn công trực tiếp"],
		["damage", ev({ type: "damage", amount: 3 }), 0, "Bạn nhận 3 sát thương"],
		["damage with detail", ev({ type: "damage", amount: 3, detail: "direct" }), 0, "Bạn nhận 3 sát thương (direct)"],
		// The victim is the event's player; the effect's owner is the other seat.
		["effect damage on the opponent", ev({ type: "damage", player: 1, amount: 2, card: slime }), 0, "Bạn gây 2 sát thương (Slime)"],
		["effect damage on you", ev({ type: "damage", player: 0, amount: 2, card: slime }), 0, "Claude gây 2 sát thương (Slime)"],
		["destroy", ev({ type: "destroy", card: slime }), 0, "Slime bị tiêu diệt"],
		["destroy unknown", ev({ type: "destroy" }), 0, "? bị tiêu diệt"],
		["effect line names the card and its text", ev({ type: "effect", detail: "destroyed", card: { ...slime, effects: [{ trigger: "destroyed", text: "rút 1 lá." }] } }), 0, "Hiệu ứng Slime: rút 1 lá."],
		["effect without text", ev({ type: "effect", detail: "destroyed", card: slime }), 0, "Hiệu ứng Slime"],
		["cost", ev({ type: "cost", amount: 3, detail: "hp" }), 0, "Bạn trả 3 máu"],
		["cost, theirs", ev({ type: "cost", player: 1, amount: 2, detail: "hp" }), 0, "Claude trả 2 máu"],
		["cost, continuous upkeep", ev({ type: "cost", card: labyrinth, amount: 3, detail: "upkeep", zone: "0" }), 0, "Bạn trả 3 máu (Forest Labyrinth)"],
		["destroy, expired", ev({ type: "destroy", player: 1, card: labyrinth, zone: "1", detail: "expired" }), 0, "Forest Labyrinth hết hạn"],
		["destroy, even counts", ev({ type: "destroy", card: barren, zone: "env", detail: "even" }), 0, "Barren Waste bị phá: số quái hai bên bằng nhau"],
		["destroy, even counts, theirs", ev({ type: "destroy", player: 1, card: barren, zone: "env", detail: "even" }), 0, "Barren Waste bị phá: số quái hai bên bằng nhau"],
		["destroy, upkeep", ev({ type: "destroy", card: labyrinth, zone: "0", detail: "upkeep" }), 0, "Forest Labyrinth bị phá: không đủ HP trả phí duy trì"],
		["sacrifice", ev({ type: "sacrifice", card: slime, slot: 1 }), 0, "Bạn hiến tế Slime"],
		["sacrifice, theirs", ev({ type: "sacrifice", player: 1, card: slime, slot: 1 }), 0, "Claude hiến tế Slime"],
		["buff", ev({ type: "buff", card: slime, amount: 1, detail: "atk" }), 0, "Slime được +1 ATK"],
		["buff, theirs", ev({ type: "buff", player: 1, card: slime, amount: 2, detail: "atk" }), 0, "Slime được +2 ATK"],
		["buff def", ev({ type: "buff", card: slime, amount: 2, detail: "def" }), 0, "Slime được +2 DEF"],
		["timed buff this turn", ev({ type: "buff", turn: 4, card: slime, amount: 2, detail: "atk", until_turn: 4 }), 0, "Slime được +2 ATK (lượt này)"],
		["timed buff through the opponent's turn", ev({ type: "buff", turn: 4, card: slime, amount: 3, detail: "def", until_turn: 5 }), 0, "Slime được +3 DEF (đến hết lượt đối thủ)"],
		["stance change by an effect", ev({ type: "change_stance", card: slime, detail: "effect" }), 0, "Slime chuyển sang thế Phòng thủ (hiệu ứng)"],
		["counter growth", ev({ type: "counter", card: slime, slot: 0, detail: "growth", amount: 1 }), 0, "Slime: +1 counter Trưởng thành (1)"],
		["counter good", ev({ type: "counter", card: slime, slot: 0, detail: "good", amount: 2 }), 0, "Slime: +1 counter Thiện (2)"],
		["counter evil, theirs", ev({ type: "counter", player: 1, card: slime, slot: 0, detail: "evil", amount: 1 }), 0, "Slime: +1 counter Ác (1)"],
		["zone counter", ev({ type: "counter", card: slime, zone: "1", detail: "bolt", amount: 3 }), 0, "Slime: Lẫy 3"],
		["zone counter elixir", ev({ type: "counter", card: slime, zone: "0", detail: "elixir", amount: 1 }), 0, "Slime: Kim Đan 1"],
		["counter unknown kind falls back to its id", ev({ type: "counter", card: slime, slot: 0, detail: "mystery", amount: 1 }), 0, "Slime: +1 counter mystery (1)"],
		["to_battle", ev({ type: "to_battle" }), 0, "Bạn vào battle"],
		["end_battle", ev({ type: "end_battle", player: 1 }), 0, "Claude kết thúc battle"],
		["end_turn", ev({ type: "end_turn" }), 0, "Bạn kết thúc lượt"],
		["game_over", ev({ type: "game_over" }), 0, "Hết ván"],
		["game_over detail", ev({ type: "game_over", detail: "hp" }), 0, "Hết ván: hp"],
		["game_over by concession (RUL-023)", ev({ type: "game_over", player: 1, detail: "concede" }), 0, "Hết ván: đầu hàng"],
		["game_over at 0 HP", ev({ type: "game_over", detail: "hp_zero" }), 0, "Hết ván: hết HP"],
		["you concede", ev({ type: "concede" }), 0, "Bạn đầu hàng"],
		["Claude concedes", ev({ type: "concede", player: 1 }), 0, "Claude đầu hàng"],
		["unknown type", ev({ type: "foo", detail: "x" }), 0, "foo x"],
		["unknown type no detail", ev({ type: "foo" }), 0, "foo"],
	])("%s", (_, event, you, want) => {
		const got = describeEvent(event, you);
		expect(got).toMatchObject({ text: want, kind: "line" });
		expect(got.segments.map((segment) => segment.text).join("")).toBe(want);
	});

	it("effect line names the effect that fired when the card has several", () => {
		const twin: Card = {
			id: "twin",
			name: "Twin",
			atk: 1,
			def: 1,
			effects: [
				{ trigger: "destroyed", text: "rút 1 lá." },
				{ trigger: "graveyard", text: "x." },
			],
		};
		expect(describeEvent(ev({ type: "effect", detail: "graveyard", card: twin }), 0, { keywords: KEYWORDS }).text).toBe("Hiệu ứng Twin: Xuống mộ: x.");
		expect(describeEvent(ev({ type: "effect", detail: "destroyed", card: twin }), 0, { keywords: KEYWORDS }).text).toBe("Hiệu ứng Twin: Bị phá: rút 1 lá.");
	});

	it("effect line leads with the trigger keyword when the catalogue has it", () => {
		const scout: Card = { id: "goblin_scout", name: "Goblin Scout", atk: 2, def: 1, effects: [{ trigger: "graveyard", text: "rút 1 lá." }] };
		const event = ev({ type: "effect", detail: "graveyard", card: scout });
		expect(describeEvent(event, 0, { keywords: KEYWORDS }).text).toBe("Hiệu ứng Goblin Scout: Xuống mộ: rút 1 lá.");
		// Without the catalogue, or for an unknown trigger, only the body shows.
		expect(describeEvent(event, 0).text).toBe("Hiệu ứng Goblin Scout: rút 1 lá.");
		expect(describeEvent({ ...event, card: { ...scout, effects: [{ trigger: "nope", text: "rút 1 lá." }] } }, 0, { keywords: KEYWORDS }).text).toBe("Hiệu ứng Goblin Scout: rút 1 lá.");
	});

	it("effect line of the heal trigger reads 'Khi hồi máu'", () => {
		const sovereign: Card = { id: "sylvan_sovereign", name: "Sylvan Sovereign", atk: 7, def: 7, effects: [{ trigger: "heal", text: "đối thủ mất số HP bằng số HP bạn vừa hồi." }] };
		expect(describeEvent(ev({ type: "effect", detail: "heal", card: sovereign }), 0, { keywords: KEYWORDS }).text).toBe(
			"Hiệu ứng Sylvan Sovereign: Khi hồi máu: đối thủ mất số HP bằng số HP bạn vừa hồi.",
		);
	});

	it("summon highlights the seat and the card", () => {
		const { segments } = describeEvent(ev({ type: "summon", card: slime, detail: "attack" }), 0);
		expect(segments).toContainEqual({ kind: "me", text: "Bạn" });
		expect(segments).toContainEqual({ kind: "card", text: "Slime" });
		expect(describeEvent(ev({ type: "summon", player: 1, card: slime }), 0).segments[0]).toEqual({ kind: "opponent", text: "Claude" });
	});

	it("damage has a damage segment holding the number", () => {
		const { segments } = describeEvent(ev({ type: "damage", amount: 3 }), 0);
		const hit = segments.find((segment) => segment.kind === "damage");
		expect(hit?.text).toContain("3");
	});

	it("heal has a heal segment holding the number, and highlights player and card", () => {
		const { segments } = describeEvent(ev({ type: "heal", card: slime, amount: 4 }), 0);
		expect(segments.find((segment) => segment.kind === "heal")?.text).toContain("4");
		expect(segments).toContainEqual({ kind: "me", text: "Bạn" });
		expect(segments).toContainEqual({ kind: "card", text: "Slime" });
	});

	it("a hidden draw of Claude has no card segment", () => {
		const { segments } = describeEvent(ev({ type: "draw", player: 1 }), 0);
		expect(segments.some((segment) => segment.kind === "card")).toBe(false);
	});

	it("names the viewer by seat, not by player 0", () => {
		expect(describeEvent(ev({ type: "end_turn", player: 1 }), 1).text).toBe("Bạn kết thúc lượt");
		expect(describeEvent(ev({ type: "end_turn", player: 0 }), 1).text).toBe("Claude kết thúc lượt");
	});

	it("phase_start is a phase separator with the PhaseBar label", () => {
		expect(describeEvent(ev({ type: "phase_start", detail: "main2" }), 0)).toMatchObject({ text: "— Main 2 —", kind: "phase" });
	});

	it("phase_start setup reads Chuẩn bị", () => {
		expect(describeEvent(ev({ type: "phase_start", detail: "setup" }), 0).text).toBe("— Chuẩn bị —");
	});

	it("phase_start with an unknown phase falls back to the raw detail", () => {
		expect(describeEvent(ev({ type: "phase_start", detail: "weird" }), 0).text).toBe("— weird —");
	});

	it("a decision opening names the card and who decides", () => {
		const open = ev({ type: "decision", player: 1, card: slime, detail: "open" });
		expect(describeEvent(open, 0).text).toBe("Hiệu ứng Slime: chờ Claude quyết định");
		expect(describeEvent(open, 1).text).toBe("Hiệu ứng Slime: chờ Bạn quyết định");
		expect(describeEvent(open, 0).segments).toContainEqual({ kind: "card", text: "Slime" });
	});

	it("a decision answer reads the option label", () => {
		const labels = mergeOptionLabels({}, { decider: 0, card: slime, options: [{ id: "defense:1", label: "Phòng thủ, ô 2" }, { id: "skip", label: "Bỏ qua" }] });
		const answer = ev({ type: "decision", player: 0, card: slime, detail: "defense:1" });
		expect(describeEvent(answer, 0, { labels }).text).toBe("Bạn chọn: Phòng thủ, ô 2");
		expect(describeEvent({ ...answer, player: 1, detail: "skip" }, 0, { labels }).text).toBe("Claude chọn: Bỏ qua");
	});

	it("a decision answer prefers the label the server sends", () => {
		const answer = ev({ type: "decision", card: slime, detail: "card:goblin_warrior", label: "Goblin Warrior" });
		expect(describeEvent(answer, 0).text).toBe("Bạn chọn: Goblin Warrior");
		expect(describeEvent({ ...answer, label: undefined }, 0).text).toBe("Bạn chọn: card:goblin_warrior");
	});

	it("a decision answer with an unknown option shows the raw id", () => {
		expect(describeEvent(ev({ type: "decision", card: slime, detail: "attack:0" }), 0).text).toBe("Bạn chọn: attack:0");
		// Labels are kept per source card: another card's option of the same id is not reused.
		const labels = mergeOptionLabels({}, { decider: 0, card: wolf, options: [{ id: "attack:0", label: "Khác" }] });
		expect(describeEvent(ev({ type: "decision", card: slime, detail: "attack:0" }), 0, { labels }).text).toBe("Bạn chọn: attack:0");
	});

	it("one card with two decisions keeps each decision's own label for the same option id", () => {
		let labels = mergeOptionLabels({}, { decider: 0, card: slime, trigger: "destroyed", options: [{ id: "yes", label: "A" }] });
		labels = mergeOptionLabels(labels, { decider: 0, card: slime, trigger: "graveyard", options: [{ id: "yes", label: "B" }] });
		const first = ev({ type: "decision", card: slime, detail: "yes", trigger: "destroyed" });
		const second = ev({ type: "decision", card: slime, detail: "yes", trigger: "graveyard" });
		expect(describeEvent(first, 0, { labels }).text).toBe("Bạn chọn: A");
		expect(describeEvent(second, 0, { labels }).text).toBe("Bạn chọn: B");
	});

	it("a destroyed token vanishes", () => {
		const token: Card = { id: "slime_token", name: "Baby Slime", atk: 1, def: 1, token: true };
		expect(describeEvent(ev({ type: "destroy", card: token }), 0).text).toBe("Baby Slime biến mất");
	});

	describe("English labels (AGT-016)", () => {
		const gust: Card = { id: "gust", name: "Gust", atk: 0, def: 0 };
		const decision = {
			decider: 0 as const,
			card: gust,
			trigger: "cast",
			options: [{ id: "p0:env", label: "Ancient Forest (của bạn)", label_en: "Ancient Forest (yours)" }],
		};
		it("mergeOptionLabels stores label_en for English and label otherwise", () => {
			expect(Object.values(mergeOptionLabels({}, decision, "en"))).toEqual(["Ancient Forest (yours)"]);
			expect(Object.values(mergeOptionLabels({}, decision, "vi"))).toEqual(["Ancient Forest (của bạn)"]);
			expect(Object.values(mergeOptionLabels({}, { ...decision, options: [{ id: "x", label: "Bỏ qua" }] }, "en"))).toEqual(["Bỏ qua"]);
		});
		it("mergeOptionLabels refreshes a label when the language changes", () => {
			const vi = mergeOptionLabels({}, decision, "vi");
			expect(mergeOptionLabels(vi, decision, "en")).not.toBe(vi);
		});
		it("swapSides flips the English suffixes too", () => {
			expect(swapSides("Ancient Forest (yours)")).toBe("Ancient Forest (opponent)");
			expect(swapSides("Iron Sword (opponent)")).toBe("Iron Sword (yours)");
		});
		it("an answer line reads label_en, flipped for the other seat", () => {
			const answer = ev({ type: "decision", card: gust, detail: "p0:env", label: "Ancient Forest (của bạn)", label_en: "Ancient Forest (yours)" });
			expect(describeEvent(answer, 0, { textLang: "en" }).text).toBe("Bạn chọn: Ancient Forest (yours)");
			expect(describeEvent({ ...answer, player: 1 }, 0, { textLang: "en" }).text).toBe("Claude chọn: Ancient Forest (opponent)");
			expect(describeEvent(answer, 0, { textLang: "vi" }).text).toBe("Bạn chọn: Ancient Forest (của bạn)");
		});
	});

	it("mergeOptionLabels keeps the same object when nothing is new", () => {
		const decision = { decider: 0 as const, card: slime, options: [{ id: "skip", label: "Bỏ qua" }] };
		const labels = mergeOptionLabels({}, decision);
		expect(mergeOptionLabels(labels, decision)).toBe(labels);
		expect(mergeOptionLabels(labels, undefined)).toBe(labels);
	});

	it("phase_end is hidden", () => {
		expect(describeEvent(ev({ type: "phase_end", detail: "main2" }), 0).kind).toBe("hidden");
	});

	it("Bottomless Well's trigger reads with its keyword, then each milled card (EFX-086)", () => {
		const well: Card = { id: "bottomless_well", name: "Bottomless Well", atk: 0, def: 0, type: "trap", effects: [{ trigger: "opp_draw_effect", text: "đối thủ đưa 3 lá trên cùng deck xuống mộ." }] };
		expect(describeEvent(ev({ type: "trap", player: 1, card: well }), 0).text).toBe("Claude kích hoạt bẫy Bottomless Well");
		expect(describeEvent(ev({ type: "effect", player: 1, detail: "opp_draw_effect", card: well }), 0, { keywords: KEYWORDS }).text).toBe(
			"Hiệu ứng Bottomless Well: Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài: đối thủ đưa 3 lá trên cùng deck xuống mộ.",
		);
		expect(describeEvent(ev({ type: "mill", player: 0, card: slime }), 0).text).toBe("Bạn đưa Slime từ deck xuống mộ");
	});

	it("a self-destruct names its condition from the keyword, or the raw id without keywords", () => {
		const event = ev({ type: "self_destruct", card: slime, detail: "own_turn_end" });
		expect(describeEvent(event, 0, { keywords: KEYWORDS }).text).toBe("Slime tự huỷ (cuối lượt của mình)");
		expect(describeEvent(event, 0).text).toBe("Slime tự huỷ (own_turn_end)");
	});

	describe("a decision label written from the decider's view", () => {
		const gust: Card = { id: "gust", name: "Gust", atk: 0, def: 0 };
		const labels = { "gust|cast|p0:env": "Ancient Forest (của bạn)", "gust|cast|p1:env": "Ancient Forest (đối thủ)" };
		it("swaps the suffixes", () => {
			expect(swapSides("Ancient Forest (của bạn)")).toBe("Ancient Forest (đối thủ)");
			expect(swapSides("Iron Sword (đối thủ)")).toBe("Iron Sword (của bạn)");
			expect(swapSides("Goblin Warrior")).toBe("Goblin Warrior");
		});
		it("reads as is for the decider", () => {
			const answer = ev({ type: "decision", player: 0, card: gust, trigger: "cast", detail: "p0:env", label: "Ancient Forest (của bạn)" });
			expect(describeEvent(answer, 0, { labels }).text).toBe("Bạn chọn: Ancient Forest (của bạn)");
		});
		it("is flipped when the other seat decided", () => {
			const answer = ev({ type: "decision", player: 1, card: gust, trigger: "cast", detail: "p1:env", label: "Ancient Forest (của bạn)" });
			expect(describeEvent(answer, 0, { labels }).text).toBe("Claude chọn: Ancient Forest (đối thủ)");
		});
		it("flips a label found through the option map too", () => {
			const answer = ev({ type: "decision", player: 1, card: gust, trigger: "cast", detail: "p0:env" });
			expect(describeEvent(answer, 0, { labels }).text).toBe("Claude chọn: Ancient Forest (đối thủ)");
		});
	});

	describe("English", () => {
		const t = i18n.getFixedT("en");
		const en = { t, textLang: "en" as const };
		const hole: Card = { id: "trap_hole", name: "Trap Hole", atk: 0, def: 0, type: "trap" };
		const fireball: Card = { id: "fireball", name: "Fireball", atk: 0, def: 0, type: "spell", spell: "instant" };
		const token: Card = { ...slime, name: "Baby Slime", token: true };

		// One event per `case` of describeEvent, the `detail` variants included.
		const EVENTS: GameEvent[] = [
			ev({ type: "game_start" }),
			ev({ type: "first_player" }),
			ev({ type: "shuffle", player: 1 }),
			ev({ type: "coin_toss" }),
			ev({ type: "redraw" }),
			ev({ type: "opening_choice", player: 1 }),
			ev({ type: "order", detail: "first" }),
			ev({ type: "order", detail: "second" }),
			ev({ type: "draw", card: slime }),
			ev({ type: "draw", player: 1 }),
			ev({ type: "mill", card: slime }),
			ev({ type: "grave_to_deck", card: slime }),
			ev({ type: "grave_to_hand", card: slime }),
			ev({ type: "search", card: slime }),
			ev({ type: "steal", card: slime }),
			ev({ type: "steal", player: 1, card: slime, target: wolf }),
			ev({ type: "hatch", card: slime }),
			ev({ type: "hatch", player: 1, card: slime }),
			ev({ type: "retire", card: slime, zone: "0" }),
			ev({ type: "retire", player: 1, card: slime, zone: "0" }),
			ev({ type: "expose", card: slime }),
			ev({ type: "expose", player: 1, card: slime }),
			ev({ type: "create", card: slime }),
			ev({ type: "reveal", card: slime }),
			ev({ type: "turn_start", turn: 3 }),
			ev({ type: "summon", card: slime }),
			ev({ type: "summon", card: slime, slot: 1, detail: "attack" }),
			ev({ type: "summon", card: slime, from: "grave" }),
			ev({ type: "summon", card: slime, from: "grave", slot: 0 }),
			ev({ type: "summon", player: 1, card: slime, foreign: true }),
			ev({ type: "summon", player: 1, card: slime, foreign: true, slot: 1 }),
			ev({ type: "summon", card: slime, foreign: true }),
			ev({ type: "summon", card: slime, foreign: true, slot: 2 }),
			ev({ type: "change_stance", card: slime, detail: "defense" }),
			ev({ type: "change_stance", card: slime, detail: "effect" }),
			ev({ type: "attack", card: slime }),
			ev({ type: "attack", card: slime, target: wolf }),
			ev({ type: "attack", card: slime, target: wolf, attacker_mod: -3 }),
			ev({ type: "attack", card: slime, attacker_mod: -3 }),
			ev({ type: "declare", card: slime, target: wolf }),
			ev({ type: "declare", card: slime }),
			ev({ type: "set", card: oath }),
			ev({ type: "set", player: 1, card: { type: "trap" } as Card }),
			ev({ type: "trap", card: hole }),
			ev({ type: "attack_cancel", card: slime }),
			ev({ type: "attack_cancel", card: slime, detail: "defense" }),
			ev({ type: "hand_trap", card: moth }),
			ev({ type: "deck_lock" }),
			ev({ type: "negate_monsters", card: hole }),
			ev({ type: "negate_monsters", player: 1, card: hole }),
			ev({ type: "battle_skip", card: slime }),
			ev({ type: "damage", amount: 1 }),
			ev({ type: "damage", amount: 3, detail: "direct" }),
			ev({ type: "damage", player: 1, amount: 3, card: fireball }),
			ev({ type: "heal", amount: 4, card: slime }),
			ev({ type: "destroy", card: slime }),
			ev({ type: "destroy", card: token }),
			ev({ type: "destroy", card: sword, zone: "0" }),
			ev({ type: "destroy", player: 1, card: sword, zone: "0", detail: "negated" }),
			ev({ type: "destroy", card: forest, zone: "env", detail: "negated" }),
			ev({ type: "destroy", card: sword, zone: "0", detail: "no_target" }),
			ev({ type: "destroy", player: 1, card: sword, zone: "0", detail: "no_target" }),
			ev({ type: "destroy", card: labyrinth, zone: "0", detail: "expired" }),
			ev({ type: "destroy", card: labyrinth, zone: "0", detail: "upkeep" }),
			ev({ type: "destroy", card: barren, zone: "env", detail: "even" }),
			ev({ type: "destroy", card: slime, detail: "material" }),
			ev({ type: "destroy", card: token, detail: "material" }),
			ev({ type: "buff", card: slime, amount: 1, detail: "atk" }),
			ev({ type: "buff", card: slime, amount: 2, detail: "def", turn: 4, until_turn: 5 }),
			ev({ type: "buff", card: slime, amount: 2, detail: "atk", turn: 4, until_turn: 4 }),
			ev({ type: "counter", card: slime, detail: "growth", amount: 1 }),
			ev({ type: "counter", card: slime, zone: "1", detail: "bolt", amount: 3 }),
			ev({ type: "cost", amount: 3, detail: "hp" }),
			ev({ type: "cost", card: labyrinth, amount: 3, detail: "upkeep" }),
			ev({ type: "sacrifice", card: slime }),
			ev({ type: "sacrifice", card: slime, foreign: true }),
			ev({ type: "sacrifice", player: 1, card: slime, foreign: true }),
			ev({ type: "protect", card: slime }),
			ev({ type: "ward", card: slime, detail: "turn" }),
			ev({ type: "ward", amount: 1, detail: "damage" }),
			ev({ type: "ward", amount: 3, detail: "battle", card: hole }),
			ev({ type: "ward", card: slime }),
			ev({ type: "merge", card: slime, target: wolf }),
			ev({ type: "lock", card: slime }),
			ev({ type: "return", card: slime }),
			ev({ type: "return", card: slime, detail: "deck" }),
			ev({ type: "return", card: slime, detail: "token" }),
			ev({ type: "water", amount: 2, detail: "recede" }),
			ev({ type: "water", card: slime, amount: 2, detail: "lower" }),
			ev({ type: "water", card: slime, amount: 2, detail: "raise" }),
			ev({ type: "self_destruct", card: slime, detail: "own_turn_end" }),
			ev({ type: "decision", card: { type: "trap" } as Card, detail: "open", trigger: "attacked" }),
			ev({ type: "decision", card: slime, detail: "open", trigger: "opp_effect" }),
			ev({ type: "decision", card: { type: "trap" } as Card, detail: "open", trigger: "opp_third_summon" }),
			ev({ type: "decision", card: slime, detail: "open" }),
			ev({ type: "decision", card: slime, detail: "skip", label: "Bỏ qua", label_en: "Skip" }),
			ev({ type: "activate", card: slime }),
			ev({ type: "activate", card: slime, detail: "grave:0" }),
			ev({ type: "cast", card: sword, target: wolf, detail: "equip" }),
			ev({ type: "cast", card: sword, target: wolf, detail: "equip", foreign: true }),
			ev({ type: "cast", card: forest, detail: "environment" }),
			ev({ type: "cast", card: rummage, detail: "instant" }),
			ev({ type: "effect", card: { ...rummage, effects: [{ trigger: "cast", text: "Discard 1 card, then draw 2." }] }, detail: "cast" }),
			ev({ type: "effect", card: { ...slime, effects: [{ trigger: "attack", text: "Target -2/-2." }] }, detail: "attack", mod: "-2/-2" }),
			ev({ type: "chain", card: oath, link: 2 }),
			ev({ type: "negate", card: oath, link: 1 }),
			ev({ type: "to_battle" }),
			ev({ type: "discard", card: slime }),
			ev({ type: "discard", player: 1 }),
			ev({ type: "phase_start", detail: "main1" }),
			ev({ type: "end_battle" }),
			ev({ type: "end_turn" }),
			ev({ type: "concede" }),
			ev({ type: "game_over" }),
			ev({ type: "game_over", detail: "hp_zero" }),
			ev({ type: "game_over", detail: "deck_out" }),
			ev({ type: "game_over", detail: "concede" }),
		];

		it("every event type reads English", () => {
			for (const event of EVENTS) {
				for (const you of [0, 1] as const) {
					const got = describeEvent(event, you, en);
					const label = `${event.type}/${event.detail ?? ""} as ${you}`;
					expect(got.text, label).not.toMatch(DIACRITIC);
					expect(got.text, label).not.toContain("{{");
					expect(got.text, label).not.toContain("\u0001");
					expect(got.text, label).not.toMatch(/_(one|other)\b/);
					expect(got.segments.map((segment) => segment.text).join(""), label).toBe(got.text);
				}
			}
		});

		it("reads the exact lines", () => {
			expect(describeEvent(ev({ type: "draw", card: slime }), 0, en).text).toBe("You drew Slime");
			expect(describeEvent(ev({ type: "draw", player: 1 }), 0, en).text).toBe("Claude drew 1 card");
			const foreign = describeEvent(ev({ type: "summon", card: slime, foreign: true, slot: 1 }), 0, en);
			expect(foreign.text).toBe("Claude summoned Slime to your field in slot 2");
			expect(foreign.segments).toContainEqual({ kind: "opponent", text: "Claude" });
			const dealt = describeEvent(ev({ type: "damage", player: 1, amount: 3, card: fireball }), 0, en);
			expect(dealt.text).toBe("You dealt 3 damage (Fireball)");
			expect(dealt.segments).toContainEqual({ kind: "damage", text: "3 damage" });
			expect(describeEvent(ev({ type: "damage", amount: 1 }), 0, en).text).toBe("You took 1 damage");
			expect(describeEvent(ev({ type: "destroy", card: hole, zone: "0" }), 0, en).text).toBe("Your Trap Hole was destroyed");
			expect(describeEvent(ev({ type: "destroy", player: 1, card: hole, zone: "0" }), 0, en).text).toBe("Claude's Trap Hole was destroyed");
			expect(describeEvent(ev({ type: "phase_start", detail: "setup" }), 0, en)).toMatchObject({ text: "— Setup —", kind: "phase" });
			expect(describeEvent(ev({ type: "game_over", detail: "deck_out" }), 0, en).text).toBe("Match over: deck out");
		});

		it("a decision answer reads label_en, with the sides swapped for the other seat", () => {
			const answer = ev({ type: "decision", player: 1, card: slime, detail: "p0:env", label: "Rừng (của bạn)", label_en: "Forest (yours)" });
			expect(describeEvent(answer, 0, en).text).toBe("Claude chose: Forest (opponent)");
			expect(describeEvent({ ...answer, player: 0 }, 0, en).text).toBe("You chose: Forest (yours)");
		});

		it("possessives read per side", () => {
			const lines = (type: string, extra: Partial<GameEvent> = {}) => [0, 1].map((player) => describeEvent(ev({ type, player: player as 0 | 1, card: slime, ...extra }), 0, en).text);
			expect(lines("hatch")).toEqual(["Your Slime hatched", "Claude's Slime hatched"]);
			expect(lines("retire", { zone: "0" })).toEqual(["Your Slime went to the graveyard", "Claude's Slime went to the graveyard"]);
			expect(lines("expose")).toEqual(["Your Slime was exposed", "Claude's Slime was exposed"]);
			expect(lines("steal")).toEqual(["You stole Slime from Claude's hand", "Claude stole Slime from your hand"]);
			expect(lines("steal", { target: wolf })).toEqual(["You stole Slime from Claude's hand (Wolf Pup)", "Claude stole Slime from your hand (Wolf Pup)"]);
		});

		it("names the served Undying and Recall labels", () => {
			const keywords = [
				{ id: "undying", label: "Undying" },
				{ id: "recall", label: "Recall" },
			] as typeof KEYWORDS;
			expect(describeEvent(ev({ type: "protect", card: slime }), 0, { ...en, keywords }).text).toBe("Slime was not destroyed (Undying)");
			expect(describeEvent(ev({ type: "return", card: slime, detail: "deck" }), 0, { ...en, keywords }).text).toBe("Slime was sent back to the deck (Recall)");
			expect(describeEvent(ev({ type: "return", card: slime, detail: "token" }), 0, { ...en, keywords }).text).toBe("Slime vanished (Recall)");
		});

		it("counter line takes the served label", () => {
			const counters = [{ id: "good", label: "Thiện", label_en: "Good" }];
			const event = ev({ type: "counter", card: slime, slot: 0, detail: "good", amount: 2 });
			expect(describeEvent(event, 0, { t, counters, textLang: "en" }).text).toBe("Slime: +1 Good counter (2)");
			expect(describeEvent(event, 0, { counters, textLang: "vi" }).text).toBe("Slime: +1 counter Thiện (2)");
		});

		it("mixed settings: an English sentence keeps the Vietnamese served label", () => {
			const answer = ev({ type: "decision", card: slime, detail: "skip", label: "Bỏ qua", label_en: "Skip" });
			expect(describeEvent(answer, 0, { t, textLang: "vi" }).text).toBe("You chose: Bỏ qua");
			expect(describeEvent(answer, 0, { t, textLang: "en" }).text).toBe("You chose: Skip");
		});

		it("follows the language it is given, not the global one", () => {
			expect(describeEvent(ev({ type: "end_turn" }), 0, { t }).text).toBe("You ended the turn");
			expect(describeEvent(ev({ type: "end_turn" }), 0).text).toBe("Bạn kết thúc lượt");
		});
	});
});
