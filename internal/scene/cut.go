package scene

import (
	"cmp"
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// cut plays a little scene written in data/canh/*.txt, one command a line. A place is two numbers in tiles or the name of
// a spot of the map, which can be shifted: quay2+-1.6,0.4. "nha" is the player's house. A scene without canh plays where
// the player stands, among the people who are there.
//
//	canh map place        the camera looks there              gio 1000       time of day for the light
//	canh hoi hoi_giua     where today's feast is; every place there is hoi_giua+x,y
//	ta place dir | ta an  the player stands there | hidden    dat id place dir a villager appears; an id | het removes
//	di id place [nhanh]   walks there (ta = the player)       di& id place   the same without waiting; trong = and out
//	quay id dir           bong id sign   nhay id (a hop)      cho 30         frames to wait
//	noi id mood words     ke words                            chon A | B | C then =1 ... =2 ... == ends the blocks
//	toi / sang            fade out / in                       nhac tune      tieng sound   rung 20 (shake)
//	roi hoa|sao|nuoc|dom|suong_mu   petals, stars, drops, fireflies, mist     ao id cuoi     wedding clothes
//	tim id 50             warmer by half a heart              co flag 1      dem flag 1 (adds)
//	cho_do item 3         tien 500       hoc dish             neu flag nhan  jump to label when set; nhan name; toi_nhan name
//	quen id id ...        they have met now                   duyen girl 50  she and the other man come closer
//	hang 6 [4 id id ...]  the village stands in rows          chen scene     another scene goes in here
//	tam_mat               eight people say how the farm has done (hop_lang.txt); cham side shows the mark of one of them
//	vui_ca_lang           everybody jumps for joy
//	thu_ve 11 scene       a letter comes in so many days, and that scene with it          hom flag = this very day
//	o_lai id 30           somebody who came by boat lives here for so many days
//	don_san               the square without today's stands and decorations
//	cat name ... | bay name ...   takes these things away, of the map or of the feast | puts them back
//	tat | thap            its lamps go out | are lit again
//	quanh                 whoever is there today stays there, except where the scene needs the room
//	phao 300              fireworks for so many frames
//	hoa_giai 60           the wife forgives                   dat_ten        the baby gets its name    bong_con sign
//
// and for what happens out of the blue (data/bat_ngo, omen.go):
//
//	vat name place [phang] [mo]   puts a picture there, flat on the ground, half transparent; "a/..." an animal; $lac the lost one
//	vat_het                       takes them all away                roi mua_da|suong|chim|buom|khoi|sao_bang|cau_vong|het
//	lam deed ...          something happens to the farm (sim.Do)     so key words    a line for the diary, key = event.how
//	suc -30               strength      phut 60  time passes         sau 3 id        that event comes in three days
//	neu_hop words > lab   jump when all the words hold (sim.Fits)
//	an answer may cost something: chon A | B ?go:30 | C ?tien:500 ?suc:40 | D ?can:nuoi:ga=what is said when it does not hold
//
// $em and $re stand for the couple of the scene, {co} {re} {con} {trai_gai} for their names, and {vao_nha} and the like for
// what this wife says at such a moment (loi_thoai/vo.txt).
type cut struct {
	cmds  []string
	vars  map[string]string
	pc    int
	wait  int
	cam   [2]float64
	want  [2]float64
	mapID string
	me    *world.Body
	look  int // what the player wears
	folk  []*world.Actor
	walks []*stroll
	clock int
	shake int
	pick  int
	done  func()
	dark  float64
	darkT float64
	block bool // a talk is open
	fast  bool // the player skips it: everything still happens, but at once
	bits  string
	bitsT int
	rocks int // frames of fireworks left
	props []prop
	lost  *sim.Beast // the animal that has run away, for as long as the scene talks about it
	last  string     // the last line said, for whoever skips up to a question
	told  []string   // the sides of the farm that the meeting has spoken about
	toldT int        // frames since the last of them
	bare  bool       // the square is empty
	gone  []string   // decorations of the feast that have been put away
	unlit bool       // its lamps are out
	side  int        // the motion he has spoken for (council.go)
	hands *raised    // while they are counted

	// the film (film.go)
	name   string // of the event, "" for other scenes
	still  *still
	turn   func() // what is changed while it is dark
	trip   *trip
	with   string  // the camera goes with him
	close  int     // -1 far, 0, 1 near
	zoom   float64 // screen pixels for one of the village, for each of the board
	up     float64 // 0..1 of the way out from under the speech board
	bar    float64
	foot   float64
	ring   float64 // 0 open .. 1 shut
	ringT  float64
	ringAt string
	title  string
	titleT int
	away   bool // it has left the place where the player stood
	home   bool // it goes back to him
	called bool // only the start of one
	show   bool // the stills of the album: the button leads on
}

type stroll struct {
	b    *world.Body
	path []world.Pt
	sp   float64
	wait bool
	gone string // leaves the stage at the end of the way
}

// loadCut finds a scene by name and puts the couple of the day into it.
func (g *Game) loadCut(name string, vars map[string]string) []string {
	elder := sim.Elders[2]
	if y := g.S.Vintage(); y != nil && y.Bet > 0 {
		elder = sim.Elders[y.Bet-1]
	}
	r := strings.NewReplacer("$em", vars["em"], "$re", vars["re"], "$ket", vars["ket"], "$cu", elder)
	o := slices.Clone(g.DB.Cuts[name])
	for i := range o {
		o[i] = r.Replace(o[i])
	}
	return o
}

// Cut starts a scene; done runs when it is over.
func (g *Game) Cut(name string, done func()) { g.CutWith(name, nil, done) }

// CutWith starts a scene about a certain couple: em and re.
func (g *Game) CutWith(name string, vars map[string]string, done func()) {
	c := &cut{cmds: g.loadCut(name, vars), vars: vars, mapID: g.W.Me.Map, clock: -1, done: done, lost: g.S.Lost}
	c.cam = [2]float64{g.W.Me.X, g.W.Me.Y}
	c.want = c.cam
	if o := g.DB.Omen[name]; o != nil {
		c.name = o.Name
	}
	if c.away = slices.ContainsFunc(c.cmds, func(l string) bool { return strings.HasPrefix(l, "canh ") }); !c.away {
		me := g.W.Me
		c.me, c.folk = &me, g.W.Here(c.mapID)
		c.zoom = float64(g.size(g.W.Maps[c.mapID], false)) / float64(g.Scale)
	} else {
		c.up = 1
	}
	for _, l := range c.cmds { // does it begin in the dark?
		if l == "toi" {
			c.dark, c.darkT = 1, 1
		}
		if w, _, _ := strings.Cut(l, " "); !slices.Contains([]string{"lam", "co", "nhac"}, w) {
			break
		}
	}
	g.Push(c)
}

// skipping tells whether this frame's press means "enough of this scene".
func (g *Game) skipping() bool { return g.hit(BMenu) || g.hit(BBack) && !g.In.Pad }

func (c *cut) Covers() bool { return true }

func (c *cut) actor(id string) *world.Actor {
	for _, a := range c.folk {
		if a.P.ID == id {
			return a
		}
	}
	return nil
}

func (c *cut) body(id string) *world.Body {
	if id == "ta" {
		return c.me
	}
	if a := c.actor(id); a != nil {
		return &a.Body
	}
	return nil
}

// person is who speaks: whoever stands on the stage speaks in the clothes he wears there.
func (c *cut) person(g *Game, id string) *data.Person {
	if a := c.actor(id); a != nil {
		return a.P
	}
	return g.DB.People[id]
}

func tile(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v * 16 }

var dirs = map[string]world.Dir{"xuong": world.Down, "len": world.Up, "trai": world.Left, "phai": world.Right}

// place reads where something is; n is how many words that took, 0 when there is no such spot.
func (g *Game) place(m string, a []string) (s world.Spot, n int) {
	if len(a) == 0 || g.W.Maps[m] == nil {
		return s, 0
	}
	if _, err := strconv.ParseFloat(a[0], 64); err == nil {
		if len(a) < 2 {
			return s, 0
		}
		return world.Spot{X: tile(a[0]), Y: tile(a[1])}, 2
	}
	name, by, _ := strings.Cut(a[0], "+")
	s, ok := g.W.Maps[m].Places[name]
	if !ok {
		return s, 0
	}
	if x, y, two := strings.Cut(by, ","); two {
		s.X, s.Y = s.X+tile(x), s.Y+tile(y)
	}
	return s, 1
}

// where turns the name of a map in a scene into a real one.
func (g *Game) where(m string) string {
	switch f := g.S.Feast(); {
	case m == data.Hearth:
		return g.S.House()
	case m == "hoi" && f != nil:
		return f.Map
	}
	return m
}

func (c *cut) end(g *Game) {
	if c.away || c.dark > 0 || c.ring > 0 { // what comes next comes out of the dark
		g.fade, g.fadeTo = 1, 0
	}
	g.Pop()
	if c.done != nil {
		c.done()
	}
}

func (c *cut) Update(g *Game) {
	c.block = false
	if c.fast || g.skipping() {
		c.fast = true
		for c.pc < len(c.cmds) && !c.block {
			c.pc++
			c.run(g, c.cmds[c.pc-1])
		}
		if !c.block {
			c.end(g)
		}
		c.dark, c.ring = c.darkT, c.ringT // it stops at a question, which one wants to see
		return
	}
	hold := c.animate(g)
	if c.dark < c.darkT {
		c.dark = min(c.darkT, c.dark+.05)
		return
	}
	if c.turn != nil {
		c.turn()
		c.turn = nil
	}
	if c.dark > c.darkT {
		c.dark = max(c.darkT, c.dark-.05)
		return
	}
	if c.wait > 0 {
		if c.wait--; c.show && (g.hit(BOk|BRight) || g.In.Click) {
			c.wait = 0
		}
		return
	}
	for !hold && c.wait == 0 && c.pc < len(c.cmds) && !c.block && c.dark == c.darkT {
		l := c.cmds[c.pc]
		c.pc++
		c.run(g, l)
		for _, w := range c.walks {
			hold = hold || w.wait
		}
	}
	if c.pc >= len(c.cmds) && !hold && c.wait == 0 && !c.block && c.dark == c.darkT && g.Top() == Scene(c) && c.leave(g) {
		c.end(g)
	}
}

// animate moves everybody one frame; it goes on under an open talk. hold = somebody is walking whom the script waits for.
func (c *cut) animate(g *Game) (hold bool) {
	hold = c.film(g)
	for _, a := range c.folk {
		if a.BubT > 0 {
			a.BubT--
		}
		if a.NetT > 0 {
			a.NetT--
		}
		if a.Hop > 0 {
			a.Hop--
		}
		a.Go = false
	}
	if c.me != nil {
		c.me.Go = false
	}
	if c.shake > 0 {
		c.shake--
	}
	c.toldT++
	if c.hands != nil {
		c.hands.step(g, c)
	}
	if c.bitsT > 0 {
		c.bitsT--
	}
	if c.rocks > 0 {
		c.rocks--
	}
	for i := 0; i < len(c.walks); i++ {
		w := c.walks[i]
		if len(w.path) == 0 {
			c.walks = append(c.walks[:i], c.walks[i+1:]...)
			i--
			if w.gone != "" {
				c.folk = slices.DeleteFunc(c.folk, func(a *world.Actor) bool { return a.P.ID == w.gone })
			}
			continue
		}
		hold = hold || w.wait
		p := w.path[0]
		dx, dy := p.X-w.b.X, p.Y-w.b.Y
		w.b.Go = true
		w.b.Walk += w.sp
		if math.Abs(dx) > w.sp {
			w.b.X += math.Copysign(w.sp, dx)
			if math.Abs(dx) > 5 { // the last few pixels do not turn anybody round
				w.b.Dir = toward(dx, 0)
			}
		} else if math.Abs(dy) > w.sp {
			w.b.Y += math.Copysign(w.sp, dy)
			if math.Abs(dy) > 5 {
				w.b.Dir = toward(0, dy)
			}
		} else {
			w.b.X, w.b.Y = p.X, p.Y
			w.path = w.path[1:]
		}
	}
	return hold
}

// fill puts the names of the scene into a sentence, and what this wife says at such a moment.
func (c *cut) fill(g *Game, s string) string {
	em, re := g.DB.People[c.vars["em"]], g.DB.People[c.vars["re"]]
	gaps := strings.Contains(s, "{")
	if em != nil && gaps {
		for _, l := range g.DB.Texts["*vo_"+em.ID] {
			s = strings.ReplaceAll(s, "{"+l.Tags[0]+"}", l.Text)
		}
		for _, l := range g.DB.Texts["*hen_"+em.ID] {
			s = strings.ReplaceAll(s, "{"+l.Tags[0]+"}", l.Text)
		}
		s = strings.ReplaceAll(s, "{co}", em.Name)
	}
	if re != nil {
		s = strings.ReplaceAll(s, "{re}", re.Name)
	}
	s = c.fillOmen(g, s)
	if k := g.kid(c.vars["con"]); k != nil {
		s = strings.NewReplacer("{con}", k.Name, "{trai_gai}", map[bool]string{true: "Con gái", false: "Con trai"}[k.Girl]).Replace(s)
	}
	for k, v := range c.vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	if gaps { // a sentence may begin with the name of a vegetable
		r := []rune(s)
		r[0] = unicode.ToUpper(r[0])
		s = string(r)
	}
	return s
}

// kid finds a child by its number in a scene; without one it is the youngest.
func (g *Game) kid(n string) *sim.Kid {
	i, err := strconv.Atoi(n)
	if err != nil {
		i = len(g.S.Kids) - 1
	}
	if i < 0 || i >= len(g.S.Kids) {
		return nil
	}
	return g.S.Kids[i]
}

// follow glides the camera as far as it takes to see somebody beside the portrait and above the board; whoever is out of
// the picture is fetched only if must.
func (c *cut) follow(g *Game, b *world.Body, must bool) {
	m := g.W.Maps[c.mapID]
	if b == nil || m == nil || c.still != nil {
		return
	}
	k := c.reach(g) / float64(g.Scale)
	w, h := 640/k, 360/k
	cx, cy := aim(m, c.want[0], c.want[1], raise/k, w, h)
	x, y := (b.X-cx)*k, (b.Y-cy)*k
	dx, dy := x-max(172, min(600, x)), y-max(24+34*k, min(244, y))
	if dx == 0 && dy == 0 || !must && (x < 0 || x > 640 || y < 0 || y > 340) {
		return
	}
	c.want = [2]float64{cx + w/2 + dx/k, cy + h/2 + 12 - raise/k + dy/k}
}

func (c *cut) run(g *Game, l string) {
	cmd, rest, _ := strings.Cut(l, " ")
	a := strings.Fields(rest)
	num := func(i int) int {
		if i < len(a) {
			n, _ := strconv.Atoi(a[i])
			return n
		}
		return 0
	}
	switch cmd {
	case "canh":
		c.mapID, c.folk, c.walks, c.props, c.bitsT, c.told, c.bare, c.gone, c.unlit = g.where(a[0]), nil, nil, nil, 0, nil, false, nil, false
		if s, n := g.place(c.mapID, a[1:]); n > 0 {
			c.cam = [2]float64{s.X, s.Y}
			c.want = c.cam
		}
		c.still, c.trip, c.with, c.title, c.close, c.zoom, c.up = nil, nil, "", "", 0, 0, 1
	case "don_san":
		c.bare = true
	case "cat":
		c.gone = append(c.gone, a...)
	case "bay":
		c.gone = slices.DeleteFunc(c.gone, func(n string) bool { return slices.Contains(a, n) })
	case "tat", "thap":
		c.unlit = cmd == "tat"
	case "nhin": // glide the camera
		if s, n := g.place(c.mapID, a); n > 0 {
			c.want = [2]float64{s.X, s.Y}
		}
	case "gio":
		n := num(0)
		c.clock = n/100*60 + n%100
	case "ta":
		if a[0] == "an" {
			c.me = nil
			return
		}
		s, n := g.place(c.mapID, a)
		c.me = &world.Body{Map: c.mapID, X: s.X, Y: s.Y, Dir: s.Dir}
		if len(a) > n {
			c.me.Dir = dirs[a[n]]
		}
	case "dat":
		p := g.DB.People[a[0]]
		if p == nil {
			return
		}
		s, n := g.place(c.mapID, a[1:])
		if mid, ok := g.W.Maps[c.mapID].Places["hoi_giua"]; ok && strings.HasPrefix(a[1], "hoi_giua") { // some feasts are held on a narrow pier
			for d := s.X - mid.X; math.Abs(d) > 24 && math.Abs(d) < 56 && !g.W.Maps[c.mapID].Free(s.X, s.Y); d = s.X - mid.X {
				s.X -= math.Copysign(2, d)
			}
		}
		q := &world.Actor{P: p, Body: world.Body{Map: c.mapID, X: s.X, Y: s.Y, Dir: s.Dir}}
		if len(a) > n+1 {
			q.Dir = dirs[a[n+1]]
		}
		c.folk = slices.DeleteFunc(c.folk, func(b *world.Actor) bool { return b.P == p })
		c.folk = append(c.folk, q)
	case "an":
		c.folk = slices.DeleteFunc(c.folk, func(b *world.Actor) bool { return a[0] == "het" || b.P.ID == a[0] })
	case "ao":
		if a[0] == "ta" {
			c.look = Groom
		} else if q := c.actor(a[0]); q != nil {
			p := *q.P
			p.Pic = p.ID + "." + a[1]
			q.P = &p
		}
	case "hang":
		if num(1) > 0 {
			c.crowd(g, num(0), num(1), a[2:]...)
		} else {
			c.crowd(g, num(0), 3, "nhep", "ri", "man", "ba_bup", "ba_hoa")
		}
	case "tam_mat":
		c.cmds = slices.Insert(c.cmds, c.pc, g.opinions()...)
	case "cham":
		c.told, c.toldT = append(c.told, a[0]), 0
		g.Snd.Play("vanh")
	case "vui_ca_lang":
		for i, q := range c.folk {
			q.Hop = 30 + i*7%50
		}
	case "quanh":
		on := slices.Clone(c.folk)
		for _, a := range g.W.Here(c.mapID) {
			free := c.me == nil || math.Hypot(a.X-c.me.X, a.Y-c.me.Y) > 24
			for _, b := range on {
				free = free && b.P.ID != a.P.ID && math.Hypot(a.X-b.X, a.Y-b.Y) > 24
			}
			if free {
				q := *a
				q.BubT, q.Hop, q.Go = 0, 0, false
				c.folk = append(c.folk, &q)
			}
		}
	case "di", "di&":
		if b := c.body(a[0]); b != nil {
			s, n := g.place(c.mapID, a[1:])
			to := world.Pt{X: s.X, Y: s.Y}
			path := g.W.Maps[c.mapID].Path(world.Pt{X: b.X, Y: b.Y}, to)
			if path == nil {
				path = []world.Pt{to}
			}
			w := &stroll{b: b, path: path, sp: 1.1, wait: cmd == "di"}
			if len(a) > n+1 {
				w.sp = 2.2
			}
			if a[1] == "trong" || strings.HasPrefix(a[1], "tu_") {
				w.gone = a[0]
			}
			c.walks = append(c.walks, w)
		}
	case "quay":
		if b := c.body(a[0]); b != nil {
			b.Dir = dirs[a[1]]
		}
	case "bong":
		if q := c.actor(a[0]); q != nil {
			q.Bubble, q.BubT = a[1], 90
			if n := signNet[a[1]]; n != "" {
				feels(q, n, 150)
			}
		}
		g.Snd.Play("bong")
	case "bong_con":
		for _, q := range c.folk {
			if q.P.Kind == "con" {
				q.Bubble, q.BubT = a[0], 90
			}
		}
		g.Snd.Play("bong")
	case "nhay":
		if q := c.actor(a[0]); q != nil {
			q.Hop = 36
		}
	case "roi":
		c.bits, c.bitsT = a[0], 260
		if a[0] == "het" {
			c.bitsT = 0
		}
	case "phao":
		c.rocks = num(0)
	case "cho":
		c.wait = num(0)
	case "noi":
		w := strings.SplitN(rest, " ", 3)
		if c.fast {
			g.lastWho, c.last = c.person(g, w[0]), w[2]
			return
		}
		c.block, c.last = true, ""
		if q := c.actor(w[0]); q != nil {
			c.follow(g, c.me, false)
			c.follow(g, &q.Body, true)
			if moodNet[w[1]] != "" {
				feels(q, moodNet[w[1]], 240)
			}
		}
		g.Say(c.person(g, w[0]), w[1], c.fill(g, w[2]), nil)
	case "ke":
		if c.fast {
			g.lastWho, c.last = nil, rest
			return
		}
		c.block, c.last = true, ""
		g.Tell(c.fill(g, rest), nil)
	case "chen":
		c.cmds = slices.Insert(c.cmds, c.pc, g.loadCut(a[0], c.vars)...)
	case "quen":
		for _, id := range a {
			if r := g.S.Rel(id); !r.Met {
				r.Met = true
				g.S.Count["met"]++
			}
		}
	case "chon":
		c.ask(g, rest)
	case "==":
	case "toi":
		c.darkT = 1
	case "sang":
		c.darkT = 0
	case "nhac":
		g.Snd.Music(rest)
	case "tieng":
		if !c.fast {
			g.Snd.Play(rest)
		}
	case "rung":
		c.shake = num(0)
	case "tim":
		g.S.Warm(a[0], num(1))
	case "duyen":
		g.S.Duyen[a[0]] = max(0, g.S.Duyen[a[0]]+num(1))
	case "hoa_giai":
		g.S.Reconcile(num(0))
	case "co":
		g.S.Count[a[0]] = num(1)
	case "dem":
		g.S.Count[a[0]] += num(1)
	case "hom":
		g.S.Count[a[0]] = g.S.Day + 1
	case "thu_ve":
		g.S.Expect("", a[1], num(0))
	case "o_lai":
		g.S.Count["o_lai:"+a[0]] = g.S.Day + num(1)
	case "hoc":
		if it := g.DB.Items[a[0]]; !g.S.Knows(a[0]) {
			g.S.Learn(a[0])
			g.Snd.Play("quen")
			g.Note("Học được món "+data.Lower(it.Name)+"!", g.A.Item(it))
		}
	case "dat_ten":
		c.block = true
		g.nameKid(g.kid(c.vars["con"]))
	case "cho_do":
		it := g.DB.Items[a[0]]
		n := max(1, num(1))
		if left := g.S.Add(a[0], n, 0); left > 0 { // a full bag never swallows a present
			g.S.Store(g.S.Chest, a[0], left, 0)
		}
		g.Snd.Play("qua")
		g.Note(fmt.Sprintf("+%d %s", n, it.Name), g.A.Item(it))
	case "tien":
		g.S.Money += num(0)
		g.Snd.Play("tien")
	case "neu":
		if g.S.Count[a[0]] > 0 {
			c.skip("nhan " + a[1])
		}
	case "toi_nhan":
		c.skip("nhan " + a[0])
	default:
		if c.screen(g, cmd, rest, a) || c.deed(g, cmd, rest, a) || c.council(g, cmd, num(0)) {
			return
		}
		if cmd[0] == '=' { // the end of the chosen block: jump over the others
			for c.pc < len(c.cmds) && c.cmds[c.pc-1] != "==" {
				c.pc++
			}
		}
	}
}

// skip moves on to just after a line.
func (c *cut) skip(l string) {
	for i := c.pc; i < len(c.cmds); i++ {
		if c.cmds[i] == l {
			c.pc = i + 1
			return
		}
	}
}

// crowd fills both sides of the hall with n people a row on each side: the first ones in front, then those who like the player best.
func (c *cut) crowd(g *Game, n, rows int, first ...string) {
	var l []*data.Person
	for _, id := range first {
		l = append(l, g.DB.People[id])
	}
	rest := slices.Clone(g.DB.Folk)
	slices.SortStableFunc(rest, func(a, b *data.Person) int { return cmp.Compare(g.S.Rel(b.ID).Pts, g.S.Rel(a.ID).Pts) })
	for _, p := range rest {
		if p.Kind == "" && !p.Guest && g.S.Lives(p) && !slices.Contains(l, p) {
			l = append(l, p)
		}
	}
	m := g.W.Maps[c.mapID]
	mid, _ := g.place(c.mapID, []string{"khach"})
	for row := range rows {
		for i := 0; i < n*2; i++ {
			side := float64(i%2*2 - 1)
			x, y := mid.X+side*(40+float64(i/2)*24+float64(row%2)*10), mid.Y+18+float64(row)*26
			for len(l) > 0 && c.actor(l[0].ID) != nil {
				l = l[1:]
			}
			if len(l) == 0 || !m.Free(x, y) {
				continue
			}
			c.folk = append(c.folk, &world.Actor{P: l[0], Body: world.Body{Map: c.mapID, X: x, Y: y, Dir: [2]world.Dir{world.Right, world.Left}[i%2]}})
			l = l[1:]
		}
	}
}

func (c *cut) Draw(g *Game) {
	if c.zoom == 0 {
		c.zoom = c.reach(g) / float64(g.Scale)
	}
	c.view(g)
	if c.bitsT > 0 {
		c.shower(g)
	}
	if c.rocks > 0 {
		g.fireworks()
	}
	if c.dark > 0 {
		g.View.Shade(0, 0, g.View.W, g.View.H, gfx.RGB(0x140c1c), uint32(c.dark*255))
	}
	c.frame(g)
	if c.home || c.called {
		return
	}
	if c.hands != nil {
		c.hands.count(g, c)
	}
	if len(c.told) > 0 {
		g.tally(c)
	}
	k := "Esc"
	if g.In.Pad {
		k = "Start"
	}
	g.P.skip = 634 - g.A.F.Width(k+": bỏ qua")
	g.UI.Text(g.A.F, k+": bỏ qua", 634, 6, gfx.Style{Col: gfx.RGB(0x8a7c98), Al: gfx.Right})
}

// shower lets petals or stars fall over the scene, water leap up in its middle, or fireflies wander about.
func (c *cut) shower(g *Game) {
	v, t := g.View, 260-c.bitsT
	fade := uint32(min(255, c.bitsT*5))
	mx, my := c.middle(g)
	switch c.bits {
	case "cau_vong":
		c.rainbow(g, fade)
		return
	case "suong_mu": // it stays as long as the scene does
		c.bitsT = max(c.bitsT, 60)
		g.fog(int(g.cam[0]), int(g.cam[1]), 130)
		return
	}
	for i := range 70 {
		a, b, k := hash(i+3), hash(i+71), hash(i+139)
		switch c.bits {
		case "hoa", "sao":
			y := int(a*float64(v.H)) - v.H + int(float64(t)*(1.1+b))
			x := int(b*float64(v.W) + 12*math.Sin(float64(t)/22+float64(i)))
			if y > v.H {
				continue
			}
			cs := [3]uint32{0xffd9e6, 0xf48eb0, 0xffffff}
			if c.bits == "sao" {
				cs = [3]uint32{0xfff4c0, 0xffe07a, 0xffffff}
			}
			v.Shade(x, y, 2+(t/9+i)%2, 2, gfx.RGB(cs[i%3]), fade)
		case "nuoc":
			q := float64(t) - a*24
			if q < 0 || q > 60 {
				continue
			}
			x, y := mx+int((b-.5)*q*2.2), my-10-int(q*(1.4+k)-q*q*.045)
			v.Shade(x, y, 2, 2, gfx.RGB([2]uint32{0xc8ecff, 0x7cc8f6}[i%2]), 230)
		case "mua_da", "suong", "chim", "buom", "khoi", "sao_bang":
			c.sky(g, i, t, a, b, k, fade)
		case "dom":
			x := int(a*float64(v.W) + 26*math.Sin(float64(t+i*30)/60))
			y := int(b*float64(v.H) + 18*math.Cos(float64(t+i*50)/50))
			if s := math.Sin(float64(t)/20 + float64(i)); s > 0 {
				v.Oval(x, y, 3, 3, gfx.RGB(0xd8f46c), uint32(s*90)*fade/255)
				v.Fill(x, y, 1, 1, gfx.RGB(0xfaffc0))
			}
		}
	}
}

// CheckCuts walks every scene and reports commands that cannot work: for the tests.
func (g *Game) CheckCuts() []string {
	var bad []string
	vars := map[string]string{"em": "man", "re": "phi", "ket": "them_nam"}
	for name := range g.DB.Cuts {
		m, fork := "", ""                    // the map, and the one on which the question is asked
		if strings.HasPrefix(name, "ket_") { // it follows the meeting
			m = "dinh_lang"
		}
		for i, l := range g.loadCut(name, vars) {
			cmd, rest, _ := strings.Cut(l, " ")
			a := strings.Fields(rest)
			e := ""
			person := func() {
				if a[0] != "ta" && g.DB.People[a[0]] == nil {
					e = "no person"
				}
			}
			spot := func(a []string) {
				if m == "hoi" { // where it is depends on the feast
					if !strings.HasPrefix(a[0], "hoi_giua") {
						e = "only hoi_giua is known there"
					}
				} else if m == "" {
					e = "a place before any canh"
				} else if _, n := g.place(m, a); n == 0 {
					e = "no such place in " + m
				} else if len(a) > n && a[n] != "nhanh" && !slices.Contains([]string{"xuong", "len", "trai", "phai"}, a[n]) {
					e = "no direction"
				}
			}
			if cmd == "chon" {
				fork = m
			}
			switch cmd {
			case "=1", "=2", "=3", "=4":
				m = fork
			case "canh":
				if m = a[0]; m == data.Hearth {
					m = "nha_minh3"
				}
				if g.W.Maps[m] == nil && m != "hoi" {
					e = "no map"
				} else {
					spot(a[1:])
				}
			case "nhin":
				spot(a)
			case "ta":
				if a[0] != "an" {
					spot(a)
				}
			case "dat", "di", "di&":
				if spot(a[1:]); e == "" {
					person()
				}
			case "tim", "nhay", "quay", "duyen", "o_lai":
				person()
			case "thu_ve":
				if len(a) < 2 || g.DB.Cuts[a[1]] == nil {
					e = "thu_ve days scene"
				}
			case "noi":
				if person(); a[0] == "ta" || len(a) < 3 {
					e = "nobody speaks"
				} else if _, ok := moods[a[1]]; !ok {
					e = "no mood"
				}
			case "ao":
				if _, ok := g.A.rows[a[0]+"."+a[1]]; a[0] != "ta" && !ok {
					e = "no such clothes"
				}
			case "an":
				if a[0] != "het" {
					person()
				}
			case "cho_do", "hoc":
				if g.DB.Items[a[0]] == nil || cmd == "hoc" && g.DB.Dish[a[0]] == nil {
					e = "no item"
				}
			case "bong":
				if person(); !g.A.Has("u/b_" + a[1]) {
					e = "no sign"
				}
			case "bong_con":
				if !g.A.Has("u/b_" + a[0]) {
					e = "no sign"
				}
			case "roi":
				if !slices.Contains([]string{"hoa", "sao", "nuoc", "dom", "mua_da", "suong", "suong_mu", "chim", "buom", "khoi", "sao_bang", "cau_vong", "het"}, a[0]) {
					e = "nothing like that falls"
				}
			case "chen":
				if g.DB.Cuts[a[0]] == nil {
					e = "no scene"
				}
			case "quen":
				for range a {
					person()
					a = a[1:]
				}
			case "gio", "cho", "tieng", "nhac", "ke", "==", "toi", "sang", "rung", "co", "dem", "tien", "neu", "toi_nhan", "nhan", "hang", "hoa_giai", "dat_ten", "phao", "quanh", "tam_mat", "vui_ca_lang", "don_san", "tat", "thap", "hom":
			case "cat", "bay":
				for _, n := range a {
					if !g.A.Has("v/"+n) && !g.A.Has("p/"+n) && moving[n] == 0 {
						e = "no such decoration"
					}
				}
			default:
				if known := false; cmd[0] != '=' {
					if known, e = g.checkDeed(cmd, rest, a, m); !known {
						known, e = checkCouncil(cmd, a)
					}
					if !known {
						e = "unknown command"
					}
				}
			}
			if e != "" {
				bad = append(bad, fmt.Sprintf("%s line %d: %s: %s", name, i+1, e, l))
			}
		}
	}
	slices.Sort(bad)
	return bad
}
