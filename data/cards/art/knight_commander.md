# Knight Commander (`knight_commander`, `BAS-046`)

Thống Lĩnh Hiệp Sĩ (Huyền thoại, ATK 9 / DEF 8, Phe Hiệp sĩ): chỉ Triệu hồi thường bằng cách hiến tế 1 Elite Swordsman và 1 Dark Knight, và mang hiệu ứng của cả hai. Ảnh thể hiện sự hợp nhất của hai nhánh Thiện / Ác. Khi vẽ lại, giữ các đặc điểm:
- bộ giáp chia đôi: nửa phải bạc trắng viền vàng (như Elite Swordsman), nửa trái thép đen viền đỏ thẫm có gai vai (như Dark Knight); mũ có mào vàng, khe mắt phát sáng đỏ;
- áo choàng trắng viền hoa văn vàng, vạt áo trước nửa trắng nửa đỏ đen;
- tay phải giơ cao thanh trường kiếm sáng chuôi vàng, tay trái cầm thanh kiếm đen lưỡi răng cưa;
- bên cạnh cắm lá cờ chia đôi trắng / đỏ thẫm, huy hiệu vương miện trên thanh kiếm giữa mặt trời vàng;
- phía sau là chiến trường mù sương với hàng hiệp sĩ và cờ, tia nắng xuyên mây giông; dưới đất có kiếm cắm, khiên gỗ vỡ.

## `knight_commander.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-27
- **Ảnh tham chiếu:** `elite_swordsman.webp` và `dark_knight.webp`, đính kèm để giữ thiết kế giáp của hai lá gốc
- **Chuyển đổi:** `ffmpeg -i <gốc>.png -vf "crop=864:1000:0:0" -c:v libwebp -quality 88` (156 KB; máy không có `cwebp`, kết quả tương đương `cwebp -q 88 -crop 0 0 864 1000`). Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini (nằm trên vành khiên gỗ, x≈730-770, y≈1007-1055).

```
Fantasy trading card illustration of a legendary knight commander who unites the light and dark orders of knighthood. A tall, imposing knight in full plate armor split in two halves: the right side polished silver and white with gold trim like a noble elite swordsman, the left side blackened steel with deep crimson accents like a dark knight, the two halves joined by an ornate gold gorget and a commander's sash. A long flowing cape, white on the outside and black-red on the inside, swept by the wind. He holds a gleaming longsword raised in his right hand and a dark serrated blade lowered in his left, or plants a tall war banner bearing a crowned sword emblem beside him. Helmet with a gold crest and a visor glowing faintly, half warm golden light and half cold red light. Behind him, a battlefield at dawn with ranks of knights and raised banners fading into mist, rays of light breaking through storm clouds. Heroic, commanding, legendary presence. Painterly fantasy trading card illustration, match the armor designs and painting style of the attached images, rich but not oversaturated colors. The knight centered, full figure or three-quarter, filling most of the frame, clear silhouette, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**
- Phần bị cắt làm mất bàn chân (từ mắt cá xuống) và nửa dưới chiếc khiên gỗ. Đã thử xoá riêng dấu ✦ bằng `delogo` để giữ chân, nhưng vết xoá trên vành khiên lộ rõ, nên chọn cắt. Khung ảnh của bản thường vốn cắt phần dưới, nên chỉ bản `fullart` thấy khác.
- Gemini vẽ cả kiếm lẫn cờ (prompt cho chọn một trong hai): giữ nguyên.

## Đã thay

Chưa có.
