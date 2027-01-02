package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"strings"
)

// ---------------------------------------------------------------- the board in the square

// notices are the papers people have pinned up, and what goes on in the village.
type notices struct {
	cur  int
	hits hits
}

func (n *notices) Update(g *Game) {
	s := g.S
	if g.hit(BBack | BMenu) {
		g.Snd.Play("dong")
		g.Pop()
		return
	}
	take := func() {
		if n.cur >= len(s.Board) {
			return
		}
		if g.promise(n.cur) {
			n.cur = max(0, min(n.cur, len(s.Board)-1))
		}
	}
	if g.In.Moved || g.In.Click {
		if i := n.hits.at(g.In.MX, g.In.MY); i >= 0 {
			if i < 100 {
				n.cur = i
			} else if g.In.Click {
				take()
			}
			return
		}
	}
	old := n.cur
	switch {
	case g.rep(BLeft) && n.cur%2 == 1:
		n.cur--
	case g.rep(BRight) && n.cur%2 == 0:
		n.cur++
	case g.rep(BUp):
		n.cur -= 2
	case g.rep(BDown):
		n.cur = lower(n.cur, 2, len(s.Board))
	case g.hit(BOk):
		take()
	}
	if n.cur < 0 || n.cur >= len(s.Board) {
		n.cur = old
	} else if n.cur != old {
		g.Snd.Play("chon")
	}
}

// wants names what a favour asks for: "3 trứng gà".
func (g *Game) wants(f *data.Favour) string {
	if f.To != "" {
		return "gói đồ"
	}
	return fmt.Sprintf("%d %s", f.N, data.Lower(g.DB.Items[f.Item].Name))
}

func (g *Game) favourIcon(f *data.Favour) gfx.Sprite {
	if f.To != "" {
		return g.A.S("i/goi_do")
	}
	return g.A.Item(g.DB.Items[f.Item])
}

func daysLeft(till, today int) string {
	switch n := till - today; {
	case n <= 0:
		return "hết hôm nay"
	default:
		return fmt.Sprintf("còn %d ngày", n)
	}
}

func (n *notices) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	p.BigLeaf(207, 4, "Bảng tin làng")
	n.hits = n.hits[:0]
	for i := range 4 {
		x, y := 28+i%2*182, 44+i/2*104
		if i >= len(s.Board) {
			p.Fill(x, y, 176, 98, gfx.RGB(0xecd9a8))
			p.TC("(chỗ trống)", x+88, y+44, gfx.RGB(0xb89870))
			continue
		}
		a := s.Board[i]
		f := g.DB.Favour[a.ID]
		q := g.DB.People[f.Who]
		p.Shade(x+3, y+4, 175, 98, night, 60)
		c := gfx.RGB(0xfff8e4)
		if i == n.cur {
			c = gfx.RGB(0xffeeb0)
			p.Fill(x-2, y-2, 180, 102, gfx.RGB(0xf0a83c))
		}
		p.Fill(x, y, 176, 98, c)
		p.Oval(x+88, y+3, 4, 4, gfx.RGB(0xd83c34), 255)
		p.Fill(x+86, y+1, 2, 2, gfx.RGB(0xffb0a0))
		p.Draw(g.A.Head(g.A.Row(q), 27), x+6, y+10)
		p.T(q.Title(), x+38, y+12, ink)
		p.T(daysLeft(a.Till, s.Day), x+38, y+26, red)
		ic := g.favourIcon(f)
		p.Slot(x+8, y+44, 24, false, false, 0)
		p.Mid(ic, x+8, y+44, 24)
		p.T("Cần "+g.wants(f), x+38, y+46, ink)
		if f.To != "" {
			p.T("Giao cho "+g.DB.People[f.To].Name, x+38, y+60, sub)
		} else {
			have := min(f.N, s.Brought(f.Item))
			p.T(fmt.Sprintf(map[bool]string{true: "Trong kho có %d", false: "Trong túi có %d"}[f.Item == "co_kho"], have), x+38, y+60, map[bool]gfx.Color{true: green, false: sub}[have >= f.N])
		}
		p.Fill(x+8, y+76, 160, 1, line)
		p.Draw(g.A.S("i/xu"), x+8, y+81)
		p.T(Xu(g.S.PayFor(f))+" xu", x+22, y+82, green)
		if f.Gift != "" {
			g2 := g.DB.Items[f.Gift]
			p.Mid(g.A.Small(g.A.Item(g2), 14), x+84, y+79, 16)
			p.T(fmt.Sprintf("%d %s", f.GiftN, data.Lower(g2.Name)), x+102, y+82, ink)
		}
		n.hits.add(x, y, 176, 98, i)
	}
	p.Fill(24, 252, 366, 1, line)
	y := 260
	for _, l := range g.tidings() {
		for _, t := range g.A.F.Wrap(l, 350) {
			if y < 334 {
				p.T(t, 30, y, ink)
				y += 14
			}
		}
	}
	p.Board(410, 18, 216, 330)
	if n.cur >= len(s.Board) {
		for i, t := range g.A.F.Wrap("Hôm nay chưa ai nhờ gì. Quen thêm người trong làng thì bảng này sẽ dày lên.", 184) {
			p.T(t, 426, 60+i*14, sub)
		}
		return
	}
	f := g.DB.Favour[s.Board[n.cur].ID]
	q := g.DB.People[f.Who]
	b := g.A.Bust(q.Index)
	p.Fill(424, 44, 188, 110, gfx.RGB(0xcdeeb0))
	p.DrawTint(b.Sub(0, 0, 106, 112), 469, 45, night, 60)
	p.Draw(b.Sub(0, 0, 106, 112), 465, 42)
	p.Fill(424, 153, 188, 1, edge)
	p.BigLeaf(518, 146, q.Title())
	for i, t := range g.A.F.Wrap(g.Fill(q, f.Ask), 184) {
		p.T(t, 426, 182+i*14, ink)
	}
	p.T(fmt.Sprintf("Đang nhận %d trên %d việc", len(s.Taken), 5), 426, 300, sub)
	p.Button(426, 316, 184, 20, "Nhận việc này", true)
	n.hits.add(426, 316, 184, 20, 100)
}

