## Card Fight — Cách chơi (v2)

Game đấu bài 1-vs-1 trên trình duyệt: bạn (người chơi 0) đấu với agent Claude (người chơi 1). Luật đầy đủ nằm ở mục 5 của `docs/superpowers/specs/2026-11-18-agent-arena-design.md`; mọi hằng số nằm trong struct `engine.Ruleset`.

### Mục tiêu

Đưa HP đối thủ về 0 hoặc thấp hơn, hoặc để đối thủ phải rút khi deck đã hết (deck-out).

Mỗi bên có thể **đầu hàng** bất cứ lúc nào sau khi đã chọn đi trước / đi sau, kể cả trong lượt của đối thủ: ván kết thúc ngay và bên kia thắng. Claude cũng có thể đầu hàng khi chắc chắn thua.

### Thiết lập

- HP khởi đầu **30**. Deck từ **20** đến **30** lá (mỗi người tự chọn cỡ deck của mình), được xáo bằng RNG có seed. Một số hiệu ứng hồi HP, nhưng HP không bao giờ vượt quá 30. Khi đối thủ có **Trái Đắng** trên sân, mỗi lần bạn hồi HP thành mất HP: bạn mất đúng số HP lẽ ra hồi được (đầy HP thì không có gì xảy ra). Khi đối thủ có **Phòng Ác Mộng** trên sân, mỗi lần bạn nhận sát thương từ hiệu ứng, bạn nhận thêm 1 (sát thương chiến đấu và máu trả thì không tính).
- Mỗi lá tối đa **3** bản trong một deck (các bản in cộng chung). Danh sách giới hạn (`data/limits.yaml`) có thể hạ một lá xuống **2**, **1** bản, hoặc **cấm** hẳn.
- Deck của bạn (mục "Bộ deck") chỉ dùng **lá bạn đang có**: mỗi bản in không quá số bản trong bộ sưu tập. Claude luôn dùng các deck có sẵn (Rồng, Goblin, Rừng, Hiệp sĩ).
- Bài có `Name`, `ATK`, `DEF` (0–99). Một số lá còn có giá summon (Hiện diện, Hiến tế, Trả máu) hoặc điều kiện Tự huỷ.
- Đầu ván xào deck rồi tung đồng xu; người thắng chọn **đi trước** hoặc **đi sau**, rồi mỗi người rút **4** lá. Lượt đếm từ 1.
- Sau khi rút bài đầu trận, trước lượt 1, cả hai người chơi cùng lúc chọn **Giữ bài** hoặc **Đổi bài** (một lần, miễn phí). Đổi bài là đưa cả tay về deck, xáo deck rồi rút lại đúng số lá đó. Bạn không thấy lựa chọn của đối phương cho đến khi cả hai đã trả lời; khi đó đổi bài được xử lý người đi trước trước, và đối phương chỉ biết bạn đã đổi chứ không thấy lá nào. Quá 45 giây không chọn thì tự Giữ bài. Lượt 1 bắt đầu khi cả hai đã chọn.

### Một lượt

Một lượt có 5 phase: `draw → main1 → battle → main2 → end`, rồi tới lượt đối thủ.

| Phase | Diễn biến | Bạn làm được |
|---|---|---|
| **Draw** | Engine tự chạy: rút 1 lá. Deck rỗng khi phải rút thì thua ngay (mọi lần rút, cả rút từ hiệu ứng). **Người đi trước không rút ở lượt 1.** | không có |
| **Main 1** | Chơi bài trước battle | Summon, đổi stance, dùng Lá Phép, "Vào battle" (`to_battle`), kết thúc lượt. **Lượt 1 của cả ván không có "Vào battle".** |
| **Battle** | Tấn công | Attack, "End battle" (sang Main 2), kết thúc lượt |
| **Main 2** | Chơi bài sau battle | Summon, đổi stance, dùng Lá Phép, kết thúc lượt |
| **End** | Engine tự chạy. Nếu tay > **5** lá, bạn phải bỏ bài (`discard`) từng lá cho tới khi còn 5; lá bỏ vào mộ | Bỏ bài khi tay > 5 (không có "End turn"). Xong thì lượt tự chuyển cho đối phương |

Giới hạn (tính chung Main 1 + Main 2):
- **Summon**: tối đa 1 lần/lượt, chọn một **ô trống** trên field (hoặc một ô vừa trống sau khi hiến tế), rồi chọn stance Attack hoặc Defense. Còn đúng 1 ô thì đi thẳng tới bước chọn stance. Field có **3** ô cố định (giao diện đánh số 1–3); hết ô trống thì không summon được, trừ lá có Hiến tế (hiến tế xong thì có ô trống).
- **Đổi stance**: mỗi quái 1 lần/lượt. Quái **vừa summon**, quái **đã đổi stance** và quái **đã tấn công** trong lượt thì không đổi được. Quái bị tấn công mà sống sót vẫn đổi stance bình thường ở lượt của người sở hữu nó.

Chi phí summon: một số lá có giá, ghi ở dòng chữ trong khung chi tiết của lá. Phải trả đủ giá thì mới summon được; vẫn chỉ summon 1 lần mỗi lượt.
- **Hiện diện ("XXX")**, **Hiện diện (tên có "XXX")** hoặc **Hiện diện (Phe X)**: chỉ summon được khi trên field của bạn (không phải field đối phương) có quái, ở stance nào cũng được, mang đúng tên XXX, có tên chứa XXX, hoặc thuộc Phe X (token không thuộc Phe nào). Quái đó không bị tiêu hao. Khi lá có cả Hiến tế, phải còn ít nhất một quái khớp điều kiện không bị hiến tế.
- **Hiến tế N**: chọn đúng N quái của bạn trên field, kể cả token. **Hiến tế (1 "XXX")** chỉ nhận quái đúng tên XXX; **Hiến tế (1 tên có "XXX")** chỉ nhận quái có tên chứa XXX; **Hiến tế (1 Phe X)** chỉ nhận quái thuộc Phe X (token không tính). Lá mới được vào cả ô vừa được giải phóng. Quái bị hiến tế vào mộ của người sở hữu nó và chỉ kích hoạt **Xuống mộ**, không kích hoạt **Bị phá**. Một lá Môi trường có thể làm một quái tính là 2 vật hiến tế: dưới **Dragon Sanctuary** của bạn, mỗi Dragon Egg của bạn tính là 2 (một Egg trả đủ Hiến tế 2; trả Hiến tế 1 thì phần thừa mất). Chỉ chọn được bộ vừa đủ: bỏ bất kỳ quái nào ra là thiếu.
- **Hiến tế (N; quái X tính 2)**: chính lá này cho quái khớp X của bạn (không tính token) tính là 2 vật hiến tế, chỉ khi trả giá của lá này. **Lac Long Quan**: Hiến tế (2; quái Phe Lạc Hồng tính 2), nên một quái Phe Lạc Hồng trả đủ một mình, hoặc hai quái bất kỳ. Nếu Môi trường cũng làm quái đó tính 2, lấy số lớn hơn (không nhân lên). Vẫn chỉ chọn được bộ vừa đủ: một quái Phe Lạc Hồng cùng một quái khác là thừa, không chọn được.
- **Hiến tế (1 "A" + 1 "B")**: phải hiến tế mỗi yêu cầu một quái khác nhau khớp đúng yêu cầu đó (Knight Commander: 1 Elite Swordsman và 1 Dark Knight). Ở loại giá này, quái tính 2 vật hiến tế vẫn chỉ trả được một yêu cầu.
- **Chỉ Triệu hồi thường**: lá này không bao giờ được Triệu hồi ĐB (hiệu ứng nào gọi nó lên cũng không được); chỉ lên field bằng lượt summon từ tay, trả đủ giá. Ngoại lệ: lá ghi thêm "hoặc Triệu hồi ĐB bằng lá Lời thề" (Knight Commander) còn được Triệu hồi ĐB bằng hiệu ứng của một lá nhóm Lời thề (Oath of Two Blades), và chỉ bằng lá đó.
- **Trả máu N**: HP phải lớn hơn N, nên trả máu không bao giờ kết thúc ván. Máu trả không phải sát thương.
- Không có quái khớp điều kiện để Hiện diện, không đủ quái để hiến tế, hoặc HP không lớn hơn số máu phải trả, thì lá đó không summon được.

