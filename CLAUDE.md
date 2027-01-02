# Làng Heo May: ghi chú bàn giao

Game nông trại 2D cho Windows và Mac, tiếng Việt, lối chơi theo Harvest Moon: Back to Nature (PS1) và Friends of Mineral Town (GBA). Go + Ebitengine, đóng thành bộ cài Windows và file .dmg cho Mac. Bản đã đăng: **1.4.4** (1/1/2027, đủ hai file), `main` là bản **1.4.6**. 1.3.0 (gói làng đẹp) không đăng riêng, nằm luôn trong 1.4.0. **Tới đây dừng: 2.0 chỉ bắt đầu sau khi anh xem lại.**

Đọc theo thứ tự: file này, rồi `README.md` (cách chơi, cấu trúc thư mục, thêm nội dung, muốn sửa gì thì vào đâu, lệnh của xưởng), rồi `docs/ke-hoach.md` (các bản sau, tới năm 10). `THIETKE.txt` để tra khi cần luật chơi chi tiết. Đầu mỗi file trong `internal/`, `art/`, `data/*.txt` có vài dòng nói nó làm gì.

## Chủ dự án đã chốt

- Trao đổi bằng tiếng Việt, ngắn gọn, gọi là "anh". Commit message viết bằng tiếng Anh.
- **Từ tối 28/12/2026 anh giao hẳn:** anh chưa chơi bản nào, muốn làm xong hết kế hoạch rồi mới chơi. Làm lần lượt 1.2 → 1.3 → 1.4 theo `docs/ke-hoach.md`; **xong 1.4 thì dừng, anh xem lại một lượt rồi mới sang 2.0** (anh dặn sáng 29/12/2026), tự quyết thiết kế, không dừng lại xin duyệt. Vẫn viết thiết kế nửa trang vào `docs/ke-hoach.md` trước khi viết code, trả lời đủ sáu câu, ghi rõ chỗ nào mình tự quyết. Không thêm tính năng ngoài kế hoạch. Vì không có người chơi thử, bài thử và máy tự chơi phải kỹ hơn.
- Muốn chơi lâu hơn ba năm: thêm nhiều năm, kèm nhiều nhân vật, hoạt động, chuyện bất ngờ để không lặp.
- Không force-push.
- Tên, nhân vật, bản đồ, lời thoại, hình, nhạc đều tự nghĩ, không lấy của Harvest Moon hay game nào khác. Mượn ý về lối chơi thì được.
- Không dùng lại giao diện của Chiếu Hết và Giáp Chiến (bàn học gỗ, giấy vở, bảng gỗ chữ sứ, thú bông lông xù).
- Giao diện: hình pixel kiểu máy GBA đời xưa anh chơi, nét và rõ; khung tre, bảng tên lá chuối, giờ ở góc trên. **Góc nhìn gần** (tối 28/12/2026, thay cho góc rộng 40 × 22 ô): người và vật to trong khung hình, chừng 20 × 11 ô, phím Z thì lùi ra. Bảy kiểu giao diện khác anh đã xem và bỏ.
- **Nhân vật cân đối, cao chừng hai đầu rưỡi, không làm đầu to.** Anh đã xem và chốt kiểu hình này sáng 29/12/2026: người mới vẽ đúng tỉ lệ và nét ấy, đừng đổi nữa. Bản đầu to trước đó anh đã chê. "Mỗi người mỗi nét": có đẹp có xấu, cao thấp, béo gầy, già trẻ. Bản đầu tiên mặt giống nhau cũng đã bị chê.
- **Con vật phải dễ thương**, nhất là bò.
- **Chăm từng trạng thái của người và vật**, tỉ mỉ tới cái nhỏ nhất: mệt thì mắt sụp, hết sức thì xanh mặt, lảo đảo một hai giây rồi mới ngất; vui, buồn, giận, giật mình cũng phải thấy được. Con vật thì tỏ bằng dáng, không bằng mặt.
- **Mặc định đi bộ, giữ Shift mới chạy.** Ai thích chạy luôn thì bật trong Cài đặt.
- **Càng nhiều nhân vật càng tốt, và ai cũng phải khác nhau:** khuôn mặt, vóc dáng, tuổi, tính tình và cả nét biểu cảm.
- Bản nào của game gốc nhiều tính năng hơn thì theo bản đó; được thêm tính năng hợp với game.
- Không tự bỏ tính năng nào. Buộc phải làm gọn thì nói rõ.
- Chơi không cần mạng, không phải cài thêm gì. Mượt 60 khung hình/giây trên máy anh (i5-14600KF, RTX 5060 Ti).
- **Bản sau phải mở được file lưu của mọi bản trước.**
- Chơi được bằng bàn phím, chuột, tay cầm. Chỉ cách chơi ít chữ, ngay trong mấy ngày đầu.
- Giao game bằng `.zip` có bộ cài bên trong, y như Chiếu Hết và Giáp Chiến: app của anh không tải thẳng `.exe` được. Mỗi gói lớn kèm một video ngắn có tiếng.
- **Xong mỗi phần thì dựng một clip ngắn có tiếng gửi anh** (anh dặn lại 28/12/2026), kể cả khi chưa ra bản mới. Quay bằng `cmd/xuong phim`, mỗi phần một file `cmd/xuong/film*.go`; xem lại từng cảnh trước khi gửi, không để lộ điều giữ kín. Xong cả một chương thì có trailer: `cmd/xuong trailer`, các cảnh ở `cmd/xuong/reels.go`, nhạc ở `cmd/xuong/trailer.txt` (mỗi đoạn dài đúng bằng một cảnh). Trailer là lá thư trả lời ông nội; người tí hon và người đi ghe chỉ hiện bóng, chuyện bất ngờ chỉ hiện thành ô vuông lớn.
- **Thứ mới phải tới một cách tự nhiên**, không gượng ép: tự nó xảy ra, hoặc có người, có chuyện dẫn tới, như những gì game đang làm. Cách kiểm ở mục "Đưa ý mới vào cho tự nhiên".
- **Mượn ý thì nghĩ rộng ra, đừng đóng khung.** Nói ít hiểu nhiều: game khác có một màu hiếm thì mình có cả một họ màu hiếm. Ý nào cũng phải mở được thêm và còn điều chưa ai đoán ra. Bốn câu tự hỏi ở `docs/ke-hoach.md`, nguyên tắc 5.
- **Điều bất ngờ thì giữ kín, kể cả với anh.** Màu lông hiếm có những màu nào, bao nhiêu, làm sao có: không nói ở đâu hết (chat, commit, README, lời giới thiệu, ảnh, video). Cách giữ ở `docs/ke-hoach.md`, mục "Giữ kín với anh".
- **Game chơi được cả trên Windows và Mac**, bản nào ra cũng có đủ hai file. Anh có MacBook Pro chip M4 để thử bản Mac.
- **Hỏi trước khi chạy thử trên máy của anh.** Cái gì chưa thử được thì nói thẳng.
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
- **Khởi đầu:** 500 xu, thể lực 150 (`sim.Fit`; 10 quả sao mai thêm 100, làm việc đều thêm tối đa 50), túi 24 chỗ (8 chỗ cầm tay), năm dụng cụ, hai gói hạt củ cải. Đồ ăn chỉ hồi đủ sức tới 220 mỗi ngày (`sim.Full`), quá đó còn một phần tư. Vung hụt không mất sức.
- **Bán hàng:** thùng gửi lấy lúc 17:00, bỏ sau giờ đó thì tính lúc rạng sáng. Bốn hạng: 100, 125, 150, 200% giá.
- **Trời:** bảng `sky`, xuân 22% mưa, hạ 14% mưa và 6% bão, thu 20% mưa, đông 33% tuyết và 7% bão tuyết. Ba ngày đầu và mùng 1 mỗi mùa luôn nắng. Ngày hội không mưa không bão, mùa đông có thể có tuyết.
- **Tim:** 100 điểm một tim, tối đa 10. Chào 10, quà thích 70, quà thường 25, quà ghét −40, sinh nhật nhân ba. Lâu không nói chuyện thì cứ ba ngày mất 1 điểm.
- **Tán tỉnh:** cảnh ở 2, 4, 6, 8, 10 tim; chưa xem cảnh thì tim không lên tiếp. Tình địch bắt đầu từ ngày 20, cô càng thân với mình thì họ càng chậm, tới 8 tim là dừng; đủ 1000 thì sáu ngày sau họ cưới. Cầu hôn cần 10 tim, xem đủ cảnh, nhà cấp 3 và cơi trầu đỏ; cưới sau bảy ngày. Nàng Nguồn không có tình địch, thay vào đó đòi bảy việc.
- **Gia đình:** vợ vui buồn 0 tới 100, về nhà mẹ đẻ sau hai đêm ở mức 0, mười ngày sau quay lại. Có con khi cưới được 40 ngày, vợ vui từ 60, nhà cấp 4; tối đa hai con.
- **Dụng cụ:** đồng, bạc, vàng, huyền thiết: mỗi bậc 5 quặng và 1.000, 2.500, 5.000, 12.000 xu, chờ hai ngày.
- **Chuyện bất ngờ:** sau mỗi chuyện yên bốn ngày, rồi mỗi ngày 24%; hậu quả tới sau mười ngày. Không xảy ra vào ngày hội, ngày bão, ngày cưới.
- **Ngày hội:** tiệm nghỉ từ nửa tiếng trước hội tới hết hội. Mùng 1 Tết vì vậy coi như đóng cửa cả ngày.
- **Hội mỗi năm một khác** (`sim/fair.go`): năm đầu y như cũ. Từ năm hai, sáu ngày trước hội mới chốt: 30% có khách, 20% có trục trặc, không bao giờ cả hai, trục trặc không ở hai hội liền nhau; đề chưa gặp tới trước, không trùng năm ngoái. Hội tự phát báo trước bốn ngày, cách nhau ít nhất 24 ngày, mỗi hội một lần trong đời.
- **Chợ phiên** (`sim/bazaar.go`): phiên tới chốt từ Chủ nhật. Một nửa số phiên có nét riêng, cùng một nét cách nhau ít nhất 60 ngày. Sạp hàng xóm: hai tấm chiếu ở sân đình, bốn lều ở bãi chợ mới. Mỗi phiên một hai người cần đúng một món (bãi mới thêm một), trả thêm 35%, mỗi tin cách nhau 100 ngày. Nhóm hàng nào chiếm 45% tiền bán mấy phiên gần đây (tuần sau còn tính 80%) thì chợ nghiêng về nhóm ấy; bảng tên sơn lại sau ba phiên lệch. Cùng một món bán lại trong buổi thì mỗi lần khách trả bớt 7%, thấp nhất còn 60%.
- **Ghe buôn** (`sim/voyage.go`): xong bến tàu lớn mới có. Mỗi lúc một chuyến theo sông (thỉnh thoảng hai) và một chuyến đường núi; nghỉ 4 tới 8 ngày rồi chuyến sau, đậu 2 tới 3 ngày. Miền mới cách nhau ít nhất 24 ngày, và chỉ mở khi mình đã gặp người của miền trước. Trong các chuyến quen: 14% trễ hẹn, 10% kẹt gió, 12% chở nhầm hàng, 14% hai ghe cùng lúc. Gửi một món thì 7 tới 14 ngày sau khi ghe đi có hồi âm, kèm hàng trị giá từ 1,35 lần giá bán món ấy, món miền đó quý thì thêm một phần tư. Mỗi chuyến nhiều nhất một cảnh truyện.
- **Năm có tính nết** (`sim/year.go`): từ năm 2, mỗi năm ba nét (trời, đất, người) bốc từ `data/nam/tinh_net.txt`, không nét nào lặp năm liền trước, nét chưa gặp nặng hơn. Mọi con số khác của game chỉ hỏi qua `State.Pct` (phần trăm) và `State.Sum` (cộng thêm); tên con số gõ sai thì `data` báo ngay lúc nạp. Mỗi cụ đoán trật 20%.
- **Hương ước:** từ buổi họp cuối năm 3, hai người xin hai lệ, tối đa ba lệ cùng lúc, chọn trong tám ngày cuối đông. Đang có ba lệ mà bầu thêm thì lệ cũ nhất thành thói quen, ra khỏi sổ. Phạm lệ thì được hỏi lại một lần trong ngày; vẫn làm thì người xin lệ bớt thân 15 điểm, lần đầu còn có mảnh giấy sáng hôm sau.
- **Bia đá cổ:** mảnh đầu từ năm 2, các mảnh cách nhau ít nhất 70 ngày, thường xong trong năm 5 hay năm 6. Còn một mảnh để dành cho 2.0. Đừng kể nội dung với anh.
- **Ba năm:** thu nhập 450.000 xu là đầy điểm giàu (`sim.Rich`); tám mặt chấm trong `internal/sim/verdict.go`. Từ năm 3, năm nào cuối năm cũng họp.

