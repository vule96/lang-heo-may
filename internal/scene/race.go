package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"math/rand/v2"
	"strings"
)

// horse is one of those that run at the feast. speed in pixels a frame, sure = how seldom it stumbles, of a hundred.
type horse struct {
	name, coat, who string
	speed           float64
	sure            int
}

var stable = []horse{
	{"Sấm", "den", "buoi", 4.34, 72}, {"Mây", "trang", "de_nho", 4.12, 92}, {"Ớt", "nau", "te", 4.26, 80}, {"Khoai", "vang", "canh", 3.98, 97},
	{"Lụi Con", "nau", "truc", 4.08, 90}, {"Kim Mã", "trang", "kim", 4.2, 78}, {"Bão", "den", "long", 4.3, 74}, {"Rơm", "vang", "phi", 4.05, 94},
}

type runner struct {
	horse
	x, v    float64
	y       float64 // lane, moving
	lane    int
	jump    int
	stumble int
	wind    float64 // breath left, 0..1
	place   int
	form    int // -1 tired, 0, 1 fresh
	next    int // the next thing on the course it has not met
	walk    float64
}

type hurdle struct {
	x      float64
	lane   int
	carrot bool
	mud    bool
	gone   bool
}

const (
	raceLen  = 6600.
	laneTop  = 172
	laneStep = 38
	gate     = 110 // where the horses stand on the board when they start
	ticket   = 50  // xu
	mostBets = 30
)

// rider goes from village to village to find somebody who is faster (data/hoi/khach.txt).
var rider = horse{"Đuổi Theo", "den", "vo_ngua", 4.42, 88}

// field draws five horses for a race: with what form, and what a ticket on each would bring. guest = the rider is among them.
func field(r *rand.Rand, guest bool) (h [5]runner, odds [5]float64) {
	p := r.Perm(len(stable))
	sum := 0.
	var w [5]float64
	for i := range h {
		h[i] = runner{horse: stable[p[i]], lane: i, y: float64(i), wind: 1, form: r.IntN(3) - 1}
		if i == 0 && guest {
			h[i].horse = rider
		}
		w[i] = math.Exp((h[i].speed+.09*float64(h[i].form)+.0042*float64(h[i].sure-85))*9 - 37)
		sum += w[i]
	}
	for i := range odds {
		odds[i] = math.Round(max(1.4, min(9.5, .9*sum/w[i]))*10) / 10
	}
	return h, odds
}

// race runs by itself when the player only watches; mine = the number of his own horse, -1 for none.
// Knobs: bun = mud that slows; tho = baskets on the saddle, no jumping; la = leaves over the fences; dai=1.45 times as long.
type race struct {
	arcade
	long  float64
	load  bool
	hid   bool
	h     [5]runner
	mine  int
	l     []hurdle
	cam   float64
	home  int
	title string
}

func newRace(g *Game, f *data.Feast, h [5]runner, mine int, title string, r *rand.Rand, done func(int)) *race {
	mud, load, hid, long := f.Knob("bun", 0) > 0, f.Knob("tho", 0) > 0, f.Knob("la", 0) > 0, f.Knob("dai", 1)
	how := "Ngồi xem thôi, hò to vào."
	rule := title
	if mine >= 0 {
		rule = "Lên, xuống để đổi đường. Giữ mũi tên phải để thúc ngựa, thúc mãi thì hụt hơi. E để nhảy rào. Cà rốt làm ngựa khỏe lại."
		how = "Chuột: bấm trên, dưới ngựa để đổi đường, giữ để thúc, chuột phải để nhảy."
		switch {
		case load:
			rule = "Ngựa thồ không nhảy được: lên, xuống để lách qua chỗ trống. Giữ mũi tên phải để thúc ngựa, thúc mãi thì hụt hơi. Cà rốt làm ngựa khỏe lại."
		case mud:
			rule += " Vũng bùn không làm ngã, chỉ làm chậm: lách hay nhảy qua đều được."
		case hid:
			rule += " Lá che kín rào, tới gần mới thấy."
		case long > 1:
			rule += " Đường dài gần gấp rưỡi, nhớ để dành hơi."
		}
	}
	q := &race{arcade: newArcade(g, rule, how, done), h: h, mine: mine, title: title, long: raceLen * long, load: load, hid: hid}
	q.r = r
	for x := 760.; x < q.long-300; x += 420 + r.Float64()*150 {
		free := r.IntN(5)
		for lane := range 5 {
			if lane != free && r.IntN(100) < 58 {
				q.l = append(q.l, hurdle{x: x, lane: lane, mud: mud && r.IntN(3) > 0})
			}
		}
		if r.IntN(100) < 55 {
			q.l = append(q.l, hurdle{x: x + 210, lane: r.IntN(5), carrot: true})
		}
	}
	return q
}

