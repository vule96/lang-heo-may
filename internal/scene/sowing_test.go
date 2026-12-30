package scene

import (
	"heomay/internal/sim"
	"heomay/internal/world"
	"testing"
)

// The ground has the seed only when it has come down, and a bag is used up for it once.
func TestSowing(t *testing.T) {
	g := load(t)
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Min, s.Count["mo_dau"] = 11, 600, 1
	pl := s.Plot("nong_trai")
	for i := range pl.T {
		pl.T[i] = sim.Tile{K: sim.Tilled}
	}
	s.Bag[0] = sim.Stack{ID: "hat_cu_cai", N: 2}
	g.Farm(s)
	g.Peek("play")
	p, b := g.stack[0].(*play), &g.W.Me
	g.W.Place("nong_trai", "nha_minh")
	p.at, b.X, b.Y, b.Dir = "nong_trai", float64((pl.X+6)*16+8), float64((pl.Y+5)*16+8), world.Down
	sown := func() (n int) {
		for _, t := range pl.T {
			n += b2i(t.Crop == "cu_cai")
		}
		return n
	}
	for range 3 {
		g.Update(Input{})
	}
	for n := range 2 {
		g.Update(Input{Held: BOk})
		high := false
		for range aloft {
			g.Update(Input{Held: BOk})
			g.Draw()
			high = high || len(p.seed) > 0
		}
		if !high || sown() != 9*n || s.Bag[0].N != 2-n {
			t.Fatalf("throw %d: in the air %v, %d tiles sown, %d bags left", n, high, sown(), s.Bag[0].N)
		}
		for range 60 {
			g.Update(Input{})
		}
		if sown() != 9*(n+1) || p.act != 0 || len(p.seed) != 0 {
			t.Fatalf("throw %d: %d tiles sown, frame %d, %d still in the air", n, sown(), p.act, len(p.seed))
		}
		b.Y += 48
	}
}
