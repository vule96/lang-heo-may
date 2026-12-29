package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"sort"
	"strings"
)

// cast is who stands where when the village is painted: the player's walk and the cut scenes both use it.
type cast struct {
	Map   string
	X, Y  float64 // the camera looks here
	Folk  []*world.Actor
	Me    *world.Body
	Pose  int    // 0 = by walking, 3 raise, 4 swing
	Tool  string // picture in the hand
	Lift  gfx.Sprite
	Zoom  int  // 0 = the player's choice
	Stage bool // a scene in which several people move about, seen from a step farther away
	Shake int
	Clock int    // -1 = the farm's own clock
	Look  int    // what the player wears
	Net   string // the face he makes
	Lying bool
	Off   [2]int // out of his place: a tremble, a breath
	Still int
	Eye   *eye // a scene has a camera of its own
	Props []prop
	Bare  bool                                    // without the stands and decorations of today
	Gone  []string                                // without these
	Unlit bool                                    // their lamps are out
	Wares []string                                // on the player's own stand
	Also  func(cx, cy int, add func(int, func())) // draws more among the rest, under the same light
}

type piece struct {
	y    int
	draw func()
}

// near is how large the village is drawn: twice the size of the boards, unless the player has stepped back.
func (g *Game) near() int { return g.Scale*2 - min(g.Scale, g.Set.Far) }

// size is how large a map is drawn: screen pixels for each of its own.
func (g *Game) size(m *world.Map, stage bool) int {
	z, step := g.near(), (g.Scale*5+1)/3
	if stage {
		z = min(z, step)
	}
	switch {
	case m.ID == world.Cave: // a storey is smaller than the widest view
		z = max(z, g.Scale*4/3)
	case !m.Outdoor: // rooms are shown as large as they fit; in a hall one had better go nearer than see all of it
		for z = g.Scale * 2; z > step && (640*g.Scale/z < m.W*16+8 || 360*g.Scale/z < m.H*16+8); z-- {
		}
	}
	return z
}

// aim is what the upper left of a picture of w by h shows that looks at a point; so much of its lower end is behind the
// speech board.
func aim(m *world.Map, x, y, rise, w, h float64) (cx, cy float64) {
	look := func(p, size, full, more float64) float64 {
		if full <= size {
			return (full - size) / 2
		}
		return min(full-size+more, max(0, p-size/2))
	}
	W, H := float64(m.W*16), float64(m.H*16)
	cx, cy = look(x, w, W, 0), look(y-12+rise, h, H, rise)
	if H <= h { // a room that fits is centred, wherever one looks
		cy += rise
	}
	return cx, cy
}

// corner is the same for the canvas as it is now, in whole pixels.
func (g *Game) corner(m *world.Map, x, y float64) (cx, cy int) {
	look := func(p float64, size, full int) int {
		if full <= size {
			return (full - size) / 2
		}
		return min(full-size, max(0, int(math.Round(p))-size/2))
	}
	return look(x, g.View.W, m.W*16), look(y-12, g.View.H, m.H*16)
}