## Trước khi báo xong

1. `gofmt -l cmd internal`, `go vet ./...`, `GOOS=windows go vet ./cmd/heomay`, `go test ./...` (4 đến 5 phút trên máy 2 nhân).
2. Sửa giá, thưởng hay sức lao động: cho máy chơi 3 năm với 4 hạt giống, `go run ./cmd/xuong choi ngay=360 luong=4 seed=1 tho=1`. Mốc bản 1.0: gửi bán 417 đến 639 nghìn xu trong 3 năm, cả năm đầu trong tay chỉ 2 đến 5 nghìn. Bản 1.3.0: 489 đến 814 nghìn, vì làng gần lại nên đỡ mất giờ đi bộ. Bản 1.4.0: 502 đến 732 nghìn, năm tốt năm xấu kéo nhau.
3. Sửa hình hay bảng: **tự xem ảnh** bằng `cmd/xuong` (`anh`, `luoi`, `canh`). Bài thử không biết hình xấu hay đẹp, cũng không biết con số trên bảng có nghĩa hay không.
4. Trước khi giao: `sh app/build.sh`, rồi chơi bằng phím và chuột thật trong Wine với `tools/wine.sh`. Một phím Enter ở màn đầu là "Chơi tiếp" khi đã có file lưu. **Rồi nghe bằng `tools/nghe.sh game.exe`:** nó thu tiếng ra loa, so với nhạc gốc và nói ĐÚNG hay HỎNG.
5. Sửa `app/build.sh`, `app/setup.nsi`: thử đủ vòng cài, cài đè lúc game đang mở, chơi, gỡ, xem file lưu còn không. NSIS là chương trình 32-bit nên Wine cần `wine32`.
6. File lưu có thêm trường mới thì bỏ một file lưu của bản vừa giao vào `internal/bot/testdata`; `TestOldSaves` tự mở và chơi tiếp 60 ngày.
7. Cập nhật file này, `docs/ban-moi.md`, và ba tấm ảnh trong `docs/` nếu hình đổi (`art/gioi_thieu.py`). Đẩy lên sau mỗi phần nhỏ, vì chủ dự án làm tiếp ở nhiều chat và nhiều tài khoản khác nhau.

