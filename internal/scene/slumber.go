package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// Going to bed is worth watching: he yawns, takes a run and hops in, bounces once, pulls the quilt up to his chin, and the
// room gets dark. In the morning it all goes the other way. Any button cuts it short.
const (
	yawns  = 40
	leaps  = yawns + 27
	bounce = leaps + 24
	settle = bounce + 26
	dims   = settle + 64
)

// The morning.
const (
	stirs = 26 // his eyes open
	sits  = stirs + 26
	hops  = sits + 25
)

// turnIn starts with the leap; what the day has brought is reckoned up when he lies there.
func turnIn(g *Game) *bed {
	b := newSleep(g)
	if b.lair = g.bed(); b.lair.s.Ok() {
		b.stage = -1
		b.from = world.Pt{X: g.W.Me.X, Y: g.W.Me.Y}
	}
	return b
}

// hop is a frame of it.
func (b *bed) hop(g *Game) {
	b.fluff.fly()
	switch b.t {
	case 2:
		g.Snd.Play("ngap")
	case yawns:
		g.Snd.Play("bong")
	case leaps:
		g.Snd.Play("nem_giuong")
		b.fluff.burst(b.lair.x, b.lair.y+38, 9, white, gfx.RGB(0xe8f0ff))
	case bounce:
		g.Snd.Play("chan_keo")
	}
	if b.t >= dims || b.t > 12 && (g.hit(BOk|BBack|BMenu) || g.In.Click) {
		b.stage, b.t = 0, 0
	}
}

// fly moves the bits that are in the air.
func (p *play) fly() {
	keep := p.drops[:0]
	for _, d := range p.drops {
		d.x, d.y, d.vx, d.vy, d.t = d.x+d.vx, d.y+d.vy, d.vx*.96, min(.5, d.vy+.07), d.t-1
		if d.t > 0 {
			keep = append(keep, d)
		}
	}
	p.drops = keep
}

// room draws the house with him beside, above or in the bed.
func (b *bed) room(g *Game, t int) {
	at := b.lair
	over := world.Pt{X: at.x, Y: at.y + 47}
	look := world.Pt{X: at.x + 12, Y: at.y + 52}
	k := min(1, float64(t)/leaps)
	k = k * k * (3 - 2*k)
	side := world.Left
	if over.X > b.from.X {
		side = world.Right
	}
	g.village(cast{Map: g.W.Me.Map, X: b.from.X + (look.X-b.from.X)*k, Y: b.from.Y + (look.Y-b.from.Y)*k, Folk: g.W.Here(g.W.Me.Map), Clock: -1, Also: func(cx, cy int, add func(int, func())) {
		v := g.View
		switch {
		case t < yawns-10:
			g.stands(add, cx, cy, world.Down, Raise, "ngap", b.from.X, b.from.Y, 0)
		case t < yawns: // he crouches
			g.stands(add, cx, cy, side, 0, "vui", b.from.X, b.from.Y+float64((t-yawns+10)/4), 0)
		case t < leaps:
			q := float64(t-yawns) / (leaps - yawns)
			g.stands(add, cx, cy, side, 1, "vui", b.from.X+(over.X-b.from.X)*q, b.from.Y+(over.Y-b.from.Y)*q, 8*q+30*math.Sin(q*math.Pi))
		case t < bounce: // and the bed gives him one back
			q := float64(t-leaps) / (bounce - leaps)
			if q < .3 {
				add(112, func() { v.Draw(at.s.Sub(0, quilt, at.s.W, at.s.H-quilt-6), at.left-cx, int(at.y)+quilt+2-cy) })
			}
			g.stands(add, cx, cy, world.Down, Seated, "vui", over.X, over.Y, 6+11*math.Abs(math.Sin(q*math.Pi*1.9))*(1-q))
		default:
			q := min(1, float64(t-bounce)/(settle-bounce))
			net := "vui"
			if t > settle+8 {
				net = "nham"
			} else if t > settle-12 {
				net = "ngap"
			}
			add(114, func() { b.snug(g, net, int(math.Round(21*(1-q))), cx, cy) })
		}
		add(400, func() {
			for _, d := range b.fluff.drops {
				v.Fill(int(d.x)-cx, int(d.y)-cy, 2, 1+d.t%2, d.c)
			}
		})
	}})
	v := g.View
	if t > settle {
		v.Shade(0, 0, v.W, v.H, gfx.RGB(0x141a44), uint32(min(150, (t-settle)*3)))
	}
	if t > settle+20 {
		for i := range 2 {
			q := (t - settle - 20 + i*30) % 60
			v.DrawEx(g.A.S("u/b_ngu"), int(at.x-g.cam[0])+6+q/8, int(at.y-g.cam[1])-2-q/4, false, uint32(max(0, 255-q*4)))
		}
	}
}

