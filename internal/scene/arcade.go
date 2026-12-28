package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math/rand/v2"
)

// arcade is what the games of the feasts share: the rule on a board, three beats of the drum, the game, the last word.
type arcade struct {
	r    *rand.Rand
	rule string
	how  string // which keys
	t    int    // frames since the start, negative while the rule is read
	over int    // frames since the end
	rank int
	word string // what the end board says
	then func(rank int)
}

const beatsIn = 150 // frames of rule and countdown

func newArcade(g *Game, rule, how string, then func(int)) arcade {
	g.Snd.Music("thi")
	return arcade{r: rand.New(rand.NewPCG(g.S.Seed+uint64(g.S.Day), 11)), rule: rule, how: how, t: -beatsIn, then: then}
}

func (a *arcade) Covers() bool { return true }

// tick counts; false while the game itself is not running.
func (a *arcade) tick(g *Game) bool {
	if g.Busy() {
		return false
	}
	if a.over > 0 {
		if a.over++; a.over > 40 && (g.hit(BOk|BBack) || g.In.Click) {
			g.Fade(func() { g.Pop(); a.then(a.rank) })
		}
		return false
	}
	if a.t++; a.t <= 0 && a.t%50 == 0 {
		g.Snd.Play(map[bool]string{true: "trong", false: "vanh"}[a.t == 0])
	}
	return a.t > 0
}

// finish ends the game with a place and a word about it.
func (a *arcade) finish(g *Game, rank int, word string) {
	if a.over == 0 {
		a.over, a.rank, a.word = 1, rank, word
		g.Snd.Play(map[bool]string{true: "reo", false: "chuong"}[rank == 1])
	}
}

// leave is the key that closes the last board, for the bot.
func (a *arcade) leave(g *Game) Btn {
	if a.over > 40 && g.T%8 == 0 {
		return BOk
	}
	return 0
}

// sport is a game that knows what a fair player would press in this frame.
type sport interface{ help(g *Game) Btn }

// Help is that key, for the bot and for films; ok = a game is on.
func (g *Game) Help() (k Btn, ok bool) {
	if q, yes := g.Top().(sport); yes {
		return q.help(g), true
	}
	return 0, false
}

// frame draws the boards before and after the game.
func (a *arcade) frame(g *Game) {
	p := &g.P
	switch {
	case a.over > 0:
		p.Shade(0, 0, 640, 360, night, uint32(min(70, a.over*3)))
		p.Board(180, 112, 280, 104)
		p.BigLeaf(320, 98, [5]string{"Xong rồi", "Về nhất!", "Hạng nhì", "Hạng ba", "Xong rồi"}[min(4, a.rank)])
		y := 144
		for _, l := range g.A.F.Wrap(a.word, 250) {
			p.TC(l, 320, y, ink)
			y += 15
		}
		if a.over > 40 {
			w := p.Key(286, 192, g.keyName(BOk))
			p.T("Tiếp", 292+w, 193, sub)
		}
	case a.t < 0:
		l := g.A.F.Wrap(a.rule, 300)
		h := 76 + 14*len(l)
		p.Board(150, 100, 340, h)
		y := 120
		for _, s := range l {
			p.TC(s, 320, y, ink)
			y += 14
		}
		p.TC(a.how, 320, y+2, sub)
		p.Large(string(rune('0'+(-a.t+49)/50)), 320, y+16, red, shd, gfx.Center)
	}
}

// arrows is a row of keys to press one after the other.
type arrows struct {
	l      []Btn
	bad    int // frames left of the shake after a wrong key
	good   int
	turned bool // every arrow means its opposite
}

// opposite is the way back.
func opposite(k Btn) Btn {
	return map[Btn]Btn{BLeft: BRight, BRight: BLeft, BUp: BDown, BDown: BUp}[k]
}

var ways = [4]Btn{BLeft, BRight, BUp, BDown}

func (q *arrows) fill(r *rand.Rand, n int) {
	for len(q.l) < n {
		k := ways[r.IntN(4)]
		if m := len(q.l); m > 1 && q.l[m-1] == k && q.l[m-2] == k { // never three alike
			continue
		}
		q.l = append(q.l, k)
	}
}

