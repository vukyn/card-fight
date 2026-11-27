import type { Keyword } from "@/types";

/** The live keywords as GET /api/keywords sends them. */
export const KEYWORDS: Keyword[] = [
  { id: "destroyed", label: "Bị phá", color: "keyword.destroyed", explain: "Kích hoạt khi quái này bị phá trên field." },
  {
    id: "graveyard",
    label: "Xuống mộ",
    color: "keyword.graveyard",
    explain: "Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End.",
  },
  { id: "presence", label: "Hiện diện", color: "keyword.presence", explain: "Chỉ summon được lá này khi trên field của bạn có quái khớp điều kiện đã ghi (đúng tên, tên có chữ, hoặc cùng Phe; quái hoặc token, nhưng token không thuộc Phe nào). Quái đó không bị tiêu hao." },
  { id: "sacrifice", label: "Hiến tế", color: "keyword.sacrifice", explain: "Muốn summon lá này, phải đưa X quái của bạn trên field vào mộ. Có ghi điều kiện thì chỉ quái khớp mới được hiến tế, ví dụ Hiến tế (1 Phe Goblin) hay Hiến tế (1 đúng tên \"X\")." },
  { id: "blood", label: "Trả máu", color: "keyword.blood", explain: "Muốn triệu hồi lá này, phải trả số HP ghi trên lá." },
  {
    id: "self_destruct",
    label: "Tự huỷ",
    color: "keyword.self_destruct",
    explain: "Lá này tự bị phá khi một trong các điều kiện sau xảy ra.",
    conditions: [
      { id: "after_attack", label: "sau khi đánh" },
      { id: "own_turn_end", label: "cuối lượt của mình" },
      { id: "opponent_turn_end", label: "cuối lượt đối phương" },
      { id: "hand_empty", label: "khi hết bài trên tay" },
      { id: "targeted", label: "khi bị nhắm đến" },
    ],
  },
  {
    id: "taunt",
    label: "Khiêu khích",
    color: "keyword.taunt",
    explain: "Khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công.",
  },
  {
    id: "flying",
    label: "Bay",
    color: "keyword.flying",
    explain: "Khi đối phương có quái trên field nhưng không có quái Khiêu khích, quái này được tấn công thẳng vào HP đối phương, bỏ qua các quái đó.",
  },
  {
    id: "kill",
    label: "Tiêu diệt",
    color: "keyword.kill",
    explain: "Kích hoạt khi quái này tấn công và phá được một quái của đối phương.",
  },
  { id: "per_turn", label: "Mỗi lượt", color: "keyword.per_turn", explain: "Chủ động kích hoạt một lần mỗi lượt khi quái này đang trên field." },
  { id: "from_graveyard", label: "Dưới mộ", color: "keyword.from_graveyard", explain: "Chủ động kích hoạt từ mộ khi đủ điều kiện." },
  { id: "on_field", label: "Trên sân", color: "keyword.on_field", explain: "Hiệu ứng liên tục khi quái này ở trên field của bạn." },
  {
    id: "special_summon",
    label: "Triệu hồi ĐB",
    color: "keyword.special_summon",
    explain: "Triệu hồi đặc biệt: đưa quái lên field bằng hiệu ứng, không dùng lượt summon, không trả giá.",
    in_text: true,
  },
  {
    id: "normal_summon",
    label: "Triệu hồi thường",
    color: "keyword.normal_summon",
    explain: "Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.",
    in_text: true,
  },
  {
    id: "summoned",
    label: "Khi được Triệu hồi thường",
    color: "keyword.summoned",
    explain: "Kích hoạt khi quái này được Triệu hồi thường từ tay lên field. Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên không kích hoạt hiệu ứng này.",
  },
  { id: "turn_end", label: "Cuối lượt", color: "keyword.turn_end", explain: "Kích hoạt tự động ở cuối lượt của chủ lá, khi quái này đang trên field." },
  { id: "attack", label: "Khi tấn công", color: "keyword.attack", explain: "Kích hoạt khi quái này tấn công một quái của đối phương, trước khi tính trận." },
  { id: "heal", label: "Khi hồi máu", color: "keyword.heal", explain: "Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn." },
  {
    id: "equip_destroyed",
    label: "Khi quái được gắn bị phá",
    color: "keyword.equip_destroyed",
    explain:
      "Lá Trang bị: kích hoạt khi quái được gắn lá này bị phá (trong battle mà không được Bất tử cứu, do Tự huỷ, hoặc do hiệu ứng phá), trước khi lá này vào mộ. Hiến tế, Thu hồi hay trả quái về tay không phải bị phá; lá này tự rời sân (bị Gust phá) cũng không kích hoạt.",
  },
  {
    id: "undying",
    label: "Bất tử",
    color: "keyword.undying",
    explain: "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá.",
  },
  {
    id: "recall",
    label: "Thu hồi",
    color: "keyword.recall",
    explain: "Sau khi quái này đánh xong (đã tính sát thương) mà vẫn còn trên field, nó trở về tay người sở hữu. Không tính là bị phá.",
  },
  {
    id: "cast",
    label: "Kích hoạt",
    color: "keyword.cast",
    explain: "Lá Phép: dùng từ tay trong Main 1 / Main 2 của bạn, hiệu ứng chạy ngay rồi lá xuống mộ.",
  },
  {
    id: "attacked",
    label: "Khi bị tấn công",
    color: "keyword.attacked",
    explain: "Lá Bẫy: úp trên field, kích hoạt khi đối phương tấn công bạn. Mỗi đòn tấn công chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.",
  },
  {
    id: "opp_summon",
    label: "Khi đối thủ Triệu hồi thường",
    color: "keyword.opp_summon",
    explain: "Lá Bẫy: úp trên field, kích hoạt ngay sau khi đối phương Triệu hồi thường một quái, trước hiệu ứng Khi được Triệu hồi thường của quái đó. Triệu hồi ĐB không mở được. Mỗi lần summon chỉ một bẫy, và bẫy không kích hoạt trong lượt nó được úp.",
  },
];
