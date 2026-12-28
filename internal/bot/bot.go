// Package bot plays the game with the same buttons a person has. It finds bugs and dead ends, measures money, and is the
// actor in the films.
package bot

import (
	"fmt"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

// Bot owns the loop: every press goes through do, one frame at a time.
type Bot struct {
	G      *scene.Game
	Frame  func() // called after every frame, to draw it for a film
	Frames int
	Bad    []string // what went wrong
	Seen   func()   // called when something goes wrong for the first time, to take a picture of it
	fails  map[string]int
}

func New(g *scene.Game) *Bot {
	g.Set.Dash = true
	return &Bot{G: g, fails: map[string]int{}}
}

func (b *Bot) do(in scene.Input) {
	b.G.Update(in)
	b.Frames++
	if b.Frame != nil {
		b.Frame()
	}
}

func (b *Bot) fail(f string, a ...any) {
	s := fmt.Sprintf(f, a...)
	if b.fails[s]++; b.fails[s] == 1 {
		if b.Seen != nil {
			b.Seen()
		}
		g := b.G
		b.Bad = append(b.Bad, fmt.Sprintf("day %d %d:%02d %s (%.0f, %.0f) %s: %s", g.S.Day, g.S.Clock()/60, g.S.Clock()%60, g.W.Me.Map, g.W.Me.X, g.W.Me.Y, g.Look().Screen, s))
	}
}

func (b *Bot) Wait(n int) {
	for range n {
		b.do(scene.Input{})
	}
}

// Lean holds a button down for n frames.
func (b *Bot) Lean(k scene.Btn, n int) {
	for range n {
		b.do(scene.Input{Held: k})
	}
}

// Press taps a button.
func (b *Bot) Press(k scene.Btn) {
	b.do(scene.Input{Held: k})
	b.do(scene.Input{})
}

// Quiet waits until the screen is still: no fade, no swing of a tool.
func (b *Bot) Quiet() {
	for i := 0; i < 1200 && (b.G.Busy() || b.G.Look().Screen == "play" && !b.G.Look().Ready); i++ {
		b.do(scene.Input{})
	}
}

// Hush answers every talk on the screen: pick says which answer to take, by its number, for each question. A story is
// skipped up to its questions; without a pick it gets another answer every day.
func (b *Bot) Hush(pick func([]string) int) {
	b.Quiet()
	n, asked := 0, b.G.S.Day
	for i := 0; i < 4000; i++ {
		q := b.G.Look()
		if q.Screen == "cut" || q.Story && len(q.Picks) == 0 {
			b.Press(scene.BMenu)
			continue
		}
		if q.Screen == "contest" { // a game that knows how it is played
			k, _ := b.G.Help()
			b.do(scene.Input{Held: k})
			i-- // it takes as long as it takes
			if n++; n > 40000 {
				b.fail("a game that never ends")
				return
			}
			continue
		}
		if q.Screen == "choose" {
			b.Press(scene.BOk)
			b.Quiet()
			continue
		}
		if q.Screen == "exchange" {
			b.Press(scene.BBack)
			continue
		}
		if q.Screen == "finale" { // reads how the three years have turned out
			b.Wait(80)
			b.Press(scene.BOk)
			b.Quiet()
			continue
		}
		if q.Screen == "parade" { // he has seen them all before
			b.Lean(scene.BOk, 60)
			b.Quiet()
			continue
		}
		if q.Screen == "litter" || q.Screen == "naming" { // the first will do
			b.Press(scene.BOk)
			continue
		}
		if q.Screen == "notices" || q.Screen == "giving" { // opened by the way
			b.Press(scene.BBack)
			continue
		}
		if q.Screen != "talk" {
			return
		}
		if !q.Ready {
			b.do(scene.Input{})
			continue
		}
		if len(q.Picks) == 0 {
			b.Press(scene.BOk)
			b.Quiet()
			continue
		}
		want := len(q.Picks) - 1
		if pick != nil {
			want = pick(q.Picks)
		} else if q.Story {
			want, asked = asked%len(q.Picks), asked+1 // the next one, should this be too dear
		}
		for j := 0; j < 12 && b.G.Look().Cur != want; j++ {
			b.Press(scene.BDown)
		}
		b.Press(scene.BOk)
		b.Quiet()
	}
	b.fail("a talk that never ends")
}

// aim is the direction that comes nearest to a line.
func aim(dx, dy float64) world.Dir {
	switch {
	case dx*dx > dy*dy && dx > 0:
		return world.Right
	case dx*dx > dy*dy:
		return world.Left
	case dy > 0:
		return world.Down
	}
	return world.Up
}

func toward(dx, dy, near float64) (k scene.Btn) {
	switch {
	case dx < -near:
		k = scene.BLeft
	case dx > near:
		k = scene.BRight
	case dy < -near:
		k = scene.BUp
	case dy > near:
		k = scene.BDown
	}
	return k
}

// Go walks to a point of this map. It gives up when the feet come no nearer.
func (b *Bot) Go(x, y float64) bool {
	w := b.G.W
	at := w.Me.Map
	told := 0
	if b.G.Look().Rod != "" { // the button was meant for somebody who has just walked on, and there was water behind him
		b.Press(scene.BBack)
	}
	for try := 0; try < 6; try++ {
		path := w.Way(x, y)
		if path == nil {
			b.fail("no way to %.0f, %.0f", x, y)
			return false
		}
	nodes:
		for i, p := range path {
			if i == len(path)-1 && !w.Maps[at].Free(p.X, p.Y) {
				break
			}
			for near, still := math.Inf(1), 0; ; {
				k := toward(p.X-w.Me.X, p.Y-w.Me.Y, 2.4)
				if k == 0 {
					break
				}
				b.do(scene.Input{Held: k})
				if b.G.Look().Screen != "play" { // a locked door says so, or somebody tells him the news on the way
					b.Hush(nil)
					if told++; b.G.W.Me.Map == at && (told < 2 || math.Hypot(w.Me.X-x, w.Me.Y-y) > 40) { // a locked door says it twice
						break nodes
					}
					return false
				}
				if w = b.G.W; w.Me.Map != at || b.G.Busy() {
					b.Quiet()
					if w = b.G.W; w.Me.Map == at && at != "ham" { // it was only a scene that faded out, not the next floor of the mine
						break nodes
					}
					return true
				}
				if d := math.Hypot(p.X-w.Me.X, p.Y-w.Me.Y); d < near-.1 {
					near, still = d, 0
				} else if still++; still > 50 {
					break nodes // someone stands in the way, or something grew: look for another way
				}
			}
		}
		if math.Hypot(w.Me.X-x, w.Me.Y-y) < 16 {
			b.do(scene.Input{})
			return true
		}
	}
	for _, a := range w.Here(at) { // behind a counter, or in the crowd of a feast, one cannot get past people
		if math.Hypot(a.X-w.Me.X, a.Y-w.Me.Y) < 24 {
			return false
		}
	}
	if b.G.S.Feasting() == nil {
		b.fail("stuck on the way to %.0f, %.0f", x, y)
	}
	return false
}

// Travel goes to a spot of any map, through doors and over borders. "" = just get to the map.
func (b *Bot) Travel(to, spot string) bool {
	b.shut()
	to = b.G.W.Real(to)
	for i := 0; i < 12 && b.G.W.Me.Map != to; i++ {
		w := b.G.W
		from := w.Me.Map
		r := w.Route(from, to)
		if len(r) == 0 {
			b.fail("no road from %s to %s", from, to)
			return false
		}
		var d *world.Door
		for k := range w.Maps[from].Doors {
			if q := &w.Maps[from].Doors[k]; w.Real(q.To) == r[0] {
				d = q
			}
		}
		if d == nil || !b.Go(float64(d.X+d.W/2), float64(d.Y+d.H/2)) {
			return false
		}
		for j := 0; j < 40 && b.G.W.Me.Map == from && !b.G.Busy(); j++ { // the last step through the door
			w := b.G.W
			k := toward(float64(d.X+d.W/2)-w.Me.X, float64(d.Y+d.H/2)-w.Me.Y, 1)
			if d.Y < 20 || !d.Edge {
				k = scene.BUp
				if !w.Maps[from].Outdoor {
					k = scene.BDown
				}
			}
			b.do(scene.Input{Held: k})
			if b.G.Look().Screen == "talk" { // locked
				b.Hush(nil)
				return false
			}
		}
		b.Quiet()
		if s := b.G.Look().Screen; s == "cut" || s == "talk" { // a story begins on the doorstep
			b.Hush(nil)
			b.Quiet()
			if b.G.W.Me.Map != to { // it has left him before the door, or somewhere else
				continue
			}
		}
		if b.G.W.Me.Map == from {
			b.fail("the door from %s to %s does not open", from, r[0])
			return false
		}
	}
	if spot == "" {
		return true
	}
	s, ok := b.G.W.Maps[to].Places[spot]
	if !ok {
		b.fail("no spot %s:%s", to, spot)
		return false
	}
	if !b.Go(s.X, s.Y) {
		return false
	}
	b.Face(s.Dir)
	return true
}

var step = [4]scene.Btn{scene.BDown, scene.BUp, scene.BLeft, scene.BRight} // by world.Dir

func (b *Bot) Face(d world.Dir) {
	for i := 0; i < 3 && b.G.W.Me.Dir != d; i++ {
		b.do(scene.Input{Held: step[d]})
	}
	b.do(scene.Input{})
}

// Hold takes a thing in the hand; false when it is not among the first eight.
func (b *Bot) Hold(id string) bool {
	for i := range 8 {
		if b.G.S.Bag[i].ID == id && b.G.S.Bag[i].N > 0 {
			if b.G.Look().Cur != i {
				b.do(scene.Input{Slot: i + 1})
				b.do(scene.Input{})
			}
			return true
		}
	}
	return false
}

// Reach stands beside a field tile and looks at it.
func (b *Bot) Reach(tx, ty int) bool {
	w := b.G.W
	m := w.Maps[w.Me.Map]
	cx, cy := float64(tx*16+8), float64(ty*16+10)
	best, bd, dir := world.Pt{}, 1e9, world.Down
	if !m.Outdoor { // fainted on the way: the tile is far off now
		return false
	}
	for i, o := range [4][2]float64{{0, -13}, {0, 14}, {14, 0}, {-14, 0}} {
		if q := (world.Pt{X: cx + o[0], Y: cy + o[1]}); m.Free(q.X, q.Y) {
			if d := math.Abs(q.X-w.Me.X) + math.Abs(q.Y-w.Me.Y); d < bd && w.Way(q.X, q.Y) != nil {
				best, bd, dir = q, d, world.Dir(i)
			}
		}
	}
	if bd > 1e8 || !b.Go(best.X, best.Y) {
		return false // walled in by rocks and stumps, perhaps: the caller knows whether that is bad
	}
	b.Face(dir)
	fx, fy := int(w.Me.X+world.DX[dir]*13)>>4, int(w.Me.Y-4+world.DY[dir]*13)>>4
	return fx == tx && fy == ty
}

// Work uses the thing in the hand on a tile. Not getting there is a fault only when something grows in it.
func (b *Bot) Work(tx, ty int, id string) bool {
	if !b.Hold(id) {
		return false
	}
	there := b.Reach(tx, ty)
	for i := 0; i < 4 && b.G.W.Someone(34) != nil && b.G.W.Me.Map == "nong_trai"; i++ { // a hired hand is busy at the very place
		b.Wait(60)
		there = b.Reach(tx, ty)
	}
	if !there {
		if b.G.W.Me.Map == "nong_trai" && b.G.S.At(tx, ty).Crop != "" {
			b.fail("cannot get to the crop at %d, %d", tx, ty)
		}
		return false
	}
	b.Press(scene.BOk)
	b.Quiet()
	return true
}

// Tiles lists field tiles that satisfy f, nearest first from where the bot stands, in a snake.
func (b *Bot) Tiles(f func(t *sim.Tile) bool) (o [][2]int) {
	for y := range sim.FieldH {
		for i := range sim.FieldW {
			x := i
			if y%2 == 1 {
				x = sim.FieldW - 1 - i
			}
			if t := b.G.S.At(x+sim.FieldX, y+sim.FieldY); f(t) {
				o = append(o, [2]int{x + sim.FieldX, y + sim.FieldY})
			}
		}
	}
	return o
}
