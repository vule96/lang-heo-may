package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"strings"
)

// inMine tells whether the player stands in a storey of a mine.
func (g *Game) inMine() bool { return g.W.Me.Map == world.Cave }

// goDown takes the player to a storey behind a dark screen.
func (g *Game) goDown(mine string, n int, then func()) {
	g.Fade(func() {
		g.W.Enter(g.S.Descend(mine, n))
		if then != nil {
			then()
		} else if g.S.Count["day_mo"] == 0 {
			g.S.Count["day_mo"] = 1
			g.Tell("Cuốc nền đất để tìm lối xuống, chỗ nào có hơi lạnh bốc lên thì đào chỗ đó. Búa thì đập đá lấy quặng. Thấy nền nứt chân chim thì tránh ra, sụt đấy. Muốn về cứ leo sợi dây.", nil)
		}
	})
}

// shaft is the door at the back of a mine's entrance: the first storey, or any stop of the lift reached before.
func (g *Game) shaft(mine string) {
	if mine == "mo_thac" && g.S.Count["mo_dong"] > g.S.Day {
		g.Tell("Một sợi dây thừng chăng ngang cửa hầm, treo tấm bảng chữ chú Đá: “ĐANG CHỐNG LẠI CỘT. "+strings.ToUpper(daysLeft(g.S.Count["mo_dong"], g.S.Day))+".”", nil)
		return
	}
	stops := g.S.Stops(mine)
	if len(stops) == 0 {
		g.Ask(nil, "", "Lối xuống tối om, hơi lạnh phả lên. Xuống tầng 1 chứ?", []string{"Xuống", "Thôi"}, func(i int) {
			if i == 0 {
				g.Snd.Play("cua")
				g.goDown(mine, 1, nil)
			}
		})
		return
	}
	g.Push(&lift{mine: mine, stops: append([]int{1}, stops...), cur: len(stops)})
	g.Snd.Play("mo")
}

// climb leaves the mine by the rope.
func (g *Game) climb() {
	f := g.W.Floor
	g.Ask(nil, "", fmt.Sprintf("Đang ở tầng %d. Leo dây lên mặt đất nhé?", f.N), []string{"Leo lên", "Ở lại"}, func(i int) {
		if i == 0 {
			g.leaveMine()
		}
	})
}

func (g *Game) leaveMine() {
	f := g.W.Floor
	g.Snd.Play("day")
	g.Fade(func() { g.W.Place(f.Mine, "xuong"); g.W.Me.Dir = world.Down })
}

// caveHint is what the main button does in a mine: ladder, rope, lift, chest.
func (g *Game) caveHint(x, y float64, tx, ty int) hint {
	f := g.W.Floor
	mx, my := int(g.W.Me.X)>>4, int(g.W.Me.Y-3)>>4
	at := func(X, Y int, s string, do func()) hint {
		return hint{key: BOk, text: s, x: float64(X*16 + 8), y: float64(Y*16 - 14), do: do}
	}
	for _, p := range [2][2]int{{tx, ty}, {mx, my}} {
		c := f.At(p[0], p[1])
		if c == nil {
			continue
		}
		switch c.K {
		case sim.Ladder:
			return at(p[0], p[1], fmt.Sprintf("Xuống tầng %d", f.N+1), func() {
				g.Snd.Play("thang")
				g.goDown(f.Mine, f.N+1, nil)
			})
		case sim.Lift:
			return at(p[0], p[1], "Thang máy", func() {
				g.Push(&lift{mine: f.Mine, stops: append([]int{1}, g.S.Stops(f.Mine)...), cur: f.N / sim.Stop, up: true})
				g.Snd.Play("mo")
			})
		case sim.ShutChest:
			return at(p[0], p[1], "Mở rương", func() { g.openChest(f, c) })
		}
	}
	if g.W.Me.Dir == world.Up && math.Hypot(float64(f.X*16+8)-g.W.Me.X, float64(f.Y*16+10)-g.W.Me.Y) < 17 {
		return at(f.X, f.Y, "Leo dây lên", g.climb)
	}
	return hint{}
}

func (g *Game) openChest(f *sim.Floor, c *sim.Cell) {
	l := g.S.OpenChest(f, c)
	if l.Say != "" {
		g.Refuse()
		g.Tell(l.Say, nil)
		return
	}
	g.Snd.Play("ruong")
	g.Cheer()
	switch {
	case l.Curse != "":
		g.Snd.Play("nguyen")
		g.Feel("ngac", 200)
		g.Tell("Rương mở ra, gió lạnh ùa tới. "+g.S.Item(l.Curse).Name+" dính chặt vào tay, không sao buông ra được. Dưới đáy rương có dòng chữ: “Làm cho hết nợ, rồi mang tới đền.”", nil)
	case l.Dish != nil:
		g.Tell("Trong rương có cuộn giấy cũ, chữ viết tay: cách nấu "+data.Lower(l.Dish.Name)+". Chép vào sổ thôi!", nil)
	case l.Item == "sao_mai":
		g.Tell("Một quả sao mai nằm trên lớp rơm khô, sáng dìu dịu trong bóng tối.", nil)
	case l.Item != "":
		i := g.S.Item(l.Item)
		g.Note("+1 "+i.Name, g.A.Item(i))
	default:
		g.Note("+"+Xu(l.Money)+" xu", g.A.S("i/xu"))
	}
}

