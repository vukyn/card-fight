# Glossary: Vietnamese and English game terms

The single source for the English name of every keyword, self-destruct condition, faction and
counter kind. The Go values match this file exactly:

- keywords and conditions: `internal/cards/keywords.go` (`Label` / `LabelEN`, `Explain` / `ExplainEN`);
- factions and counter kinds: `internal/engine/types.go` (`Faction`, `CounterKind`).

The Vietnamese labels and explanations are what the agent reads and must not change (they are
pinned by `TestAgentTextUnchanged`). The English ones are for players who pick English card text
in the settings. Change a name here first, then in Go, in the same commit.

English style: standard card-game English, title case for labels, condition labels lower case
because they follow "Self-Destruct" in a sentence. An explanation is a faithful translation of the
Vietnamese one, not a summary.

## Keywords

| id | Vietnamese | English |
|---|---|---|
| `destroyed` | Bị phá | Destroyed |
| `graveyard` | Xuống mộ | Sent to Graveyard |
| `presence` | Hiện diện | Presence |
| `sacrifice` | Hiến tế | Sacrifice |
| `blood` | Trả máu | Pay Life |
| `self_destruct` | Tự huỷ | Self-Destruct |
| `taunt` | Khiêu khích | Taunt |
| `flying` | Bay | Flying |
| `kill` | Tiêu diệt | Slay |
| `per_turn` | Mỗi lượt | Once per Turn |
| `from_graveyard` | Dưới mộ | In Graveyard |
| `on_field` | Trên sân | On Field |
| `special_summon` | Triệu hồi ĐB | Special Summon |
| `normal_summon` | Triệu hồi thường | Normal Summon |
| `summoned` | Khi được Triệu hồi thường | On Normal Summon |
| `turn_start` | Đầu lượt | Start of Turn |
| `opp_turn_start` | Đầu lượt của đối thủ | Start of Opponent's Turn |
| `controller_turn_start` | Đầu lượt của người điều khiển | Start of Controller's Turn |
| `turn_end` | Cuối lượt | End of Turn |
| `attack` | Khi tấn công | On Attack |
| `heal` | Khi hồi máu | On Heal |
| `leave` | Rời sân | On Leave |
| `equip_destroyed` | Khi quái được gắn bị phá | Equipped Monster Destroyed |
| `equip_attached` | Khi gắn | When attached |
| `undying` | Bất tử | Undying |
| `recall` | Thu hồi | Recall |
| `cast` | Kích hoạt | Cast |
| `attacked` | Khi bị tấn công | When Attacked |
| `opp_summon` | Khi đối thủ Triệu hồi thường | On Opponent's Normal Summon |
| `opp_effect` | Khi đối thủ kích hoạt hiệu ứng | On Opponent's Effect |
| `opp_draw_effect` | Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài | On Opponent's Draw Effect |
| `from_hand` | Từ tay | From hand |
| `ally_battle_destroyed` | Khi quái của bạn bị phá trong chiến đấu | When Your Monster Is Destroyed in Battle |
| `ally_destroyed` | Khi quái của bạn bị phá | When Your Monster Is Destroyed |
| `opp_special_summon` | Khi đối thủ Triệu hồi ĐB | When the Opponent Special Summons |
| `opp_third_summon` | Khi đối thủ Triệu hồi lá thứ 3 | On Opponent's Third Summon |
| `follow_summon` | Xuống theo quân | Follow the Army |

## Keyword explanations (English)

