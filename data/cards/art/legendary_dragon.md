# Legendary Dragon (`legendary_dragon`, `BAS-020`)

Rồng cổ đại, lá hiếm nhất series `BAS` (Huyền thoại). Khi vẽ lại, giữ các đặc điểm:
- vảy đỏ thẫm viền đồng, sừng đen nứt;
- mắt vàng rực, than hồng bay ra từ miệng và khe vảy;
- đứng trên đỉnh núi trên mây, nền trời hoàng hôn tím cam.

## `legendary_dragon.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-22
- **Ảnh tham chiếu:** không có
- **Chuyển đổi:** `cwebp -q 88 -crop 0 0 768 940` (133 KB). Ảnh gốc 768×1024; cắt bỏ 84px phía dưới để bỏ dấu ✦ của Gemini.

```
Fantasy trading card illustration of a legendary ancient dragon: a colossal dragon rearing up on a jagged mountain peak above the clouds, wings half-spread, head turned toward the viewer with glowing molten-gold eyes. Dark crimson scales edged with bronze, cracked obsidian horns, faint embers drifting from its jaws and the seams between its scales. Majestic, ancient, overwhelming presence. Painterly digital art, dramatic rim light from a setting sun behind it, deep dusk sky in purple and orange, rich but not oversaturated colors. Full body or three-quarter body, dragon centered, clear silhouette, the dragon filling most of the frame. No text, no letters, no border, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```

**Ghi chú:**
- Gemini đặt dấu ✦ nhỏ ở góc dưới bên phải, dù prompt ghi "no watermark".
  - Ở cỡ `detail`, dấu này lộ ra, vì khung ảnh là khung dọc và hiện gần như cả ảnh. Vì vậy đã cắt bỏ phần dưới (xem dòng chuyển đổi).
  - Lần vẽ lại sau có thể cần cắt tương tự.
- Khung `detail` cắt nhẹ hai đầu cánh; đầu, thân, đuôi và mỏm đá đều hiện đủ.
- Xem trước: story `Card / CardFace / Legendary Dragon Art`.

## `legendary_dragon_manga.webp`

- **Bản in dùng ảnh này:** `manga`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-22
- **Ảnh tham chiếu:** `legendary_dragon.webp` (bản gốc chưa cắt, 768×1024), đính kèm khi tạo để giữ dáng và chi tiết
- **Chuyển đổi:** `cwebp -q 88` (325 KB, 768×1024, không cần cắt)

```
Redraw the attached dragon as a black-and-white manga illustration. Keep the same character design and pose: colossal ancient dragon standing on a jagged mountain peak above the clouds, wings spread wide, head turned toward the viewer, cracked horns, armored scales, long spiked tail curling around the rock, embers drifting from its jaws. Style: classic Japanese manga ink art, bold clean line work with varied line weight, dense screentone dot shading on the scales and wing membranes, heavy crosshatching in the shadows, dramatic speed lines radiating from behind the dragon for impact, high contrast pure black and white, no color, no gray gradients except screentone. Clouds and distant peaks drawn with light ink strokes so the dragon stands out. Full body, centered, clear silhouette, leave some empty space below the rock. No text, no speech bubbles, no sound effects lettering, no panel borders, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```

**Ghi chú:**
- Lần này Gemini không đặt dấu ✦. Câu "leave some empty space below the rock" được thêm để có chỗ cắt nếu dấu xuất hiện.
- Prompt cố ý không nêu tên mangaka hay bộ truyện nào.

## Đã thay

Chưa có.
