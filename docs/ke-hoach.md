# Kế hoạch các bản sau: từ ba năm lên mười năm

Viết ngày 28/12/2026. Một năm trong game có 120 ngày.

**Đã chốt với anh:** các ý, thứ tự ba gói, bốn ý học từ game khác, và điều kiện "mọi thứ phải tới tự nhiên".
**Chưa chốt:** mọi chi tiết còn lại trong file này (con số, tên người, năm nào ra cái gì) là đề xuất. Mỗi ý phải viết thiết kế, anh duyệt, rồi mới viết code.

## Vì sao phải làm

Sau ba năm game vẫn chơi tiếp được mãi, nhưng gần như chỉ còn lặp. Máy chơi sáu năm liền thì số thứ mới gặp mỗi năm là 79, 6, 2, 5, 0, 1 (`python3 tools/thu_moi.py 6 2`).

- **Thoại** thiếu nhất: 97 nhân vật có 1.762 câu, một nửa số người có không quá 16 câu.
- **Lễ hội** gần như y hệt năm trước. Hiện chỉ có hội hát xoay ba bài theo năm, câu đố rút trong 24 câu, và đối thủ giỏi dần lên. Lời mở hội, cảnh rối nước, đề thi thì không đổi.
- **Chuyện bất ngờ** thì còn dư: sáu năm máy mới gặp 19 trên 34. Chưa cần viết thêm nhiều, cần cho gặp đều hơn.

**Đích:** năm 4 đến 6, rồi năm 7 đến 10, năm nào cũng có ít nhất 15 thứ mới theo `tools/thu_moi.py`, cộng với một chuyện lớn cả làng nhắc tới. Công cụ này mới đếm sáu sổ (gặt, câu, đào, nấu, gặp, chuyện); thêm loại nội dung nào thì thêm sổ của loại đó vào.

## Bốn nguyên tắc cho cả kế hoạch

1. **Mở theo chuyện đã xảy ra, không theo số năm.** Bến dựng xong thì ghe mới tới, chợ đông thì mới nới. Ai đã chơi tới năm 5 rồi mới cài bản mới cũng gặp đủ. Số năm trong bảng dưới chỉ là lúc người chơi bình thường sẽ gặp.
2. **Tới tự nhiên.** Sáu câu phải trả lời được nằm ở `CLAUDE.md`, mục "Đưa ý mới vào cho tự nhiên". Ý nào kẹt thì bỏ, nói với anh.
3. **Dùng lại cái đang có** trước khi vẽ bảng mới: bảng tin, chợ phiên, sổ, hội, cảnh trong `data/canh`.
4. **File lưu cũ mở được.** Trường mới mang giá trị 0 phải có nghĩa là "chưa có gì xảy ra".

## Mười năm nhìn một lượt

| Năm | Chuyện lớn của làng | Thứ mới mình làm được | Gói |
|---|---|---|---|
| 1 | Về làng, dọn ruộng, làm quen | như hiện nay | đã có |
| 2 | Hội bắt đầu đổi đề; con bê đầu tiên khác màu | để ý chọn con giống | 1.2 |
| 3 | Chợ thứ Bảy chật sân; ghe buôn ghé bến mới; họp làng ba năm | nới chợ, đổi hàng với ghe | 1.2 |
| 4 | Làng bầu lệ mới; năm đầu tiên có tính nết; mảnh bia đá đầu tiên | góp ý hương ước, đọc bia | 1.3 |
| 5 | Mấy đứa trẻ trong làng lớn hẳn; có người cưới, người dọn đi | học nghề với nghệ nhân | 2.0 |
| 6 | Làng bên sang thách đấu | kéo co, đua thuyền hai làng | 2.0 |
| 7 | Mùa nước nổi đầu tiên | đi xuồng trên ruộng, bắt cá đồng | 3.0 |
| 8 | Làng dựng lại sau nước; con mình chọn nghề | dạy con, giao việc cho con | 3.0 |
| 9 | Bia đá ghép xong, làng biết tên cũ của mình | viết tiếp gia phả | 3.0 |
| 10 | Họp làng mười năm | trao nông trại cho con, chơi tiếp đời sau | 3.0 |
| 11 trở đi | Tính nết năm, hương ước, hội đổi đề, nước nổi xoay vòng, không năm nào trùng năm nào | chơi mãi | |