func (q *race) Update(g *Game) {
	run := q.tick(g)
	if q.over > 0 || q.t <= 0 {
		return
	}
	if !run {
		return
	}
	for i := range q.h {
		h := &q.h[i]
		if h.place > 0 {
			h.v = max(0, h.v-.05)
			h.x += h.v
			h.walk += h.v
			continue
		}
		goal := h.speed + .09*float64(h.form) + .5*(hash(q.t/45*3+i*71)-.5)
		if i == q.mine {
			goal = q.ride(g, h)
		}
		if q.load {
			goal *= .86
		}
		if h.stumble > 0 {
			h.stumble--
			goal = 1.6
		}
		h.v += max(-.16, min(.075, goal-h.v))
		h.x += h.v
		h.walk += h.v
		h.y += max(-.09, min(.09, float64(h.lane)-h.y))
		if h.jump > 0 {
			h.jump--
		}
		for k := range q.l { // what lies in the way
			o := &q.l[k]
			if o.gone || o.lane != h.lane && !(i == q.mine && math.Abs(h.y-float64(o.lane)) < .45) || o.x < h.x-10-60*b2f(o.mud) || o.x > h.x+90 {
				continue
			}
			if o.mud {
				if i != q.mine && h.jump == 0 && o.x-h.x > 50 && o.x-h.x < 58 && q.r.IntN(100) < 30 {
					h.jump = 34
				}
				if h.jump < 6 && o.x-h.x < 26 {
					h.v = min(h.v, 2.5)
				}
				continue
			}
			if o.carrot {
				if i == q.mine && o.x-h.x < 40 {
					o.gone = true
					h.wind = min(1, h.wind+.4)
					g.Snd.Play("an")
				}
				continue
			}
			if i != q.mine && q.load {
				if hash(k*7+i*31)*100 < float64(h.sure) {
					h.lane = q.dodge(o, h.lane)
				}
			} else if i != q.mine && h.jump == 0 && o.x-h.x < 62 {
				h.jump = 34
				if q.r.IntN(100) >= h.sure {
					h.jump = 8 // too late
				}
			}
			if o.lane == h.lane && o.x-h.x < 26 && h.jump < 6 && h.stumble == 0 {
				h.stumble, o.gone = 46, true
				if i == q.mine || o.x-q.cam < 640 && o.x > q.cam {
					g.Snd.Play("go")
				}
			}
		}
		if h.x >= q.long {
			q.home++
			h.place = q.home
			if q.home == 1 {
				g.Snd.Play("reo")
			}
		}
	}
	lead := 0.
	for i := range q.h {
		lead = max(lead, q.h[i].x)
	}
	if q.mine >= 0 {
		lead = q.h[q.mine].x + 90
	}
	q.cam += (max(0, min(q.long-420, lead-270)) - q.cam) * .12
	if q.t%11 == 0 {
		g.Snd.Play("vo_ngua")
	}
	if q.t == 1 {
		g.Snd.Play("hi_ngua")
	}
	if q.mine >= 0 && q.h[q.mine].place > 0 && q.home >= min(5, q.h[q.mine].place) && q.t%30 == 0 {
		n := q.h[q.mine].place
		q.finish(g, n, fmt.Sprintf("%s về thứ %s.", q.h[q.mine].name, [6]string{"", "nhất", "nhì", "ba", "tư", "năm"}[n]))
	} else if q.mine < 0 && q.home >= 3 {
		n := q.winner()
		q.finish(g, 0, fmt.Sprintf("Số %d, %s, về nhất!", n+1, q.h[n].name))
	}
}