## Các bẫy đã gặp

- **Chỗ ghép với máy thật (loa, tay cầm, cửa sổ) nằm ở `cmd/heomay`, không bài thử nào chạm tới.** Bản 1.0.1 rè to hết cỡ trên mọi máy vì `mix` ra số thực 32-bit mà đưa vào `NewPlayer` (loại 16-bit) thay vì `NewPlayerF32`. Chỗ thử không có loa nên không ai nghe thấy. Sửa gì ở đó thì phải thử bằng bản đã đóng gói, và cái gì chưa thử được thì nói thẳng với anh.
- **Mã có gạch dưới ở cuối** (`thu_`, `song_`, `do_`, `tam_`, `mo_`...) là tên người trùng với một từ đã dùng cho việc khác: `thu` là mùa thu, `song` là sông. Ghép tên cảnh thì gọi `Person.Scene`, đừng tự nối chuỗi: nối tay ra `thu__2` là lỗi đã làm Thư kẹt ở 3 tim. `data` giờ báo ngay khi cô nào thiếu cảnh.
- **Bấm chuột đi đường khác với phím:** phím làm với thứ ngay trước mặt, chuột đi qua hàm `click` trong `scene/play.go`. Thêm thứ gì bấm được bằng phím thì thử cả bằng chuột; bản 1.0 không vào nhà, không quăng câu được bằng chuột vì quên chỗ này.
- **Hình vẽ lại to ra thì chỗ bấm chuột phải to theo.** Bản 1.3.0 vẽ giếng, giường, bảng tin cao gấp đôi mà chỗ bấm vẫn ở dưới chân: bấm vào giữa cái giường thì người đi vòng ra sau. Giờ bấm trúng hình là được: `spotAt`, `target` trong `scene/play.go`, `thing` trong `scene/village.go`. `TestThingsByMouse` bấm chân, giữa và đỉnh của mọi thứ dùng được trên mọi bản đồ, `TestFieldByMouse` bấm tảng đá, tán cây ăn quả, `TestStandsByMouse` bấm sạp chợ, `TestSheetsByMouse` đóng mọi bảng chỉ bằng chuột và bắt lỗi danh sách dài tràn khỏi khung. Phím vẽ bằng `Pen.Key` thì tự bấm chuột được.
- **Danh sách dài ra theo từng bản** (người 97 lên 119, chuyện 34 lên 87) thì trang sổ vẽ sẵn bị tràn mà không bài thử nào kêu. Thêm nhiều người, nhiều chuyện, nhiều món thì mở sổ của một nông trại đã chơi lâu ra xem: `xuong anh a.png tu=thu_muc o=1 scene=folk` (rồi `album:6`, `family`, `smith:0`...).
- **Bộ gõ tiếng Việt** (UniKey, EVKey) nuốt phím thật rồi gửi Backspace và chữ có dấu, nên W bấm một mình hay E bấm hai lần không tới game. `internal/telex` đoán lại phím đó. Đừng dùng Backspace làm phím tắt.
- **`State.Count` chứa cả số lần lẫn số ngày.** `su_kien`, `chuyen_ngay:`, `cuoi:`, `canh:`, `mau:` (màu lông đã gặp), `choi_ngay:`, `lua_hoi:` là *ngày cộng 1*; `bao_met`, `bao_xanh`, `tre_thue`, `thay_xanh:` cũng vậy; số lần gặp chuyện là `chuyen_lan:`, số ngày hai con vật chơi với nhau là `choi:`; `biet_chay` là 1 khi đã nhắc phím chạy. Của hội: `de:` (đề), `khach:`, `hong:` và `hong` (trục trặc), `hoi_them`, `gap_khach`, `thi_loai:`, `anh`, `anh:` cũng là ngày cộng 1; `giu:` là 1 khi đã có kỷ vật ấy. Của chợ: `phien:`, `can:`, `sap:`, `khach_ngay:`, `quen_xong:`, `thu_cu:`, `nghe:`, `keo:`, `di_cho`, `cho_ngay`, `cho_dem_ngay`, `thu_keo`, `thu_cu_lao`, `thu_tram` là ngày cộng 1; `ban_cho`, `dung_y`, `sap_noi:`, `cho_lech` là số lần, `khach_quen:` là số đoạn đã gặp, `vi_mon` là số thứ tự món cộng 1. Của ghe: `ghe:` (số chuyến đã gặp), `toi:` (số chuyến đã tới), `gui:`, `ke_chuyen`, `mua_hom`, `cuoi_trang`, `don_xa:`, `ghe_chao:`, `ghe_noi:`, `ghe_nhan:` là số lần; `mien:` là chuyện của miền đã tới bước mấy; `beo:`, `hom:`, `hoi_am:`, `chu:`, `ke:`, `bai_dua`, `den_ben`, `hai_dua`, `thuoc_cuoi`, `dat_di`, `cuoi_ngay` là ngày cộng 1; `mien_moi`, `ghe_di:`, `don_xa`, `don_ngay:` là ngày; `o_lai:` là ngày hết ở; `ghe_cuoi:` là số thứ tự miền cộng 1; `ke_no`, `ke_du` là số xu. Bảng tổng kết từng in nhầm ngày thành số lần.
- **Của năm, lệ và bia trong `State.Count`:** `co_le:` (năm lệ bắt đầu), `bo_le:` (năm bị bỏ), `xet:`, `pham_ngay` và `manh:`, `bia_ngay` (ngày cộng 1), `bia` (số mảnh), `ghep_bia` (từng bit một mảnh đã dựng), `lung_bia`, `bia_xong`, `cuoc`, `da_doan`, `tung_trong`, `cong_no`, `hoi_le`, `du:` (phần lẻ để dành khi nhân phần trăm).
- **Của việc góp công trong `State.Count`:** `gop:cau:go` là tổng đã góp, kể cả phần của làng; `lang_gop:cau:go` là riêng phần làng; `nha_gop:cau:<ai>` là ngày cộng 1; `khoe:`, `khoe_xong:` là 1 khi đã kể.
- **Chuyện bất ngờ nặng từ 90 trở lên** là hễ hợp điều kiện thì tới, sau bốn ngày yên; cùng lúc nhiều chuyện thì lấy chuyện nặng nhất, bằng nhau thì bốc một. Chuyện có hạn ngày hẹp (mùng 10, rằm) để 95 trở lên, không thì lỡ.
- **Giá phải trả của câu trả lời** (`?go:20`): cỏ khô nằm trong kho chứ không trong túi nên có cách tính riêng (`co_kho`). Thêm loại giá mới thì sửa cả `lacks` lẫn `spend` trong `scene/omen.go`.
- **Trường mới trong file lưu:** file cũ mở ra giá trị 0. Cần điền lại thì làm trong `Attach`, như `recall` ở `internal/sim/album.go`. `sim.Version` vẫn là 1 và chỉ nên tăng khi file mới thật sự không mở được bằng bản cũ: tăng là bản cũ từ chối file.
- **Kiếm tiền vô hạn:** món nấu chỉ từ đồ mua ở tạp hóa phải bán lỗ; cây ăn quả ba ngày mới ra một đợt.
- **Máy tự chơi báo lỗi chưa chắc là game lỗi.** Đổi một thứ nhỏ là mọi chuyện ngẫu nhiên xảy ra ngày khác, máy có thể vấp chuyện nó chưa biết xử (người ta nhờ vả trước khi bàn việc). Xem nó đang đứng trước cái gì rồi mới kết luận.
- **Chuyện tự xảy ra (hội khai mạc, trục trặc, tin đồn) phải chờ tay rảnh:** đang câu mà bảng lời thoại bật lên giữa lúc giằng cá là bực. Điều kiện ở đầu `Update` trong `scene/play.go`.
- **Chợ có hai chỗ** (sân đình, rồi bãi chợ mới khi góp xong `cho`), chỗ trong `Places` đổi theo: `sap_minh` là quầy của mình, `dung_ban` là chỗ mình đứng bán, `khach_cho` là chỗ khách đứng, `cho_cu` thì luôn là chỗ cũ ở sân đình. Cảnh nào diễn ra ở chợ thì thử cả hai: `lang=cho` trong xưởng.
- **Phiên nào cũng phải thử:** thêm nét, sạp, tin, khách thì `TestMarketDays`, `TestStands`, `TestCustomers`, `TestMarketWords` (`scene/bazaar_test.go`) tự đi hết từng cái, `TestMarketsOfTenYears` xem trong mười năm nó có tới thật không. Điều kiện viết liền nhau là phải đúng hết: "hạ hoặc thu" thì viết `-xuan -dong`.
- **Ghe có hai chỗ đậu.** Cảnh nào cũng diễn ở chỗ thứ nhất (`ghe_la1`), nên người có chuyện cần kể được xếp vào đó (`moor` trong `sim/voyage.go`). Thêm cảnh thì ghi một dòng `chuong` trong `data/ghe/mien.txt`, đúng điều kiện là tự diễn.
- **Người từ xa không có nhà:** `khi` trong `dan_lang.json` có dấu hai chấm (`buoc:ban_may:3`, `o_lai:sau_cat`) là một điều kiện, không phải tên công trình. Ở lại làng một thời gian thì viết lịch với chữ `o_lai` trong `lich.txt`.
- **Máy tự chơi ít khi góp nổi bến trong ba năm.** Muốn nó gặp ghe thì thêm `lang=cau+dinh+ben`; dòng `boats:` cuối bảng cho biết từng miền gặp mấy chuyến, gửi mấy món, chuyện tới bước mấy.
- **Thêm cách kiếm một món** (tiệm mới, máy mới, chỗ hái mới) thì thêm vào `InReach` trong `sim/reach.go`, không thì bảng tin tưởng là không kiếm được và không bao giờ nhờ. Quầy không có hàng trong `cua_hang.json` (ông Mật, ông Nghé) thì ghi ở `counters`.
- **Đặt thứ gì xuống đất cho người chơi tìm** thì hỏi `Map.Behind` trước: tán cây, mái nhà vẽ đè lên. Bản 1.4.3 trở về trước bị che gần một nửa số đồ nhặt mà không bài thử nào kêu, vì đi tới vẫn nhặt được.
- **Mua bán trong bài thử** đừng bắt đầu ngày 1: Tết, tiệm đóng cửa. Trước giờ hội chừng một tiếng rưỡi, người bán đã bỏ quầy đi, dù tiệm chưa tới giờ nghỉ.
- **Con mái đang ngồi ổ** (`Beast.Nest`) không đẻ, không theo đàn ra sân, không bước khỏi ổ. Thêm cách nào làm con vật nhúc nhích thì chừa nó ra; hỏi "còn con nào trong chuồng không" thì dùng `Beast.Shut`, không thì chuông không gọi đàn về được.
- **Ngựa gửi ở trại ông Nghé** (`Beast.Away`): `Pet`, `Herd` bỏ qua nó, `Own` thì đếm. Lặp thẳng qua `s.Beasts` để làm gì trong chuồng thì nhớ chừa nó ra.
- **Máy tự chơi mở nhầm bảng rồi đi tiếp** thì kẹt mấy trăm ngày sau đó. `Travel` giờ tự đóng bảng trước khi đi; viết việc mới cho máy thì sau khi bấm nút gọi `Hush` rồi `shut`.
- **Chữ:** font tự vẽ (`art/lib/pixfont.py`), thiếu ký tự thì hiện "?". `TestScreens` bắt lỗi này.
- **Thêm người:** bảng hình và chân dung phải vẽ lại, nhìn cả bảng (`art/ca_lang.py`) để chắc là không giống ai. **Đừng chạy lại `art/doi_mat.py`:** nó ghi đè nét mặt trong `dan_lang.json`.
- **Vẽ lại hình:** trong `art/` chạy `xuat.py`, `ban_do.py`, `phong.py`, `canh_phim.py`, `tranh_lang.py` theo đúng thứ tự (bản đồ lấy cửa nhà từ `xuat.py`, tranh phim và bản đồ làng lấy hình từ mấy cái trước), rồi `bo_cai.py` nếu muốn đổi tranh bộ cài. Dời nhà trong `ban_do.py` thì chạy lại `tranh_lang.py`, cái ghim trên bản đồ đi theo. `xuat.py di` chỉ vẽ lại người (8 giây), `hinh` chỉ đồ vật và con vật, `toi` chỉ nhân vật chính. `canh_phim.py ten_tranh` chỉ vẽ một bức. Công cụ `xuong` gói sẵn hình bên trong: vẽ xong phải `go build` lại rồi mới xem.
- **Người trên bản đồ** cao 42 hàng, đế giày ở hàng 40, vẽ từ bảng vóc dáng `DANG` trong `art/nguoi.py` và bảng nét mặt trong `art/dau.py`. Mỗi người 12 khung: ba hướng, mỗi hướng đứng, hai bước, ngồi. Nét mặt lúc vui buồn là những miếng vá nhỏ (`net.png`) đè lên khung đang đứng, nên đổi chỗ cái đầu thì phải đổi cả `sink` (ngồi) hoặc chỗ nhích một hàng (bước).
- **Ai ngồi, ai đứng** là do chỗ đứng: tới một điểm có ghế (`ghe`) hay băng (`ghe_dai`) thì tự ngồi (`seat` trong `scene/village.go`). Muốn ai ngồi thì đặt ghế ngay điểm đó, không cần ghi gì thêm.
- **Trong cảnh, máy ảnh tự nhích để thấy người đang nói** (`follow` trong `scene/cut.go`), nhưng phòng nhỏ vừa khung thì không nhích được: đừng đặt người nói sát vách trái, chân dung che mất. `TestCutsEnd` bắt lỗi này.
- **`go.mod` có `replace`** trỏ golang.org/x sang GitHub vì nơi làm việc của Claude chặn proxy của Go. Ở đó cần thêm `GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod`.
- **Bản Mac chỉ đóng được trên máy Mac** (`app/mac.sh`) hoặc bằng GitHub Actions, vì phần mở cửa sổ của Ebitengine cần bộ biên dịch của Apple. Trên Linux kiểm được một nửa: `GOOS=darwin GOARCH=arm64 go vet ./internal/...`.
- **GitHub có lúc hết máy Mac:** phần `mac` chờ đủ 15 phút không có máy thì tự hủy ("not acquired by Runner"), bản Windows vẫn đăng. Không phải lỗi code: bấm Re-run failed jobs, xong nó tự đăng thêm file Mac vào đúng bản đó.
- **Tài khoản Claude công ty của anh không nối được GitHub** (thử 28/12/2026), nên ở đó không đẩy được từ đâu hết: chỗ làm việc của Claude thiếu quyền, thư mục trên máy anh thì chỉ cho lấy về. Cách làm: viết và thử ở bản chép riêng, `git bundle create goi.bundle origin/main..main`, chép gói vào thư mục dự án, `git pull --ff-only goi.bundle main`, xóa gói, rồi nhờ anh mở terminal gõ `git push`. Git muốn ghi được trong thư mục đó thì phải xin quyền xóa file một lần. Lệnh git nào ở đó cũng thêm `-c core.filemode=false`, không thì cả 614 file hiện là đã sửa.
- **Chỉ đặt tag vào đúng commit đã chạy hết bài thử.** Tag 1.1.0 từng trỏ vào một commit chưa chạy lại, anh bấm retry hai lần vẫn đỏ.
- **Bản đồ hay căn phòng đổi thì chỗ đứng trong các cảnh cũng lệch:** `CHO=1 go test ./internal/scene -run TestPlacesOfScenes -v` liệt kê ai đang đứng trong tường, dưới nước hay đè lên người khác. Xem cả một cảnh từ đầu tới cuối: `go run ./cmd/xuong dai ra.png 60 7 ten_canh#2` (cứ 60 khung hình một ảnh, chọn câu trả lời thứ hai).
- **Ra bản không cần tag tay:** tab Actions, Build app, Run workflow, tick "Đăng lên trang Releases" (anh làm được trên điện thoại). Nó tự đặt tag theo `Version`.
- **Mỗi lần chỉ đẩy một tag phát hành.** Hai bản đóng cùng lúc thì bản đăng sau có thể thành "mới nhất" dù số nhỏ hơn, mà link tải ở README trỏ vào bản mới nhất.
- **Tag phải có chữ v và đủ ba số** (`v1.0.1`). Tạo bản phát hành bằng tay trên web với tag khác kiểu thì không máy nào chạy.
- **Thứ chỉ có trên Windows** (nghe cửa sổ để đoán phím bộ gõ nuốt, chặn mở hai lần) nằm trong file `*_windows.go`; file `alone_other.go` là phần rỗng cho Mac. Mac tự chặn mở app hai lần.
- **`cmd/heomay` không chạy bài thử được khi không có màn hình** (Ebitengine đòi mở cửa sổ ngay khi nạp). Thứ gì cần thử thì để trong `internal/`.
- **Giữ nguyên** thư mục lưu `%AppData%\LangHeoMay` (đổi là mất nông trại), khóa gỡ cài `vn.vule.langheomay` (đổi là hiện hai mục trong Cài đặt Windows), và mutex `LangHeoMay.Running` ghi ở hai chỗ: `cmd/heomay/alone_windows.go`, `app/setup.nsi`.
- **Số phiên bản** chỉ ở một chỗ: `Version` trong `internal/scene/title.go`. Bộ cài, thông tin tệp exe và workflow đều đọc từ đó.

