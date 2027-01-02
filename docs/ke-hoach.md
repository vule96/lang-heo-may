# Kế hoạch các bản sau: từ ba năm lên mười năm

Viết ngày 28/12/2026. Một năm trong game có 120 ngày.

**Đã chốt với anh:** các ý, thứ tự ba gói, bốn ý học từ game khác, và ba điều kiện: mọi thứ tới tự nhiên, nghĩ mở rộng chứ không đóng khung, điều bất ngờ thì giữ kín.
**Anh giao hẳn tối 28/12/2026:** làm lần lượt 1.2, 1.3 (nay là 1.4, nhường chỗ cho gói làng đẹp), 2.0, 3.0, tự quyết thiết kế, không phải chờ duyệt từng ý; anh sẽ chơi khi xong hết. Con số, tên người, năm nào ra cái gì trong file này vẫn là đề xuất, làm tới đâu thì viết thiết kế thật tới đó, trước khi viết code.

## Vì sao phải làm

Sau ba năm game vẫn chơi tiếp được mãi, nhưng gần như chỉ còn lặp. Máy chơi sáu năm liền thì số thứ mới gặp mỗi năm là 79, 6, 2, 5, 0, 1 (`python3 tools/thu_moi.py 6 2`).

- **Thoại** thiếu nhất: 97 nhân vật có 1.762 câu, một nửa số người có không quá 16 câu.
- **Lễ hội** gần như y hệt năm trước. Hiện chỉ có hội hát xoay ba bài theo năm, câu đố rút trong 24 câu, và đối thủ giỏi dần lên. Lời mở hội, cảnh rối nước, đề thi thì không đổi.
- **Chuyện bất ngờ** thì còn dư: sáu năm máy mới gặp 19 trên 34. Chưa cần viết thêm nhiều, cần cho gặp đều hơn.

**Đích:** năm 4 đến 6, rồi năm 7 đến 10, năm nào cũng có ít nhất 15 thứ mới theo `tools/thu_moi.py`, cộng với một chuyện lớn cả làng nhắc tới. Công cụ này đếm sáu sổ (gặt, câu, đào, nấu, gặp, chuyện) và đề, khách, trục trặc của hội; thêm loại nội dung nào thì thêm sổ của loại đó vào.

## Sáu nguyên tắc cho cả kế hoạch

1. **Mở theo chuyện đã xảy ra, không theo số năm.** Bến dựng xong thì ghe mới tới, chợ đông thì mới nới. Ai đã chơi tới năm 5 rồi mới cài bản mới cũng gặp đủ. Số năm trong bảng dưới chỉ là lúc người chơi bình thường sẽ gặp.
2. **Tới tự nhiên.** Sáu câu phải trả lời được nằm ở `CLAUDE.md`, mục "Đưa ý mới vào cho tự nhiên". Ý nào kẹt thì bỏ, nói với anh.
3. **Dùng lại cái đang có** trước khi vẽ bảng mới: bảng tin, chợ phiên, sổ, hội, cảnh trong `data/canh`.
4. **File lưu cũ mở được.** Trường mới mang giá trị 0 phải có nghĩa là "chưa có gì xảy ra".
5. **Mượn một, nở ra nhiều.** Game khác có một thứ hiếm thì mình có cả một họ, mỗi thứ tới bằng một đường. Đừng chép đúng khuôn rồi đổi tên. Trước khi trình một thiết kế, tự hỏi:
   - Nở ra được bao nhiêu kiểu? Mới nghĩ được một, hai kiểu thì nghĩ tiếp.
   - Người chơi năm thứ sáu còn gặp điều chưa từng thấy không?
   - Nó có chạm vào phần khác của game để tự sinh ra chuyện không ai viết sẵn không?
   - Thêm một kiểu mới có phải chỉ là thêm vài dòng dữ liệu không?
6. **Giữ kín điều bất ngờ, kể cả với anh.** Anh cũng là người chơi. Cách giữ ở mục dưới.

## Giữ kín với anh

Anh dặn chiều 28/12/2026: màu lông hiếm có những màu nào thì **không cho anh biết**.

- Không kể tên, số lượng, hình, cách có được: trong chat, trong file này, `CLAUDE.md`, README, commit message, lời giới thiệu bản mới, ảnh và video giới thiệu.
- Anh duyệt **cách vận hành**, không duyệt danh sách. Báo cáo thì nói "đã xem hết hình, đã thử hết đường, không lỗi".
- Dữ liệu bí mật để ở file riêng, dòng đầu ghi rõ "có bí mật, anh đừng mở". Hình của chúng cũng tách khỏi bảng hình chung.
- Claude vẫn phải tự xem từng hình và thử từng đường, vì không ai xem lại giùm được.
- Các ý khác cũng theo tinh thần này: trình cách làm, còn từng điều bất ngờ cụ thể thì chỉ kể khi anh hỏi.

## Mười năm nhìn một lượt

| Năm | Chuyện lớn của làng | Thứ mới mình làm được | Gói |
|---|---|---|---|
| 1 | Về làng, dọn ruộng, làm quen | như hiện nay | đã có |
| 2 | Năm đầu tiên có tính nết; mảnh bia đá đầu tiên; hội bắt đầu khác năm trước | nghe các cụ đoán năm, để ý dòng giống, giúp lo hội | 1.2, 1.4 |
| 3 | Chợ thứ Bảy chật sân; ghe buôn ghé bến mới; họp làng ba năm, bầu lệ đầu tiên | nới chợ, gửi hàng đi xa, góp ý hương ước | 1.2, 1.4 |
| 4 | Lệ làng chạy năm đầu, năm sau xét lại; bia đá lớn dần | sống theo lệ, đọc bia | 1.4 |
| 5 | Mấy đứa trẻ trong làng lớn hẳn; có người cưới, người dọn đi | học nghề với nghệ nhân | 2.0 |
| 6 | Làng bên sang thách đấu | kéo co, đua thuyền hai làng | 2.0 |
| 7 | Mùa nước nổi đầu tiên | đi xuồng trên ruộng, bắt cá đồng | 3.0 |
| 8 | Làng dựng lại sau nước; con mình chọn nghề | dạy con, giao việc cho con | 3.0 |
| 9 | Chuyện hai làng có hồi kết (bia đá: phần bên mình xong từ năm 5 hay 6, mảnh cuối theo gói 2.0) | viết tiếp gia phả | 3.0 |
| 10 | Họp làng mười năm | trao nông trại cho con, chơi tiếp đời sau | 3.0 |
| 11 trở đi | Tính nết năm, hương ước, hội đổi đề, nước nổi xoay vòng, không năm nào trùng năm nào | chơi mãi | |

## Bản 1.1: sửa theo góp ý

Anh chơi thử bản 1.0.1 rồi góp ý. Bản này xen vào lúc nào cũng được, không phải chờ gói nào.

**Bản 1.1.0** (góp ý tối 28/12/2026, làm xong cùng đêm ở `main`):

- Vẽ lại toàn bộ người: cân đối, cao chừng hai đầu rưỡi, hơn hai mươi vóc dáng, có đẹp có xấu, cao thấp, béo gầy, già trẻ. Ai tới chỗ có ghế thì ngồi xuống ghế.
- Vẽ lại toàn bộ con vật nuôi.
- Góc nhìn gần, phím Z lùi ra. Nhà lớn không còn thu nhỏ người lại cho vừa phòng, máy ảnh đi theo mình.
- Mình đổi nét mặt và dáng theo việc đang xảy ra: mệt, hết sức xanh mặt, lảo đảo rồi mới ngất, buồn ngủ, lạnh, nóng, vui, bực, giật mình, ngượng, đang ăn. Dân làng cũng vậy.
- Con vật tỏ bằng dáng: ốm nằm run, đói đứng chờ bên máng, sấm nổ thì nép vào nhau, bị bỏ quên thì quay lưng, thân rồi thì chạy ra đón; chó thấy chủ kiệt sức thì ngồi sát bên.
- Mặc định đi bộ, giữ Shift chạy.

