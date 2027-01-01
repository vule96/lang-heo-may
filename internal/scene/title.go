package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"math/rand/v2"
)

// Version of the game: shown on the first screen, and taken from here by app/build.sh and by the release workflow.
const Version = "1.4.4"

// title is the first screen: the village from the hill above it, its name on a leaf.
type title struct {
	back *still
	cur  int
	hits hits
	info [sim.Slots]sim.Info
	last int // newest save, -1 none
	logo *gfx.Image
	mode int // 0 menu, 1 slots to open, 2 slots for a new farm, 3 names, -1 only the name of the game
	slot int
	name [2]entry
	line int
	kill bool
}

func newTitle(g *Game) *title {
	t := &title{last: -1}
	t.info = sim.List(g.DB, g.Dir)
	for i, n := range t.info {
		if n.Used && (t.last < 0 || n.When.After(t.info[t.last].When)) {
			t.last = i
		}
	}
	if t.last >= 0 {
		g.S = t.info[t.last].State
	} else {
		g.S = sim.New(g.DB, "", "", 1)
	}
	g.W = world.New(g.DB, g.S)
	se := 2 // in autumn blows the wind that the village is called after; with a farm of one's own it is the season there
	if t.last >= 0 {
		se = g.S.Season()
	}
	t.back = g.painted(fmt.Sprint("tua_", se))
	w := g.A.F.Width("Làng Heo May")*2 + 8
	m := gfx.New(w, 34)
	m.Text(g.A.F, "Làng Heo May", 3, 14, gfx.Style{Col: white, Big: true})
	t.logo = gfx.Double(m.Whole())
	t.name = [2]entry{{text: []rune("Vũ")}, {text: []rune("Heo May")}}
	return t
}

func (t *title) menu() []string {
	if t.last >= 0 {
		return []string{"Chơi tiếp", "Mở nông trại khác", "Nông trại mới", "Cài đặt", "Thoát"}
	}
	return []string{"Nông trại mới", "Cài đặt", "Thoát"}
}

func (t *title) Update(g *Game) {
	g.Snd.Music("mo_dau")
	g.Snd.Ambient("chim")
	if g.Busy() {
		return
	}
	switch t.mode {
	case 0:
		t.choose(g, len(t.menu()), 1, func(i int) {
			switch t.menu()[i] {
			case "Chơi tiếp":
				t.open(g, t.last)
			case "Mở nông trại khác":
				t.mode, t.cur = 1, t.last
			case "Nông trại mới":
				t.mode, t.cur = 2, 0
				for i, n := range t.info {
					if !n.Used {
						t.cur = i
						break
					}
				}
			case "Cài đặt":
				g.Push(&pause{set: true})
			case "Thoát":
				g.Quit = true
			}
		}, nil)
	case 1, 2:
		t.choose(g, sim.Slots, 2, func(i int) {
			if t.mode == 1 {
				if t.info[i].Used {
					t.open(g, i)
				} else {
					g.Snd.Play("sai")
				}
				return
			}
			t.slot = i
			if t.info[i].Used {
				g.Ask(nil, "", fmt.Sprintf("Ô này đang có nông trại %s của %s. Bắt đầu lại thì nông trại đó mất. Có chắc không?", t.info[i].State.Farm, t.info[i].State.Name), []string{"Bắt đầu lại ở ô này", "Để tôi chọn ô khác"}, func(k int) {
					if k == 0 {
						t.mode, t.line = 3, 0
					}
				})
				return
			}
			t.mode, t.line = 3, 0
		}, func() { t.mode, t.cur = 0, 0 })
	case 3:
		t.type_(g)
	}
}

// choose moves a cursor over n things in rows of c.
func (t *title) choose(g *Game, n, c int, ok func(int), back func()) {
	if g.In.Moved {
		if i := t.hits.at(g.In.MX, g.In.MY); i >= 0 && i < n {
			t.cur = i
		} else if g.In.Click {
			return
		}
	}
	old := t.cur
	switch {
	case g.rep(BUp) && t.cur >= c:
		t.cur -= c
	case g.rep(BDown):
		t.cur = lower(t.cur, c, n)
	case g.rep(BLeft) && c > 1 && t.cur%c > 0:
		t.cur--
	case g.rep(BRight) && c > 1 && t.cur+1 < n:
		t.cur++
	case g.hit(BOk):
		g.Snd.Play("dong_y")
		ok(t.cur)
	case g.hit(BBack) && back != nil:
		g.Snd.Play("dong")
		back()
	}
	if old != t.cur {
		g.Snd.Play("chon")
	}
}