// stands draws the player at x, y, so high above the ground, among the rest of a room.
func (g *Game) stands(add func(int, func()), cx, cy int, d world.Dir, f int, net string, x, y, z float64) {
	s, fl := g.A.MeAs(d, f, Bare, net)
	add(max(113, int(y)), func() {
		g.View.Oval(int(x)-cx, int(y)-cy, 8-int(z/9), 2, night, 62)
		g.View.DrawEx(s, int(math.Round(x))-15-cx, int(math.Round(y-z))-40-cy, fl, 255)
	})
}

// snug draws him in the bed: his head on the pillow, the quilt so many rows short of his chin.
func (b *bed) snug(g *Game, net string, low, cx, cy int) {
	at := b.lair
	s, _ := g.A.MeAs(world.Down, 0, Bare, net)
	up := low / 7 // sitting up a little he pushes himself off the pillow
	g.View.Draw(s.Sub(0, 0, s.W, min(s.H, 25+low)), int(at.x)-15-cx, int(at.y)+quilt-23-up-cy)
	g.View.Draw(at.s.Sub(0, quilt+low, at.s.W, at.s.H-quilt-low), at.left-cx, int(at.y)+quilt+low-cy)
}

// rising is the way out of the bed.
type rising struct {
	bed
}

func (q *rising) Covers() bool { return true }

func (q *rising) Update(g *Game) {
	if q.t++; q.t == 1 {
		q.lair = g.bed()
		q.from = world.Pt{X: g.W.Me.X, Y: g.W.Me.Y}
	}
	q.fluff.fly()
	switch q.t {
	case stirs:
		g.Snd.Play("chan_keo")
	case sits:
		g.Snd.Play("bong")
	}
	if q.t >= hops || !q.lair.s.Ok() || q.t > 1 && (g.hit(BOk|BBack|BMenu) || g.In.Click) {
		g.Snd.Play("chan_go")
		g.Pop()
		g.wake()
	}
}

func (q *rising) Draw(g *Game) {
	if q.t == 0 || !q.lair.s.Ok() {
		return
	}
	at := q.lair
	over := world.Pt{X: at.x, Y: at.y + 47}
	look := world.Pt{X: at.x + 12, Y: at.y + 52}
	k := min(1, float64(q.t)/hops)
	k = k * k * (3 - 2*k)
	g.village(cast{Map: g.W.Me.Map, X: look.X + (q.from.X-look.X)*k, Y: look.Y + (q.from.Y-look.Y)*k, Folk: g.W.Here(g.W.Me.Map), Clock: -1, Also: func(cx, cy int, add func(int, func())) {
		switch {
		case q.t < stirs:
			add(114, func() { q.snug(g, map[bool]string{true: "nham", false: "met"}[q.t < stirs-9 || q.t%9 < 3], 0, cx, cy) })
		case q.t < sits:
			f := float64(q.t-stirs) / (sits - stirs)
			add(114, func() { q.snug(g, map[bool]string{true: "met", false: "vui"}[f < .6], int(21*f), cx, cy) })
		default:
			f := min(1, float64(q.t-sits)/(hops-sits))
			side := world.Right
			if q.from.X < over.X {
				side = world.Left
			}
			g.stands(add, cx, cy, side, 1, "vui", over.X+(q.from.X-over.X)*f, over.Y+(q.from.Y-over.Y)*f, 8*(1-f)+20*math.Sin(f*math.Pi))
		}
	}})
	if dark := 70 - q.t*2; dark > 0 { // the light comes up
		g.View.Shade(0, 0, g.View.W, g.View.H, gfx.RGB(0x141a44), uint32(dark))
	}
}