## Bản 1.2: bốn ý học từ game khác

Anh chọn chiều 28/12/2026. Danh sách gốc, cột cuối là hướng mở rộng anh yêu cầu:

| Game | Họ làm gì | Ý ban đầu | Mở rộng thành |
|---|---|---|---|
| Fields of Mistria | Lai vật nuôi ra màu hiếm | Lai màu lông gà, bò, ngựa | Nhiều họ màu hiếm cho mọi loài, nhiều đường tới, giữ kín |
| Stardew Valley | Phim ở rạp xoay vòng hai năm mới lặp | Rối nước, hội hát, đề thi đổi theo năm | Cả hai mươi hội đều biến đổi, có hội tự phát, hội kể lại chuyện thật của làng |
| Grand Bazaar | Buôn bán ở chợ là phần chiến thuật chính | Chợ phiên thứ Bảy lên cấp | Chợ lớn theo hướng mình buôn, mỗi phiên một khác |
| Trio of Towns | Thân với từng thị trấn thì cửa hàng ở đó thêm món | Ghe buôn từ miền biển, miền núi | Nhiều miền, gửi hàng đi rồi chờ hồi âm |
| A Wonderful Life | Nhân vật và dân làng già đi qua sáu chương | "Chương hai" sau năm ba | **Không làm đợt này** (công sức lớn), để ở bản 2.0 |

Chỉ mượn ý về lối chơi. Tên, hình, lời, cách diễn ra đều của làng Heo May.

Mở rộng thì tốn công hơn ước lượng ban đầu (hai ý "nhỏ" thành vừa, hai ý "vừa" gần thành lớn). Vì vậy mỗi ý chia hai lớp: **khung** làm trước cho chạy được với một nhóm nội dung đủ phong phú, rồi **nở thêm** bằng dữ liệu ở các bản sau, không phải viết lại code.

### 1. Màu lông hiếm

**Anh duyệt thiết kế ngày 28/12/2026.** Xong phần dòng giống và lứa con; phần màu không làm.

- Xong (28/12/2026, `internal/sim/kin.go`): đàn của làng thành đàn thật, tự có lứa mới, thỉnh thoảng có bố từ làng khác để đàn khỏi về một màu; con mình bán về ở với đàn ấy, vuốt thì nó nhận ra, chủ đàn cũng nhắc; ấp trứng chọn con mái ngồi ổ; phối giống thì từ 4 tim được chọn bố; con non theo mẹ, theo bố, có khi hiện lại màu của đời trước; thẻ con vật có tên mẹ và bà. Clip: `xuong phim ... dong_giong`.
- Xong (28/12/2026, `litter.go`): lứa chó mèo, ngựa thứ hai, góc "Đã gặp" trên thẻ con vật. Máy tự chơi biết gây giống (`giong=1`), đã cho chạy mười năm với bốn hạt giống: đàn làng không phình, không về một màu; chừng một phần tám con non hiện lại màu đời trước.
- Không làm (xem cuối file): tô màu ba lớp và các họ màu hiếm, cùng những thứ dựa vào nó (các đường ngoài lai, người làng tới xem và đặt tên).

Màu lông nằm trong dòng giống của cả làng. Thư ông Nghé trong mùa xuân đầu kể chuồng ông Lành hồi trước đủ tám con. Ông mất, đàn ấy chia về các nhà. Nông trại có thú trở lại thì mấy dòng đó gặp nhau trong chuồng mình.

- **Ba lớp:** nền, hoa văn, nét riêng từng con, lớp nào cũng di truyền. Đủ chín loài, từ gà tới mèo. Ong với tằm không có lông nên để yên.
- **Nửa mẹ, nửa bố:** có nét hiện ngay, có nét vài đời sau mới lộ. Mẹ do mình chọn, bố là con của nhà khác. Thân với nhà nào thì xin được đúng con mình muốn.
- **Đàn của làng thành đàn thật:** trước bản này bò ông Nghé, gà cô Mơ mỗi sáng một màu khác. Nay chúng cố định và tự có lứa mới. Con mình bán đi về sống ở đó.
- **Mỗi nông trại một mạch riêng, nhiều bậc hiếm.** Đích: con lạ đầu tiên tới khoảng năm hai, không bao giờ hai con một lúc, năm mười vẫn còn thứ chưa thấy.
- **Lai chỉ là một đường.** Các đường khác đều có dấu hiệu trước, không đường nào mua được bằng tiền. Bán lại thì giá như con thường.
- **Làng đặt tên màu:** người rành loài đó tới xem, ai thân với mình nhất thì đặt.
- **Sổ:** thẻ con vật có tên mẹ và bà; trang vật nuôi có góc ghi màu đã gặp. Không ô trống, không báo còn thiếu.
- **Ba chỗ đổi luật cũ:**
  - Ấp trứng: chọn con mái ngồi ổ thì con non theo dòng nó, nhưng nó nghỉ đẻ mấy hôm. Để ổ rơm như cũ vẫn nở, chỉ là không rõ mẹ.
  - Chó, mèo: tối đa hai con mỗi loài. Con thứ hai xin từ lứa chung với chó mèo hàng xóm.
  - Ngựa: có thể có con thứ hai, ở bên trại ông Nghé. Muốn cưỡi con nào thì dắt con đó về.
- **File lưu cũ:** con đang nuôi giữ nguyên hình, gốc gác ghi "không rõ".
- **Giữ kín, kể cả với anh:** có màu nào, bao nhiêu, các đường ngoài lai, con hiếm có ích gì không.

### 2. Hội mỗi năm một khác

**Thiết kế ngày 28/12/2026, Claude tự quyết theo lời anh giao. Xong 29/12/2026.**

Đợt đầu có 47 đề, 15 tích rối, 8 bài hát, 4 người khách, 17 chuyện trục trặc, 7 hội tự phát. Sáu nông trại, mỗi nông trại mười năm: 1.230 kỳ hội, 925 kỳ có đề, 181 kỳ có khách, 173 kỳ có trục trặc (`TestFairsOfTenYears`). Muốn nở thêm thì chỉ thêm đoạn vào `data/hoi/*.txt`, đầu mỗi file ghi cách viết.

Năm đầu hội diễn ra như cũ để người chơi làm quen. Từ năm hai, trước mỗi hội sáu ngày người lo hội chốt xem năm nay làm gì, và làng bắt đầu bàn tán. Một kỳ hội ghép từ bốn thứ:

- **Đề:** hội nào cũng có vài đề, đổi luật chơi thật chứ không chỉ đổi lời: gói bánh bịt mắt, cấy lùi, bơi ngược sóng, thi bò mẹ bò con, nấu theo món được giao, câu nhiều loài nhất. Không trùng năm ngoái, đề chưa gặp thì tới trước. Có đề chỉ mở khi trong làng hay trong nông trại có chuyện hợp với nó.
- **Khách:** chừng ba hội thì một hội có người lạ, đi vì việc của họ: gánh hát lưu diễn, người chụp ảnh dạo, tay đua đi tìm đối thủ, giám khảo khó tính. Khách nhớ mình, lần sau tới nói chuyện lần trước.
- **Trục trặc:** chừng năm hội một lần, không bao giờ hai hội liền nhau. Hỏng giữa chừng, mình xắn tay vào hay đứng xem đều được, cách nào làng cũng nhớ.
- **Dư âm:** năm sau người ta nhắc: ai thắng, ai còn cay, chuyện hỏng hôm đó giờ sửa ra sao. Trong mười hai ngày sau hội, người trong cuộc còn kể lại (`data/loi_thoai/chuyen_la.txt`).

