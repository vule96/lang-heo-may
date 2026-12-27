package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/sim"
)

// option is one thing that can be picked on a chooser.
type option struct {
	icon gfx.Sprite
	name string
	note string
	q    int // stars
	n    int // how many there are
}

// chooser lets the player pick one of his things, animals or dishes for a contest or a present.
type chooser struct {
	title string
	rule  string
	l     []option
	cur   int
	then  func(i int) // -1 = never mind
	hits  hits
}

const chooserRow = 9 // things in a row

func (q *chooser) close(g *Game, i int) {
	g.Pop()
	q.then(i)
}

func (q *chooser) Update(g *Game) {
	old := q.cur
	switch {
	case g.rep(BLeft):
		q.cur--
	case g.rep(BRight):
		q.cur++
	case g.rep(BUp):
		q.cur -= chooserRow
	case g.rep(BDown):
		q.cur += chooserRow
	case g.hit(BBack):
		g.Snd.Play("dong")
		q.close(g, -1)
		return
	}
	i := -1
	if g.In.Moved || g.In.Click {
		if i = q.hits.at(g.In.MX, g.In.MY); i >= 0 && i < len(q.l) {
			q.cur = i
		}
	}
	q.cur = max(0, min(len(q.l)-1, q.cur))
	if q.cur != old {
		g.Snd.Play("chon")
	}
	if g.In.Click && i < 0 || !g.In.Click && !g.hit(BOk) {
		return
	}
	g.Snd.Play("dong_y")
	q.close(g, q.cur)
}

func (q *chooser) Draw(g *Game) {
	p := &g.P
	rows := (len(q.l) + chooserRow - 1) / chooserRow
	h := 96 + rows*32
	x, y := 160, 180-h/2
	p.Shade(0, 0, 640, 360, night, 90)
	p.Board(x, y, 320, h)
	p.BigLeaf(320, y-14, q.title)
	ly := y + 24
	for _, l := range g.A.F.Wrap(q.rule, 290) {
		p.TC(l, 320, ly, sub)
		ly += 13
	}
	q.hits = q.hits[:0]
	for i, o := range q.l {
		sx, sy := x+16+i%chooserRow*32, y+54+i/chooserRow*32
		p.Slot(sx, sy, 28, i == q.cur, false, 0)
		q.hits.add(sx, sy, 30, 30, i)
		p.Fit(o.icon, sx+1, sy+1, 26)
		if o.n > 1 {
			p.Num(sx+28, sy+17, o.n)
		}
		p.Star(sx+3, sy+3, o.q)
	}
	o := q.l[q.cur]
	p.T(o.name, x+18, y+h-22, ink)
	p.TR(o.note, x+302, y+h-22, sub)
}

// fromBag offers what is in the bag and fits; then gets the slot, -1 when nothing was chosen. ok = there is something to offer.
func (g *Game) fromBag(title, rule string, fits func(sim.Stack) bool, note func(sim.Stack) string, then func(slot int)) bool {
	q := &chooser{title: title, rule: rule}
	var at []int
	for k, b := range g.S.Bag {
		if b.N > 0 && fits(b) {
			it := g.itemOf(b)
			o := option{icon: g.A.Item(it), name: it.Name, q: b.Q, n: b.N}
			if note != nil {
				o.note = note(b)
			}
			q.l, at = append(q.l, o), append(at, k)
		}
	}
	if len(q.l) == 0 {
		return false
	}
	q.then = func(i int) {
		if i >= 0 {
			i = at[i]
		}
		then(i)
	}
	g.Push(q)
	return true
}

// help takes the first thing: good enough for pictures and films, the bot looks closer.
func (q *chooser) help(g *Game) Btn { return BOk * Btn(b2i(g.T%30 == 0)) }

func (q *verdict) help(g *Game) Btn { return BOk * Btn(b2i(g.T%30 == 0)) }
