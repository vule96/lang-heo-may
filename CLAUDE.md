# Làng Heo May: ghi chú bàn giao

Game nông trại 2D cho Windows, tiếng Việt, lối chơi theo Harvest Moon: Back to Nature (PS1) và Friends of Mineral Town (GBA). Go + Ebitengine, ra một file .exe. Bản hiện tại: 1.0, ngày 28/12/2026, đủ năm chặng đầu.

Có 41 loại cây trồng, 48 loại cá, 74 món ăn, 97 nhân vật, 7 cô gái cưới được, 20 lễ hội, 34 chuyện bất ngờ, 9 kết cục. Đọc `README.md` để biết cấu trúc và cách thêm nội dung, `THIETKE.txt` để biết luật chơi chi tiết.

## Chủ dự án đã chốt

- Trao đổi bằng tiếng Việt, ngắn gọn, gọi là "anh". Commit message viết bằng tiếng Anh.
- **Không tự làm tính năng mới khi chưa chốt.** Thiết kế trước, anh duyệt, rồi mới viết code.
- Không force-push.
- Tên, nhân vật, bản đồ, lời thoại, hình, nhạc đều tự nghĩ, không lấy của Harvest Moon hay game nào khác. Mượn ý về lối chơi thì được.
- Không dùng lại giao diện của Chiếu Hết và Giáp Chiến.
- Giao diện: hình pixel kiểu máy GBA, góc nhìn rộng 40 × 22 ô, bố cục cân bằng, khung tre, bảng tên lá chuối.
- **Càng nhiều nhân vật càng tốt, và ai cũng phải khác nhau:** khuôn mặt, vóc dáng, tuổi, tính tình và cả nét biểu cảm. Bản đầu mặt giống nhau đã bị chê.
- Bản nào của game gốc nhiều tính năng hơn thì theo bản đó; được thêm tính năng hợp với game.
- Không tự bỏ tính năng nào. Buộc phải làm gọn thì nói rõ.
- Một file .exe, bấm đúp là chơi, không cần mạng, không phải cài thêm gì.
- **Bản sau phải mở được file lưu của mọi bản trước.**
- Chơi được bằng bàn phím, chuột, tay cầm. Chỉ cách chơi ít chữ, ngay trong mấy ngày đầu.
- Mượt 60 khung hình/giây trên máy anh (i5-14600KF, RTX 5060 Ti).
- Giao game bằng file `.zip`: app của anh không tải thẳng `.exe` được. Mỗi gói lớn kèm một video ngắn có tiếng.
- **Hỏi trước khi chạy thử trên máy Windows của anh.** Cái gì chưa thử được thì nói thẳng.
- Code theo tinh thần [ponytail](https://github.com/dietrichgebert/ponytail): ít nhất mà đủ, rõ ràng, chạy nhanh; nội dung để trong `data/`. Chú thích trong code đang viết tiếng Anh, chỉ nói vì sao; giữ một kiểu.

## Trước khi báo xong

1. `gofmt -l cmd internal`, `go vet ./...`, `go test ./...` (4 đến 5 phút trên máy 2 nhân).
2. Sửa giá, thưởng hay sức lao động: cho máy chơi 3 năm với 4 hạt giống, `go run ./cmd/xuong choi ngay=360 luong=4 seed=1 tho=1`. Mốc bản 1.0: gửi bán 417 đến 639 nghìn xu trong 3 năm, cả năm đầu trong tay chỉ 2 đến 5 nghìn.
3. Sửa hình hay bảng: **tự xem ảnh** bằng `cmd/xuong` (`anh`, `luoi`, `canh`). Bài thử không biết hình xấu hay đẹp, cũng không biết con số trên bảng có nghĩa hay không.
4. Trước khi giao: đóng .exe rồi chơi bằng phím thật trong Wine, `tools/wine.sh`. Một phím Enter ở màn đầu là "Chơi tiếp".
5. Giao bản mới thì thêm một file lưu của bản đó vào `internal/bot/testdata`; `TestOldSaves` tự mở và chơi tiếp 60 ngày.
6. Cập nhật file này: bản hiện tại, việc đã xong, việc tiếp theo. Đẩy lên sau mỗi phần nhỏ, vì chủ dự án làm tiếp ở nhiều chat và nhiều tài khoản khác nhau.

## Các bẫy đã gặp

- **Vài mã nhân vật có gạch dưới ở cuối** (`thu_`, `song_`, `do_`, `tam_`): gõ thiếu thì trỏ sang thứ khác.
- **`State.Count` chứa cả số lần lẫn số ngày.** `su_kien` là *ngày* của chuyện gần nhất, `chuyen_ngay:` cũng là ngày; số lần gặp là `chuyen_lan:`. Bảng tổng kết từng in nhầm.
- **Trường mới trong file lưu:** file cũ sẽ mở ra giá trị 0. Cần điền lại thì làm như `recall` trong `internal/sim/album.go`.
- **Kiếm tiền vô hạn:** món nấu chỉ từ đồ mua ở tạp hóa phải bán lỗ; cây ăn quả ba ngày mới ra một đợt.
- **Đồ ăn** chỉ hồi đủ sức tới 220 mỗi ngày (`sim.Full`).
- **Ngày hội** trời luôn đẹp, tiệm nghỉ trong giờ hội, không có chuyện bất ngờ. Mùng 1 Tết tiệm đóng cửa: bài thử mua bán đừng bắt đầu ngày 1.
- **Chữ:** font tự vẽ (`art/lib/pixfont.py`), thiếu ký tự thì hiện "?". `TestScreens` bắt lỗi này.
- **Thêm người:** bảng hình và chân dung phải vẽ lại, nhìn cả bảng để chắc là không giống ai.
- **Vẽ lại hình:** trong `art/` chạy `ban_do.py`, `phong.py`, `xuat.py` theo thứ tự.
- **`go.mod` có `replace`** trỏ golang.org/x sang GitHub vì nơi làm việc của Claude chặn proxy của Go. Ở đó cần thêm `GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod`.

## Chưa kiểm được

- Chưa ai chơi thử bản 1.0 trên Windows thật: độ mượt, tay cầm thật, nghe nhạc bằng tai. Mới thử bằng Wine và máy tự chơi.
- Độ vui, nhịp chơi, chỗ gây chán: chưa có người thật nào đánh giá.

## Vì sao cần nội dung mới

Sau ba năm game chơi được vô hạn nhưng gần như chỉ còn lặp. Máy chơi 6 năm (hạt giống 2, thói quen cũ, trồng 4 loại cây) gặp số thứ mới mỗi năm: 79, 6, 2, 5, 0, 1. Đo lại bằng `python3 tools/thu_moi.py 6 2`.

- Thiếu nhất là **thoại**: mỗi người chỉ chừng 16 câu riêng.
- Lễ hội năm nào cũng y hệt.
- Chuyện bất ngờ còn dư: sau 6 năm máy mới gặp 19 trên 34.

## Việc tiếp theo

Chủ dự án đã đồng ý các ý và thứ tự dưới đây (28/12/2026), nhưng **chưa có thiết kế nào được duyệt**, đừng viết code trước.

1. **Anh chơi thử bản 1.0**, ghi lại lúc chán, chỗ kẹt, nhân vật nhạt.
2. **Bản 1.1:** sửa theo góp ý.
3. **Thiết kế gói 1 trên giấy**, anh duyệt.
4. **Bản 1.2, "mỗi năm một khác":**
   - Thêm nhiều thoại cho những người đang có, trước khi thêm người mới.
   - *Năm có tính nết:* đầu năm cụ già xem trời, ra năm hạn, năm lụt hay năm được mùa; giá, thời tiết, chuyện xảy ra lệch theo.
   - *Hương ước:* cuối năm làng bỏ phiếu một lệ mới, áp dụng cả năm sau (cấm chặt rừng, họp chợ hai phiên).
   - *Hội đổi đề:* rối nước, hội hát, đề thi khác nhau theo năm.
   - *Bia đá cổ:* mỗi năm tìm được một mảnh, ghép dần thành chuyện của ông nội.
   - Đạt khi năm 4 đến 6 vẫn có nhiều thứ mới, đo bằng `tools/thu_moi.py`.
5. **Bản 2.0, chương hai, năm 4 đến 6:** con lớn, có người cưới, người dọn đi; học nghề với nghệ nhân (gốm, nhuộm chàm, đan lát, rối nước); làng bên làm đối thủ kéo co, đua thuyền.
6. **Bản 3.0, năm 7 đến 10:** mùa nước nổi (vài năm một lần ruộng ngập mười ngày, đi xuồng); gia phả, con nối nghiệp chơi tiếp đời sau.

Ý phụ đã nêu, chưa chốt: ghe buôn từ miền biển và miền núi, chợ phiên lên cấp, lai màu lông vật nuôi, tách `data/` ra ngoài .exe để sửa bằng Notepad.

## Bản đã giao

- 1.0 (28/12/2026): giao trong chat, file `Lang Heo May.zip`, chưa có trên trang Releases.
- Repo: https://github.com/vule96/lang-heo-may. Thư mục trên máy anh: `C:\Projects\Games\lang-heo-may`.
- Giữ đúng tên `Lang-Heo-May-Windows.zip` trong workflow: link tải ở README trỏ thẳng vào tên này.
- **Giữ nguyên** thư mục lưu `%AppData%\LangHeoMay`: đổi là người chơi mất nông trại.