// dodge is a lane beside this one where nothing stands at the same height, or the same one.
func (q *race) dodge(o *hurdle, lane int) int {
	for _, to := range [2]int{lane + 1, lane - 1} {
		free := to >= 0 && to < 5
		for _, b := range q.l {
			free = free && (b.lane != to || b.carrot || b.gone || math.Abs(b.x-o.x) > 60)
		}
		if free {
			return to
		}
	}
	return lane
}

func (q *race) winner() int {
	for i := range q.h {
		if q.h[i].place == 1 {
			return i
		}
	}
	return 0
}

// ride is the player in the saddle; the answer is the speed he asks for.
func (q *race) ride(g *Game, h *runner) float64 {
	up, down := g.hit(BUp), g.hit(BDown)
	if g.In.Click {
		up, down = g.In.MY < laneTop+int(h.y*laneStep)-70, g.In.MY > laneTop+int(h.y*laneStep)+14
	}
	if up && h.lane > 0 {
		h.lane--
	}
	if down && h.lane < 4 {
		h.lane++
	}
	if (g.hit(BOk) && !g.In.Click || g.hit(BAlt)) && h.jump == 0 && !q.load {
		h.jump = 34
		g.Snd.Play("nem")
	}
	v := h.speed - .1
	if (g.down(BRight) || g.In.Drag && !up && !down) && h.wind > 0 {
		v += 1.25
		h.wind = max(0, h.wind-.0042)
	} else {
		h.wind = min(1, h.wind+.0016)
	}
	if h.wind == 0 {
		v -= .7
	}
	return v
}

func (q *race) help(g *Game) Btn {
	if q.over > 0 {
		return q.leave(g)
	}
	if q.mine < 0 || q.t <= 0 {
		return 0
	}
	h := &q.h[q.mine]
	o := Btn(0)
	if h.wind > .25 || h.x > q.long-900 {
		o = BRight
	}
	for i, l := range q.l {
		if l.carrot || l.gone || l.lane != h.lane || l.x < h.x {
			continue
		}
		if q.load && l.x-h.x < 150 && g.T%6 == 0 {
			switch to := q.dodge(&q.l[i], h.lane); {
			case to > h.lane:
				o |= BDown
			case to < h.lane:
				o |= BUp
			}
		} else if l.x-h.x < 78 && h.jump == 0 {
			o |= BOk
		}
	}
	return o
}

