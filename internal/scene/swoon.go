package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"strings"
)

// swoon is the end of a day that was too long. Worn out he reels, goes down on his knees and falls; at two in the morning
// he nods, sits down and tips over. Whoever is near comes running, and the picture closes like his eyes.
type swoon struct {
	t     int
	sleep bool
	x, y  float64
	dir   world.Dir
	help  *world.Actor // who has seen it
	path  []world.Pt
	dog   *world.Animal // or who has smelt it
	dust  play          // lends its flying bits
	voice string
}

// Frames at which things happen.
const (
	knees  = 96
	falls  = 132
	seen   = 58
	heavy  = 178 // the eyelids
	shut   = 262
	gone_  = 300
	taken  = 420
	coming = 150 // frames to come to
)

func (g *Game) faint() {
	w := g.W
	w.Dismount()
	w.Release()
	if q, ok := g.stack[0].(*play); ok { // whatever he had in hand is forgotten
		*q = play{slot: q.slot, leafT: 150}
	}
	me := &w.Me
	q := &swoon{sleep: g.S.Tired < 100, x: me.X, y: me.Y, dir: me.Dir}
	m := w.Maps[me.Map]
	best := 340.
	for _, a := range w.Here(me.Map) {
		if d := math.Hypot(a.X-me.X, a.Y-me.Y); d < best && a.P.Kind != "than" && !a.P.Tiny() && ghosts[a.P.ID] == 0 && !w.Abed(a) {
			q.help, best = a, d
		}
	}
	if q.help == nil {
		for _, a := range w.Herd {
			if d := math.Hypot(a.X-me.X, a.Y-me.Y); a.Map == me.Map && a.K.ID == "cho" && a.B != nil && !a.Young && !a.Hid && d < best {
				q.dog, best = a, d
			}
		}
	}
	if q.help != nil && m != nil {
		side := math.Copysign(24, q.help.X-me.X)
		q.path = m.Path(world.Pt{X: q.help.X, Y: q.help.Y}, world.Pt{X: me.X + side, Y: me.Y + 2})
	}
	g.Snd.Music("")
	g.Snd.Play(map[bool]string{true: "ngap", false: "choang"}[q.sleep])
	g.Push(q)
}

func (q *swoon) Covers() bool { return true }

func (q *swoon) Update(g *Game) {
	q.t++
	if g.S.Count["faint"] > 0 && q.t < shut && g.hit(BOk|BBack|BMenu) { // he has been through this before
		q.t = shut
	}
	for i := 0; i < len(q.dust.drops); i++ {
		d := &q.dust.drops[i]
		d.x, d.y, d.vy, d.t = d.x+d.vx, d.y+d.vy, d.vy+.1, d.t-1
		if d.t <= 0 {
			q.dust.drops = append(q.dust.drops[:i], q.dust.drops[i+1:]...)
			i--
		}
	}
	if q.dust.shake > 0 {
		q.dust.shake--
	}
	switch q.t {
	case seen:
		if a := q.help; a != nil {
			a.Bubble, a.BubT, a.Hop = "than", 60, 18
			feels(a, "ngac", 600)
			g.Snd.Play("bong")
		}
	case knees:
		g.Snd.Play("khuyu")
		q.dust.burst(q.x, q.y, 6, gfx.RGB(0xf0e0b8), gfx.RGB(0xd8c090))
	case falls + 6:
		g.Snd.Play("nga")
		q.dust.shake = 9
		q.dust.burst(q.x-12, q.y, 9, gfx.RGB(0xf0e0b8), gfx.RGB(0xd8c090))
		q.dust.burst(q.x+12, q.y, 9, gfx.RGB(0xf0e0b8), gfx.RGB(0xd8c090))
	case shut:
		q.voice = g.cryOut(q)
	case taken:
		q.end(g)
		return
	}
	if q.dog != nil && q.t > seen && q.t < gone_+60 && q.t%34 == 0 {
		g.Snd.Play("gau")
	}
	if q.t > seen && q.t < shut { // help comes
		if a := q.help; a != nil {
			a.Go = false
			if len(q.path) > 0 && q.t > seen+16 {
				p := q.path[0]
				dx, dy := p.X-a.X, p.Y-a.Y
				d := math.Hypot(dx, dy)
				if d < 2.6 {
					a.X, a.Y = p.X, p.Y
					q.path = q.path[1:]
				} else {
					a.X, a.Y = a.X+dx/d*2.6, a.Y+dy/d*2.6
					a.Go, a.Walk = true, a.Walk+2.6
					a.Dir = toward(dx, dy)
				}
			} else if len(q.path) == 0 {
				a.Dir = toward(q.x-a.X, q.y-a.Y)
				if a.BubT == 0 && math.Hypot(q.x-a.X, q.y-a.Y) < 60 {
					a.Bubble, a.BubT = "mo_hoi", 200
				}
			}
			if a.BubT > 0 {
				a.BubT--
			}
			if a.Hop > 0 {
				a.Hop--
			}
		}
		if a := q.dog; a != nil {
			dx, dy := q.x+26-a.X, q.y+4-a.Y
			d := math.Hypot(dx, dy)
			if a.Go = d > 4; a.Go {
				a.X, a.Y, a.Walk, a.Pose = a.X+dx/d*2.8, a.Y+dy/d*2.8, a.Walk+2.8, world.Standing
				a.Dir = toward(dx, dy)
			} else {
				a.Dir = world.Left
				a.Z = 5 * math.Abs(math.Sin(float64(q.t)/6))
			}
		}
	}
}

