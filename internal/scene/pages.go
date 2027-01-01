package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"strings"
)

// The pages of the book, turned with the same buttons as everything else.
var bookPages = [6]string{"Người làng", "Vật nuôi", "Gia đình", "Việc nhận", "Sưu tầm", "Sổ làng"}

// bookTabs draws the tabs of the book and makes the others clickable.
func (g *Game) bookTabs(h *hits, on int) {
	x := 26
	for i, n := range bookPages {
		w := g.P.Tab(x, 28, n, i == on)
		if i != on {
			h.add(x, 28, w, 16, 900+i)
		}
		x += w + 2
	}
	k := g.P.Key(x+4, 31, g.keyName(BPrev))
	g.P.Key(x+7+k, 31, g.keyName(BNext))
	g.P.Fill(24, 44, 366, 2, gfx.RGB(0x4a9a44))
}

// turnPage goes to another page when asked to; true = it has.
func (g *Game) turnPage(h hits, on int) bool {
	to := on
	switch i := h.at(g.In.MX, g.In.MY); {
	case g.In.Click && i >= 900:
		to = i - 900
	case g.In.Click:
	case g.hit(BNext):
		to = (on + 1) % len(bookPages)
	case g.hit(BPrev):
		to = (on + len(bookPages) - 1) % len(bookPages)
	}
	if to == on {
		return false
	}
	g.Pop()
	g.Snd.Play("chon")
	switch to {
	case 0:
		g.Push(newFolk(g))
	case 1:
		g.Push(newStock(g, nil))
	case 2:
		g.Push(&household{})
	case 3:
		g.Push(&promises{})
	case 4:
		g.Push(&album{top: true})
	case 5:
		g.Push(&years{})
	}
	return true
}

// closing handles the buttons that shut a page without choices.
func (g *Game) closing(h hits, on int) bool {
	if g.turnPage(h, on) {
		return true
	}
	if g.hit(BBack|BFolk) || g.hit(BOk) && !g.In.Click {
		g.Snd.Play("dong")
		g.Pop()
		return true
	}
	return false
}

// nextStep is a hint about a girl: the scene that waits for her, or who else calls at her house.
func (g *Game) nextStep(p *data.Person) string {
	s := g.S
	if !p.Love || p.Kind == "than" {
		return ""
	}
	switch o := s.Spouse(p.ID); {
	case o != "" || s.Count["hen:"+p.ID] > 0:
		return ""
	case s.Wife != nil && s.Wife.ID == p.ID:
		return "Vợ mình"
	case s.Fiancee == p.ID:
		return fmt.Sprintf("Cưới sau %d ngày nữa", s.WedDay-s.Day)
	case s.Wife != nil || s.Fiancee != "":
		return ""
	}
	if t := s.Next(p); t != nil {
		f := func(v int) string { return fmt.Sprintf("%d:%02d", v/60%24, v%60) }
		w := fmt.Sprintf("Hình như cô ấy có chuyện muốn nói: %s, %s–%s", g.DB.Maps[t.Map].Name, f(t.From), f(t.To))
		for _, c := range t.When {
			switch c {
			case "nang":
				w += ", ngày nắng"
			case "-mua":
				w += ", ngày tạnh ráo"
			}
		}
		return w + "."
	}
	if s.Rel(p.ID).Hearts() >= 10 && s.Seen(p.Scene(10)) {
		return "Mang cơi trầu đỏ tới được rồi."
	}
	if man := s.Suitor(p.ID); s.Duyen[p.ID] >= 200 && man != "" {
		return g.DB.People[man].Name + [3]string{" cũng hay ghé chỗ cô ấy.", " với cô ấy dạo này thân lắm.", " sắp ngỏ lời với cô ấy rồi."}[min(2, (s.Duyen[p.ID]-200)/250)]
	}
	return ""
}

// sevenTasks is the last page of the lady of the spring.
func (g *Game) sevenTasks(y int) {
	p := &g.P
	p.T("Bảy việc của suối", 424, y, red)
	y += 16
	for _, t := range g.S.Tasks() {
		c := sub
		if t.Have >= t.Need {
			c = green
		}
		l := g.A.F.Wrap(t.Text, 146)
		for i, s := range l {
			p.T(s, 424, y+i*12, ink)
		}
		p.TR(fmt.Sprintf("%d/%d", t.Have, t.Need), 612, y, c)
		y += len(l)*12 + 3
	}
}

