package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"math"
)

// match is a fight of two chickens without spurs: whoever is pushed off the straw has lost. Three opponents wait in a row.
// Knobs: san=.7 of the room; tron=1.55 times as slippery.
type match struct {
	arcade
	w, slip float64
	b       *sim.Beast
	coat    string
	me, it  float64 // how far each stands on the straw
	charge  int
	rush    int // frames of my own run
	pow     float64
	hop     int // jumping back
	stun    int // frames the other one sees stars
	ready   int // the other one lowers its head
	next    int // frames until it does so again
	charg   int // frames of the other one's run
	bout    int
	won     int
	pause   int
	msg     string
	fx      int
}

const (
	straw   = 190. // from the middle to the edge of the straw
	reachR  = 74.  // between two that push each other
	warning = 34
)

var foes = [3]struct {
	name, coat, who string
	size            float64
	rest            int // frames between two attacks
}{{"Lớp Phó", "ri", "nhep", 34, 92}, {"Mào Đỏ", "hoa", "co_mo", 46, 74}, {"Đại Tướng", "ac", "chu_co", 58, 58}}

func newMatch(g *Game, f *data.Feast, b *sim.Beast, done func(int)) *match {
	q := &match{arcade: newArcade(g, f.Rule, "E, Cách hoặc chuột trái: giữ rồi thả. Né: mũi tên trái, A hoặc chuột phải.", done), b: b, coat: b.Coat, w: straw * f.Knob("san", 1), slip: f.Knob("tron", 1)}
	q.start()
	return q
}

func (q *match) start() {
	q.me, q.it = 320-reachR/2-20, 320+reachR/2+20
	q.charge, q.rush, q.hop, q.stun, q.ready, q.charg, q.next, q.pause = 0, 0, 0, 0, 0, 0, foes[q.bout].rest, 90
	q.msg = fmt.Sprintf("%s gặp %s", q.b.Name, foes[q.bout].name)
}

func (q *match) Update(g *Game) {
	if !q.tick(g) {
		return
	}
	if q.fx > 0 {
		q.fx--
	}
	if q.pause > 0 {
		if q.pause--; q.pause == 0 && (q.it > 320+q.w || q.me < 320-q.w) {
			if q.bout == 2 || q.me < 320-q.w && q.bout > 0 && q.won < q.bout {
				q.close(g)
				return
			}
			q.bout++
			q.start()
		}
		return
	}
	f := foes[q.bout]
	strong := .72 + .045*float64(q.b.Hearts())
	// the other one
	switch {
	case q.stun > 0:
		q.stun--
	case q.charg > 0:
		q.charg--
		q.it -= 5
		if q.it-q.me < reachR {
			q.charg = 0
			if q.hop > 0 { // it runs into nothing
				q.stun = 62
				g.Snd.Play("vung")
				break
			}
			q.me -= f.size * q.slip
			q.charge = 0
			q.fx = 12
			g.Snd.Play("huc")
		}
	case q.ready > 0:
		if q.ready--; q.ready == 0 {
			q.charg = 30
		}
	default:
		if q.next--; q.next <= 0 {
			q.ready, q.next = warning, f.rest+q.r.IntN(50)
			g.Snd.Play("cuc_tac")
		}
		q.it += max(-1.6, min(1.6, q.me+reachR+26-q.it))
	}
	// mine
	switch back := g.hit(BLeft) || g.hit(BAlt); {
	case q.hop > 0:
		q.hop--
		q.me += map[bool]float64{true: -2, false: 0}[q.hop > 14]
	case q.rush > 0:
		q.rush--
		q.me += 6
		if q.it-q.me < reachR {
			q.rush = 0
			k := q.pow * strong
			if q.stun > 0 {
				k *= 1.8
			} else if q.ready > 0 && q.pow > 40 { // thrown off balance before it starts
				q.ready, q.stun = 0, 30
			}
			q.it += k * q.slip
			q.fx = 12
			g.Snd.Play("huc")
		} else if q.rush == 0 { // on slippery straw it slides on
			q.me = min(q.it-reachR, q.me+60*(q.slip-1))
		}
	case back:
		q.hop, q.charge = 26, 0
		g.Snd.Play("nem")
	case g.down(BOk):
		if q.charge = min(60, q.charge+1); q.charge == 20 || q.charge == 40 || q.charge == 60 {
			g.Snd.Play(fmt.Sprint("don", q.charge/20))
		}
	case q.charge > 0:
		q.pow, q.rush, q.charge = 12+float64(q.charge)*.8, 26, 0
		g.Snd.Play("vung")
	default:
		q.me += max(-1.2, min(1.2, q.it-reachR-26-q.me))
	}
	if q.it > 320+q.w || q.me < 320-q.w {
		q.pause = 80
		if q.it > 320+q.w {
			q.won++
			q.msg = f.name + " ra khỏi vòng!"
			g.Snd.Play("vo_tay")
		} else {
			q.msg = q.b.Name + " ra khỏi vòng rồi."
			g.Snd.Play("cuc_tac")
		}
	}
}

