package bot

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
)

// Cast throws the rod once and fights whatever bites; hold = how long the button is kept down. True = something was landed.
func (b *Bot) Cast(hold int) bool {
	if !b.Hold("can_cau") {
		return false
	}
	before := b.G.S.Count["cau"]
	for i := 0; i < max(2, hold); i++ {
		b.do(scene.Input{Held: scene.BOk})
	}
	b.do(scene.Input{})
	if b.G.Look().Rod == "" {
		b.Quiet()
		return false
	}
	for i := 0; i < 6000; i++ {
		switch q := b.G.Look(); q.Rod {
		case "":
			b.Hush(nil)
			return b.G.S.Count["cau"] > before
		case "can":
			b.Press(scene.BOk)
		case "keo":
			in := scene.Input{}
			if q.Line < q.Safe {
				in.Held = scene.BOk
			}
			b.do(in)
		default:
			b.do(scene.Input{})
		}
	}
	b.fail("a fish that never tires")
	return false
}

// Swing uses a tool of the hand on whatever is ahead, charged so many levels.
func (b *Bot) Swing(level int) {
	for i := 0; i < 2+level*25; i++ {
		b.do(scene.Input{Held: scene.BOk})
	}
	b.do(scene.Input{})
	b.Quiet()
}

// cell stands beside a cell of the mine and looks at it.
func (b *Bot) cell(x, y int) bool {
	w := b.G.W
	m := w.Maps[world.Cave]
	cx, cy := float64(x*16+8), float64(y*16+10)
	for i, o := range [4][2]float64{{0, -13}, {0, 14}, {14, 0}, {-14, 0}} {
		q := world.Pt{X: cx + o[0], Y: cy + o[1]}
		if c := w.Floor.At(int(q.X)>>4, int(q.Y-3)>>4); c == nil || c.K == sim.Crack || !m.Free(q.X, q.Y) || w.Way(q.X, q.Y) == nil {
			continue
		}
		if !b.safe(q) || !b.Go(q.X, q.Y) || w.Me.Map != world.Cave {
			return false
		}
		b.Face(world.Dir(i))
		fx, fy := int(w.Me.X+world.DX[w.Me.Dir]*13)>>4, int(w.Me.Y-4+world.DY[w.Me.Dir]*13)>>4
		return fx == x && fy == y
	}
	return false
}

// safe tells whether the way there keeps clear of the cracks in the floor.
func (b *Bot) safe(p world.Pt) bool {
	w := b.G.W
	at := world.Pt{X: w.Me.X, Y: w.Me.Y}
	for _, q := range w.Way(p.X, p.Y) {
		for at != q {
			at.X += min(4, max(-4, q.X-at.X))
			if at.X == q.X {
				at.Y += min(4, max(-4, q.Y-at.Y))
			}
			if c := w.Floor.At(int(at.X)>>4, int(at.Y-3)>>4); c != nil && c.K == sim.Crack {
				return false
			}
		}
	}
	return true
}

// Mine goes down floor by floor, breaking what looks worth it, until strength runs low or it is late. It returns the depth reached.
func (b *Bot) Mine(mine string, least int, want func(item string) bool) int {
	g := b.G
	if !b.Travel(mine, "xuong") {
		return 0
	}
	b.Press(scene.BOk)
	b.Quiet()
	if g.Look().Screen == "talk" {
		b.Hush(func([]string) int { return 0 })
	} else if g.Look().Screen == "menu" { // the lift: the deepest stop is chosen already
		b.Press(scene.BOk)
		b.Quiet()
	}
	deep := 0
	for floor := 0; floor < 60 && g.W.Me.Map == world.Cave; floor++ {
		f := g.W.Floor
		deep = f.N
		if f.Bottom {
			break
		}
		b.break_(want, least)
		if g.S.Stam < least || g.W.Me.Map != world.Cave || !b.down() {
			break
		}
	}
	if g.W.Me.Map == world.Cave {
		f := g.W.Floor
		if b.Go(float64(f.X*16+8), float64(f.Y*16+12)) || true {
			b.Face(world.Up)
			b.Press(scene.BOk)
			b.Hush(func([]string) int { return 0 })
			b.Quiet()
		}
	}
	if g.W.Me.Map == world.Cave { // no way to the rope: the farmer would call for help, the bot starts anew
		b.fail("shut in on floor %d of %s", g.W.Floor.N, mine)
		g.W.Place(mine, "xuong")
	}
	return deep
}