**Hội kể chuyện thật:** tích rối nước và bài hát lấy từ chuyện vừa xảy ra trong làng, kể thành lời theo từng điệu múa, từng câu hát. Năm nào làng yên thì diễn tích xưa.

**Hội tự phát:** dựng xong một công trình, được mùa lớn, qua một cơn hoạn nạn thì làng bày thêm một hội ngoài lịch, báo trước bốn ngày, mỗi hội chỉ có một lần trong đời.

Sáu câu:

1. Làng quê nào cũng vậy: hội năm nào cũng bàn đổi trò, có khách xa, có thứ hỏng đúng lúc cần.
2. Người lo hội đem tới, vì việc của chính họ: con rồng mục đuôi thì ông Rối phải đổi tích, bà Hòa chê năm ngoái gói bánh dễ quá.
3. Sáu ngày trước đã nghe bàn tán, bảng tin và ti vi báo đề. Đề thi luôn làm được bằng thứ mình có thể có.
4. Không đi hội cũng không mất gì. Hội vẫn diễn ra.
5. Năm sau làng nhắc lại; chuyện hỏng hóc được nhắc mười hai ngày; tích rối, bài hát lại lấy chuyện của làng.
6. Dùng lại lễ hội, bảng tin, ti vi, lời thoại, cách viết cảnh của chuyện bất ngờ. Không thêm bảng mới; tờ lịch thêm một dòng nhắc năm ngoái.

**Chỗ ở:** lời và số trong `data/hoi/*.txt`, thêm một đề là thêm vài dòng. Một kỳ hội là `State.Fairs`; `FeastOn` trả về hội đã ghép sẵn nên các trò cũ không phải biết gì.
**Chừa chỗ nối:** con vật lạ (ý 1) lên hội thành đề và tích rối; chợ, ghe (ý 3, 4) mang khách tới.
**Coi chừng:** hội nào cũng có trục trặc thì hết bất ngờ, phải có năm yên bình. Tích và trục trặc cụ thể thì giữ kín, không kể trong chat hay lời giới thiệu.

### 3. Chợ phiên lớn theo mình

**Thiết kế ngày 29/12/2026, Claude tự quyết theo lời anh giao. Xong 29/12/2026.**

Trước bản này: thứ Bảy 7:00 tới trưa, ba sạp cố định (cô Quẻ, cô Sim, Cua) và sạp của mình, mỗi buổi tám khách bốc thăm trong làng.

- **Chợ nghiêng theo mình.** Hàng chia bảy nhóm (rau quả, đồ ăn, cá mắm, trứng sữa len, hoa và mật, đồ rừng, của quý). Sổ chợ nhớ mấy phiên gần đây mình bán nhóm nào nhiều; sạp, khách, và cái tên người ta gọi chợ nghiêng theo nhóm đó. Bán lung tung thì cũng là một kiểu chợ. Đổi hàng thì vài phiên sau chợ đổi theo.
- **Nới chợ.** Bán đều vài phiên thì hàng hết mà người còn đứng chờ, chật cả lối vào tiệm bà Đong. Ông Thuận chỉ bãi đất dưới mấy gốc cây bên kia đường. Góp gỗ, đá, tiền như dựng cầu, dựng đình; xong thì chợ có dãy lều lợp tranh, có cổng, và một ngày hội mở chợ. Không góp thì chợ vẫn họp ở sân đình như cũ.
- **Người làng mở sạp theo chuyện đời của họ,** không theo cấp chợ: ai có cớ thì ra bán, hết cớ thì nghỉ, mỗi phiên một nhóm khác. Mấy hôm trước phiên đầu, họ hoặc người nhà đã nói với mình.
- **Mỗi phiên một nét:** theo mùa, theo trời, theo chuyện vừa xảy ra. Nét nào cũng đổi cách mua bán chứ không chỉ đổi lời. Chừng một nửa số phiên vẫn là phiên thường.
- **Khách quen có chuyện riêng.** Người từ nơi khác tới, phần lớn từ làng Nồm bên kia đồng. Mỗi lần gặp kể thêm một đoạn, nhớ món mình bán; có người mãi về sau mình mới hiểu vì sao họ mua món ấy.
- **Tin đồn.** Từ thứ Hai tới thứ Sáu, nói chuyện thì nghe được phiên tới ai cần gì, vì chuyện gì. Mang đúng món thì họ trả hơn giá thường. Có tin sai, và tin sai cũng có lý của nó.
- **Bán một món hoài thì khách chán,** giá xuống dần trong buổi. Mang nhiều món thì lợi hơn mang nhiều của một món.

Sáu câu:

1. Chợ quê nào cũng vậy: chợ nổi tiếng vì một thứ hàng, có người ra bán vì nhà có việc, có khách tuần nào cũng gặp.
2. Bà Đong than chật, ông Thuận chỉ đất; người mở sạp tự nói cớ của mình; khách quen đi vì việc của họ.
3. Tin đồn, bảng tin, ti vi báo trước phiên có gì lạ. Người sắp mở sạp nói trước mấy hôm.
4. Không bán ở chợ thì chợ vẫn họp, thùng gửi vẫn chạy.
5. Chợ có tên mới, bãi đất trống thành dãy lều; người làng gọi chợ bằng tên ấy; khách quen xong chuyện thì ở lại trong chuyện của làng.
6. Dùng lại sạp hàng, màn bán hàng, bảng góp của, lời thoại, cách viết cảnh. Không thêm bảng mới nào.

**Chỗ ở:** `data/cho/*.txt`, `sim/bazaar.go`, `scene/bazaar.go`. Thêm một sạp, một nét phiên, một tin đồn, một người khách là thêm vài dòng.
**Chừa chỗ nối:** làng Nồm là làng bên của bản 2.0; người theo ghe (ý 4) ra chợ bán; bản 1.4 đem hương ước vào chợ.
**Coi chừng:** đi chợ không được thắng hẳn thùng gửi bán. Đo lại tiền ba năm. Chuyện của từng người khách và mấy phiên lạ thì giữ kín, không kể trong chat hay lời giới thiệu.

### 4. Ghe buôn từ nhiều miền

**Thiết kế ngày 29/12/2026, Claude tự quyết theo lời anh giao. Xong 29/12/2026.**

Đợt đầu năm miền, tám người, 49 lá hồi âm, 21 cảnh. Sáu nông trại, mỗi nông trại mười năm (`TestVoyagesOfTenYears`): góp xong bến chừng một tuần thì ghe đầu tiên tới, năm miền mở đủ trong khoảng năm tháng, sau đó chừng tám ngày có một chuyến ghe, mười ngày thì ba ngày bến có ghe đậu. Bến tốn 400 gỗ, 200 đá, 80.000 xu, nên với người chơi thường thì ý này bắt đầu từ cuối năm hai, đúng lúc cần thứ mới.

Trước bản này: thuyền trưởng Sóng ghé bến mỗi mùa ba đợt nhưng không bán gì, lái buôn Xa tới mỗi Chủ nhật. Góp xong Bến tàu lớn thì ngoài chuyến đò ra đảo, bến vẫn vắng.

