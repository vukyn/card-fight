# Thánh địa loài rồng (`dragon_sanctuary`, `BAS-045`)

Thánh địa loài rồng (Dragon Sanctuary) là một Lá Phép Môi trường, độ hiếm Sử thi, thuộc Phe Rồng. Hiệu ứng: "Mọi quái Phe Rồng trên sân +1 ATK. Dragon Egg của bạn tính là 2 vật hiến tế." Đây là lá môi trường, nên ảnh vẽ phong cảnh chứ không lấy nhân vật làm trọng tâm. Ảnh nằm trong khung Lá Phép, cửa sổ ảnh có đỉnh vòm. Hai quả trứng ở giữa nói lên hiệu ứng "Dragon Egg tính là 2".

Khi vẽ lại, giữ các đặc điểm:
- hai quả trứng rồng vảy xanh lam thẫm viền bạc, vết nứt phát sáng trắng xanh, nằm trong tổ cành khô đầy đồng vàng (cùng kiểu với `dragon_egg.webp`);
- vòng ma thuật phát sáng xanh lam khắc rune trên nền đá quanh tổ, bậc đá phía trước;
- các cột đá có rồng quấn, những chiếc xương sườn / sừng rồng khổng lồ cong vòm phía trên;
- bồn lửa xanh lạnh quanh vòng, xương cũ, đồng vàng và chén vàng rơi vãi;
- phía xa là dãy núi tuyết trên biển mây, trời chạng vạng tím, bóng một con rồng bay xa; ngoài ra không có nhân vật nào.

## `dragon_sanctuary.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-27
- **Ảnh tham chiếu:** `dragon_egg.webp` (và có thể `legendary_dragon.webp`), đính kèm để cùng tông với các lá Phe Rồng
- **Chuyển đổi:** `ffmpeg -i <gốc>.png -vf "crop=864:990:0:0" -c:v libwebp -quality 88` (183 KB; máy không có `cwebp`, kết quả tương đương `cwebp -q 88 -crop 0 0 864 990`). Ảnh gốc 864×1152; cắt bỏ 162px phía dưới để bỏ dấu ✦ của Gemini.

```
Fantasy trading card illustration of an environment spell: "Thánh địa loài rồng", the dragon sanctuary. A breathtaking landscape of an ancient sacred dragon nesting ground high in the mountains: a vast circular stone sanctuary carved into a mountain peak, with towering weathered pillars shaped like coiled dragons and great curved dragon ribs and horns of ancient bones arching overhead like the vault of a temple. At the center, on a raised altar of dark stone ringed with glowing sapphire-blue runes, rests a nest holding two large dragon eggs with armor-like deep sapphire-blue scale plates edged in silver, faint blue-white light glowing through hairline cracks, as if the sanctuary is pouring its power into them. Wisps of cold blue flame burn in stone braziers along the ring, drifting embers and blue motes float in the air, and scattered gold coins and old relics lie between the stones. Beyond the sanctuary, jagged peaks and a sea of clouds under a deep twilight sky, with the far-away silhouette of a great dragon circling in the distance. No characters in focus, so the sanctuary is the subject. Majestic, sacred, ancient and powerful mood. The altar and the eggs stand centered and fill most of the frame, with the arching dragon bones curving across the top to suit an arched art window. Painterly fantasy trading card illustration, rich blues, violets and gold, not oversaturated, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**
- Phần bị cắt ở dưới chỉ gồm bậc đá và vài đồng xu; tổ trứng, vòng rune và hai bồn lửa phía trước vẫn nằm trọn trong khung.
- Xem trước: catalog (`#cards`) hoặc story `Card / CardFace` với ảnh này.

## Đã thay

Chưa có.
