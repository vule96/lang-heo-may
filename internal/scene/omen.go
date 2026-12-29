package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"strconv"
	"strings"
)

// prop is a picture that a scene has put on the stage; x, y = the middle of its foot.
type prop struct {
	name       string
	s          gfx.Sprite
	x, y       float64
	flat, mist bool
}

// now is the picture at this moment: fires flicker.
func (p *prop) now(g *Game) gfx.Sprite {
	if n := moving[p.name]; n > 0 {
		return g.A.In(p.name+string(rune('0'+g.T/9%n)), 0)
	}
	return p.s
}

// deed runs the commands of what happens out of the blue; false = it is not one of them.
func (c *cut) deed(g *Game, cmd, rest string, a []string) bool {
	s := g.S
	num := func(i int) int {
		if i < len(a) {
			n, _ := strconv.Atoi(a[i])
			return n
		}
		return 0
	}
	switch cmd {
	case "vat":
		q, n := g.place(c.mapID, a[1:])
		p := prop{name: a[0], s: g.picture(a[0]), x: q.X, y: q.Y}
		if a[0] == "$lac" && c.lost != nil {
			p.s = g.lying(c.lost)
		}
		for _, w := range a[1+n:] {
			p.flat, p.mist = p.flat || w == "phang", p.mist || w == "mo"
		}
		c.props = append(c.props, p)
	case "vat_het":
		c.props = nil
	case "lam":
		if n := s.Do(a[0], a[1:]...); n != "" {
			g.Note(n, gfx.Sprite{})
		}
		if s.Lost != nil {
			c.lost = s.Lost
		}
		g.W.Refresh()
	case "so":
		key, text, _ := strings.Cut(rest, " ")
		s.Write(key, g.Fill(nil, c.fill(g, text)))
	case "suc":
		s.Heal(num(0), 0)
	case "phut":
		s.Min = min(s.Min+float64(num(0)), 25*60+40)
	case "sau":
		s.After(num(0), a[1])
	case "neu_hop":
		if when, label, ok := strings.Cut(rest, " > "); ok && s.Fits(strings.Fields(when)...) {
			c.skip("nhan " + label)
		}
	default:
		return false
	}
	return true
}

// checkDeed is what CheckCuts wants to know about such a command.
func (g *Game) checkDeed(cmd, rest string, a []string, m string) (known bool, e string) {
	switch cmd {
	case "anh":
		if a[0] != "het" && g.A.Films[a[0]][0] == 0 {
			return true, "no such still"
		}
		for _, w := range a[1:] {
			if _, ok := two(w); !ok && strings.Trim(w, "0123456789") != "" {
				return true, "anh name x,y x,y frames"
			}
		}
	case "may":
		if _, ok := two(a[0]); ok && strings.Contains(a[0], ",") && !strings.Contains(a[0], "+") {
			break
		}
		if _, n := g.place(m, a); n == 0 && m != "hoi" {
			return true, "no such place in " + m
		}
	case "theo", "khep":
		if len(a) > 0 && a[0] != "het" && a[0] != "ta" && g.DB.People[a[0]] == nil {
			return true, "no person"
		}
	case "gan", "vua", "xa", "mo", "loe", "ten":
	case "vat":
		if _, n := g.place(m, a[1:]); n == 0 && (m != "hoi" || !strings.HasPrefix(a[1], "hoi_giua+")) {
			return true, "no such place in " + m
		}
		if a[0] != "$lac" && g.picture(a[0]).W == 0 {
			return true, "no picture"
		}
	case "lam":
		if !sim.Can(a[0]) {
			return true, "nobody knows how to do that"
		}
	case "so":
		if len(a) < 3 || !strings.Contains(a[0], ".") {
			return true, "so event.how words"
		}
	case "neu_hop":
		if !strings.Contains(rest, " > ") {
			return true, "neu_hop words > label"
		}
	case "chon":
		_, costs := choices(rest)
		if !slices.ContainsFunc(costs, func(l []string) bool { return len(l) == 0 }) {
			return true, "whoever has nothing cannot answer"
		}
		for _, l := range costs {
			for _, k := range l {
				k, _, _ = strings.Cut(k, ":")
				if k != "tien" && k != "suc" && k != "can" && g.DB.Items[k] == nil {
					return true, "no item " + k
				}
			}
		}
	case "vat_het", "suc", "phut", "sau":
	default:
		return false, ""
	}
	return true, ""
}

// picture finds a picture for the stage: something of the village, or with its full name.
func (g *Game) picture(n string) gfx.Sprite {
	if n, ok := strings.CutSuffix(n, "*2"); ok { // twice as large as life
		return g.A.Twice(g.picture(n))
	}
	if strings.Contains(n, "/") {
		return g.A.S(n)
	}
	s := g.A.In(n, g.S.Look())
	if s.W == 0 && moving[n] > 0 {
		s = g.A.In(n+"0", 0)
	}
	return s
}

// lying is an animal of the farm, seen from the side.
func (g *Game) lying(b *sim.Beast) gfx.Sprite { return g.portrait(g.S.Of(b), b.Coat, !g.S.Grown(b)) }

