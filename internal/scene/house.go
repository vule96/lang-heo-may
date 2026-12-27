package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

// furniture is a piece the player owns, with what the data say about it.
func (g *Game) furniture(i int) (q *sim.Placed, f *data.Furniture) {
	q = &g.S.Rooms[i]
	return q, g.DB.Furn[q.ID]
}

// facing finds the piece of furniture the player looks at, or -1.
func (g *Game) facing(x, y float64) int {
	for i := range g.S.Rooms {
		q, f := g.furniture(i)
		if !q.Out && f.Kind == "" && x >= float64(q.X-3) && x < float64(q.X+f.W+3) && y > float64(q.Y-17) && y < float64(q.Y+3) {
			return i
		}
	}
	return -1
}

// roomHint is what the main button does with one's own furniture.
func (g *Game) roomHint(x, y float64) hint {
	i := g.facing(x, y)
	if i < 0 {
		return hint{}
	}
	q, f := g.furniture(i)
	h := hint{key: BOk, x: float64(q.X + f.W/2), y: float64(q.Y - f.H - 14)}
	switch q.ID {
	case "chum_to":
		h.text, h.do = "Xem chum", func() { g.Snd.Play("mo"); g.Push(&jars{}) }
	case "bon_tam":
		h.text, h.do = "Ngâm bồn", g.soak
	case "nong_tam":
		return g.trayHint(i, h)
	default:
		h.text, h.do = "Dời "+data.Lower(f.Name), func() { g.Push(newPlacing(g, i)) }
	}
	return h
}

func (g *Game) soak() {
	if g.S.Count["tam"] == g.S.Day+1 {
		g.Tell("Nước nguội rồi. Mai đun nồi khác vậy.", nil)
		return
	}
	g.S.Count["tam"] = g.S.Day + 1
	g.Snd.Play("muc_nuoc")
	g.Fade(func() {
		g.S.Heal(40, -25)
		g.Note("Nước nóng thơm mùi lá bưởi: thể lực +40, bớt mệt.", g.A.S("u/n_nong"))
	})
}

// placing moves one piece about the room until it stands somewhere.
type placing struct {
	i    int
	was  sim.Placed
	x, y int
	bad  string
}

func newPlacing(g *Game, i int) *placing {
	q, f := g.furniture(i)
	p := &placing{i: i, was: *q, x: q.X, y: q.Y}
	if q.Out { // begin near the player, or on the wall over him
		p.x, p.y = int(g.W.Me.X)-f.W/2, int(g.W.Me.Y)+20
		if f.Kind == "tuong" {
			p.y = 34
		}
	}
	q.Out = true // out of the way while it is carried
	g.Snd.Play("chon")
	return p
}

func (p *placing) Update(g *Game) {
	q, f := g.furniture(p.i)
	step := 4
	switch {
	case g.rep(BLeft):
		p.x -= step
	case g.rep(BRight):
		p.x += step
	case g.rep(BUp):
		p.y -= step
	case g.rep(BDown):
		p.y += step
	case g.In.Moved:
		k := float64(g.Scale) / float64(g.ViewZ)
		p.x = int(g.cam[0]+float64(g.In.MX)*k) - f.W/2
		p.y = int(g.cam[1]+float64(g.In.MY)*k) + f.H/2
	}
	m := g.W.Maps[g.S.House()]
	p.x, p.y = min(m.W*16-f.W, max(0, p.x))&^3, min(m.H*16, max(f.H, p.y))&^3
	p.bad = g.S.CanStand(f, p.x, p.y, p.i)
	if f.Kind == "" && p.bad == "" && g.over(f, p.x, p.y) {
		p.bad = "Đè lên chân rồi."
	}
	switch {
	case g.hit(BOk):
		if p.bad != "" {
			g.Snd.Play("sai")
			g.Note(p.bad, gfx.Sprite{})
			return
		}
		g.S.Put(p.i, p.x, p.y)
		g.Snd.Play("dat_do")
		g.Pop()
	case g.hit(BAlt):
		g.Snd.Play("dong")
		g.Note(f.Name+" cất vào kho.", gfx.Sprite{})
		g.Pop()
	case g.hit(BBack):
		*q = p.was
		g.Snd.Play("dong")
		g.Pop()
	}
}