## Chưa kiểm được

- Anh mở 1.0.1 trên Windows thật tối 28/12/2026: cài được, vào được, tiếng rè to; bản 1.0.2 anh nói đã hết rè. Độ mượt, tay cầm thật, bộ gõ thì chưa ai thử. Mới thử bằng Wine và máy tự chơi.
- Bản 1.1.0 tới 1.4.0: chưa ai thấy trên Windows thật hay Mac. Hình mới đã xem từng người, từng con, từng cảnh bằng ảnh chụp.
- Bản 1.4.0: chưa ai đọc hết hơn nghìn câu thoại mới ngoài người viết; câu nào sai giọng, sai chuyện thì sửa trong `data/loi_thoai`.
- Khung hình đo ở máy chủ 2 nhân (28/12/2026): chuẩn bị một khung trung bình 1 đến 2 ms, chậm nhất 4,8 ms (60 khung hình/giây cho phép 16,7 ms), cỡ màn hình không ảnh hưởng. Trong Wine không có card đồ họa: 40 đến 49 khung hình/giây, nhịp game vẫn giữ 60. Số trên PC của anh thì chờ anh xem bằng Win + G.
- UniKey thật: mới thử với một chương trình giả làm đúng việc nuốt phím như UniKey, kiểu Telex. Kiểu VNI chưa hỗ trợ khi đang chơi.
- **Bản Mac: chưa ai chơi thử trên máy Mac thật.** GitHub Actions đã đóng xong (28/12/2026), file có đủ chip Apple và Intel. Trên máy Mac của GitHub, game mở được và sau 20 giây vẫn chạy. Ảnh chụp lúc đó (`mac-mo-thu` ở mục Artifacts của lượt chạy) chưa ai xem: nơi làm việc của Claude bị chặn tải Artifacts, nhờ anh mở.
- Trên Mac, đang bật OpenKey hay EVKey thì có thể mất phím như UniKey bên Windows, chưa chữa. Bộ gõ có sẵn của Mac thì theo mã nguồn thư viện, phím tới game trước rồi mới tới bộ gõ, nên không sao; chưa thử thật.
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

