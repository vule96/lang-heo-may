package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// snowing is the great battle of the fifth of winter: grown-ups below, children above, walls of snow between them.
// Knobs: doi_phe = he fights for the children, against slow men with big balls; gio = the wind carries them off; tuong = the
// walls slide to and fro.
type snowing struct {
	arcade
	swap, wind, slide bool
	x                 float64
	walk              float64
	dir               world.Dir
	hold              int
	hit               int // frames he shakes the snow off
	l                 []ball
	kids              [4]fighter
	mates             [2]fighter
	mine              int
	theirs            int
	puffs             []puff
}

type ball struct {
	x, y, z, v float64
	big, up    bool
	t          int
}

type fighter struct {
	id   string
	x    float64
	to   float64
	next int
	hit  int
	walk float64
}

type puff struct {
	x, y float64
	t    int
}

const (
	battle = 60 * 60
	above  = 128. // where the children's feet are
	below  = 292.
)

// wall is where one of the three walls stands now.
func (q *snowing) wall(i int) (l, r float64) {
	l = 96 + float64(i)*168
	if q.slide {
		l += 74 * math.Sin(float64(q.t)/70+float64(i)*.5)
	}
	return l, l + 112
}

// blow is how far the wind carries a ball sideways in a frame.
func (q *snowing) blow() float64 {
	if !q.wind {
		return 0
	}
	return 1.5 * math.Sin(float64(q.t)/170) * (1 + .3*math.Sin(float64(q.t)/41))
}

func newSnowing(g *Game, f *data.Feast, done func(int)) *snowing {
	q := &snowing{arcade: newArcade(g, f.Rule, "Đi: trái, phải. Ném: E, Cách hoặc chuột trái. Nặn lâu thì được cục to.", done), x: 320}
	q.swap, q.wind, q.slide = f.Knob("doi_phe", 0) > 0, f.Knob("gio", 0) > 0, f.Knob("tuong", 0) > 0
	them, us := [4]string{"nhep", "ri", "gu", "de_nho"}, [2]string{"kien", "buoi"}
	if q.swap {
		them, us = [4]string{"chu_de", "kien", "chu_da", "buoi"}, [2]string{"nhep", "ri"}
	}
	for i, id := range them {
		q.kids[i] = fighter{id: id, x: 100 + float64(i)*145, next: 60 + i*37}
		q.kids[i].to = q.kids[i].x
	}
	for i, id := range us {
		q.mates[i] = fighter{id: id, x: 160 + float64(i)*320, next: 90 + i*50}
		q.mates[i].to = q.mates[i].x
	}
	return q
}

// sides are the names of the player's side and of the other one.
func (q *snowing) sides() (us, them string) {
	if q.swap {
		return "Trẻ con", "Người lớn"
	}
	return "Người lớn", "Trẻ con"
}

func (q *snowing) toss(g *Game, x float64, up, big bool) {
	y := below - 40
	if !up {
		y = above - 24
	}
	q.l = append(q.l, ball{x: x, y: y, z: 14, v: 4.4, big: big, up: up})
	g.Snd.Play("nem")
}

func (f *fighter) step(q *snowing, sp float64) {
	if f.hit > 0 {
		f.hit--
		return
	}
	if math.Abs(f.to-f.x) < 3 {
		f.to = 60 + q.r.Float64()*520
		return
	}
	f.x += math.Copysign(sp, f.to-f.x)
	f.walk += sp
}