// village paints a map. Order: ground, water, field, flat things, then everything by its feet, then weather and light.
func (g *Game) village(c cast) {
	m, se := g.W.Maps[c.Map], g.S.Look()
	z := c.Zoom
	if z == 0 {
		z = g.size(m, c.Stage)
	}
	g.zoom(z)
	cx, cy := g.corner(m, c.X, c.Y)
	if c.Eye != nil {
		cx, cy = c.Eye.set(g, m)
	}
	v := g.View
	if c.Shake > 0 {
		cx, cy = cx+g.T%4/2*2-1, cy+(g.T/2)%3-1
	}
	g.cam = [2]float64{float64(cx), float64(cy)}
	if cx < 0 || cy < 0 || cx+v.W > m.W*16 || cy+v.H > m.H*16 {
		v.Clear(gfx.RGB(0x1c1424))
	}
	var ps []piece
	add := func(y int, f func()) { ps = append(ps, piece{y, f}) }
	if m.ID == world.Cave {
		v.Clear(gfx.RGB(0x0c0a14))
		g.cave(cx, cy, add)
	} else {
		v.Copy(g.A.Ground(m.Map, se), cx, cy)
		if m.ID == g.S.House() { // its own colours: the wall of one picture, the floor of another
			v.CopyRows(g.A.Room(m.ID, g.S.Paint[0]), cx, cy, 0, 64)
			v.CopyRows(g.A.Room(m.ID, g.S.Paint[1]), cx, cy, 64, m.H*16)
		}
	}
	if m.Outdoor || len(m.Lamps) > 0 {
		g.water(m, cx, cy)
	}
	if m.Outdoor {
		g.wear(m, cx, cy)
	}
	if m.ID == "nong_trai" && g.S.Count["xay:guong"] > 0 {
		g.ditch(cx, cy)
	}
	if pl := g.S.Plot(m.ID); pl != nil {
		g.field(pl, cx, cy, add)
	}
	if d := g.S.Dig; d != nil && d.Map == m.ID {
		v.Draw(g.A.S("v/dau_x"), d.X*16-1-cx, d.Y*16+2-cy)
	}
	g.drawWild(m, cx, cy, add)
	g.drawHerd(m, cx, cy, add)
	g.swarmFX(m, cx, cy, add)
	if !c.Bare {
		g.boothFX(m, cx, cy, c.Wares, add)
		g.poleFX(m, cx, cy, add)
	}
	shadow := func(x, y, rx, ry int) { v.Oval(x-cx, y-cy, rx, ry, night, 62) }
	prefix := "@"
	clock := c.Clock
	if clock < 0 {
		clock = g.S.Clock()
	}
	var panes [][3]int // windows with a lamp behind them, on the screen
	g.sunbeams(m, clock, cx, cy)
	things := m.Things
	things = append(things[:len(things):len(things)], g.roomThings(m)...)
	for _, q := range m.Stalls {
		if c.Bare {
			break
		}
		if q.Name != "" {
			things = append(things, q.Thing)
		}
	}
	for _, t := range things {
		if se == 3 && gone(t.Name) || slices.Contains(c.Gone, t.Name) {
			continue
		}
		var s gfx.Sprite
		switch {
		case t.Name == "@nha_minh":
			foot := t.Y + g.A.S("n/nha_minh").H
			s = g.A.In(fmt.Sprintf("@nha_minh%d.%d", g.S.Count["nha"]+1, g.S.Paint[2]), se)
			t.Y = foot - s.H
		case (t.Name == "@chuong_ga" || t.Name == "@chuong_bo") && g.S.Count["xay:"+t.Name[1:]+"_lon"] > 0: // wider, on the same doorstep
			old := g.A.S("n/" + t.Name[1:])
			s = g.A.In(t.Name+"_lon", se)
			t.X, t.Y = t.X+old.W/2-s.W/2, t.Y+old.H-s.H
		case strings.HasPrefix(t.Name, "mang"):
			house := strings.TrimRight(m.ID, "2")
			n := 0
			for i := 1; i <= 8; i++ {
				if _, ok := m.Places[fmt.Sprint("mang", i)]; ok {
					n++
				}
			}
			s = g.A.S("p/mang_" + map[bool]string{true: "co", false: "khong"}[world.Full(g.S, house, int(t.Name[4]-'0'), n)])
		case t.Name == "noi_em_be":
			s = g.A.S("p/noi_em_be")
			if k := g.S.Baby(); k != nil && (g.S.Growth(k) == sim.Cradle || g.S.Clock() >= 20*60+30 || g.S.Clock() < 6*60) {
				s = g.A.S("p/noi_em_be." + map[bool]string{true: "nu", false: "nam"}[k.Girl])
			}
		case strings.HasPrefix(t.Name, world.Cat):
			if g.S.Wet() || g.S.Snow() { // it has gone in
				continue
			}
			s = g.doorCat(int(t.Name[len(t.Name)-1]-'0'), clock)
		case moving[t.Name] > 0:
			s = g.A.In(t.Name+string(rune('0'+g.T/9%moving[t.Name])), se)
		case t.Name == "guong" && m.Outdoor: // the wheel; indoors it is a mirror
			s = g.A.S("v/guong" + map[bool]string{true: "1", false: "0"}[g.T/9%2 == 1 && se != 3])
		case m.Outdoor:
			s = g.A.In(t.Name, se)
		case strings.HasPrefix(t.Name, "cua_so"):
			s = g.A.S(fmt.Sprintf("p/%s.%d%s", t.Name, se, map[bool]string{true: ".dem"}[after(clock)]))
		default:
			s = g.A.S("p/" + t.Name)
		}
		x, y := t.X-cx, t.Y-cy
		if x > v.W || y > v.H+8 || x+s.W < -8 || y+s.H < -8 {
			continue
		}
		if m.Outdoor && t.Name[0] == '@' && g.awake(t.Name, clock) {
			q := g.A.Lit(s)
			s = q.Sprite
			for _, p := range q.at {
				panes = append(panes, [3]int{x + p[0], y + p[1], p[2]})
			}
		}
		if t.Flat {
			v.Draw(s, x, y)
			continue
		}
		foot := t.Y + s.H
		n := t.Name
		switch {
		case strings.HasPrefix(n, prefix):
			l, r := g.A.Feet(s)
			for i := range 9 { // the shade falls to the right and gets thin
				v.Shade(x+l-3+i, y+s.H-8+i, r-l+6, 1, night, uint32(96-i*9))
				v.Shade(x+r+3+i, y+s.H-26+i, 1, 18, night, uint32(60-i*5))
			}
			foot -= 10
		case n == "cay_da":
			shadow(t.X+s.W/2, foot-4, 54, 9)
		case strings.HasPrefix(n, "cay_"):
			shadow(t.X+s.W/2, foot-3, s.W*36/100, 5)
		case !m.Outdoor:
			shadow(t.X+s.W/2, foot-1, s.W*48/100, 2)
		case strings.HasPrefix(n, "bia_m"): // a piece of the stone: its frame has a shadow already
		case s.W > 12 && !grows(n) && !floats(n):
			shadow(t.X+s.W/2, foot-2, max(4, s.W*46/100), 3)
		}
		a := uint32(255)
		if c.Me != nil && s.H > 30 && int(c.Me.Y) < foot-4 && int(c.Me.X) > t.X+4 && int(c.Me.X) < t.X+s.W-4 && int(c.Me.Y) > t.Y+10 && !strings.HasPrefix(n, "suoi") {
			a = 130 // the player stands behind it
		}
		bob := 0
		if floats(n) {
			bob = int(1.4 * math.Sin(float64(g.T)/38+float64(t.X)))
		}
		add(foot, func() { v.DrawEx(s, x, y+bob, false, a) })
	}
	for _, q := range c.Props {
		s := q.now(g)
		x, y := int(q.x)-s.W/2-cx, int(q.y)-s.H-cy
		switch {
		case q.flat:
			v.Draw(s, x, y)
		case q.mist:
			bob := int(2 * math.Sin(float64(g.T)/44+q.x))
			add(int(q.y), func() { v.DrawEx(s, x, y+bob, false, 150) })
		default:
			shadow(int(q.x), int(q.y)-1, s.W*44/100, 2+s.W/20)
			add(int(q.y), func() { v.Draw(s, x, y) })
		}
	}
	for _, f := range m.Falls {
		f := f
		add(f[1]+f[3], func() { g.fall(f, cx, cy) })
	}
	for _, p := range c.Folk {
		p := p
		if x, y := int(p.X)-cx, int(p.Y)-cy; x < -20 || y < -4 || x > v.W+20 || y > v.H+44 {
			continue
		}
		if c.Me == &g.W.Me && g.W.Abed(p) {
			add(110, func() { g.abed(p, cx, cy) }) // just before the foot of the beds
			continue
		}
		small := p.P.Tiny() || p.P.Kind == "con"
		f, at := stand(&p.Body), world.Pt{X: p.X, Y: p.Y}
		if q, ok := g.seat(m, &p.Body); ok && !small && p.Hop == 0 && p.Hand == nil {
			f, at = sitting, q
		}
		add(int(at.Y), func() {
			if strings.HasPrefix(p.P.Pic, "be_bo") {
				g.crawler(p, cx, cy, shadow)
				return
			}
			s, fl := g.A.Folk(g.A.Row(p.P), p.Dir, f)
			body := uint32(255)
			if a, ok := g.sheer(p); ok {
				body = a
			} else {
				shadow(int(at.X), int(at.Y), map[bool]int{true: 6, false: 8}[small], 2)
			}
			hop := int(6 * math.Abs(math.Sin(float64(p.Hop)*math.Pi/18)))
			X, Y := int(at.X)-15+g.sway(p)-cx, int(at.Y)-40-hop-cy
			v.DrawEx(s, X, Y, fl, body)
			if net := g.mien(p); net != "" {
				g.A.Mien(v, g.A.Row(p.P), p.Dir, f, net, X, Y, body)
			}
			if m.Outdoor && g.S.Wet() && !small {
				v.DrawEx(g.A.S("u/o"+string(rune('0'+p.P.Index*7%5))), int(at.X)-15-cx, int(at.Y)-46-b2i(f == 1)-cy, p.Dir == world.Left, 255)
			}
			if strings.HasPrefix(p.Goal.Spot, "xay") && !p.Go && p.Face == 0 { // a carpenter at work
				k := g.T / 16 % 2
				v.DrawEx(g.A.S(fmt.Sprintf("t/bua.%d", k)), int(p.X)+3-cx, int(p.Y)-34+k*14-cy, false, 255)
			}
			if p.Hand != nil && !p.Go && !p.Hand.Rest {
				g.toiling(p, cx, cy)
			}
			if p.BubT > 0 {
				b := g.A.S("u/b_" + p.Bubble)
				v.Draw(b, int(at.X)-8-cx, int(at.Y)-58+map[bool]int{true: 13}[small]-cy+int(1.5*math.Sin(float64(g.T)/12)))
			}
		})
	}
	if c.Me != nil {
		add(int(c.Me.Y), func() { g.player(c, cx, cy, shadow) })
		if q, ok := m.Places["homthu"]; ok && g.mail() != nil {
			add(int(q.Y), func() {
				v.Draw(g.A.S("u/b_than"), int(q.X)-8-cx, int(q.Y)-42-cy+int(1.5*math.Sin(float64(g.T)/12)))
			})
		}
	}
	if c.Also != nil {
		c.Also(cx, cy, add)
	}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].y < ps[j].y })
	for _, p := range ps {
		p.draw()
	}
	a := air(clock, g.S.Weather, m.Outdoor || c.Unlit && after(clock)) // a room without a lamp is as dark as the night
	if m.Outdoor {
		a = g.colour(a, clock)
	}
	switch {
	case m.ID == world.Cave:
		a = caveAir
	case len(m.Lamps) > 0:
		a = hallAir
	}
	if a.mul != [3]float64{1, 1, 1} || a.add != [3]float64{} {
		var light []uint8
		if m.ID == world.Cave {
			g.lamp.start(len(v.Pix))
			g.caveLight(&g.lamp, cx, cy)
			light = g.lamp.buf
		} else if len(m.Lamps) > 0 {
			g.lamp.start(len(v.Pix))
			for i, q := range m.Lamps {
				g.lamp.add(v, q[0]-cx, q[1]-cy, q[2], .95+.05*math.Sin(float64(g.T)/13+float64(i)*1.9))
			}
			g.lamp.add(v, int(c.X)-cx, int(c.Y)-14-cy, 58, .4)
			light = g.lamp.buf
		} else if !m.Outdoor && after(clock) {
			g.lamp.start(len(v.Pix))
			lit := false
			for i, t := range things {
				if c.Unlit { // only the moon looks in
					if strings.HasPrefix(t.Name, "cua_so") {
						g.lamp.add(v, t.X+4-cx, t.Y+74-cy, 58, .42)
					}
				} else if q, ok := shine[t.Name]; ok {
					s := g.A.S("p/" + t.Name)
					g.lamp.add(v, t.X+s.W/2-cx, t.Y+s.H-q[0]-cy, q[1], .9+.05*math.Sin(float64(g.T)/11+float64(i)*2.3))
					lit = lit || q[1] > 70
				}
			}
			if c.Me != nil && c.Unlit {
				g.lamp.add(v, int(c.Me.X)-cx, int(c.Me.Y)-18-cy, 46, .34)
			} else if !lit || m.W > 20 {
				g.lamp.add(v, m.W*8-cx, m.H*8-cy, 150, .85)
			}
			light = g.lamp.buf
		} else if dark := 1 - (a.mul[0]+a.mul[1])/2; dark > .22 && m.Outdoor {
			l := &g.lamp
			l.start(len(v.Pix))
			pw := min(1, (dark-.2)*2.6)
			for _, t := range m.Things {
				switch {
				case g.curfew(clock):
				case t.Name == "cot_den":
					l.add(v, t.X+6-cx, t.Y+8-cy, 52, pw)
				case t.Name[0] == '@' && t.Name != "@cong_lang" && t.Name != "@thuy_dinh" && !strings.Contains(t.Name, "chuong"):
					s := g.A.In(t.Name, 0)
					l.add(v, t.X+s.W/2-cx, t.Y+s.H-18-cy, min(80, s.W/2+8), pw*.86)
				}
			}
			for _, p := range panes {
				l.add(v, p[0], p[1], p[2], pw)
			}
			for _, t := range m.Stalls { // the lanterns and fires of a feast
				if c.Bare || c.Unlit {
					break
				}
				q := glow[t.Name]
				if (strings.HasPrefix(t.Name, "leu_") || strings.HasPrefix(t.Name, "sap_") && t.Name != "sap_vai") && g.evening() { // everybody has brought a lamp
					q = [2]int{44, 30}
				}
				if t.Name == "den_ngo" && g.curfew(clock) {
					continue
				}
				if q[0] > 0 && !slices.Contains(c.Gone, t.Name) {
					pic := g.DB.Pics["v/"+t.Name]
					for _, end := range []string{"0", ".0"} {
						if pic[2] == 0 {
							pic = g.DB.Pics["v/"+t.Name+end]
						}
					}
					l.add(v, t.X+pic[2]/2-cx, t.Y+q[1]-cy, q[0]+int(1.5*math.Sin(float64(g.T)/9+float64(t.X))), pw)
				}
			}
			for _, q := range c.Props {
				if w := glow[q.name]; w[0] > 0 {
					l.add(v, int(q.x)-cx, int(q.y)-q.s.H+w[1]-cy, w[0]+int(1.5*math.Sin(float64(g.T)/9)), pw)
				}
			}
			for _, p := range c.Folk {
				if a, ok := g.sheer(p); ok {
					l.add(v, int(p.X)-cx, int(p.Y)-20-cy, 36, pw*.8*min(1, float64(a)/170))
				}
			}
			if c.Me != nil {
				l.add(v, int(c.Me.X)-cx, int(c.Me.Y)-16-cy, 34, pw*.45)
			}
			for _, b := range g.bugs.l {
				if a := .5 + .5*math.Sin(float64(b.t)/15); b.b.ID == "dom_dom" && g.bugs.at == m.ID && a > .1 {
					l.add(v, int(b.x)-cx, int(b.y-b.z)-cy, 13, a)
				}
			}
			if l.any {
				light = l.buf
			}
		}
		if g.airKey != a {
			g.airKey, g.airLut = a, gfx.Curve(a.mul, a.add)
		}
		v.Grade(g.airLut, light, warm)
	}
	g.weatherFX(cx, cy, m.Outdoor)
	if f := g.S.Feasting(); f != nil && c.Clock < 0 && f.Map == m.ID && (f.ID == "phao_hoa" && clock >= 20*60 && clock < 21*60+40 || f.ID == "giao_thua" && clock >= 24*60 && clock < 24*60+25) {
		g.fireworks()
	}
}