Battle:
- Attacker phải ở field, stance Attack, chưa tấn công trong lượt. Mỗi quái tấn công tối đa 1 lần.
- Quái **vừa summon** ở thế Tấn công được tấn công ngay trong lượt đó (lượt 1 của cả ván không có Battle).
- Field đối phương có quái thì phải chọn 1 quái làm mục tiêu (trừ quái Bay). Field không còn quái nào thì đánh thẳng, trừ HP bằng ATK.
- Khi field đối phương còn quái có Khiêu khích, bạn chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công (có nhiều con thì chọn con nào cũng được); thế Tấn công hay Phòng thủ đều tính. Đánh thẳng vào HP không đổi.
- Quái có **Bay** có thêm một lựa chọn: khi field đối phương còn quái nhưng không có quái Khiêu khích, nó được đánh thẳng vào HP (trừ HP bằng ATK), bỏ qua các quái đó. Còn quái Khiêu khích thì quái Bay cũng chỉ được chọn quái Khiêu khích.
- Quái **bị trói** (nhãn Bị trói trên ô) không tấn công được đến hết lượt tới của chủ nó: không đánh quái, không đánh thẳng, kể cả đòn đánh thêm hay đòn thẳng nhờ Bay. Nó vẫn đổi thế và kích hoạt hiệu ứng được. Rời sân thì hết trói; được Bất tử cứu thì vẫn bị trói. Khi lá Phép Liên tục của đối phương khoá tấn công (Forest Labyrinth), mọi quái của bạn đều bị trói cho đến khi lá đó rời sân.
- Quái có **Bất tử (N)** còn lượt (có khiên trên ô) thì khi bị phá trong battle, dù tấn công hay bị tấn công, nó ở lại trên field; sát thương vào HP vẫn tính (trừ khi quái bị đánh đang Phòng thủ: thắng quái Phòng thủ không gây sát thương HP), và quái đánh nó không được Tiêu diệt. Mỗi lượt cứu được N lần; hết lượt thì khiên biến mất và battle tiếp theo phá được nó. Lượt cứu hồi lại ở đầu mỗi lượt (của cả hai bên). Bất tử không cản Tự huỷ, Hiến tế hay hiệu ứng phá.
- Quái có **Thu hồi** sau khi đánh xong (đánh thẳng, hoặc battle đã tính sát thương) mà vẫn còn trên field thì trở về một vị trí ngẫu nhiên trên tay người sở hữu: không tính là bị phá, mất ATK cộng thêm và counter, lá về tay tính vào giới hạn 5 lá. Hoà cả hai cùng bị phá, hoặc thua bị phá, thì không về. Mục tiêu tự huỷ vì bị nhắm đến thì không có battle, nên cũng không về. **Thu hồi** nói chung: quái rời field về tay người sở hữu (vị trí ngẫu nhiên) hoặc, khi lá ghi "về deck", vào deck của người sở hữu (deck được xáo); token bị Thu hồi thì biến mất. Không phải bị phá: Bất tử, Arcane Ward hay Màn Chắn Thiêng không cản, và không chạy Bị phá, Xuống mộ.
- Mực nước: một con số 0-5 chung cho cả hai người chơi, hiện công khai trên bàn (nhãn Mực nước N/5) và bắt đầu từ 0; hiệu ứng nâng hoặc hạ nó. Mỗi lần Mực nước thật sự dâng (đã ở mức 5 thì không đổi, không có sự kiện), ngay sau đó mọi quái trên field của cả hai bên có DEF thấp hơn Mực nước mới bị Thu hồi về tay chủ nó. DEF ở đây là DEF mà battle dùng (DEF trên lá cộng phần thưởng, hiệu ứng có hạn và DEF Trên sân như của Sơn Tinh), thế Tấn công hay Phòng thủ đều tính. Bên đang đến lượt xét trước, theo thứ tự ô; token bị Thu hồi thì biến mất. Lá ghi không bị Mực nước Thu hồi (Thủy Tinh) thì ở lại. Dâng 2 mức chỉ xét một lần, ở mức cuối. Hạ Mực nước không đưa quái đi đâu cả. Nước rút: cuối lượt nào không có hiệu ứng nâng Mực nước (kể cả nâng khi đã ở mức 5), Mực nước tự hạ 1; nước rút cũng không đưa quái đi đâu. Vì vậy một Thủy Tinh chỉ giữ được mức nước, muốn lên 4-5 phải nâng thêm.
- Khắc nhập (Cây Tre Trăm Đốt): gộp 2 quái của bạn thành 1 trong ô của quái thứ nhất; ô của quái thứ hai trống đi. Quái thứ nhất giữ lá, hiệu ứng, từ khoá, thế bài, counter, phần thưởng, Bất tử, trang bị và trạng thái đã đánh của nó; lá thứ hai nằm dưới làm nguyên liệu: nó cộng ATK và DEF in trên lá vào quái (tối đa 99), còn hiệu ứng và từ khoá của nó tắt khi là nguyên liệu (Khiêu khích, Bay, miễn phá... chỉ lấy từ lá trên). Ô gộp hiện nhãn Khắc nhập, một cạnh lá nguyên liệu thò ra sau lá trên, và panel chi tiết ghi Nguyên liệu kèm ATK/DEF in trên lá. Lá nguyên liệu rời ô mà không bị phá: trang bị của nó xuống mộ, counter, phần thưởng và hiệu ứng có hạn của nó mất, không có Bị phá hay Xuống mộ. Quái đã gộp không thể làm lá trên hay nguyên liệu của một lần khắc nhập khác (một ô tối đa 2 lá). Quái gộp tính là 1 quái: 1 lần Hiến tế, 1 đòn tấn công. Khi nó rời sân thì cả hai lá đi cùng nhau: bị phá thì cả hai xuống mộ, lá trên chạy Bị phá, mỗi lá chạy Xuống mộ của riêng mình (lá trên trước); Hiến tế thì cả hai xuống mộ, mỗi lá chạy Xuống mộ; Thu hồi về tay hay về deck thì cả hai cùng về (về deck thì xào cùng lúc). Nguyên liệu là token thì biến mất, là lá được tạo ra thì biến mất như mọi lá được tạo ra.
- Quái của đối thủ điều khiển (Trọng Thủy): có lá chỉ Triệu hồi thường lên sân đối thủ (vào một ô trống của họ, dùng lượt summon của bạn; sân họ đầy thì không summon được). Lá nằm trên sân họ và họ điều khiển: họ tấn công, đổi thế, Hiến tế bằng nó như quái của họ, và aura hay trang bị của sân họ áp dụng cho nó. Lá vẫn thuộc về chủ sở hữu, nên khi nó rời sân bằng bất cứ cách nào (bị phá trong trận hay bởi hiệu ứng, Hiến tế, Thu hồi, về tay hay về deck, làm nguyên liệu Khắc nhập) nó về mộ, tay hay deck của chủ (về deck thì xào) và chủ rút 1 lá; deck trống thì không rút và không thua; Bất tử cứu lại thì không tính là rời sân. Bộ sưu tập và deck không bao giờ thay đổi. Đầu lượt của chủ, lá lấy ngẫu nhiên 1 lá trên tay người điều khiển về tay chủ; lá bị lấy được cả hai bên nhìn thấy. Quái này có nhãn Của đối thủ (hoặc Của bạn) trên ô và không thể Khắc nhập.
- Triệu hồi lên sân đối thủ bằng quái của họ (Thuồng Luồng, Khổng Lồ Dung Nham): có lá Triệu hồi ĐB được từ tay lên sân đối thủ, trong Main của bạn, bằng cách hiến tế đúng số quái của đối thủ ghi trên lá (quái nào cũng được, kể cả Bất tử hay token; mỗi quái tính 1). Bạn chọn quái bị hiến tế, ô (một ô trống của họ sau khi hiến tế) và thế. Không dùng lượt summon của bạn (vẫn Triệu hồi thường được) và không mở Bẫy phản hồi Triệu hồi. Quái bị hiến tế về mộ của chủ (không tính là bị phá, Xuống mộ vẫn kích hoạt; token biến mất). Lá này thành quái của đối thủ điều khiển như mục trên. Lá ghi "Chỉ Triệu hồi ĐB" thì không bao giờ Triệu hồi thường được.
- Cự Thú (Thuồng Luồng): mỗi sân chỉ có 1 quái Cự Thú; sân đã có quái Cự Thú (kể cả quái của đối thủ đứng trên sân đó) thì không đưa thêm Cự Thú lên được. Khi Triệu hồi lên sân đối thủ, nếu bạn hiến tế đúng con Cự Thú của họ thì lá của bạn vào được. Khi sân đối thủ có quái Cự Thú, Thuồng Luồng trên tay bạn được Triệu hồi ĐB lên sân bạn, không tốn gì, không dùng lượt summon và không mở Bẫy phản hồi Triệu hồi. Đầu lượt của người điều khiển (Khổng Lồ Dung Nham): hiệu ứng chạy ở đầu lượt của người đang có quái trên sân mình, không phải chủ sở hữu lá.
- `end_battle` kết thúc Battle và sang Main 2 (vẫn summon/đổi stance được).

### Bảng battle

`diff = ATK attacker − (DEF defender nếu defender đang Defense, ngược lại ATK defender)`

| tình huống | kết quả |
|---|---|
| cả 2 Attack và ATK bằng nhau | cả 2 bị phá, không ai mất HP |
| `diff > 0`, defender đang Attack | chủ của defender mất `diff` HP; defender bị phá |
| `diff > 0`, defender đang Defense | defender bị phá, chủ của nó **không mất HP** (thắng quái Phòng thủ chỉ phá quái) |
| `diff < 0`, defender đang Attack | attacker mất `-diff` HP và bị phá |
| `diff < 0`, defender đang Defense | attacker mất `-diff` HP (DEF − ATK) nhưng sống |
| `diff = 0` (còn lại, tức defender đang Defense) | không có gì xảy ra |

Một số hiệu ứng cộng thêm ATK cho quái. ATK dùng trong trận đánh là ATK trên lá cộng phần thưởng, tối đa 99. Phần thưởng gắn với quái đó và mất khi quái rời field.

DEF cũng có thể thay đổi: DEF dùng khi quái đang Phòng thủ là DEF trên lá cộng phần thưởng, tối đa 99. Phần thưởng ATK hoặc DEF có thể kéo dài "lượt này" hoặc "đến hết lượt đối thủ"; hạn ghi trong chi tiết lá và phần thưởng tự mất khi hết hạn. Mọi phần thưởng, có hạn hay không, đều mất khi quái rời field. Một hiệu ứng cũng có thể chuyển quái của bạn sang thế Phòng thủ; việc đó không tính là lần đổi thế của lượt.

Quái bị phá vào mộ của người sở hữu (trừ token như Baby Slime và Rubble: chúng biến mất); ô của nó thành trống, các quái khác giữ nguyên ô (không dồn). Tay tối đa 5 lá khi kết thúc lượt (phase End, bỏ bài).

### Phe

Mỗi lá thuộc tối đa một **Phe**: **Rồng**, **Goblin**, **Rừng** hoặc **Hiệp sĩ**. Một lá có thể không thuộc Phe nào, khi đó nó không có dòng Phe. Token (như Baby Slime) không thuộc Phe nào.
- "**Phe X**" trong giá hoặc hiệu ứng nghĩa là một lá thuộc Phe X, ví dụ **Hiến tế (1 Phe Goblin)** của Goblin Queen hay "+1 ATK cho mỗi quái Phe Goblin khác" của Goblin King. Điều kiện của Hiện diện, Hiến tế và hiệu ứng có thể là một tên, một phần của tên, hoặc một Phe.
- Phe hiện ở dòng `Phe:` trong khung chi tiết của mọi lá (Tra cứu bài, Bộ deck, cửa hàng, trận đấu), và là bộ lọc `Phe` ở Tra cứu bài và Bộ deck. Phe không in ở mặt lá.

### Hiệu ứng

Một số lá có hiệu ứng, ghi ở dòng chữ trong khung chi tiết của lá (di con trỏ tới lá để xem). Một lá có thể có nhiều hiệu ứng; mỗi hiệu ứng mở đầu bằng **từ khoá** của nó, cho biết khi nào nó kích hoạt; rê chuột lên từ khoá để đọc giải thích. Hiện có mười hai từ khoá:

- **Bị phá**: kích hoạt khi quái này bị phá trên field.
- **Xuống mộ**: kích hoạt khi lá này vào mộ: bị phá, bị bỏ từ tay ở phase End, hoặc bị bỏ bởi một hiệu ứng (như Lucky Rummage).
- **Hiện diện**: chỉ summon được lá này khi trên field của bạn có quái khớp điều kiện đã ghi: một tên, một phần của tên, hoặc một Phe (quái hoặc token; token không thuộc Phe nào). Quái đó không bị tiêu hao.
- **Hiến tế**: muốn summon lá này, phải hiến tế số quái của bạn trên field.
- **Trả máu**: muốn summon lá này, phải trả số HP ghi trên lá.
- **Tự huỷ**: lá này tự bị phá khi một trong các điều kiện của nó xảy ra (xem dưới).
- **Khiêu khích**: khi quái này còn trên field, đối phương chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công.
- **Bay**: khi đối phương có quái trên field nhưng không có quái Khiêu khích, quái này được tấn công thẳng vào HP đối phương, bỏ qua các quái đó.
- **Bất tử (N)**: mỗi lượt, N lần đầu quái này bị phá trong battle thì nó ở lại trên field (khiên trên ô cho biết còn lượt). Sát thương vẫn tính.
- **Thu hồi**: quái rời field về một vị trí ngẫu nhiên trên tay người sở hữu, hoặc về deck (được xáo) khi lá ghi "về deck". Quái có Thu hồi (Shadow Assassin, chip "Sau khi tấn công: Thu hồi") tự trở về tay sau khi đánh xong mà vẫn còn trên field. Không tính là bị phá.
- **Tiêu diệt**: kích hoạt khi quái này tấn công và phá được một quái của đối phương.
- **Đầu lượt**: kích hoạt tự động ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi quái còn trên field (hoặc lá Môi trường còn trong ô Môi trường).
- **Đầu lượt của đối thủ**: của lá Môi trường; kích hoạt tự động ở đầu lượt của đối thủ, sau khi đối thủ rút bài và trước Main 1 của họ.
- **Cuối lượt**: kích hoạt tự động ở đầu phase End của lượt người sở hữu, khi quái còn trên field.
- **Mỗi lượt**: hiệu ứng chủ động của quái đang trên field, kích hoạt một lần mỗi lượt.
- **Dưới mộ**: hiệu ứng chủ động của lá đang nằm trong mộ, kích hoạt một lần mỗi lượt.
- **Trên sân**: hiệu ứng liên tục, chỉ có tác dụng khi quái này ở trên field của bạn.
- **Khi hồi máu**: kích hoạt tự động mỗi khi bạn hồi được ít nhất 1 HP, khi quái này đang trên field của bạn (hồi khi HP đã đầy thì không kích hoạt).
- **Khi gắn**: hiệu ứng của lá Trang bị, kích hoạt một lần khi lá vừa gắn xong lên quái, sau khi lá được kích hoạt thành công (bị vô hiệu thì không). Lá đã nằm trên quái khi hiệu ứng chạy.
- **Khi quái được gắn bị phá**: hiệu ứng của lá Trang bị, kích hoạt khi quái được gắn lá này bị phá (thua trong battle mà không được Bất tử cứu, Tự huỷ, hoặc bị hiệu ứng phá), trước khi lá Trang bị vào mộ và trước Bị phá của chính quái đó. Hiến tế, Thu hồi hay bị trả về tay không kích hoạt; lá Trang bị tự bị phá (Gust) trong khi quái còn sống cũng không.