// tidings are the news of the next days, and what the village is building.
func (g *Game) tidings() []string {
	s := g.S
	var o []string
	for d := 0; d < 4 && len(o) < 3; d++ {
		for _, e := range g.events(s.Day + d) {
			o = append(o, [4]string{"Hôm nay", "Ngày mai", "Ngày kia", "Ba hôm nữa"}[d]+": "+e.Name+".")
		}
		if f := s.FeastOn(s.Day + d); f != nil {
			o = append(o, f.News)
		}
	}
	if j := g.season(); j != nil {
		o = append(o, j.Poster)
	}
	if d := s.Weekday(); d == 4 || d == 5 || (d == 1 || d == 2) && s.Law("cho_hai") != nil {
		o = append(o, g.marketNews())
	}
	if t := g.boatNews(); t != "" {
		o = append(o, t)
	}
	for _, p := range s.Works() {
		if !s.Stands(p.ID) {
			if s.Public != nil && s.Public.ID == p.ID {
				o = append(o, p.Name+": đang làm, "+daysLeft(s.Public.End, s.Day)+".")
			} else if s.Public == nil {
				o = append(o, fmt.Sprintf("%s: còn thiếu %d gỗ, %d đá, %s xu.", p.Name, s.Lacks(p, "go"), s.Lacks(p, "da"), Xu(s.Lacks(p, "tien"))))
			}
		}
	}
	for _, p := range s.Works() {
		if t := g.chipNews(p); t != "" {
			o = append([]string{t}, o...)
		}
	}
	if len(o) == 0 {
		o = append(o, "Mấy hôm tới không có gì đặc biệt. Ai nhặt được chìa khóa kho thóc xin gửi lại ông Thuận.")
	}
	return o
}

// promise takes a favour on and says what comes next.
func (g *Game) promise(i int) bool {
	f := g.DB.Favour[g.S.Board[i].ID]
	if why := g.S.Accept(i); why != "" {
		g.Snd.Play("sai")
		g.Note(why, gfx.Sprite{})
		return false
	}
	g.Snd.Play("giay")
	t := "Đã nhận. Mang " + g.wants(f) + " tới cho " + g.DB.People[f.Who].Name + "."
	if f.To != "" {
		t = "Gói đồ nằm trong túi rồi. Đưa cho " + g.DB.People[f.To].Name + "."
	}
	g.Note(t, g.A.S("i/goi_do"))
	return true
}