// ---------------------------------------------------------------- the family

type household struct{ hits hits }

func (q *household) Update(g *Game) { g.closing(q.hits, 2) }

func (q *household) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	p.Board(410, 18, 216, 330)
	q.hits = q.hits[:0]
	g.bookTabs(&q.hits, 2)
	if s.Wife != nil {
		q.home(g)
		return
	}
	y := 54
	for _, w := range g.DB.Folk {
		if !w.Love || w.Kind == "than" && !s.Rel(w.ID).Met {
			continue
		}
		r := s.Rel(w.ID)
		p.Row(24, y, 366, s.Fiancee == w.ID)
		h := g.A.Head(w.Index, 27)
		if r.Met {
			p.Draw(h, 32, y+3)
		} else {
			p.DrawTint(h, 32, y+3, gfx.RGB(0xb89870), 255)
		}
		p.T(w.Title(), 66, y+5, ink)
		note := ""
		switch o := s.Spouse(w.ID); {
		case !r.Met:
			note = "Chưa gặp"
		case o != "":
			note = "Đã cưới " + g.DB.People[o].Name
		case s.Count["hen:"+w.ID] > 0:
			note = "Sắp cưới " + g.DB.People[s.Suitor(w.ID)].Name
		case s.Fiancee == w.ID:
			note = fmt.Sprintf("Mình cưới nhau sau %d ngày nữa", s.WedDay-s.Day)
		default:
			note = data.Upper(w.Job)
			if t := s.Next(w); t != nil {
				note = "Có chuyện đang chờ ở " + g.DB.Maps[t.Map].Name
			} else if man := s.Suitor(w.ID); man != "" && s.Duyen[w.ID] >= 200 {
				note = g.DB.People[man].Name + " cũng hay ghé thăm"
			}
		}
		p.T(note, 66, y+19, sub)
		p.Hearts(268, y+12, r.Hearts())
		y += 37
	}
	p.BigLeaf(518, 28, "Muốn cưới vợ")
	most := 0
	for _, w := range g.DB.Folk {
		if w.Love && s.Spouse(w.ID) == "" {
			most = max(most, s.Rel(w.ID).Hearts())
		}
	}
	y = 72
	for _, l := range []struct {
		ok   bool
		text string
	}{{most >= 10, "Có một người thương mình trọn mười tim, và đã kể cho mình nghe hết chuyện của cô ấy."}, {s.Count["nha"] >= 2, "Nhà bậc 3, đủ rộng cho hai người. Nhờ xưởng mộc nới nhà."}, {s.Has("coi_trau") > 0 || s.Fiancee != "", "Cơi trầu đỏ. Bà Đong ở tạp hóa để dành cho người sắp hỏi vợ."}} {
		p.Slot(424, y, 14, false, false, 0)
		if l.ok {
			p.T("x", 428, y+3, green)
		}
		for _, t := range g.A.F.Wrap(l.text, 164) {
			p.T(t, 444, y+3, ink)
			y += 13
		}
		y += 10
	}
	p.Fill(424, y, 188, 1, line)
	for i, t := range g.A.F.Wrap("Cô nào cũng có người khác để ý. Mình chậm chân thì họ cưới nhau. Tám tim là cô ấy đã chọn mình.", 186) {
		p.T(t, 424, y+8+i*13, sub)
	}
}

