package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"strconv"
	"strings"
)

// What makes a film of a scene: painted stills with the story told under them, a camera that travels, comes close and steps
// back, a circle that closes. In data/bat_ngo and data/canh:
//
//	anh name [x,y x,y] [frames]   a still fills the screen (art/canh_phim.py); the camera moves over it from the first point to
//	                              the second, 0,0 = upper left, 1,1 = lower right. While it is there, ke is told under it.
//	anh het                       back to the stage. One picture gives way to the next through the dark.
//	may place [frames]            the camera travels there, and the scene waits until it has arrived; over a still: may x,y
//	gan | vua | xa                it comes close, to where it usually is, steps back
//	theo id | theo het            it goes with somebody
//	khep [id] | mo                the picture closes to a circle around somebody (else around the player), and opens again
//	loe [frames]                  everything is white for a moment
//	ten [words]                   the name of what has happened, over the picture; without words that of the event

// eye is the camera of a scene: where it looks, screen pixels for one of the village, and by how many of those the picture is
// moved up, out from under the speech board.
type eye struct{ x, y, z, up float64 }

// set makes the canvas for it.
func (e *eye) set(g *Game, m *world.Map) (cx, cy int) {
	x, y := aim(m, e.x, e.y, e.up/e.z, 640*float64(g.Scale)/e.z, 360*float64(g.Scale)/e.z)
	return g.focus(x, y, e.z)
}

// focus puts the corner of the screen on a point between pixels, each of them z large.
func (g *Game) focus(x, y, z float64) (cx, cy int) {
	g.canvas(int(z+1e-6), 1)
	cx, cy = int(math.Floor(x)), int(math.Floor(y))
	g.Lens = sight{z / float64(g.ViewZ), x - float64(cx), y - float64(cy)}
	g.cam = [2]float64{float64(cx), float64(cy)}
	return
}

const (
	raise = 47 // the middle of a scene is so much higher on the screen than that of a picture without a speech board
	strip = 18 // the bars above and below a scene
	foot  = 66 // the lower one when the story is told in it
)

// still is a painted picture.
type still struct {
	pics     []*gfx.Image
	every    int        // frames for each of them: waves, flames
	bolt     bool       // the last one is lightning: now and then
	from, to [2]float64 // the way of the camera
	t, n     int
}

// painted loads a still; what it is made of stands in assets/phim/phim.json: pictures, frames for each, 1 = with lightning.
func (g *Game) painted(name string) *still {
	n, ok := g.A.Films[name]
	if !ok {
		return nil
	}
	s := &still{every: max(1, n[1]), bolt: n[2] == 1, from: [2]float64{0, .5}, to: [2]float64{1, .5}, n: 300}
	for i := range n[0] {
		if p, err := g.A.png("phim/" + name + "." + strconv.Itoa(i)); err == nil {
			s.pics = append(s.pics, p)
		}
	}
	return s
}

func ease(k float64) float64 { k = max(0, min(1, k)); return k * k * (3 - 2*k) }

func (s *still) at() [2]float64 {
	k := ease(float64(s.t) / float64(max(1, s.n)))
	return [2]float64{s.from[0] + (s.to[0]-s.from[0])*k, s.from[1] + (s.to[1]-s.from[1])*k}
}

// flash tells for how long lightning has been standing in it, -1 = there is none.
func (s *still) flash() int {
	if q := s.t % 210; s.bolt && q > 60 && q < 72 {
		return q - 61
	}
	return -1
}

func (s *still) draw(g *Game, z float64, shake int) {
	pic := s.pics[s.t/s.every%max(1, len(s.pics))]
	if s.bolt {
		pic = s.pics[s.t/s.every%(len(s.pics)-1)]
		if s.flash() >= 0 {
			pic = s.pics[len(s.pics)-1]
		}
	}
	k := float64(g.Scale) / z
	p := s.at()
	x, y := p[0]*(float64(pic.W)-640*k), p[1]*(float64(pic.H)-(360-strip-foot)*k)-strip*k
	if shake > 0 {
		x, y = x+float64(g.T%4/2*2-1), y+float64((g.T/2)%3-1)
	}
	cx, cy := g.focus(x, y, z)
	g.View.Clear(bars)
	g.View.Copy(pic, cx, cy)
}

var bars = gfx.RGB(0x1c1424)

// two reads "x,y".
func two(s string) (p [2]float64, ok bool) {
	a, b, ok := strings.Cut(s, ",")
	if !ok {
		return p, false
	}
	x, e := strconv.ParseFloat(a, 64)
	y, f := strconv.ParseFloat(b, 64)
	return [2]float64{x, y}, e == nil && f == nil
}

// trip is a journey of the camera.
type trip struct {
	from, to [2]float64
	t, n     int
}

