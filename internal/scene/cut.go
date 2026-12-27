package scene

import (
	"fmt"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

// cut plays a little scene written in data/canh/*.txt, one command a line:
//
//	canh map x y          the camera looks at tile x,y        gio 1000       time of day for the light
//	ta x y dir | ta an    the player stands there | hidden    dat id x y dir a villager appears; an id removes
//	di id x y             walks there (ta = the player)       di& id x y     the same without waiting
//	quay id dir           bong id sign                        cho 30         frames to wait
//	noi id mood words     ke words                            chon A | B | C then =1 ... =2 ... == ends the blocks
//	toi / sang            fade out / in                       nhac tune      tieng sound   rung 20 (shake)
//	tim id 50             warmer by half a heart              co flag 1      dem flag 1 (adds)
//	cho_do item 3         tien 500                            neu flag nhan  jump to label when set; nhan name; toi_nhan name
//	quen id id ...        they have met now
type cut struct {
	cmds  []string
	pc    int
	wait  int
	cam   [2]float64
	want  [2]float64
	mapID string
	me    *world.Body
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
}

type stroll struct {
	b    *world.Body
	path []world.Pt
	sp   float64
	wait bool
}

// LoadCut finds a scene by name.
func (g *Game) loadCut(name string) []string {
	b, err := fs.ReadFile(g.DB.FS, "data/canh/"+name+".txt")
	if err != nil {
		return nil
	}
	var o []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && l[0] != '#' {
			o = append(o, l)
		}
	}
	return o
}

// Cut starts a scene; done runs when it is over.
func (g *Game) Cut(name string, done func()) {
	c := &cut{cmds: g.loadCut(name), mapID: g.W.Me.Map, clock: -1, done: done}
	c.cam = [2]float64{g.W.Me.X, g.W.Me.Y}
	c.want = c.cam
	if len(c.cmds) > 0 && c.cmds[0] == "toi" { // begins in the dark
		c.dark, c.darkT = 1, 1
	}
	g.Push(c)
}

// skipping tells whether this frame's press means "enough of this scene".
func (g *Game) skipping() bool { return g.hit(BMenu) || g.hit(BBack) && !g.In.Pad }

func (c *cut) Covers() bool { return true }

func (c *cut) body(g *Game, id string) *world.Body {
	if id == "ta" {
		return c.me
	}
	for _, a := range c.folk {
		if a.P.ID == id {
			return &a.Body
		}
	}
	return nil
}

func tile(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v * 16 }

var dirs = map[string]world.Dir{"xuong": world.Down, "len": world.Up, "trai": world.Left, "phai": world.Right}