func (q *race) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x8fd860))
	autumn := g.S.Season() == 2
	for y := range 12 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(0x9adcf8), gfx.RGB([2]uint32{0xe6f8f4, 0xffeecc}[b2i(autumn)]), uint32(y*21)))
	}
	cam := int(q.cam)
	for i := range 40 { // trees far away
		x := (i*47 - cam/5) % 1880
		if x < -60 {
			x += 1880
		}
		if x < 660 {
			s := g.A.In(fmt.Sprintf("cay_xanh%d", i%3), g.S.Season())
			p.Draw(s, x, 78-s.H+i%4*3)
		}
	}
	p.Fill(0, 74, 640, 26, gfx.RGB([2]uint32{0x7cc85c, 0xd8b45c}[b2i(autumn)]))
	for i := range 60 { // the crowd along the fence
		x := (i*31 - cam/2) % 1860
		if x < -40 {
			x += 1860
		}
		if x < 650 {
			s, _ := g.A.Folk(g.A.Row(g.DB.Folk[(i*13+4)%70]), 0, 0)
			p.Draw(s, x, 70-int(4*math.Abs(math.Sin(float64(g.T+i*9)/10))))
		}
	}
	for x := -cam % 60; x < 640; x += 60 {
		p.Fill(x, 104, 6, 26, gfx.RGB(0x5a352c))
		p.Fill(x+1, 105, 4, 24, white)
	}
	p.Fill(0, 108, 640, 6, gfx.RGB(0x5a352c))
	p.Fill(0, 109, 640, 4, white)
	p.Fill(0, 126, 640, 234, gfx.RGB([2]uint32{0xd8a868, 0xcf9c5c}[b2i(autumn)]))
	for i := range 150 {
		x := (int(hash(i)*1500) - cam) % 1500
		if x < 0 {
			x += 1500
		}
		p.Fill(x-20, 130+int(hash(i+400)*220), 8, 2, gfx.RGB([2]uint32{0xc08c4c, 0xeac48c}[i%2]))
	}
	for i := 1; i < 5; i++ {
		y := laneTop + i*laneStep - 21
		for x := -cam % 40; x < 640; x += 40 {
			p.Fill(x, y, 22, 2, gfx.RGB(0xf6e2b8))
		}
	}
	if x := int(q.long) - cam + gate + 40; x < 660 {
		for y := 126; y < 356; y += 8 {
			p.Fill(x, y, 8, 8, gfx.RGB([2]uint32{0xffffff, 0x40283c}[y/8%2]))
			p.Fill(x+8, y, 8, 8, gfx.RGB([2]uint32{0x40283c, 0xffffff}[y/8%2]))
		}
	}
	lead := q.cam + 270
	if q.mine >= 0 {
		lead = q.h[q.mine].x
	}
	for lane := range 5 {
		foot := laneTop + lane*laneStep
		for _, o := range q.l {
			if x := int(o.x) - cam + gate + 52; o.lane == lane && !o.gone && x > -30 && x < 660 {
				switch {
				case o.carrot:
					s := g.A.Twice(g.A.S("i/ca_rot"))
					p.Draw(s, x-16, foot-30-int(3*math.Abs(math.Sin(float64(g.T)/12))))
				case o.mud:
					p.Oval(x+24, foot, 52, 9, gfx.RGB(0x7a5030), 255)
					p.Oval(x+24, foot, 48, 7, gfx.RGB(0x97683e), 255)
					p.Oval(x+10, foot-2, 16, 2, gfx.RGB(0xc49a68), 255)
				case q.hid && o.x-lead > 190: // a heap of leaves like any other
					for k := range 26 {
						p.Oval(x-14+int(hash(k+int(o.x))*34), foot-int(hash(k*3+int(o.x))*22), 4, 3, gfx.RGB([4]uint32{0xd8702c, 0xe8a83c, 0xb84c2c, 0xf0c45c}[k%4]), 255)
					}
				default:
					s := g.A.S("h/rao")
					p.Draw(s, x-11, foot-24)
				}
			}
		}
		for i := range q.h {
			if h := &q.h[i]; int(h.y+.5) == lane {
				q.mount(g, i, gate+int(h.x-q.cam), laneTop+int(h.y*laneStep))
			}
		}
	}
	// how far everybody is
	p.Plate(150, 8, 340, 22, plateRim, fill, plateDk)
	p.Fill(166, 18, 308, 2, edge)
	for i := range q.h {
		x := 166 + int(308*min(1, q.h[i].x/q.long))
		p.Oval(x, 19, 7, 7, dark, 255)
		p.Oval(x, 19, 6, 6, numbers[i], 255)
		p.Flat(fmt.Sprint(i+1), x+1, 15, white, gfx.Center)
	}
	if q.mine >= 0 && q.t > 0 {
		w := q.h[q.mine].wind
		p.Plate(14, 8, 122, 22, plateRim, fill, plateDk)
		p.T("Hơi", 24, 15, sub)
		p.Fill(48, 15, 78, 8, dark)
		p.Fill(49, 16, int(76*w), 6, gfx.Mix(gfx.RGB(0xee4e40), gfx.RGB(0x58c84c), uint32(255*w)))
	}
	q.frame(g)
}

