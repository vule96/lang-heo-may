package scene

import (
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
	"testing"
)

// A full bed of corn can be picked and watered to its middle, with the keys from every side and with the mouse alone.
func TestMiddleOfTheCorn(t *testing.T) {
	g := load(t)
	for _, can := range []bool{false, true} {
		for way := range 6 { // four sides by key, then the mouse: beside a full bed, and with only the middle left
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Min, s.Count["mo_dau"] = 50, 600, 1
			for i := range s.Tiles {
				s.Tiles[i] = sim.Tile{}
			}
			pl := s.Plot("nong_trai")
			cx, cy := pl.X+pl.W/2, pl.Y+pl.H/2
			left := func() (n int) {
				for y := cy - 1; y <= cy+1; y++ {
					for x := cx - 1; x <= cx+1; x++ {
						q := pl.At(x, y)
						n += b2i(!can && q.Ripe || can && !q.Wet)
					}
				}
				return n
			}
			for y := cy - 1; y <= cy+1; y++ {
				for x := cx - 1; x <= cx+1; x++ {
					*pl.At(x, y) = sim.Tile{K: sim.Tilled, Crop: "bap", Age: 15, Ripe: !can, Wet: !can}
				}
			}
			mid := pl.At(cx, cy)
			s.Water = 20
			g.Farm(s)
			g.Peek("play")
			p, b := g.stack[0].(*play), &g.W.Me
			p.at = "nong_trai"
			if p.slot = slices.IndexFunc(s.Bag, func(q sim.Stack) bool { return q.ID == "binh_tuoi" }); !can {
				p.slot = slices.IndexFunc(s.Bag, func(q sim.Stack) bool { return q.ID == "cuoc" })
			}
			g.W.Herd = nil
			X, Y := float64(cx*16+8), float64(cy*16+10)
			side := [4]struct {
				x, y float64
				d    world.Dir
			}{{0, 30, world.Up}, {-30, 0, world.Right}, {30, 0, world.Left}, {0, -29, world.Down}}[way%4]
			g.W.Place("nong_trai", "nha_minh")
			b.X, b.Y, b.Dir = X+side.x, Y+side.y, side.d
			wait := func(n int) {
				for range n {
					g.Update(Input{})
				}
			}
			wait(5)
			done := func() bool { return !can && !mid.Ripe || can && mid.Wet }
			if way < 4 {
				if g.Update(Input{Held: BOk}); true {
					wait(50)
				}
				if left() != 8 || done() {
					t.Errorf("can %v, side %d: the first press leaves %d, the middle done %v", can, way, left(), done())
				}
				g.Update(Input{Held: BOk})
				wait(50)
				if left() != 7 || !done() {
					t.Errorf("can %v, side %d: the second press leaves %d, the middle done %v", can, way, left(), done())
				}
				continue
			}
			if way == 5 {
				for y := cy - 1; y <= cy+1; y++ {
					for x := cx - 1; x <= cx+1; x++ {
						if q := pl.At(x, y); q != mid {
							q.Ripe, q.Wet = false, true
						}
					}
				}
			}
			b.X, b.Y = X+70, Y+60
			wait(60)
			g.Draw()
			was := left()
			k := float64(g.Scale) / float64(g.ViewZ)
			g.Update(Input{Click: true, Held: BOk, MX: int((X - g.cam[0]) / k), MY: int((Y - 2 - g.cam[1]) / k)})
			wait(260)
			if !done() || left() != was-1 {
				t.Errorf("can %v, click %d: %d of %d left, the middle done %v, he is at %.0f %.0f", can, way, left(), was, done(), b.X-X, b.Y-Y)
			}
		}
	}
}
