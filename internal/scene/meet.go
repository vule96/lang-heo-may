package scene

import (
	"cmp"
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"slices"
	"strconv"
)

// spoken are the numbers people say rather than write.
var spoken = []string{"không", "một", "hai", "ba", "bốn", "năm", "sáu", "bảy", "tám", "chín", "mười"}

// assembly lets the village judge the farm, shows how the years have turned out, and goes on with then.
func (g *Game) assembly(name string, then func()) {
	s := g.S
	e := s.Judge()
	years := fmt.Sprint(s.Count["hop_lang"])
	if n := s.Count["hop_lang"]; n < len(spoken) {
		years = spoken[n]
	}
	vars := map[string]string{"ket": e.ID, "may_nam": years + " năm"}
	if s.Wife != nil {
		vars["em"] = s.Wife.ID
	}
	g.agenda(vars)
	g.CutWith(name, vars, func() { g.Push(&finale{end: e, then: then}) })
}

// opinions are the commands of a scene in which eight people speak, each about the side of the farm he knows best.
func (g *Game) opinions() []string {
	var l []string
	for _, q := range g.DB.Sides {
		var say data.Line
		for _, o := range q.Says {
			if n, _ := strconv.Atoi(o.Tags[0]); g.S.Mark(q.ID) >= n {
				say = o
			}
		}
		l = append(l, "nhay "+q.Who, "cham "+q.ID, "noi "+q.Who+" "+cmp.Or(say.Mood, "vui")+" "+say.Text)
	}
	return l
}

// advice is what the mayor has to say when a year is over: one good word, two things to do better.
func (g *Game) advice() map[string]string {
	l := slices.Clone(g.DB.Sides)
	slices.SortStableFunc(l, func(a, b *data.Side) int { return cmp.Compare(g.S.Mark(a.ID), g.S.Mark(b.ID)) })
	left := "Còn hai năm nữa. Không vội."
	if g.S.Year() == 2 {
		left = "Còn một năm nữa thôi. Mà một năm cũng dài lắm."
	}
	m := map[string]string{"khen": l[len(l)-1].Praise, "khuyen1": l[0].Advice, "khuyen2": l[1].Advice, "con_lai": left}
	g.agenda(m)
	return m
}

// gauge is a bar for a mark of a hundred.
func (p *Pen) gauge(x, y, w, v int) {
	p.Fill(x, y, w, 9, edge)
	p.Fill(x+1, y+1, w-2, 7, line)
	p.Fill(x+1, y+1, (w-2)*min(100, v)/100, 7, gfx.RGB([3]uint32{0xf0704c, 0xf0b83c, 0x58c84c}[b2i(v >= 35)+b2i(v >= 75)]))
}

// tally is the page of the village's book on which the marks are written down while the people speak.
func (g *Game) tally(c *cut) {
	p := &g.P
	const w = 46
	x := 320 - w*4
	p.Shade(x-4, 24, w*8+10, 40, night, 86)
	p.Plate(x-6, 21, w*8+12, 41, gfx.RGB(0xf0c050), fill, gfx.RGB(0x8a5a1c))
	for i, q := range g.DB.Sides {
		X := x + i*w
		if i >= len(c.told) {
			p.DrawEx(g.A.Small(g.A.S(q.Icon), 18), X+14, 27, false, 70)
			p.gauge(X+3, 49, w-6, 0)
			continue
		}
		p.Fit(g.A.S(q.Icon), X+12, 25, 22)
		v := g.S.Mark(q.ID)
		if i == len(c.told)-1 {
			v = v * min(40, c.toldT) / 40
		}
		p.gauge(X+3, 49, w-6, v)
	}
}

// ---------------------------------------------------------------- how it all turned out

// finale is the last page: the title the village gives, the eight marks, the years in numbers and the endings seen so far.
type finale struct {
	end  *data.End
	t    int
	then func()
}

func (q *finale) Covers() bool { return true }

func (q *finale) Update(g *Game) {
	q.t++
	if q.t < 70 || !g.hit(BOk|BBack) && !g.In.Click {
		return
	}
	g.Snd.Play("dong_y")
	g.Pop()
	if g.S.Count["ra_di"] > 0 { // the bus has left; the farm stays as it was this morning
		g.Fade(func() { g.Reset(newTitle(g)) })
		return
	}
	if g.S.Count["dieu_hanh"] == 0 {
		g.S.Count["dieu_hanh"] = 1
		g.Push(newParade(g, q.then))
		return
	}
	q.then()
}