## Bản 1.1: sửa theo góp ý

Anh chơi thử bản 1.0.1 rồi góp ý. Bản này xen vào lúc nào cũng được, không phải chờ gói nào.

## Bản 1.2: bốn ý học từ game khác

Anh chọn chiều 28/12/2026. Danh sách gốc:

| Game | Họ làm gì | Mình làm | Công sức |
|---|---|---|---|
| A Wonderful Life | Nhân vật và dân làng già đi qua sáu chương, cha giúp con chọn nghề | "Chương hai" sau năm ba: con lớn, có người cưới, người dọn đi | Lớn, **không làm đợt này**, để ở bản 2.0 |
| Fields of Mistria | Lai vật nuôi ra màu hiếm | Lai màu lông gà, bò, ngựa | Nhỏ |
| Stardew Valley | Phim ở rạp xoay vòng hai năm mới lặp | Rối nước, hội hát, đề thi đổi theo năm | Nhỏ |
| Grand Bazaar | Buôn bán ở chợ là phần chiến thuật chính | Chợ phiên thứ Bảy lên cấp | Vừa |
| Trio of Towns | Thân với từng thị trấn thì cửa hàng ở đó thêm món | Ghe buôn từ miền biển, miền núi | Vừa |

Chỉ mượn ý về lối chơi. Tên, hình, lời, cách diễn ra đều của làng Heo May. Làm lần lượt theo thứ tự dưới đây, xong hẳn một ý mới sang ý khác.

### 1. Lai màu lông (nhỏ)

- **Bây giờ:** con non hai phần ba theo màu mẹ, còn lại ra màu bất kỳ trong các màu đang có. Trứng nở ra màu ngẫu nhiên, không dính gì tới con đẻ. Chưa có màu nào phải lai mới có. Ngựa chưa sinh sản, chuồng chỉ một con.
- **Dẫn dắt (đề xuất):** một sáng có con bê màu chưa ai thấy. Ông Nghé qua xem, đi vòng quanh ba lượt, bảo hồi trẻ ông có nghe cụ thân sinh kể. Từ đó mình mới biết màu lông có đường đi của nó. Gà thì cô Mơ là người nhận ra. Không có bảng hướng dẫn, chỉ có lời hai người ấy gợi dần.
- **Diễn ra:** con non lấy màu từ mẹ và từ những con khác trong chuồng. Vài cặp màu thỉnh thoảng ra màu hiếm. Con màu hiếm được làng tới xem, thi bò, thi gà có thêm lời khen, lái buôn hỏi mua.
- **Dùng lại:** `internal/sim/herd.go` (`Join`, `AnyCoat`, `brood`), cảnh sáng dậy như chuyện "Bò sinh đôi", sổ sưu tầm.
- **Phải làm mới:** hình cho mỗi màu hiếm (con lớn, con non, chân dung), màu của con đẻ phải đi theo quả trứng.
- **Ngựa** khó hơn: phải có chỗ cho con thứ hai. Đề xuất ngựa con ở nhờ trại ông Nghé, Thông trông giúp.
- **Coi chừng:** màu hiếm bán được giá là thành máy in tiền. Để giá gần như con thường, cái quý là hiếm và được nhắc tới.

### 2. Hội đổi theo năm (nhỏ)

- **Bây giờ:** hội hát xoay ba bài. Rối nước năm nào cũng chú Tễu và con rồng. Thi nấu ăn không có đề. Lời mở hội không đổi.
- **Dẫn dắt (đề xuất):** vài ngày trước hội có người lo chuyện đổi đề, vì việc của chính họ. Ông Rối than con rồng mục đuôi nên năm nay phải diễn tích khác, Tò với He đi khoe trước. Chú Ba Nồi chê năm ngoái ai cũng nấu canh cá. Người đi hội so năm nay với năm trước.
- **Diễn ra:** rối nước ba, bốn tích xoay vòng; thi nấu ăn có đề mỗi năm (món từ khoai, món cho người già, món không lửa); thêm bài hát; mỗi hội có hai, ba bộ lời mở.
- **Dùng lại:** `data/le_hoi.txt`, `scene/puppets.go`, `scene/judge.go`, bảng `songs` trong `scene/beats.go`.
- **Phải làm mới:** cho phép ghi lời theo năm trong `le_hoi.txt`, hình con rối mới, luật chấm theo đề.
- **Coi chừng:** đề phải làm được bằng món người chơi có thể đã biết. Báo đề trước ít nhất ba ngày.