// moving are the things of a feast that have several pictures: flags in the wind, fires.
var moving = map[string]int{"co_hoi": 2, "noi_banh": 2, "noi_to": 2, "lua_trai": 3}

// glow is the light that things of a feast give in the evening: how far, and how high in the picture it sits.
var glow = map[string][2]int{"day_den": {74, 20}, "den_ngo": {46, 13}, "den_sao": {42, 16}, "mam_co": {40, 14}, "lua_trai": {128, 44}, "noi_banh": {58, 44}, "noi_to": {70, 60}, "ban_phieu": {40, 24},
	"thuyen_ma": {96, 60}, "cao_trang": {30, 14}, "cao_bay": {30, 10}, "da_troi": {40, 22}, "den_ben": {64, 20}, "thuyen_pho_den": {92, 50}, "ghe_xeo_dua": {40, 60}, "ghe_cu_lao": {34, 76}, "tau_la": {44, 84}}

// ghosts cast no shadow, shine a little, and one can see through some of them.
var ghosts = map[string]uint32{"co_trang": 255, "ma_lai": 170, "nguoi_khuya": 170, "ong_khuya": 225}

// sheer is how much of a ghost there is to be seen. Those between the late stands thin out before one gets there.
func (g *Game) sheer(p *world.Actor) (uint32, bool) {
	a, ok := ghosts[p.P.ID]
	if ok && p.Goal.Spot == "suong" {
		d := math.Hypot(p.X-g.W.Me.X, p.Y-g.W.Me.Y)
		a = uint32(float64(a) * max(0, min(1, (d-34)/60)))
	}
	return a, ok
}

