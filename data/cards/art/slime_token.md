# Slime con (`slime_token`, token, không có mã)

Con của Slime: một token, do hiệu ứng của Slime (`slime.lua`) triệu hồi khi Slime bị phá. Không có trong bộ bài hay gói, nên không có mã sưu tập và độ hiếm; game vẽ nó bằng khung token (viền nét đứt (bạc; mực trên manga) và dấu T tròn ở hàng tên thay cho viên độ hiếm). Khi vẽ lại, giữ các đặc điểm:
- cùng kiểu slime với `slime.webp`: thân thạch xanh lá trong suốt, bóng, phát sáng nhẹ bên trong, hai mắt chấm và nụ cười nhỏ;
- nhỏ hơn, tròn và mũm mĩm hơn, ít bọt khí, **không có chiếc lá** bên trong;
- một giọt slime bắn ra bên hông, như vừa tách khỏi một con slime lớn;
- thấy rõ là nhỏ: một cây nấm cao hơn nó và một chiếc lá rụng to hơn nó, nền rừng rêu.

## `slime_token.webp`

- **Bản in dùng ảnh này:** `normal`, `fullart`, `colorless`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-22
- **Ảnh tham chiếu:** `slime.webp`, đính kèm khi tạo để giữ kiểu slime
- **Chuyển đổi:** `cwebp -q 88 -crop 0 0 768 940` (142 KB). Ảnh gốc 768×1024; cắt bỏ 84px phía dưới để bỏ dấu ✦ của Gemini.

```
Redraw the attached slime as its tiny offspring, "Slime con": a much smaller, younger version of the same green slime monster, same glossy translucent jelly body, same color and soft inner glow, same simple dot eyes and small smile, but rounder and chubbier with a slightly bigger head-to-body feel, only a few tiny air bubbles inside and no leaf, a single small droplet of slime splashing off its side as if it has just split from a bigger slime. Show its small size clearly: it sits on a mossy forest floor next to a single small mushroom that is taller than it, a fallen leaf nearby looks huge beside it. Cute, curious and playful. Same painterly digital art style as the attached image, warm rim light from the left, soft dusk atmosphere in a misty forest, rich but not oversaturated colors. Full body, creature centered, clear silhouette, the slime filling the middle of the frame, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```

**Ghi chú:**
- Câu "leave some empty space at the bottom" chừa chỗ để cắt bỏ dấu ✦ của Gemini, như ảnh của Slime.
- Bản `colorless` dùng chung ảnh này; mặt "Không màu" tự chuyển sang thang xám.

## `slime_token_manga.webp`

- **Bản in dùng ảnh này:** `manga`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-22
- **Ảnh tham chiếu:** ảnh Slime con ở trên (`slime_token.webp`) và `slime_manga.webp`, cả hai đính kèm khi tạo: ảnh thứ nhất giữ nhân vật và bố cục, ảnh thứ hai giữ nét mực manga
- **Chuyển đổi:** `cwebp -q 88` (355 KB, 768×1024, không thấy dấu ✦ nên không cắt)

```
Redraw the first attached image (a tiny baby slime) as a black-and-white manga illustration, matching the ink style of the second attached image (the big slime in manga style). Keep the same character design and pose: a small round glossy slime blob sitting on a mossy forest floor, two simple dot eyes and a small smile, a few tiny air bubbles inside, a small droplet of slime splashing off its side, a single mushroom taller than it beside it and a fallen oak leaf that looks huge next to it. Style: classic Japanese manga ink art, bold clean line work with varied line weight, the slime's body translucent with a few clean white highlight shapes and light screentone inside, darker screentone and crosshatching on the forest floor and tree trunks, soft radiating lines behind the slime, high contrast pure black and white, no color, no gray gradients except screentone. Background forest drawn with light ink strokes so the slime stands out. Full body, centered, clear silhouette, leave some empty space at the bottom. No text, no speech bubbles, no sound effects lettering, no panel borders, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```

**Ghi chú:**
- Prompt cố ý không nêu tên mangaka hay bộ truyện nào.

## Đã thay

Chưa có.