func (q *snowing) Update(g *Game) {
	if !q.tick(g) {
		return
	}
	for i := 0; i < len(q.puffs); i++ {
		if q.puffs[i].t++; q.puffs[i].t > 20 {
			q.puffs = append(q.puffs[:i], q.puffs[i+1:]...)
			i--
		}
	}
	if q.t >= battle {
		rank := 4
		switch {
		case q.mine > q.theirs:
			rank = 1
		case q.mine == q.theirs:
			rank = 2
		}
		us, them := q.sides()
		q.finish(g, rank, fmt.Sprintf("Phe %s %d, phe %s %d.", data.Lower(us), q.mine, data.Lower(them), q.theirs))
		return
	}
	if q.hit > 0 {
		q.hit--
	} else {
		mv := 0.
		switch {
		case g.down(BLeft):
			mv = -3
		case g.down(BRight):
			mv = 3
		case g.In.Held&^BOk == 0 && g.In.MX > 0 && math.Abs(float64(g.In.MX)-q.x) > 5 && (g.In.Moved || g.In.Drag):
			mv = max(-3, min(3, float64(g.In.MX)-q.x))
		}
		if q.hold > 30 {
			mv *= .6
		}
		q.x = max(40, min(600, q.x+mv))
		if mv != 0 {
			q.walk += 2
			q.dir = map[bool]world.Dir{true: world.Left, false: world.Right}[mv < 0]
		} else {
			q.dir = world.Up
		}
		switch {
		case g.down(BOk):
			q.hold++
		case q.hold > 0:
			if q.hold >= 10 {
				q.toss(g, q.x, true, q.hold > 40)
			}
			q.hold = 0
		}
	}
	y := min(4, g.S.Year()-1)
	for i := range q.kids {
		k := &q.kids[i]
		k.step(q, (1.5+.1*float64(y))*(1-.35*b2f(q.swap)))
		if k.next--; k.next <= 0 && k.hit == 0 {
			k.next = 78 - 6*y + q.r.IntN(70) + 50*b2i(q.swap)
			q.toss(g, k.x, false, q.swap)
			k.to = q.x + q.r.Float64()*160 - 80 // they run to where he stands
			if q.r.IntN(3) == 0 {
				k.to = q.mates[q.r.IntN(2)].x
			}
		}
	}
	for i := range q.mates {
		k := &q.mates[i]
		k.step(q, 1.3)
		if k.next--; k.next <= 0 && k.hit == 0 {
			k.next = 100 + q.r.IntN(90)
			q.toss(g, k.x, true, false)
		}
	}
	for i := 0; i < len(q.l); i++ {
		if q.fly(g, &q.l[i]) {
			q.l = append(q.l[:i], q.l[i+1:]...)
			i--
		}
	}
}

// fly moves a ball and sees what it meets; true when it is gone.
func (q *snowing) fly(g *Game, b *ball) bool {
	b.t++
	r := 17.
	if b.big {
		r = 26
	}
	old := b.y
	b.x += q.blow()
	if b.up {
		b.y -= b.v
	} else {
		b.y += b.v
	}
	gone := func() bool {
		q.puffs = append(q.puffs, puff{b.x, b.y, 0})
		g.Snd.Play("tuyet_vo")
		return true
	}
	if (old-206)*(b.y-206) <= 0 { // the walls
		for i := range 3 {
			if l, r := q.wall(i); b.x > l && b.x < r {
				return gone()
			}
		}
	}
	if b.up && b.y < above-6 && old >= above-6-b.v*3 {
		for i := range q.kids {
			if k := &q.kids[i]; k.hit == 0 && math.Abs(k.x-b.x) < r {
				k.hit = 60
				q.mine += 1 + b2i(b.big)
				return gone()
			}
		}
	}
	if !b.up && b.y > below-34 {
		if q.hit == 0 && math.Abs(q.x-b.x) < r {
			q.hit, q.hold = 50, 0
			q.theirs += 1 + b2i(b.big)
			return gone()
		}
		for i := range q.mates {
			if k := &q.mates[i]; k.hit == 0 && math.Abs(k.x-b.x) < r {
				k.hit = 60
				q.theirs += 1 + b2i(b.big)
				return gone()
			}
		}
	}
	return b.y < above-60 || b.y > below+20
}

func (q *snowing) help(g *Game) Btn {
	if q.over > 0 {
		return q.leave(g)
	}
	if q.t < 0 {
		return 0
	}
	for _, b := range q.l { // out of the way first
		if !b.up && b.y > 170 && math.Abs(b.x-q.x) < 24 {
			return map[bool]Btn{true: BRight, false: BLeft}[b.x < q.x && q.x < 580]
		}
	}
	best, d := q.kids[0].x, 1e9
	for _, k := range q.kids {
		free := true
		for i := range 3 {
			l, r := q.wall(i)
			free = free && (k.x < l-4 || k.x > r+4)
		}
		if m := math.Abs(k.x - q.x); free && k.hit == 0 && m < d {
			best, d = k.x, m
		}
	}
	o := Btn(0)
	if q.hold < 14 || math.Abs(best-q.x) > 14 {
		o = BOk
	}
	if best > q.x+5 {
		o |= BRight
	} else if best < q.x-5 {
		o |= BLeft
	}
	return o
}