func (c *cut) Update(g *Game) {
	c.block = false
	if c.fast || g.skipping() {
		c.fast = true
		for c.pc < len(c.cmds) {
			c.pc++
			c.run(g, c.cmds[c.pc-1])
		}
		g.Pop()
		if c.done != nil {
			c.done()
		}
		return
	}
	hold := c.animate()
	if c.dark < c.darkT {
		c.dark = min(c.darkT, c.dark+.05)
		return
	}
	if c.dark > c.darkT {
		c.dark = max(c.darkT, c.dark-.05)
		return
	}
	if c.wait > 0 {
		c.wait--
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
	if c.pc >= len(c.cmds) && !hold && c.wait == 0 && !c.block && g.Top() == Scene(c) {
		g.Pop()
		if c.done != nil {
			c.done()
		}
	}
}

// animate moves everybody one frame; it goes on under an open talk. hold = somebody is walking whom the script waits for.
func (c *cut) animate() (hold bool) {
	for _, a := range c.folk {
		if a.BubT > 0 {
			a.BubT--
		}
		a.Go = false
	}
	if c.me != nil {
		c.me.Go = false
	}
	if c.shake > 0 {
		c.shake--
	}
	for i := 0; i < len(c.walks); i++ {
		w := c.walks[i]
		if len(w.path) == 0 {
			c.walks = append(c.walks[:i], c.walks[i+1:]...)
			i--
			continue
		}
		hold = hold || w.wait
		p := w.path[0]
		dx, dy := p.X-w.b.X, p.Y-w.b.Y
		w.b.Go = true
		w.b.Walk += w.sp
		if math.Abs(dx) > w.sp {
			w.b.X += math.Copysign(w.sp, dx)
			w.b.Dir = world.Left
			if dx > 0 {
				w.b.Dir = world.Right
			}
		} else if math.Abs(dy) > w.sp {
			w.b.Y += math.Copysign(w.sp, dy)
			w.b.Dir = world.Up
			if dy > 0 {
				w.b.Dir = world.Down
			}
		} else {
			w.b.X, w.b.Y = p.X, p.Y
			w.path = w.path[1:]
		}
	}
	for i := range c.cam {
		c.cam[i] += (c.want[i] - c.cam[i]) * .07
	}
	return hold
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
		c.mapID = a[0]
		c.cam = [2]float64{tile(a[1]), tile(a[2])}
		c.want = c.cam
	case "nhin": // glide the camera
		c.want = [2]float64{tile(a[0]), tile(a[1])}
	case "gio":
		n := num(0)
		c.clock = n/100*60 + n%100
	case "ta":
		if a[0] == "an" {
			c.me = nil
			return
		}
		c.me = &world.Body{Map: c.mapID, X: tile(a[0]), Y: tile(a[1])}
		if len(a) > 2 {
			c.me.Dir = dirs[a[2]]
		}
	case "dat":
		p := g.DB.People[a[0]]
		if p == nil {
			return
		}
		q := &world.Actor{P: p, Body: world.Body{Map: c.mapID, X: tile(a[1]), Y: tile(a[2])}}
		if len(a) > 3 {
			q.Dir = dirs[a[3]]
		}
		c.folk = append(c.folk, q)
	case "an":
		for i, q := range c.folk {
			if q.P.ID == a[0] {
				c.folk = append(c.folk[:i], c.folk[i+1:]...)
				break
			}
		}
	case "di", "di&":
		if b := c.body(g, a[0]); b != nil {
			to := world.Pt{X: tile(a[1]), Y: tile(a[2])}
			path := g.W.Maps[c.mapID].Path(world.Pt{X: b.X, Y: b.Y}, to)
			if path == nil {
				path = []world.Pt{to}
			}
			sp := 1.1
			if len(a) > 3 {
				sp = 2.2
			}
			c.walks = append(c.walks, &stroll{b, path, sp, cmd == "di"})
		}
	case "quay":
		if b := c.body(g, a[0]); b != nil {
			b.Dir = dirs[a[1]]
		}
	case "bong":
		for _, q := range c.folk {
			if q.P.ID == a[0] {
				q.Bubble, q.BubT = a[1], 90
			}
		}
		g.Snd.Play("bong")
	case "cho":
		c.wait = num(0)
	case "noi":
		if c.fast {
			return
		}
		w := strings.SplitN(rest, " ", 3)
		c.block = true
		g.Say(g.DB.People[w[0]], w[1], w[2], nil)
	case "ke":
		if c.fast {
			return
		}
		c.block = true
		g.Tell(rest, nil)
	case "quen":
		for _, id := range a {
			if r := g.S.Rel(id); !r.Met {
				r.Met = true
				g.S.Count["met"]++
			}
		}
	case "chon":
		if c.fast {
			c.skip("=1")
			return
		}
		c.block = true
		o := strings.Split(rest, "|")
		for i := range o {
			o[i] = strings.TrimSpace(o[i])
		}
		who := g.lastWho
		g.Ask(who, "", "…", o, func(i int) {
			c.pick = i + 1
			c.skip(fmt.Sprintf("=%d", c.pick))
		})
	case "==":
	case "toi":
		c.darkT = 1
	case "sang":
		c.darkT = 0
	case "nhac":
		g.Snd.Music(rest)
	case "tieng":
		g.Snd.Play(rest)
	case "rung":
		c.shake = num(0)
	case "tim":
		g.S.Warm(a[0], num(1))
	case "co":
		g.S.Count[a[0]] = num(1)
	case "dem":
		g.S.Count[a[0]] += num(1)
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

func (c *cut) Draw(g *Game) {
	q := cast{Map: c.mapID, X: c.cam[0], Y: c.cam[1], Folk: c.folk, Me: c.me, Clock: c.clock, Shake: c.shake}
	if c.clock < 0 {
		q.Clock = g.S.Clock()
	}
	g.village(q)
	if c.dark > 0 {
		g.View.Shade(0, 0, g.View.W, g.View.H, gfx.RGB(0x140c1c), uint32(c.dark*255))
	}
	for _, y := range [2]int{0, 342} { // cinema bars
		g.UI.Fill(0, y, 640, 18, gfx.RGB(0x1c1424))
	}
	k := "Esc"
	if g.In.Pad {
		k = "Start"
	}
	g.UI.Text(g.A.F, k+": bỏ qua", 634, 6, gfx.Style{Col: gfx.RGB(0x8a7c98), Al: gfx.Right})
}

// CheckCuts walks every scene file and reports commands that cannot work: for the tests.
func (g *Game) CheckCuts() []string {
	var bad []string
	fs.WalkDir(g.DB.FS, "data/canh", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := strings.TrimSuffix(d.Name(), ".txt")
		for i, l := range g.loadCut(name) {
			cmd, rest, _ := strings.Cut(l, " ")
			a := strings.Fields(rest)
			e := ""
			switch cmd {
			case "canh":
				if g.W.Maps[a[0]] == nil {
					e = "no map"
				}
			case "dat", "tim", "noi":
				if g.DB.People[a[0]] == nil {
					e = "no person"
				}
				if _, ok := moods[strings.Fields(rest + " vui")[1]]; cmd == "noi" && !ok {
					e = "no mood"
				}
			case "cho_do":
				if g.DB.Items[a[0]] == nil {
					e = "no item"
				}
			case "bong":
				if !g.A.Has("u/b_" + a[1]) {
					e = "no sign"
				}
			case "nhin", "gio", "ta", "an", "di", "di&", "quay", "cho", "ke", "chon", "==", "toi", "sang", "nhac", "tieng", "rung", "co", "dem", "tien", "neu", "toi_nhan", "nhan", "quen":
			default:
				if cmd[0] != '=' {
					e = "unknown command"
				}
			}
			if e != "" {
				bad = append(bad, fmt.Sprintf("%s line %d: %s: %s", name, i+1, e, l))
			}
		}
		return nil
	})
	return bad
}