var numbers = [5]gfx.Color{gfx.RGB(0xd8443c), gfx.RGB(0x3f7ec8), gfx.RGB(0x3f9a58), gfx.RGB(0xd8902c), gfx.RGB(0x8f5cb8)}

// mount draws a horse with its rider.
func (q *race) mount(g *Game, i, x, y int) {
	p := &g.P
	h := &q.h[i]
	f := 0
	if h.v > .4 {
		f = [4]int{1, 0, 2, 0}[int(h.walk/26)%4]
	}
	up, bob := 0, 0
	if h.jump > 0 {
		up, f = int(30*math.Sin(float64(h.jump)/34*math.Pi)), 1
	} else if f > 0 {
		bob = 2
	}
	if h.stumble > 0 {
		bob = -4 + h.stumble%4
	}
	p.Oval(x, y, 42, 6, night, 60)
	s := g.A.Twice(g.A.S(fmt.Sprintf("a/ngua_yen.%s.trai%d", h.coat, f)))
	y -= up
	p.DrawEx(s, x-s.W/2, y+4-s.H, true, 255)
	var b gfx.Sprite
	if i == q.mine {
		b, _ = g.A.Me(world.Right, 0, Hatted)
	} else {
		b, _ = g.A.Folk(g.A.Row(g.DB.People[h.who]), world.Right, 0)
	}
	b = g.A.Twice(b)
	p.DrawEx(b.Sub(0, 0, b.W, 62), x-36, y-116-bob, true, 255)
	for k := range 20 { // the leg on this side
		X, Y := x-10+k/4, y-58-bob+k
		p.Fill(X-1, Y, 12, 1, dark)
		p.Fill(X+1, Y, 8, 1, map[bool]gfx.Color{true: gfx.RGB(0x4a6ab8), false: gfx.RGB(0x6b4632)}[k < 14])
	}
	if q.load { // a basket on this side, full of sweet potatoes
		p.Oval(x-20, y-26-bob, 13, 11, dark, 255)
		p.Oval(x-20, y-26-bob, 12, 10, gfx.RGB(0xc8924c), 255)
		for k := range 4 {
			p.Fill(x-31, y-32-bob+k*4, 23, 1, gfx.RGB(0x8a5a2c))
			p.Oval(x-28+k*5, y-37-bob-k%2*2, 4, 3, gfx.RGB([2]uint32{0xb0506a, 0xc8687c}[k%2]), 255)
		}
	}
	p.Fill(x-2, y-38-bob, 14, 2, dark)
	p.Oval(x+4, y-22, 9, 9, dark, 255) // its number on the flank
	p.Oval(x+4, y-22, 8, 8, numbers[i], 255)
	p.Flat(fmt.Sprint(i+1), x+5, y-26, white, gfx.Center)
	if h.v > 4.6 {
		for k := range 3 {
			p.Oval(x-56-k*14, y-4-k*3+up, 6-k, 4-k, gfx.RGB(0xf6e2b8), uint32(150-k*40))
		}
	}
}

// ---------------------------------------------------------------- the table with the tickets

// bets is the board on which tickets are bought.
type bets struct {
	h     [5]runner
	odds  [5]float64
	n     [5]int
	cur   int
	title string
	then  func(n [5]int, ok bool)
	hits  hits
}

func (b *bets) total() (n int) {
	for _, k := range b.n {
		n += k
	}
	return n
}

func (b *bets) add(g *Game, k int) {
	if k > 0 && (b.total() >= mostBets || g.S.Money < ticket*(b.total()+1)) || k < 0 && b.n[b.cur] == 0 {
		g.Snd.Play("sai")
		return
	}
	b.n[b.cur] += k
	g.Snd.Play("giay")
}