func (q *snowing) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0xeaf2fc))
	p.Fill(0, 0, 640, 46, gfx.RGB(0xa83c34)) // the hall at the back
	for x := 0; x < 640; x += 8 {
		p.Fill(x, 0, 1, 40, gfx.RGB(0x7a2a28))
	}
	p.Fill(0, 38, 640, 10, white)
	p.Fill(0, 47, 640, 2, gfx.RGB(0xb8cce8))
	for i := range 120 {
		x, y := int(hash(i)*640), 56+int(hash(i+300)*300)
		p.Oval(x, y, 9, 3, gfx.RGB(0xd8e4f4), 255)
	}
	man := func(f *fighter, y float64, up bool) {
		d := world.Down
		if up {
			d = world.Up
		}
		if f.hit == 0 && math.Abs(f.to-f.x) > 3 {
			d = map[bool]world.Dir{true: world.Left, false: world.Right}[f.to < f.x]
		}
		step := [4]int{1, 0, 2, 0}[int(f.walk/9)%4] * b2i(f.hit == 0)
		x := int(f.x) + f.hit%4/2*2
		p.folk(g, f.id, x, int(y), d, step)
		if f.hit > 0 {
			p.Oval(x, int(y)-66, 13, 6, white, 255)
			p.Draw(g.A.S("u/b_mo_hoi"), x+12, int(y)-96)
		}
	}
	for i := range q.kids {
		man(&q.kids[i], above, false)
	}
	for i := range 3 {
		l, r := q.wall(i)
		for x := l; x < r; x += 56 {
			p.Shade(int(x)+3, 212, 54, 6, night, 40)
			p.Draw(g.A.S("v/thanh_tuyet"), int(x), 188)
		}
	}
	for i := range q.mates {
		man(&q.mates[i], below+30, true)
	}
	x := int(q.x) + q.hit%4/2*2
	pose := [4]int{1, 0, 2, 0}[int(q.walk/9)%4]
	if q.hold > 0 {
		pose = 3
	}
	p.hero(g, x, int(below)+30, q.dir, pose)
	if q.hold > 0 {
		r := 4 + min(8, q.hold/5)
		p.Oval(x, int(below)-58, r+1, r+1, gfx.RGB(0x8ba2c8), 255)
		p.Oval(x, int(below)-58, r, r, white, 255)
	}
	if q.hit > 0 {
		p.Oval(x, int(below)-38, 14, 6, white, 255)
	}
	for _, b := range q.l {
		r := 6
		if b.big {
			r = 11
		}
		z := int(12 * math.Sin(min(1, float64(b.t)/38)*math.Pi))
		p.Oval(int(b.x), int(b.y)+22, r, 3, night, 50)
		p.Oval(int(b.x), int(b.y)-z, r+1, r+1, gfx.RGB(0x8ba2c8), 255)
		p.Oval(int(b.x), int(b.y)-z, r, r, white, 255)
	}
	for _, f := range q.puffs {
		for i := range 9 {
			a := float64(i) * .7
			r := float64(f.t) * 1.4
			p.Oval(int(f.x+r*math.Cos(a)), int(f.y+r*math.Sin(a)), 4-f.t/7, 4-f.t/7, white, uint32(255-f.t*11))
		}
	}
	p.Plate(14, 8, 150, 32, plateRim, fill, plateDk)
	us, them := q.sides()
	p.T(us, 26, 19, sub)
	p.Large(fmt.Sprint(q.mine), 150, 15, green, shd, gfx.Right)
	p.Plate(476, 8, 150, 32, plateRim, fill, plateDk)
	p.T(them, 488, 19, sub)
	p.Large(fmt.Sprint(q.theirs), 612, 15, red, shd, gfx.Right)
	if q.wind { // a flag shows where it blows
		w := q.blow() * 26
		p.Fill(319, 44, 3, 40, gfx.RGB(0x6d3f22))
		for i := range int(math.Abs(w)) + 4 {
			x := 320 + int(math.Copysign(float64(i), w))
			p.Fill(x, 46+int(2*math.Sin(float64(i)/5-float64(g.T)/6)), 1, 14-i/5, gfx.RGB(0xd8443c))
		}
	}
	left := max(0, battle-max(0, q.t))
	p.Fill(210, 18, 220, 10, dark)
	p.Fill(212, 20, 216*left/battle, 6, gfx.RGB(0x58c84c))
	q.frame(g)
}

func init() {
	contests["tuyet"] = func(g *Game, f *data.Feast, done func(int)) {
		g.Fade(func() { g.Push(newSnowing(g, f, done)) })
	}
}
