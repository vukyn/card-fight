package cards

// Condition is one self-destruct condition with its Vietnamese label.
type Condition struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Keyword is a named effect keyword shown by the UI and explained to the agent.
// Live marks keywords that exist in play today; only those are published.
type Keyword struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Color   string `json:"color"` // theme token name
	Explain string `json:"explain"`
	Live    bool   `json:"-"`
	// InText marks a term used inside an effect's text rather than as its trigger or a card field;
	// the UI colours its label wherever it appears in an effect body.
	InText bool `json:"in_text,omitempty"`
	// Conditions lists the self-destruct conditions; set only on self_destruct.
	Conditions []Condition `json:"conditions,omitempty"`
}

var keywords = []Keyword{
	{ID: "destroyed", Label: "Bị phá", Color: "keyword.destroyed", Explain: "Kích hoạt khi quái này bị phá trên field.", Live: true},
	{ID: "graveyard", Label: "Xuống mộ", Color: "keyword.graveyard", Explain: "Kích hoạt khi lá này vào mộ: bị phá, bị bỏ từ tay ở phase End, hoặc bị bỏ bởi một hiệu ứng (như Lucky Rummage).", Live: true},
	{ID: "presence", Label: "Hiện diện", Color: "keyword.presence", Explain: "Chỉ summon được lá này khi trên field của bạn có quái khớp điều kiện đã ghi (đúng tên, tên có chữ, hoặc cùng Phe; quái hoặc token, nhưng token không thuộc Phe nào). Quái đó không bị tiêu hao.", Live: true},
	{ID: "sacrifice", Label: "Hiến tế", Color: "keyword.sacrifice", Explain: "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ. Có ghi điều kiện thì chỉ quái khớp mới được hiến tế, ví dụ Hiến tế (1 Phe Goblin) hay Hiến tế (1 \"X\").", Live: true},
	{ID: "blood", Label: "Trả máu", Color: "keyword.blood", Explain: "Muốn summon lá này, phải trả X HP. Không được trả khi HP còn bằng hoặc ít hơn X.", Live: true},
	{ID: "self_destruct", Label: "Tự huỷ", Color: "keyword.self_destruct", Explain: "Quái này tự vào mộ khi điều kiện xảy ra; tính là bị phá.", Live: true, Conditions: []Condition{
		{ID: "after_attack", Label: "sau khi đánh"},
		{ID: "own_turn_end", Label: "cuối lượt của mình"},
		{ID: "opponent_turn_end", Label: "cuối lượt đối phương"},
		{ID: "hand_empty", Label: "khi hết bài trên tay"},
		{ID: "targeted", Label: "khi bị nhắm đến"},
	}},
	{ID: "taunt", Label: "Khiêu khích", Color: "keyword.taunt", Explain: "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công.", Live: true},
	// Bay is an engine rule set in the card data (`flying: true`); no script.
	{ID: "flying", Label: "Bay", Color: "keyword.flying", Explain: "Khi đối phương có quái trên field nhưng không có quái Khiêu khích, quái này được tấn công thẳng vào HP đối phương, bỏ qua các quái đó.", Live: true},
	{ID: "kill", Label: "Tiêu diệt", Color: "keyword.kill", Explain: "Kích hoạt khi quái này tấn công và phá được một quái của đối phương.", Live: true},
	{ID: "per_turn", Label: "Mỗi lượt", Color: "keyword.per_turn", Explain: "Khi quái này ở trên field, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2.", Live: true},
	{ID: "from_graveyard", Label: "Dưới mộ", Color: "keyword.from_graveyard", Explain: "Khi lá này nằm trong mộ, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2. Lá vẫn nằm lại trong mộ.", Live: true},
	{ID: "on_field", Label: "Trên sân", Color: "keyword.on_field", Explain: `Hiệu ứng liên tục: chỉ có tác dụng khi quái này ở trên field của bạn. Hiệu ứng đếm lá thì tính cả chính quái này, trừ khi ghi "khác" (hoặc "ngoại trừ bản thân").`, Live: true},
	{ID: "special_summon", Label: "Triệu hồi ĐB", Color: "keyword.special_summon", Explain: "Triệu hồi đặc biệt: đưa quái lên field bằng hiệu ứng, chỉ khi còn ô trống. Không dùng lượt summon, không trả giá (Hiến tế, Trả máu, Hiện diện). Quái tấn công được ngay trong lượt đó nhưng không đổi thế được trong lượt đó. Không ghi thế thì người sở hữu chọn.", Live: true, InText: true},
	{ID: "normal_summon", Label: "Triệu hồi thường", Color: "keyword.normal_summon", Explain: "Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.", Live: true, InText: true},
	// Khi được Triệu hồi thường (EFX-039) is a monster trigger, fired only by a Triệu hồi thường.
	{ID: "summoned", Label: "Khi được Triệu hồi thường", Color: "keyword.summoned", Explain: "Kích hoạt khi quái này được Triệu hồi thường từ tay lên field. Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên không kích hoạt hiệu ứng này.", Live: true},
	{ID: "turn_start", Label: "Đầu lượt", Color: "keyword.turn_start", Explain: "Kích hoạt ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi quái này còn trên field.", Live: true},
	{ID: "turn_end", Label: "Cuối lượt", Color: "keyword.turn_end", Explain: "Kích hoạt ở đầu phase End của lượt người sở hữu, khi quái này còn trên field.", Live: true},
	{ID: "attack", Label: "Khi tấn công", Color: "keyword.attack", Explain: "Kích hoạt khi quái này tấn công một quái của đối phương, trước khi tính trận.", Live: true},
	{ID: "heal", Label: "Khi hồi máu", Color: "keyword.heal", Explain: "Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn.", Live: true},
	// Khi quái được gắn bị phá (EFX-048) is an equip's trigger: the monster it is attached to is destroyed.
	{ID: "equip_destroyed", Label: "Khi quái được gắn bị phá", Color: "keyword.equip_destroyed", Explain: "Lá Trang bị: kích hoạt khi quái được gắn lá này bị phá (trong battle mà không được Bất tử cứu, do Tự huỷ, hoặc do hiệu ứng phá), trước khi lá này vào mộ. Hiến tế, Thu hồi hay trả quái về tay không phải bị phá; lá này tự rời sân (bị Gust phá) cũng không kích hoạt.", Live: true},
	// Bất tử (EFX-012) and Thu hồi (EFX-014) are engine rules set in the card data (`undying: N`,
	// `recall: true`), like Khiêu khích; no script.
	{ID: "undying", Label: "Bất tử", Color: "keyword.undying", Explain: "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá.", Live: true},
	{ID: "recall", Label: "Thu hồi", Color: "keyword.recall", Explain: "Sau khi quái này đánh xong (đã tính sát thương) mà vẫn còn trên field, nó trở về tay người sở hữu. Không tính là bị phá.", Live: true},
	// Kích hoạt (RUL-011) is the trigger of an instant spell; only spells carry it.
	{ID: "cast", Label: "Kích hoạt", Color: "keyword.cast", Explain: "Lá Phép: dùng từ tay trong Main 1 / Main 2 của bạn, hiệu ứng chạy ngay rồi lá xuống mộ.", Live: true},
	// Khi bị tấn công (RUL-012) is the trigger of a trap; only traps carry it.
	{ID: "attacked", Label: "Khi bị tấn công", Color: "keyword.attacked", Explain: "Lá Bẫy: úp trên field, kích hoạt khi đối phương tấn công bạn. Mỗi đòn tấn công chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.", Live: true},
	// Khi đối thủ Triệu hồi thường (EFX-033) is the other trigger of a trap: after the opponent's Triệu hồi thường.
	{ID: "opp_summon", Label: "Khi đối thủ Triệu hồi thường", Color: "keyword.opp_summon", Explain: "Lá Bẫy: úp trên field, kích hoạt ngay sau khi đối phương Triệu hồi thường một quái, trước hiệu ứng Khi được Triệu hồi thường của quái đó. Triệu hồi ĐB không mở được. Mỗi lần summon chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.", Live: true},
	{ID: "opp_effect", Label: "Khi đối thủ kích hoạt hiệu ứng", Color: "keyword.opp_effect", Explain: "Lá Bẫy úp: kích hoạt khi đối thủ đưa một hiệu ứng vào chuỗi. Bẫy giải quyết trước hiệu ứng nó đáp lại.", Live: true},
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