| id | English explanation |
|---|---|
| `destroyed` | Triggers when this monster is destroyed on the field. |
| `graveyard` | Triggers when this card goes to the graveyard: destroyed, discarded from the hand in the End phase, or discarded by an effect (such as Lucky Rummage). |
| `presence` | You can summon this card only while your field has a monster that meets the stated condition (the exact name, a name containing the text, or the same faction; a monster or a token, but tokens belong to no faction). That monster is not used up. |
| `sacrifice` | To summon this card, you must send X of your monsters on the field to the graveyard. If a condition is stated, only matching monsters can be sacrificed, for example Sacrifice (1 Goblin faction) or Sacrifice (1 "X"). |
| `blood` | To summon this card, you must pay X HP. You cannot pay while your HP is X or less. |
| `self_destruct` | This monster sends itself to the graveyard when the condition happens; this counts as being destroyed. |
| `taunt` | While this monster is on the field, the opponent can only choose monsters with Taunt as attack targets. |
| `flying` | When the opponent has monsters on the field but none with Taunt, this monster can attack the opponent's HP directly, bypassing those monsters. |
| `kill` | Triggers when this monster attacks and destroys one of the opponent's monsters. |
| `per_turn` | While this monster is on the field, its owner can activate the effect once per turn, in Main 1 or Main 2. |
| `from_graveyard` | While this card is in the graveyard, its owner can activate the effect once per turn, in Main 1 or Main 2. The card stays in the graveyard. |
| `on_field` | Continuous effect: it works only while this monster is on your field. An effect that counts cards counts this monster too, unless it says "other" (or "except itself"). |
| `special_summon` | Summoning by an effect: put a monster onto the field with an effect, only while a slot is free. It does not use the turn's summon and pays no cost (Sacrifice, Pay Life, Presence). The monster can attack in that turn but cannot change stance in that turn. If no stance is stated, its owner chooses. |
| `normal_summon` | Put a monster from your hand onto the field with the turn's summon, paying its cost (Sacrifice, Pay Life, Presence). A Special Summon, a token appearing, or a monster placed by an effect is not a Normal Summon. |
| `summoned` | Triggers when this monster is Normal Summoned from the hand onto the field. A Special Summon, a token appearing, or a monster placed by an effect does not trigger this effect. |
| `turn_start` | Triggers at the start of its owner's turn, after the draw and before Main 1, while this card is on the field (a monster, or an Environment in its zone). |
| `opp_turn_start` | Environment Spell: triggers at the start of the opponent's turn, after they draw and before their Main 1, while this card is in its Environment zone. |
| `controller_turn_start` | Monster: triggers at the start of the turn of the player who controls it (whose field it stands on, even when its owner is the opponent), after they draw and before their Main 1. |
| `turn_end` | Triggers at the start of the End phase of its owner's turn, while this monster is on the field. |
| `attack` | Triggers when this monster attacks one of the opponent's monsters, before the battle is resolved. |
| `heal` | Triggers each time you heal (gain at least 1 HP) while this monster is on your field. |
| `equip_destroyed` | Equip Spell: triggers when the monster this card is attached to is destroyed (in battle without an Undying save, by Self-Destruct, or by a destroying effect), before this card goes to the graveyard. Sacrifice, Recall or returning the monster to the hand is not being destroyed; this card leaving the field on its own (destroyed by Gust) does not trigger it either. |
| `equip_attached` | Equip Spell: triggers once when this card finishes attaching to its monster, after its cast resolves (a negated cast never does). The equip is already attached when the effect runs. |
| `undying` | Each turn, the first N times this monster would be destroyed in battle (attacking or attacked), it stays on the field. Damage still applies. It does not stop Self-Destruct, Sacrifice or destroying effects. |
| `recall` | The monster leaves the field for its owner's hand at a random position, or, when the text says "to the deck", into its owner's deck, which is then shuffled. It is not a destroy: Undying, Arcane Ward and turn wards do not stop it. A monster with the Recall keyword returns to hand by itself after it finishes its attack (damage dealt) while still on the field. |
| `cast` | Spell: used from your hand in your Main 1 / Main 2; the effect resolves at once, then the card goes to the graveyard. |
| `attacked` | Trap: set face down on the field, triggers when the opponent attacks you. Only one trap per attack, and a trap cannot trigger in the turn it was set. |
| `opp_summon` | Trap: set face down on the field, triggers right after the opponent Normal Summons a monster, before that monster's On Normal Summon effect. A Special Summon cannot open it. Only one trap per summon, and a trap cannot trigger in the turn it was set. |
| `opp_effect` | Face-down Trap: triggers when the opponent adds an effect to the chain. The trap resolves before the effect it answers. |
| `opp_draw_effect` | Face-down Trap: triggers when the opponent adds to the chain an effect by which they draw, or search a card from their deck to their hand. The trap resolves before the effect it answers. The turn's normal draw, taking a card from the graveyard, stealing from a hand and an effect that only makes you draw do not count. |
| `from_hand` | Monster in the hand: when the opponent activates an effect, send this card from the hand to the graveyard to answer it. Each player uses at most one From hand card per turn. |
| `ally_battle_destroyed` | Trap: set face down on the field, triggers when one of your monsters is destroyed in battle (attacking or defending) and the monster that destroyed it is still on the field. It opens in either player's turn, before the destroyed monster's Destroyed / Sent to Graveyard effects. A tie (both destroyed) or a monster saved by Undying does not open it. Only one trap per battle, and a trap cannot trigger in the turn it was set. |
| `ally_destroyed` | Continuous Spell: runs each time a monster on your field is destroyed (in battle, by an effect or by Self-Destruct), after that monster's Destroyed / Sent to Graveyard effects. A Sacrifice, a Recall, an Undying save or a destroy ward does not count. |
| `opp_special_summon` | Continuous Spell: runs each time the opponent Special Summons a monster (any summon that is not a Normal Summon, tokens included), after that monster lands on the field. |
| `opp_third_summon` | Trap: set face down on the field, triggers when the opponent summons their third monster of their turn (Normal Summons, Special Summons and tokens all count, 1 per monster). It opens once per turn, after that summon and every effect it set off have resolved. A trap cannot trigger in the turn it was set. |
| `follow_summon` | Monster in the hand: each time another monster of the stated faction (not a copy of this card) is summoned onto your field (Normal Summon or Special Summon) and you have a free slot, you are asked whether to Special Summon this card from the hand. The question opens only while you hold this card, so the opponent learns that you hold it. |
| `leave` | Triggers when this monster leaves the field by any route: destroyed, sacrificed, recalled, returned to hand or deck, or taken as merge material. A monster kept by Undying has not left. The effect runs for the card's owner. |

