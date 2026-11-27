# Hạt Giống Sự Sống (`seed_of_life`, `BAS-053`)

Seed of Life là Lá Phép Trang bị Phe Rừng, độ hiếm Hiếm. "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP." Đây là lá phép nên không có nhân vật: chủ thể là hạt giống. Ảnh nằm trong khung Lá Phép, cửa sổ ảnh có đỉnh vòm.

Khi vẽ lại, giữ các đặc điểm:
- hạt giống lớn hình quả trứng màu hổ phách ở giữa khung, phát sáng vàng lục, có hoa văn dây leo và lá trên vỏ;
- tổ rễ và cành đan, nằm trên tảng đá phủ rêu;
- rễ phát sáng toả xuống đá và đất, chồi non, cỏ ba lá, hoa trắng và vàng nhỏ;
- rừng cổ thụ, cành cong vòm phía trên, đom đóm hoặc bụi sáng lơ lửng.

## `seed_of_life.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-28
- **Ảnh tham chiếu:** `forest_labyrinth.webp`, đính kèm để cùng tông với các lá cùng phe
- **Chuyển đổi:** `ffmpeg -i input.png -vf crop=864:1000:0:0 -c:v libwebp -quality 88 -frames:v 1` (212 KB), vì máy này không có `cwebp`. Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini ở góc dưới phải.

```
Fantasy trading card illustration of an equip spell: "Seed of Life", a sacred seed that heals its bearer's allies when they fall. A single luminous seed, the size of a fist, cradled in a nest of tiny roots and fresh green leaves, resting on a mossy stone in a quiet forest glade. Soft golden-green light pulses from inside the seed, thin glowing tendrils reaching outward, small motes of light rising like pollen. Around it, new sprouts and tiny flowers push up through the moss. No character in focus, the glowing seed is the subject. Warm, hopeful, sacred mood. Composition centered on the seed, with the canopy curving across the top to suit an arched art window. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**
- Prompt viết trước khi có ảnh. Ảnh dùng được ngay lần đầu, chỉ phải cắt dấu ✦.
- Gemini vẽ hạt giống to bằng quả trứng thay vì "to bằng nắm tay". Vẫn giữ, vì nó đọc rõ ở kích thước lá.

## Đã thay

Chưa có.