// awake tells whether a lamp still burns behind the windows of a house: the village goes to bed house by house.
func (g *Game) awake(n string, clock int) bool {
	if clock < 17*60+30 || g.curfew(clock) || strings.Contains(n, "chuong") || n == "@nha_minh" && g.S.Wife == nil {
		return false
	}
	return clock < 21*60+int(150*hash(len(n)*31+int(n[len(n)-1])*7+int(n[len(n)-3])))
}

// grows tells of things so low, so thin or so rooted in the ground that no shade lies under them.
func grows(n string) bool {
	n, _, _ = strings.Cut(n, "_")
	return slices.Contains([]string{"co", "co1", "co2", "coc", "cong", "rao", "luong", "bon", "sen", "lasen", "lau", "vuon", "suoi", "hoa", "bai", "che", "duong", "day", "nam0", "nam1", "danho", "gian"}, n)
}

// gone lists what winter takes away: water lilies and the tender rows of a kitchen garden.
func gone(n string) bool {
	return n == "sen" || n == "lasen" || strings.HasPrefix(n, "vuon_") && n != "vuon_cai_thao" && n != "vuon_bap_cai"
}

// seat is the stool, chair or bench that somebody has come to rest at, if there is one: where his feet are when he sits on it.
func (g *Game) seat(m *world.Map, b *world.Body) (p world.Pt, ok bool) {
	if b.Go {
		return p, false
	}
	dir := "p/"
	if m.Outdoor {
		dir = "v/"
	}
	for _, q := range m.Things {
		if q.Name != "ghe" && q.Name != "ghe_dua" && q.Name != "ghe_dai" {
			continue
		}
		s := g.A.In(dir+q.Name, 0)
		dx, dy := b.X-float64(q.X), b.Y-float64(q.Y+s.H)
		if dx > 0 && dx < float64(s.W) && dy > -11 && dy < 15 {
			p = world.Pt{X: float64(q.X + s.W/2), Y: float64(q.Y + s.H + 1)}
			if q.Name == "ghe_dai" {
				p.X = b.X
			}
			return p, true
		}
	}
	return p, false
}