// fillOmen puts what the event is about into a sentence.
func (c *cut) fillOmen(g *Game, s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	var l []string
	if t := g.S.Trends; len(t) > 0 {
		l = append(l, "{mon_gia}", data.Lower(g.DB.Items[t[len(t)-1].Item].Name))
	}
	l = append(l, "{bia}", g.S.Legend(false), "{lung}", g.S.Legend(true))
	if b := g.S.Bulk; b != nil {
		l = append(l, "{mon_dat}", data.Lower(g.DB.Items[b.Item].Name), "{so_dat}", fmt.Sprint(b.Left), "{han_dat}", dateOf(b.Till))
	}
	if c.lost != nil {
		l = append(l, "{con_lac}", c.lost.Name)
	}
	for _, k := range []string{"cho", "meo"} {
		if b := g.S.Pet(k); b != nil {
			l = append(l, "{"+k+"}", b.Name)
		}
	}
	return strings.NewReplacer(l...).Replace(s)
}

// dateOf writes a day of the farm as "12 mùa thu".
func dateOf(day int) string {
	return fmt.Sprintf("%d mùa %s", day%sim.DaysInSeason+1, data.Seasons[day/sim.DaysInSeason%4])
}

// ask offers the answers of a scene. Whoever skips the scene is still asked: his answer matters.
func (c *cut) ask(g *Game, rest string) {
	c.block = true
	o, costs := choices(rest)
	for i := range o {
		o[i] = c.fill(g, o[i])
	}
	who, text := g.lastWho, "…"
	if c.last != "" {
		text = c.fill(g, c.last)
	}
	var again func()
	again = func() {
		g.Ask(who, "", text, o, func(i int) {
			if why := g.lacks(costs[i]); why != "" {
				g.Snd.Play("sai")
				g.Tell(why, again)
				return
			}
			g.spend(costs[i])
			c.pick = i + 1
			c.skip(fmt.Sprintf("=%d", c.pick))
		})
	}
	again()
}

// choices splits "A | B ?go:30 ?suc:20" into what is shown and what each costs.
func choices(s string) (o []string, costs [][]string) {
	for _, q := range strings.Split(s, "|") {
		w := strings.Split(q, " ?")
		o = append(o, strings.TrimSpace(w[0]))
		var l []string
		for _, k := range w[1:] {
			l = append(l, strings.TrimSpace(k))
		}
		costs = append(costs, l)
	}
	return o, costs
}

// lacks says what is missing for an answer, "" when he can afford it.
func (g *Game) lacks(cost []string) string {
	for _, c := range cost {
		k, v, _ := strings.Cut(c, ":")
		n, _ := strconv.Atoi(v)
		switch k {
		case "can":
			if when, why, _ := strings.Cut(v, "="); !g.S.Fits(when) {
				return why
			}
		case "tien":
			if g.S.Money < n {
				return fmt.Sprintf("Cần %s xu, mà trong túi chỉ có %s.", Xu(n), Xu(g.S.Money))
			}
		case "suc":
			if g.S.Stam < n {
				return "Người rã rời thế này thì làm không nổi. Phải chọn cách khác."
			}
		case "co_kho": // it lies in the barn, not in the bag
			if g.S.Fodder < n {
				return fmt.Sprintf("Cần %d bó cỏ khô, mà trong kho chỉ còn %d.", n, g.S.Fodder)
			}
		default:
			if have := g.S.Stock(k); have < n {
				return fmt.Sprintf("Cần %d %s, mà trong túi với trong rương chỉ có %d.", n, data.Lower(g.DB.Items[k].Name), have)
			}
		}
	}
	return ""
}

func (g *Game) spend(cost []string) {
	for _, c := range cost {
		k, v, _ := strings.Cut(c, ":")
		n, _ := strconv.Atoi(v)
		switch k {
		case "can":
		case "tien":
			g.S.Money -= n
			g.Snd.Play("tien")
		case "suc":
			g.S.Heal(-n, n/3)
		case "co_kho":
			g.S.Fodder -= n
		default:
			g.S.Draw(k, n)
		}
	}
}

// omen begins what waits in this place, if something does.
func (g *Game) omen() bool {
	o := g.S.Waiting()
	if o == nil || o.Map != g.W.Me.Map {
		return false
	}
	g.S.Begin(o)
	g.hail(func() { g.CutWith(o.ID, nil, func() { g.Fade(func() { g.W.Shift() }) }) })
	return true
}

// rumour tells once a day where something is going on.
func (g *Game) rumour() bool {
	o := g.S.Waiting()
	if o == nil || o.Hint == "" || g.rumoured == g.S.Day+1 || o.Map == g.W.Me.Map || !g.W.Maps[g.W.Me.Map].Outdoor {
		return false
	}
	g.rumoured = g.S.Day + 1
	g.Snd.Play("bong")
	g.Tell(o.Hint, nil)
	return true
}

