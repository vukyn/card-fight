# Lời Thách Đấu (`knights_challenge`, `BAS-051`)

Lời Thách Đấu (Knight's Challenge) là một Lá Bẫy, độ hiếm Hiếm, thuộc Phe Hiệp sĩ. Hiệu ứng: "Khi bị tấn công: chọn 1 quái Phe Hiệp sĩ khác của bạn làm mục tiêu mới của đòn đánh đó (kể cả khi đối thủ đánh thẳng)." Ảnh nằm trong khung Lá Bẫy, cửa sổ ảnh vát góc. Hiệp sĩ bước vào đỡ đòn thay cho cậu cận vệ: đòn tấn công đổi mục tiêu.

Khi vẽ lại, giữ các đặc điểm:
- một hiệp sĩ giáp bạc viền vàng, áo choàng và áo khoác xanh hoàng gia, mũ có khe mắt sáng, đứng chắn giữa, khiên xanh có huy hiệu vương miện trên thanh kiếm đỡ lưỡi rìu (tia lửa bắn ra), kiếm chĩa về phía kẻ tấn công;
- kẻ tấn công: quái vật sừng cong, da nâu, giáp vai gai, rìu lớn, gầm lên;
- cậu cận vệ trẻ ngã quỳ phía sau hiệp sĩ;
- lá cờ xanh cùng huy hiệu, chiến trường bùn dưới trời giông, tia sáng xuyên mây rọi vào hiệp sĩ; chiếc găng tay sắt rơi dưới bùn (dấu hiệu lời thách đấu).

## `knights_challenge.webp`

- **Bản in dùng ảnh này:** `normal`, `foil`, `fullart`
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-11-28
- **Ảnh tham chiếu:** `knight_commander.webp`, đính kèm để cùng tông với các lá Phe Hiệp sĩ
- **Chuyển đổi:** `ffmpeg -i <gốc>.png -vf "crop=864:1000:0:0" -c:v libwebp -quality 88` (182 KB; máy không có `cwebp`, kết quả tương đương `cwebp -q 88 -crop 0 0 864 1000`). Ảnh gốc 864×1152; cắt bỏ 152px phía dưới để bỏ dấu ✦ của Gemini (nằm trên hòn đá góc dưới phải, y≈1007-1057).

```
Fantasy trading card illustration of a trap card: "Lời thách đấu", the knight's challenge. On a muddy battlefield under a stormy sky, a monstrous attacker, a hulking horned brute with a raised axe, is charging at a small wounded squire who has fallen to one knee. In the last instant a tall armored knight in polished steel and a blue tabard steps between them, slamming his kite shield into the path of the blow and pointing his longsword straight at the brute in a defiant challenge; the brute's head is turned toward the knight, its fury now locked on him. A thrown steel gauntlet lies in the mud between them, the classic sign of a challenge accepted. Sparks fly where the axe meets the shield, a torn knightly banner with a crowned sword emblem flutters behind the knight, rays of light break through the storm clouds onto him. Heroic, tense, honorable mood. The knight and his raised shield centered and filling most of the frame, the brute and the squire on either side. Painterly fantasy trading card illustration, steel greys, royal blue and gold against stormy browns, not oversaturated, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

**Ghi chú:**
- Gemini đặt chiếc găng tay ở dưới chân hiệp sĩ, gần đáy ảnh, nên phần cắt bỏ gần hết chiếc găng (chỉ còn mép trên). Hiệp sĩ, kẻ tấn công, cậu cận vệ và lá cờ vẫn nằm trọn trong khung. Nếu vẽ lại, đặt găng tay cao hơn, giữa hai bên.

## Đã thay

Chưa có.