func (q *match) close(g *Game) {
	q.b.Warm(20 + 20*q.won)
	rank := [4]int{4, 3, 2, 1}[q.won]
	if rank == 1 && !q.b.Medal {
		q.b.Medal = true
		g.Note(q.b.Name+" được đeo huy chương!", g.A.S("i/huy_chuong"))
	}
	q.finish(g, rank, fmt.Sprintf("%s thắng %d trên 3 trận.", q.b.Name, q.won))
}

func (q *match) help(g *Game) Btn {
	switch {
	case q.over > 0:
		return q.leave(g)
	case q.pause > 0 || q.t < 0:
		return 0
	case q.charg > 0 && q.it-q.me < reachR+40 && q.hop == 0:
		return BLeft
	case q.ready > 0 && q.charge < 36:
		return 0
	case q.charge < 46+int(10*hash(q.won+q.bout)):
		return BOk
	}
	return 0
}

func (q *match) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x8fd860))
	for y := range 14 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(0x9adcf8), gfx.RGB(0xe6f8f4), uint32(y*18)))
	}
	for i := range 3 { // people behind a fence
		for k := range 22 {
			id := g.DB.Folk[(k*7+i*23+3)%70]
			s, _ := g.A.Folk(g.A.Row(id), 0, 0)
			hop := int(3 * math.Abs(math.Sin(float64(g.T+k*17+i*5)/13)))
			p.Draw(s, k*30-12+i%2*15, 40+i*24-hop)
		}
	}
	for x := 0; x < 640; x += 34 {
		p.Fill(x, 128, 6, 34, gfx.RGB(0x5a352c))
		p.Fill(x+1, 129, 4, 32, gfx.RGB(0xd9985e))
	}
	for _, y := range [2]int{136, 150} {
		p.Fill(0, y, 640, 6, gfx.RGB(0x5a352c))
		p.Fill(0, y+1, 640, 4, gfx.RGB(0xe8b07c))
	}
	p.Fill(0, 162, 640, 198, gfx.RGB(0x8fd860))
	for i := range 80 {
		p.Fill(int(hash(i)*640), 166+int(hash(i+99)*190), 5, 2, gfx.RGB(0x62b848))
	}
	w := int(q.w)
	p.Oval(320, 262, w+42, 62, gfx.RGB(0x8a5a2c), 255)
	p.Oval(320, 260, w+38, 58, gfx.RGB(0xc98f4c), 255)
	p.Oval(320, 260, w+22, 50, map[bool]gfx.Color{false: gfx.RGB(0xecd096), true: gfx.RGB(0xf8e8a0)}[q.slip > 1], 255)
	for i := range 90 {
		a, r := hash(i)*6.28, math.Sqrt(hash(i+200))
		p.Fill(320+int((q.w+10)*r*math.Cos(a)), 260+int(46*r*math.Sin(a)), 9, 1, gfx.RGB([2]uint32{0xfff2c8, 0xc89c58}[i%2]))
	}
	f := foes[q.bout]
	hen := func(coat string, x, y int, face bool, fr int, fat int) {
		s := g.A.Twice(g.A.Twice(g.A.S(fmt.Sprintf("a/ga.%s.trai%d", coat, fr))))
		p.Oval(x, 262, 30+fat, 7, night, 70)
		p.DrawEx(s, x-s.W/2, y-s.H, face, 255)
	}
	walk := [2]int{1, 2}[g.T/6%2]
	// mine looks to the right
	x, y, fr := int(q.me), 264, 0
	if q.rush > 0 {
		fr = walk
	}
	if q.hop > 0 {
		y -= int(26 * math.Sin(float64(q.hop)/26*math.Pi))
		fr = 1
	}
	if q.charge > 0 {
		x += g.T % 2 * (1 + q.charge/20)
	}
	if q.me < 320-q.w {
		y += 14
	}
	hen(q.coat, x, y, true, fr, q.charge/6)
	if q.charge > 0 { // feathers on end
		for i := range q.charge / 8 {
			a := float64(i)*1.1 + float64(g.T)/9
			p.Fill(x+int(40*math.Cos(a)), y-40+int(34*math.Sin(a)), 3, 2, gold)
		}
		p.Fill(x-32, y+10, 64, 8, dark)
		p.Fill(x-30, y+12, q.charge, 4, map[bool]gfx.Color{true: red, false: gfx.RGB(0xf0a83c)}[q.charge > 56])
	}
	x, y, fr = int(q.it), 264, 0
	switch {
	case q.charg > 0:
		fr = walk
	case q.ready > 0:
		x += g.T % 2 * 3
		y += 4
	case q.stun > 0:
		for i := range 3 {
			a := float64(g.T)/7 + float64(i)*2.1
			p.Draw(g.A.S("u/sao"), x-8+int(30*math.Cos(a)), y-104+int(8*math.Sin(a)))
		}
	}
	if q.it > 320+q.w {
		y += 14
	}
	hen(f.coat, x, y, false, fr, 0)
	if q.ready > 0 {
		p.Large("!", x, y-118-q.ready%6/3*2, red, shd, gfx.Center)
	}
	if q.fx > 0 {
		m := int(q.me+q.it) / 2
		for i := range 8 {
			a := float64(i) * .785
			r := float64(12-q.fx)*2.4 + 8
			p.Oval(m+int(r*math.Cos(a)), 226+int(r*math.Sin(a)), 3, 3, white, uint32(q.fx*20))
		}
	}
	p.folk(g, f.who, 590, 262, 2, 0)
	p.hero(g, 50, 262, 3, 0)
	p.Plate(16, 14, 170, 30, plateRim, fill, plateDk)
	p.T(clip(g.A.F, q.b.Name, 150), 28, 24, ink)
	p.Plate(454, 14, 170, 30, plateRim, fill, plateDk)
	p.TR(f.name, 612, 24, ink)
	for i := range 3 {
		p.Oval(296+i*24, 28, 9, 9, dark, 255)
		p.Oval(296+i*24, 28, 7, 7, map[bool]gfx.Color{true: gold, false: gfx.RGB(0x8a7c98)}[i < q.won], 255)
	}
	if q.pause > 0 && q.t > 0 && q.over == 0 {
		p.BigLeaf(320, 176, q.msg)
	}
	q.frame(g)
}

func init() {
	contests["ga"] = func(g *Game, f *data.Feast, done func(int)) {
		g.parade("Chọn gà lên sàn", "Con nào thân với mình thì đẩy khỏe hơn.", []string{"ga"}, func(b *sim.Beast) {
			if b == nil {
				done(0)
				return
			}
			g.Fade(func() { g.Push(newMatch(g, f, b, done)) })
		})
	}
}