// box is where a thing stands on the map and how large its picture is; a house counts as nothing, it has its door.
func (g *Game) box(m *world.Map, t world.Thing) (x, y, w, h float64) {
	s := g.A.S("p/" + t.Name)
	if m.Outdoor {
		s = g.A.In(t.Name, g.S.Look())
	} else if strings.HasPrefix(t.Name, "mang") {
		s = g.A.S("p/mang_khong")
	}
	if s.H > 90 {
		return
	}
	return float64(t.X), float64(t.Y), float64(s.W), float64(s.H)
}

// thing is what one uses at a spot, if that has a picture of its own.
func (g *Game) thing(m *world.Map, q world.Spot) (found world.Thing, ok bool) {
	tx, ty, best := q.X+world.DX[q.Dir]*12, q.Y+world.DY[q.Dir]*14, 1e9
	look := func(t world.Thing) {
		x, y, w, h := g.box(m, t)
		low := y + h + 10
		if t.Flat && !m.Outdoor { // it hangs on the wall
			low += 30
		}
		if w == 0 || tx < x-4 || tx > x+w+4 || ty < y || ty > low || slices.ContainsFunc([]string{"cay_", "rao", "den_", "cua_so"}, func(p string) bool { return strings.HasPrefix(t.Name, p) }) {
			return
		}
		if d := math.Abs(x+w/2-tx) + math.Abs(y+h-ty); d < best {
			found, ok, best = t, true, d
		}
	}
	for _, t := range m.Things {
		look(t)
	}
	for _, t := range m.Stalls {
		if t.Name != "" {
			look(t.Thing)
		}
	}
	return
}

