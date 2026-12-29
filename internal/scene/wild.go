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

// bug is an insect going about its business near the player.
type bug struct {
	b      *data.Bug
	x, y   float64
	z      float64 // height over the ground
	vx, vy float64
	t      int
	flee   int // frames since it was startled, 0 = calm
}

// swarm is every insect of the present map.
type swarm struct {
	at   string
	hour int
	l    []*bug
}

func airy(style string) bool { return style == "luon" || style == "luot" || style == "vo" }

// spawnBugs fills a map with the insects of the hour.
func (g *Game) spawnBugs(m *world.Map) {
	s, w := g.S, &g.bugs
	w.at, w.hour, w.l = m.ID, s.Clock()/60, w.l[:0]
	if !m.Outdoor || s.Storm() {
		return
	}
	var kinds []*data.Bug
	sum := 0
	for _, b := range g.DB.BugL {
		for _, id := range b.Maps {
			if id == m.ID && b.Now(s.Season(), s.Clock(), s.Wet() || s.Snow()) {
				kinds, sum = append(kinds, b), sum+b.Weight
			}
		}
	}
	if sum == 0 {
		return
	}
	var trunks [][2]float64
	for _, t := range m.Things {
		if strings.HasPrefix(t.Name, "cay_") && t.Name != "cay_canh" {
			q := g.A.In(t.Name, s.Look())
			trunks = append(trunks, [2]float64{float64(t.X + q.W/2), float64(t.Y + q.H)})
		}
	}
	near := func(x, y float64) bool { // within reach of a net from the ground one walks on
		tx, ty := int(x)>>4, int(y)>>4
		return m.Reached(tx, ty) || m.Reached(tx, ty+1) || m.Reached(tx-1, ty) || m.Reached(tx+1, ty) || m.Reached(tx, ty-1)
	}
	r := rand.New(rand.NewPCG(s.Seed+uint64(s.Day), uint64(s.Clock()/60*131+len(m.ID)*7+int(m.ID[0]))))
	many := m.W * m.H / 140 * s.Pct("con_trung") / 100
	if s.Mist() { // they sit still until it has cleared
		many /= 4
	}
	for i := 0; i < many; i++ {
		k := r.IntN(sum)
		var b *data.Bug
		for _, b = range kinds {
			if k -= b.Weight; k < 0 {
				break
			}
		}
		for try := 0; try < 12; try++ {
			q := &bug{b: b, t: r.IntN(400)}
			q.x, q.y = float64(16+r.IntN(m.W*16-32)), float64(32+r.IntN(m.H*16-48))
			switch {
			case b.Style == "cay":
				if len(trunks) == 0 {
					break
				}
				t := trunks[r.IntN(len(trunks))]
				q.x, q.y, q.z = t[0], t[1]+1, float64(8+r.IntN(9))
			case b.Style == "nuoc":
				if m.GroundAt(int(q.x), int(q.y)) != 'w' || s.Season() == 3 && m.ID == "nui" {
					continue
				}
			case airy(b.Style):
				q.z = 13
			case !m.Free(q.x, q.y) || m.GroundAt(int(q.x), int(q.y)) == 'w':
				continue
			}
			if !near(q.x, q.y) {
				continue
			}
			w.l = append(w.l, q)
			break
		}
	}
}

