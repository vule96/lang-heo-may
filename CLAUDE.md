# Làng Heo May: ghi chú bàn giao

Game nông trại 2D cho Windows, tiếng Việt, lối chơi theo Harvest Moon: Back to Nature (PS1) và Friends of Mineral Town (GBA). Go + Ebitengine, đóng thành bộ cài. Bản hiện tại: **1.0.1**, ngày 28/12/2026, đủ năm chặng trong thiết kế đầu.

Đọc theo thứ tự: file này, rồi `README.md` (cách chơi, cấu trúc thư mục, thêm nội dung, muốn sửa gì thì vào đâu, lệnh của xưởng), rồi `THIETKE.txt` khi cần luật chơi chi tiết. Đầu mỗi file trong `internal/`, `art/`, `data/*.txt` có vài dòng nói nó làm gì.

## Chủ dự án đã chốt

- Trao đổi bằng tiếng Việt, ngắn gọn, gọi là "anh". Commit message viết bằng tiếng Anh.
- **Không tự làm tính năng mới khi chưa chốt.** Thiết kế trước, anh duyệt, rồi mới viết code. Sửa lỗi thì làm luôn.
- Không force-push.
- Tên, nhân vật, bản đồ, lời thoại, hình, nhạc đều tự nghĩ, không lấy của Harvest Moon hay game nào khác. Mượn ý về lối chơi thì được.
- Không dùng lại giao diện của Chiếu Hết và Giáp Chiến (bàn học gỗ, giấy vở, bảng gỗ chữ sứ, thú bông lông xù).
- Giao diện: hình pixel kiểu máy GBA, góc nhìn rộng 40 × 22 ô, bố cục cân bằng, khung tre, bảng tên lá chuối.
- **Càng nhiều nhân vật càng tốt, và ai cũng phải khác nhau:** khuôn mặt, vóc dáng, tuổi, tính tình và cả nét biểu cảm. Bản đầu mặt giống nhau đã bị chê.
- Bản nào của game gốc nhiều tính năng hơn thì theo bản đó; được thêm tính năng hợp với game.
- Không tự bỏ tính năng nào. Buộc phải làm gọn thì nói rõ.
- Chơi không cần mạng, không phải cài thêm gì. Mượt 60 khung hình/giây trên máy anh (i5-14600KF, RTX 5060 Ti).
- **Bản sau phải mở được file lưu của mọi bản trước.**
- Chơi được bằng bàn phím, chuột, tay cầm. Chỉ cách chơi ít chữ, ngay trong mấy ngày đầu.
- Giao game bằng `.zip` có bộ cài bên trong, y như Chiếu Hết và Giáp Chiến: app của anh không tải thẳng `.exe` được. Mỗi gói lớn kèm một video ngắn có tiếng.
- **Thứ mới phải tới một cách tự nhiên**, không gượng ép: tự nó xảy ra, hoặc có người, có chuyện dẫn tới, như những gì game đang làm. Cách kiểm ở mục "Đưa ý mới vào cho tự nhiên".
- **Hỏi trước khi chạy thử trên máy Windows của anh.** Cái gì chưa thử được thì nói thẳng.
- Code theo tinh thần [ponytail](https://github.com/dietrichgebert/ponytail): ít nhất mà đủ, rõ ràng, chạy nhanh; nội dung để trong `data/`. Chú thích trong code viết tiếng Anh, chỉ nói vì sao; giữ một kiểu.

## Dùng effort nào cũng vậy

Anh đổi effort theo việc và đã nói thẳng: chất lượng tụt khi hạ effort là không chấp nhận được. Mấy điều dưới đây là chỗ từng bị tụt.

- **Có bản mẫu thì mở ra so từng mục.** README, bộ cài, workflow, trang GitHub đều có mẫu ở hai repo [giap-chien](https://github.com/vule96/giap-chien) và [chieu-het](https://github.com/vule96/chieu-het). Đọc hết rồi mới viết, viết xong đối chiếu lại; lướt qua rồi báo xong là anh phát hiện ngay.
- **Câu nào viết ra cũng phải soi lại với code hay dữ liệu.** Bản README đầu ghi sai giờ mở cửa tạp hóa, sai việc dụng cụ thường làm được.
- **Thử đủ mọi thứ cùng loại, không thử một cái đại diện.** Bản 1.0 thử tán tỉnh với một cô, thành ra không ai biết Thư kẹt ở 3 tim. Giờ `TestEveryGirlCanBeWon` đi hết bảy cô, `TestDoorsByMouse` bấm hết 105 cửa.
- Effort nên dùng: hỏi đáp, ghi ý tưởng: Medium. Thứ người khác nhìn vào hay dùng tới (README, thiết kế, lời thoại, hình, sửa lỗi): High. Viết cả một gói lớn: Extra. Việc Extra làm chưa tới, hoặc anh muốn giao hẳn không xem lại: Max.

## Luật chơi đã chọn

Anh không nói thì đã tự quyết theo hướng gần game gốc nhất. Đổi mấy số này là đổi nhịp cả game, đổi xong phải cho máy chơi lại ba năm.

- **Ngày:** 6:00 tới 2:00, trong nhà đồng hồ dừng. Ngủ trước 23:00 thì hồi đủ sức, mỗi giờ trễ hụt 15%. Ngất thì mất một phần mười tiền mặt, sáng dậy còn nửa sức ở phòng khám.
- **Khởi đầu:** 500 xu, túi 24 chỗ (8 chỗ cầm tay), năm dụng cụ, hai gói hạt củ cải. Đồ ăn chỉ hồi đủ sức tới 220 mỗi ngày (`sim.Full`), quá đó còn một phần tư.
- **Bán hàng:** thùng gửi lấy lúc 17:00, bỏ sau giờ đó thì tính lúc rạng sáng. Bốn hạng: 100, 125, 150, 200% giá.
- **Trời:** bảng `sky`, xuân 22% mưa, hạ 14% mưa và 6% bão, thu 20% mưa, đông 33% tuyết và 7% bão tuyết. Ba ngày đầu và mùng 1 mỗi mùa luôn nắng. Ngày hội không mưa không bão, mùa đông có thể có tuyết.
- **Tim:** 100 điểm một tim, tối đa 10. Chào 10, quà thích 70, quà thường 25, quà ghét −40, sinh nhật nhân ba. Lâu không nói chuyện thì cứ ba ngày mất 1 điểm.
- **Tán tỉnh:** cảnh ở 2, 4, 6, 8, 10 tim; chưa xem cảnh thì tim không lên tiếp. Tình địch bắt đầu từ ngày 20, cô càng thân với mình thì họ càng chậm, tới 8 tim là dừng; đủ 1000 thì sáu ngày sau họ cưới. Cầu hôn cần 10 tim, xem đủ cảnh, nhà cấp 3 và cơi trầu đỏ; cưới sau bảy ngày. Nàng Nguồn không có tình địch, thay vào đó đòi bảy việc.
- **Gia đình:** vợ vui buồn 0 tới 100, về nhà mẹ đẻ sau hai đêm ở mức 0, mười ngày sau quay lại. Có con khi cưới được 40 ngày, vợ vui từ 60, nhà cấp 4; tối đa hai con.
- **Dụng cụ:** đồng, bạc, vàng, huyền thiết: mỗi bậc 5 quặng và 1.000, 2.500, 5.000, 12.000 xu, chờ hai ngày.
- **Chuyện bất ngờ:** sau mỗi chuyện yên bốn ngày, rồi mỗi ngày 24%; hậu quả tới sau mười ngày. Không xảy ra vào ngày hội, ngày bão, ngày cưới.
- **Ngày hội:** tiệm nghỉ từ nửa tiếng trước hội tới hết hội. Mùng 1 Tết vì vậy coi như đóng cửa cả ngày.
- **Ba năm:** thu nhập 450.000 xu là đầy điểm giàu (`sim.Rich`); tám mặt chấm trong `internal/sim/verdict.go`. Từ năm 3, năm nào cuối năm cũng họp.

## Trước khi báo xong

1. `gofmt -l cmd internal`, `go vet ./...`, `GOOS=windows go vet ./cmd/heomay`, `go test ./...` (4 đến 5 phút trên máy 2 nhân).
2. Sửa giá, thưởng hay sức lao động: cho máy chơi 3 năm với 4 hạt giống, `go run ./cmd/xuong choi ngay=360 luong=4 seed=1 tho=1`. Mốc bản 1.0: gửi bán 417 đến 639 nghìn xu trong 3 năm, cả năm đầu trong tay chỉ 2 đến 5 nghìn.
3. Sửa hình hay bảng: **tự xem ảnh** bằng `cmd/xuong` (`anh`, `luoi`, `canh`). Bài thử không biết hình xấu hay đẹp, cũng không biết con số trên bảng có nghĩa hay không.
4. Trước khi giao: `sh app/build.sh`, rồi chơi bằng phím và chuột thật trong Wine với `tools/wine.sh`. Một phím Enter ở màn đầu là "Chơi tiếp" khi đã có file lưu.
5. Sửa `app/`: thử đủ vòng cài, cài đè lúc game đang mở, chơi, gỡ, xem file lưu còn không. NSIS là chương trình 32-bit nên Wine cần `wine32`.
6. File lưu có thêm trường mới thì bỏ một file lưu của bản vừa giao vào `internal/bot/testdata`; `TestOldSaves` tự mở và chơi tiếp 60 ngày.
7. Cập nhật file này, `docs/ban-moi.md`, và ba tấm ảnh trong `docs/` nếu hình đổi (`art/gioi_thieu.py`). Đẩy lên sau mỗi phần nhỏ, vì chủ dự án làm tiếp ở nhiều chat và nhiều tài khoản khác nhau.

## Các bẫy đã gặp

- **Mã có gạch dưới ở cuối** (`thu_`, `song_`, `do_`, `tam_`, `mo_`...) là tên người trùng với một từ đã dùng cho việc khác: `thu` là mùa thu, `song` là sông. Ghép tên cảnh thì gọi `Person.Scene`, đừng tự nối chuỗi: nối tay ra `thu__2` là lỗi đã làm Thư kẹt ở 3 tim. `data` giờ báo ngay khi cô nào thiếu cảnh.
- **Bấm chuột đi đường khác với phím:** phím làm với thứ ngay trước mặt, chuột đi qua hàm `click` trong `scene/play.go`. Thêm thứ gì bấm được bằng phím thì thử cả bằng chuột; bản 1.0 không vào nhà, không quăng câu được bằng chuột vì quên chỗ này.
- **Bộ gõ tiếng Việt** (UniKey, EVKey) nuốt phím thật rồi gửi Backspace và chữ có dấu, nên W bấm một mình hay E bấm hai lần không tới game. `internal/telex` đoán lại phím đó. Đừng dùng Backspace làm phím tắt.
- **`State.Count` chứa cả số lần lẫn số ngày.** `su_kien`, `chuyen_ngay:`, `cuoi:`, `canh:` là *ngày cộng 1*; số lần gặp chuyện là `chuyen_lan:`. Bảng tổng kết từng in nhầm ngày thành số lần.
- **Trường mới trong file lưu:** file cũ mở ra giá trị 0. Cần điền lại thì làm trong `Attach`, như `recall` ở `internal/sim/album.go`. `sim.Version` vẫn là 1 và chỉ nên tăng khi file mới thật sự không mở được bằng bản cũ: tăng là bản cũ từ chối file.
- **Kiếm tiền vô hạn:** món nấu chỉ từ đồ mua ở tạp hóa phải bán lỗ; cây ăn quả ba ngày mới ra một đợt.
- **Máy tự chơi báo lỗi chưa chắc là game lỗi.** Đổi một thứ nhỏ là mọi chuyện ngẫu nhiên xảy ra ngày khác, máy có thể vấp chuyện nó chưa biết xử (người ta nhờ vả trước khi bàn việc). Xem nó đang đứng trước cái gì rồi mới kết luận.
- **Mua bán trong bài thử** đừng bắt đầu ngày 1: Tết, tiệm đóng cửa.
- **Chữ:** font tự vẽ (`art/lib/pixfont.py`), thiếu ký tự thì hiện "?". `TestScreens` bắt lỗi này.
- **Thêm người:** bảng hình và chân dung phải vẽ lại, nhìn cả bảng (`art/ca_lang.py`) để chắc là không giống ai. **Đừng chạy lại `art/doi_mat.py`:** nó ghi đè nét mặt trong `dan_lang.json`.
- **Vẽ lại hình:** trong `art/` chạy `ban_do.py`, `phong.py`, `xuat.py` theo thứ tự, rồi `bo_cai.py` nếu muốn đổi tranh bộ cài.
- **`go.mod` có `replace`** trỏ golang.org/x sang GitHub vì nơi làm việc của Claude chặn proxy của Go. Ở đó cần thêm `GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod`.
- **`cmd/heomay` không chạy bài thử được khi không có màn hình** (Ebitengine đòi mở cửa sổ ngay khi nạp). Thứ gì cần thử thì để trong `internal/`.
- **Giữ nguyên** thư mục lưu `%AppData%\LangHeoMay` (đổi là mất nông trại), khóa gỡ cài `vn.vule.langheomay` (đổi là hiện hai mục trong Cài đặt Windows), và mutex `LangHeoMay.Running` ghi ở hai chỗ: `cmd/heomay/alone_windows.go`, `app/setup.nsi`.
- **Số phiên bản** chỉ ở một chỗ: `Version` trong `internal/scene/title.go`. Bộ cài, thông tin tệp exe và workflow đều đọc từ đó.

## Chưa kiểm được

- Chưa ai chơi thử trên Windows thật: độ mượt, tay cầm thật, nghe nhạc bằng tai, bộ cài. Mới thử bằng Wine và máy tự chơi.
- Khung hình đo ở máy chủ 2 nhân (28/12/2026): chuẩn bị một khung trung bình 1 đến 2 ms, chậm nhất 4,8 ms (60 khung hình/giây cho phép 16,7 ms), cỡ màn hình không ảnh hưởng. Trong Wine không có card đồ họa: 40 đến 49 khung hình/giây, nhịp game vẫn giữ 60. Số trên PC của anh thì chờ anh xem bằng Win + G.
- UniKey thật: mới thử với một chương trình giả làm đúng việc nuốt phím như UniKey, kiểu Telex. Kiểu VNI chưa hỗ trợ khi đang chơi.
- Workflow trên GitHub chưa chạy lần nào.
- **Lỗi nhỏ còn lại:** chơi bằng chuột vẫn phải bấm Esc để đóng bảng và mở Cài đặt.
- Độ vui, nhịp chơi, chỗ gây chán: chưa có người thật nào đánh giá.

## Đưa ý mới vào cho tự nhiên

Game đang dẫn dắt bằng mấy cách này, ý mới cứ theo đó mà làm:

- **Thấy dấu trước, gặp sau.** Dòng `tin` trong `data/bat_ngo` chỉ gợi hướng, không nói ra là gì: "Phía sân đình có tiếng rao lạ, vừa to vừa ngọt."
- **Người làng đem tới, vì việc của chính họ.** Thông có lứa chó con đang tìm nhà nên mới hỏi mình nhận không; dựng xong chuồng ngựa thì anh ấy mới nhắc tới ngựa con (`keeper` trong `scene/pets.go`).
- **Mở ra nhờ việc mình đã làm.** Dựng lại cầu, đình, bến thì có vùng mới, rồi mới có người mới về làng (`khi` trong `data/dan_lang.json`).
- **Đúng lúc đúng chỗ.** Mùa, trời, độ thân, thứ đang có trong nhà: điều kiện liệt kê ở đầu `data/bat_ngo/troi_dat.txt`.
- **Có hậu quả tới sau** (`sau 6 gia_tang.het`), và **làng nhớ, nhắc lại** (`data/loi_thoai/chuyen_la.txt`, `chuyen_lang.txt`).

Trước khi nhận một ý, trả lời được cả sáu câu:

1. Một làng quê như Heo May có chuyện đó thật không?
2. Ai đem nó tới, và vì sao lại là lúc này?
3. Trước đó mình nghe hay thấy dấu hiệu gì?
4. Bỏ qua có được không? Game không bắt ai phải theo.
5. Xong rồi làng khác đi chỗ nào, ai nhắc lại?
6. Dùng lại được bảng tin, chợ phiên, sổ, lễ hội đang có không? Cần bảng mới, nút mới thì phải có lý do.

Kẹt câu nào thì đổi cách đưa vào, vẫn kẹt thì bỏ ý đó và nói với anh. Không bật bảng báo "tính năng mới", không cho nhiều thứ mới mở ra cùng một lúc.

## Ý học từ game khác: anh đã chọn

Chiều 28/12/2026 anh chọn **mọi ý cỡ vừa và nhỏ** trong danh sách "học từ các game khác", trừ ý đầu tiên (effort lớn), với điều kiện phải tự nhiên như mục trên.

**Danh sách gốc nằm trong chat cũ, chưa có trong file này.** Anh sẽ dán vào chat mới. Việc đầu tiên là chép nguyên văn vào mục này rồi commit. Chưa thấy danh sách thì hỏi anh, đừng đoán.

Ba ý phụ đã ghi lại từ sáng cùng ngày, đối chiếu với danh sách của anh rồi mới dùng. Cách dẫn dắt kèm theo mới là gợi ý, anh chưa duyệt:

- **Lai màu lông vật nuôi.** Hiện con non hai phần ba theo màu mẹ, còn lại ra một màu bất kỳ trong các màu đang có; trứng nở màu ngẫu nhiên; chưa có màu nào phải lai mới có (`internal/sim/herd.go`). Gợi ý: một sáng có con bê màu chưa ai thấy bao giờ, ông Nghé qua xem rồi đoán già đoán non; từ đó mình mới biết chuyện này có thể xảy ra và để ý chọn con giống.
- **Chợ phiên lên cấp.** Hiện chợ thứ Bảy có ba sạp cố định và sạp của mình. Gợi ý: mình bán đều thì khách đồn nhau tới, có người xin dọn thêm sạp, sân chật, cô bác than, rồi làng mới bàn nới chợ.
- **Ghe buôn từ miền biển và miền núi.** Gợi ý: chỉ có sau khi bến được dựng lại; trước đó vài hôm ông Chài kể thấy ghe lạ ngoài cửa sông; ghe đi theo mùa, lỡ chuyến này thì chờ chuyến sau.

Cách làm:

1. Mỗi ý viết nửa trang thiết kế: chuyện diễn ra thế nào, sáu câu trả lời ở trên, dùng lại phần nào của game, đổi gì trong file lưu, effort nên dùng.
2. Anh duyệt từng ý. Ý nhỏ làm trước, ý vừa sau; xong hẳn một ý mới sang ý khác.
3. Làm trước hay ghép vào bản 1.2 thì hỏi anh.

## Vì sao cần nội dung mới

Sau ba năm game chơi được vô hạn nhưng gần như chỉ còn lặp. Máy chơi 6 năm (hạt giống 2, thói quen cũ, trồng 4 loại cây) gặp số thứ mới mỗi năm: 79, 6, 2, 5, 0, 1. Đo lại bằng `python3 tools/thu_moi.py 6 2`.

- Thiếu nhất là **thoại**: mỗi người chỉ chừng 16 câu riêng.
- Lễ hội năm nào cũng y hệt.
- Chuyện bất ngờ còn dư: sau 6 năm máy mới gặp 19 trên 34.

## Việc tiếp theo

Chủ dự án đã đồng ý các ý và thứ tự dưới đây (28/12/2026), nhưng **chưa có thiết kế nào được duyệt**, đừng viết code trước.

1. **Anh chơi thử bản 1.0.1**, ghi lại lúc chán, chỗ kẹt, nhân vật nhạt.
2. **Bản 1.1:** sửa theo góp ý.
3. **Thiết kế trên giấy** (effort High), anh duyệt: các ý ở mục "Ý học từ game khác" và gói 1 dưới đây. Hai phần này làm cái nào trước thì hỏi anh.
4. **Bản 1.2, "mỗi năm một khác":**
   - Thêm nhiều thoại cho những người đang có, trước khi thêm người mới.
   - *Năm có tính nết:* đầu năm cụ già xem trời, ra năm hạn, năm lụt hay năm được mùa; giá, thời tiết, chuyện xảy ra lệch theo.
   - *Hương ước:* cuối năm làng bỏ phiếu một lệ mới, áp dụng cả năm sau (cấm chặt rừng, họp chợ hai phiên).
   - *Hội đổi đề:* rối nước, hội hát, đề thi khác nhau theo năm.
   - *Bia đá cổ:* mỗi năm tìm được một mảnh, ghép dần thành chuyện của ông nội.
   - Đạt khi năm 4 đến 6 vẫn có nhiều thứ mới, đo bằng `tools/thu_moi.py`.
5. **Bản 2.0, chương hai, năm 4 đến 6:** con lớn, có người cưới, người dọn đi; học nghề với nghệ nhân (gốm, nhuộm chàm, đan lát, rối nước); làng bên làm đối thủ kéo co, đua thuyền.
6. **Bản 3.0, năm 7 đến 10:** mùa nước nổi (vài năm một lần ruộng ngập mười ngày, đi xuồng); gia phả, con nối nghiệp chơi tiếp đời sau.

Ý phụ đã nêu, chưa chốt: tách `data/` ra ngoài .exe để sửa bằng Notepad.

## Bản đã giao

- 1.0 (28/12/2026): một file .exe trong zip, giao trong chat. Lỗi nặng: không cưới được Thư, chơi bằng chuột không vào nhà được, bật UniKey thì mất phím.
- 1.0.1 (28/12/2026): sửa các lỗi trên, có bộ cài. Giao trong chat, chưa có trên trang Releases.
- Repo: https://github.com/vule96/lang-heo-may. Trên máy anh nên để ở `C:\Projects\Games\lang-heo-may`, cùng chỗ với hai game kia. Ra bản mới: xem mục "Ra bản mới bằng GitHub Actions" trong README.
- Giữ đúng tên `Lang-Heo-May-Windows.zip`: link tải ở README trỏ thẳng vào tên này.