### 3. Chợ phiên lên cấp (vừa)

- **Bây giờ:** thứ Bảy 7:00 tới trưa, ba sạp cố định (cô Quẻ, cô Sim, Cua) và sạp của mình, mỗi buổi tám khách.
- **Dẫn dắt (đề xuất):** mình bán đều thì khách đồn nhau. Tới một hôm có người hỏi mua mà hàng đã hết, có người đứng chờ dưới nắng, bà Đong than chợ ồn quá không ngủ trưa được. Ông Thuận gọi mọi người lại bàn: che thêm mái, kê thêm sạp. Ai góp gì thì góp.
- **Diễn ra:** chợ đi từ chợ sân đình, tới chợ có mái, tới chợ liên làng. Mỗi cấp thêm khách, thêm sạp của người đang có trong làng (bác Nho bán rượu, bà Phấn bán hương), thêm chuyện mặc cả. Khách quen nhớ món mình bán và quay lại hỏi.
- **Chiến thuật:** khách mỗi tuần thèm một thứ, nghe được qua lời dân làng mấy hôm trước. Bày đúng thứ thì bán chạy.
- **Dùng lại:** `scene/stall.go`, `scene/market.go`, cách góp gỗ, đá, tiền như dựng cầu, đình, bến (`data/lang.json`).
- **Coi chừng:** đừng để đi chợ thắng hẳn thùng gửi bán. Đo lại tiền ba năm.

### 4. Ghe buôn từ miền biển, miền núi (vừa)

- **Bây giờ:** thuyền trưởng Sóng ghé bến mỗi mùa ba đợt (từ ngày 5, 15, 25) nhưng chưa bán gì, chỉ nói chuyện, đặt hàng và bắn pháo hoa ngày hội. Lái buôn Xa tới mỗi Chủ nhật.
- **Dẫn dắt (đề xuất):** chỉ có sau khi mình góp dựng Bến tàu lớn. Ông Chài kể có ghe lạ hỏi đường ngoài cửa sông. Lần đầu ghe chỉ ghé xin nước, thấy bến sâu thì hẹn chuyến sau chở hàng tới. Miền núi thì lái buôn Xa dắt về: ông gặp họ dọc đường.
- **Diễn ra:** mỗi miền một người có tên, có mặt, có tính riêng. Mua bán, đổi hàng, biếu quà thì thân; càng thân thì chuyến sau chở thêm món lạ. Ghe đi theo mùa, lỡ chuyến này thì chờ chuyến sau.
- **Dùng lại:** `data/cua_hang.json`, độ thân của dân làng, lịch khách trong `data/lich.txt`.
- **Phải làm mới:** hai nhân vật (mặt mũi không giống ai), hình ghe, vài món chỉ hai miền này có, kèm món nấu từ chúng.
- **Nối với ý 3:** hàng của ghe làm chợ liên làng có thứ để bán. Vì vậy làm sau chợ.

## Bản 1.3: phần còn lại của "mỗi năm một khác"

- **Thoại, làm trước.** Đưa mỗi người lên chừng 30 câu, ưu tiên người hay gặp, và câu biết nhắc chuyện năm ngoái. Đây là phần tốn công nhất gói này.
- **Năm có tính nết.** Đầu năm một cụ xem trời rồi đoán: năm hạn, năm lắm mưa, năm được mùa, năm rét đậm. Cụ có khi đoán sai. Thời tiết, giá cả, chuyện bất ngờ lệch theo (bảng `sky` trong `sim/state.go`).
- **Hương ước.** Cuối năm, ngay trong buổi họp làng đã có, mọi người bàn một lệ cho năm sau: chợ họp hai phiên, cấm chặt rừng một mùa, nhà nào cũng trồng một luống hoa. Mình nói một câu, mỗi người bầu theo tính của họ. Lệ áp dụng đúng một năm.
- **Bia đá cổ.** Cô Ngoạn, khảo cổ, đã có câu nói làng này từng mang tên khác mà cô chưa đọc hết chữ. Mỗi năm tìm được một mảnh, ở những chỗ mình hay đi. Đọc dần ra chuyện ông nội và tên cũ của làng. Chú Tỉnh từng là thợ khắc đá, sẽ là người ghép.