// over tells whether a piece would stand on the player's feet.
func (g *Game) over(f *data.Furniture, x, y int) bool {
	b := g.W.Me
	return int(b.X)+6 > x+2 && int(b.X)-6 < x+f.W-2 && int(b.Y)+1 > y-12 && int(b.Y)-6 < y-1
}

func (p *placing) Draw(g *Game) {
	_, f := g.furniture(p.i)
	x, y := p.x-int(g.cam[0]), p.y-int(g.cam[1])
	c := gfx.RGB(0x58c84c)
	if p.bad != "" {
		c = gfx.RGB(0xe0463c)
	}
	v := g.View
	v.DrawEx(g.A.S(f.Pic), x, y-f.H, false, 215)
	v.Shade(x, y-f.H, f.W, f.H, c, uint32(40+20*math.Sin(float64(g.T)/9)))
	v.Frame(x-1, y-f.H-1, f.W+2, f.H+2, c)
	b := &g.P
	b.Green(130, 318, 380, 34)
	b.TC(f.Name+": "+map[bool]string{true: "đặt được", false: p.bad}[p.bad == ""], 320, 324, map[bool]gfx.Color{true: green, false: red}[p.bad == ""])
	X := 150
	for _, k := range []struct {
		b Btn
		s string
	}{{BOk, "Đặt xuống"}, {BAlt, "Cất vào kho"}, {BBack, "Để lại chỗ cũ"}} {
		X += b.Key(X, 337, g.keyName(k.b)) + 4
		X += b.T(k.s, X, 338, sub) + 16
	}
}

// attic is the store room: every piece one owns, with those that stand in the house marked.
type attic struct {
	cur, top int
	hits     hits
}

const atticCols, atticRows = 5, 4

func (a *attic) Update(g *Game) {
	n, in := len(g.S.Rooms), &g.In
	if in.Moved {
		if i := a.hits.at(in.MX, in.MY); i >= 0 {
			a.cur = i
		} else if in.Click {
			return
		}
	}
	old := a.cur
	switch {
	case g.hit(BBack | BPrev | BNext):
		g.Snd.Play("dong")
		g.Pop()
		return
	case g.hit(BOk) && n > 0:
		g.Pop()
		if _, ok := g.Top().(*bag); ok { // the chest it was opened from
			g.Pop()
		}
		g.Push(newPlacing(g, a.cur))
		return
	case g.rep(BLeft) && a.cur > 0:
		a.cur--
	case g.rep(BRight) && a.cur+1 < n:
		a.cur++
	case (g.rep(BUp) || in.Wheel > 0) && a.cur >= atticCols:
		a.cur -= atticCols
	case (g.rep(BDown) || in.Wheel < 0) && a.cur+atticCols < n:
		a.cur += atticCols
	}
	if old != a.cur {
		g.Snd.Play("chon")
	}
	a.top = max(min(a.top, a.cur/atticCols), a.cur/atticCols-atticRows+1)
}

func (a *attic) Draw(g *Game) {
	p := &g.P
	a.hits = a.hits[:0]
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(40, 34, 560, 312)
	p.BigLeaf(320, 20, "Kho nội thất")
	if len(g.S.Rooms) == 0 {
		p.TC("Chưa có món nào. Xưởng mộc của chú Xoan có bán.", 320, 170, sub)
	}
	for i := a.top * atticCols; i < len(g.S.Rooms) && i < (a.top+atticRows)*atticCols; i++ {
		q, f := g.furniture(i)
		x, y := 54+i%atticCols*106, 56+(i/atticCols-a.top)*66
		e, c := edge, paper
		if i == a.cur {
			e, c = gfx.RGB(0xe0862e), gold
		}
		p.Fill(x, y, 102, 62, e)
		p.Fill(x+1, y+1, 100, 60, c)
		p.Fit(g.A.S(f.Pic), x+29, y+2, 44)
		p.Flat(f.Name, x+51, y+50, ink, gfx.Center)
		if !q.Out {
			p.Fill(x+76, y+3, 23, 11, gfx.RGB(0x6cc050))
			p.Flat("bày", x+88, y+5, white, gfx.Center)
		}
		a.hits.add(x, y, 104, 64, i)
	}
	p.Scroll(588, 56, atticRows*66-6, a.top, atticRows, (len(g.S.Rooms)+atticCols-1)/atticCols)
	x := 54 + p.Key(54, 326, g.keyName(BOk)) + 4
	x += p.T("Mang ra bày, hoặc dời chỗ", x, 327, sub) + 16
	x += p.Key(x, 326, g.keyName(BBack)) + 4
	p.T("Đóng", x, 327, sub)
}