// home is the page of a married man: his wife, their mood, the children.
func (q *household) home(g *Game) {
	p, s, w := &g.P, g.S, g.S.Wife
	who := g.DB.People[w.ID]
	b := g.A.Bust(who.Index)
	p.Fill(28, 54, 150, 116, gfx.RGB(0xf8d8dc))
	p.DrawTint(b, 54, 57, night, 60)
	p.Draw(b, 50, 54)
	p.Fill(28, 169, 150, 1, edge)
	p.BigLeaf(103, 162, who.Title())
	y := 58
	row := func(a, b string, c gfx.Color) {
		p.T(a, 192, y, sub)
		for _, l := range g.A.F.Wrap(b, 128) {
			p.T(l, 256, y, c)
			y += 13
		}
		y += 5
	}
	days := s.Day - w.Day
	row("Cưới được", fmt.Sprintf("%d ngày", days), ink)
	mood, c := "đang vui", green
	switch {
	case w.Gone > 0:
		mood, c = "về nhà ngoại rồi, phải tới đón", red
	case w.Mood < 30:
		mood, c = "đang giận", red
	case w.Mood < 70:
		mood, c = "bình thường", ink
	}
	row("Tâm trạng", mood, c)
	p.Fill(192, y, 190, 9, edge)
	p.Fill(193, y+1, 188, 7, line)
	p.Fill(193, y+1, 188*w.Mood/100, 7, gfx.RGB(map[bool]uint32{true: 0x58c84c, false: 0xf0704c}[w.Mood >= 30]))
	y += 18
	if w.Due > 0 {
		row("Tin vui", fmt.Sprintf("còn chừng %d ngày nữa có em bé", max(1, w.Due-s.Day)), red)
	}
	for _, c := range g.DB.Chores {
		if c.ID == w.ID {
			row("Việc nhà", c.Desc, ink)
		}
	}
	p.Fill(28, 204, 354, 1, line)
	if len(s.Kids) == 0 {
		t := "Chưa có con. Nhà bậc 4 có phòng cho con, vợ chồng vui vẻ thì sẽ có tin."
		if s.Count["nha"] >= 3 {
			t = "Chưa có con. Phòng nhỏ có nôi vẫn để dành."
		}
		for i, l := range g.A.F.Wrap(t, 340) {
			p.T(l, 34, 216+i*14, sub)
		}
	}
	for i, k := range s.Kids {
		x := 28 + i*180
		q := s.KidPerson(i)
		p.Fill(x, 212, 172, 124, gfx.RGB([2]uint32{0xd8ecfa, 0xfbe0e8}[b2i(k.Girl)]))
		sex := map[bool]string{true: "nu", false: "nam"}[k.Girl]
		var pic gfx.Sprite
		switch s.Growth(k) {
		case sim.Cradle:
			pic = g.A.Twice(g.A.S("a/em_be." + sex))
		case sim.Crawls:
			pic = g.A.Twice(g.A.S("a/be_bo." + sex + ".trai.0"))
		default:
			f, _ := g.A.Folk(g.A.Row(q), 0, 0)
			pic = g.A.Twice(f.Sub(2, 0, 26, f.H))
		}
		p.Oval(x+40, 326, 20, 4, night, 50)
		p.Draw(pic, x+40-pic.W/2, 328-pic.H)
		p.T(k.Name, x+84, 222, ink)
		p.T(map[bool]string{true: "Con gái", false: "Con trai"}[k.Girl], x+84, 238, sub)
		p.T(fmt.Sprintf("%d ngày tuổi", s.Age(k)), x+84, 252, sub)
		p.T([4]string{"còn nằm nôi", "biết bò rồi", "chập chững đi", "chạy khắp làng"}[s.Growth(k)], x+84, 266, sub)
		if n := s.Rel(q.ID).Hearts(); s.Growth(k) > sim.Cradle {
			p.Draw(g.A.S("u/tim"), x+84, 282)
			p.T(fmt.Sprintf("%d tim", n), x+100, 284, red)
		}
	}
	p.BigLeaf(518, 28, "Trong nhà")
	y = 72
	for _, l := range []string{"Mỗi ngày nói với nhau một câu, thỉnh thoảng có món quà, về nhà trước nửa đêm.", "Quên sinh nhật hay ngày cưới là giận lâu. Xem lịch cho chắc.", "Vợ vui thì sáng ra có món ăn, có người tưới giúp mấy luống.", "Giận quá thì cô ấy về nhà ngoại. Tới đón, nói một câu cho phải."} {
		for _, t := range g.A.F.Wrap(l, 180) {
			p.T(t, 430, y, ink)
			y += 13
		}
		y += 9
	}
}

// ---------------------------------------------------------------- things promised

type promises struct{ hits hits }

func (q *promises) Update(g *Game) { g.closing(q.hits, 3) }