func toward(dx, dy float64) world.Dir {
	if math.Abs(dx) > math.Abs(dy) {
		return map[bool]world.Dir{true: world.Left, false: world.Right}[dx < 0]
	}
	return map[bool]world.Dir{true: world.Up, false: world.Down}[dy < 0]
}

// cryOut is the last thing he hears.
func (g *Game) cryOut(q *swoon) string {
	key := "*ngat_vang"
	switch {
	case q.help != nil:
		key = "*ngat_" + ageOf(q.help.P)
	case q.dog != nil:
		return strings.ReplaceAll(g.pickText("*ngat_cho"), "{cho}", q.dog.B.Name)
	}
	return g.pickText(key)
}

// place is the word of a group that belongs to where he is; the one for "0" does for everywhere else.
func (g *Game) here(key string) string {
	other := ""
	for _, l := range g.DB.Texts[key] {
		if l.Tags[0] == g.W.Me.Map {
			return l.Text
		} else if l.Tags[0] == "0" {
			other = l.Text
		}
	}
	return other
}

// end is the night in between: he wakes in the clinic, or in a storm at home.
func (q *swoon) end(g *Game) {
	s := g.S
	who, where := g.DB.People[g.here("*ai_tim")], g.here("*o_dau")
	switch {
	case q.help != nil:
		who = q.help.P
	case s.AtHome() && g.W.Me.Map == "nong_trai":
		who = g.DB.People[s.Wife.ID]
	}
	had := s.Money
	s.Sleep(true)
	g.W.Morning()
	m, key := "phong_kham", map[bool]string{true: "*tinh_guc", false: "*tinh_ngat"}[q.sleep]
	if s.Storm() { // nobody can walk home today
		m, key = s.House(), "*tinh_bao"
	}
	g.W.Place(m, "giuong")
	g.save()
	name, l := who.Name, g.DB.Texts[key][(s.Count["faint"]-1)%len(g.DB.Texts[key])]
	switch {
	case who.ID == "thien": // he tells it himself
		name, l = "tôi", g.DB.Texts[key][0]
	case q.help == nil && q.dog != nil:
		name += " nghe " + q.dog.B.Name + " sủa,"
	}
	text := strings.NewReplacer("{ai}", name, "{Ai}", data.Upper(name), "{o_dau}", where).Replace(l.Text)
	if n := had - s.Money; n > 0 {
		text += fmt.Sprintf(" Tiền thuốc hết %s xu.", Xu(n))
	}
	g.Pop()
	g.Push(&waking{mood: l.Mood, text: text, sleep: q.sleep})
}

