package scene

import (
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// How the player feels shows on himself: a face, a way to stand, breath, sweat. The faces are drawn in art/nguoi.py.

// feeling is what something that has just happened does to his face.
type feeling struct {
	net   string
	pose  int // when he stands still
	t     int // frames left
	then  string
	shake bool // his head, or the wet off him
}

// Feel puts a feeling on the player's face for n frames.
func (g *Game) Feel(net string, n int) { g.feel = feeling{net: net, t: n} }

// Cheer is a joy that takes both arms.
func (g *Game) Cheer() { g.feel = feeling{net: "vui", pose: Raise, t: 80} }

// Refuse is a no: something cannot be done.
func (g *Game) Refuse() {
	g.Snd.Play("sai")
	g.feel = feeling{net: "met", t: 26, shake: true}
}

func (f *feeling) pass() {
	if f.t--; f.t == 0 && f.then != "" {
		*f = feeling{net: f.then, t: 60}
	}
}

// How worn out he is.
const (
	fresh = iota
	weary // his eyelids are heavy
	spent // blue in the face: the next stroke may be the last one
)

func (g *Game) worn() int {
	switch s := g.S; {
	case s.Stam == 0 || s.Tired > 80:
		return spent
	case s.Stam*10 < s.StamMax*3 || s.Tired > 55:
		return weary
	}
	return fresh
}

// mug is his head beside the strength bar, with the face he has on the map.
func (g *Game) mug(x, y int) {
	net := g.bearing(0).net
	if net == "" {
		net = map[int]string{weary: "met", spent: "xanh"}[g.worn()]
	}
	s, _ := g.A.MeAs(world.Down, 0, Bare, net)
	g.P.Draw(s.Sub(7, 5, 16, 20), x, y)
}

// wears tells whether he has his straw hat on: he takes it off under a roof.
func (g *Game) wears(m *world.Map) int {
	if m.Outdoor || m.ID == world.Cave {
		return Hatted
	}
	return Bare
}

// bearing is how he looks in this frame. still = for how long he has not taken a step.
type bearing struct {
	net  string
	pose int
	dx   int // a tremble
	dy   int // a breath
}

func (g *Game) bearing(still int) (b bearing) {
	s, t := g.S, g.T
	m := g.W.Maps[g.W.Me.Map]
	every := func(n, from, long int) bool { q := (still - from) % n; return still >= from && q < long } // a habit that comes back
	hot := s.Season() == 1 && s.Weather == "nang" && m.Outdoor && s.Clock() >= 11*60 && s.Clock() < 15*60+30
	cold := s.Season() == 3 && m.Outdoor
	late := s.Clock() >= 24*60
	worn := g.worn()
	switch {
	case g.feel.t > 0:
		b.net, b.pose = g.feel.net, g.feel.pose
		if b.net == "an" && t/8%2 == 0 {
			b.net = "an1"
		}
		if g.feel.shake {
			b.dx = [4]int{-1, 0, 1, 0}[g.feel.t/3%4]
		}
	case worn == spent:
		b.net = "xanh"
		if still > 30 {
			b.pose, b.dy = Spent, t/18%2
		} else if t%150 < 10 { // his feet do not go where he wants
			b.dx = [2]int{1, -1}[t/150%2]
		}
	case late && every(420, 60, 70):
		b.net = "ngap"
	case late:
		b.net = map[bool]string{true: "nham", false: "met"}[t%130 < 26]
	case worn == weary:
		b.net = "met"
		if every(260, 40, 54) {
			b.pose = Brow
		} else if still > 20 {
			b.dy = t / 30 % 2
		}
	case cold && (still > 70 || s.Storm()):
		b.net, b.dx = "ret", t/3%2
		b.pose = Swing // his hands before his chest
	case hot && every(300, 90, 60):
		b.net, b.pose = "nong", Brow
	case still > 3600: // a minute on the same spot
		b.net, b.pose = "nham", Seated
	case still > 1500:
		b.pose = Seated
	}
	if b.net == "" && blink(t, 0) || b.pose == Seated && b.net == "" && blink(t, 0) {
		b.net = "nham"
	}
	return b
}

// blink tells whether the eyes of somebody are shut in this frame: everybody has his own time.
func blink(t, who int) bool {
	n := 170 + who*37%90
	q := (t + who*53) % (n * 3)
	return q%n < 6 || q > 2*n && q-2*n < 20 && q-2*n > 13 // and now and then twice
}

// aura is what hangs in the air around him: his breath in the cold, drops of sweat, a bubble when he nods off.
func (g *Game) aura(b bearing, x, y, still int) {
	v, t := g.View, g.T
	side := map[world.Dir]int{world.Left: -9, world.Right: 9}[g.W.Me.Dir]
	if g.S.Season() == 3 && g.W.Maps[g.W.Me.Map].Outdoor {
		if q := t % 90; q < 40 && g.W.Me.Dir != world.Up {
			a := uint32(150 - q*7/2)
			v.Oval(x+side+side*q/40, y-20-q/8, 2+q/12, 1+q/14, white, a)
		}
	}
	if b.net == "xanh" || b.net == "nong" || b.net == "met" && b.pose == Brow {
		for i := range 2 {
			if q := (t + i*31) % 62; q < 26 {
				X, Y := x-10+i*20+(i*2-1)*q/5, y-31+q*q/40
				v.Fill(X, Y, 1, 1, gfx.RGB(0xe4f6ff))
				v.Fill(X-1+i, Y+1, 2, 2, gfx.RGB(0x7cc4f8))
			}
		}
	}
	if still > 3700 && b.pose == Seated {
		v.Draw(g.A.S("u/b_ngu"), x-2, y-52+int(1.5*math.Sin(float64(t)/20)))
	}
}

// gloom darkens the edges of the picture, with the beat of the heart.
func (g *Game) gloom(a float64) {
	v := g.View
	cx, cy := float64(v.W)/2, float64(v.H)/2
	n := gfx.RGB(0x1a1838)
	for y := range v.H {
		dy := (float64(y) - cy) / cy
		dy *= dy
		if dy < .1 && a < .2 {
			continue
		}
		for x := range v.W {
			dx := (float64(x) - cx) / cx
			if d := dx*dx + dy - .62; d > 0 {
				v.Shade(x, y, 1, 1, n, uint32(min(220, d*a*255)))
			}
		}
	}
}

// lids are his own eyelids, open from 0 to 1, over everything.
func (g *Game) lids(open float64) {
	if open >= 1 {
		return
	}
	p := &g.P
	black := gfx.RGB(0x100a18)
	for x := range 640 {
		k := (float64(x) - 320) / 320
		h := int(max(0, open) * 306 * (1 - .4*k*k))
		if open <= 0 {
			h = 0
		}
		p.Fill(x, 0, 1, 180-min(180, h), black)
		p.Fill(x, 180+min(180, h), 1, 180-min(180, h), black)
	}
}

// turned is a sprite a quarter turn to the left, n times: somebody who lies, a hat that rolls.
func (a *Art) turned(key string, n int, s gfx.Sprite) gfx.Sprite {
	return a.keep("quay."+key+string(rune('0'+n)), func() *gfx.Image {
		m := gfx.New(s.W, s.H)
		m.Draw(s, 0, 0)
		for range n {
			o := gfx.New(m.H, m.W)
			for y := range m.H {
				for x := range m.W {
					o.Pix[(m.W-1-x)*o.W+y] = m.Pix[y*m.W+x]
				}
			}
			m = o
		}
		return m
	}).Whole()
}

// ageOf is how the texts call the three ages: tre, lon, gia.
func ageOf(p *data.Person) string {
	switch {
	case p.Age < 14:
		return "tre"
	case p.Age >= 60:
		return "gia"
	}
	return "lon"
}

// blush is what is left on his face after a word with somebody he is fond of.
func (g *Game) blush(p *data.Person) {
	if w := g.S.Wife; w != nil && w.ID == p.ID || p.Love && p.Kind == "" && g.S.Spouse(p.ID) == "" && g.S.Rel(p.ID).Hearts() >= 6 {
		g.Feel("ngai", 100)
	}
}

// weigh notices when he gets worse, tells it once a day, and lets it be heard.
func (p *play) weigh(g *Game) {
	n, t := g.worn(), g.T
	if n > p.worn {
		key := [3]string{"", "bao_met", "bao_xanh"}[n]
		if g.Snd.Play("tho"); g.S.Count[key] != g.S.Day+1 {
			g.S.Count[key] = g.S.Day + 1
			g.Note(g.pickText("*"+key), g.A.S("u/b_mo_hoi"))
		}
	}
	p.worn, g.W.Weak = n, n == spent
	if d := g.S.Pet("cho"); n == spent && t%420 == 200 && d != nil && d.Out && g.W.Of(d).Map == g.W.Me.Map { // his dog whimpers
		g.Snd.Play("gau_con")
		g.W.Of(d).Tell("so")
	}
	switch {
	case n == spent && t%240 == 0 || n == weary && t%520 == 0 && p.still > 20:
		g.Snd.Play("tho")
	case n == spent && t%62 == 0:
		g.Snd.Play("tim_dap")
	case g.S.Clock() >= 24*60 && p.still >= 60 && (p.still-60)%420 == 0:
		g.Snd.Play("ngap")
	}
}

// kick throws up what lies on the ground behind a running foot.
func (p *play) kick(g *Game, on string) {
	c := map[string][2]uint32{"chan_co": {0xb4e878, 0x6cc050}, "chan_dat": {0xf6e8c4, 0xd8c090}, "chan_tuyet": {0xffffff, 0xd4e2f4}}[on]
	if g.S.Wet() && c[0] != 0 {
		c = [2]uint32{0xc4ecff, 0x7cc8f6}
	}
	if c[0] == 0 { // planks and tiles are swept
		return
	}
	b := &g.W.Me
	for i := range 3 {
		h := hash(g.T*3 + i)
		p.drops = append(p.drops, drop{b.X - world.DX[b.Dir]*5 + h*8 - 4, b.Y - 1 - h*2, -world.DX[b.Dir]*(.3+h*.5) + h*.4 - .2, -.5 - h*.5, gfx.RGB(c[i%2]), 9 + int(h*6)})
	}
}

// mien is what shows on the face of a villager now: something that has just happened, else the hour, the weather, his health.
func (g *Game) mien(a *world.Actor) string {
	if a.NetT > 0 {
		return a.Net
	}
	s, p, t := g.S, a.P, g.T+a.P.Index*97
	m := g.W.Maps[a.Map]
	at := func(n, long int) bool { return t%n < long } // now and then
	late := map[string]int{"tre": 20*60 + 30, "gia": 21 * 60, "lon": 22 * 60}[ageOf(p)]
	feast := s.Feasting() != nil && s.Feasting().Map == a.Map
	switch {
	case s.Count["cum"] > s.Day && p.Kind == "" && p.Index%3 > 0:
		return "xanh"
	case s.Wife != nil && s.Wife.ID == p.ID && s.Wife.Mood < 12:
		return "gian"
	case s.Wife != nil && s.Wife.ID == p.ID && s.Wife.Mood < 30:
		return "buon"
	case s.Birthday(p) && at(500, 260), feast && at(420, 170):
		return "vui"
	case (s.Clock() >= late || s.Clock() < 5*60) && !feast && p.Kind != "than":
		if at(760, 58) {
			return "ngap"
		}
		return "met"
	case m.Outdoor && s.Snow() && at(600, 330), m.Outdoor && s.Season() == 3 && at(900, 200):
		return "ret"
	case !a.Go && s.Rel(p.ID).Hearts() >= 5 && math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y) < 46: // an old friend comes by
		return "vui"
	case blink(g.T, p.Index+1):
		return "nham"
	}
	return ""
}

// sway is how far somebody is off his feet: whoever has had a glass too many, or shivers.
func (g *Game) sway(a *world.Actor) int {
	switch {
	case a.P.ID == "chu_tinh" && g.S.Clock() >= 19*60:
		return int(1.7 * math.Sin(float64(g.T)/19))
	case a.NetT == 0 && !a.Go && g.mien(a) == "ret":
		return g.T / 3 % 2
	}
	return 0
}

// feels puts a feeling on somebody's face.
func feels(a *world.Actor, net string, n int) { a.Net, a.NetT = net, n }

// signNet is the face that goes with a sign over somebody's head.
var signNet = map[string]string{"tim": "vui", "nhac": "vui", "y": "vui", "buon": "buon", "le": "buon", "gian": "gian", "than": "ngac", "so": "ngac", "hoi": "ngac", "mo_hoi": "met", "ngu": "nham"}

// moodNet translates the look of a portrait into that of the little figure on the map.
var moodNet = map[string]string{"cuoi": "vui", "vui": "vui", "buon": "buon", "gian": "gian", "ngac": "ngac", "ngai": "ngai"}