// bell is the temple's, which hangs there again: at seven and at six in the evening it is heard in the whole valley.
func (g *Game) bell(m *world.Map) {
	t := g.S.Clock()
	if t != 7*60 && t != 18*60 || g.rang == t || g.S.Count["chuong_den"] == 0 {
		return
	}
	g.rang = t
	g.Snd.Play("chuong_dinh" + map[bool]string{false: "_xa"}[m.ID == "lang_giua"])
}

// sky draws the i-th bit of something larger than petals. t = frames since it began; a, b, k = its own luck.
func (c *cut) sky(g *Game, i, t int, a, b, k float64, fade uint32) {
	v := g.View
	ft := float64(t)
	switch c.bits {
	case "mua_da":
		fall := 26 + int(b*14)
		q := (t + int(a*97)) % (fall + 16)
		x, y := int(k*float64(v.W)), int(a*float64(v.H))
		if q < fall {
			y -= (fall - q) * 7
		} else { // it hops
			y -= int(9 * math.Sin(float64(q-fall)*math.Pi/16))
			x += q - fall
		}
		v.Shade(x, y, 3, 3, gfx.RGB(0xffffff), fade)
		v.Shade(x+1, y+2, 2, 1, gfx.RGB(0xa8c8e8), fade)
	case "suong":
		if i == 0 { // everything is white, and thaws
			v.Shade(0, 0, v.W, v.H, gfx.RGB(0xf4fbff), uint32(max(0, 130-ft*.5)))
		}
		if s := math.Sin(ft/14 + float64(i)*1.7); s > .3 {
			x, y := int(a*float64(v.W)), int(b*float64(v.H))
			v.Shade(x-1, y, 3, 1, gfx.RGB(0xffffff), uint32(s*200)*fade/255)
			v.Shade(x, y-1, 1, 3, gfx.RGB(0xffffff), uint32(s*200)*fade/255)
		}
	case "chim":
		x := int(a*float64(v.W)*1.6) - v.W/2 + int(ft*(1.5+b))
		y := int(k*float64(v.H)) + int(14*math.Sin(ft/30+float64(i))) - 40 + t/3
		up := (t/5+i)%2 == 0
		v.Oval(x, y+34, 4, 2, night, 50)
		for d := 1; d < 5; d++ {
			h := d / 2
			if up {
				h = -h
			}
			v.Shade(x-d, y+h, 1, 2, gfx.RGB(0x3c2c48), fade)
			v.Shade(x+d, y+h, 1, 2, gfx.RGB(0x3c2c48), fade)
		}
		v.Shade(x-1, y, 2, 3, gfx.RGB(0x5a4668), fade)
	case "buom":
		x := int(a*float64(v.W) + 30*math.Sin(ft/40+float64(i)*2))
		y := int(b*float64(v.H)+float64(v.H)*.4) - int(ft*(.5+k*.5)) + int(6*math.Sin(ft/9+float64(i)))
		w := 1 + (t/6+i)%3
		cs := [4]uint32{0xffffff, 0xfff0a8, 0xf8b0d0, 0xa8d8ff}
		v.Shade(x-w, y, w, 3, gfx.RGB(cs[i%4]), fade)
		v.Shade(x+1, y, w, 3, gfx.RGB(cs[i%4]), fade)
		v.Shade(x, y, 1, 4, gfx.RGB(0x40283c), fade)
	case "khoi":
		q := math.Mod(ft*(.7+b*.6)+a*150, 150)
		x, y := c.middle(g)
		x += int((k-.5)*70 + q*.35*math.Sin(float64(i)+ft/50))
		y -= 40 + int(q)
		r := 3 + int(q/12)
		v.Oval(x, y, r, r, gfx.RGB([2]uint32{0x4a4050, 0x6a6070}[i%2]), uint32(max(0, 120-q*.8))*fade/255)
	case "sao_bang":
		if i > 26 {
			return
		}
		q := (t + int(a*170)) % 170
		if q > 34 {
			return
		}
		x, y := int(b*float64(v.W)*1.4)-q*7, int(k*float64(v.H)*.7)-20+q*4
		for j := range 16 {
			v.Shade(x+j*3, y-j*7/4, 2, 1, gfx.RGB(0xfff8d8), uint32(230-j*14)*fade/255)
		}
		v.Shade(x-1, y-1, 3, 3, gfx.RGB(0xffffff), fade)
	}
}

// rainbow spans two bows over the picture, the outer one fainter and with its colours the other way round.
func (c *cut) rainbow(g *Game, fade uint32) {
	v := g.View
	cols := [6]uint32{0xb088e0, 0x6ab0f0, 0x88d878, 0xfff080, 0xf8b060, 0xf06a6a}
	wide := max(2, float64(v.H)/90)
	for y := range v.H {
		for x := range v.W {
			dx, dy := float64(x-v.W/2)*.8, float64(v.H+v.H/6-y)
			r := math.Hypot(dx, dy) - float64(v.H)*.84
			for bow := range 2 {
				if k := int(math.Floor((r - float64(bow*v.H)*.2) / wide)); k >= 0 && k < 6 {
					if bow == 1 {
						k = 5 - k
					}
					v.Shade(x, y, 1, 1, gfx.RGB(cols[k]), uint32(150-bow*78)*fade/255)
				}
			}
		}
	}
}