// stepBugs moves them; whoever runs at them sees them leave.
func (p *play) stepBugs(g *Game, m *world.Map) {
	w := &g.bugs
	if w.at != m.ID || w.hour != g.S.Clock()/60 && m.Outdoor && len(w.l) < m.W*m.H/300 {
		g.spawnBugs(m)
	}
	me := &g.W.Me
	fear := 11.
	if me.Go {
		fear = 19
		if p.fast {
			fear = 50
		}
	}
	for i := 0; i < len(w.l); i++ {
		b := w.l[i]
		dx, dy := b.x-me.X, b.y-me.Y
		d := math.Hypot(dx, dy)
		if d > 420 {
			continue
		}
		b.t++
		if b.flee == 0 && d < fear && b.b.Style != "bo_cham" {
			b.flee = 1
			b.vx, b.vy = dx/max(1, d), dy/max(1, d)
		}
		if b.flee > 0 {
			b.flee++
			sp := 1.9
			if !airy(b.b.Style) && b.b.Style != "cay" && b.b.Style != "nhay" {
				sp = 1.1
			}
			b.x, b.y = b.x+b.vx*sp, b.y+b.vy*sp*.7
			b.z += .5
			if b.flee > 130 {
				w.l = append(w.l[:i], w.l[i+1:]...)
				i--
			}
			continue
		}
		t := float64(b.t)
		switch b.b.Style {
		case "luon", "vo":
			b.x += .55*math.Sin(t/37+b.z) + .3*math.Cos(t/13)
			b.y += .4 * math.Cos(t/29)
			b.z = 13 + 5*math.Sin(t/17)
		case "luot":
			if b.t%90 == 0 {
				a := hash(b.t+i) * 2 * math.Pi
				b.vx, b.vy = math.Cos(a)*2.4, math.Sin(a)*1.6
			}
			b.x, b.y = b.x+b.vx, b.y+b.vy
			b.vx, b.vy = b.vx*.93, b.vy*.93
			b.z = 17 + 2*math.Sin(t/9)
		case "nhay":
			k := b.t % 130
			if k == 0 {
				a := hash(b.t*3+i) * 2 * math.Pi
				b.vx, b.vy = math.Cos(a), math.Sin(a)*.7
			}
			if b.z = 0; k < 20 && m.Free(b.x+b.vx, b.y+b.vy) {
				b.x, b.y = b.x+b.vx, b.y+b.vy
				b.z = 9 * math.Sin(float64(k)/20*math.Pi)
			}
		case "bo", "bo_cham", "nuoc":
			sp := map[string]float64{"bo": .16, "bo_cham": .035, "nuoc": .5}[b.b.Style]
			if b.t%110 == 0 {
				a := hash(b.t*5+i) * 2 * math.Pi
				b.vx, b.vy = math.Cos(a)*sp, math.Sin(a)*sp*.7
			}
			if b.t%110 < 70 {
				x, y := b.x+b.vx, b.y+b.vy
				if water := m.GroundAt(int(x), int(y)) == 'w'; b.b.Style == "nuoc" && water || b.b.Style != "nuoc" && m.Free(x, y) {
					b.x, b.y = x, y
				}
			}
		}
	}
}

// Prey is the nearest insect that sits or flies at ease, for whoever carries a net.
func (g *Game) Prey() (x, y float64, ok bool) {
	near := 260.
	for _, b := range g.bugs.l {
		if d := math.Hypot(b.x-g.W.Me.X, b.y-g.W.Me.Y); g.bugs.at == g.W.Me.Map && b.flee == 0 && d < near {
			x, y, ok, near = b.x, b.y-b.z*.4, true, d
		}
	}
	return
}

// swat closes the net on whatever is under it.
func (p *play) swat(g *Game) {
	x, y, _, _ := g.front()
	for i, b := range g.bugs.l {
		if math.Hypot(b.x-x, (b.y-b.z*.4-y)*.8) > 23 || b.flee > 24 { // a quick hand still gets the one that has just started
			continue
		}
		ic := g.A.Item(g.DB.Items[b.b.ID])
		if !g.S.Net(b.b) {
			g.Note("Túi đồ đầy, đành thả ra.", ic)
			return
		}
		first := g.S.Count["bat:"+b.b.ID] == 1
		g.bugs.l = append(g.bugs.l[:i], g.bugs.l[i+1:]...)
		g.Snd.Play("bat_ca")
		g.Feel("vui", 60+60*b2i(first))
		p.lift, p.liftT = ic, 50
		s := "Bắt được " + data.Lower(b.b.Name) + "!"
		if first {
			s = "Lần đầu bắt được " + data.Lower(b.b.Name) + "!"
		}
		g.Note(s, ic)
		return
	}
	g.Snd.Play("vung")
}