// after tells whether lamps burn in the houses.
func after(clock int) bool { return clock >= 18*60+20 || clock < 5*60+40 }

// sunbeams are what falls through the windows of a room on a fine day; they wander over the floor with the hours.
func (g *Game) sunbeams(m *world.Map, clock, cx, cy int) {
	if m.Outdoor || len(m.Lamps) > 0 || g.S.Weather != "nang" || clock < 6*60+40 || clock > 17*60 {
		return
	}
	k := float64(clock-12*60) / 300
	power := 46 * (1 - .55*k*k)
	for _, t := range m.Things {
		if !strings.HasPrefix(t.Name, "cua_so") {
			continue
		}
		for j := range 46 {
			a := uint32(power * (1 - float64(j)/46))
			x := t.X + 5 - int(k*float64(j+8)*.7) - cx
			g.View.Shade(x, 64+j-cy, 11, 1, gfx.RGB(0xfff4c8), a)
			g.View.Shade(x+13, 64+j-cy, 11, 1, gfx.RGB(0xfff4c8), a)
		}
	}
}

// shine is what gives light in a room after dark: how high above its foot, and how far.
var shine = map[string][2]int{"den_treo": {12, 74}, "den_dung": {38, 84}, "bep": {8, 34}, "be_ren": {22, 78}, "lo_nung": {8, 70}, "ban_tho": {44, 60}, "bat_huong": {24, 30}, "den_long_lua": {12, 74}, "den_keo_quan": {12, 74}, "tivi": {24, 34}}

// board turns a village pixel into a place on the 640x360 board.
func (g *Game) board(x, y float64) (int, int) {
	k, vx, vy := g.Sight()
	return int(((x-g.cam[0])*k + vx) / float64(g.Scale)), int(((y-g.cam[1])*k + vy) / float64(g.Scale))
}

func (g *Game) player(c cast, cx, cy int, shadow func(x, y, rx, ry int)) {
	v, b := g.View, c.Me
	f := c.Pose
	if f == 0 {
		f = stand(b)
	}
	if g.W.Ride != nil && b == &g.W.Me {
		g.rider(b, cx, cy, shadow)
		return
	}
	x, y := int(b.X)-cx, int(b.Y)-cy
	if c.Lying {
		h, _ := g.A.MeAs(world.Down, 0, Bare, c.Net)
		s := g.A.turned("nam."+c.Net, 1, h)
		shadow(int(b.X), int(b.Y), 17, 3)
		v.Draw(s, x-27, y-s.H+7)
		return
	}
	s, fl := g.A.MeAs(b.Dir, f, max(c.Look, g.wears(g.W.Maps[c.Map])), c.Net)
	shadow(int(b.X), int(b.Y), 8, 2)
	x, y = x+c.Off[0], y+c.Off[1]
	tool := func() {
		if c.Tool == "" {
			return
		}
		up := c.Pose == 3
		q := func(r int) gfx.Sprite { return g.A.S(fmt.Sprintf("t/%s.%d", c.Tool, r)) }
		if c.Tool == "tuoi" { // the can is tipped, not swung
			switch b.Dir {
			case world.Right:
				v.DrawEx(q(0), x+6, y-22, true, 255)
			case world.Left:
				v.Draw(q(0), x-22, y-22)
			case world.Up:
			default:
				v.Draw(q(0), x-8, y-16)
			}
			return
		}
		switch {
		case up && b.Dir == world.Left:
			v.DrawEx(q(0), x-20, y-46, true, 255)
		case up:
			v.Draw(q(0), x+2, y-48)
		case b.Dir == world.Right:
			v.Draw(q(1), x+7, y-22)
		case b.Dir == world.Left:
			v.DrawEx(q(1), x-23, y-22, true, 255)
		case b.Dir == world.Up:
			v.Draw(q(0), x-2, y-46)
		default:
			v.Draw(q(1), x-6, y-12)
		}
	}
	if b.Dir == world.Up {
		tool()
	}
	v.DrawEx(s, x-15, y-40, fl, 255)
	if b.Dir != world.Up {
		tool()
	}
	if c.Lift.Ok() {
		v.Draw(c.Lift, x-c.Lift.W/2, y-42-c.Lift.H)
	}
}

