package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
)

// shop is the counter: goods on the left, the bag on the right, the price below.
type shop struct {
	sh    *data.Shop
	who   *data.Person
	then  func()
	tab   int
	cur   int
	n     int
	count bool // choosing how many
	goods []sim.Good
	hits  hits
	word  string
}

func newShop(g *Game, sh *data.Shop, who *data.Person, then func()) *shop {
	s := &shop{sh: sh, who: who, then: then, n: 1}
	s.word = sh.Hello[(g.S.Day+1)%len(sh.Hello)]
	s.load(g)
	return s
}

func (s *shop) Covers() bool { return true }

func (s *shop) load(g *Game) {
	s.goods = g.S.Goods(s.sh.Groups[s.tab].Goods)
	s.cur, s.n = min(s.cur, max(0, len(s.goods)-1)), 1
}

// most is how many can be bought: money, room and ninety-nine.
func (s *shop) most(g *Game) int {
	if len(s.goods) == 0 {
		return 0
	}
	q := s.goods[s.cur]
	n := min(99, g.S.Money/max(1, q.Cost))
	if q.Item.Kind == "nang_cap" {
		return min(1, n)
	}
	return min(n, g.S.Room(q.Item.ID, 0))
}

func (s *shop) Update(g *Game) {
	in := &g.In
	id := -1
	if in.Moved {
		id = s.hits.at(in.MX, in.MY)
	}
	if in.Click {
		switch {
		case id >= 100 && id < 110:
			s.tab, s.cur, s.count = id-100, 0, false
			s.load(g)
			g.Snd.Play("chon")
		case id >= 0 && id < 100:
			if s.cur != id {
				s.cur, s.n = id, 1
			}
			s.count = true
			g.Snd.Play("chon")
		case id == 200:
			s.n = max(1, s.n-1)
		case id == 201:
			s.n = max(1, min(s.most(g), s.n+1))
		case id == 202:
			s.buy(g)
		}
		return
	}
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		if s.count {
			s.count = false
			return
		}
		g.Pop()
		if s.then != nil {
			s.then()
		}
	case g.hit(BNext) || g.hit(BPrev):
		k := 1
		if g.hit(BPrev) {
			k = len(s.sh.Groups) - 1
		}
		s.tab, s.cur, s.count = (s.tab+k)%len(s.sh.Groups), 0, false
		s.load(g)
		g.Snd.Play("chon")
	case s.count:
		d := 0
		switch {
		case g.rep(BLeft):
			d = -1
		case g.rep(BRight):
			d = 1
		case g.rep(BDown):
			d = -10
		case g.rep(BUp):
			d = 10
		case g.hit(BOk):
			s.buy(g)
			return
		}
		if d != 0 {
			s.n = max(1, min(max(1, s.most(g)), s.n+d))
			g.Snd.Play("chon")
		}
	default:
		old := s.cur
		switch {
		case g.rep(BLeft) && s.cur%2 == 1:
			s.cur--
		case g.rep(BRight) && s.cur%2 == 0 && s.cur+1 < len(s.goods):
			s.cur++
		case g.rep(BUp) && s.cur > 1:
			s.cur -= 2
		case g.rep(BDown) && s.cur+2 < len(s.goods):
			s.cur += 2
		case g.hit(BOk) && len(s.goods) > 0:
			s.count = true
			g.Snd.Play("dong_y")
		}
		if old != s.cur {
			s.n = 1
			g.Snd.Play("chon")
		}
	}
}

func (s *shop) buy(g *Game) {
	if len(s.goods) == 0 {
		return
	}
	q := s.goods[s.cur]
	if why := g.S.Buy(q, s.n); why != "" {
		g.Snd.Play("sai")
		s.word = why
		return
	}
	g.Snd.Play("tien")
	s.word = [4]string{"Cảm ơn nhé, lần sau lại ghé!", "Đủ chưa, còn cần gì nữa không?", "Của đây. Cầm cẩn thận.", "Khéo chọn đó!"}[(g.S.Count["buy"]+s.n)%4]
	s.count = false
	s.load(g)
}