## Bản 2.0: chương hai, năm 4 đến 6

- **Người lớn lên.** Trúc, Dẻ, Sênh thành người lớn; Bình, Bê, Gụ, Tò, He, Nhép, Ri lên một lứa; Cua, Vại, Nụ biết đi học. Người đi, người về, người cưới. Ai rời làng cũng có một cảnh chia tay và thư gửi về, không ai biến mất.
- **Con mình lớn.** Hiện con lớn nhất chỉ tới tuổi chạy quanh nông trại. Thêm tuổi đi học rồi tuổi phụ việc, tính nết theo cách mình nuôi.
- **Học nghề.** Gốm với chú Nung, cô Men; nhuộm với Chàm; rối nước với ông Rối; đan lát thì cần thêm một nghệ nhân. Học bằng cách phụ việc từng buổi, xong thì làm được đồ mang tên mình để bán, tặng, bày nhà.
- **Làng bên.** Một cái tên được nhắc dần từ bản 1.2 (khách chợ liên làng), tới đây mới lộ mặt: kéo co, đua thuyền, tranh nhau cây đa giữa hai làng. Thua có cái vui của thua.
- **Người mới:** chừng 8 đến 12, gồm làng bên, nghệ nhân đan lát, bạn đời của người trong làng.

## Bản 3.0: năm 7 đến 10

- **Mùa nước nổi.** Vài năm một lần, ruộng ngập mười ngày. Báo trước cả tháng: kiến dọn tổ, anh Phù lo con đê, bà Hòa giở sổ xem năm nào từng lụt. Đi xuồng, bắt cá đồng, hái bông súng; nước rút thì đất tốt hơn. Không được làm mất trắng công người chơi.
- **Con chọn nghề.** Theo điều nó thấy cha mẹ làm và người nó hay chơi cùng.
- **Gia phả.** Một trang nữa trong sổ: ông Lành, mình, con mình, và những việc lớn của từng đời.
- **Họp làng mười năm.** Trao nông trại cho con và chơi tiếp bằng con, hoặc cứ ở lại như cũ. Cả hai đều không phải là hết game.

## Tiền và độ khó khi chơi lâu

Tới năm 4 người chơi giàu rồi, nên cái mới không được chỉ đo bằng tiền.

- Chỗ tiêu lớn là việc của làng: nới chợ, mái đình, đê, trường học.
- Phần thưởng là người, chuyện, hình dáng, danh tiếng. Ít khi là xu.
- Mỗi gói xong phải cho máy chơi lại 3 năm (so với mốc trong `CLAUDE.md`) và 6 đến 10 năm (xem tiền có phình không).

## Thứ tự làm và effort

| Việc | Effort | Giao gì |
|---|---|---|
| Thiết kế từng ý | High | nửa trang giấy, anh duyệt |
| 1.2, ý 1 và 2 | High | gộp hoặc giao từng ý, tùy anh |
| 1.2, ý 3 và 4 | Extra | bản 1.2, có video ngắn |
| 1.3 | Extra (thoại: High cũng được) | bản 1.3, có video |
| 2.0 | Extra, chia ba đợt: người lớn lên, học nghề, làng bên | mỗi đợt một bản chơi được |
| 3.0 | Extra, chia hai đợt: nước nổi, gia phả và đời sau | mỗi đợt một bản chơi được |

## Còn chờ anh quyết

1. Bốn ý của bản 1.2 giao từng ý một hay gộp đủ bốn rồi giao?
2. Con màu hiếm chỉ để ngắm và khoe, hay cho thêm lợi ích nhỏ?
3. Ở bản 2.0, có cho cụ nào trong làng mất không, hay chỉ yếu dần và truyền nghề lại? Đề xuất: không ai mất, giữ game ấm áp.