// screen runs the commands of a film; false = it is not one of them.
func (c *cut) screen(g *Game, cmd, rest string, a []string) bool {
	switch cmd {
	case "anh":
		s := g.painted(a[0])
		if s != nil {
			g.S.Count["anh:"+a[0]] = 1
		}
		for i, w := range a[1:] {
			if p, ok := two(w); ok && s != nil {
				if i == 0 {
					s.from = p
				}
				s.to = p
			} else if n, err := strconv.Atoi(w); err == nil && s != nil {
				s.n = n
			}
		}
		swap := func() {
			c.still, c.trip, c.bitsT, c.title, c.zoom = s, nil, 0, "", 0
		}
		if c.fast || c.dark >= 1 {
			swap()
			return true
		}
		lit := c.darkT
		c.darkT, c.turn = 1, func() { swap(); c.darkT = lit }
	case "may":
		n := 90
		if c.still != nil {
			p, _ := two(a[0])
			if len(a) > 1 {
				n, _ = strconv.Atoi(a[1])
			}
			s := c.still
			s.from, s.to, s.n, s.t = s.at(), p, n, 0
			c.wait = n
			return true
		}
		q, k := g.place(c.mapID, a)
		if len(a) > k {
			n, _ = strconv.Atoi(a[k])
		}
		c.with, c.want = "", [2]float64{q.X, q.Y}
		if !c.fast {
			c.trip = &trip{from: c.cam, to: c.want, n: n}
		}
	case "gan", "vua", "xa":
		c.close = map[string]int{"gan": 1, "xa": -1}[cmd]
	case "theo":
		c.with = map[bool]string{false: a[0]}[a[0] == "het"]
	case "khep":
		c.ringAt = strings.Join(a, "")
		if !c.fast {
			c.ringT, c.wait = 1, 50
		}
	case "mo":
		c.ringT = 0
		if !c.fast {
			c.wait = 26
		}
	case "loe":
		if n, _ := strconv.Atoi(rest); !c.fast {
			g.flash = max(24, n)
		}
	case "ten":
		if c.title, c.titleT = rest, 0; rest == "" {
			c.title = c.name
		}
		c.wait = 40
	default:
		return false
	}
	return true
}

// reach is where the zoom is going, in screen pixels; it depends on the map or the still that is shown.
func (c *cut) reach(g *Game) float64 {
	s := float64(g.Scale)
	if c.still != nil {
		return s * [3]float64{640. / 340, 2, 3}[c.close+1]
	}
	m := g.W.Maps[c.mapID]
	z := float64(g.size(m, !c.home))
	switch {
	case c.home:
	case c.close > 0:
		z = min(3*s, math.Round(z*1.6))
	case c.close < 0:
		z = max(s, math.Round(z*.72))
	}
	return z
}

// film moves the camera and all that belongs to it by one frame; hold = the script waits for it.
func (c *cut) film(g *Game) (hold bool) {
	if s := c.still; s != nil {
		if s.t++; s.flash() == 0 && !c.fast {
			g.flash = 14
			g.Snd.Play("sam")
		}
	}
	to := c.reach(g) / float64(g.Scale)
	if d := to - c.zoom; c.zoom == 0 || c.dark >= 1 || math.Abs(d) < .006 {
		c.zoom = to
	} else {
		c.zoom += math.Copysign(min(math.Abs(d), max(.005, min(.045, math.Abs(d)*.06))), d)
	}
	near := func(v *float64, to, by float64) { *v += max(-by, min(by, to-*v)) }
	near(&c.up, map[bool]float64{false: 1}[c.home], .04)
	near(&c.bar, map[bool]float64{false: strip}[c.home], 1)
	near(&c.foot, map[bool]float64{true: foot - strip}[c.still != nil], 4)
	near(&c.ring, c.ringT, map[bool]float64{true: 1. / 46, false: 1. / 24}[c.ringT > 0])
	if c.title != "" {
		if c.titleT++; c.titleT > 190 {
			c.title = ""
		}
	}
	if b := c.body(c.with); b != nil {
		c.want = [2]float64{b.X, b.Y}
	}
	if t := c.trip; t != nil {
		t.t++
		k := ease(float64(t.t) / float64(t.n))
		for i := range c.cam {
			c.cam[i] = t.from[i] + (t.to[i]-t.from[i])*k
		}
		if t.t >= t.n {
			c.trip = nil
		}
		return c.trip != nil
	}
	for i := range c.cam {
		c.cam[i] += (c.want[i] - c.cam[i]) * .07
	}
	return false
}

// leave ends a scene as a film ends: the circle closes, or, where the player has stood all the time, the camera goes back to
// him. It is true when that is done.
func (c *cut) leave(g *Game) bool {
	switch {
	case c.dark >= 1 || c.ring >= 1:
		return true
	case c.still != nil || c.away && (c.me == nil || c.name == ""):
		c.darkT = 1
	case c.away:
		c.ringAt, c.ringT = "ta", 1
	default:
		c.home, c.with = true, ""
		if c.me != nil {
			c.want = [2]float64{c.me.X, c.me.Y}
		}
		return c.bar == 0 && c.up == 0 && c.zoom*float64(g.Scale) == c.reach(g) && math.Hypot(c.cam[0]-c.want[0], c.cam[1]-c.want[1]) < 2
	}
	return false
}

