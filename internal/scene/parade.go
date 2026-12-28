package scene

import (
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"slices"
	"strings"
)

// parade walks everybody past the player, once, when the three years are over: the village, the guests, the little folk he
// has met, his family, and last of all himself.
type parade struct {
	folk []*world.Actor
	me   *world.Body
	x, y float64 // the middle of the picture
	last float64 // where the procession ends
	hold int     // frames a button has been down: long enough and it is over
	bye  int     // frames since the last of them went by
	then func()
}

const (
	paradeGap  = 30.  // pixels between two walkers, who go in two files
	paradeWalk = .9   // how fast they come
	paradePan  = .36  // and how fast the picture goes to meet them
	paradeRoad = 31.6 // the road through the village, in tiles
)

func newParade(g *Game, then func()) *parade {
	s := g.S
	q := &parade{x: 330, y: paradeRoad * 16, then: then}
	var l []*data.Person
	add := func(ok func(*data.Person) bool) {
		for _, p := range g.DB.Folk {
			if ok(p) && !slices.Contains(l, p) {
				l = append(l, p)
			}
		}
	}
	mine := func(p *data.Person) bool { return s.Wife != nil && s.Wife.ID == p.ID }
	add(func(p *data.Person) bool { return p.Kind == "" && !p.Guest && s.Lives(p) && !mine(p) })
	add(func(p *data.Person) bool { return p.Guest })
	add(func(p *data.Person) bool { return p.Kind != "" && s.Rel(p.ID).Met && !mine(p) })
	add(mine)
	for i := range s.Kids {
		l = append(l, s.KidPerson(i))
	}
	x := q.x + 360
	for i, p := range l {
		q.folk = append(q.folk, &world.Actor{P: p, Body: world.Body{Map: "lang_giua", X: x, Y: q.y + float64(i%2)*36 - 18, Dir: world.Left, Walk: float64(i * 7)}})
		x += paradeGap
	}
	q.last = x + 40
	q.me = &world.Body{Map: "lang_giua", X: q.last, Y: q.y + 2, Dir: world.Left}
	return q
}

func (q *parade) Covers() bool { return true }

func (q *parade) Update(g *Game) {
	g.Snd.Music("ket")
	q.x += paradePan
	for _, a := range q.folk {
		a.X -= paradeWalk
		a.Walk += paradeWalk
		a.Go = true
	}
	if q.me.X > q.x { // he stops in the middle and looks at us
		q.me.X -= paradeWalk
		q.me.Walk += paradeWalk
		q.me.Go = true
	} else {
		q.x -= paradePan
		q.me.Go, q.me.Dir = false, world.Down
		q.bye++
	}
	if g.down(BOk|BBack|BMenu) || g.In.Drag {
		q.hold++
	} else {
		q.hold = 0
	}
	if q.hold > 50 || q.bye > 150 && (g.hit(BOk|BBack) || g.In.Click) || q.bye > 1200 {
		g.Pop()
		g.Fade(func() {})
		q.then()
	}
}

func (q *parade) Draw(g *Game) {
	g.village(cast{Map: "lang_giua", X: q.x, Y: q.y - 14, Folk: q.folk, Me: q.me, Clock: 16*60 + 20, Bare: true, Stage: true})
	p := &g.P
	name := func(s string, x, y float64, up bool) {
		X, Y := g.board(x, y)
		if X < -40 || X > 680 {
			return
		}
		Y += map[bool]int{true: -44, false: 6}[up]
		w := g.A.F.Width(s)
		if w > 62 { // room for the neighbours' names
			s = s[strings.LastIndexByte(s, ' ')+1:]
			w = g.A.F.Width(s)
		}
		p.Shade(X-w/2-3, Y-2, w+6, 12, night, 120)
		p.Text(g.A.F, s, X, Y, gfx.Style{Col: white, Al: gfx.Center})
	}
	for i, a := range q.folk {
		name(a.P.Title(), a.X, a.Y, i%2 == 0)
	}
	name(g.S.Name, q.me.X, q.me.Y, false)
	for _, y := range [2]int{0, 336} {
		p.Fill(0, y, 640, 24, gfx.RGB(0x1c1424))
	}
	if q.bye > 40 {
		p.BigLeaf(320, 54, "Làng Heo May")
		const word = "Hết ba năm, mà chưa hết chuyện. Sáng mai ruộng vẫn đợi."
		w := g.A.F.Width(word) + 26
		p.Plate(320-w/2, 88, w, 20, gfx.RGB(0xf0c050), fill, gfx.RGB(0x8a5a1c))
		p.TC(word, 320, 95, ink)
	} else {
		p.Text(g.A.F, "Giữ "+g.keyName(BOk)+" để bỏ qua", 634, 345, gfx.Style{Col: gfx.RGB(0x8a7c98), Al: gfx.Right})
	}
}