// caveStep is a frame of life under the ground: bats, and floors that give way.
func (p *play) caveStep(g *Game) bool {
	f := g.W.Floor
	if b := g.W.StepBats(); b != nil {
		g.S.Heal(-3-f.N/40, 1)
		g.Snd.Play("doi")
		g.Feel("ngac", 40)
		p.shake = 8
		p.burst(b.X, b.Y, 6, gfx.RGB(0x6c5488), gfx.RGB(0x48345c))
		if g.S.Stam == 0 {
			g.S.Tired = min(100, g.S.Tired+8)
		}
	}
	if c := f.At(int(g.W.Me.X)>>4, int(g.W.Me.Y-3)>>4); c != nil && c.K == sim.Crack && !g.Busy() {
		n := g.S.Fall(f)
		g.Snd.Play("sut")
		p.shake = 20
		p.way, p.after = nil, nil
		g.goDown(f.Mine, n, func() {
			g.feel = feeling{net: "choang", pose: Kneel, t: 120}
			g.Tell(fmt.Sprintf("Đất sụt! Rơi một mạch xuống tầng %d. Ê ẩm cả người.", g.W.Floor.N), nil)
		})
		return true
	}
	if g.S.Tired >= 100 {
		g.faint()
		return true
	}
	return false
}

// cave paints a storey: walls, ground and what stands on it.
func (g *Game) cave(cx, cy int, add func(int, func())) {
	v, f, A := g.View, g.W.Floor, g.A
	S := func(n string) gfx.Sprite { return A.S("m/" + f.Look + "." + n) }
	top, edge := S("tran"), S("vien")
	open := func(x, y int) bool { c := f.At(x, y); return c != nil && c.K != sim.Wall }
	for y := cy / 16; y <= min(f.H-1, (cy+v.H)/16+1); y++ {
		for x := max(0, cx/16); x <= min(f.W-1, (cx+v.W)/16); x++ {
			X, Y, c := x*16-cx, y*16-cy, f.At(x, y)
			if c == nil {
				continue
			}
			h := int(hash(x*7+y*131+f.N) * 100)
			if c.K == sim.Wall {
				v.Draw(top, X, Y)
				if open(x-1, y) {
					v.Draw(edge.Sub(0, 0, 2, 16), X, Y)
				}
				if open(x+1, y) {
					v.Draw(edge.Sub(0, 0, 2, 16), X+14, Y)
				}
				if open(x, y-1) {
					v.Draw(edge.Sub(0, 0, 16, 2), X, Y)
				}
				continue
			}
			v.Draw(S(fmt.Sprint("nen", map[bool]int{true: h % 3, false: 3}[h < 88])), X, Y)
			if c.K == sim.Dug {
				v.Draw(S("dao"), X, Y)
			}
			if !open(x, y-1) { // the shadow at the foot of the wall
				v.Shade(X, Y, 16, 5, night, 70)
			}
			if !open(x-1, y) {
				v.Shade(X, Y, 3, 16, night, 50)
			}
			switch c.K {
			case sim.Crack:
				v.Draw(A.S("m/nut"), X, Y)
			case sim.Ladder:
				v.Draw(A.S("m/thang"), X, Y)
			case sim.Earth:
				if c.Item == "@thang" && (g.T+x*37)%260 < 34 { // a breath of air from below now and then
					k := (g.T + x*37) % 260
					for i := 0; i < 4; i++ {
						v.Oval(X+8+int(6*math.Sin(float64(i*2)+float64(k)/9)), Y+10-k/3-i*2, 2, 1, white, uint32(150-k*4))
					}
				}
			}
		}
	}
	for y := max(1, cy/16); y <= min(f.H-1, (cy+v.H)/16+2); y++ { // faces of the walls hang over the ground behind
		for x := max(0, cx/16); x <= min(f.W-1, (cx+v.W)/16); x++ {
			X, Y := x*16-cx, y*16-cy
			if open(x, y) && !open(x, y-1) {
				v.Draw(S(fmt.Sprint("vach", x%3)), X, Y-24)
			}
			c := f.At(x, y)
			switch c.K {
			case sim.Pebble, sim.HardRock, sim.GreatRock:
				s, ore := S(fmt.Sprint("da", int(c.K-sim.Pebble)+1)), A.S("m/q."+c.Item)
				add(y*16+13, func() {
					v.Oval(X+8, Y+13, s.W/2-1, 3, night, 70)
					dx := 0
					if c.Hits > 0 && g.T%40 < 3 {
						dx = 1
					}
					v.Draw(s, X+8-s.W/2+dx, Y+15-s.H)
					if ore.Ok() {
						v.Draw(ore, X+4+dx, Y+13-s.H*2/3)
					}
				})
			case sim.ShutChest, sim.OpenChest:
				s := A.S("m/ruong" + map[bool]string{true: "0", false: "1"}[c.K == sim.ShutChest])
				add(y*16+13, func() { v.Oval(X+8, Y+13, 9, 3, night, 70); v.Draw(s, X-1, Y+14-s.H) })
			case sim.Lift:
				s := A.S("m/thang_may")
				add(y*16+14, func() { v.Oval(X+8, Y+14, 9, 3, night, 70); v.Draw(s, X-1, Y+15-s.H) })
			case sim.Rope:
				s := A.S("m/day")
				add(y*16+1, func() { v.Draw(s, X+5, Y+6-s.H) })
			}
		}
	}
	bat := "m/doi"
	switch f.Look {
	case "bang", "xanh":
		bat = "m/doi_bang"
	case "lua", "sao":
		bat = "m/doi_lua"
	}
	for _, b := range g.W.Bats {
		x, y := int(b.X)-cx, int(b.Y+6*math.Sin(float64(b.T)/9))-cy
		s := A.S(fmt.Sprintf("%s.%d", bat, b.T/6%2))
		add(int(b.Y)+18, func() { v.Oval(x, y+20, 6, 2, night, 60); v.Draw(s, x-s.W/2, y-s.H/2) })
	}
}