// plea: whoever has pinned something on the board says it himself, once a day. chat goes on with the ordinary talk.
func (g *Game) plea(p *data.Person, chat func()) bool {
	for i, a := range g.S.Board {
		f := g.DB.Favour[a.ID]
		if f.Who != p.ID || g.S.Rel(p.ID).Talked {
			continue
		}
		g.S.Greet(p)
		g.Ask(p, "", f.Ask, []string{"Để tôi lo cho", "Bữa khác vậy"}, func(k int) {
			if k == 0 {
				g.promise(i)
			}
			chat()
		})
		return true
	}
	return false
}

// settle finishes a favour with the person ahead, if one can be finished.
func (g *Game) settle(a *world.Actor, end func()) bool {
	k, f := g.S.Owed(a.P.ID)
	if k == nil {
		return false
	}
	asker := g.DB.People[f.Who]
	g.S.Greet(a.P)
	pay := func() {
		left := g.S.Settle(k, f)
		g.Snd.Play("tien")
		a.Bubble, a.BubT = "tim", 120
		g.Feel("vui", 120)
		g.Note(fmt.Sprintf("+%s xu", Xu(g.S.PayFor(f))), g.A.S("i/xu"))
		if f.Gift != "" {
			it := g.DB.Items[f.Gift]
			g.Note(fmt.Sprintf("+%d %s", f.GiftN-left, it.Name), g.A.Item(it))
		}
		end()
	}
	if f.To != "" { // the one who gets the parcel pays for the carrying
		g.Say(a.P, "cuoi", "Gói này của "+asker.Name+" gửi hả? {Toi} chờ mãi. "+g.Fill(asker, f.Thanks), pay)
		return true
	}
	g.Say(a.P, "cuoi", f.Thanks, pay)
	return true
}

// ---------------------------------------------------------------- building together

// gifts is the board where the village collects timber, stone and money for one of its works.
type giving struct {
	w    *data.Public
	row  int
	step int
	hits hits
}

var heaps = [3]struct{ id, name, icon string }{{"go", "Gỗ", "i/go"}, {"da", "Đá", "i/da"}, {"tien", "Tiền công", "i/xu"}}

func (q *giving) amounts() [3]int {
	if q.row == 2 {
		return [3]int{1000, 5000, 1 << 30}
	}
	return [3]int{10, 50, 1 << 30}
}

func (q *giving) Update(g *Game) {
	if g.hit(BBack | BMenu) {
		g.Snd.Play("dong")
		g.Pop()
		return
	}
	give := func() {
		n := g.S.Donate(q.w, heaps[q.row].id, q.amounts()[q.step])
		if n == 0 {
			g.Snd.Play("sai")
			return
		}
		g.Snd.Play(map[bool]string{true: "tien", false: "go"}[q.row == 2])
		if g.S.Public != nil {
			g.Pop()
			g.Snd.Play("vang")
			g.Tell(fmt.Sprintf("Đủ cả rồi! Chú Xoan xắn tay áo: “Sáng mai bắt tay vào làm, %d ngày là xong.” Ông Thuận lấy sổ ra, ghi tên người góp vào trang đầu.", q.w.Days), nil)
		}
	}
	if g.In.Moved || g.In.Click {
		if i := q.hits.at(g.In.MX, g.In.MY); i >= 0 {
			q.row, q.step = i/10, i%10
			if g.In.Click {
				give()
			}
			return
		}
	}
	switch {
	case g.rep(BUp):
		q.row = (q.row + 2) % 3
		g.Snd.Play("chon")
	case g.rep(BDown):
		q.row = (q.row + 1) % 3
		g.Snd.Play("chon")
	case g.rep(BLeft):
		q.step = (q.step + 2) % 3
		g.Snd.Play("chon")
	case g.rep(BRight):
		q.step = (q.step + 1) % 3
		g.Snd.Play("chon")
	case g.hit(BOk):
		give()
	}
}