// water lets the waves shine. The ground pictures draw them in four families, and every pixel of a wave tells its family in
// the last bits of its blue, which are never set like that anywhere else (art/nen.py, art/ve_dat.py).
func (g *Game) water(m *world.Map, cx, cy int) {
	v := g.View
	for ty := max(0, cy>>4); ty <= min(m.H-1, (cy+v.H)>>4); ty++ {
		row := m.Ground[ty]
		for tx := max(0, cx>>4); tx <= min(m.W-1, (cx+v.W)>>4); tx++ {
			if row[tx] != 'w' && row[tx] != 'n' {
				continue
			}
			drift := (tx/5*7 + ty/4*3 + g.T/9) % 24
			for y := max(0, ty*16-cy); y < min(v.H, ty*16+16-cy); y++ {
				line := v.Pix[y*v.W : y*v.W+v.W]
				for x := max(0, tx*16-cx); x < min(v.W, tx*16+16-cx); x++ {
					b := line[x] >> 16 & 255
					fam := int(b&7 ^ b>>5)
					if fam == 0 {
						continue
					}
					if a := glint[(drift+fam*6)%24]; a > 0 {
						line[x] = gfx.Mix(line[x], 0xffffffff, a)
					}
				}
			}
		}
	}
}

// glint is how brightly a family of waves shines through its two seconds.
var glint = [24]uint32{40, 90, 150, 200, 220, 200, 150, 90, 40}

// ditch is the channel from the water wheel along the head of the field.
func (g *Game) ditch(cx, cy int) {
	v := g.View
	const x0, x1, y = (sim.FieldX + sim.DitchX) * 16, 760, 374
	v.Fill(x0-cx, y-cy, x1-x0, 9, gfx.RGB(0x8a5a3c))
	v.Fill(x0-cx, y-cy, x1-x0, 1, gfx.RGB(0xc89464))
	v.Fill(x0+1-cx, y+2-cy, x1-x0-2, 5, gfx.RGB(0x4ba2e2))
	v.Fill(x0+1-cx, y+2-cy, x1-x0-2, 1, gfx.RGB(0x34588c))
	if g.S.Look() == 3 {
		v.Fill(x0+1-cx, y+3-cy, x1-x0-2, 4, gfx.RGB(0xd8ecfa))
	} else {
		for x := x0 + 2; x < x1-8; x += 23 {
			k := (x*7 - g.T/2) % 23
			v.Fill(x+(k+23)%23-cx, y+4-cy, 6, 1, gfx.RGB(0xc8ecff))
		}
	}
	for _, x := range [2]int{398, 708} { // planks where the two paths cross it
		v.Fill(x-cx, y-2-cy, 32+x/700*8, 13, gfx.RGB(0x5a352c))
		for i := 0; i < 32+x/700*8-2; i += 6 {
			v.Fill(x+1+i-cx, y-1-cy, 5, 11, gfx.RGB(0xd9985e))
			v.Fill(x+1+i-cx, y-1-cy, 5, 1, gfx.RGB(0xf4cc98))
		}
	}
}

// fall is running water: strands at three speeds, a bright lip, and foam that boils and drifts at its foot.
func (g *Game) fall(f [4]int, cx, cy int) {
	v, x0, y0, w, h := g.View, f[0]-cx, f[1]-cy, f[2], f[3]
	cs := [5]gfx.Color{gfx.RGB(0x3c9cd0), gfx.RGB(0x5cbce4), gfx.RGB(0x8cd8f0), gfx.RGB(0xc8f0fa), gfx.RGB(0xffffff)}
	for i := 0; i < w; i++ {
		r := hash(i/3 + 11)
		speed, long := 2+int(r*3), 26+int(hash(i/3+77)*22)
		edge := min(i, w-1-i)
		top := int(3 * hash(i/4+5)) // the lip is not a ruler
		if edge < 4 {
			top += 4 - edge
		}
		for j := top; j < h; j++ {
			k := (j*2 - g.T*speed + int(hash(i/3)*997)) % long
			if k < 0 {
				k += long
			}
			t := 1
			switch {
			case k < 3:
				t = 4
			case k < 8:
				t = 3
			case k < 15:
				t = 2
			case k > long-6 || i%6 == 0:
				t = 0
			}
			if j-top < 3 {
				t = 3 + (i+g.T/6)%2
			}
			if edge < 2 {
				t = max(t, 2)
			}
			v.Set(x0+i, y0+j, cs[t])
		}
	}
	side := min(10, w/5)
	for i := 0; i < w+2*side; i += 3 { // foam
		a := float64(g.T)/11 + float64(i)*.7
		x, y := x0-side+i, y0+h-3+int(3*math.Sin(a)*math.Sin(float64(i)*.31))
		n := 1 + side/5 + int((.6+float64(side)*.18)*math.Abs(math.Sin(a*.6+float64(i))))
		v.Oval(x, y+2, n+2, n, cs[2], 200)
		v.Oval(x, y, n, max(1, n-1), cs[4], 235)
	}
	for i := 0; i < 3+w/12; i++ { // drops thrown up, and mist
		q := (g.T + i*23) % 60
		x := x0 + int(hash(i*7+g.T/60)*float64(w))
		y := y0 + h - 4 - int(float64(6+side)*math.Sin(float64(q)/60*math.Pi))
		v.Fill(x+q/12*(i%3-1), y, 1, 1, cs[4])
		if w > 40 {
			v.Oval(x0+w/2+int(float64(w/2)*math.Sin(float64(i)*2.1+float64(g.T)/90)), y0+h+3-q/6, 9, 4, cs[4], uint32(46-q*46/60))
		}
	}
}