// caveLight is the lantern on the hat, and the faint glow of stones worth something.
func (g *Game) caveLight(l *lamps, cx, cy int) {
	f, v := g.W.Floor, g.View
	l.add(v, int(g.W.Me.X)-cx, int(g.W.Me.Y)-14-cy, 132, 1.05)
	for y := max(0, cy/16); y <= min(f.H-1, (cy+v.H)/16+1); y++ {
		for x := max(0, cx/16); x <= min(f.W-1, (cx+v.W)/16); x++ {
			switch c := f.At(x, y); {
			case c.K == sim.Lift || c.K == sim.Ladder:
				l.add(v, x*16+8-cx, y*16+4-cy, 34, .55)
			case c.K >= sim.Pebble && c.K <= sim.GreatRock && g.DB.Items[c.Item].Kind == "da_quy":
				l.add(v, x*16+8-cx, y*16+6-cy, 15, .34+.12*math.Sin(float64(g.T)/20+float64(x)))
			}
		}
	}
}

var caveAir = tint{[3]float64{.34, .32, .46}, [3]float64{0, 0, 6}}

// lift is the panel of the elevator.
type lift struct {
	mine  string
	stops []int
	cur   int
	up    bool // inside a mine: the first button leads to daylight
	hits  hits
}

const liftCols = 9

func (l *lift) Update(g *Game) {
	if g.In.Moved {
		if i := l.hits.at(g.In.MX, g.In.MY); i >= 0 {
			l.cur = i
		} else if g.In.Click {
			g.Pop()
			g.Snd.Play("dong")
			return
		}
	}
	old := l.cur
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		return
	case g.hit(BOk):
		g.Pop()
		g.Snd.Play("thang_may")
		if l.up && l.cur == 0 {
			g.leaveMine()
			return
		}
		g.goDown(l.mine, l.stops[l.cur], nil)
		return
	case g.rep(BLeft):
		l.cur = max(0, l.cur-1)
	case g.rep(BRight):
		l.cur = min(len(l.stops)-1, l.cur+1)
	case g.rep(BUp) && l.cur >= liftCols:
		l.cur -= liftCols
	case g.rep(BDown) && l.cur+liftCols < len(l.stops):
		l.cur += liftCols
	}
	if old != l.cur {
		g.Snd.Play("chon")
	}
}

func (l *lift) Draw(g *Game) {
	p := &g.P
	l.hits = l.hits[:0]
	p.Shade(0, 0, 640, 360, night, 120)
	rows := (len(l.stops) + liftCols - 1) / liftCols
	w, h := liftCols*46+30, rows*28+62
	x, y := 320-w/2, 180-h/2
	p.Board(x, y, w, h)
	p.BigLeaf(320, y-14, g.DB.Mines[l.mine].Name)
	for i, n := range l.stops {
		X, Y := x+16+i%liftCols*46, y+26+i/liftCols*28
		s := fmt.Sprint(n)
		if l.up && i == 0 {
			s = "Lên"
		}
		p.Button(X, Y, 42, 23, s, i == l.cur)
		l.hits.add(X, Y, 44, 25, i)
	}
	p.TC(fmt.Sprintf("Sâu nhất đã tới: tầng %d", g.S.Count["sau:"+l.mine]), 320, y+h-22, sub)
}