func (b *bets) Update(g *Game) {
	old := b.cur
	switch {
	case g.rep(BUp):
		b.cur = (b.cur + 4) % 5
	case g.rep(BDown):
		b.cur = (b.cur + 1) % 5
	case g.rep(BRight):
		b.add(g, 1)
	case g.rep(BLeft):
		b.add(g, -1)
	case g.hit(BBack):
		g.Pop()
		b.then(b.n, false)
		return
	}
	if old != b.cur {
		g.Snd.Play("chon")
	}
	i := -1
	if g.In.Moved || g.In.Click {
		if i = b.hits.at(g.In.MX, g.In.MY); i >= 0 && i < 15 {
			b.cur = i % 5
		}
	}
	switch {
	case g.In.Click && i >= 5 && i < 10:
		b.add(g, -1)
	case g.In.Click && i >= 10 && i < 15:
		b.add(g, 1)
	case g.In.Click && i == 20 || g.hit(BOk) && !g.In.Click:
		g.S.Money -= ticket * b.total()
		g.Snd.Play("dong_y")
		g.Pop()
		b.then(b.n, true)
	}
}

func (b *bets) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 90)
	p.Board(90, 34, 460, 296)
	p.BigLeaf(320, 20, b.title)
	p.TC(fmt.Sprintf("Mỗi phiếu %d xu. Trúng thì được phiếu quà theo số nhân.", ticket), 320, 58, sub)
	b.hits = b.hits[:0]
	for i := range b.h {
		h := &b.h[i]
		y := 74 + i*42
		p.Row(104, y, 432, i == b.cur)
		b.hits.add(104, y, 300, 38, i)
		p.Oval(122, y+18, 11, 11, dark, 255)
		p.Oval(122, y+18, 10, 10, numbers[i], 255)
		p.Flat(fmt.Sprint(i+1), 123, y+14, white, gfx.Center)
		p.Fit(g.A.S("a/ngua_yen."+h.coat+".trai0"), 142, y, 36)
		p.T(h.name, 188, y+8, ink)
		p.T(g.DB.People[h.who].Name+" cưỡi", 188, y+22, sub)
		p.T([3]string{"Hơi mệt", "Như mọi khi", "Sung sức"}[h.form+1], 290, y+8, [3]gfx.Color{red, sub, green}[h.form+1])
		p.T(map[bool]string{true: "Chắc chân", false: "Hay vấp"}[h.sure >= 85], 290, y+22, sub)
		p.Large(fmt.Sprintf("×%.1f", b.odds[i]), 416, y+11, red, shd, gfx.Right)
		p.Button(432, y+8, 22, 22, "-", false)
		b.hits.add(432, y+8, 22, 22, 5+i)
		p.Large(fmt.Sprint(b.n[i]), 478, y+12, ink, shd, gfx.Center)
		p.Button(504, y+8, 22, 22, "+", false)
		b.hits.add(504, y+8, 22, 22, 10+i)
	}
	n := b.total()
	p.T(fmt.Sprintf("Mua %d phiếu, hết %s xu", n, Xu(n*ticket)), 110, 296, ink)
	p.T("Đang có "+Xu(g.S.Money)+" xu", 110, 310, sub)
	p.Button(396, 292, 136, 24, map[bool]string{true: "Bắt đầu đua", false: "Xem thôi"}[n > 0], true)
	b.hits.add(396, 292, 136, 24, 20)
}

func (b *bets) help(g *Game) Btn {
	if g.T%12 != 0 {
		return 0
	}
	if b.total() < 6 && g.S.Money > ticket*20 {
		return BRight
	}
	return BOk
}

// ---------------------------------------------------------------- the prizes for tickets

// spoil is something that can be had for tickets.
type spoil struct {
	id      string
	n, cost int
}

