# Gói Thế giới Huyền ảo (`bas_booster`, ảnh gói trong shop)

Ảnh bao gói `bas_booster` của series `BAS`, hiện trên ô gói trong shop (`PackTile`) và trong animation mở gói (`TornPack`: gói nguyên và hai nửa khi xé), thay cho mặt sau sọc mặc định (`CRD-007`). Không phải ảnh lá bài: pack YAML khai báo nó bằng `image:` (`data/packs/bas_booster.yaml`), server phục vụ từ `/cards/img/`.

Khi vẽ lại, giữ các đặc điểm:
- bao gói giấy bạc kín, nhìn thẳng, mép trên và dưới gấp răng cưa có rãnh;
- bốn phe quanh một vòng ma pháp vàng ở nửa trên: rồng đỏ vàng dang cánh phun lửa (Rồng), tù trưởng goblin đội vương miện cầm chuỳ gai (Goblin), người cây mắt xanh (Rừng), hiệp sĩ giáp bạc giơ kiếm, khiên xanh (Hiệp sĩ);
- trời tím chàm, ánh vàng; nửa dưới tan vào sương tím, vì dải chữ của ô gói che phần đó.

## `pack_bas_booster.webp`

- **Dùng cho:** `data/packs/bas_booster.yaml` (`image:`)
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-28
- **Ảnh tham chiếu:** `legendary_dragon.webp`, `goblin_king.webp`, `knight_commander.webp`, đính kèm để cùng nét vẽ
- **Chuyển đổi:** ảnh gốc 707×1094, giữ nguyên khổ. ffmpeg `delogo=x=558:y=935:w=56:h=56` xoá dấu ✦ của Gemini (nó nằm trong sương tím, không cắt bỏ được). Viền trắng quanh bao gói thành trong suốt: loang từ mép ảnh qua các điểm có kênh tối nhất ≥ 200, nên màu trắng bên trong (áo choàng, lưỡi kiếm) giữ nguyên; vòng 1px kề vùng đó được alpha một phần để không lộ viền xám. libwebp `-quality 88`, `yuva420p` (180 KB). Ô gói tỉ lệ 63:88, `object-fit: cover`, nên mép răng cưa trên dưới bị cắt bớt khi hiện.

```
Fantasy trading card booster pack illustration for the series "Thế giới Huyền ảo" (a high-fantasy world). Front face of a sealed foil booster pack, seen straight on, vertical, filling the whole frame: crimped foil edges at the very top and bottom, a soft metallic sheen and a few holographic glints on the wrapper. The wrapper's artwork shows the four factions of this world gathered around a glowing ancient rune circle in the upper half: a great red-gold dragon coiling across the top, a grinning green goblin chieftain with a crown and a spiked club on the left, a towering ancient treant with glowing green eyes on the right, and an armored knight with a raised sword and a crested shield in the center front. Golden magical light bursts from the rune circle behind them; drifting embers, leaves and sparks. Rich purple and deep indigo night sky, warm gold accents. Keep every character and the brightest detail in the upper 55% of the image; let the lower part fade into darker purple mist and the folded foil seam, with no important detail there. Painterly fantasy trading card illustration, match the painting style of the attached images, vertical portrait composition close to 5:7. No text, no letters, no logo, no title, no numbers, no border, no card frame, no watermark.
```

**Ghi chú:**
- Gemini trả về nền trắng quanh bao gói dù prompt không xin; lần sau có thể thêm "on a transparent or dark background" để khỏi phải xử lý.

## Đã thay

Chưa có.