## Việc tiếp theo

Kế hoạch đầy đủ từ năm 1 tới năm 10 ở **[docs/ke-hoach.md](docs/ke-hoach.md)**: vì sao cần nội dung mới, từng gói, từng ý đang có gì trong game và nên dẫn dắt ra sao. Anh đã đồng ý các ý và thứ tự; chi tiết thì mình tự quyết, viết vào đó trước rồi mới viết code.

1. ~~Đưa lên GitHub~~ (xong 28/12/2026): trang Releases có bản `v1.0.1` đủ hai file, bản Windows tải từ đó về đã cài và mở được trong Wine. Còn chờ anh mở bản Mac trên MacBook.
2. **Bản 1.1.0** (góp ý của anh tối 28/12/2026): vẽ lại người và vật, góc nhìn gần, trạng thái của người và vật. Xong, anh đã chốt kiểu hình người (29/12/2026), chưa chơi thử. Anh chơi rồi góp ý thì sửa trước, việc khác để sau.
3. **Bản 1.2, bốn ý học từ game khác** (anh chọn chiều 28/12/2026), theo thứ tự: màu lông hiếm (dòng giống, lứa con đã xong; phần màu **không làm**, lý do ở cuối `docs/ke-hoach.md`), hội mỗi năm một khác (xong), chợ phiên lớn theo mình (xong), ghe buôn từ nhiều miền (xong). Mỗi ý: viết thiết kế nửa trang vào `docs/ke-hoach.md`, viết code, thử, quay clip, rồi mới sang ý sau.
4. **Bản 1.3.0, gói làng đẹp** (góp ý của anh sáng 29/12/2026): xong, việc đã làm ở `docs/ke-hoach.md`, mục "Bản 1.3.0".
5. **Bản 1.4.0** (29/12/2026): năm có tính nết, hương ước, bia đá cổ, thoại. Xong, việc đã làm ở `docs/ke-hoach.md`, mục "Bản 1.4". **Dừng ở đây chờ anh xem lại.**
6. ~~Bản 1.4.5~~ (2/1/2027): xong, chờ anh bấm ra bản.
7. **Bản 1.5, ba cô gái nữa** (anh chọn người và mặt 2/1/2027): Nguyệt, Quỳnh, Nếp. Làm trước 2.0. Thiết kế ở `docs/ke-hoach.md`; chưa viết code, chờ anh bảo bắt đầu.
8. **Bản 2.0, chương hai, năm 4 đến 6** (thiết kế anh duyệt ngày 29/12/2026): 2.0 người lớn lên, 2.1 học nghề, 2.2 làng bên. Thiết kế ở `docs/ke-hoach.md`; chưa viết code, chờ anh bảo bắt đầu. Phần kín ở `docs/giu-kin-chuong-hai.md`, không kể với anh.
9. **Bản 3.0, năm 7 đến 10:** mùa nước nổi, con chọn nghề, gia phả, họp làng mười năm.