var spoils = []spoil{{"com_nam", 2, 2}, {"tra_gung", 1, 3}, {"phan_u", 10, 5}, {"banh_thuong", 5, 5}, {"thuoc_bo", 1, 8}, {"hat_hoa_lam", 1, 30}, {"sam_vien", 1, 35}, {"ngoc_trai", 1, 40}, {"da_trang", 1, 60}, {"kim_cuong_hong", 1, 220}, {"sao_mai", 1, 400}}

type exchange struct {
	cur  int
	hits hits
}

func (q *exchange) has(g *Game, s spoil) bool { return s.id != "sao_mai" || g.S.Count["sao:dua"] == 0 }

func (q *exchange) Update(g *Game) {
	old := q.cur
	switch {
	case g.rep(BUp):
		q.cur = (q.cur + len(spoils) - 1) % len(spoils)
	case g.rep(BDown):
		q.cur = (q.cur + 1) % len(spoils)
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		return
	}
	i := -1
	if g.In.Moved || g.In.Click {
		if i = q.hits.at(g.In.MX, g.In.MY); i >= 0 {
			q.cur = i
		}
	}
	if old != q.cur {
		g.Snd.Play("chon")
	}
	if g.In.Click && i < 0 || !g.In.Click && !g.hit(BOk) {
		return
	}
	s := spoils[q.cur]
	switch {
	case !q.has(g, s) || g.S.Count["phieu"] < s.cost || g.S.Room(s.id, 0) < s.n:
		g.Snd.Play("sai")
	default:
		g.S.Count["phieu"] -= s.cost
		if s.id == "sao_mai" {
			g.S.Count["sao:dua"] = 1
		}
		g.S.Add(s.id, s.n, 0)
		g.Snd.Play("qua")
		it := g.DB.Items[s.id]
		g.Note(fmt.Sprintf("+%d %s", s.n, it.Name), g.A.Item(it))
	}
}

func (q *exchange) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 90)
	h := 58 + len(spoils)*24
	y0 := 184 - h/2
	p.Board(170, y0, 300, h)
	p.BigLeaf(320, y0-14, "Đổi phiếu lấy quà")
	q.hits = q.hits[:0]
	for i, s := range spoils {
		y := y0 + 26 + i*24
		it := g.DB.Items[s.id]
		p.Row(182, y, 276, i == q.cur)
		q.hits.add(182, y, 276, 23, i)
		p.Mid(g.A.Item(it), 188, y+1, 20)
		c := ink
		if !q.has(g, s) || g.S.Count["phieu"] < s.cost {
			c = gfx.RGB(0xb8a48c)
		}
		n := it.Name
		if s.n > 1 {
			n = fmt.Sprintf("%s ×%d", n, s.n)
		}
		if !q.has(g, s) {
			n += " (đã đổi)"
		}
		p.T(n, 216, y+8, c)
		p.TR(fmt.Sprintf("%d phiếu", s.cost), 446, y+8, c)
	}
	p.TC(fmt.Sprintf("Đang có %d phiếu quà", g.S.Count["phieu"]), 320, y0+h-22, red)
}

// ---------------------------------------------------------------- the day at the races

func init() {
	contests["dua"] = racing
}

