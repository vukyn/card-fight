# Đá vụn (`rubble_token`, token, không có mã)

Đá vụn là một token do hiệu ứng của Stone Golem (`stone_golem.lua`) triệu hồi khi Golem bị phá: 2 token 0/2, thế Phòng thủ. Token không có trong bộ bài hay gói, nên không có mã sưu tập và độ hiếm. Game vẽ nó bằng khung token: viền nét đứt (bạc; mực trên manga) và dấu T tròn ở hàng tên, thay cho viên độ hiếm.

Khi vẽ lại, giữ các đặc điểm:

- một đống đá granite xám nhỏ, cùng loại đá với `stone_golem.webp`, có rêu lốm đốm;
- không có tay chân để đánh (ATK 0): thu mình thấp như cái khiên;
- một con mắt rune xanh phát sáng ló ra giữa các khe đá;
- rune xoắn xanh trên khối đá lớn nhất, giống rune trên ngực Golem;
- thấy rõ là nhỏ: một mảnh trụ đá khắc rune cao hơn nó, một chiếc lá rụng to bên cạnh;
- nền là cùng ngôi đền đổ nát trên núi như ảnh Stone Golem, nền đá lát nứt.

## `rubble_token.webp`

- **Bản in dùng ảnh này:** `normal`, `fullart`, `colorless`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-26
- **Ảnh tham chiếu:** `stone_golem.webp`, đính kèm khi tạo để giữ loại đá và rune
- **Chuyển đổi:** `cwebp -q 88 -crop 0 0 864 1000` (147 KB). Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini.

```
Redraw the attached stone golem's rubble as a tiny living token, "Đá vụn": a small heap of the same grey granite chunks and pebbles that has come alive after breaking off the big golem, same weathered stone texture, same faint glowing blue-green spiral rune on its largest chunk, a few specks of moss. It has no arms to fight with: just a squat, rounded pile of three or four fist-sized stones stacked together, hunched low and huddled like a shield, one small glowing rune eye peeking out from between the stones, calm and harmless. Dust and a few loose pebbles trickle off it. Show its small size clearly: it sits on the cracked stone floor of the same ruined mountain temple, beside a broken rune-carved pillar fragment that is taller than it, and a single fallen leaf looks large next to it. Soft misty light, painterly fantasy trading card illustration, match the painting style of the attached image, the rubble creature centered and filling most of the frame, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**

- Bản `colorless` dùng chung ảnh này; mặt "Không màu" tự chuyển sang thang xám.
- Ảnh thực tế có khoảng 10 khối đá thay vì 3-4 khối như prompt. Ảnh vẫn được giữ nguyên.

## `rubble_token_manga.webp`

- **Bản in dùng ảnh này:** `manga`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-26
- **Ảnh tham chiếu:** đính kèm 2 ảnh khi tạo:
  - ảnh Đá vụn ở trên (`rubble_token.webp`), để giữ nhân vật và bố cục;
  - `stone_golem_manga.webp`, để giữ nét mực.
- **Chuyển đổi:** `cwebp -q 88 -crop 0 0 864 1000` (295 KB). Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini.

```
Redraw the first attached image (a tiny living heap of rubble stones) as a black-and-white manga illustration, matching the ink style of the second attached image (the stone golem in manga style). Keep the same character design and pose: a small squat pile of three or four chunky granite stones huddled low like a shield, one small glowing rune eye peeking out between the stones, a spiral rune carved on its largest chunk, specks of moss, dust and loose pebbles trickling off it, sitting on a cracked stone temple floor beside a broken rune-carved pillar fragment taller than it. Style: classic Japanese manga ink art, bold clean line work with varied line weight, screentone shading on the stones, the rune and eye drawn as bright white glow against dark ink, high contrast, vertical 3:4 portrait composition, the creature centered and filling most of the frame. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**

- Prompt cố ý không nêu tên mangaka hay bộ truyện nào.

## Đã thay

Chưa có.