// jars is the corner with the crocks: pickles, wine, jam and tea that get better by waiting.
type jars struct {
	cur  int // the crock
	pick int // what to put into an empty one
	hits hits
}

func (j *jars) brews(g *Game) []*data.Brew {
	var l []*data.Brew
	for _, b := range g.DB.Brews {
		if g.S.Has(b.From) > 0 {
			l = append(l, b)
		}
	}
	return l
}

func (j *jars) Update(g *Game) {
	in, s := &g.In, g.S
	l := j.brews(g)
	act := false
	if in.Moved {
		if id := j.hits.at(in.MX, in.MY); id >= 100 {
			j.pick = id - 100
			act = in.Click
		} else if id >= 0 && in.Click {
			act = j.cur == id && s.Jars[id].N > 0
			j.cur, j.pick = id, 0
			g.Snd.Play("chon")
		}
		if in.Click && !act {
			return
		}
	}
	old, pick := j.cur, j.pick
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		return
	case act || g.hit(BOk):
		q := &s.Jars[j.cur]
		if q.N == 0 {
			if j.pick < len(l) {
				b := l[j.pick]
				n := s.Fill(q, b)
				g.Snd.Play("chum")
				g.Note(fmt.Sprintf("Bỏ %d %s vào chum.", n, data.Lower(g.DB.Items[b.From].Name)), g.A.Item(g.DB.Items[b.From]))
				j.pick = 0
			}
			return
		}
		if _, ok := s.Aged(q); !ok {
			g.Snd.Play("sai")
			g.Note("Chưa được đâu, ít nhất ba ngày.", gfx.Sprite{})
			return
		}
		if st := s.Empty(q); st.N > 0 {
			g.Snd.Play("chum")
			g.Note(fmt.Sprintf("+%d %s", st.N, g.DB.Items[st.ID].Name), g.A.Item(g.DB.Items[st.ID]))
		} else {
			g.Snd.Play("sai")
			g.Note("Túi đồ đầy rồi.", gfx.Sprite{})
		}
		return
	case g.rep(BLeft):
		j.cur, j.pick = max(0, j.cur-1), 0
	case g.rep(BRight):
		j.cur, j.pick = min(len(s.Jars)-1, j.cur+1), 0
	case g.rep(BUp) || in.Wheel > 0:
		j.pick = max(0, j.pick-1)
	case g.rep(BDown) || in.Wheel < 0:
		j.pick = max(0, min(len(l)-1, j.pick+1))
	}
	if old != j.cur || pick != j.pick {
		g.Snd.Play("chon")
	}
}

