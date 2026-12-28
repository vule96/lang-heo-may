# Làng Heo May

Game nông trại cho Windows, tiếng Việt: thừa hưởng nông trại bỏ hoang, trồng trọt, chăn nuôi, đào mỏ, câu cá, làm quen cả làng, lấy vợ sinh con. Sau ba năm cả làng họp đánh giá, rồi chơi tiếp không giới hạn. Go + Ebitengine, đóng thành một file .exe, chạy không cần mạng.

![Màn hình đầu, đua thuyền, thi gà, chó canh đêm, họp làng, cả làng đi ngang qua](docs/gioi-thieu.jpg)

## Tải về

**[Tải bản Windows](https://github.com/vule96/lang-heo-may/releases/latest/download/Lang-Heo-May-Windows.zip)** (64-bit). Giải nén rồi bấm đúp `Lang Heo May.exe`. App chưa ký số nên lần đầu Windows có thể chặn: bấm "Thêm thông tin" rồi "Vẫn chạy".

Nhờ Claude làm tiếp thì mở thư mục này và bảo nó đọc `CLAUDE.md` trước: file đó ghi những gì đã chốt, cách kiểm tra, các bẫy đã gặp và việc còn lại.

## Chơi

| Việc | Bàn phím | Chuột | Tay cầm |
| --- | --- | --- | --- |
| Đi; giữ để đi nhẹ | WASD hoặc mũi tên; Shift | bấm vào chỗ muốn tới, hoặc giữ chuột trái | cần trái, LT/RT |
| Làm, nói chuyện, chọn | E, Enter, Cách | chuột trái | A |
| Dồn sức cho dụng cụ, quăng cần | giữ E rồi thả | giữ chuột trái rồi thả | giữ A rồi thả |
| Tặng, ăn thứ đang cầm, xem con vật trước mặt | F | chuột phải | X |
| Quay lại, tạm dừng | Esc | | B, Start |
| Đổi đồ đang cầm | 1–8, Q, R | con lăn, hoặc bấm vào ô | LB, RB |
| Túi đồ, bản đồ, sổ (người làng, vật nuôi, gia đình, việc đã nhận, sưu tầm, ba năm) | Tab, M, J | | Y, Back, bấm cần trái |
| Xa gần | Z, + và − | | cần phải |
| Toàn màn hình | F11, Alt+Enter | | |

Game lưu khi đi ngủ, vào `%AppData%\LangHeoMay` (10 ô). Game sập thì trong đó có file `loi.txt` ghi lý do.

## Dựng

Cần Go 1.27 trở lên.

```
go run ./cmd/heomay                                                    chạy thử
go test ./...                                                          kiểm tra
go build -trimpath -ldflags "-s -w -H windowsgui" ./cmd/heomay         ra heomay.exe
```

## Bên trong

| Thư mục | Việc |
| --- | --- |
| `data/` | mọi nội dung: cây, đồ vật, người, lịch đi lại, lời thoại, cửa hàng, cảnh, bản nhạc |
| `assets/` | hình đã vẽ xong, bản đồ, chữ |
| `internal/data` | đọc `data/`, soát chéo mọi mã; sai mã nào thì báo tên file và dòng |
| `internal/sim` | luật chơi: giờ, mùa, ruộng, vật nuôi, tiền, thân thiết, lưu. Không biết gì về hình |
| `internal/world` | bản đồ, tìm đường, dân làng đi lại theo lịch, con vật đi lại theo ý nó |
| `internal/scene` | các màn: đi trong làng, nói chuyện, túi, cửa hàng, lịch, cảnh truyện |
| `internal/gfx` | vẽ điểm ảnh |
| `internal/audio` | nhạc cụ, bản nhạc, tiếng động, đều tổng hợp lúc chạy, không có file ghi âm |
| `internal/bot` | máy tự chơi bằng nút bấm thật |
| `cmd/heomay` | cửa sổ, bàn phím, chuột, tay cầm, loa |
| `cmd/xuong` | xưởng: chụp ảnh, quay phim, cho máy tự chơi, không cần cửa sổ |
| `art/` | mã Python vẽ ra `assets/` |

Một khung hình: `Game.Update` nhận nút bấm, đổi `sim.State`; `Game.Draw` vẽ hai lớp (làng, bảng) bằng CPU, từ 1 tới 2 mili giây.

File lưu của mọi bản đã phát hành nằm trong `internal/bot/testdata`; `go test` mở từng file rồi chơi tiếp 60 ngày. Phát hành bản mới thì bỏ thêm một file vào đó.

## Thêm nội dung

Sửa file trong `data/` rồi `go test ./...`; mã gõ sai sẽ được báo.

- **Cây trồng**: một dòng trong `cay_trong.json` (mùa 0–3, số ngày, số ngày ra lại, giá hạt, giá bán, thể lực). Hình cây ở `art/cay.py`, hình quả ở `art/vat.py`.
- **Đồ vật**: `do_vat.json`. **Cửa hàng**: `cua_hang.json`.
- **Cá**: `ca.json` (chỗ, mùa, giờ, trời, bậc cần, cỡ, sức kéo). **Côn trùng**: `con_trung.json`. **Đồ hái lượm**: `hai_luom.json`. **Món ăn**: `mon_an.json` (`can` là nguyên liệu, `hoc` là chỗ học).
- **Hầm mỏ**: `ham_mo.json`. **Bậc dụng cụ**: `bac_dung_cu.json`. **Trang sức**: `trang_suc.json`. **Đồ ủ trong chum**: `do_u.json`.
- **Vật nuôi**: `vat_nuoi.json` (giá, ngày lớn, cho gì, mấy ngày một lần, giống nào hay gặp, tên gọi sẵn, máy trong chuồng, trò dạy chó, con vật của dân làng). Hình ở `art/thu.py`.
- **Công trình**: `cong_trinh.json`. **Nội thất**: `noi_that.json`. **Màu tường, sàn, mái**: `mau_nha.json`.
- **Người**: `dan_lang.json`, phần `hinh` là các nét mặt, tóc, áo lấy từ `art/guong.py`, `art/toc.py`, `art/chan_dung.py`.
- **Lịch đi lại**: `lich.txt`. **Lời thoại**: `loi_thoai/*.txt`. **Cảnh**: `canh/*.txt`. **Nhạc**: `nhac/*.txt`. Đầu mỗi file có ghi cách viết.
- **Việc góp của cho làng** (cầu, đình, bến): `lang.json`. **Vợ phụ việc gì, nấu món gì**: `vo.json`. **Việc nhờ trên bảng tin**: mỗi việc một dòng trong `nho_va.txt`.
- **Lễ hội**: `le_hoi.txt`, mỗi hội một đoạn: ngày, chỗ, giờ, đồ bày, chỗ đứng, trò chơi, giải thưởng, ai nói gì. Trò chơi mới thì viết trong `internal/scene` rồi ghi tên vào bảng `contests`. Câu đố rằm: `do_vui.txt`.
- **Chuyện bất ngờ**: `bat_ngo/*.txt`, mỗi chuyện một dòng đầu (`@mã | tên | bản đồ giờ | điều kiện | nặng nghỉ | hiem`) và một cảnh có câu trả lời để chọn; đầu file `troi_dat.txt` ghi đủ các lệnh. Dòng `so mã.cách …` vừa ghi vào sổ vừa cho dân làng nhắc lại trong mười hai ngày (`loi_thoai/chuyen_la.txt`). Chỗ chôn kho báu: `kho_bau.txt`.
- **Họp làng và kết cục**: `hop_lang.txt` (tám mặt, ai nói, lời theo điểm, chín kết cục), cảnh ở `canh/ket_cuc.txt`, cách chấm ở `internal/sim/verdict.go`. **Sổ sưu tầm**: `suu_tam.txt` (bảy trang, quà, tài lẻ).
- **Cảnh truyện mới**: thêm một đoạn `@mã | người số_tim | bản đồ | giờ | điều kiện` vào một file trong `canh/`; `go test ./internal/scene` tự diễn thử tới hết.

Vẽ lại hình: `pip install -r art/requirements.txt`, rồi trong `art/` chạy `ban_do.py`, `phong.py`, `xuat.py`.

## Xưởng

```
go run ./cmd/xuong anh a.png map=lang_giua spot=san5 day=36 at=1930       một khung hình
go run ./cmd/xuong luoi b.png map=rung spot=ghe day=0,30,60,90            bảng ảnh bốn mùa
go run ./cmd/xuong choi ngay=360 luong=6 seed=1 tho=1                     máy tự chơi ba năm; tho=1 thì cả đào mỏ, câu cá, nấu ăn, xây nhà
go run ./cmd/xuong choi ngay=90 seed=1 tho=1 luu=thu_muc o=2              như trên rồi cất nông trại thành ô lưu số 2
go run ./cmd/xuong anh c.png map=chuong_bo2 nuoi=bo:3+cuu:2 tim=6         có vật nuôi; các chữ khác xem đầu file main.go
go run ./cmd/xuong anh d.png vo=man con=130 lang=cau+dinh at=1900         có vợ con, cầu và đình đã dựng
go run ./cmd/xuong anh e.png tu=thu_muc scene=years                       mở nông trại đã lưu trong thư mục ấy
go run ./cmd/xuong canh e.png man_4 yen_10                                ba ảnh của mỗi cảnh truyện
go run ./cmd/xuong canh e.png to "ket_vua_cho@359:1800#1"                 sáu ảnh lớn của một kết cục
go run ./cmd/xuong choi ngay=360 seed=2 tho=1 anh=/tmp/loi                chụp lại từng chỗ máy tự chơi gặp trục trặc
go run ./cmd/xuong tieng d.wav bo de_con gau                             nghe thử tiếng
go run ./cmd/xuong phim c.mp4 chang5                                      quay phim (cần ffmpeg)
```

## Ra bản mới

Đổi số phiên bản ở `internal/scene/title.go`, rồi đẩy một tag trùng số đó, ví dụ `v1.1`. GitHub Actions tự chạy bài thử, đóng game và đăng ở trang Releases.

## Giấy phép

Mã của dự án theo [MIT](LICENSE). Hình, chữ, nhạc và lời thoại đều tự làm. Thư viện dùng lại (Ebitengine, Oto, purego, hideconsole, Go) giữ giấy phép riêng, toàn văn ở [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt).
