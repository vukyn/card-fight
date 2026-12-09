# Gói Miền Cổ Tích (`myt_booster`, ảnh gói trong shop)

Ảnh của gói `myt_booster` (series `MYT`), hiện trên kệ gói trong shop (`PackShelf`) và trong animation mở gói (`TornPack`: gói nguyên và hai nửa khi xé). Ảnh là một tranh tràn viền, **không có bao gói**: viền bao gói do UI vẽ (`PackWrapper`, `WEB-021`), như `pack_bas_booster.md`.

Khi vẽ lại, giữ các đặc điểm:
- tranh tràn kín khung, không viền, không nền trắng, không bao gói;
- ba phe quanh một vòng ma pháp hoa sen vàng ở nửa trên: Thánh Gióng cưỡi ngựa sắt lửa, giơ gậy, trống đồng phía sau (Lạc Hồng); Tôn Ngộ Không giáp vàng áo choàng đỏ, vác gậy, đứng trên mây (Tây Du); Bà Tiên Đỡ Đầu áo xanh giơ đũa phép, cỗ xe bí ngô và chiếc giày thuỷ tinh dưới chân (Cổ Tích); rồng vàng và chim lửa bay trên cao, lâu đài cổ tích xa xa;
- trời xanh ngọc chàm, ánh vàng son; nửa dưới tan vào sương xanh ngọc tối.

## `pack_myt_booster.webp`

- **Dùng cho:** `data/packs/myt_booster.yaml` (`image:`)
- **Công cụ:** Gemini
- **Ngày vẽ:** 2026-12-09
- **Ảnh tham chiếu:** `sun_wukong.webp`, `saint_giong.webp`, `fairy_godmother.webp`, đính kèm để cùng nét vẽ
- **Chuyển đổi:** ảnh gốc 845×1184. ffmpeg `delogo=x=664:y=1006:w=98:h=100` xoá dấu ✦ của Gemini (nằm trong sương), rồi `crop=845:1180:0:0` về đúng 63:88 (bỏ 4px dưới), xuất PNG; `cwebp -q 88` (192 KB, 845×1180). ffmpeg ở máy này không có encoder `libwebp`, nên mã hoá webp bằng `cwebp`.

```
Fantasy trading card key art for the series "Miền Cổ Tích" (a realm of Vietnamese legends, a classic Eastern journey-to-the-west epic and European fairy tales), painted as one full-bleed illustration that fills the entire canvas edge to edge. Three worlds meet around a glowing golden lotus-shaped rune circle in the upper half: on the left, a young hero of Vietnamese legend in bronze-age armor riding a fiery iron horse, an iron bamboo staff raised, a bronze drum with a sun-star pattern glowing behind him; on the right, a monkey king in golden armor with a red cape, standing on a swirling cloud and spinning a long red-and-gold staff; in the center front, a fairy godmother in flowing blue robes with silver hair raising a glittering wand, a pumpkin carriage and a glass slipper sparkling at her feet. A coiling golden dragon of the sea and a soaring phoenix-like bird circle above them; drifting lotus petals, stardust and sparks. Deep teal and indigo night sky over misty mountains and a distant fairy-tale castle, warm gold and vermilion accents. Keep every character and the brightest detail in the upper 55% of the image; let the lower part fade into dark teal mist with no important detail. The painting continues all the way to every edge: no white background, no margin, no outline, no packaging, no wrapper, no crimped or torn edges, no seams, no vignette border. Painterly fantasy trading card illustration, match the painting style of the attached images, vertical portrait composition close to 5:7. No text, no letters, no logo, no title, no numbers, no border, no frame, no watermark.
```

**Ghi chú:** Lần đầu đạt. Gemini vẽ thêm mũ lông chim cho người hùng Lạc Hồng và để trống đồng treo trên gậy; giữ vì hợp với phe.

## Đã thay

Chưa có.