func (j *jars) Draw(g *Game) {
	p, s := &g.P, g.S
	j.hits = j.hits[:0]
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(60, 40, 520, 304)
	p.BigLeaf(320, 26, "Chum vại trong nhà")
	pot := g.A.Big("chum x2", g.A.S("p/chum_to"))
	n := len(s.Jars)
	for i := range s.Jars {
		q := &s.Jars[i]
		x := 320 - n*40 + i*80
		if i == j.cur {
			p.Fill(x+4, 64, 72, 94, gfx.RGB(0xe0862e))
			p.Fill(x+5, 65, 70, 92, gold)
		}
		p.Oval(x+40, 122, 20, 4, night, 60)
		p.Draw(pot, x+40-pot.W/2, 90)
		j.hits.add(x, 62, 80, 96, i)
		if q.N == 0 {
			p.Flat("trống", x+40, 144, sub, gfx.Center)
			continue
		}
		p.Mid(g.A.Item(g.DB.Items[q.To]), x+28, 68, 24)
		k, ready := s.Aged(q)
		p.Fill(x+12, 132, 56, 6, gfx.RGB(0x5a352c))
		p.Fill(x+13, 133, 54, 4, line)
		p.Fill(x+13, 133, min(54, (s.Day-q.Day)*54/28), 4, gfx.RGB(0xf0a83c))
		for _, d := range [4]int{3, 7, 14, 28} {
			p.Fill(x+12+d*54/28, 132, 1, 6, gfx.RGB(0x5a352c))
		}
		p.Star(x+58, 72, k)
		t := fmt.Sprintf("%d ngày", s.Day-q.Day)
		if ready {
			t = [4]string{"ăn được", "ngon", "hảo hạng", "vàng"}[k]
		}
		p.Flat(t, x+40, 144, ink, gfx.Center)
	}
	p.Fill(74, 164, 492, 1, edge)
	q := &s.Jars[j.cur]
	if q.N > 0 {
		i := g.DB.Items[q.To]
		k, ready := s.Aged(q)
		p.Slot(84, 178, 44, false, false, 0)
		p.Fit(g.A.Twice(g.A.Item(i)), 84, 178, 44)
		p.Large(fmt.Sprintf("%s × %d", i.Name, q.N), 140, 180, ink, shd, gfx.Left)
		p.T(i.Desc, 140, 206, sub)
		next := ""
		for _, d := range [4]int{3, 7, 14, 28} {
			if w := d - (s.Day - q.Day); w > 0 {
				next = fmt.Sprintf("Thêm %d ngày nữa thì %s.", w, map[int]string{3: "ăn được", 7: "ngon", 14: "hảo hạng", 28: "thành hạng vàng"}[d])
				break
			}
		}
		if next == "" {
			next = "Để bao lâu nữa cũng chỉ ngon tới vậy thôi."
		}
		p.T(fmt.Sprintf("Mỗi món bán được %s xu. %s", Xu(s.Price(q.To, k)), next), 140, 224, ink)
		if ready {
			p.RedButton(260, 262, 120, 26, "Lấy ra hết")
			j.hits.add(260, 262, 120, 26, j.cur)
		}
	} else if l := j.brews(g); len(l) == 0 {
		p.TC("Trong túi chưa có gì để bỏ vào chum.", 320, 200, sub)
		p.TC("Củ cải, dưa leo, trứng vịt thì muối. Quả thì ngâm rượu hoặc làm mứt. Búp chè thì ủ.", 320, 218, sub)
	} else {
		p.T("Bỏ gì vào chum? Mỗi chum chứa được 20.", 84, 174, ink)
		top := max(0, min(j.pick-1, len(l)-4))
		for i := top; i < len(l) && i < top+4; i++ {
			a, b := g.DB.Items[l[i].From], g.DB.Items[l[i].To]
			y := 190 + (i-top)*34
			p.Row(84, y, 460, i == j.pick)
			p.Mid(g.A.Item(a), 90, y+4, 24)
			p.Flat(fmt.Sprintf("%s × %d", a.Name, min(sim.JarSize, s.Has(a.ID))), 120, y+13, ink, gfx.Left)
			p.Draw(g.A.S("u/mui_ten"), 268, y+10)
			p.Mid(g.A.Item(b), 296, y+4, 24)
			p.Flat(b.Name, 326, y+13, ink, gfx.Left)
			p.Flat(fmt.Sprintf("bán được %s xu", Xu(b.Price)), 536, y+13, green, gfx.Right)
			j.hits.add(84, y, 460, 33, 100+i)
		}
		p.Scroll(552, 190, 134, top, 4, len(l))
	}
	x := 84 + p.Key(84, 326, g.keyName(BOk)) + 4
	x += p.T(map[bool]string{true: "Lấy ra", false: "Bỏ vào chum"}[q.N > 0], x, 327, sub) + 16
	x += p.Key(x, 326, g.keyName(BBack)) + 4
	p.T("Đóng", x, 327, sub)
}

// roomThings are the player's own pieces as things of the map.
func (g *Game) roomThings(m *world.Map) []world.Thing {
	if m.ID != g.S.House() {
		return nil
	}
	var o []world.Thing
	for _, kind := range [3]string{"tham", "tuong", ""} {
		for i := range g.S.Rooms {
			if q, f := g.furniture(i); !q.Out && f.Kind == kind {
				name := f.Pic[2:]
				if q.ID == "nong_tam" {
					name = g.trayPic(i)[2:]
				}
				o = append(o, world.Thing{Name: name, X: q.X, Y: q.Y - f.H, Flat: kind != ""})
			}
		}
	}
	return o
}