func (q *swoon) Draw(g *Game) {
	me := world.Body{Map: g.W.Me.Map, X: q.x, Y: q.y}
	reel := min(1, float64(q.t)/50)
	c := cast{Map: me.Map, X: q.x + 5*math.Sin(float64(q.t)/23)*reel, Y: q.y, Folk: g.W.Here(me.Map), Me: &me, Clock: -1, Shake: q.dust.shake}
	c.Zoom = min(g.Scale*2, g.near()+q.t/12) // the world shrinks to what is right before him
	c.Net = "choang"
	switch {
	case q.t >= falls:
		c.Lying = true
	case q.sleep && q.t >= knees-20:
		c.Net, c.Pose = "nham", Seated
		me.X += float64((q.t - knees) / 12 % 2)
	case q.sleep: // nods, wakes with a start, nods again
		c.Net = "nham"
		if q.t < 40 {
			c.Net = "ngap"
		} else if q.t%26 < 7 {
			c.Net = "met"
		}
	case q.t >= knees:
		c.Pose = Kneel
		me.X += 1.5 * math.Sin(float64(q.t)/5)
	default:
		if q.t < 24 {
			c.Net = "xanh"
		}
		me.X += 7 * reel * math.Sin(float64(q.t)/10)
		me.Go, me.Walk = true, float64(q.t)*1.1
	}
	if q.sleep && c.Lying {
		c.Net = "nham"
	}
	if q.t >= falls { // his hat rolls away
		k := min(34, q.t-falls)
		n := map[bool]int{true: 0, false: (4 - k/6%4) % 4}[k == 34]
		c.Props = []prop{{s: g.A.turned("mu", n, g.A.S("v/mu_rom")), x: me.X + 16 + float64(k), y: me.Y + 1 - 16*math.Abs(math.Sin(float64(k)/7))*(1-float64(k)/34)}}
	}
	g.village(c)
	x, y := int(me.X-g.cam[0]), int(me.Y-g.cam[1])
	v := g.View
	switch {
	case !q.sleep && q.t > 14 && q.t < heavy+40: // stars
		up := 44
		if q.t >= falls {
			up, x = 26, x-14
		} else if q.t >= knees {
			up = 38
		}
		for i := range 3 {
			a := float64(q.t)/8 + float64(i)*2.1
			X, Y := x+int(13*math.Cos(a)), y-up+int(4*math.Sin(a))
			k := gfx.RGB(0xffe070)
			v.Fill(X-1, Y, 3, 1, k)
			v.Fill(X, Y-1, 1, 3, k)
			v.Fill(X, Y, 1, 1, white)
		}
	case q.sleep && q.t > falls:
		v.Draw(g.A.S("u/b_ngu"), x-24, y-38+int(1.5*math.Sin(float64(q.t)/20)))
	}
	for _, d := range q.dust.drops {
		v.Fill(int(d.x-g.cam[0]), int(d.y-g.cam[1]), 2, 2, d.c)
	}
	g.gloom(.35 + min(1.2, float64(q.t)/120) + .12*math.Sin(float64(q.t)/9))
	open := 1.
	switch t := float64(q.t); {
	case q.t >= shut:
		open = 0
	case q.t > heavy+48:
		open = .42 * (1 - (t-heavy-48)/float64(shut-heavy-48))
	case q.t > heavy+26:
		open = .2 + .22*(t-heavy-26)/22
	case q.t > heavy:
		open = 1 - .8*(t-heavy)/26
	}
	g.lids(open)
	if q.voice != "" && q.t > gone_-20 {
		l := g.A.F.Wrap(g.Fill(nil, q.voice), 270)
		a := min(255, (q.t-gone_+20)*9)
		if q.t > taken-24 {
			a = max(0, (taken-q.t)*10)
		}
		k := gfx.Mix(gfx.RGB(0x100a18), gfx.RGB(0xf4e8d8), uint32(a))
		for i, s := range l {
			g.P.Text(g.A.F, s, 320, 172-len(l)*12+i*26, gfx.Style{Col: k, Al: gfx.Center, Big: true})
		}
	}
}