func (q *giving) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	const x, y, w = 60, 26, 520
	p.Board(x, y, w, 308)
	p.BigLeaf(320, y-14, q.w.Name)
	p.Fill(x+16, y+26, 190, 132, gfx.RGB(0xcdeeb0))
	pic := g.A.S(map[string]string{"cau": "v/cau_moi", "dinh": "n/nha_khach", "ben": "v/thuyen_do", "cho": "v/cong_cho"}[q.w.ID])
	p.Fill(x+16, y+118, 190, 40, gfx.RGB(map[bool]uint32{true: 0x9cd870, false: 0x6cb8ec}[q.w.ID == "dinh" || q.w.ID == "cho"]))
	p.Draw(pic, x+111-pic.W/2, y+144-pic.H)
	for i, t := range g.A.F.Wrap(q.w.Desc, 276) {
		p.T(t, x+220, y+30+i*14, ink)
	}
	p.T(fmt.Sprintf("Góp đủ thì thợ làm %d ngày.", q.w.Days), x+220, y+142, sub)
	q.hits = q.hits[:0]
	for i, h := range heaps {
		Y := y + 172 + i*40
		need := map[string]int{"go": q.w.Wood, "da": q.w.Stone, "tien": q.w.Cost}[h.id]
		got := need - s.Lacks(q.w, h.id)
		sel := i == q.row
		if sel {
			p.Fill(x+12, Y-4, w-24, 36, gold)
		}
		p.Slot(x+18, Y, 28, false, false, 0)
		ic := g.A.S(h.icon)
		p.Mid(ic, x+18, Y, 28)
		p.T(h.name, x+54, Y+2, ink)
		p.Fill(x+54, Y+16, 200, 10, edge)
		p.Fill(x+55, Y+17, 198, 8, line)
		if need > 0 {
			p.Fill(x+55, Y+17, 198*got/need, 8, gfx.RGB(0x58c84c))
			p.Fill(x+55, Y+17, 198*got/need, 2, gfx.RGB(0xa4f078))
			p.Fill(x+55, Y+17, 198*s.Shared(q.w, h.id)/need, 8, gfx.RGB(0xf0a83c)) // the village's part
		}
		p.TR(fmt.Sprintf("%s / %s", Xu(got), Xu(need)), x+254, Y+2, ink)
		have := s.Stock(h.id)
		if h.id == "tien" {
			have = s.Money
		}
		p.T("Mình có "+Xu(have), x+264, Y+17, sub)
		for k := range 3 {
			bx := x + 352 + k*50
			t := "Hết"
			if k < 2 {
				a := [3]int{10, 50}
				if i == 2 {
					a = [3]int{1000, 5000}
				}
				t = "+" + Xu(a[k])
			}
			p.Button(bx, Y+4, 46, 20, t, sel && k == q.step)
			q.hits.add(bx, Y+4, 46, 20, i*10+k)
		}
	}
	p.T("Gỗ, đá lấy trong túi trước, rồi tới trong rương ở nhà.", x+18, y+290, sub)
	if a, b, c := s.Shared(q.w, "go"), s.Shared(q.w, "da"), s.Shared(q.w, "tien"); a+b+c > 0 {
		p.T(fmt.Sprintf("Làng đã góp %d gỗ, %d đá, %s xu.", a, b, Xu(c)), x+220, y+127, gfx.RGB(0xa8642c))
	}
}

// civic opens the board of a public work, or tells how far the men are.
func (g *Game) civic(id string) {
	for _, p := range g.DB.Publics {
		if p.ID != id {
			continue
		}
		switch q := g.S.Public; {
		case q != nil && q.ID == id:
			g.Tell(fmt.Sprintf("%s: thợ đang làm, %s là xong.", p.Name, strings.Replace(daysLeft(q.End, g.S.Day), "hết hôm nay", "sáng mai", 1)), nil)
		case q != nil:
			g.Tell("Thợ cả làng đang dồn sức cho chỗ khác. Xong bên ấy rồi hãy tính tới "+data.Lower(p.Name)+".", nil)
		default:
			g.Snd.Play("mo")
			g.Push(&giving{w: p})
		}
	}
}