- **Mỗi miền một kiểu làm ăn,** không chỉ khác món hàng. Đợt đầu năm miền: ba miền theo ghe, một miền treo hàng ven đường núi, một con tàu nói thứ tiếng không ai hiểu. Có nơi không lấy tiền, có nơi phải nhìn cách treo hàng mới biết bán gì, có nơi đấu giá thứ chưa ai được mở ra xem, có nơi bán mà không có người bán. Kiểu nào cũng có cách làm giỏi dần lên.
- **Gửi một món theo ghe rồi chờ hồi âm.** Mỗi chuyến gửi được một món. Vài tuần sau có thư về, lúc nào cũng có thứ gì kèm theo, tính ra không bao giờ thua giá món đã gửi. Nơi nhận khác nhau thì cùng một món nhận được hồi âm khác nhau.
- **Nơi xa có chuyện của nó.** Mình không tới được, chỉ biết qua thư và lời người theo ghe. Thứ mình gửi, câu mình trả lời đẩy chuyện ở đó đi tiếp. Chuyện miền này có chỗ dính với miền kia, ghép lại được hay không là do mình để ý.
- **Chuyện của mình cũng đi xa.** Người theo ghe nghe chuyện ở nông trại rồi kể lại ở nơi khác. Tới lúc nó quay về bến thì đã thành chuyện khác hẳn.
- **Ghe không đều như đồng hồ:** hẹn mùng chín có khi mười một mới tới, có chuyến kẹt gió ở lại, có chuyến chở nhầm hàng của miền khác, có hôm hai ghe đụng nhau ở bến.
- **Có người theo ghe xuống rồi ở lại hết mùa,** mỗi người vì một chuyện của mình.
- **Dính với chợ:** ghe tới trúng thứ Bảy thì người buôn ra chợ bày sạp.

Sáu câu:

1. Làng có bến, có chợ thì có ghe thương hồ ghé, có người treo hàng trên cây sào, có cái kệ ven đèo bỏ tiền vào ống tre. Chuyện có thật ở nhiều vùng.
2. Ông Chài thấy ánh đèn ghe lạ ngoài cửa sông, vì bến mới đủ sâu. Miền sau tìm tới vì nghe miền trước kể, hay vì một lá thư cũ của ông nội. Đường núi thì lái buôn Xa mách.
3. Ghe đầu tiên chỉ ghé xin nước, đo thử bến rồi hẹn. Về sau hai hôm trước khi ghe tới, bảng tin và người ở bến đã nói.
4. Không ra bến thì ghe vẫn tới rồi đi. Không gửi gì cũng không sao.
5. Người ở lại thành người làng một mùa; thứ mang từ xa về nằm lại trong vườn, trong nhà, ngoài bãi; người làng và cả người dưng nhắc lại.
6. Dùng lại cửa hàng, thư buổi sáng, bảng tin, cách viết cảnh, sổ ghi chuyện. Không thêm bảng mới.

**Chỗ ở:** `data/ghe/*.txt`, `sim/voyage.go`, `scene/voyage.go`. Thêm một miền là thêm một đoạn trong `mien.txt` và một người; thêm một lá hồi âm là thêm vài dòng.
**Chừa chỗ nối:** làng nghề, học nghề (bản 2.0); người đi xa gửi thư về; mùa nước nổi (bản 3.0) thì ghe vào tận đầu làng.
**Coi chừng:** hồi âm không được thành máy in tiền; mỗi miền mở ra cách nhau ít nhất một mùa trăng để khỏi dồn. Chuyện của từng miền giữ kín, không kể trong chat hay lời giới thiệu.

### Bốn ý nuôi nhau

Con vật lạ lên hội, rồi thành tích rối, tiếng đồn làm chợ đông, chợ đông thì thêm ghe tìm tới. Làm ý nào cũng chừa sẵn chỗ nối với ba ý kia. Đây là chỗ sinh ra những chuyện không ai viết trước.

## Bản 1.3.0: gói làng đẹp

Anh gửi video và ảnh bản GBA ngày xưa anh mê (29/12/2026, 6:14 đến 6:30) và nói: nhà cửa mỗi nhà một kiến trúc, gần nhau mà cân đối, có hàng rào, vườn hoa; chuồng bò, gà, cừu, chó, hòm thư dễ thương; hồ, suối đẹp; hang động ra hang động; nội thất; đi ngủ thì nhảy lên giường; chuyện bất ngờ kể bằng ảnh và góc máy cho tới hết rồi mới điều khiển lại được; "những gì hay ho, đẹp, dễ thương hãy học hỏi và triển khai". Chỉ học cái hay, mọi hình đều tự vẽ.

**Xong 29/12/2026:**

- Đất, đường, nước, đá có vân; sóng lấp lánh, thác nước thật; tuyết nhìn ra tuyết; đất cuốc liền thành luống.
- Nhà nào ra nhà nấy, rào, cổng, vườn hoa; nông trại vẽ lại hết; mười bản đồ xếp lại, gần nhau hơn.
- Hang động: tám kiểu hang, hai sảnh lớn sau cửa mỏ.
- Nội thất mọi phòng, tường cao hơn, đèn và cửa sổ buổi tối.
- Đi ngủ: ngáp, nhảy lên giường, nảy một cái, kéo chăn; sáng dậy làm ngược lại.
- Chuyện bất ngờ kể như phim: 67 bức tranh, bức nào cũng cử động (`art/canh_phim.py`), máy quay lia, tiến, lùi, chữ chạy dưới tranh, khép vòng tròn quanh mình khi hết chuyện rồi mới trả lại quyền điều khiển. Tranh đã xem thì nằm trong sổ, mở ra xem lại được. **Đừng gửi mấy bức này cho anh, anh muốn tự gặp.**
- Cảnh mở đầu kể bằng năm bức tranh. Màn hình đầu là tranh làng nhìn từ trên đồi, theo mùa của nông trại vừa chơi, chưa có nông trại thì là mùa thu.
- Bản đồ cạnh tờ lịch vẽ thẳng từ mười bản đồ thật (`art/tranh_lang.py`), cái ghim đứng đúng chỗ mình đang đứng.
- Đã xem từng cảnh trong `data/canh`, từng hội, mọi bản đồ ở bốn mùa và ban đêm. Không ai đứng khuất sau cây hay mái nhà nữa; hội hát, múa rối có hàng khán giả trước sân khấu (`dung hang`).

Máy chơi ba năm, bốn hạt giống: gửi bán 489, 511, 700, 814 nghìn xu, không vướng chỗ nào. Cao hơn mốc cũ (417 đến 639) vì nhà gần nhau hơn, đi bộ ít hơn. Muốn ghìm lại thì sửa giá, không kéo nhà ra xa.

## Bản 1.4: phần còn lại của "mỗi năm một khác"

**Thiết kế và làm xong ngày 29/12/2026, Claude tự quyết theo lời anh giao.** Tới đây thì dừng, anh xem lại một lượt rồi mới sang 2.0.

Bốn phần dùng chung một thứ: **mỗi năm có một cái khung riêng** (`State.Years`), và mọi con số của game (mưa, giá, cá cắn, giá mua, người thân nhanh hay chậm...) hỏi cái khung ấy qua đúng một hàm `Pct`. Tính nết của năm và lệ làng cùng vặn những con số đó, nên hai thứ tự chồng lên nhau mà không ai phải viết sẵn: năm hạn gặp lệ chia nước thì khác năm hạn không có lệ.