// view draws the stage, or the still.
func (c *cut) view(g *Game) {
	z := c.zoom * float64(g.Scale)
	if r := math.Round(z); math.Abs(z-r) < 1e-6 {
		z = r
	}
	if c.still != nil {
		c.still.draw(g, z, c.shake)
		return
	}
	q := cast{Map: c.mapID, X: c.cam[0], Y: c.cam[1], Folk: c.folk, Me: c.me, Clock: c.clock, Shake: c.shake, Look: c.look, Props: c.props, Bare: c.bare, Gone: c.gone, Unlit: c.unlit, Net: g.bearing(0).net, Stage: true, Zoom: int(z)}
	if c.clock < 0 {
		q.Clock = g.S.Clock()
	}
	q.Eye = &eye{c.cam[0], c.cam[1], z, raise * float64(g.Scale) * c.up}
	g.village(q)
}

// middle is where on the canvas the camera looks: for whatever falls or rises there.
func (c *cut) middle(g *Game) (x, y int) {
	if c.still != nil {
		return g.View.W / 2, g.View.H * 5 / 12
	}
	return int(c.cam[0] - g.cam[0]), int(c.cam[1] - g.cam[1])
}

// frame draws what lies over the picture: the circle, the bars, the title.
func (c *cut) frame(g *Game) {
	if c.ring > 0 {
		x, y := 320, 150
		if b := c.body(cmpOr(c.ringAt, "ta")); b != nil && c.still == nil {
			x, y = g.board(b.X, b.Y-20)
		}
		r := 0.
		switch k := c.ring; { // it stops for a moment before it is shut
		case k < .5:
			r = 44 + 420*(1-ease(k*2))
		case k < .84:
			r = 44
		case k < 1:
			r = 44 * (1 - k) / .16
		}
		for j := range 360 {
			d := float64(j - y)
			w := 0
			if q := r*r - d*d; q > 0 {
				w = int(math.Sqrt(q))
			}
			g.UI.Fill(0, j, x-w, 1, bars)
			g.UI.Fill(x+w, j, 640-x-w, 1, bars)
		}
	}
	h := int(c.bar)
	low := h + int(c.foot)
	g.UI.Fill(0, 0, 640, h, bars)
	g.UI.Fill(0, 360-low, 640, low, bars)
	if c.title != "" {
		g.titled(c.title, c.titleT)
	}
}

// titled writes the name of a film over its picture.
func (g *Game) titled(s string, t int) {
	a := min(1, float64(t)/16, float64(190-t)/20)
	y := 60 + int(8*(1-ease(a)))
	w := g.A.F.Width(s) * 2
	x0, x1 := 320-w/2-30, 320+w/2+30
	for i := x0 - 60; i < x1+60; i++ { // a soft dark ground
		k := min(1, float64(i-x0+60)/60, float64(x1+60-i)/60)
		g.UI.Shade(i, y-16, 1, 56, night, uint32(150*k*a))
	}
	if a < .5 {
		return
	}
	g.UI.Text(g.A.F, s, 320, y, gfx.Style{Col: gfx.RGB(0xfff0c8), Shadow: gfx.RGB(0x4a2420), Big: true, Al: gfx.Center})
	n := int(float64(w/2+16) * ease(a))
	g.UI.Fill(320-n, y+24, n-8, 1, gold)
	g.UI.Fill(328, y+24, n-8, 1, gold)
	for i := range 4 {
		g.UI.Fill(320-i, y+21+i, i*2+1, 1, gold)
		g.UI.Fill(320-i, y+27-i, i*2+1, 1, gold)
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// hail is how something catches him in the middle of his day: he starts, the bars close in, and it gets dark.
func (g *Game) hail(done func()) {
	g.Feel("ngac", 60)
	me := g.W.Me
	c := &cut{cmds: []string{"tieng bong", "cho 26", "khep"}, mapID: me.Map, clock: -1, done: done, me: &me, folk: g.W.Here(me.Map), called: true}
	c.cam = [2]float64{me.X, me.Y}
	c.want = c.cam
	c.zoom = float64(g.size(g.W.Maps[me.Map], false)) / float64(g.Scale)
	g.Push(c)
}

// The stills of an event that he has seen are kept in the album: this shows them again, large.
func (g *Game) stills(id string) (l []string) {
	for _, n := range g.DB.Stills[id] {
		if g.S.Count["anh:"+n] > 0 {
			l = append(l, n)
		}
	}
	return l
}

// slides goes through them, one after the other.
func (g *Game) slides(id string) {
	var cmds []string
	for i, n := range g.stills(id) {
		if i == 0 {
			cmds = append(cmds, "toi")
		}
		cmds = append(cmds, "anh "+n+" 0,0.3 1,0.7 220")
		if i == 0 {
			cmds = append(cmds, "sang")
		}
		cmds = append(cmds, "cho 200")
	}
	g.Push(&cut{cmds: cmds, mapID: g.W.Me.Map, clock: -1, away: true, up: 1, dark: 1, darkT: 1, show: true})
}
