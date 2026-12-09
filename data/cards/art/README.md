# Kho prompt ảnh lá bài

Thư mục này lưu **cách mỗi ảnh lá bài được vẽ**: prompt, công cụ, ngày vẽ, ảnh tham chiếu và ghi chú. Mục đích là sau này vẽ lại hoặc chỉnh một lá mà không phải nhớ lại từ đầu.

- Mỗi lá có ảnh thì có một file `<card_id>.md`, ví dụ `goblin_scout.md`. Mẫu cho lá mới nằm ở `_template.md`.
- Ảnh bao gói trong shop cũng ghi ở đây, tên `pack_<pack_id>.md` (ví dụ `pack_bas_booster.md`), ảnh là `data/cards/images/pack_<pack_id>.webp`, khai báo bằng `image:` trong `data/packs/<pack_id>.yaml`.
- Ảnh game đang dùng vẫn ở `data/cards/images/`, và được khai báo trong YAML của lá: `image:` dưới bản in trong `printings:`. Thư mục này **không** chứa file ảnh.
- **Chỉ giữ prompt, không giữ ảnh cũ.** Khi vẽ lại một ảnh:
  - ghi đè file trong `images/`, rồi chạy `make thumbs`;
  - chuyển mục cũ trong file `.md` xuống phần "Đã thay", kèm lý do thay;
  - viết mục mới ở trên.

  Git vẫn còn ảnh cũ trong lịch sử nếu cần xem lại.
- Loader chỉ đọc `data/cards/*.yaml`, nên file `.md` ở đây không ảnh hưởng đến game.

## Luật chung cho mọi prompt

- **Viết prompt bằng tiếng Anh**, vì Gemini vẽ ổn định hơn.
- **Tỉ lệ dọc 3:4.** Mặt lá bài là 63:88 và tự cắt phần dư. Để nhân vật ở giữa, rõ dáng, chiếm phần lớn khung.
- **Không chữ, không khung, không viền, không watermark.** Game tự vẽ khung, tên, chỉ số và độ hiếm. Prompt luôn kết thúc bằng câu: `No text, no letters, no border, no card frame, no watermark.`
- **Giấy phép:** ảnh phải do chủ dự án tự làm (kể cả tự tạo bằng AI) hoặc có giấy phép tự do.
  - Không dùng artwork của game có sẵn.
  - Prompt **không nêu tên họa sĩ, mangaka, bộ truyện hay tựa game** để bắt chước phong cách.
- **Vẽ lại theo phong cách khác** (ví dụ bản manga): đính kèm ảnh cũ vào Gemini cùng prompt, để nhân vật giữ dáng, trang phục và đạo cụ.

## Gắn ảnh vào game

1. Chuyển ảnh sang webp rồi lưu vào `data/cards/images/`:
   ```bash
   cwebp -q 88 input.png -o data/cards/images/<card_id>[_<style>].webp
   ```
   Tên file chỉ gồm tên, không có `/`. Đuôi được phép là `.png/.jpg/.jpeg/.webp`.
2. Trong YAML của lá, đặt `image:` dưới bản in muốn dùng ảnh đó. Đặt `image:` ở cấp lá sẽ báo lỗi.
   ```yaml
   printings:
     - style: normal
       image: goblin_scout.webp
   ```
3. Thêm hoặc cập nhật mục trong `data/cards/art/<card_id>.md`.
4. Chạy `make thumbs` (cần `cwebp` trong PATH) để tạo ảnh nhỏ `data/cards/images/thumbs/<tên>.webp` (rộng 256 px), rồi commit ảnh nhỏ cùng ảnh gốc. Lá trên bàn, trên tay và ô tra cứu dùng ảnh nhỏ; khung chi tiết dùng ảnh gốc. Khi vẽ lại hay xoá ảnh cũng chạy lại lệnh này: nó tạo lại ảnh nhỏ cũ hơn ảnh gốc và xoá ảnh nhỏ không còn ảnh gốc. `TestEveryArtHasThumb` báo lỗi khi thiếu hoặc thừa ảnh nhỏ.
5. Xem trước không cần vào game: story `Card / CardFace / Goblin Scout Art` trong Storybook (`make storybook`). Storybook đọc ảnh trực tiếp từ `data/cards/images/`.