Thiết kế nào được duyệt thì ghi lại vào `docs/ke-hoach.md` ngay ý đó, kèm ngày duyệt. Xong ý nào thì đánh dấu ý ấy.

Ý phụ đã nêu, chưa chốt: tách `data/` ra ngoài .exe để sửa bằng Notepad.

## Bản đã giao

- 1.0 (28/12/2026): một file .exe trong zip, giao trong chat. Lỗi nặng: không cưới được Thư, chơi bằng chuột không vào nhà được, bật UniKey thì mất phím.
- 1.0.1 (28/12/2026): sửa các lỗi trên, có bộ cài, có bản Mac đầu tiên. Đăng ở trang Releases. **Lỗi rất nặng: loa rè to hết cỡ trên mọi máy.**
- 1.0.2 (28/12/2026): vá gấp từ mã 1.0.1 (nhánh `sua-1.0.2`, tag `v1.0.2`): tiếng đúng, nhặt được trứng nằm chồng, hình con vật không che chữ. Anh đã đẩy tag, bản dựng xong ("build thành công").
- 1.1.0 (không đăng): bản thử giao trong chat đêm 28/12/2026. Có tag nhưng GitHub dựng không xong, vì tag trỏ vào commit mà bài thử `TestWorker` còn hỏng (máy tự chơi đứng kẹt, không phải lỗi game). Bỏ qua, 1.2.0 có đủ mọi thứ của nó.
- 1.2.0 (29/12/2026): bốn ý của bản 1.2, trừ phần màu lông của ý 1. Trên trang Releases đủ hai file; bản Windows tải từ đó về đã cài, mở được và nghe đúng tiếng trong Wine. Ba clip giao trong chat.
- 1.3.0 (29/12/2026, không đăng riêng): gói làng đẹp. Nằm luôn trong 1.4.0.
- 1.4.0 (29/12/2026): năm có tính nết, hương ước, bia đá cổ, hơn nghìn câu thoại. Đã thử trong Wine, chờ anh đẩy tag.
- 1.4.1 (30/12/2026): thể lực 150, vung hụt không mất sức, E ưu tiên nói chuyện, bấm bản đồ thì chạy tới, sửa lỗi ăn đồ đang nhấc làm thoát game. Gieo hạt có động tác riêng (`scene/sowing.go`, dáng 20 tới 22 trong `art/nguoi.py`), đất chỉ có hạt khi hạt đã rơi xuống. Anh góp ý sau khi chơi 1.4.0. Xe đạp: anh bảo tạm bỏ qua.
- 1.4.2 (31/12/2026): túi 32 và 40 ô không còn đè lên dải thông tin.
- 1.4.3 (1/1/2027): cám và cỏ khô trong sổ, tên ba xóm trên bản đồ, bảng tin chỉ nhờ thứ kiếm kịp (`sim/reach.go`), nhắc lấy liềm khi cuốc hay gieo lên cây héo, tin buổi sáng ở lại 8 giây (`Game.News`), con vật về chuồng không băng qua ao (`grazes` trong `world/herd.go`), quà thường khác quà thích và sổ ghi món ghét.
- 1.4.4 (1/1/2027): thùng gửi bán hiện 9 món, đồ nhặt không nằm khuất sau cây hay nhà (`Map.Behind`).
- 1.4.5 (2/1/2027): làng cùng góp công (`sim/chip.go`, `data/gop_cong.txt`), chủ việc theo mùa nhắc khi tới trễ, bảng ao cá rõ hơn. Đã thử trong Wine bằng file lưu 1.4.0.
- 1.4.6 (2/1/2027): với tay qua cây bắp trước mặt để hái, bắt sâu, tưới cây phía sau (`reach` trong `scene/play.go`). Chưa chép sang `lam-2.0`.
- Trailer giai đoạn một (29/12/2026, chương một, bản 1.0 tới 1.4): 100 giây, giao trong chat.
- Repo: https://github.com/vule96/lang-heo-may. Trên máy anh nên để ở `C:\Projects\Games\lang-heo-may`, cùng chỗ với hai game kia. Ra bản mới: xem mục "Ra bản mới bằng GitHub Actions" trong README.
- Giữ đúng tên `Lang-Heo-May-Windows.zip` và `Lang-Heo-May-Mac.dmg`: link tải ở README trỏ thẳng vào hai tên này.