func (s *shop) Draw(g *Game) {
	g.Still(gfx.RGB(0xe6b070))
	p := &g.P
	s.hits = s.hits[:0]
	hi, lo := gfx.RGB(0xf6cc92), gfx.RGB(0xc08a50)
	for y := 84; y < 360; y += 9 { // brick wall
		p.Fill(0, y, 640, 9, gfx.RGB(0xe6b070))
		p.Fill(0, y, 640, 1, hi)
		p.Fill(0, y+8, 640, 1, lo)
		for x := y / 9 % 3 * 27; x < 640; x += 82 {
			p.Fill(x, y, 1, 9, lo)
			p.Fill(x+1, y+1, 1, 7, hi)
		}
	}
	bark := gfx.RGB(0x5a352c)
	p.Fill(0, 0, 640, 82, gfx.RGB(0xf7e8c2))
	p.Fill(0, 0, 640, 6, gfx.RGB(0x985532))
	p.Fill(0, 1, 640, 1, gfx.RGB(0xc98348))
	p.Fill(0, 6, 640, 1, bark)
	p.Fill(0, 7, 640, 4, gfx.RGB(0xdcc594))
	shelf := []string{}
	for _, gr := range s.sh.Groups {
		for _, q := range g.S.Goods(gr.Goods) {
			shelf = append(shelf, q.Item.ID)
		}
	}
	for r, sy := range [2]int{38, 70} {
		p.Fill(150, sy, 370, 1, bark)
		p.Fill(150, sy+1, 370, 3, gfx.RGB(0xd9985e))
		p.Fill(150, sy+4, 370, 1, gfx.RGB(0x7a442f))
		p.Shade(150, sy+5, 370, 4, gfx.RGB(0x8a5a34), 76)
		for i, x := 0, 158; x < 500 && len(shelf) > 0; i++ {
			q := g.A.Item(g.DB.Items[shelf[int(hash(i*7+r*50+len(s.sh.ID))*float64(len(shelf)))]])
			if q.H <= 18 && q.W <= 20 {
				p.Draw(q, x, sy-q.H)
				x += q.W + 4 + int(hash(i+r*9)*6)
			}
		}
	}
	for _, x := range [3]int{-4, 144, 518} {
		p.Fill(x, 6, 9, 75, bark)
		p.Fill(x+1, 6, 7, 74, gfx.RGB(0xc98348))
		p.Fill(x+1, 6, 1, 74, gfx.RGB(0xeeb478))
		p.Fill(x+7, 6, 1, 74, gfx.RGB(0x985532))
	}
	p.Fill(0, 80, 640, 1, bark)
	p.Fill(0, 81, 640, 5, gfx.RGB(0xa8683e))
	p.Fill(0, 81, 640, 1, gfx.RGB(0xd9985e))
	p.Fill(0, 86, 640, 1, bark)
	b := g.A.Bust(s.who.Index)
	p.DrawTint(b.Sub(0, 0, b.W, 98), 29, 2, gfx.RGB(0x3a2048), 76)
	p.Draw(b.Sub(0, 0, b.W, 101), 25, -1)
	s.speech(g)
	p.Green(532, 6, 102, 28)
	p.Draw(g.A.S("i/xu"), 539, 15)
	p.Large(Xu(g.S.Money), 610, 13, ink, shd, gfx.Right)
	p.T("xu", 615, 19, sub)
	p.Green(532, 39, 102, 19)
	t, part := ClockText(g.S.Clock())
	p.TC(t+" "+part+", "+data.Weekdays[g.S.Weekday()], 583, 46, ink)
	// goods
	sx, sy, sw, sh := 8, 100, 392, 186
	p.Board(sx, sy, sw, sh)
	x := sx + 14
	for i, gr := range s.sh.Groups {
		w := g.A.F.Width(gr.Name) + 16
		e, f, c, sd := edge, gfx.RGB(0xefdcb0), sub, gfx.Color(0)
		if i == s.tab {
			e, f, c, sd = gfx.RGB(0x4a9a44), gfx.RGB(0x6cc050), white, gfx.RGB(0x2a7a42)
		}
		p.Fill(x, sy+16, w, 16, e)
		p.Fill(x+1, sy+17, w-2, 15, f)
		p.Text(g.A.F, gr.Name, x+8, sy+22, gfx.Style{Col: c, Shadow: sd})
		s.hits.add(x, sy+16, w, 16, 100+i)
		x += w + 3
	}
	h := func(v int) string { return fmt.Sprintf("%d:%02d", v/100, v%100) }
	op := "Mở " + h(s.sh.Open[0]) + "–" + h(s.sh.Open[1])
	if len(s.sh.Rest) > 0 {
		op += ", nghỉ " + data.Weekdays[s.sh.Rest[0]]
	}
	p.TR(op, sx+sw-14, sy+21, sub)
	p.Fill(sx+10, sy+32, sw-20, 2, gfx.RGB(0x4a9a44))
	top := max(0, s.cur/2-3) * 2
	for i := top; i < len(s.goods) && i < top+8; i++ {
		q := s.goods[i]
		x, y, w := sx+12+i%2*185, sy+38+(i-top)/2*35, 182
		sel := i == s.cur
		e, f := edge, paper
		if sel {
			e, f = gfx.RGB(0xe0862e), gold
		}
		p.Fill(x+1, y, w-2, 32, e)
		p.Fill(x, y+1, w, 30, e)
		p.Fill(x+1, y+1, w-2, 30, f)
		if sel {
			p.Frame(x-1, y-1, w+2, 34, gfx.RGB(0xa34a24))
		}
		p.Slot(x+3, y+3, 26, false, false, 0)
		p.Mid(g.A.Item(q.Item), x+3, y+3, 26)
		p.Flat(q.Item.Name, x+36, y+6, ink, gfx.Left)
		p.Draw(g.A.S("i/xu"), x+35, y+17)
		p.Flat(Xu(q.Cost), x+49, y+19, red, gfx.Left)
		note := ""
		if c := g.DB.Crops[q.Item.Of]; c != nil && c.Again > 0 {
			note = "hái nhiều đợt"
		}
		if q.Item.Kind == "nang_cap" {
			note = "thêm 8 ô"
		}
		if q.Item.Heal > 0 {
			note = fmt.Sprintf("thể lực +%d", q.Item.Heal)
		}
		p.Flat(note, x+w-6, y+19, sub, gfx.Right)
		s.hits.add(x, y, w, 33, i)
		if sel {
			p.Draw(g.A.S("u/chuon"), x-9, y-4)
		}
	}
	if rows := (len(s.goods) + 1) / 2; rows > 4 { // how far down the list
		p.Fill(sx+sw-11, sy+38, 3, 138, line)
		p.Fill(sx+sw-11, sy+38+138*(top/2)/rows, 3, 138*4/rows, gfx.RGB(0x4a9a44))
	}
	p.BigLeaf(sx+sw/2, sy-12, s.sh.Name)
	// bag
	bx, by, bw, bh := 408, 100, 224, 186
	p.Board(bx, by, bw, bh)
	n, size, cols := len(g.S.Bag), 33, 6
	if n > 24 {
		size, cols = 25, 8
	}
	used := 0
	for i, st := range g.S.Bag {
		X, Y := bx+12+i%cols*size, by+20+i/cols*size
		tint := gfx.Color(0)
		if st.N > 0 && g.itemOf(st).Kind == "dung_cu" {
			tint = gfx.RGB(0xd8ecc0)
		}
		p.Slot(X, Y, size-1, false, st.N == 0, tint)
		if st.N > 0 {
			used++
			p.Mid(g.A.Item(g.itemOf(st)), X, Y, size-1)
			if st.N > 1 {
				p.Num(X+size-1, Y+size-12, st.N)
			}
		}
	}
	p.T(fmt.Sprintf("%d/%d ô", used, n), bx+14, by+bh-20, ink)
	p.BigLeaf(bx+bw/2, by-12, "Túi đồ")
	// what it costs
	p.Board(8, 297, 624, 56)
	if len(s.goods) == 0 {
		p.T("Hôm nay chưa có gì để bán.", 24, 322, sub)
		return
	}
	q := s.goods[s.cur]
	p.Slot(18, 307, 36, false, false, 0)
	p.Mid(g.A.Big("big:"+q.Item.ID, g.A.Item(q.Item)), 18, 307, 36)
	p.Large(q.Item.Name, 64, 309, ink, shd, gfx.Left)
	p.T(q.Item.Desc, 64, 333, sub)
	X := 404
	for k, xx := range [2]int{X, X + 50} {
		e := edge
		if s.count {
			e = gfx.RGB(0xe0862e)
		}
		p.Fill(xx, 311, 17, 17, e)
		p.Fill(xx+1, 312, 15, 15, white)
		for i := 0; i < 5; i++ {
			a := 10 - i
			if k == 1 {
				a = 6 + i
			}
			p.Fill(xx+a, 315+i, 1, 9-2*i, red)
		}
		s.hits.add(xx, 311, 17, 17, 200+k)
	}
	p.Large(fmt.Sprint(s.n), X+34, 312, ink, shd, gfx.Center)
	left := g.S.Money - q.Cost*s.n
	p.T("Tổng "+Xu(q.Cost*s.n)+" xu", X+80, 310, ink)
	c, word := green, "Còn lại "+Xu(left)+" xu"
	if left < 0 {
		c, word = red, "Thiếu "+Xu(-left)+" xu"
	}
	p.T(word, X+80, 324, c)
	p.Shade(568, 312, 54, 32, night, 76)
	p.Fill(567, 308, 54, 32, gfx.RGB(0x8f2f38))
	p.Fill(568, 309, 52, 30, gfx.RGB(0xee4e40))
	p.Fill(568, 309, 52, 2, gfx.RGB(0xff9a80))
	p.Fill(568, 334, 52, 5, gfx.RGB(0xc23a3c))
	p.Large("Mua", 594, 316, white, gfx.RGB(0x8f2f38), gfx.Center)
	s.hits.add(567, 308, 54, 32, 202)
	if s.count {
		p.Frame(565, 306, 58, 36, gold)
	}
}

func (s *shop) speech(g *Game) {
	p := &g.P
	l := g.A.F.Wrap(g.Fill(s.who, s.word), 230)
	w := 0
	for _, q := range l {
		w = max(w, g.A.F.Width(q))
	}
	w += 18
	h := 11 + 14*len(l)
	x, y := 159, 12
	p.Shade(x+2, y+3, w, h, night, 76)
	p.Fill(x+1, y, w-2, h, dark)
	p.Fill(x, y+1, w, h-2, dark)
	p.Fill(x+1, y+1, w-2, h-2, white)
	for i, b := range [7]int{2, 4, 6, 8, 9, 6, 3} {
		p.Fill(x-b, y+h/2-3+i, b+1, 1, dark)
		if b > 2 && i > 0 && i < 6 {
			p.Fill(x-b+2, y+h/2-3+i, b, 1, white)
		}
	}
	for i, q := range l {
		p.Flat(q, x+9, y+8+14*i, ink, gfx.Left)
	}
}
