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

	thanks []string // what a stranger says when something is bought
}

func newShop(g *Game, sh *data.Shop, who *data.Person, then func()) *shop {
	s := &shop{sh: sh, who: who, then: then, n: 1}
	s.word = sh.Hello[(g.S.Day+1)%len(sh.Hello)]
	s.load(g)
	return s
}

func (s *shop) Covers() bool { return true }

func (s *shop) load(g *Game) {
	s.goods = g.S.Shelf(s.sh, s.tab)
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
		case g.rep(BDown):
			s.cur = lower(s.cur, 2, len(s.goods))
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
	if q.Item.Kind == "do_nha" {
		s.word = "Món này chở về tận nhà cho. Mở rương, sang Kho nội thất là thấy."
	}
	if n := len(s.thanks); n > 0 {
		s.word = s.thanks[g.S.Count["buy"]%n]
	}
	s.count = false
	s.load(g)
}

func (s *shop) Draw(g *Game) {
	p := &g.P
	s.hits = s.hits[:0]
	shelf := []string{}
	for _, gr := range s.sh.Groups {
		for _, q := range g.S.Goods(gr.Goods) {
			shelf = append(shelf, q.Item.ID)
		}
	}
	g.counter(s.who, s.word, shelf)
	// goods
	sx, sy, sw, sh := 8, 100, 392, 186
	p.Board(sx, sy, sw, sh)
	x := sx + 14
	for i, gr := range s.sh.Groups {
		w := p.Tab(x, sy+16, gr.Name, i == s.tab)
		s.hits.add(x, sy+16, w, 16, 100+i)
		x += w + 3
	}
	h := func(v int) string { return fmt.Sprintf("%d:%02d", v/100, v%100) }
	op := "Mở " + h(s.sh.Open[0]) + "–" + h(s.sh.Open[1])
	if n := len(s.sh.Rest); n > 5 {
		op = "Chợ phiên thứ Bảy, " + h(s.sh.Open[0]) + "–" + h(s.sh.Open[1])
	} else if n > 0 {
		op += ", nghỉ " + data.Weekdays[s.sh.Rest[0]]
	}
	p.TR(op, sx+sw-14, sy+21, sub)
	p.Fill(sx+10, sy+32, sw-20, 2, gfx.RGB(0x4a9a44))
	top := max(0, s.cur/2-3) * 2
	for i := top; i < len(s.goods) && i < top+8; i++ {
		q := s.goods[i]
		x, y, w := sx+12+i%2*185, sy+38+(i-top)/2*35, 182
		sel := i == s.cur
		p.Row(x, y, w, sel)
		p.Slot(x+3, y+3, 26, false, false, 0)
		p.Mid(g.A.Item(q.Item), x+3, y+3, 26)
		p.Flat(q.Item.Name, x+36, y+6, ink, gfx.Left)
		p.Draw(g.A.S("i/xu"), x+35, y+17)
		p.Flat(Xu(q.Cost), x+49, y+19, red, gfx.Left)
		note := ""
		if c := g.DB.Crops[q.Item.Of]; c != nil && c.Again > 0 {
			note = "hái nhiều đợt"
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
	p.Scroll(sx+sw-11, sy+38, 138, top/2, 4, (len(s.goods)+1)/2)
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
		if st.N > 0 && g.itemOf(st).Gear() {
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
	c, word := green, "Còn lại "+Xu(left)
	if left < 0 {
		c, word = red, "Thiếu "+Xu(-left)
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