### 1. Năm có tính nết

Năm đầu như cũ để làm quen. Từ năm hai, mỗi năm ghép ba nét: một của trời, một của đất, một của lòng người. Đợt đầu 8 nét trời, 9 nét đất, 8 nét người: 576 kiểu năm. Không nét nào lặp lại năm liền trước, nét chưa gặp thì tới trước, và năm này là vì năm kia (hết hạn thì dễ mưa dầm).

- **Nét nào cũng đổi cách chơi, và nhìn là thấy:** trời đổi thời tiết và mặt đất, đất đổi thứ gì trúng mùa (trúng thì mau lớn mà rớt giá), lòng người đổi cách làng đối xử với nhau.
- **Mùng ba Tết ba cụ ngồi đoán năm** bên ấm trà: một cụ nhìn trời, một cụ nắm đất, một cụ nghe miệng người ta. Cứ năm lần thì một lần đoán trật. Mình có thể theo một cụ, đánh cuộc ấm trà. Cả năm người ta nhắc cụ nào đoán trật.
- **Mỗi năm một chuyện lớn.** Nét trời đem tới một việc khó cho cả làng, còn làng xử ra sao thì tùy lòng người năm đó: cùng một cái giếng cạn, năm thuận thì chia nhau, năm hay giận thì cãi. Kể như phim, mình có phần trong đó.
- **Cuối năm bà Hòa đặt tên cho năm** và chép vào sổ làng. Tên ghép từ chuyện thật đã xảy ra. Giở sổ ra xem lại được từng năm.

Sáu câu:

1. Người làm ruộng nào cũng gọi năm bằng tên: năm hạn, năm lụt, năm được mùa. Đoán năm ngày Tết là chuyện có thật.
2. Ba cụ đem tới, vì Tết nào các cụ cũng cãi nhau chuyện này. Bà Hòa đặt tên vì bà giữ sổ.
3. Lời đoán mùng ba, rồi dấu hiệu trên mặt đất, trong lời người làng, trước chuyện lớn cả tháng.
4. Bỏ qua được hết: không nghe đoán, không đánh cuộc, chuyện lớn vắng mình thì làng tự lo.
5. Năm sau người ta nhắc "năm ngoái", sổ làng có thêm một dòng, sản vật và giá cả đổi theo.
6. Dùng lại chuyện bất ngờ, lời thoại, bảng tin, trang "ba năm" trong sổ. Không thêm bảng mới.

**Chỗ ở:** `data/nam/tinh_net.txt`, `data/nam/ten_nam.txt`, `data/bat_ngo/nam.txt`, `sim/year.go`. Thêm một nét là thêm một đoạn.
**Coi chừng:** nét xấu không được làm mất trắng công người chơi, nét nào cũng có mặt được. Đo lại tiền ba năm và sáu năm.

### 2. Hương ước

Trong buổi họp cuối năm đã có, trước khi chấm nông trại, làng bàn việc chung. Hai người đứng lên xin hai lệ khác nhau, vì chuyện năm vừa rồi của chính họ. Mình theo ai thì nói một câu, hoặc ngồi nghe. Rồi giơ tay, đếm tay ngay trước mặt.

- **Ai bầu theo tính người nấy:** lệ có lợi hay phiền cho nghề của họ, thân sơ với người xin lệ, tính nết riêng. Ai thân với mình từ năm tim thì nghiêng theo mình, chứ không phải mình nói gì cũng được.
- **Lệ đổi luật chơi thật** trong cả năm sau, nhìn thấy được trên bản đồ, và người ta theo, than, hay làm lén. Đợt đầu 15 lệ.
- **Năm sau họp lại xem lệ ra sao.** Lệ hay thì giữ, lệ dở thì cãi nhau rồi bỏ. Cùng lúc tối đa ba lệ. Có lệ bỏ rồi mà dấu của nó còn mãi trong làng.

Sáu câu:

1. Làng nào ngày xưa cũng có hương ước, có lệ cấm rừng, mùa cá đẻ, ngày rằm quét đường.
2. Người xin lệ là người vừa gặp chuyện: hết cá, mất ngủ, gãy cành đào.
3. Mấy hôm trước buổi họp họ đã nói cạnh nói khóe, đi vận động từng nhà.
4. Không họp cũng không sao: làng bầu lấy. Phạm lệ thì bị nhắc, không bị phạt nặng.
5. Đường làng, sân nhà, giờ giấc đổi theo lệ. Lệ bỏ rồi vẫn có người tiếc.
6. Dùng lại buổi họp làng, lời thoại, bảng tin. Không thêm bảng mới.

**Chỗ ở:** `data/nam/le.txt`, `sim/year.go`, cảnh ở `data/canh/ket_cuc.txt`. Thêm một lệ là thêm một đoạn.

### 3. Bia đá cổ

Một tấm bia vỡ, các mảnh nằm ở những chỗ mình đi ngang mỗi ngày. Mảnh nào lộ ra cũng vì một chuyện tự nhiên: nước rút, bão đào, nhà sửa, người ta đem bán. Tìm được thì cô Ngoạn đọc, chú Tỉnh ghép. Cái bia lớn dần lên giữa làng, ai đi qua cũng thấy.

- Hai mảnh cách nhau ít nhất 70 ngày, không bắt đi tìm, không có mũi tên chỉ đường.
- Đọc dần ra một câu chuyện liền mạch. **Nội dung giữ kín với anh**, kể cả bao nhiêu mảnh và mảnh cuối ở đâu. Mảnh cuối chừa cho bản 2.0.
- Chú Tỉnh có chuyện riêng trong đó.

Sáu câu:

1. Đá cũ kê bậc thềm, lót chuồng, chặn lưới là chuyện làng nào cũng có.
2. Cô Ngoạn tìm từ lâu, đã nói từ bản 1.0. Mảnh đầu tiên lộ ra ở nhà mình.
3. Mỗi mảnh có dấu trước: người ta vấp, người ta kể có hòn đá lạ.
4. Không nhặt thì mảnh nằm đó, lần khác lại gặp.
5. Bia đứng giữa làng, chuyện cũ thành chuyện người ta kể nhau.
6. Dùng lại chuyện bất ngờ, sổ ghi chuyện, một chỗ đứng trên bản đồ.

**Chỗ ở:** `data/bat_ngo/bia.txt` (có bí mật, anh đừng mở).

### 4. Thoại

Người ở làng lên chừng 30 câu mỗi người, đúng giọng của họ. Câu gắn với tính nết năm, với lệ, với chuyện năm ngoái, nên năm nào nghe cũng khác. `tools/thu_moi.py` tính thêm các loại mới này.

### Đã làm

- [x] **Năm có tính nết:** 25 nét (8 trời, 9 đất, 8 người), 64 tên năm, 311 kiểu trong 440 năm thử. Nhìn là thấy: vũng nước, đất nứt, sương, hoa dại, sương muối, đêm sáng. Ba cụ đoán năm, đánh cuộc ấm trà; nét nào cũng có ít nhất một câu chuyện riêng, chuyện lớn kể bằng tranh, chuyện nhỏ diễn ngay trên đường làng.
- [x] **Hương ước:** 15 lệ. Đếm tay ngay trước mặt, lệ nào cũng có dấu trên bản đồ, năm sau xét lại. Máy họp thử nhiều năm: lệ nào cũng có lúc được bầu, có lúc bị bỏ.
- [x] **Bia đá cổ:** xong phần ở bên làng mình. Mỗi lần chơi thứ tự một khác. Còn đúng một điều để dành cho gói 2.0. Nội dung giữ kín.
- [x] **Thoại:** 79 người ở làng có từ 19 tới 65 câu mỗi người, tổng 2.747 câu (trước đó 1.351), thêm câu nhớ năm ngoái, câu theo tính nết năm, theo lệ, theo từng chuyện vừa xảy ra.
- [x] **87 chuyện bất ngờ** (trước đó 34), 30 bức tranh mới.