// field draws a plot tile by tile.
func (g *Game) field(pl *sim.Plot, cx, cy int, add func(int, func())) {
	v, s, se := g.View, g.S, g.S.Look()
	if pl.Glass {
		se = 0
	}
	A := g.A
	mid := func(q gfx.Sprite, tx, ty, foot int) { v.Draw(q, tx*16+8-q.W/2-cx, ty*16+foot-q.H-cy) }
	for ty := max(pl.Y, cy/16); ty < min(pl.Y+pl.H, (cy+v.H)/16+3); ty++ {
		for tx := max(pl.X, cx/16-1); tx < min(pl.X+pl.W, (cx+v.W)/16+2); tx++ {
			t := pl.At(tx, ty)
			tx, ty, h := tx, ty, (tx*31+ty*17)%5
			switch t.K {
			case sim.Weed:
				mid(A.In([]string{"co1", "co2", "co1", "co1", "co2"}[h], se), tx, ty, 14)
			case sim.Stone, sim.Stump, sim.BigStump, sim.Rock, sim.Boulder:
				add(ty*16+13, g.lump(t.K, tx, ty, cx, cy))
			case sim.Branch:
				mid(A.In("canh", se), tx, ty, 13)
			case sim.Fence, sim.StoneFence, sim.CaneFence:
				n := map[uint8]string{sim.Fence: "rao", sim.StoneFence: "rao_da", sim.CaneFence: "rao_tre"}[t.K]
				add(ty*16+12, func() { mid(A.In(n, se), tx, ty, 14) })
			case sim.Sapling:
				n, f := "cay_con", 10
				if t.Age < 4 {
					n = "mam_cay"
				}
				q := A.In(n, se)
				if t.Grown() {
					q = A.In("cay_an_qua", se)
					if t.Ripe {
						q = A.S("v/qua_" + t.Crop)
					}
				}
				add(ty*16+f, func() { v.Oval(tx*16+8-cx, ty*16+f+2-cy, q.W/3, 4, night, 62); mid(q, tx, ty, f+4) })
			case sim.Tilled:
				wet, m := 0, 0
				if t.Wet {
					wet = 1
				}
				for i, d := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} { // the furrows run on into the next tile
					if n := pl.At(tx+d[0], ty+d[1]); n != nil && n.K == sim.Tilled {
						m |= 1 << i
					}
				}
				v.Draw(A.Soil[wet][h%3][m], tx*16-cx, ty*16-cy)
				if t.Fert > 0 && t.Crop == "" {
					for i := 0; i < int(t.Fert)*3; i++ {
						v.Fill(tx*16+3+(i*5+h)%11-cx, ty*16+3+(i*7)%10-cy, 2, 1, gfx.RGB(0x4a2f24))
					}
				}
				if t.Crop == "" {
					break
				}
				var q gfx.Sprite
				switch st := s.Stage(t); {
				case t.Dead:
					q = A.S("c/heo")
				case st >= 3:
					q = A.S(fmt.Sprintf("c/%s.%d", t.Crop, st))
				default:
					q = A.S(fmt.Sprintf("c/%d", st))
				}
				foot := 14
				if q.H <= 16 {
					foot = 8 + (q.H+1)/2
				}
				if q.H <= 16 {
					mid(q, tx, ty, foot)
				} else {
					add(ty*16+13, func() { mid(q, tx, ty, foot) })
				}
				if t.Bug && !t.Dead {
					add(ty*16+14, func() {
						i := (g.T/(14+h) + h) % 8
						v.Draw(A.S("c/sau"+string(rune('0'+i%2))), tx*16+1+min(i, 8-i)/2-cx, ty*16+3+h-cy)
					})
				}
			}
		}
	}
}

// lump draws a stump or a rock on its tile, on the farm as in the woods.
func (g *Game) lump(k uint8, tx, ty, cx, cy int) func() {
	se := g.S.Look()
	q, foot, w := g.A.In("da", se), 13, 7
	switch k {
	case sim.Stone:
		if (tx*31+ty*17)%5 < 2 {
			q = g.A.In("danho", se)
		}
	case sim.Stump:
		q, foot, w = g.A.In("gocay", se), 15, 8
	case sim.BigStump:
		q, foot, w = g.A.Big("gocay", g.A.S("v/gocay")), 17, 13
	case sim.Rock:
		q, foot, w = g.A.In("da_to1", se), 16, 14
	case sim.Boulder:
		q, foot, w = g.A.In("da_to0", se), 17, 19
	}
	return func() {
		g.View.Oval(tx*16+8-cx, ty*16+13-cy, w, 2+w/6, night, 60)
		g.View.Draw(q, tx*16+8-q.W/2-cx, ty*16+foot-q.H-cy)
	}
}

// itemOf is a shortcut used all over the menus.
func (g *Game) itemOf(st sim.Stack) *data.Item { return g.S.Item(st.ID) }