// waking opens his eyes again: he lies in bed, somebody stands by it.
type waking struct {
	t     int
	mood  string
	text  string
	sleep bool
	said  bool
}

func (q *waking) Covers() bool { return true }

func (q *waking) Update(g *Game) {
	if q.t++; q.t == 1 {
		if a := g.W.ByID["thien"]; a != nil { // the doctor has watched over him
			b := g.bed()
			a.Map, a.X, a.Y, a.Dir, a.Go, a.Away = g.W.Me.Map, b.x-28, b.y+58, world.Right, false, false
		}
	}
	if q.t < coming && g.S.Count["faint"] > 1 && g.hit(BOk|BBack|BMenu) {
		q.t = coming
	}
	if q.t >= coming && !q.said {
		q.said = true
		g.Say(g.DB.People["thien"], q.mood, q.text, func() {
			g.Pop()
			g.Snd.Play("chan_go")
			g.stories(g.S.News, func() { g.daybreak(g.S.Morn) }) // the night went on without him
		})
	}
}

type berth struct {
	x, y float64 // the middle of his pillow, the upper edge of the bed
	left int
	s    gfx.Sprite
}

// bed is the one next to the spot where he gets up.
func (g *Game) bed() berth {
	m := g.W.Maps[g.W.Me.Map]
	best, o := 1e9, berth{x: g.W.Me.X, y: g.W.Me.Y - 40}
	for _, t := range append(m.Things[:len(m.Things):len(m.Things)], g.roomThings(m)...) {
		if !strings.Contains(t.Name, "giuong") {
			continue
		}
		s := g.A.S("p/" + t.Name) // most of them are painted into the room
		if s.W == 0 {
			s = g.A.In(t.Name, 0)
		}
		x := float64(t.X + s.W/2)
		if s.W > 40 { // his side of the wide one
			x = float64(t.X + 14)
		}
		if d := math.Hypot(x-g.W.Me.X, float64(t.Y+45)-g.W.Me.Y); d < best {
			best, o = d, berth{x, float64(t.Y), t.X, s}
		}
	}
	return o
}

func (q *waking) Draw(g *Game) {
	b := g.bed()
	c := cast{Map: g.W.Me.Map, X: b.x, Y: b.y + 34, Folk: g.W.Here(g.W.Me.Map), Clock: -1, Eye: &eye{b.x, b.y + 34, float64(g.Scale * 2), float64(2 * g.Scale * max(0, min(44, (q.t-coming+30)*2)))}}
	g.village(c)
	v := g.View
	x, y := int(b.x-g.cam[0]), int(b.y-g.cam[1])
	net := "met"
	if q.t < coming-40 || blink(g.T, 0) {
		net = "nham"
	}
	if q.said {
		net = map[bool]string{true: "ngai", false: "met"}[q.sleep]
	}
	h, _ := g.A.MeAs(world.Down, 0, Bare, net)
	v.Draw(h.Sub(0, 0, h.W, 25), x-15, y+quilt-23)
	if b.s.H > 0 {
		v.Draw(b.s.Sub(0, quilt, b.s.W, b.s.H-quilt), b.left-int(g.cam[0]), y+quilt+(g.T/40%2))
	}
	if !q.sleep { // a wet cloth
		v.Fill(x-7, y+quilt-13, 14, 4, gfx.RGB(0x7aa8d8))
		v.Fill(x-6, y+quilt-13, 12, 3, gfx.RGB(0xe8f4ff))
	}
	open := 1.
	switch t := float64(q.t); { // it takes him three tries
	case q.t < 24:
		open = .16 * t / 24
	case q.t < 40:
		open = .16 * (1 - (t-24)/16)
	case q.t < 70:
		open = .4 * (t - 40) / 30
	case q.t < 84:
		open = .4 * (1 - .9*(t-70)/14)
	case q.t < coming-20:
		open = .04 + .96*(t-84)/float64(coming-20-84)
	}
	g.lids(open)
}