**Đo:** máy chơi sáu năm, số thứ mới mỗi năm 110, 51, 35, 28, 18, 10 (trước khi có bản 1.2 là 79, 6, 2, 5, 0, 1). Năm 6 chưa tới đích 15 là chỗ của gói 2.0; người chơi thật gặp nhiều hơn máy, vì máy không ra đường buổi tối và không đi theo lời đồn. Bốn nông trại ba năm gửi bán 502, 573, 586, 732 nghìn xu, không trục trặc. Một nông trại mười năm cũng chạy trọn, nhưng tiền dồn lại: đầu năm 4 còn 199 nghìn xu, đầu năm 11 là 1,76 triệu. Gói 2.0 phải có chỗ tiêu lớn.

## Bản 1.4.3: góp ý khi anh chơi

Anh chốt 30 và 31/12/2026, xong 1/1/2027:

- [x] **Cám và cỏ khô trong sổ (phím J, trang Vật nuôi):** kho còn mấy, máng còn mấy, đủ mấy ngày. Tính như không con nào được thả ra đồng, ngựa ăn chung cỏ với gia súc, con gửi ở trại ông Nghé thì không tính. Dưới 3 ngày thì chữ đỏ (`State.Lasts`).
- [x] **Tên ba xóm trên bản đồ,** chữ vàng cho khác tên nhà, bấm là chạy tới: Xóm Trên tới ngã ba, Xóm Nghề tới bảng tin, Làng Giữa tới ngã tư.
- [x] **Bảng tin chỉ nhờ thứ kiếm kịp** (`internal/sim/reach.go`): đang có (túi, rương, tủ lạnh), mua nổi, hái hay câu được mùa này, vật nuôi, tổ ong, chum cho kịp, cây ngoài ruộng chín kịp, mỏ đã xuống gần tới tầng ấy, món nấu thì biết nấu, đủ bếp và đủ đường kiếm đồ. Giấy hết đường làm thì sáng ra tự gỡ; việc đã nhận để nguyên.
- [x] **Quà thường khác quà thích** (anh duyệt 1/1/2027): món thường thì mặt bình thường, dấu ba chấm; chỉ món thích mới cười và hiện tim. Món ghét đã lỡ tặng ghi vào sổ (`ghet:người:món` trong `State.Count`, bằng 1). Vợ thì nhận gì cũng vui như cũ.
- [x] **Sửa kèm:** cuốc hay gieo lên cây héo thì game nhắc lấy liềm (anh hỏi 1/1/2027); ông Nghé nhờ cỏ khô thì lấy từ kho rơm, trước đó không cách nào đưa được; bốn việc nhờ sai mùa; tin buổi sáng trôi quá nhanh (anh báo 1/1/2027), giờ ở lại 8 giây và đợi tay rảnh (`Game.News`); con vật được vuốt giữa đường thì bỏ dở đường đi, gọi về lại băng qua ao (anh báo 1/1/2027, `TestHerdKeepsToTheLand`); dấu có mật trên tổ ong mất lúc mưa và sau 18:00 (anh báo 1/1/2027), giờ luôn hiện, vẽ hũ mật thay dấu ba chấm; bù nhìn nhỏ bằng nửa người nên anh tìm không thấy, giờ vẽ gấp đôi (`bu_nhin_lon`) và hiện trong cảnh; bà Hòa xin "giấy cũ" mà món cần là giày cũ.

## Bản 1.4.4: góp ý khi anh chơi

Xong 1/1/2027:

- [x] **Thùng gửi bán** chỉ hiện 5 món dù khung còn chỗ, lăn chuột không được (anh báo 1/1/2027). Giờ khung cao lên theo số món, hiện tới 9 món; hơn nữa thì cuộn bằng phím hay con lăn (`binRows` trong `scene/bag.go`).
- [x] **Đồ nhặt, gốc cây, tảng đá ngoài đồng** không còn nằm khuất sau tán cây hay mái nhà (anh báo 1/1/2027: tìm lá vối không ra). Trước đó bị che 45% số món, trong rừng 72% (`Map.Behind` trong `internal/data/data.go`). Gốc cây, tảng đá đã khuất sẵn trong file lưu cũ thì vẫn ở đó tới khi dọn.

## Bản 1.4.5: hai chỗ sửa nhỏ, làng cùng góp công

Anh chốt ba ý ngày 2/1/2027, tách khỏi 1.5.

- [x] **Tới trễ việc theo mùa:** sau 16:00, bà Búp, chú Lưới, bác Nho, ông Thuận bảo mai tới trước bốn giờ chiều, mỗi ngày một lần; ngày cuối của đợt thì không hẹn (`Late` trong `scene/gig.go`, `TestLateForWork`).
- [x] **Bảng ao cá** ghi rõ là câu ngay ở ao hay ngoài sông rồi thả vào.
- [x] **Làng cùng góp công** (anh duyệt 2/1/2027, mức 30%): luật ở `internal/sim/chip.go`, lời nói ở `data/gop_cong.txt`, bảng tin và lễ xong ở `scene/chip.go`.

### Làng cùng góp công

Anh hỏi 1/1/2027: sao chỉ mình mình góp cho cây cầu. Áp dụng cho cả bốn công trình: cầu, đình, bến, bãi chợ.

- **Bắt đầu khi mình góp lần đầu.** Bảng tin báo liền, từ đó mỗi sáng Chủ nhật có ba tới năm nhà góp thêm.
- **Ai góp nấy, theo nghề và theo lòng.** Người làm mộc góp gỗ, người đập đá góp đá, tiệm góp xu. Ai từ 3 tim với mình thì góp nhiều gấp đôi. Ông Hào góp lời khuyên.
- **Cả làng lo nhiều nhất 30%,** chia đều cho gỗ, đá, xu, trong chừng năm tuần nếu ai cũng thân, mười tuần nếu chưa quen ai. Phần còn lại vẫn là của mình, làng không tự làm xong thay.

| Công trình | Tổng | Làng lo nhiều nhất |
|---|---|---|
| Cầu sang Bãi Dâu | 200 gỗ, 150 đá, 20.000 xu | 60 gỗ, 45 đá, 6.000 xu |
| Sửa đình làng | 300 gỗ, 300 đá, 50.000 xu | 90 gỗ, 90 đá, 15.000 xu |
| Bến tàu lớn | 400 gỗ, 200 đá, 80.000 xu | 120 gỗ, 60 đá, 24.000 xu |
| Bãi chợ mới | 250 gỗ, 150 đá, 30.000 xu | 75 gỗ, 45 đá, 9.000 xu |

**Thấy ở đâu:** bảng tin ghi tuần này nhà nào góp gì; bảng góp của thêm một dòng "làng đã góp"; người góp nhắc lại khi mình ghé nói chuyện; lúc khánh thành, ông Thuận đọc tên.