func (q *finale) Draw(g *Game) {
	p, s := &g.P, g.S
	g.village(cast{Map: "nong_trai", X: 330, Y: 230, Clock: 19 * 60})
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(20, 22, 600, 316)
	years := s.Count["hop_lang"]
	p.BigLeaf(320, 8, fmt.Sprintf("Năm thứ %d ở Heo May", years))
	p.Fill(34, 46, 60, 60, edge)
	p.Fill(35, 47, 58, 58, gfx.RGB(0xcdeeb0))
	p.Fit(g.A.Twice(g.A.S(q.end.Icon)), 38, 50, 52)
	p.Large(q.end.Name, 106, 52, red, shd, gfx.Left)
	p.T("Nông trại "+s.Farm+", "+s.Name, 106, 76, ink)
	p.T(q.end.When, 106, 91, sub)
	for i, o := range g.DB.Sides {
		y := 116 + i*26
		p.Fit(g.A.S(o.Icon), 34, y-6, 22)
		p.T(o.Name, 62, y+1, ink)
		v := s.Mark(o.ID)
		p.gauge(140, y, 140, v*min(max(0, q.t-10-i*7), 30)/30)
		if q.t > 40+i*7 {
			p.TR(fmt.Sprint(v), 310, y+1, ink)
		}
	}
	p.Fill(326, 46, 1, 278, line)
	fish, dishes, tales := 0, 0, 0
	for _, f := range g.DB.FishL {
		fish += s.Count["bat:"+f.ID]
	}
	for _, d := range g.DB.Dishes {
		dishes += s.Count["nau:"+d.ID]
	}
	for _, o := range g.DB.OmenL {
		tales += s.Count["chuyen_lan:"+o.ID]
	}
	for i, r := range [][2]string{
		{"Nông sản đã hái", Xu(s.Count["pick"])}, {"Tiền gửi bán", Xu(s.Earned) + " xu"}, {"Cá đã câu", Xu(fish) + " con"},
		{"Món đã nấu", Xu(dishes)}, {"Vật nuôi trong chuồng", fmt.Sprint(len(s.Beasts))}, {"Người thân từ năm tim", fmt.Sprint(s.Friends())},
		{"Lễ hội đã dự", fmt.Sprintf("%d, thắng %d", s.Count["di_hoi"], s.Count["thang_hoi"])}, {"Chuyện lạ đã gặp", fmt.Sprint(tales)}, {"Việc đã giúp", fmt.Sprint(s.Count["giup"])},
	} {
		y := 50 + i*17
		if q.t < 20+i*6 {
			break
		}
		p.T(r[0], 340, y, sub)
		p.TR(r[1], 604, y, ink)
	}
	p.Fill(340, 206, 264, 1, line)
	g.endings(340, 214, 264)
	if q.t > 70 && q.t/30%2 == 0 {
		p.TC(g.keyName(BOk)+map[bool]string{true: ": về màn hình đầu", false: ": chơi tiếp, bao nhiêu năm cũng được"}[s.Count["ra_di"] > 0], 472, 322, red)
	}
}

// endings shows which of the nine ways the player has seen: a row of pictures, dark where there is none yet.
func (g *Game) endings(x, y, w int) {
	p, n := &g.P, 0
	for i, e := range g.DB.Ends {
		X, Y := x+i%5*(w/5), y+16+i/5*42
		seen := g.S.Count["ket:"+e.ID] > 0
		p.Slot(X+(w/5-32)/2, Y, 32, false, !seen, 0)
		ic := g.A.S(e.Icon)
		if seen {
			n++
			p.Fit(ic, X+(w/5-32)/2+2, Y+2, 28)
		} else {
			p.DrawTint(g.A.Small(ic, 24), X+(w/5-24)/2, Y+4, gfx.RGB(0xc8b48c), 255)
		}
	}
	p.T(fmt.Sprintf("Kết cục đã gặp: %d trên %d", n, len(g.DB.Ends)), x, y, sub)
}