func (t *title) open(g *Game, i int) {
	g.Fade(func() {
		s, err := sim.Load(g.DB, g.Dir, i)
		if err != nil {
			g.Tell("Không mở được nông trại này: "+err.Error(), nil)
			return
		}
		g.S, g.Slot = s, i
		g.W = world.New(g.DB, s)
		g.W.Place(g.S.House(), "giuong")
		g.Reset(newPlay())
		g.wake()
	})
}

func (t *title) type_(g *Game) {
	if g.In.Click {
		if i := t.hits.at(g.In.MX, g.In.MY); i == 0 || i == 1 {
			t.line = i
		} else if i == 2 {
			t.start(g)
		} else if i == 3 {
			t.mode = 2
		}
		return
	}
	n := &t.name[t.line]
	g.write(n)
	// letters are typed here, so only keys that are not letters steer
	switch {
	case g.In.Pad && g.hit(BLeft|BRight): // a pad cannot type: it leafs through names
		l := [2][]string{{"Vũ", "Nam", "Bình", "Tí", "Long", "Sơn", "Hải", "An"}, {"Heo May", "Gió Đồng", "Ông Nội", "Bờ Tre", "Nắng Mới", "Đồng Xanh"}}[t.line]
		k := 0
		for i, q := range l {
			if q == string(n.text) {
				k = i + 1
			}
		}
		n.text = []rune(l[k%len(l)])
	case g.hit(BUp|BDown) && len(g.In.Text) == 0:
		t.line ^= 1
	case g.hit(BBack):
		t.mode = 2
	case g.hit(BOk) && len(g.In.Text) == 0:
		if t.line == 0 {
			t.line = 1
		} else {
			t.start(g)
		}
	}
}

func (t *title) start(g *Game) {
	if len(t.name[0].text) == 0 || len(t.name[1].text) == 0 {
		g.Snd.Play("sai")
		g.Note("Chưa đặt tên.", gfx.Sprite{})
		return
	}
	g.Snd.Play("dong_y")
	g.Fade(func() { g.Begin(string(t.name[0].text), string(t.name[1].text), t.slot, rand.Uint64()) })
}

// Begin opens a brand new farm with the opening scene.
func (g *Game) Begin(name, farm string, slot int, seed uint64) {
	g.S, g.Slot = sim.New(g.DB, name, farm, seed), slot
	g.W = world.New(g.DB, g.S)
	g.Reset(newPlay())
	g.W.Place("nong_trai", "nha_minh")
	g.Cut("mo_dau", func() {
		g.S.Count["mo_dau"] = 1
		g.W.Place("nong_trai", "nha_minh")
		g.W.Morning()
	})
}

// view glides over the painting; what the wind carries is drawn into it.
func (t *title) view(g *Game) {
	b, w := t.back, float64(g.T)
	b.t++
	pic := b.pics[b.t/b.every%len(b.pics)]
	x, y := float64(pic.W-320)/2*(1-math.Cos(w/1100)), float64(pic.H-180)/2*(1+math.Cos(w/1500))
	cx, cy := g.focus(x, y, 2*float64(g.Scale))
	g.View.Copy(pic, cx, cy)
	se := 2
	if t.last >= 0 {
		se = g.S.Season()
	}
	cols := [4][3]uint32{{0xffc4d8, 0xffe4ee, 0xf890b4}, {0xffffff, 0xf4fce0, 0xfff4b0}, {0xf08c30, 0xfcc840, 0xd85c2c}, {0xffffff, 0xf0f6ff, 0xdce8fc}}[se]
	run, fall := [4]float64{.55, .3, .9, .22}[se], [4]float64{.2, -.06, .24, .42}[se]
	for i := range [4]int{34, 16, 36, 80}[se] {
		k, q := float64(i), .7+float64(i%5)*.16
		px := math.Mod(k*73.7+(w+90*math.Sin(w/260))*run*q+4000, 336) - 8
		py := math.Mod(k*41.3+w*fall*q+5*math.Sin(w/34+k)+4000, 196) - 8
		c := gfx.RGB(cols[i%3])
		if i%4 == 0 || int(w/9+k*3)%4 > 0 { // it turns over in the wind
			g.View.Fill(int(px), int(py), 3-i%2, 1, c)
		}
		g.View.Fill(int(px)+1, int(py)+1-2*(i%2), 1+i%2, 1, c)
	}
}