// break_ works the rocks that hold what is wanted.
func (b *Bot) break_(want func(string) bool, least int) {
	g := b.G
	f := g.W.Floor
	for y := range f.H {
		for x := range f.W {
			c := f.At(x, y)
			hard := map[uint8]int{sim.Pebble: 0, sim.HardRock: 2, sim.GreatRock: 3}
			t, rock := hard[c.K]
			chest := c.K == sim.ShutChest
			if !(rock && want(c.Item) && g.S.Tools["bua"] >= t || chest) || g.S.Stam < least || !b.cell(x, y) {
				continue
			}
			if chest {
				b.Press(scene.BOk)
				b.Hush(nil)
				continue
			}
			for i := 0; i < 12 && b.Hold("bua") && g.W.Me.Map == world.Cave && f.At(x, y).Solid(); i++ {
				b.Press(scene.BOk)
				b.Quiet()
			}
			if g.W.Me.Map != world.Cave || g.W.Floor != f {
				return
			}
		}
	}
}

// down finds the hidden ladder: the bot digs where the breath of air rises, as a careful player would.
func (b *Bot) down() bool {
	g := b.G
	f := g.W.Floor
	for i := range f.Cells {
		c := &f.Cells[i]
		if c.Item != "@thang" && c.K != sim.Ladder {
			continue
		}
		x, y := i%f.W, i/f.W
		if !b.cell(x, y) {
			return false
		}
		if c.K != sim.Ladder && b.Hold("cuoc") {
			b.Press(scene.BOk)
			b.Quiet()
		}
		if c.K != sim.Ladder {
			return false
		}
		b.Press(scene.BOk)
		b.Quiet()
		return g.W.Floor != f
	}
	return false
}

// Forage picks up everything that lies about on this map.
func (b *Bot) Forage() (n int) {
	g := b.G
	at := g.W.Me.Map
	for try := 0; try < 20 && g.W.Me.Map == at; try++ {
		i := slices.IndexFunc(g.S.Finds, func(f sim.Find) bool {
			return f.Map == at && g.W.Way(float64(f.X), float64(f.Y+10)) != nil
		})
		if i < 0 {
			break
		}
		f := g.S.Finds[i]
		if !b.Go(float64(f.X), float64(f.Y+10)) {
			break
		}
		b.Face(world.Up)
		b.Press(scene.BOk)
		b.Hush(nil)
		if g.S.FindAt(at, f.X, f.Y) != nil {
			break // the bag is full, or somebody stands on it
		}
		n++
	}
	return n
}

// Order goes through a craftsman's list until want says yes, and agrees. False = nothing suited.
func (b *Bot) Order(shop, spot string, answer int, want func(name string) bool) bool {
	g := b.G
	if !b.Travel(shop, spot) {
		return false
	}
	b.Press(scene.BOk)
	b.Hush(func([]string) int { return answer })
	if g.Look().Screen != "bench" {
		b.Hush(nil)
		return false
	}
	q := g.Look()
	k := slices.IndexFunc(q.Picks, want)
	for i := 0; i < 60 && k >= 0 && g.Look().Cur != k; i++ {
		switch c := g.Look().Cur; {
		case c/2 < k/2:
			b.Press(scene.BDown)
		case c/2 > k/2:
			b.Press(scene.BUp)
		case c < k:
			b.Press(scene.BRight)
		default:
			b.Press(scene.BLeft)
		}
	}
	if k >= 0 {
		b.Press(scene.BOk)
	}
	b.Press(scene.BBack)
	b.Hush(nil)
	return k >= 0
}
