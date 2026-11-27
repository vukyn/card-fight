# Mê Cung Rừng Rậm (`forest_labyrinth`, `BAS-050`)

Forest Labyrinth là Lá Phép Liên tục Phe Rừng, độ hiếm Sử thi. "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP." Đây là lá phép nên không có nhân vật chính: các chiến binh chỉ là bóng nhỏ lạc trong mê cung. Ảnh nằm trong khung Lá Phép, cửa sổ ảnh có đỉnh vòm.

Khi vẽ lại, giữ các đặc điểm:
- mê cung tường rêu và rễ cây đan nhau, lối đi đất uốn lượn từ dưới lên giữa khung;
- rune xanh lục phát sáng trên thân cây và tường rễ;
- cây cổ thụ lớn bên trái, tán cây cong vòm phía trên, tia nắng xuyên xuống;
- sương mù giữa các bức tường, đom đóm;
- vài bóng chiến binh bọc giáp nhỏ, lạc lối ở giữa xa.

## `forest_labyrinth.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-27
- **Ảnh tham chiếu:** `binding_roots.webp`, đính kèm để cùng tông với các lá cùng phe
- **Chuyển đổi:** `ffmpeg -i input.png -vf crop=864:1000:0:0 -c:v libwebp -quality 88 -frames:v 1` (209 KB), vì máy này không có `cwebp`. Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini ở góc dưới phải.

```
Fantasy trading card illustration of a continuous spell: "Forest Labyrinth", an enchanted maze of living trees that traps invaders. A vast labyrinth of towering hedges and twisted trunks woven together, faint green-gold runes glowing in the bark, narrow mossy paths that loop back on themselves, mist drifting between the walls. In the middle distance, small indistinct silhouettes of armored warriors wandering lost. Shafts of light from above, fireflies, an ominous yet beautiful mood. No character in focus, the living maze is the subject. Composition seen from slightly above, with the canopy curving across the top to suit an arched art window. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**
- Prompt viết trước khi có ảnh. Ảnh dùng được ngay lần đầu, chỉ phải cắt dấu ✦.

## Đã thay

Chưa có.
