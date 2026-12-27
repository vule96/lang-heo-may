package world

import (
	"heomay/internal/data"
	"heomay/internal/sim"
	"math"
	"math/rand/v2"
	"strings"
)

// Cave is the name of the map that stands for whatever storey the player is in.
const Cave = "ham"

// Bat flutters about and scatters one's strength when it bumps into somebody.
type Bat struct {
	X, Y   float64
	vx, vy float64
	Rest   int // frames it stays away after a hit or a scare
	T      int
}

// Enter makes a storey of a mine into a map and puts the player at the rope.
func (w *World) Enter(f *sim.Floor) {
	ground, block := make([]string, f.H), make([]string, f.H*2)
	for y := range ground {
		var g, b strings.Builder
		for x := 0; x < f.W; x++ {
			if f.At(x, y).K == sim.Wall {
				g.WriteByte('k')
				b.WriteString("##")
			} else {
				g.WriteByte('f')
				b.WriteString("..")
			}
		}
		ground[y], block[y*2], block[y*2+1] = g.String(), b.String(), b.String()
	}
	m := open(&data.Map{ID: Cave, Name: w.DB.Mines[f.Mine].Name, W: f.W, H: f.H, Ground: ground, Block: block})
	m.Extra = func(x, y int) bool {
		c := f.At(x>>4, y>>4)
		return c == nil || c.Solid()
	}
	m.Places["cua"] = Spot{float64(f.X*16 + 8), float64(f.Y*16 + 12), Down}
	w.Maps[Cave], w.Floor = m, f
	w.Bats = w.Bats[:0]
	r := rand.New(rand.NewPCG(uint64(f.N), uint64(w.S.Day)))
	for i := 0; i < f.Bats*20 && len(w.Bats) < f.Bats; i++ {
		x, y := r.IntN(f.W), r.IntN(f.H)
		if c := f.At(x, y); c.K != sim.Wall && max(abs(x-f.X), abs(y-f.Y)) > 6 {
			w.Bats = append(w.Bats, &Bat{X: float64(x*16 + 8), Y: float64(y*16 + 8), T: r.IntN(200)})
		}
	}
	w.Place(Cave, "cua")
}

// StepBats flies the bats one frame and returns the one that has just hit the player.
func (w *World) StepBats() (hit *Bat) {
	for _, b := range w.Bats {
		b.T++
		dx, dy := w.Me.X-b.X, w.Me.Y-18-b.Y
		d := math.Hypot(dx, dy)
		ax, ay := math.Sin(float64(b.T)/23), math.Cos(float64(b.T)/31) // wanders, and drifts to a light it has noticed
		if b.Rest > 0 {
			b.Rest--
			ax, ay = ax-dx/max(1, d)*2, ay-dy/max(1, d)*2
		} else if d < 130 {
			ax, ay = ax*.6+dx/max(1, d)*1.15, ay*.6+dy/max(1, d)*1.15
		}
		b.vx, b.vy = b.vx*.94+ax*.07, b.vy*.94+ay*.07
		b.X, b.Y = min(float64(w.Floor.W*16-10), max(10, b.X+b.vx)), min(float64(w.Floor.H*16-10), max(30, b.Y+b.vy))
		if d < 12 && b.Rest == 0 {
			b.Rest = 170
			hit = b
		}
	}
	return hit
}

// Scare drives off the bats near a point: any swung tool will do.
func (w *World) Scare(x, y, reach float64) (n int) {
	for _, b := range w.Bats {
		if b.Rest < 60 && math.Hypot(b.X-x, b.Y+10-y) < reach {
			b.Rest = 260
			b.vx, b.vy = (b.X-x)/12, (b.Y-y)/12-1
			n++
		}
	}
	return n
}
