# Làng Heo May

Game nông trại cho Windows. Go + Ebitengine, đóng thành một file .exe, chạy không cần mạng.

## Chơi

| Việc | Bàn phím | Chuột | Tay cầm |
| --- | --- | --- | --- |
| Đi, chạy | WASD hoặc mũi tên, giữ Shift | bấm vào chỗ muốn tới, hoặc giữ chuột trái | cần trái, LT/RT |
| Làm, nói chuyện, chọn | E, Enter, Cách | chuột trái | A |
| Tặng, ăn thứ đang cầm | F | chuột phải | X |
| Quay lại, tạm dừng | Esc | | B, Start |
| Đổi đồ đang cầm | 1–8, Q, R | con lăn, hoặc bấm vào ô | LB, RB |
| Túi đồ, bản đồ, người làng | Tab, M, J | | Y, Back, bấm cần trái |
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
| `internal/sim` | luật chơi: giờ, mùa, ruộng, tiền, thân thiết, lưu. Không biết gì về hình |
| `internal/world` | bản đồ, tìm đường, dân làng đi lại theo lịch |
| `internal/scene` | các màn: đi trong làng, nói chuyện, túi, cửa hàng, lịch, cảnh truyện |
| `internal/gfx` | vẽ điểm ảnh |
| `internal/audio` | nhạc cụ, bản nhạc, tiếng động, đều tổng hợp lúc chạy, không có file ghi âm |
| `internal/bot` | máy tự chơi bằng nút bấm thật |
| `cmd/heomay` | cửa sổ, bàn phím, chuột, tay cầm, loa |
| `cmd/xuong` | xưởng: chụp ảnh, quay phim, cho máy tự chơi, không cần cửa sổ |
| `art/` | mã Python vẽ ra `assets/` |

Một khung hình: `Game.Update` nhận nút bấm, đổi `sim.State`; `Game.Draw` vẽ hai lớp (làng, bảng) bằng CPU, khoảng 1 mili giây.

## Thêm nội dung

Sửa file trong `data/` rồi `go test ./...`; mã gõ sai sẽ được báo.

- **Cây trồng**: một dòng trong `cay_trong.json` (mùa 0–3, số ngày, số ngày ra lại, giá hạt, giá bán, thể lực). Hình cây ở `art/cay.py`, hình quả ở `art/vat.py`.
- **Đồ vật**: `do_vat.json`. **Cửa hàng**: `cua_hang.json`.
- **Người**: `dan_lang.json`, phần `hinh` là các nét mặt, tóc, áo lấy từ `art/guong.py`, `art/toc.py`, `art/chan_dung.py`.
- **Lịch đi lại**: `lich.txt`. **Lời thoại**: `loi_thoai/*.txt`. **Cảnh**: `canh/*.txt`. **Nhạc**: `nhac/*.txt`. Đầu mỗi file có ghi cách viết.

Vẽ lại hình: `pip install -r art/requirements.txt`, rồi trong `art/` chạy `ban_do.py`, `phong.py`, `xuat.py`.

## Xưởng

```
go run ./cmd/xuong anh a.png map=lang_giua spot=san5 day=36 at=1930       một khung hình
go run ./cmd/xuong luoi b.png map=rung spot=ghe day=0,30,60,90            bảng ảnh bốn mùa
go run ./cmd/xuong choi ngay=360 luong=6 seed=1                           máy tự chơi ba năm
go run ./cmd/xuong phim c.mp4 chang1                                      quay phim (cần ffmpeg)
```
