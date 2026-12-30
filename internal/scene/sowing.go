package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// Sowing: a handful out of the bag, an arm flung up at the sky, then the other handful with both arms, and the seed rains
// down on the nine tiles.

const handful = "gieo" // stands in play.tool while he sows

const (
	aloft = 26         // frames a grain is in the air
	cast2 = aloft + 2  // the second handful leaves the hand
	cast1 = cast2 + 13 // the first
)

// How he stands while he sows, in columns of their own on his sheet: a hand in the bag, one arm flung up, both.
const (
	Scoop = 20 + iota
	Fling
	Shower
)

// grain is a seed on its way from the hand to its tile.
type grain struct {
	x, y, tx, ty, high float64
	t                  int
	c                  gfx.Color
}

// throwing is how he stands in the present frame, and how far he is off the ground.
func (p *play) throwing() (pose, dy int) {
	pose = Scoop
	switch k := p.act; {
	case k <= cast1 && k > cast1-9:
		pose = Fling
	case k <= cast2 && k > 8:
		pose = Shower
	}
	if p.act <= cast1 && p.act > cast1-5 || p.act <= cast2 && p.act > cast2-7 {
		dy = -2
	}
	return pose, dy
}

// scatter lets go of the seed at the right moments; the ground has it only when it has come down.
func (p *play) scatter(g *Game) {
	st, pl := *p.hand(g), g.S.Plot(g.W.Me.Map)
	of := g.itemOf(st)
	if st.N == 0 || of == nil || of.Kind != "hat" || pl == nil {
		p.act = 0
		return
	}
	switch p.act {
	case cast1, cast2:
		l, _ := g.S.Bed(pl, of.Of, p.aim[0], p.aim[1])
		b, many := &g.W.Me, 1+2*b2i(p.act == cast2)
		x, y, side := b.X, b.Y-31, 10. // his hands
		if b.Dir == world.Left {
			side = -10
		}
		for i, q := range l {
			for k := range many {
				n := i*31 + k*7 + p.act
				if x = b.X + side; k%2 == 1 && b.Dir != world.Left && b.Dir != world.Right { // the other hand
					x = b.X - side
				}
				p.seed = append(p.seed, grain{x: x, y: y - 3*hash(n+1), tx: float64(q[0]*16) + 2 + 11*hash(n), ty: float64(q[1]*16) + 3 + 10*hash(n+5), high: 14 + 16*hash(n+9),
					t: -int(4 * hash(n+3)), c: [3]gfx.Color{gfx.RGB(0xffe9b0), gfx.RGB(0xd8b070), gfx.RGB(0xfff8e0)}[n%3]})
			}
		}
		g.Snd.Play("gieo")
	case 1:
		l, _ := g.S.Bed(pl, of.Of, p.aim[0], p.aim[1])
		if n, _ := g.S.Sow(pl, of.Of, p.aim[0], p.aim[1]); n > 0 {
			g.S.TakeAt(p.slot, 1)
		}
		for _, q := range l {
			p.burst(float64(q[0]*16+8), float64(q[1]*16+10), 3, gfx.RGB(0xb07848), gfx.RGB(0x8a5a3c))
		}
	}
}

func (p *play) stepSeed() {
	n := 0
	for _, q := range p.seed {
		if q.t++; q.t < aloft+4 { // it lies there for a moment
			p.seed[n] = q
			n++
		}
	}
	p.seed = p.seed[:n]
}

func (p *play) drawSeed(g *Game) {
	for _, q := range p.seed {
		if q.t < 0 {
			continue
		}
		k := math.Min(1, float64(q.t)/aloft)
		x, y := q.x+(q.tx-q.x)*k, q.y+(q.ty-q.y)*k*k-q.high*4*k*(1-k)
		X, Y := int(x-g.cam[0]), int(y-g.cam[1])
		g.View.Fill(X, Y, 2, 2, q.c)
		g.View.Fill(X+1, Y+1, 1, 1, gfx.RGB(0x9a6a3c))
	}
}