**Quy ước đếm lá.** Hiệu ứng đếm lá thì tính cả chính lá có hiệu ứng, trừ khi ghi "khác" (hoặc "ngoại trừ bản thân").

| tình huống | Bị phá | Xuống mộ | Tiêu diệt |
|---|---|---|---|
| quái thua trận đánh (bị phá) | kích hoạt | kích hoạt | - |
| lá bị bỏ từ tay ở phase End | - | kích hoạt | - |
| quái bị hiến tế | - | kích hoạt | - |
| quái tự huỷ | kích hoạt | kích hoạt | - |
| quái tấn công phá được quái của đối phương | kích hoạt | kích hoạt | kích hoạt |

**Tiêu diệt** chỉ kích hoạt khi quái đó đang tấn công, phá được quái của đối phương và còn sống sau trận đánh; đánh thẳng, hòa (cả hai bị phá) hay đang phòng thủ thì không. Token bị phá vẫn tính. Thứ tự: trận đánh (sát thương vào HP được tính trước), rồi **Bị phá** và **Xuống mộ** của quái bị phá, rồi **Tiêu diệt** của quái tấn công, cuối cùng **Tự huỷ** sau khi đánh. Nếu sát thương đã kết thúc ván thì các hiệu ứng đó không chạy; hồi máu từ chúng không bao giờ cứu bạn khỏi một đòn chí mạng.

**Điều kiện Tự huỷ.** Lá có Tự huỷ ghi một hoặc nhiều điều kiện; chỉ cần một điều kiện xảy ra là quái bị phá (Bị phá rồi Xuống mộ, không mất HP). Mỗi lần kiểm tra chụp lại field một lần, rồi xét lần lượt từng ô, người đang có lượt trước. Chỉ kiểm tra khi ván chưa kết thúc.
- **sau khi đánh**: ngay sau khi quái này tấn công xong, kể cả khi mục tiêu của nó cũng tự huỷ vì bị nhắm đến.
- **cuối lượt của mình**: khi phase End của người sở hữu bắt đầu, trước khi bỏ bài.
- **cuối lượt đối phương**: khi phase End của đối phương bắt đầu, trước khi họ bỏ bài.
- **khi hết bài trên tay**: ngay khi người sở hữu hết bài trên tay, kể cả khi vừa summon lá cuối cùng. Chỉ kiểm tra một lần sau mỗi hành động.
- **khi bị nhắm đến**: khi bị chọn làm mục tiêu tấn công: quái bị phá trước khi trận đánh diễn ra, kẻ tấn công vẫn tính là đã tấn công và không ai mất HP.
Phase End chờ các lựa chọn hiệu ứng được trả lời.

Ví dụ Goblin Scout: **Xuống mộ**, rút 1 lá (nó rút cả khi bị phá lẫn khi bị bỏ ở phase End). Rút bài từ hiệu ứng không bị giới hạn bởi tay 5 lá; phần dư vẫn phải bỏ ở phase End. Deck hết bài mà hiệu ứng bắt rút thì người rút **thua ngay** (deck-out), như ở phase Draw; rút 2 mà deck còn 1 thì rút lá đó rồi thua. Hiệu ứng kích hoạt ở phase End: lượt chỉ chuyển sau khi mọi lựa chọn đang mở đã được trả lời.

Có hiệu ứng hỏi người sở hữu lá **chọn**. Ví dụ Slime: **Bị phá**, có thể **Triệu hồi ĐB** 1 Baby Slime (ATK 1 / DEF 1). Khi Slime bị phá, người sở hữu nó chọn `Triệu hồi Baby Slime` hoặc `Bỏ qua`, rồi chọn ô và thế cho Baby Slime; không còn ô trống thì không có gì để chọn. Lựa chọn diễn ra cả trong lượt của đối thủ: trong lúc chờ, không ai làm được gì khác, kể cả người đang có lượt. Bạn chọn trong một hộp thoại (mũi tên đổi lựa chọn, `Enter` chọn; `Esc` không đóng hộp thoại, muốn từ chối thì chọn `Bỏ qua`). Bạn có 45 giây cho mỗi lựa chọn (hộp thoại đếm ngược): hết giờ thì tự chọn `Bỏ qua`, lựa chọn không có `Bỏ qua` thì tự chọn lựa chọn đầu tiên; Claude không bị hẹn giờ kiểu này. Khi Claude chọn, bàn hiện `Claude đang quyết định hiệu ứng Slime…`. Lựa chọn thường công khai: cả hai bên đều thấy ai đang chọn và đã chọn gì. Một bước riêng tư thì đối thủ chỉ thấy bạn đang quyết định, không thấy các lựa chọn, rồi thấy nhãn đã chọn. Baby Slime không có hiệu ứng, và khi bị phá thì biến mất (không vào mộ). Baby Slime là token: viền nét đứt và dấu T tròn thay cho viên độ hiếm, không có mã sưu tập.

Dragon Egg: **Bị phá**, **Triệu hồi ĐB** Dragon Whelp từ tay hoặc deck. Khi Egg bị phá trên field (bị bỏ hay bị hiến tế thì không), người sở hữu chọn nguồn (`Từ tay` hoặc `Từ deck`, chỉ hiện nguồn đang có Dragon Whelp), ô và thế, hoặc `Bỏ qua`. Bước chọn nguồn là riêng tư: đối thủ chỉ thấy bạn đang quyết định, không thấy các lựa chọn, và chỉ biết nhãn đã chọn sau khi bạn chọn xong. Bước chọn nguồn luôn mở khi còn ô trống, kể cả khi không có Dragon Whelp, nên việc có hay không có lựa chọn không lộ gì. Lấy từ deck thì deck được xáo lại.

Goblin Queen: **Mỗi lượt**, **Triệu hồi ĐB** 1 quái Phe Goblin (trừ King, Queen) từ tay; chủ động kích hoạt một lần mỗi lượt. Cần **Hiến tế (1 Phe Goblin)**: hiến tế một quái thuộc Phe Goblin. Người sở hữu chọn từng bước: bước 1 là lá Goblin trên tay hoặc `Bỏ qua` (bước riêng tư, đối thủ không thấy các lá), bước 2 là ô, bước 3 là thế.

**Triệu hồi ĐB** (Triệu hồi đặc biệt) là thuật ngữ trong chữ hiệu ứng, không phải từ khoá kích hoạt: hiệu ứng đưa quái lên field, chỉ khi còn ô trống. Quái đó không dùng lượt summon, không trả giá (Hiến tế, Trả máu, Hiện diện), tấn công được ngay trong lượt xuất hiện nhưng không đổi thế được trong lượt đó. Không ghi thế thì người sở hữu chọn Tấn công hoặc Phòng thủ. Hiệu ứng nào đưa quái lên cũng hỏi theo cùng một thứ tự: chọn ô trước (còn đúng 1 ô thì bỏ qua bước này), rồi chọn thế (lá ghi sẵn thế thì bỏ qua). Hai bước này công khai và không có `Bỏ qua`: muốn từ chối thì chọn `Bỏ qua` ở bước trước đó của hiệu ứng. Trên lá, chữ này có màu riêng; rê chuột lên để đọc giải thích. **Triệu hồi thường** là đối lập của nó: đưa quái từ tay lên field bằng lượt summon của lượt và trả giá của nó (Hiến tế, Trả máu, Hiện diện); Triệu hồi ĐB, token xuất hiện hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.

**Trên sân.** Hiệu ứng liên tục, không cần kích hoạt và không có sự kiện: nó luôn đúng theo field lúc này. Ví dụ Goblin King: +1 ATK cho mỗi quái Phe Goblin khác trên sân của bạn (token không tính). Một Goblin vào hay rời field thì ATK của King đổi ngay, kể cả giữa lượt. ATK thực tế = ATK của lá + phần cộng từ Tiêu diệt + phần cộng Trên sân, tối đa 99; ô "+N" trên bàn là tổng hai phần cộng.

**Counter và Cuối lượt.**
- Counter là dấu đếm gắn trên một quái: Trưởng thành, Thiện hoặc Ác. Mỗi loại tối đa 2; thêm nữa thì không tăng. Hiện thành các viên nhỏ trên lá ở bàn, không che ATK và DEF, và trong chi tiết lá.
- Counter mất khi quái rời field.
- Cuối lượt: kích hoạt tự động ở đầu phase End của lượt người sở hữu, khi quái còn trên field.
- Dragon Whelp (Hiến tế 1): Tiêu diệt thì +1 counter Trưởng thành. Có 2 counter Trưởng thành thì chủ động (Mỗi lượt) hiến tế nó để Triệu hồi ĐB Legendary Dragon từ tay hoặc deck.
- Squire: Cuối lượt, nếu lượt này không tấn công thì +1 counter Thiện; Tiêu diệt thì +1 counter Ác. Có 2 counter Thiện hoặc Ác thì chủ động (Mỗi lượt) hiến tế nó để Triệu hồi ĐB Elite Swordsman (Thiện) hoặc Dark Knight (Ác) từ tay hoặc deck.