**Sáu câu.** *Có thật không:* làng quê sửa đình, bắc cầu thì nhà nào cũng góp một tay. *Ai đem tới, vì sao lúc này:* ông Thuận, vì thấy có người bỏ của ra trước. *Dấu hiệu trước:* bảng tin lâu nay vẫn ghi công trình còn thiếu gì. *Bỏ qua được không:* được, mình không góp thì chuyện chưa bắt đầu. *Làng khác đi chỗ nào:* tên người góp còn được nhắc sau khi xong. *Dùng lại gì:* bảng tin, bảng góp của, lời thoại; không thêm bảng hay nút mới.

**Tự quyết:** mức 30%, mốc 3 tim, và việc chờ mình góp trước. Lý do: để mở vùng mới vẫn là công của mình, mà không phải lo một mình. Công trình đang góp dở trong file lưu cũ thì Chủ nhật gần nhất làng vào góp luôn. Khác với công trình của 2.0, nơi làng tự làm tiếp dù mình không góp.

**Cách thử:** mình góp nhiều hơn thì làng không góp quá phần còn thiếu; file lưu cũ mở được; máy chơi ba năm bốn hạt giống, tiền gửi bán vẫn trong khoảng 502 đến 732 nghìn xu, ngày xong công trình không sớm quá một mùa so với trước.

**Đo 2/1/2027,** ba năm, bốn hạt giống: gửi bán 739, 545, 442, 518 nghìn xu (cùng hạt giống ở 1.4.4: 762, 532, 541, 578), không vướng chỗ nào. Cây cầu xong sớm hơn một mùa ở hạt giống 1; hai hạt giống trước kia ba năm chưa dựng nổi cầu thì giờ dựng được đầu năm 2.

## Bản 1.5: ba cô gái nữa (anh chọn người và mặt ngày 2/1/2027)

**Viết ngày 2/1/2027. Chưa viết code, chờ anh bảo bắt đầu.** Anh thấy ít cô để tán, mới chấm mỗi Thư; dặn phải có ít nhất một cô thật xinh, nhân vật mới cũng được. Làm trước 2.0, vì 2.0 tới năm 4 mới thấy. Mặt phác ở `docs/phac-co-moi.png`, vẽ bằng `art/co_moi.py`. **Anh chọn: Nguyệt mặt A (dịu dàng), Quỳnh mặt E (tinh nghịch), cô thứ ba là Nếp, giữ mặt đang có.** Hai loạt mặt trước anh chê: loạt đầu hao hao nhau, loạt hai cô nào ánh mắt cũng sắc sảo. Vẽ thêm người thì mỗi người một sắc thái, thấy được từ ánh mắt.

| | Nguyệt, 23 tuổi (mới) | Quỳnh, 24 tuổi (mới) | Nếp, 20 tuổi (đang có) |
|---|---|---|---|
| Là ai | vẽ tranh lụa, cháu gái bà Ngân | người của trạm đo mưa, đo nước | chạy bàn quán Ba Nồi |
| Tính | dịu dàng, hay ngượng, nhìn cái gì cũng lâu | tinh nghịch, tò mò, cãi nhau với ông trời | hậu đậu, vui, thật bụng |
| Ai đem tới, lúc nào | bà Ngân khoe cháu sắp về chơi, rồi cô ở lại; đầu mùa thu | ti vi báo đặt trạm đo sau mùa bão; giữa mùa thu | ở quán sẵn, tán được ngay |
| Gặp ở đâu | sáng ngồi vẽ mỗi ngày một chỗ đẹp, chiều ở Làng Giữa | bờ suối, Hồ Gương, ngày mưa lại càng ra ngoài | quán, sân đình; thứ Sáu ra bến |
| Nét riêng khi tán | bức tranh đổi theo chỗ mình chỉ, theo mùa | đoán trời với mình, thua thì mất chầu nước | món bưng nhầm, mỗi lần một kiểu |
| Cưới rồi | tranh treo trong nhà, vẽ cả vật nuôi | sáng nào cũng báo trời mấy ngày tới | chạy việc nhà, đón khách |

Cô đẹp nhất bản này là **Nguyệt**. Cô nào cũng có đủ như bảy cô cũ: cảnh 2, 4, 6, 8, 10 tim, món thích và ghét, hẹn hò ở hội, lời thoại theo mùa và thời tiết, cầu hôn, đám cưới, đời vợ chồng, con cái.

**Sáu câu.** *Có thật không:* cháu về quê ở với bà, trạm đo mưa ở làng, cô chạy bàn quán ăn, chuyện thường. *Ai đem tới:* bảng trên. *Dấu hiệu trước:* bà Ngân dọn phòng, ti vi nhắc trạm đo. *Bỏ qua được không:* được, các cô vẫn sống ở làng. *Làng khác gì:* tranh treo ở đình, ở quán; bảng đo nước bên suối. *Dùng lại gì:* hết, không thêm bảng hay nút mới.

**Tự quyết:** nông trại đang chơi năm nào thì hai cô mới cũng tới vào mùa thu gần nhất, không cùng một lúc. Có tình địch không, là ai: giữ kín với anh. Chuyện riêng từng cô cũng vậy.

**Gom kèm, chờ anh gật:** bốn người thuê việc theo mùa nhắc "mai tới sớm" khi mình tới trễ; bảng ao cá ghi rõ câu ngay tại ao rồi thả lại.

**Cách thử:** `TestEveryGirlCanBeWon` đi hết mười cô, file lưu cũ mở được, máy chơi ba năm bốn hạt giống, xem từng mặt và từng cảnh bằng ảnh.

## Bản 2.0: chương hai, năm 4 đến 6