## Self-destruct conditions

| id | Vietnamese | English |
|---|---|---|
| `after_attack` | sau khi đánh | after attacking |
| `own_turn_end` | cuối lượt của mình | at the end of your turn |
| `opponent_turn_end` | cuối lượt đối phương | at the end of the opponent's turn |
| `hand_empty` | khi hết bài trên tay | when your hand is empty |
| `targeted` | khi bị nhắm đến | when targeted |

## Factions (Phe)

| id | Vietnamese | English |
|---|---|---|
| `dragon` | Rồng | Dragon |
| `goblin` | Goblin | Goblin |
| `forest` | Rừng | Forest |
| `knight` | Hiệp sĩ | Knight |
| `lac_hong` | Lạc Hồng | Lac Hong |
| `tay_du` | Tây Du | Journey West |
| `fairy_tale` | Cổ Tích | Fairy Tale |

## Card tags

| id | Vietnamese | English |
|---|---|---|
| `offering` | Lễ vật | Offering |
| `kaiju` | Cự Thú | Kaiju |
| `oath` | Lời thề | Oath |

## Counter kinds

| id | Vietnamese | English |
|---|---|---|
| `growth` | Trưởng thành | Growth |
| `good` | Thiện | Good |
| `evil` | Ác | Evil |
| `bolt` | Lẫy | Bolt |
| `elixir` | Kim Đan | Elixir |
| `egg` | Trứng | Egg |
| `tribulation` | Nạn | Tribulation |
