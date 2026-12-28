package world

import (
	"math"
	"strconv"
)

// Temper is how one of the farm's animals feels. It shows in what the animal does: at this size there is no face to read.
type Temper uint8

const (
	Calm    Temper = iota
	Ill            // lies there and shivers
	Starved        // hangs about the trough
	Scared         // a storm outside: they press together
	Sulky          // shows its back to a master who has not stroked it for days
	Fond           // comes running when he shows himself
)

const (
	forgotten = 3 // days without a stroke
	devoted   = 8 // hearts; those of a dog or a cat are won with five
)

func (w *World) Temper(a *Animal) Temper {
	b := a.B
	switch {
	case b == nil || b.Nest > 0 || b.Away:
		return Calm
	case b.Sick > 0:
		return Ill
	case b.Hungry > 0 && !b.Ate && !b.Out:
		return Starved
	case w.S.Storm() && !b.Out && !pet(a.K):
		return Scared
	case b.Petted || b.Out && pet(a.K):
		return Calm
	case b.Alone >= forgotten:
		return Sulky
	case b.Hearts() >= devoted || pet(a.K) && b.Hearts() >= 5:
		return Fond
	}
	return Calm
}

// moody lets an animal do as it feels. false = nothing but its usual pastimes.
func (w *World) moody(a *Animal) bool {
	if a.still > 0 { // under his hands
		return false
	}
	dx, dy := w.Me.X-a.X, w.Me.Y-a.Y
	d := math.Hypot(dx, dy)
	switch w.Temper(a) {
	case Ill:
		a.Pose = Lying
	case Starved:
		w.beg(a)
	case Scared:
		w.huddle(a)
	case Sulky:
		if d > 90 {
			a.huff = false
		}
		if d > 54 {
			return false
		}
		a.Pose = Standing
		if a.face(-dx, -dy); d < 32 && !a.huff { // two steps away, once
			a.huff = true
			if p := (Pt{a.X - dx/d*20, a.Y - dy/d*14}); d > 0 && w.fits(a, p.X, p.Y) {
				a.way, a.wait = []Pt{p}, 1
			}
		}
	case Fond:
		if a.met == w.S.Day+1 || d > 230 {
			return false
		}
		if a.hurry++; d > float64(26+a.K.Size) && a.hurry < 260 {
			sp := a.K.Speed*2 + .5
			if x, y := a.X+dx/d*sp*2, a.Y+dy/d*sp*2; w.fits(a, x, y) || !w.fits(a, a.X, a.Y) {
				a.toward(Pt{w.Me.X, w.Me.Y}, sp)
				return true
			}
		}
		a.met, a.hurry = w.S.Day+1, 0
		if d < 80 {
			a.face(dx, dy)
			a.Rest(Standing, 90)
			a.Tell("tim")
		}
	default:
		return false
	}
	return true
}

// beg goes to the trough, noses about in it, and looks round for somebody with a sack.
func (w *World) beg(a *Animal) {
	m := w.Maps[a.Map]
	best, near := Pt{a.X, a.Y}, 1e9
	for i := 1; i <= 8; i++ {
		q, ok := m.Places["mang"+strconv.Itoa(i)]
		p := Pt{q.X, q.Y + 6}
		if d := math.Hypot(p.X-a.X, p.Y-a.Y); ok && d < near && w.fits(a, p.X, p.Y) && !w.taken(a, p) {
			best, near = p, d
		}
	}
	if near > 3 && near < 1e9 {
		if x, y := a.X+(best.X-a.X)/near*4, a.Y+(best.Y-a.Y)/near*4; w.fits(a, x, y) || !w.fits(a, a.X, a.Y) {
			a.toward(best, a.K.Speed*.7)
			return
		}
	}
	a.hurry = (a.hurry + 1) % 300
	if a.Dir, a.Pose = Up, Grazing; a.hurry > 190 {
		a.Dir, a.Pose = Down, Standing
	}
}

// taken tells whether another one stands at a place already.
func (w *World) taken(a *Animal, p Pt) bool {
	for _, b := range w.Herd {
		if b != a && b.Map == a.Map && !b.Hid && math.Abs(b.X-p.X) < 14 && math.Abs(b.Y-p.Y) < 10 {
			return true
		}
	}
	return false
}

// huddle brings the animals of a barn together in the middle of it.
func (w *World) huddle(a *Animal) {
	n, k := 0, 0
	for _, b := range w.Herd {
		if b.Map == a.Map && !b.Hid && w.Temper(b) == Scared {
			if b == a {
				k = n
			}
			n++
		}
	}
	c := Pt{float64(a.box[0] + a.box[2]/2), float64(a.box[1] + a.box[3]/2)}
	if k > 0 { // six round the first, then a wider ring
		r, t := float64(a.K.Size+7), float64(k-1)*math.Pi/3
		if k > 6 {
			r, t = r*2, float64(k-7)*math.Pi/6
		}
		c.X, c.Y = c.X+math.Cos(t)*r*1.25, c.Y+math.Sin(t)*r*.7
	}
	d := math.Hypot(c.X-a.X, c.Y-a.Y)
	if d > 3 {
		if x, y := a.X+(c.X-a.X)/d*4, a.Y+(c.Y-a.Y)/d*4; w.fits(a, x, y) || !w.fits(a, a.X, a.Y) {
			a.toward(c, a.K.Speed*1.3)
			return
		}
	}
	if a.Pose = Lying; k%2 == 1 {
		a.Dir = Left
	} else {
		a.Dir = Right
	}
}

// Startle makes everybody on the player's map start: thunder.
func (w *World) Startle() {
	for _, a := range w.Herd {
		if a.Map == w.Me.Map && !a.Hid && a != w.Ride && a.B != nil && (a.B.Sick == 0 && a.B.Nest == 0) {
			a.Rest(Standing, 50)
			a.leap, a.fright = 14, 50
		}
	}
}

// Trembling tells whether an animal shakes in this frame of its life.
func (a *Animal) Trembling(t int) bool {
	return a.fright > 0 || a.B != nil && a.B.Sick > 0 && t/45%4 == 0
}

// anxious keeps a dog at the side of a master who can hardly stand. false = it goes on behind him.
func (w *World) anxious(a *Animal) bool {
	if !w.Weak || w.Me.Go || a.K.ID != "cho" || a.Map != w.Me.Map {
		return false
	}
	p := Pt{w.Me.X + math.Copysign(25, a.X-w.Me.X), w.Me.Y + 3}
	if !w.fits(a, p.X, p.Y) {
		if p.X = 2*w.Me.X - p.X; !w.fits(a, p.X, p.Y) {
			return false
		}
	}
	if math.Hypot(p.X-a.X, p.Y-a.Y) > 3 {
		a.toward(p, 2)
		return true
	}
	a.Pose = Sitting
	a.face(w.Me.X-a.X, w.Me.Y-a.Y)
	return true
}