**Thiết kế ngày 29/12/2026. Anh duyệt cùng ngày, chốt cả ba điều bên dưới.** Chưa viết code. Bản để anh đọc và bình luận: [Claude Docs](https://claude.ai/artifact/1dz6EoZNKTsQWJFLdAZ7vx) (mở bằng tài khoản công ty của anh). Phần kín ở `docs/giu-kin-chuong-hai.md`, anh đừng mở.

Làm thành ba bản, bản nào cũng chơi được ngay: 2.0 người lớn lên, 2.1 học nghề, 2.2 làng bên.

Máy chơi sáu năm: số thứ mới gặp còn 28, 18, 10 ở năm 4, 5, 6; từ năm 4 mỗi năm dư chừng 220 nghìn xu. **Đích:** mỗi năm ít nhất 30 thứ mới, một chuyện lớn cả làng nhắc tới, có chỗ đáng để tiêu.

Ba điều anh đã chốt: có người lớn lên rồi rời làng (có thư, Tết nào cũng về, vài người mấy năm sau về hẳn); vẽ đủ ba nơi mới (Xóm Mới, cánh đồng, làng Nồm); giữ kín với anh ai cưới ai, ai đi ai ở, bên thua chịu phạt gì, chuyện cũ hai làng.

### 2.0: người lớn lên

- **Vạch trên cột đình.** Sáng mùng Một Tết bà Hòa bắt mười ba đứa trẻ đứng dựa cột đình, khắc một vạch trên đầu từng đứa. Lại gần đọc được tên và năm. Con mình biết đứng là có vạch đầu tiên.
- **Lớn vào đúng sinh nhật.** Mỗi đứa đổi hình, nét mặt, giọng nói vào sinh nhật của nó, không bao giờ cả đám cùng một ngày. Trước đó mấy tuần có dấu: ống quần ngắn, giọng vỡ, không cho ai gọi là bé.
- **Chọn đường.** Nối nghề trong làng, đi học xa, hoặc làm việc chưa ai làm; đứa nào cũng từ hai đường trở lên. Tùy mình từng làm gì với nó, làng đã dựng gì, bạn nó chọn gì. Năm đứa lớn nhất tới lượt ở năm 4 đến 6, tám đứa còn lại từ năm 8.
- **Người đi, người về.** Cảnh chia tay, thư theo mùa, nhờ gửi một thứ nhỏ của làng, ba ngày Tết về nhà. Người về hẳn mang theo một việc làng chưa có ai làm.
- **Đám cưới và Xóm Mới.** Mình giúp một việc: bưng mâm quả, dựng rạp, nấu cỗ, đánh trống. Cưới xong họ cất nhà ở Xóm Mới, nhà mang dáng của thứ mình góp: gỗ, đá hay ngói.
- **Con mình đi học, rồi phụ việc.** Tính nết hình thành từ việc nó hay thấy bố làm và cách mình trả lời câu nó hỏi. Nó nhớ, rồi kể lại cho cả làng. Sai vặt được, có hôm mang về thứ khác hẳn.

### 2.1: học nghề

| Nghề | Thầy | Một vòng năm | Trò chơi tay | Làm ra |
|---|---|---|---|---|
| Gốm | chú Nung, cô Men | xuân lấy đất, hạ nặn, thu vẽ men, đông đốt lò | giữ bàn xoay đứng tâm | bình, chén, chum, đĩa |
| Nhuộm | Chàm, bà Tơ | xuân gieo chàm, hạ cắt, thu ủ, đông nhuộm | đếm nước nhúng, vớt đúng lúc | khăn, áo, màn, cờ hội |
| Rối nước | ông Rối | xuân đẽo, hạ tập dưới ao, thu diễn, đông sơn lại | chép dáng, giữ dây | con rối, tích rối của mình |
| Đan lát | một nghệ nhân mới, người làng Nồm | đông chặt tre, xuân chẻ nan, hạ đan, thu gánh ra chợ | nhớ nan trên nan dưới | giỏ, nón, lồng đèn, nôi |

- **Phụ việc trước, đụng tay sau.** Mỗi tuần hai, ba buổi, mỗi buổi chừng hai giờ trong game. Bận thì nghỉ, thầy vẫn chờ.
- **Không món nào giống món nào:** dáng, màu, nét vẽ ghép với thời tiết và lửa hôm đó. Món nứt thì trám. Ra nghề thì chọn con dấu riêng.
- **Gặp lại đồ mình làm** trong nhà người ta, ở quán nước, hay qua thư của người mua theo ghe.
- **Bạn cùng thầy:** nghề nào cũng có một đứa trẻ học chung; giúp hay tranh với nó là một phần lý do nó có nối nghề hay không.
- **Thầy yếu dần, không cụ nào mất.** Không ai học thì nghề nghỉ một thời gian, tới khi có đứa tò mò mở cửa xưởng.

### 2.2: làng bên

- **Đường sang** cỏ lút, mòn dần nhiều tháng trước khi mình đi được. Hai bản đồ mới: cánh đồng có cây đa; làng Nồm với năm, sáu nhà vào được, thêm ba, bốn người mới.
- **Cái gì cũng ngược:** chợ họp buổi chiều, nhà quay lưng ra đường, thứ gì của họ cũng to hơn, theo lời họ.
- **Cây đa mỗi năm một chủ.** Mỗi năm thi một lần, luân phiên làm chủ nhà, cả làng giơ tay chọn môn. Bên thắng giữ cây đa một năm: bóng mát, quán nước, chỗ họp chợ.
- **Thua cũng có phần:** một cái phạt buồn cười, đổi cảnh trong làng một thời gian.
- **Tình hai làng nhìn con đường là biết,** không có thanh đo: cỏ lút, mòn, lát đá, có đèn.
- **Nối vào thứ đang có:** năm hạn chia nước, hương ước có lệ dùng chung, trẻ hai làng học chung, có người cưới sang, tấm bia cổ còn phần cuối.

### Chỗ tiêu tiền lớn

| Công trình | Bản | Giá (xu) |
|---|---|---|
| Năm căn nhà ở Xóm Mới | 2.0 | 5 × 45.000 |
| Trường làng | 2.0 | 90.000 |
| Bốn góc xưởng ở nông trại | 2.1 | 4 × 25.000 |
| Thủy đình giữa ao | 2.1 | 80.000 |
| Đường lát đá sang làng Nồm, có đèn | 2.2 | 120.000 |

Tổng 615 nghìn, gần bằng phần dư của ba năm. Mình không góp thì làng vẫn làm, chậm hơn từ một mùa tới một năm; không chuyện nào bị khóa vì thiếu tiền. Đích: đầu năm 7 còn 200 đến 300 nghìn xu thay vì gần 870 nghìn.

### Sáu câu

| Câu | Người lớn lên | Học nghề | Làng bên |
|---|---|---|---|
| Làng quê có thật không | khắc cột đo chiều cao, con cái đi xa, dựng nhà cho đôi mới cưới | nghề gia truyền thiếu người nối | hai làng cạnh nhau thi kéo co, tranh cây đa |
| Ai đem tới, vì sao lúc này | bà Hòa với cái cột đình, rồi từng đứa vào sinh nhật nó | người thầy đang thiếu tay phụ | người làng Nồm vẫn sang chợ thứ Bảy |
| Dấu hiệu trước đó | ống quần ngắn, giọng vỡ, người lớn bàn ở quán nước | tay thầy run, hàng giao trễ | đường giữa đồng mòn dần |
| Bỏ qua được không | được, đứa nào cũng tự đi đường của nó | được, rồi sẽ có người khác nối nghề | được, hai làng vẫn thi, mình nghe kể lại |
| Xong rồi làng khác gì | nhà mới, ghế trống, vạch trên cột đình | đồ mình làm nằm trong nhà người ta | con đường, lá cờ trên cây đa |
| Dùng lại thứ gì | sinh nhật, thư, đám cưới, cách góp công trình | trò của các hội, chợ, ghe, đồ bày nhà | giơ tay bầu lệ, trò hội, bảng tin |

**Cách thử:** file lưu cũ mở được, ai đang ở năm 5 thì trẻ con lớn dần theo sinh nhật trong năm đó; máy chơi bốn nông trại sáu năm và một nông trại mười năm, ba năm đầu giữ nhịp cũ; một bài thử đếm đủ người mỗi sáng, ai đi xa phải có thư và ngày về; mỗi bản một clip, anh chơi thử xong mới sang bản sau.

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
| 1.2, từng ý trong bốn ý | Extra | gộp hoặc giao từng ý, tùy anh; video không lộ điều giữ kín |
| 1.3.0 | Max | gói làng đẹp, có video, không lộ tranh của chuyện bất ngờ |
| 1.4 | Extra (thoại: High cũng được) | bản 1.4, có video |
| 2.0 | Extra, chia ba đợt: người lớn lên, học nghề, làng bên | mỗi đợt một bản chơi được |
| 3.0 | Extra, chia hai đợt: nước nổi, gia phả và đời sau | mỗi đợt một bản chơi được |

## Còn chờ anh quyết

Chưa có gì.

Không làm: phần tô màu lông ba lớp của ý 1 và các họ màu hiếm đi kèm. Tối 28/12/2026 bộ kiểm tra an toàn tự động của Claude dừng phần này và dặn không viết lại, kể cả theo cách khác; nó không cho biết lý do. Claude ở chat khác đọc tới đây cũng đừng làm lại. Đã nói với anh ngày 29/12/2026.

Đã quyết: xong ý nào của bản 1.2 thì đẩy code lên git ý đó. Bản 2.0 không cụ nào trong làng mất, chỉ yếu dần và truyền nghề lại, giữ game ấm áp (Claude chọn, anh giao).
