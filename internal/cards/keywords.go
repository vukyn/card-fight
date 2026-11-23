package cards

// Keyword is a named effect keyword shown by the UI and explained to the agent.
// Live marks keywords that exist in play today; only those are published.
type Keyword struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Color   string `json:"color"` // theme token name
	Explain string `json:"explain"`
	Live    bool   `json:"-"`
}

var keywords = []Keyword{
	{ID: "destroyed", Label: "Bị phá", Color: "keyword.destroyed", Explain: "Kích hoạt khi quái này bị phá trên field.", Live: true},
	{ID: "graveyard", Label: "Xuống mộ", Color: "keyword.graveyard", Explain: "Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End.", Live: true},
	{ID: "sacrifice", Label: "Hiến tế", Color: "keyword.sacrifice", Explain: "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ."},
	{ID: "blood", Label: "Trả máu", Color: "keyword.blood", Explain: "Muốn summon lá này, phải trả X HP. Không được trả khi HP còn bằng hoặc ít hơn X."},
	{ID: "self_destruct", Label: "Tự huỷ", Color: "keyword.self_destruct", Explain: "Quái này tự vào mộ khi điều kiện xảy ra; tính là bị phá."},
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