**Elite Swordsman, Dark Knight và đánh thêm.**
- Elite Swordsman (Hiến tế 1): Trên sân, mọi quái khác của bạn, token cũng vậy, được +1 ATK; Bị phá thì Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck. Lấy từ mộ thì lá bay ra từ mộ của bạn và nhật ký ghi từ mộ.
- Dark Knight (Hiến tế 1): Khi tấn công, quái bị tấn công mất 1 ATK và 1 DEF trong trận đó. Mỗi lượt, trả 3 HP để được tấn công thêm 1 lần; chỉ khi HP của bạn lớn hơn 3. Kích hoạt Dark Knight ở Main 2, hoặc khi sau đó nó không thể tấn công (đang Phòng thủ và bạn không đổi thế, hoặc đã bị chặn), là phí mất 3 HP.
- Elf Archer: Khi tấn công, quái bị tấn công mất 3 DEF trong trận đó; có ích nhất khi đánh quái đang Phòng thủ.
- Dark Elf: Dưới mộ, trả 3 HP (chỉ khi HP của bạn lớn hơn 3) để Triệu hồi ĐB chính lá này từ mộ ở thế Phòng thủ. Còn đúng 1 ô trống thì lên ngay, nhiều ô thì bạn chọn ô. Kích hoạt khi hết ô trống hoặc HP không đủ thì không trả gì nhưng vẫn tính là đã dùng lượt này.
- ATK và DEF của quái bị tấn công không bao giờ xuống dưới 0 vì phần trừ này.
- Forest Guardian: Mỗi lượt, hiến tế chính nó để hồi 4 HP; chỉ kích hoạt được khi HP của bạn chưa đầy, và bạn có thể bỏ qua. Hồi không vượt HP tối đa (chỉ nhận phần còn thiếu).
- Treant: Mỗi lượt, hiến tế 1 quái khác của bạn rồi hồi HP bằng DEF in trên lá đó; chỉ kích hoạt được khi bạn có quái khác và HP chưa đầy. Chọn quái cần hiến tế hoặc bỏ qua. Hiến tế được cả token và quái Bất tử (Bất tử không cản hiến tế); token biến mất, quái thường vào mộ và Xuống mộ của nó chạy trước khi hồi.
- Battle Mage: Mỗi lượt, gây 2 sát thương cho đối thủ, luôn trừ thẳng vào HP và có thể kết thúc trận; sau đó nó không thể tấn công nữa trong lượt đó (kể cả đòn đánh thêm). Chỉ dùng được khi nó chưa tấn công lượt đó, ở thế Tấn công hay Phòng thủ, kể cả lượt đầu.
- Wolf Pup: Bị phá, bạn có thể Triệu hồi ĐB 1 Wolf Pup khác từ deck (chọn ô và thế, hoặc `Bỏ qua`). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi deck không còn Wolf Pup, nên đối thủ không biết deck của bạn có hay không. Lấy từ deck thì deck được xáo lại. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt.
- Stone Golem: Bị phá, Triệu hồi ĐB 2 token "Rubble" (ATK 0 / DEF 2) ở thế Phòng thủ; bạn chọn ô cho từng token (ô của Golem tính là trống, còn 1 ô thì lên ngay). Bắt buộc, không có Bỏ qua; còn 1 ô thì chỉ ra 1 token, hết ô thì không có gì. Rubble biến mất khi bị phá, như Baby Slime.
- Dragon Matriarch (Rồng Mẹ, Hiến tế 1): Mỗi lượt, Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ (chọn nguồn và ô, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi không có Egg, nên đối thủ không biết tay và deck của bạn. Chỉ kích hoạt được khi còn ô trống. Lấy từ deck thì deck được xáo lại.
- Fire Dragonkin (Hoả Long Nhân): Tiêu diệt, gây 2 sát thương cho đối thủ, trừ thẳng vào HP. Không chạy khi đòn đánh đã kết thúc trận.
- Goblin Elder (Goblin Già Làng): Mỗi lượt, hiến tế 1 quái Phe Goblin khác của bạn rồi rút 1 lá; chỉ kích hoạt được khi bạn có quái Phe Goblin khác (token không tính). Chọn quái hoặc bỏ qua. Xuống mộ của quái bị hiến tế chạy trước khi rút.
- Forest Cleric (Tu Sĩ Rừng): Mỗi lượt, hồi 2 HP, không có lựa chọn; chỉ kích hoạt được khi HP của bạn chưa đầy.
- Thornbush (Bụi Gai): Bị phá, đối thủ mất 2 HP. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt, và đòn đánh kết thúc trận thì cũng không.
- Sylvan Sovereign (Thần Rừng, Hiến tế 2): Khi hồi máu, đối thủ mất số HP bằng số HP bạn vừa hồi, trừ thẳng. Chỉ tính khi HP của bạn thật sự tăng (hồi khi đã đầy thì không). Hai Sovereign trên sân thì cộng lại; hiệu ứng có thể kết thúc trận.
- Goblin Village (Làng Goblin, Môi trường Phe Goblin): Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ. Nhánh Triệu hồi như Goblin Queen (bước chọn riêng tư, luôn mở khi còn ô trống). Nhánh phá chọn quái cần hiến tế rồi lá cần phá; quái chỉ bị hiến tế khi bạn chọn xong lá bị phá, bỏ qua trước đó thì không mất gì.
- Forest Rain (Mưa Rừng): lá Phép Dùng ngay, hồi 4 HP; chỉ dùng được khi HP của bạn chưa đầy.
- Binding Roots (Rễ Quấn): lá Phép Dùng ngay Phe Rừng, chọn 1 quái của đối thủ (token và quái Phòng thủ cũng được): nó bị trói, không tấn công được trong lượt tới của đối thủ. Chỉ dùng được khi đối thủ có quái chưa bị trói. Quyết định công khai, không có bỏ qua.
- Forest Labyrinth (Mê Cung Rừng Rậm): lá Phép Liên tục Phe Rừng, tồn tại 3 lượt của bạn; khi lá còn trên sân, quái của đối thủ không tấn công được; mỗi End phase của bạn mất 3 HP (không đủ thì lá bị phá). Mỗi deck tối đa 1 bản.
- Barren Waste (Đồng Hoang): lá Phép Môi trường, không có aura; bên có nhiều quái hơn không tấn công được (kể cả chủ lá). Cuối mỗi lượt, nếu hai bên có số quái bằng nhau (cả hai trống cũng tính) thì lá bị phá.
- Seed of Life (Hạt Giống Sự Sống): lá Phép Trang bị Phe Rừng, chỉ gắn được cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP (không vượt mức tối đa). Chạy sau sát thương của battle, nên không cứu được khi battle đã kết thúc trận.
- Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao (Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse, lá Phép Trang bị Phe Lạc Hồng, nhóm Lễ vật): quái được gắn +2 ATK và +2 DEF, chỉ gắn được cho quái Phe Lạc Hồng. Khi gắn, nếu quái là Sơn Tinh hoặc Thủy Tinh: bạn có thể Triệu hồi ĐB Mị Nương từ tay hoặc deck. Bước chọn là riêng tư: Từ tay / Từ deck (chỉ hiện khi nơi đó có Mị Nương) hoặc Bỏ qua, rồi chọn ô và thế. Bước luôn mở (khi còn ô trống và Mị Nương chưa trên sân của bạn), kể cả khi cả tay lẫn deck đều không có Mị Nương, nên đối thủ không biết gì về tay và deck của bạn. Mỗi lá còn một hiệu ứng riêng, dùng được trên mọi quái Phe Lạc Hồng: Voi Chín Ngà làm quái được gắn không bị Mực nước Thu hồi; Gà Chín Cựa làm nó không bị phá huỷ bởi hiệu ứng, và mỗi khi nó tiêu diệt quái đối thủ trong chiến đấu bạn rút 1 lá; Ngựa Chín Hồng Mao cho nó đánh thêm 1 lần trong lượt gắn.
- Ngựa Sắt (Iron Horse, lá Phép Trang bị, thuộc Phe Lạc Hồng nhưng gắn được cho quái của mọi phe): quái được gắn +2 ATK và có Bay cho tới khi lá rời sân.
- Vòng Kim Cô (Golden Headband, lá Phép Trang bị Phe Tây Du): gắn lên 1 quái của đối thủ (lá vẫn nằm ở ô Phép/Bẫy của bạn). Quái đó −2 ATK, nhưng ATK không bao giờ dưới 0 (trên sân hiện nhãn đỏ "−2"). Khi bạn có Đường Tăng trên sân, quái đó không tấn công được (nhãn "Bị trói"); Đường Tăng hay Vòng rời sân thì nó tấn công lại được ngay. Quái đó rời sân thì Vòng về mộ của bạn. Quái đeo Vòng tính là có trang bị (Tre Đằng Ngà chỉ cho +3).
- Mị Nương (Mi Nuong, 2/2, Phe Lạc Hồng): Trên sân, Sơn Tinh và Thủy Tinh của bạn +3 ATK và Bất tử (1), không áp dụng cho chính Mị Nương. Chỉ lên sân bằng hiệu ứng của lá Lễ vật: không Triệu hồi thường, không úp, và mọi cách Triệu hồi ĐB khác đều bị từ chối. Mỗi sân 1 lá: đã có Mị Nương trên sân thì không thêm được bản thứ hai.
- Knight's Page (Thị Đồng): Bị phá, Triệu hồi ĐB 1 Squire từ deck (chọn ô và thế, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi deck không còn Squire. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt.
- Cavalier (Kỵ Binh): Khi tấn công, quái bị tấn công mất 3 DEF trong trận đó, như Elf Archer.
- Dragon Scale Armor (Giáp Vảy Rồng, Trang bị Phe Rồng): quái được gắn có thêm 1 lần Bất tử. Chỉ gắn được cho quái Phe Rồng.
- Dragon Heart (Tim Rồng, lá Phép Dùng ngay): chọn 1 Dragon Whelp của bạn, +1 counter Trưởng thành. Chỉ dùng được khi có Dragon Whelp trên sân. Quyết định công khai, không có bỏ qua.
- Dragon Tomb (Long Mộ, lá Phép Dùng ngay): trả 3 HP, rồi Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn. Chỉ dùng được khi HP của bạn lớn hơn 3, mộ của bạn có quái Phe Rồng và còn ô trống. Hai bước công khai (chọn lá trong mộ, rồi ô và thế), không có bỏ qua.
- Blood Resurrection (Huyết Tế Hồi Sinh, lá Phép Dùng ngay): trả 5 HP, Triệu hồi ĐB 1 quái từ mộ của bạn; sau đó có thể trả thêm 5 HP để Triệu hồi ĐB thêm 1 quái (lá thứ hai tuỳ chọn). Chỉ dùng được trong Main 1, khi HP của bạn lớn hơn 5, còn ô trống và mộ có quái hồi sinh được (lá Chỉ Triệu hồi thường thì không). Lượt này bạn không được vào Battle phase. Các bước đều công khai.
- Oath of Two Blades (Lời Thề Song Kiếm, lá Phép Dùng ngay, Phe Hiệp sĩ): chỉ dùng khi HP của bạn lớn hơn 5, có 1 Elite Swordsman và 1 Dark Knight trên tay hoặc trên sân, 1 Knight Commander trên tay hoặc trong deck, và còn chỗ cho nó (một vật liệu trên sân giải phóng ô của nó). Trả 5 HP và mất Battle phase lượt này (kể cả khi lá bị vô hiệu), gửi hai vật liệu vào mộ rồi Triệu hồi ĐB Knight Commander. Các bước là bước riêng: khi trên sân có vật liệu, bạn chọn gửi bản trên sân hay bản trên tay; nơi lấy Knight Commander (tay hoặc deck) luôn được hỏi.
- Fortune Reading (Bói Vận Mệnh, lá Phép Dùng ngay): lật 3 lá trên cùng deck của bạn cho cả hai người chơi xem, chọn công khai 1 lá lấy lên tay (hoặc Bỏ qua), rồi deck được xáo lại. Chỉ dùng được khi deck còn ít nhất 3 lá.
- Declaration of War (Lời Tuyên Chiến, lá Phép Dùng ngay): chọn 1 quái Phe Hiệp sĩ của bạn, nó được tấn công thêm 1 lần trong lượt này. Chỉ dùng được khi có quái Phe Hiệp sĩ (token không tính) của bạn trên sân. Lựa chọn công khai, không có Bỏ qua. Dùng ở Main 1, trước battle.
- Goblin Axe (Rìu Goblin, Trang bị Phe Goblin): quái được gắn +2 ATK cho mỗi quái Phe Goblin khác của bạn trên sân (tối đa +4). Chỉ gắn được cho quái Phe Goblin.
- Thánh Gióng (Saint Giong): Đầu lượt của bạn, +2 ATK và +2 DEF cho chính nó; mỗi chỉ số cộng tối đa +8 tổng cộng.
- Tre Đằng Ngà (Golden Bamboo, lá Phép Dùng ngay): chọn 1 quái Phe Lạc Hồng của bạn, +3 ATK trong lượt này; +5 nếu quái đó không có trang bị. Quyết định công khai. Chỉ dùng được khi bạn có quái Phe Lạc Hồng.
- 50 Lên Non, 50 Xuống Biển (Fifty Up, Fifty Down, lá Phép Dùng ngay): lần lượt từng quái của bạn (token cũng vậy), chọn Lên non (chuyển sang Phòng thủ, +3 DEF đến hết lượt đối thủ) hoặc Xuống biển (+2 ATK trong lượt này). Quyết định công khai, không có bỏ qua.
- Núi Dâng (Rising Mountain, lá Bẫy): Khi quái của bạn bị tấn công: quái đó +3 DEF trong trận đó. Nếu là Sơn Tinh: huỷ đòn tấn công. Không dùng được khi đối phương đánh thẳng vào HP.
- Goblin Rally (Hiệu Triệu Khẩn Cấp, lá Phép Dùng ngay): chỉ dùng được khi bạn không có quái nào trên sân. Tối đa hai bước riêng tư, mỗi bước chọn 1 quái Phe Goblin trong deck (trừ King, Queen), Triệu hồi ĐB ở thế Phòng thủ vào ô bạn chọn. Mỗi bước có thể Bỏ qua; bỏ qua bước đầu thì hiệu ứng kết thúc.
- Knighting Ceremony (Lễ Phong Tước, lá Phép Dùng ngay): chọn Thiện hoặc Ác cho 1 Squire của bạn, +1 counter đó. Chỉ dùng được khi có Squire trên sân. Quyết định công khai, không có bỏ qua.
- Baby Goblin (Goblin Con): Khi được Triệu hồi thường, Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck (chọn nguồn, ô và thế, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi không còn Baby Goblin nào. Baby Goblin được đưa vào bằng Triệu hồi ĐB thì không kích hoạt tiếp.
- Goblin Drummer (Goblin Đánh Trống): Đầu lượt, gây 1 sát thương cho đối thủ, trừ thẳng vào HP và có thể kết thúc ván. Đầu lượt kích hoạt tự động ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi quái còn trên field.
- Flaming Mountains (Hoả Diệm Sơn, lá Phép Môi trường Phe Tây Du): +1 ATK cho quái Phe Tây Du. Đầu lượt của đối thủ: gây 1 sát thương cho đối thủ. Lá Môi trường có Đầu lượt kích hoạt ở đầu lượt của người sở hữu; có Đầu lượt của đối thủ thì kích hoạt ở đầu lượt của đối thủ, sau khi đối thủ rút bài, sau Đầu lượt của quái, khi lá còn trong ô Môi trường.
- Lang Lieu (Lang Liêu, quái Phe Lạc Hồng): Khi được Triệu hồi thường, thêm 1 lá Bánh Chưng (Square Rice Cake) vào tay, ở vị trí ngẫu nhiên; cả hai bên thấy lá được tạo. Lá tạo ra có nhãn "Tạo ra" và dùng như lá thường, nhưng không bao giờ vào mộ hay deck: dùng xong, bị bỏ hay bị phá thì biến mất.
- Mị Châu (My Chau, quái Phe Lạc Hồng): Trên sân, Nỏ Thần gây thêm 2 sát thương, nhưng đối thủ được xem các lá úp của bạn, kể cả lá úp sau đó; nàng rời sân thì các lá ẩn lại. Bị phá: để lại 1 token Ngọc Trai.
- Hoả Nhãn Kim Tinh (Fiery Golden Eyes, lá Bẫy Phe Tây Du): Khi đối thủ Triệu hồi thường, lật ngửa mọi lá úp của đối thủ: cả hai bên thấy chúng cho tới khi rời sân. Chỉ mở khi đối thủ có lá úp.
- Lá úp bị lộ: lá vẫn úp và vẫn kích hoạt được như thường, chỉ là cả hai bên đều thấy tên lá; ô có nhãn "Lộ", và log ghi lúc lá bị lộ.
- Âu Cơ (Au Co, quái Phe Lạc Hồng, Hiến tế 1): Khi được Triệu hồi thường, đặt 1 token Bọc Trăm Trứng (bạn chọn ô và thế). Xuống mộ: chọn 1 lá Phép hoặc Bẫy Phe Lạc Hồng trong deck lên tay (riêng tư, có Bỏ qua).
- Bọc Trăm Trứng (token 0/3): đầu mỗi lượt của chủ, +1 Trứng; đủ 2 Trứng thì Bọc rời sân và nở thành 2 token Con Lạc Việt 1/1 (chủ chọn ô và thế cho từng con; ô của Bọc tính là ô trống; hết ô thì ra ít hơn).
- Chú Cuội (Cuoi, quái Phe Lạc Hồng 4/2, Thu hồi): lần đầu mỗi lượt sắp bị một đòn tấn công trúng (sau cửa sổ bẫy), chủ được chọn chuyển đòn sang 1 quái khác của mình (bỏ qua Khiêu khích) hoặc Bỏ qua; chọn gì cũng tính là đã dùng lượt đó. Đòn đánh thẳng vào HP không kích hoạt.
- 81 Kiếp Nạn (Eighty-One Tribulations, lá Phép Liên tục Phe Tây Du, không hết hạn; từ khoá Đầu lượt và Khi quái của bạn bị phá): +1 Nạn mỗi Đầu lượt của bạn, và +1 Nạn mỗi khi 1 quái Phe Tây Du đứng trên sân của bạn bị phá (trong chiến đấu, bởi hiệu ứng hoặc Tự huỷ; Hiến tế, Thu hồi, Bất tử giữ lại hay khiên chặn phá thì không tính), tối đa 9. Đủ 3 Nạn và đủ 6 Nạn: bạn rút 1 lá. Đủ 9 Nạn: bạn rút 2 lá, rồi phép này vào mộ (không tính là bị phá).
- Điều kiện tấn công: quái có ghi "Chỉ tấn công khi có X trên sân của bạn" chỉ tấn công được khi trên sân của bạn có một quái khác khớp X (token cũng tính theo tên). Chưa có thì quái hiện "Đang ngủ": vẫn đổi thế và kích hoạt hiệu ứng được, chỉ không tấn công.
- Wandering Scholar (Học Giả Lang Thang, quái không phe): Mỗi lượt, hiến tế chính nó và rút 2 lá ngay, không hỏi thêm. Hiến tế không phải bị phá: Bị phá không chạy và Bất tử không cản.
- Cataclysm (Đại Thảm Hoạ, lá Phép Dùng ngay, tối đa 1 bản mỗi deck): phá huỷ toàn bộ quái của cả hai bên, quái của người dùng trước, mỗi bên theo thứ tự ô. Bị phá và Xuống mộ vẫn chạy, Bất tử không cứu. Chỉ dùng được khi trên sân có quái mà nó phá được.
- Arcane Ward (Khiên Phép, lá Phép Trang bị): quái được gắn không bị phá huỷ bởi hiệu ứng của bất kỳ ai (Cataclysm, Goblin Trap); trên sân nó có nhãn "Miễn phá". Battle, Tự huỷ và hiến tế vẫn làm nó rời sân.
- Grave Calling (Chiêu Hồn, lá Phép Dùng ngay): chọn 1 quái trong deck của bạn đưa xuống mộ (Xuống mộ của nó vẫn chạy), rồi xào deck. Chỉ dùng được khi deck còn quái; chỉ bạn thấy danh sách, có thể Bỏ qua.
- Wayfinding (Dò Đường, lá Phép Dùng ngay): chọn 1 lá Môi trường trong deck của bạn đưa lên tay, rồi xào deck; đối thủ thấy lá bạn lấy. Chỉ dùng được khi deck còn lá Môi trường; có thể Bỏ qua.
- Tìm bài từ quái (Kinh Dương Vương, Cao Lỗ, Kim Giác Ngân Giác, Vua Hùng Thứ 18, Thái Thượng Lão Quân): khi bị phá, khi được Triệu hồi thường hoặc Mỗi lượt, bạn có thể lấy 1 lá trong deck lên tay hoặc bỏ qua; bước chọn luôn hiện dù deck không có lá đó (riêng Vua Hùng Thứ 18 chỉ kích hoạt được khi HP trên 2 và deck có lá Lễ vật), và lá lấy được là công khai. Nhóm Lễ vật gồm Lễ Vật Vua Hùng và Bánh Chưng.
- Khi được Triệu hồi thường: chỉ chạy khi lá được Triệu hồi thường từ tay, sau khi trả chi phí và đặt xuống sân. Triệu hồi ĐB (từ tay, deck hay mộ), token và mọi cách đặt lá lên sân bằng hiệu ứng thì không kích hoạt.
- Khi tấn công: kích hoạt tự động khi quái tấn công một quái của đối phương, trước khi tính trận. Đánh thẳng thì không kích hoạt, và cũng không kích hoạt khi quái bị tấn công tự hủy lúc bị nhắm đến ("khi bị nhắm đến").
- Trên sân cộng dồn: nhiều quái cùng có hiệu ứng Trên sân thì các phần cộng ATK vào quái khác cộng lại, tối đa 99.
- Lượt đánh thêm hiện thành nhãn +N lượt đánh trên lá ở bàn (không che ATK và DEF) và trong chi tiết lá; hết lượt thì mất.

**Hiệu ứng chủ động.** Hiệu ứng chủ động không tự kích hoạt: người sở hữu chọn lúc kích hoạt. **Mỗi lượt** dành cho quái đang trên field (và lá Môi trường có hiệu ứng này), **Dưới mộ** dành cho lá đang nằm trong mộ.
- Chỉ kích hoạt được trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở.
- Mỗi lá chỉ kích hoạt một lần mỗi lượt.
- Lá Dưới mộ kích hoạt xong vẫn nằm trong mộ.
- Quái trên field hoặc lá Môi trường của bạn: chọn lá rồi chọn Kích hoạt trong menu. Lá Dưới mộ: nhấn phím `G` hoặc bấm vào mộ để mở danh sách, rồi chọn Kích hoạt. Mộ của đối phương chỉ để xem.

**Lá Phép.** Lá Phép không phải quái: không có ATK/DEF và không bao giờ vào ô quái. Khung lá màu xanh lam, khung ảnh có đỉnh vòm, và đầu dòng tên có huy hiệu tròn mang biểu tượng loại phép (tia sáng là Dùng ngay); chỗ ATK/DEF chỉ còn một dải màu mỏng. Lá Phép Dùng ngay chạy hiệu ứng **Kích hoạt** của nó ngay khi bạn dùng, rồi vào mộ.
- Chỉ dùng từ tay, trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở.
- Dùng Lá Phép không tốn lượt summon, và mỗi lượt dùng bao nhiêu lá cũng được.
- Lá Phép trên tay vẫn tính vào giới hạn 5 lá.
- Lá Dùng ngay: hiệu ứng chạy ngay lúc dùng, xong thì lá vào mộ.
- Cách ghi trên lá: "trên sân" là cả hai field (của bạn và của đối phương); "trên sân của bạn" là chỉ field của bạn.
- Chọn Lá Phép trên tay rồi chọn Dùng trong menu.
- Lucky Rummage (Dùng ngay): Kích hoạt, bỏ 1 lá trên tay rồi rút 2 lá. Chỉ dùng được khi trên tay còn ít nhất 1 lá khác. Bạn chọn lá bỏ, đối phương không thấy các lựa chọn; lá bỏ vào mộ (Xuống mộ của nó vẫn chạy), rồi bạn rút 2 lá.

**Lá Phép trên sân.** Lá Phép Trang bị (huy hiệu thanh kiếm), Lá Phép Môi trường (huy hiệu ngọn núi) và Lá Phép Liên tục (huy hiệu đồng hồ cát) ở lại trên sân sau khi dùng. Dòng chữ trên lá nói chúng làm gì. Lá Môi trường có thể có hiệu ứng Mỗi lượt (xem bên dưới); Lá Trang bị thì không.
- Vùng: mỗi bên có 3 ô Phép/Bẫy, nằm phía xa giữa bàn so với hàng quái (dưới hàng quái của bạn, trên hàng quái của đối phương), và 1 ô Môi trường ngay cạnh hàng quái, sát cột deck/mộ. Ô trống chỉ có viền mờ.
- Trang bị: chọn Dùng rồi chọn quái của bạn sẽ nhận lá (← → đổi quái, Enter trang bị, Esc quay lại menu; chỉ có một quái hợp lệ thì trang bị ngay). Cần một ô Phép/Bẫy trống; lá vào ô trống thấp nhất. Quái được trang bị cộng thêm ATK của lá (Iron Sword +2), nhiều lá trên một quái thì cộng dồn. Lá Trang bị có thể chỉ gắn được cho quái một Phe, và có thể cho quái được gắn Bất tử (cộng vào Bất tử của quái); bỏ lá thì mất phần Bất tử đó, số lần đã dùng trong lượt vẫn tính. Lá Trang bị cũng có thể cho quái được gắn Khiêu khích (Knight's Shield, chỉ gắn cho quái Phe Hiệp sĩ): quái đó bị coi là quái Khiêu khích cho tới khi lá rời sân. Lá Trang bị cũng có thể cộng DEF (Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao: +2 DEF; DEF của quái là tổng các lá, tối đa 99, tính cả trong battle và khi Mực nước dâng) hoặc cho Bay (Ngựa Sắt): quái có Bay nhờ lá thì đánh thẳng như quái Bay, và vẫn bị Khiêu khích chặn. Lá và quái mang cùng một huy hiệu (thanh kiếm và số ô Phép).
- Môi trường có hiệu ứng Mỗi lượt: lá ở ô Môi trường của bạn có thể có hiệu ứng Mỗi lượt. Chọn lá Môi trường rồi chọn Kích hoạt trong menu (hoặc bấm vào lá); một lần mỗi lượt, trong Main 1 hoặc Main 2 của lượt bạn, và lá mờ đi khi đã dùng. Lá Môi trường của đối phương chỉ để xem.
- Môi trường: dùng trong Main 1 hoặc Main 2 là vào ô Môi trường của bạn; lá môi trường cũ của bạn (nếu có) vào mộ trước. Hai bên có thể cùng có môi trường. Bonus áp cho mọi quái đúng Phe trên cả hai field, trừ khi lá ghi “của bạn” (Ancient Forest: quái Phe Rừng của bạn +1 ATK / +2 DEF, và mỗi khi bạn hồi HP thì hồi thêm 1); token không thuộc Phe nào. Dragon Sanctuary: quái Phe Rồng +1 ATK, và Dragon Egg của chủ lá tính là 2 vật hiến tế. Môi trường cũng có thể cho DEF (Hung Temple: quái Phe Lạc Hồng +1 DEF); DEF đó cũng tính khi Mực nước dâng. Có môi trường chỉ có hiệu ứng, không cộng chỉ số (Khu Rừng Tối: Mỗi lượt đặt 1 token Sói Con).
- Liên tục (huy hiệu đồng hồ cát): dùng trong Main 1 hoặc Main 2 khi còn ô Phép/Bẫy trống; lá vào ô trống thấp nhất, không gắn vào quái nào, và ở lại một số lượt của bạn (tính cả lượt dùng), hiện thành nhãn N lượt trên ô. Ở mỗi End phase của bạn, sau các hiệu ứng Cuối lượt và trước khi bỏ bài, lá trả phí duy trì bằng HP (nếu có) rồi bớt 1 lượt; hết lượt thì vào mộ. HP của bạn không lớn hơn phí thì lá bị phá thay vì trả, không mất HP. Phá được như mọi lá Phép/Bẫy (Gust, Làng Goblin).
- Liên tục có hiệu ứng: lá Liên tục có thể mang counter như Lẫy hoặc Kim Đan (hiện thành nhãn dưới ô, ai cũng thấy; mất khi lá rời sân), có thể hành động ở đầu hoặc cuối lượt của bạn, và vài lá kích hoạt được một lần mỗi lượt từ ô của nó: chọn lá rồi chọn Kích hoạt trong menu, trong Main 1 hoặc Main 2 của lượt bạn; lá mờ đi khi đã dùng.
- Quái bị vô hiệu (nhãn Bị vô hiệu trên ô): khi còn trên sân, quái mất mọi hiệu ứng và từ khoá in trên lá (Trên sân, Khi tấn công, Tiêu diệt, Đầu lượt, Cuối lượt, Mỗi lượt, Khiêu khích, Bay, Bất tử, Thu hồi, Tự huỷ...). Nó vẫn giữ ATK/DEF in trên lá, phần ATK/DEF đã được cộng trên sân và mọi thứ lá Trang bị cho nó. Rời sân thì Bị phá, Xuống mộ và Rời sân của nó vẫn chạy. Ấn Phong Ấn (Silencing Seal, lá Phép Liên tục): trả 4 HP khi dùng (cần trên 4 HP), tồn tại 3 lượt; khi lá còn trên sân, mọi quái trên sân cả hai bên bị vô hiệu. Chiếu Chỉ (Royal Edict, Dùng ngay, cần đối thủ có quái): đến hết lượt, mọi quái của đối thủ bị vô hiệu, kể cả quái lên sân sau đó; đổi lại, lượt này đối thủ không nhận sát thương chiến đấu (sát thương từ hiệu ứng vẫn tính).
- Giới hạn phe: Luật Độc Tôn (Law of One) và Cờ Đơn Phe (Single Banner) là lá Phép Liên tục không phe, tồn tại 5 lượt. Khi lá còn trên sân (ô của bên nào cũng vậy), mỗi bên chỉ được có 1 quái mỗi phe (Luật Độc Tôn; quái không phe và token tự do) hoặc chỉ quái của 1 phe (Cờ Đơn Phe; quái không phe và token tính là 1 phe riêng); lần triệu hồi phá giới hạn thì không làm được. Khi lá vào sân, bên vượt giới hạn (bên dùng lá trước) chọn từng quái đưa vào mộ (như Hiến tế: Xuống mộ vẫn chạy, không tính là bị phá) cho đến khi hết vượt. Quái đổi chủ thì không bị chặn.
- Rời sân: lá trang bị vào mộ khi bị phá, hoặc khi quái của nó rời field bằng bất kỳ cách nào (bị phá, hiến tế, Thu hồi...), ngay sau quái đó. Bất tử cứu quái thì lá trang bị vẫn ở lại. Lá vào mộ từ sân không kích hoạt gì.
- ATK và DEF hiển thị đã gồm bonus trang bị và môi trường, và battle dùng đúng con số đó.
- Hung Temple (Đền Hùng, lá Phép Môi trường Phe Lạc Hồng): +1 DEF cho quái Phe Lạc Hồng. Mỗi lượt: chọn 1 quái Phe Lạc Hồng trong mộ của bạn (lựa chọn công khai, không bỏ qua), xáo nó vào deck, rồi hồi 2 HP (đầy máu thì không hồi thêm). Chỉ kích hoạt được khi mộ của bạn có quái Phe Lạc Hồng.
- Gust (Dùng ngay): Kích hoạt, phá 1 lá Phép/Bẫy trên sân, của bên nào cũng được, kể cả lá Môi trường. Chỉ dùng được khi trên sân có ít nhất 1 lá như vậy. Lựa chọn công khai: hộp thoại hiệu ứng liệt kê các lá đó, không có Bỏ qua.

**Lá Bẫy.** Lá Bẫy không phải quái và không dùng ngay: bạn úp nó xuống một ô Phép/Bẫy, và nó chờ đối phương tấn công, Triệu hồi thường hoặc kích hoạt hiệu ứng, hoặc chờ một quái của bạn bị phá trong chiến đấu. Khung lá màu hồng-đỏ, khung ảnh vát góc, và đầu dòng tên có huy hiệu vuông.
- Úp bẫy: chọn Lá Bẫy trên tay rồi chọn Úp trong menu. Chỉ úp được trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở và còn một ô Phép/Bẫy trống; lá vào ô trống thấp nhất. Úp bẫy không tốn lượt summon.
- Lá úp: bạn thấy tên lá của mình (có đánh dấu úp). Đối phương chỉ thấy một lá úp trống, không tên, không nội dung.
- Không kích hoạt trong lượt úp: bẫy chỉ bật được từ lượt sau của đối phương.
- Kích hoạt: khi đối phương tuyên bố một đòn tấn công và một bẫy của bạn dùng được cho đòn đó, trận đánh tạm dừng và bạn được hỏi có kích hoạt không. Chọn một bẫy, hoặc Bỏ qua. Nếu bạn không chọn trong 45 giây thì tự Bỏ qua. Nếu không bẫy nào dùng được, đòn tấn công diễn ra bình thường và bạn không bị hỏi.
- Bẫy đáp lại bẫy bằng chuỗi, xem bên dưới.
- Bẫy đã kích hoạt được lật ra, chạy hiệu ứng rồi vào mộ; sau đó đòn tấn công tiếp tục với hiệu ứng của nó, trừ khi bẫy huỷ đòn đó. Đòn bị huỷ không giao chiến, không gây sát thương, không kích hoạt hiệu ứng nào của đòn đánh, nhưng quái tấn công vẫn tính là đã tấn công lượt đó.
- Gust phá được lá úp: nó hiện là "Lá úp (ô N)" cho tới khi bị phá, lúc đó lá được lật ra và vào mộ.
- Ancient Oath (Lời Thề Cổ Xưa): Khi bị tấn công: nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công -3 ATK trong trận đó. Không dùng được khi đối phương đánh thẳng vào HP hoặc đánh quái Phe khác.
- Bẫy Khi đối thủ Triệu hồi thường: ngay sau khi đối phương Triệu hồi thường một quái (đã trả giá, quái đã lên field), nếu một bẫy như vậy của bạn dùng được, bạn được hỏi có kích hoạt không, với cùng 45 giây và Bỏ qua. Nó đến trước hiệu ứng Khi được Triệu hồi thường của quái đó. Triệu hồi ĐB và token không mở được. Lượt summon của đối phương vẫn tính là đã dùng.
- Goblin Trap (Bẫy Goblin): Khi đối thủ Triệu hồi thường: quái đó trở về tay chủ nó (vị trí ngẫu nhiên, như Thu hồi). Nếu bạn có quái Phe Goblin trên sân (token không tính), quái đó bị phá thay vì trả về tay. Chặn mọi quái, không kể ATK; deck nào cũng dùng được.
- Knight's Challenge (Lời Thách Đấu): Khi bị tấn công: chọn 1 quái Phe Hiệp sĩ khác của bạn làm mục tiêu mới của đòn đánh đó, kể cả khi đối phương đánh thẳng vào HP. Chỉ dùng được khi bạn có một quái Phe Hiệp sĩ (token không tính) khác quái đang bị tấn công. Có một hiệp sĩ như vậy thì đòn đánh chuyển sang nó ngay; có nhiều thì bạn chọn (lựa chọn công khai, không có Bỏ qua). Trận đánh tính với mục tiêu mới, bỏ qua Khiêu khích.
- Vine Trap (Bẫy Dây Leo): Khi bị tấn công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ. Dùng được với mọi đòn tấn công, kể cả khi đối phương đánh thẳng vào HP. Quái tấn công mất lượt đánh đó (kể cả lượt đánh thêm), và chủ nó đổi lại thế Tấn công được từ lượt sau của họ.
- Bẫy hành động sau khi kích hoạt: một bẫy có thể làm thêm sau khi chạy hiệu ứng. 72 Phép Thần Thông: nếu quái bị tấn công là Tôn Ngộ Không, đặt thêm 1 token Khỉ Phân Thân (bạn chọn thế, và chọn ô khi có nhiều ô trống; hết ô thì không đặt). Tơ Nhện (Phe Tây Du): huỷ đòn tấn công, và quái tấn công bị trói đến hết lượt kế tiếp của chủ nó. Bức Tường Gạch (Phe Cổ Tích): Triệu hồi ĐB Heo Nhà Gạch từ tay hoặc deck, rồi chuyển đòn tấn công sang nó; chủ bẫy chọn riêng tư Từ tay hay Từ deck (bước này luôn hiện khi có bản sao, nên đối phương không đoán được gì), rồi chọn thế, và chọn ô khi có nhiều ô trống. Hết ô trống hoặc hết Heo thì đòn tấn công diễn ra như thường. Con Thoi Nguyền Rủa (Phe Cổ Tích): Khi đối thủ Triệu hồi thường: quái đó chuyển sang thế Phòng thủ và bị trói đến hết lượt kế tiếp của chủ nó. Quái bị trói không tấn công được nhưng vẫn đổi thế và kích hoạt hiệu ứng.
- Bẫy Khi quái của bạn bị phá trong chiến đấu: ngay sau khi một quái của bạn bị phá trong chiến đấu (đối phương tấn công và thắng, hoặc bạn tấn công và quái của bạn thua), nếu một bẫy như vậy của bạn dùng được, bạn được hỏi có kích hoạt không, với cùng 45 giây và Bỏ qua. Cửa sổ này có thể mở ngay trong lượt của bạn. Nó đến trước hiệu ứng Bị phá và Xuống mộ của quái bị phá, và trước Tiêu diệt, Thu hồi của quái đã phá nó. Hai quái cùng bị phá, hoặc quái được Bất tử cứu, không mở cửa sổ; quái bị phá bởi hiệu ứng, Tự huỷ hay Hiến tế cũng không.
- Promise (Lời Hẹn Ước): Khi quái của bạn bị phá trong chiến đấu: quái đã phá nó cũng bị phá. Quái đó được tính là bị phá bởi hiệu ứng, nên Khiên Phép (Arcane Ward) giữ được nó. Bất tử không cứu được. Bẫy Phe Lạc Hồng.
- Chuỗi: mọi lần kích hoạt hiệu ứng (Mỗi lượt, Dưới mộ, Môi trường), mọi lần dùng lá Phép, mọi bẫy được kích hoạt và mọi hiệu ứng tự chạy (Bị phá, Xuống mộ, Tiêu diệt, Cuối lượt, Đầu lượt, Khi được Triệu hồi thường, Khi hồi máu, Khi quái được gắn bị phá, Khi tấn công) là một mắt của chuỗi. Bên đối diện với mắt mới nhất được đáp lại bằng một bẫy Khi đối thủ kích hoạt hiệu ứng: bẫy úp từ lượt trước, dùng được cho mắt đó. Chỉ khi có bẫy như vậy bạn mới bị hỏi (riêng tư, 45 giây, Bỏ qua), nên ván không có bẫy này không bị dừng. Bẫy bạn chọn là mắt mới, và bên kia có thể đáp lại nó; bạn không đáp lại mắt của chính mình.
- Khi chuỗi đóng (bên được hỏi bỏ qua hoặc không có bẫy dùng được), các mắt chạy từ mắt mới nhất về mắt đầu tiên: vào sau, ra trước. Mắt bị vô hiệu không chạy hiệu ứng, nhưng cái đã trả để kích hoạt vẫn mất: máu đã trả, lượt Mỗi lượt đã dùng, lá Phép hoặc lá Bẫy vẫn vào mộ.
- Sealing Rune (Bùa Phong Ấn): Khi đối thủ kích hoạt hiệu ứng: vô hiệu hiệu ứng của một quái đối phương, dù là Mỗi lượt, Dưới mộ hay hiệu ứng tự chạy như Bị phá và Tiêu diệt. Không đáp lại lá Phép, lá Bẫy hay quái của chính bạn.
- Nullify (Hư Không Hoá): Khi đối thủ kích hoạt hiệu ứng: vô hiệu hoá hiệu ứng đó (quái, Phép hay Bẫy), rồi đối thủ rút 1 lá. Giới hạn 1 bản trong deck.
- Bottomless Well (Giếng Không Đáy): Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài: đối thủ đưa 3 lá trên cùng deck xuống mộ, trước khi hiệu ứng đó chạy, nên họ rút lá nằm dưới các lá vừa mất. Tính cả hiệu ứng mà chính họ rút bài (kể cả khi bạn cũng rút), tìm bài trong deck hay lấy lá đã lật; không tính hiệu ứng chỉ cho bạn rút bài (như Heaven's Bounty, Nullify), lượt rút bài thường, lấy bài từ mộ hay cướp bài trên tay. Deck còn ít hơn 3 lá thì đưa hết; mất bài như vậy không thua, nhưng nếu sau đó họ phải rút từ deck trống thì thua.
- Một bẫy có thể ghi cả Khi bị tấn công lẫn Khi đối thủ kích hoạt hiệu ứng: bẫy đó đáp lại được cả đòn tấn công lẫn hiệu ứng của đối phương.
- Guardian Veil (Màn Chắn Thiêng): Khi bị tấn công hoặc Khi đối thủ kích hoạt hiệu ứng: hết lượt này, quái của bạn không bị phá huỷ, kể cả trong chiến đấu hay bởi hiệu ứng. Đòn tấn công vẫn diễn ra và vẫn gây sát thương. Hiến tế, Tự huỷ và Thu hồi vẫn đưa quái khỏi sân. Quái được giữ lại không bị phá nên không chạy Bị phá, Xuống mộ, Tiêu diệt và không tốn lượt Bất tử. Có thể dùng cả hai lá cùng một lượt.
- Warding Charm (Bùa Hộ Thân): Khi bị tấn công hoặc Khi đối thủ kích hoạt hiệu ứng: hết lượt này, bạn không nhận sát thương từ chiến đấu lẫn hiệu ứng. Quái vẫn giao chiến và vẫn bị phá bình thường. Máu trả làm cái giá (Trả máu) vẫn mất. Dùng cùng Guardian Veil thì quái không bị phá và bạn không mất máu.
- Từ tay: quái có Từ tay (Hồn Bướm Đêm, Quạ Câm, Cú Mèo Canh Đêm) đáp lại hiệu ứng của đối thủ ngay từ trên tay. Sau mỗi mắt xích của đối thủ, nếu tay bạn không trống và bạn chưa dùng lá Từ tay nào trong lượt này, bạn được hỏi: hộp thoại Phản hồi hiệu ứng liệt kê thêm các lá trên tay dùng được (bên cạnh bẫy và Bỏ qua). Hộp thoại mở dù tay bạn có lá dùng được hay không, nên đối thủ không đoán được tay bạn; khi chỉ có Bỏ qua thì nó tự bỏ qua, bạn không thấy. Mỗi bên dùng tối đa 1 lá Từ tay mỗi lượt; lá đó vào mộ rồi hiệu ứng của nó là mắt xích tiếp theo (đối thủ vẫn đáp lại được).
- Hồn Bướm Đêm (Moth Spirit, quái 0/2): Từ tay, khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó. Quạ Câm (Hush Crow, quái 1/1): Từ tay, nếu đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, đối thủ không thêm được lá nào từ deck lên tay bằng hiệu ứng (rút, tìm bài, lật bài lấy lên; bước Rút bài đầu lượt vẫn rút bình thường). Cú Mèo Canh Đêm (Night Owl, quái 1/1): Từ tay, chỉ trong lượt đối thủ, khi đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, mỗi khi đối thủ Triệu hồi ĐB 1 quái (token cũng tính), bạn rút 1 lá, tối đa 2 lần. Chòi Canh (Lookout Tower, Phép Liên tục, 3 lượt): Khi đối thủ Triệu hồi ĐB, lần đầu trong mỗi lượt của đối thủ, bạn rút 1 lá. Bị vô hiệu quái không chặn được các lá này: Từ tay chỉ xét lá trên tay.
- Triệu hồi lá thứ 3: mỗi quái bạn Triệu hồi trong lượt của mình tính 1 (Triệu hồi thường, Triệu hồi ĐB và token đều tính, một đợt 4 token tính 4); đủ 3 thì đối thủ được hỏi một lần trong lượt, sau khi lần triệu hồi đó và mọi hiệu ứng nó gây ra giải quyết xong. Hộp thoại Phản hồi Triệu hồi lá thứ 3 liệt kê bẫy Khi đối thủ Triệu hồi lá thứ 3 đã úp từ lượt trước và các lá Từ tay dùng được ở đây (mỗi lượt chỉ 1 lá Từ tay, chung với hộp thoại trên). Hộp thoại mở khi đối thủ có bẫy dùng được, hoặc tay không trống và chưa dùng lá Từ tay, dù tay có lá dùng được hay không, nên không lộ tay; khi chỉ có Bỏ qua thì nó tự bỏ qua. Một lá Từ tay chỉ hiện ở đây nếu chính nó có điều kiện mở cho cửa sổ này; Hồn Bướm Đêm, Quạ Câm, Cú Mèo Canh Đêm chỉ đáp mắt xích, không đáp lần triệu hồi. Chỉ một lá đáp mỗi lần, rồi bạn đáp lại được như một mắt xích thường.
- Sao Chổi Điềm Dữ (Omen Comet, quái 6/2, chỉ Triệu hồi ĐB): Từ tay, trong lượt đối thủ, khi họ Triệu hồi lá thứ 3: hiến tế mọi quái trên sân cả hai bên (Xuống mộ chạy, không có Bị phá, Bất tử không cứu, token biến mất), rồi Triệu hồi ĐB lá này từ mộ lên sân bạn; đối thủ nhận 1 token Mảnh Sao (6/2) bằng một Triệu hồi ĐB của bạn. Lá này còn bị chặn nếu giới hạn Triệu hồi ĐB của chính nó không cho. Mưa Sao Băng (Falling Stars, Bẫy): Khi đối thủ Triệu hồi lá thứ 3: phá mọi quái đối thủ đã Triệu hồi trong lượt này bằng hiệu ứng (Bất tử không cứu; khiên chặn phá vẫn chặn được).
- Xuống theo quân (Thiên Binh / Heavenly Soldier, quái 4/2 Phe Tây Du, Hiện diện Phe Tây Du): khi một quái Phe Tây Du khác (không phải Thiên Binh) được triệu hồi lên sân bạn (Triệu hồi thường hoặc Triệu hồi ĐB, kể cả lá tự lên sân bằng hiệu ứng), nếu tay bạn có Thiên Binh và sân còn ô trống, bạn được hỏi: chọn ô và thế để Triệu hồi ĐB 1 Thiên Binh từ tay (không trả Hiện diện, không dùng lượt Triệu hồi thường, tính vào số lần Triệu hồi), hoặc Bỏ qua. Câu hỏi đến sau khi lần triệu hồi đó và mọi hiệu ứng nó gây ra giải quyết xong, trước hộp thoại Triệu hồi lá thứ 3. Không giới hạn mỗi lượt, nhưng Thiên Binh lên sân không kéo thêm Thiên Binh. Câu hỏi chỉ mở khi bạn thật sự có Thiên Binh trên tay, nên đối thủ thấy nó mở là biết bạn đang giữ Thiên Binh (chủ trò chấp nhận điều này, chỉ riêng lá này). Xuống mộ: lấy Đường Tăng từ deck lên tay.

### Chơi trong giao diện

1. `make build-web && make run`, mở http://127.0.0.1:8080.
2. Chọn deck của bạn (deck có sẵn, hoặc deck bạn tự xây, ghi "của tôi") và deck của Claude (chỉ deck có sẵn), bấm "Bắt đầu đấu với Claude".
3. Bàn: field và thông tin Claude ở trên, field và tay bạn ở dưới. Chỉ hành động nằm trong danh sách hợp lệ do engine gửi mới chơi được; giao diện không tự tính luật.
4. Panel phải: luồng suy nghĩ/tool call của agent kèm lý do mỗi nước đi. Tải lại trang giữa ván vẫn khôi phục đủ trạng thái. Nước đi của Claude được phát lại lần lượt; Space để bỏ qua.
5. Luật kèm hình minh hoạ có ngay trong game: nút "Cách chơi" ở màn hình chính, nút "Cách chơi" ở hàng nút trên cùng của panel phải hoặc phím `H` trong trận.
6. Nếu agent bị dừng, bấm "Khởi động lại agent". Hết ván, agent tự review và cập nhật `agent/lessons.md`.

**Bàn phím**

| phím | tác dụng |
|---|---|
| `←` `↑` `→` `↓` | di chuyển con trỏ trên tay, field, ô HP |
| `Enter` | chọn / chơi hành động đang trỏ (chỉ khi hợp lệ) |
| `Esc` | huỷ lựa chọn |
| `B` | vào battle |
| `E` | kết thúc battle |
| `T` | kết thúc lượt |
| `L` | mở / đóng log; không có tác dụng khi Log bị ẩn trong Cài đặt |
| `H` | mở hướng dẫn "Cách chơi" |
| `G` | mở mộ của bạn: `↑` `↓` chọn lá, `Enter` kích hoạt lá Dưới mộ, `Esc` đóng; phím đấu bài tắt khi mộ mở |
| `C` | vào ô chat (`Enter` gửi, `Esc` về bàn đấu); khi đang gõ chat, phím đấu bài không có tác dụng; không có tác dụng khi Chat bị ẩn trong Cài đặt |
| `S` | mở Cài đặt (cũng là nút "Cài đặt" ở hàng nút trên cùng của panel phải): ngôn ngữ lá bài, ẩn / hiện các khung bên phải; `Esc` đóng; phím đấu bài tắt khi Cài đặt mở |
| `Q` | đầu hàng (cũng là nút "Đầu hàng" ở hàng nút trên cùng của panel phải): hỏi lại "Đầu hàng?", nút mặc định là Huỷ; Claude thắng ván |
| `Space` | bỏ qua phát lại nước đi của Claude |
| bước hiến tế (khi summon lá có giá hiến tế) | chọn thế, rồi `←` `→` trỏ quái và `Enter` bật/tắt chọn, rồi chọn ô; `Esc` lùi một bước (về bước chọn quái với lựa chọn được giữ; ở bước chọn quái thì về menu thế) |
| bước trang bị (khi Dùng lá Trang bị) | `←` `→` đổi quái được trang bị, `Enter` trang bị, `Esc` về menu của lá |
| hộp thoại hiệu ứng | `←` `↑` `→` `↓` đổi lựa chọn, `Enter` chọn; `Esc` không làm gì (chọn `Bỏ qua` để từ chối); phím đấu bài tắt khi hộp thoại mở |

**Chat**: khung chat ở panel phải để tán gẫu với một Claude riêng (không phải Claude đánh bài, nó không đọc chat). Tin tối đa 200 ký tự; Claude trả lời tối đa 3 câu mỗi lượt. Ô chat bị khoá khi Claude đang gõ, khi hết câu của lượt, hoặc khi chat tắt (công tắc Bật/Tắt).

**Chuột**: bấm vào lá bài hoặc nút để chọn/chơi giống Enter; hover để xem chi tiết lá.

### Bộ deck

Từ màn hình chính bấm "Bộ deck" (hoặc mở `#decks`): danh sách deck của bạn, "Tạo deck", "Sửa", "Xoá" (hỏi lại trước khi xoá). Trong trình sửa, lưới lá bài lọc sẵn "Sở hữu: Đã có"; chọn một lá để xem bản in và số bản đang có, Enter (hoặc click) thêm một bản theo bản in đang chọn. Cột deck bên phải liệt kê các dòng (lá, bản in, số bản, `−` / `+`), bộ đếm `N / 30` và luật đầu tiên đang sai (ví dụ `Deck cần ít nhất 20 lá (đang có 18)`). "Lưu" chỉ bật khi deck có từ 20 đến 30 lá, mỗi lá tối đa 3 bản (các bản in cộng chung), chỉ lá bạn có. Danh sách giới hạn (lá chỉ được 2, 1 bản hoặc bị cấm) do máy chủ kiểm tra khi lưu: deck vượt giới hạn bị từ chối và lý do hiện ngay dưới nút "Lưu". Thay đổi chưa lưu được giữ làm bản nháp trên trình duyệt; rời trình sửa khi chưa lưu sẽ hỏi "Bỏ thay đổi chưa lưu?".

| phím | tác dụng |
|---|---|
| `←` `↑` `↓` `→` | di chuyển trên lưới lá bài |
| `Enter` | thêm một bản của lá đang chọn (ở cột deck: thêm một bản của dòng đang chọn) |
| `[` / `]` | đổi bản in sẽ thêm |
| `Tab` | chuyển giữa lưới và cột deck |
| `↑` `↓` (cột deck) | chọn dòng |
| `Backspace` / `Delete` | bớt một bản của dòng đang chọn |
| `/` | ô tìm kiếm; `N`: ô tên deck |
| `Ctrl+S` / `⌘S` | lưu (khi deck hợp lệ) |
| `Esc` | rời ô nhập; không thì về danh sách (hỏi lại nếu chưa lưu) |

### Cửa hàng

Từ màn hình chính bấm "Cửa hàng" (hoặc mở `#shop`). Mỗi series có một gói; chọn gói để xem bảng tỉ lệ độ hiếm, tỉ lệ từng bản in (gói Thế giới Huyền ảo: Thường 55%, Foil 33%, Tràn viền 11%, Manga 1%; lá thiếu bản in nào thì phần đó chia đều cho các bản in đặc biệt lá có, bản thường vẫn 55%) và danh sách lá có thể ra. Tỉ lệ hiển thị chính là tỉ lệ máy chủ dùng để rút. Mỗi gói có giá (gói Thế giới Huyền ảo: 100 vàng) và số dư của tài khoản hiện cạnh giá; mở gói trừ giá khỏi số dư, và không đủ vàng thì không mở được. Tài khoản mới được tặng 1000 vàng, đủ mở 10 gói để dựng deck đầu tiên. Các lá mở được **lưu theo tài khoản**: trong "Tra cứu bài", bộ lọc "Sở hữu" chỉ ra lá đã có hoặc chưa có, mỗi ô lá hiện `×N` số bản đang có, và chi tiết ghi số bản của từng bản in ("Đang có: 2" hoặc "Chưa có").

Bấm "Mở gói": gói bay vào giữa màn hình. Xé gói, các lá bay ra úp mặt và phát sáng theo màu độ hiếm, rồi lật từng lá. Lá huyền thoại rung và loé sáng trước khi lật; lá bản in đặc biệt loé một lần khi ngửa. Lật xong, các lá xếp thành lưới 3 lá mỗi hàng; khung bên cạnh luôn hiện chi tiết lá đang trỏ (mã sưu tầm, độ hiếm, bản in), không cần bấm gì. "Mở tiếp" mở gói mới (bị khoá khi số dư không đủ trả gói tiếp theo), "Về shop" quay lại cửa hàng. Nếu mở lỗi, bấm "Thử lại" hoặc "Về shop". Khi hệ điều hành bật giảm chuyển động, mọi hiệu ứng chỉ còn mờ dần.

| phím | tác dụng |
|---|---|
| `Tab` | ở cửa hàng: chuyển giữa các gói (và nút "Mở gói") |
| `Enter` | ở cửa hàng: trên một gói thì chọn gói đó và mở luôn; khi mở gói: xé gói; lật lá đang trỏ (hoặc lá úp tiếp theo nếu lá đó đã lật); ở lưới: mở tiếp (sau khi các lá xếp xong) |
| `Space` | lật lá úp tiếp theo |
| `←` `→` | di chuyển con trỏ giữa các lá |
| `↑` `↓` | ở lưới: lên / xuống một hàng (hàng dưới ngắn hơn thì tới lá cuối) |
| `A` | lật hết (như nút "Lật hết") |
| `Esc` | về shop (trước khi xé, ở lưới, khi lỗi); ở cửa hàng: về màn hình chính |

**Chuột**: bấm hoặc kéo ngang qua gói để xé; bấm vào lá để lật, hoặc ở lưới để trỏ tới lá đó.