// racing is what the master of the horses offers: three races, and in the last one there is a place for the player's own horse.
func racing(g *Game, f *data.Feast, done func(int)) {
	s := g.S
	p := g.DB.People[f.Host]
	if s.Count["dua_ngay"] != s.Day+1 {
		s.Count["dua_ngay"], s.Count["dua_vong"] = s.Day+1, 0
	}
	round := s.Count["dua_vong"]
	r := rand.New(rand.NewPCG(s.Seed, uint64(s.Day*8+round)))
	guest := round == 2 && f.Knob("doi_thu", 0) > 0
	h, odds := field(r, guest)
	picks := []string{"Xem bảng phiếu", "Lát nữa"}
	b := s.Pet("ngua")
	own := round == 2 && b != nil && s.Grown(b) && b.Sick == 0
	if own {
		picks = []string{"Cưỡi " + b.Name + " vào đua", "Xem bảng phiếu", "Lát nữa"}
	}
	title := fmt.Sprintf("Vòng %d", round+1)
	after := func() {
		s.Min = min(s.Min+float64(f.Takes), float64(f.To-10))
		if s.Count["dua_vong"]++; s.Count["dua_vong"] >= 3 {
			s.Count["thi:"+f.ID] = s.Day + 1
			s.Count["du_thi"]++
		}
	}
	ask := fmt.Sprintf("Vòng %d sắp chạy. Năm con, năm đường. Mua phiếu thì cô Vung ghi sổ, tôi chỉ lo ngựa.", round+1)
	if guest {
		ask = "Vòng cuối. Cô Vó cưỡi con Đuổi Theo, đường số một. Ngựa làng mình chưa con nào chạy trước nó được nửa sân."
	}
	g.Ask(p, "", ask, picks, func(i int) {
		if !own {
			i++
		}
		switch i {
		case 0:
			h[2] = runner{horse: horse{b.Name, b.Coat, "", 4.02 + .045*float64(b.Hearts()), 100}, lane: 2, y: 2, wind: 1}
			g.Fade(func() {
				g.Push(newRace(g, f, h, 2, title, r, func(rank int) {
					after()
					if q := s.Fair(); q != nil {
						q.Rank = rank
					}
					g.placed(b, h[4*r.IntN(2)].horse, rank, func() {
						if guest {
							g.parting(f, rank)
						}
					})
				}))
			})
		case 1:
			g.Push(&bets{h: h, odds: odds, title: title, then: func(n [5]int, ok bool) {
				if !ok {
					return
				}
				g.Fade(func() {
					var q *race
					q = newRace(g, f, h, -1, title+": "+h[0].name+", "+h[1].name+", "+h[2].name+", "+h[3].name+", "+h[4].name, r, func(int) {
						after()
						w := q.winner()
						won := int(math.Round(float64(n[w]) * odds[w]))
						if won > 0 {
							s.Count["phieu"] += won
							g.Snd.Play("vang")
							g.Note(fmt.Sprintf("Trúng %d phiếu quà!", won), g.A.S("i/phieu"))
							return
						}
						for _, k := range n {
							if k > 0 {
								g.Note("Trượt rồi. Phiếu bay theo gió.", g.A.S("i/phieu"))
								return
							}
						}
					})
					g.Push(q)
				})
			}})
		}
	})
}

// placed gives the rider his due. Now and then his horse and another one have taken a liking to each other.
func (g *Game) placed(b *sim.Beast, mate horse, rank int, then func()) {
	b.Warm(40)
	key := "sau"
	switch {
	case rank == 1:
		key = "nhat"
		g.S.Count["nhat:dua_ngua"]++
		g.S.Count["thang_hoi"]++
		g.S.Count["phieu"] += 60
		b.Medal = true
		g.cheer(g.W.Me.Map)
		g.Snd.Play("thang_hoi")
		g.prize([]data.Give{{ID: "tien", N: 5000}})
		g.Note("+60 phiếu quà", g.A.S("i/phieu"))
	case rank <= 3:
		key = "nhi"
		g.S.Count["phieu"] += 20
		g.Snd.Play("vang")
		g.prize([]data.Give{{ID: "tien", N: 1200}})
		g.Note("+20 phiếu quà", g.A.S("i/phieu"))
	}
	g.Say(g.DB.People["thong"], map[string]string{"nhat": "cuoi", "nhi": "vui", "sau": ""}[key], g.pickText("*dua_"+key), func() {
		if g.S.Pairs(b) {
			g.S.Breed(b, &sim.Beast{Kind: b.Kind, Coat: mate.coat, Name: mate.name}, "ong_nghe", 40, 90)
			g.Say(g.DB.People["thong"], "cuoi", strings.ReplaceAll(g.S.Expecting(b.Kind).About(g.pickText("*dua_quen")), "{chu}", g.DB.People[mate.who].Name), then)
			return
		}
		then()
	})
}