func (t *title) Draw(g *Game) {
	t.view(g)
	p := &g.P
	t.hits = t.hits[:0]
	if t.mode < 1 || t.mode == 3 {
		lw := t.logo.W + 60
		lf := g.A.leaf(lw/2, 27)
		big := g.A.Big(fmt.Sprint("logo", lw), lf.Whole())
		p.DrawTint(big, 320-big.W/2+4, 26+6, night, 90)
		p.Draw(big, 320-big.W/2, 26)
		p.DrawTint(t.logo.Whole(), 320-t.logo.W/2+3, 17+3, leafDk, 255)
		p.Draw(t.logo.Whole(), 320-t.logo.W/2, 17)
	}
	switch t.mode {
	case 0:
		m := t.menu()
		y := 330 - len(m)*27
		for i, s := range m {
			sel := i == t.cur
			w, X := 176, 320-88
			if sel {
				w, X = 192, 320-96
			}
			p.Shade(X+2, y+3+i*27, w-2, 22, night, 86)
			if sel {
				p.Plate(X, y+i*27, w, 23, gfx.RGB(0xf0a83c), gold, gfx.RGB(0x8a4a1c))
				p.Draw(g.A.S("u/chuon"), X-9, y+2+i*27)
			} else {
				p.Plate(X, y+i*27, w, 23, plateRim, fill, plateDk)
			}
			p.TC(s, 320, y+8+i*27, ink)
			t.hits.add(X, y+i*27, w, 25, i)
		}
		p.Text(g.A.F, "bản "+Version, 634, 348, gfx.Style{Col: white, Shadow: dark, Al: gfx.Right})
	case 1, 2:
		p.Shade(0, 0, 640, 360, night, 90)
		p.Board(20, 34, 600, 300)
		h := "Mở nông trại nào?"
		if t.mode == 2 {
			h = "Chọn ô để lưu"
		}
		p.BigLeaf(320, 20, h)
		for i, n := range t.info {
			X, Y, sel := 36+i%2*286, 58+i/2*50, i == t.cur
			e, f := edge, paper
			if sel {
				e, f = gfx.RGB(0xe0862e), gold
			}
			p.Fill(X, Y, 280, 46, e)
			p.Fill(X+1, Y+1, 278, 44, f)
			p.Fill(X+7, Y+7, 32, 32, gfx.RGB(0xcdeeb0))
			p.Flat(fmt.Sprint(i+1), X+272, Y+6, sub, gfx.Right)
			t.hits.add(X, Y, 282, 48, i)
			if sel {
				p.Draw(g.A.S("u/chuon"), X-8, Y-4)
			}
			if !n.Used {
				p.Flat("Ô trống", X+48, Y+19, sub, gfx.Left)
				continue
			}
			s := n.State
			p.Mid(g.A.Big("mat_nd", g.A.S("u/mat_nd")), X+7, Y+7, 32)
			p.Flat("Nông trại "+s.Farm+", "+s.Name, X+48, Y+8, ink, gfx.Left)
			p.Flat(fmt.Sprintf("Năm %d, mùa %s, ngày %d", s.Year(), data.Seasons[s.Season()], s.Date()), X+48, Y+20, sub, gfx.Left)
			p.Flat(Xu(s.Money)+" xu", X+48, Y+32, green, gfx.Left)
			p.Flat("lưu "+n.When.Format("15:04 2/1/2006"), X+272, Y+32, sub, gfx.Right)
		}
		w := p.Key(36, 314, g.keyName(BBack))
		p.T("Quay lại", 40+w, 315, sub)
	case 3:
		p.Board(170, 176, 300, 146)
		for i, l := range [2]string{"Tên của bạn", "Tên nông trại"} {
			Y := 194 + i*42
			p.T(l, 190, Y, sub)
			e := edge
			if i == t.line {
				e = gfx.RGB(0xe0862e)
			}
			p.Fill(188, Y+12, 264, 20, e)
			p.Fill(189, Y+13, 262, 18, paper)
			name := string(t.name[i].text)
			if i == t.line && !t.name[i].own {
				p.Fill(194, Y+16, g.A.F.Width(name)+4, 12, gold)
			}
			w := p.Flat(name, 196, Y+19, ink, gfx.Left)
			if i == t.line && g.T/20%2 == 0 {
				p.Fill(198+w, Y+16, 1, 12, ink)
			}
			t.hits.add(188, Y+10, 264, 24, i)
		}
		p.Button(190, 284, 110, 20, "Quay lại", false)
		p.Button(316, 284, 136, 20, "Bắt đầu", true)
		t.hits.add(190, 284, 110, 20, 3)
		t.hits.add(316, 284, 136, 20, 2)
	}
}
