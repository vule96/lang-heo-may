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

var (
	caveAir = tint{[3]float64{.34, .32, .46}, [3]float64{0, 0, 6}}
	hallAir = tint{[3]float64{.62, .58, .70}, [3]float64{0, 0, 8}} // behind the mouth of a mine
)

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
	case g.rep(BDown):
		l.cur = lower(l.cur, liftCols, len(l.stops))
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
