package cards

// Condition is one self-destruct condition with its Vietnamese label and its English twin.
type Condition struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en"`
}

// Keyword is a named effect keyword shown by the UI and explained to the agent.
// Live marks keywords that exist in play today; only those are published.
// Label and Explain are for the UI (Vietnamese); LabelEN and ExplainEN are their English twins, which
// the agent prompt reads (AGT-016). data/cards/GLOSSARY.md is the source of every English value.
type Keyword struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	LabelEN   string `json:"label_en"`
	Color     string `json:"color"` // theme token name
	Explain   string `json:"explain"`
	ExplainEN string `json:"explain_en"`
	Live      bool   `json:"-"`
	// InText marks a term used inside an effect's text rather than as its trigger or a card field;
	// the UI colours its label wherever it appears in an effect body.
	InText bool `json:"in_text,omitempty"`
	// Conditions lists the self-destruct conditions; set only on self_destruct.
	Conditions []Condition `json:"conditions,omitempty"`
}

var keywords = []Keyword{
	{ID: "destroyed", Label: "Bị phá", LabelEN: "Destroyed", Color: "keyword.destroyed", Explain: "Kích hoạt khi quái này bị phá trên field.", ExplainEN: "Triggers when this monster is destroyed on the field.", Live: true},
	{ID: "graveyard", Label: "Xuống mộ", LabelEN: "Sent to Graveyard", Color: "keyword.graveyard", Explain: "Kích hoạt khi lá này vào mộ: bị phá, bị bỏ từ tay ở phase End, hoặc bị bỏ bởi một hiệu ứng (như Lucky Rummage).", ExplainEN: "Triggers when this card goes to the graveyard: destroyed, discarded from the hand in the End phase, or discarded by an effect (such as Lucky Rummage).", Live: true},
	{ID: "presence", Label: "Hiện diện", LabelEN: "Presence", Color: "keyword.presence", Explain: "Chỉ summon được lá này khi trên field của bạn có quái khớp điều kiện đã ghi (đúng tên, tên có chữ, hoặc cùng Phe; quái hoặc token, nhưng token không thuộc Phe nào). Quái đó không bị tiêu hao.", ExplainEN: "You can summon this card only while your field has a monster that meets the stated condition (the exact name, a name containing the text, or the same faction; a monster or a token, but tokens belong to no faction). That monster is not used up.", Live: true},
	{ID: "sacrifice", Label: "Hiến tế", LabelEN: "Sacrifice", Color: "keyword.sacrifice", Explain: "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ. Có ghi điều kiện thì chỉ quái khớp mới được hiến tế, ví dụ Hiến tế (1 Phe Goblin) hay Hiến tế (1 \"X\").", ExplainEN: `To summon this card, you must send X of your monsters on the field to the graveyard. If a condition is stated, only matching monsters can be sacrificed, for example Sacrifice (1 Goblin faction) or Sacrifice (1 "X").`, Live: true},
	{ID: "blood", Label: "Trả máu", LabelEN: "Pay Life", Color: "keyword.blood", Explain: "Muốn summon lá này, phải trả X HP. Không được trả khi HP còn bằng hoặc ít hơn X.", ExplainEN: "To summon this card, you must pay X HP. You cannot pay while your HP is X or less.", Live: true},
	{ID: "self_destruct", Label: "Tự huỷ", LabelEN: "Self-Destruct", Color: "keyword.self_destruct", Explain: "Quái này tự vào mộ khi điều kiện xảy ra; tính là bị phá.", ExplainEN: "This monster sends itself to the graveyard when the condition happens; this counts as being destroyed.", Live: true, Conditions: []Condition{
		{ID: "after_attack", Label: "sau khi đánh", LabelEN: "after attacking"},
		{ID: "own_turn_end", Label: "cuối lượt của mình", LabelEN: "at the end of your turn"},
		{ID: "opponent_turn_end", Label: "cuối lượt đối phương", LabelEN: "at the end of the opponent's turn"},
		{ID: "hand_empty", Label: "khi hết bài trên tay", LabelEN: "when your hand is empty"},
		{ID: "targeted", Label: "khi bị nhắm đến", LabelEN: "when targeted"},
	}},
	{ID: "taunt", Label: "Khiêu khích", LabelEN: "Taunt", Color: "keyword.taunt", Explain: "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công.", ExplainEN: "While this monster is on the field, the opponent can only choose monsters with Taunt as attack targets.", Live: true},
	// Bay is an engine rule set in the card data (`flying: true`); no script.
	{ID: "flying", Label: "Bay", LabelEN: "Flying", Color: "keyword.flying", Explain: "Khi đối phương có quái trên field nhưng không có quái Khiêu khích, quái này được tấn công thẳng vào HP đối phương, bỏ qua các quái đó.", ExplainEN: "When the opponent has monsters on the field but none with Taunt, this monster can attack the opponent's HP directly, bypassing those monsters.", Live: true},
	{ID: "kill", Label: "Tiêu diệt", LabelEN: "Slay", Color: "keyword.kill", Explain: "Kích hoạt khi quái này tấn công và phá được một quái của đối phương.", ExplainEN: "Triggers when this monster attacks and destroys one of the opponent's monsters.", Live: true},
	{ID: "per_turn", Label: "Mỗi lượt", LabelEN: "Once per Turn", Color: "keyword.per_turn", Explain: "Khi quái này ở trên field, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2.", ExplainEN: "While this monster is on the field, its owner can activate the effect once per turn, in Main 1 or Main 2.", Live: true},
	{ID: "from_graveyard", Label: "Dưới mộ", LabelEN: "In Graveyard", Color: "keyword.from_graveyard", Explain: "Khi lá này nằm trong mộ, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2. Lá vẫn nằm lại trong mộ.", ExplainEN: "While this card is in the graveyard, its owner can activate the effect once per turn, in Main 1 or Main 2. The card stays in the graveyard.", Live: true},
	{ID: "on_field", Label: "Trên sân", LabelEN: "On Field", Color: "keyword.on_field", Explain: `Hiệu ứng liên tục: chỉ có tác dụng khi quái này ở trên field của bạn. Hiệu ứng đếm lá thì tính cả chính quái này, trừ khi ghi "khác" (hoặc "ngoại trừ bản thân").`, ExplainEN: `Continuous effect: it works only while this monster is on your field. An effect that counts cards counts this monster too, unless it says "other" (or "except itself").`, Live: true},
	{ID: "special_summon", Label: "Triệu hồi ĐB", LabelEN: "Special Summon", Color: "keyword.special_summon", Explain: "Triệu hồi đặc biệt: đưa quái lên field bằng hiệu ứng, chỉ khi còn ô trống. Không dùng lượt summon, không trả giá (Hiến tế, Trả máu, Hiện diện). Quái tấn công được ngay trong lượt đó nhưng không đổi thế được trong lượt đó. Không ghi thế thì người sở hữu chọn.", ExplainEN: "Summoning by an effect: put a monster onto the field with an effect, only while a slot is free. It does not use the turn's summon and pays no cost (Sacrifice, Pay Life, Presence). The monster can attack in that turn but cannot change stance in that turn. If no stance is stated, its owner chooses.", Live: true, InText: true},
	{ID: "normal_summon", Label: "Triệu hồi thường", LabelEN: "Normal Summon", Color: "keyword.normal_summon", Explain: "Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.", ExplainEN: "Put a monster from your hand onto the field with the turn's summon, paying its cost (Sacrifice, Pay Life, Presence). A Special Summon, a token appearing, or a monster placed by an effect is not a Normal Summon.", Live: true, InText: true},
	// Khi được Triệu hồi thường (EFX-039) is a monster trigger, fired only by a Triệu hồi thường.
	{ID: "summoned", Label: "Khi được Triệu hồi thường", LabelEN: "On Normal Summon", Color: "keyword.summoned", Explain: "Kích hoạt khi quái này được Triệu hồi thường từ tay lên field. Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên không kích hoạt hiệu ứng này.", ExplainEN: "Triggers when this monster is Normal Summoned from the hand onto the field. A Special Summon, a token appearing, or a monster placed by an effect does not trigger this effect.", Live: true},
	{ID: "turn_start", Label: "Đầu lượt", LabelEN: "Start of Turn", Color: "keyword.turn_start", Explain: "Kích hoạt ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi lá này còn trên field (quái, hoặc lá Môi trường còn trong ô Môi trường).", ExplainEN: "Triggers at the start of its owner's turn, after the draw and before Main 1, while this card is on the field (a monster, or an Environment in its zone).", Live: true},
	// Đầu lượt của đối thủ (EFX-071) is an environment's trigger at the opponent's turn start.
	{ID: "opp_turn_start", Label: "Đầu lượt của đối thủ", LabelEN: "Start of Opponent's Turn", Color: "keyword.opp_turn_start", Explain: "Lá Môi trường: kích hoạt ở đầu lượt của đối thủ, sau khi đối thủ rút bài và trước Main 1 của họ, khi lá này còn trong ô Môi trường.", ExplainEN: "Environment Spell: triggers at the start of the opponent's turn, after they draw and before their Main 1, while this card is in its Environment zone.", Live: true},
	{ID: "turn_end", Label: "Cuối lượt", LabelEN: "End of Turn", Color: "keyword.turn_end", Explain: "Kích hoạt ở đầu phase End của lượt người sở hữu, khi quái này còn trên field.", ExplainEN: "Triggers at the start of the End phase of its owner's turn, while this monster is on the field.", Live: true},
	{ID: "attack", Label: "Khi tấn công", LabelEN: "On Attack", Color: "keyword.attack", Explain: "Kích hoạt khi quái này tấn công một quái của đối phương, trước khi tính trận.", ExplainEN: "Triggers when this monster attacks one of the opponent's monsters, before the battle is resolved.", Live: true},
	{ID: "heal", Label: "Khi hồi máu", LabelEN: "On Heal", Color: "keyword.heal", Explain: "Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn.", ExplainEN: "Triggers each time you heal (gain at least 1 HP) while this monster is on your field.", Live: true},
	// Khi quái được gắn bị phá (EFX-048) is an equip's trigger: the monster it is attached to is destroyed.
	{ID: "equip_destroyed", Label: "Khi quái được gắn bị phá", LabelEN: "Equipped Monster Destroyed", Color: "keyword.equip_destroyed", Explain: "Lá Trang bị: kích hoạt khi quái được gắn lá này bị phá (trong battle mà không được Bất tử cứu, do Tự huỷ, hoặc do hiệu ứng phá), trước khi lá này vào mộ. Hiến tế, Thu hồi hay trả quái về tay không phải bị phá; lá này tự rời sân (bị Gust phá) cũng không kích hoạt.", ExplainEN: "Equip Spell: triggers when the monster this card is attached to is destroyed (in battle without an Undying save, by Self-Destruct, or by a destroying effect), before this card goes to the graveyard. Sacrifice, Recall or returning the monster to the hand is not being destroyed; this card leaving the field on its own (destroyed by Gust) does not trigger it either.", Live: true},
	// Khi gắn (EFX-061) is the other equip trigger: once the equip's cast resolves onto its monster.
	{ID: "equip_attached", Label: "Khi gắn", LabelEN: "When attached", Color: "keyword.equip_attached", Explain: "Lá Trang bị: kích hoạt một lần khi lá này được gắn xong lên quái, sau khi lá này được kích hoạt thành công (không bị vô hiệu). Lá này gắn rồi mới chạy hiệu ứng.", ExplainEN: "Equip Spell: triggers once when this card finishes attaching to its monster, after its cast resolves (a negated cast never does). The equip is already attached when the effect runs.", Live: true},
	// Bất tử (EFX-012) and Thu hồi (EFX-014) are engine rules set in the card data (`undying: N`,
	// `recall: true`), like Khiêu khích; no script. Thu hồi is also an in-text term (effects that
	// return a monster to hand or deck, `InText`), so one id serves the Shadow Assassin chip and effect bodies.
	{ID: "undying", Label: "Bất tử", LabelEN: "Undying", Color: "keyword.undying", Explain: "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá.", ExplainEN: "Each turn, the first N times this monster would be destroyed in battle (attacking or attacked), it stays on the field. Damage still applies. It does not stop Self-Destruct, Sacrifice or destroying effects.", Live: true},
	{ID: "recall", Label: "Thu hồi", LabelEN: "Recall", Color: "keyword.recall", Explain: "Quái rời field về tay người sở hữu (vị trí ngẫu nhiên), hoặc về deck của người sở hữu (deck được xáo) khi hiệu ứng ghi \"về deck\". Không tính là bị phá: Bất tử, Arcane Ward hay Màn Chắn Thiêng đều không cản. Quái có từ khoá Thu hồi tự trở về tay sau khi đánh xong (đã tính sát thương) mà vẫn còn trên field.", ExplainEN: "The monster leaves the field for its owner's hand at a random position, or, when the text says \"to the deck\", into its owner's deck, which is then shuffled. It is not a destroy: Undying, Arcane Ward and turn wards do not stop it. A monster with the Recall keyword returns to hand by itself after it finishes its attack (damage dealt) while still on the field.", InText: true, Live: true},
	// Kích hoạt (RUL-011) is the trigger of an instant spell; only spells carry it.
	{ID: "cast", Label: "Kích hoạt", LabelEN: "Cast", Color: "keyword.cast", Explain: "Lá Phép: dùng từ tay trong Main 1 / Main 2 của bạn, hiệu ứng chạy ngay rồi lá xuống mộ.", ExplainEN: "Spell: used from your hand in your Main 1 / Main 2; the effect resolves at once, then the card goes to the graveyard.", Live: true},
	// Khi bị tấn công (RUL-012) is the trigger of a trap; only traps carry it.
	{ID: "attacked", Label: "Khi bị tấn công", LabelEN: "When Attacked", Color: "keyword.attacked", Explain: "Lá Bẫy: úp trên field, kích hoạt khi đối phương tấn công bạn. Mỗi đòn tấn công chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.", ExplainEN: "Trap: set face down on the field, triggers when the opponent attacks you. Only one trap per attack, and a trap cannot trigger in the turn it was set.", Live: true},
	// Khi đối thủ Triệu hồi thường (EFX-033) is the other trigger of a trap: after the opponent's Triệu hồi thường.
	{ID: "opp_summon", Label: "Khi đối thủ Triệu hồi thường", LabelEN: "On Opponent's Normal Summon", Color: "keyword.opp_summon", Explain: "Lá Bẫy: úp trên field, kích hoạt ngay sau khi đối phương Triệu hồi thường một quái, trước hiệu ứng Khi được Triệu hồi thường của quái đó. Triệu hồi ĐB không mở được. Mỗi lần summon chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.", ExplainEN: "Trap: set face down on the field, triggers right after the opponent Normal Summons a monster, before that monster's On Normal Summon effect. A Special Summon cannot open it. Only one trap per summon, and a trap cannot trigger in the turn it was set.", Live: true},
	{ID: "opp_effect", Label: "Khi đối thủ kích hoạt hiệu ứng", LabelEN: "On Opponent's Effect", Color: "keyword.opp_effect", Explain: "Lá Bẫy úp: kích hoạt khi đối thủ đưa một hiệu ứng vào chuỗi. Bẫy giải quyết trước hiệu ứng nó đáp lại.", ExplainEN: "Face-down Trap: triggers when the opponent adds an effect to the chain. The trap resolves before the effect it answers.", Live: true},
	// Khi quái của bạn bị phá trong chiến đấu (EFX-064): a trap's answer to its owner's monster dying in battle.
	{ID: "ally_battle_destroyed", Label: "Khi quái của bạn bị phá trong chiến đấu", LabelEN: "When Your Monster Is Destroyed in Battle", Color: "keyword.ally_battle_destroyed", Explain: "Lá Bẫy: úp trên field, kích hoạt khi một quái của bạn bị phá trong battle (tấn công hoặc bị tấn công) và quái đã phá nó vẫn còn trên field. Mở ở lượt của cả hai bên, trước Bị phá / Xuống mộ của quái bị phá. Hoà (cả hai cùng bị phá) và quái được Bất tử giữ lại thì không mở. Mỗi trận đánh chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.", ExplainEN: "Trap: set face down on the field, triggers when one of your monsters is destroyed in battle (attacking or defending) and the monster that destroyed it is still on the field. It opens in either player's turn, before the destroyed monster's Destroyed / Sent to Graveyard effects. A tie (both destroyed) or a monster saved by Undying does not open it. Only one trap per battle, and a trap cannot trigger in the turn it was set.", Live: true},
	{ID: "ally_destroyed", Label: "Khi quái của bạn bị phá", LabelEN: "When Your Monster Is Destroyed", Color: "keyword.ally_destroyed", Explain: "Lá Phép Liên tục: chạy mỗi khi một quái đứng trên sân của bạn bị phá (trong chiến đấu, bởi hiệu ứng hoặc Tự huỷ), sau Bị phá / Xuống mộ của quái đó. Hiến tế, Thu hồi, Bất tử giữ lại hay khiên chặn phá thì không tính.", ExplainEN: "Continuous Spell: runs each time a monster on your field is destroyed (in battle, by an effect or by Self-Destruct), after that monster's Destroyed / Sent to Graveyard effects. A Sacrifice, a Recall, an Undying save or a destroy ward does not count.", Live: true},
	{ID: "leave", Label: "Rời sân", LabelEN: "On Leave", Color: "keyword.leave", Explain: "Kích hoạt khi quái này rời sân bằng bất cứ cách nào: bị phá, bị hiến tế, Thu hồi, bị đưa về tay hay deck, hoặc làm nguyên liệu Khắc nhập. Quái được Bất tử giữ lại thì không rời sân. Hiệu ứng chạy cho chủ sở hữu lá bài.", ExplainEN: "Triggers when this monster leaves the field by any route: destroyed, sacrificed, recalled, returned to hand or deck, or taken as merge material. A monster kept by Undying has not left. The effect runs for the card's owner.", Live: true},
	{ID: "controller_turn_start", Label: "Đầu lượt của người điều khiển", LabelEN: "Start of Controller's Turn", Color: "keyword.controller_turn_start", Explain: "Quái: kích hoạt ở đầu lượt của người đang điều khiển nó (người có quái trên sân mình, kể cả khi lá thuộc về đối thủ), sau khi người đó rút bài và trước Main 1 của họ.", ExplainEN: "Monster: triggers at the start of the turn of the player who controls it (whose field it stands on, even when its owner is the opponent), after they draw and before their Main 1.", Live: true},
	// Từ tay (RUL-030): a monster answering a chain from the hand, spent to the graveyard; one per player per turn.
	{ID: "from_hand", Label: "Từ tay", LabelEN: "From hand", Color: "keyword.from_hand", Explain: "Quái trên tay: khi đối thủ kích hoạt hiệu ứng, bỏ lá này từ tay xuống mộ để đáp lại. Mỗi người chơi chỉ dùng một lá Từ tay mỗi lượt.", ExplainEN: "Monster in the hand: when the opponent activates an effect, send this card from the hand to the graveyard to answer it. Each player uses at most one From hand card per turn.", Live: true},
	// Khi đối thủ Triệu hồi ĐB (EFX-082): a continuous spell, each time the opponent Special Summons.
	{ID: "opp_special_summon", Label: "Khi đối thủ Triệu hồi ĐB", LabelEN: "When the Opponent Special Summons", Color: "keyword.opp_special_summon", Explain: "Lá Phép Liên tục: chạy mỗi khi đối thủ Triệu hồi ĐB một quái (mọi lần triệu hồi không phải Triệu hồi thường, kể cả token), sau khi quái đó lên sân.", ExplainEN: "Continuous Spell: runs each time the opponent Special Summons a monster (any summon that is not a Normal Summon, tokens included), after that monster lands on the field.", Live: true},
	// Khi đối thủ Triệu hồi lá thứ 3 (EFX-078): a trap answering the window the turn player's third summon of a turn opens.
	{ID: "opp_third_summon", Label: "Khi đối thủ Triệu hồi lá thứ 3", LabelEN: "On Opponent's Third Summon", Color: "keyword.opp_third_summon", Explain: "Lá Bẫy: úp trên field, kích hoạt khi đối thủ Triệu hồi quái thứ 3 trong lượt của họ (Triệu hồi thường, Triệu hồi ĐB và token đều tính, mỗi quái tính 1). Mỗi lượt chỉ mở một lần, sau khi lần triệu hồi đó và mọi hiệu ứng nó gây ra đã giải quyết xong. Bẫy không kích hoạt trong lượt nó được úp.", ExplainEN: "Trap: set face down on the field, triggers when the opponent summons their third monster of their turn (Normal Summons, Special Summons and tokens all count, 1 per monster). It opens once per turn, after that summon and every effect it set off have resolved. A trap cannot trigger in the turn it was set.", Live: true},
}

// Keywords returns every keyword definition, live or not.
func Keywords() []Keyword {
	return append([]Keyword(nil), keywords...)
}

// LiveKeywords returns only the keywords that exist in play today.
func LiveKeywords() []Keyword {
	out := []Keyword{}
	for _, k := range keywords {
		if k.Live {
			out = append(out, k)
		}
	}
	return out
}