// press takes the key of this frame: 1 right, -1 wrong, 0 none.
func (q *arrows) press(g *Game) int {
	if q.bad > 0 {
		q.bad--
		return 0
	}
	if q.good > 0 {
		q.good--
	}
	hit := g.Hit & (BLeft | BRight | BUp | BDown)
	if g.In.Click { // the mouse: on which side of the row it is pressed
		hit = 0
		for i, h := range arrowPads(320) {
			if g.In.MX >= h[0] && g.In.MX < h[0]+34 && g.In.MY >= h[1] && g.In.MY < h[1]+34 {
				hit = ways[i]
			}
		}
	}
	if hit == 0 || len(q.l) == 0 {
		return 0
	}
	if hit == q.l[0] {
		q.l = q.l[1:]
		q.good = 6
		return 1
	}
	q.bad = 22
	return -1
}

// arrowPads are the four big keys for the mouse, in the order of ways.
func arrowPads(cx int) [4][2]int {
	return [4][2]int{{cx - 76, 320}, {cx + 42, 320}, {cx - 37, 320}, {cx + 3, 320}}
}

// pads draws the big keys.
func (p *Pen) pads(g *Game) {
	for i, h := range arrowPads(320) {
		on := g.down(ways[i])
		p.Plate(h[0], h[1], 34, 34, plateRim, map[bool]gfx.Color{true: gold, false: fill}[on], plateDk)
		p.arrow(ways[i], h[0]+17, h[1]+17, ink)
	}
}

// arrow draws a fat arrow, 15 across.
func (p *Pen) arrow(b Btn, x, y int, c gfx.Color) {
	for i := range 8 {
		switch b {
		case BLeft:
			p.Fill(x-7+i, y-i, 1, 2*i+1, c)
		case BRight:
			p.Fill(x+7-i, y-i, 1, 2*i+1, c)
		case BUp:
			p.Fill(x-i, y-7+i, 2*i+1, 1, c)
		case BDown:
			p.Fill(x-i, y+7-i, 2*i+1, 1, c)
		}
	}
	switch b {
	case BLeft:
		p.Fill(x+1, y-2, 7, 5, c)
	case BRight:
		p.Fill(x-7, y-2, 7, 5, c)
	case BUp:
		p.Fill(x-2, y+1, 5, 7, c)
	case BDown:
		p.Fill(x-2, y-7, 5, 7, c)
	}
}

// row shows the next keys: the first one is the one to press.
func (q *arrows) row(p *Pen, x, y, n int) {
	if q.bad > 0 {
		x += q.bad % 4 / 2 * 3
	}
	for i := 0; i < min(n, len(q.l)); i++ {
		face, c := fill, sub
		if i == 0 {
			face, c = gold, ink
			if q.bad > 0 {
				face, c = gfx.RGB(0xf8b0a0), red
			}
		}
		p.Plate(x+i*32, y, 28, 28, map[bool]gfx.Color{true: gfx.RGB(0xf0a83c), false: plateRim}[i == 0], face, plateDk)
		k := q.l[i]
		if q.turned {
			k = opposite(k)
		}
		p.arrow(k, x+i*32+14, y+14, c)
	}
}

// veil shows how many keys are left, and not which.
func (q *arrows) veil(p *Pen, x, y int) {
	if q.bad > 0 {
		x += q.bad % 4 / 2 * 3
	}
	for i := range q.l {
		p.Plate(x+i*32, y, 28, 28, plateRim, [2]gfx.Color{gold, fill}[b2i(i > 0)], plateDk)
		p.Large("?", x+i*32+14, y+7, sub, shd, gfx.Center)
	}
}

// folk draws somebody twice his size with his feet at x, y.
func (p *Pen) folk(g *Game, id string, x, y int, d world.Dir, step int) {
	s, fl := g.A.Folk(g.A.Row(g.DB.People[id]), d, step)
	p.Oval(x, y, 15, 3, night, 60)
	p.DrawEx(g.A.Twice(s), x-30, y-80, fl, 255)
}

// hero is the player twice his size.
func (p *Pen) hero(g *Game, x, y int, d world.Dir, pose int) {
	s, fl := g.A.Me(d, pose, Hatted)
	p.Oval(x, y, 16, 3, night, 60)
	p.DrawEx(g.A.Twice(s), x-30, y-80, fl, 255)
}