// drawWild paints what lies on the ground and what crawls and flies over it.
func (g *Game) drawWild(m *world.Map, cx, cy int, add func(int, func())) {
	v := g.View
	for _, l := range g.S.Logs {
		if x, y := l.X*16-cx, l.Y*16-cy; l.Map == m.ID && x > -40 && y > -40 && x < v.W+40 && y < v.H+40 {
			add(l.Y*16+13, g.lump(l.K, l.X, l.Y, cx, cy))
		}
	}
	for i := range g.S.Finds {
		f := &g.S.Finds[i]
		if f.Map != m.ID {
			continue
		}
		x, y := f.X-cx, f.Y-cy
		if x < -16 || y < -16 || x > v.W+16 || y > v.H+16 {
			continue
		}
		s := g.A.Item(g.DB.Items[f.ID])
		add(f.Y, func() {
			v.Oval(x, y+1, 6, 2, night, 60)
			v.Draw(s, x-s.W/2, y+2-s.H)
			if k := (g.T + f.X*3) % 190; k < 24 { // a glint, so that eyes find it
				n := 3 - abs(k-12)/4
				v.Fill(x+4-n, y-9, 2*n+1, 1, white)
				v.Fill(x+4, y-9-n, 1, 2*n+1, white)
			}
		})
	}
	if g.bugs.at != m.ID {
		return
	}
	for _, b := range g.bugs.l {
		x, y := int(b.x)-cx, int(b.y)-cy
		if x < -10 || y < -30 || x > v.W+10 || y > v.H+30 {
			continue
		}
		rate := map[string]int{"luon": 9, "vo": 3, "luot": 3, "bo": 14, "bo_cham": 40, "cay": 50, "nhay": 20, "nuoc": 24}[b.b.Style]
		f := "0"
		if b.t/rate%2 == 1 || b.b.Style == "nhay" && b.z > 0 {
			f = "1"
		}
		s, z := g.A.S("b/"+b.b.ID+"."+f), int(b.z)
		add(int(b.y)+1, func() {
			if z > 0 && b.b.Style != "cay" {
				v.Oval(x, y, 3, 1, night, 70)
			}
			if b.b.ID == "dom_dom" {
				a := 70 + 60*math.Sin(float64(b.t)/15)
				v.Oval(x, y-z, 8, 7, gfx.RGB(0xd8f46c), uint32(max(0, a)))
				v.Oval(x, y-z, 3, 3, gfx.RGB(0xfaffc0), uint32(max(0, a+90)))
			}
			v.DrawEx(s, x-s.W/2, y-z-s.H/2, b.vx > 0, 255)
		})
	}
}

func abs(v int) int { return max(v, -v) }

// special uses up things that are neither eaten nor worked with.
func (g *Game) special(p *play, i *data.Item) bool {
	switch i.ID {
	case "ruong_nho":
		g.S.TakeAt(p.slot, 1)
		l := g.S.Casket()
		g.Snd.Play("ruong")
		word := fmt.Sprintf("Cạy được nắp rương. Bên trong có %s xu.", Xu(l.Money))
		if l.Item != "" {
			word = fmt.Sprintf("Cạy được nắp rương. Bên trong có %s, bọc trong vải dầu.", data.Lower(g.DB.Items[l.Item].Name))
		}
		g.Tell(word, func() {
			if l.Item != "" {
				p.receive(g, []sim.Stack{{ID: l.Item, N: 1}})
				return
			}
			g.S.Money += l.Money
			g.Snd.Play("tien")
			g.Note("+"+Xu(l.Money)+" xu", g.A.S("i/xu"))
		})
		return true
	case "ban_do_cu":
		for _, c := range g.DB.Caches {
			if d := g.S.Dig; d != nil && c.Map == d.Map && c.X == d.X && c.Y == d.Y {
				g.Snd.Play("giay")
				g.Tell("Tấm bản đồ gấp tư, chữ ông nội xấu không lẫn đi đâu được: “"+c.Hint+"”", nil)
			}
		}
		return true
	case "chai_thu":
	default:
		return false
	}
	l := g.DB.Texts["*chai"]
	q := l[g.S.Count["chai"]%len(l)]
	g.S.Count["chai"]++
	g.S.TakeAt(p.slot, 1)
	g.Snd.Play("giay")
	g.Tell(q.Text, func() {
		switch t := q.Tags[0]; t {
		case "0":
		case "xu":
			n := 150 + 50*g.S.Rand2(1).IntN(8)
			g.S.Money += n
			g.Snd.Play("tien")
			g.Note("+"+Xu(n)+" xu", g.A.S("i/xu"))
		case "mon":
			if d := g.S.Secret(); d != nil {
				g.Note("Chép được món mới: "+d.Name, g.A.Item(g.DB.Items[d.ID]))
			}
		default:
			p.receive(g, []sim.Stack{{ID: t, N: 1}})
		}
	})
	return true
}

// pickUp gathers a thing from the ground.
func (p *play) pickUp(g *Game, f *sim.Find) {
	i := g.DB.Items[f.ID]
	first := g.S.Count["gap:"+f.ID] == 0
	if !g.S.Gather(f) {
		g.Refuse()
		g.Note("Túi đồ đầy rồi.", gfx.Sprite{})
		return
	}
	g.Snd.Play("hai")
	p.lift, p.liftT = g.A.Item(i), 24
	s := "+1 " + i.Name
	if first {
		s += ", lần đầu tìm thấy"
	}
	g.Note(s, g.A.Item(i))
}