func (q *promises) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	p.Board(410, 18, 216, 330)
	q.hits = q.hits[:0]
	g.bookTabs(&q.hits, 3)
	y := 54
	if len(s.Taken) == 0 {
		for i, t := range g.A.F.Wrap("Chưa nhận việc của ai. Xem bảng tin ở sân đình hay ở Xóm Nghề, ai cần gì thì ghi trên đó.", 340) {
			p.T(t, 34, y+10+i*14, sub)
		}
	}
	for _, a := range s.Taken {
		f := g.DB.Favour[a.ID]
		w := g.DB.People[f.Who]
		p.Fill(24, y, 366, 45, edge)
		p.Fill(25, y+1, 364, 43, gfx.RGB(0xfffdf4))
		p.Draw(g.A.Head(w.Index, 27), 32, y+10)
		p.T(w.Title(), 66, y+7, ink)
		p.TR(daysLeft(a.Till, s.Day), 380, y+7, red)
		p.Mid(g.favourIcon(f), 64, y+21, 20)
		if f.To != "" {
			p.T("Đưa gói đồ cho "+g.DB.People[f.To].Name, 90, y+26, ink)
		} else {
			have := min(f.N, s.Brought(f.Item))
			p.T("Cần "+g.wants(f), 90, y+26, ink)
			p.TR(fmt.Sprintf("đã có %d", have), 380, y+26, map[bool]gfx.Color{true: green, false: sub}[have >= f.N])
		}
		y += 48
	}
	p.T(fmt.Sprintf("Đã giúp %d việc.", s.Count["giup"]), 28, 334, sub)
	p.BigLeaf(518, 28, "Đang chờ")
	y = 72
	row := func(head, text string) {
		p.T(head, 424, y, red)
		y += 14
		for _, t := range g.A.F.Wrap(text, 184) {
			p.T(t, 424, y, ink)
			y += 13
		}
		y += 8
	}
	if b := s.Bulk; b != nil && s.Count["dang_dat"] > 0 {
		row("Thuyền trưởng Sóng", fmt.Sprintf("Còn %d %s, bỏ vào thùng gửi bán trước ngày %s.", b.Left, data.Lower(g.DB.Items[b.Item].Name), dateOf(b.Till)))
	}
	if s.Dig != nil {
		row("Bản đồ của ông nội", "Cầm bản đồ trên tay rồi bấm "+g.keyName(BAlt)+" để đọc. Tới nơi thì dùng cuốc.")
	}
	if o := s.Order; o != nil {
		row("Lò rèn", s.Item(o.Tool).Name+map[bool]string{true: " rèn xong rồi, tới lấy.", false: ", " + daysLeft(o.Day, s.Day) + " là xong."}[o.Day <= s.Day])
	}
	if j := s.Job; j != nil {
		for _, q := range g.DB.Projects {
			if q.ID == j.ID {
				row("Xưởng mộc", q.Name+", "+daysLeft(j.End, s.Day)+" là xong.")
			}
		}
	}
	for _, q := range s.Works() {
		if s.Public != nil && s.Public.ID == q.ID {
			row("Làng cùng làm", q.Name+", "+daysLeft(s.Public.End, s.Day)+" là xong.")
		} else if !s.Stands(q.ID) && s.Lacks(q, "go")+s.Lacks(q, "da")+s.Lacks(q, "tien") < q.Wood+q.Stone+q.Cost {
			row("Làng cùng làm", fmt.Sprintf("%s: còn %d gỗ, %d đá, %s xu.", q.Name, s.Lacks(q, "go"), s.Lacks(q, "da"), Xu(s.Lacks(q, "tien"))))
		}
	}
	var crew []string
	for _, h := range s.Crew {
		if h.Till >= s.Day {
			crew = append(crew, fmt.Sprintf("%s (%s, %s)", g.DB.People[h.ID].Name, map[string]string{"tuoi": "tưới", "gat": "hái", "chan": "chăm"}[h.Job], daysLeft(h.Till, s.Day)))
		}
	}
	if len(crew) > 0 {
		row("Tí hon làm thuê", strings.Join(crew, ", ")+".")
	}
	if w := s.Fiancee; w != "" {
		row("Ngày cưới", fmt.Sprintf("%s, còn %d ngày.", g.DB.People[w].Name, s.WedDay-s.Day))
	}
	if y == 72 {
		p.TC("Không có gì phải chờ.", 518, 90, sub)
	}
}
