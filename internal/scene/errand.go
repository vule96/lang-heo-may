package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// errand is a run to a place picked on the painted map, from one map to the next.
type errand struct {
	place string
	at    string // the map of the present leg
	tries int    // ways looked for on it: people who stand in the way are gone round
}

// fronts are the places under the open sky where such a run ends, for names that are no room to walk into.
var fronts = map[string][2]string{"Suối nóng": {"nui", "suoi_nong"}, "Hồ Gương": {"nui", "ho"}, "Đình làng": {"lang_giua", "@dinh_lang"}, "Nông trại": {"nong_trai", "@nha_minh"},
	"Đồi chè": {"doi_che", "san_che"}, "Rừng": {"rung", "suoi"}, "Bến thuyền": {"ben_thuyen", "ghe1"},
	"Xóm Trên": {"xom_tren", "nga_ba"}, "Xóm Nghề": {"xom_nghe", "bang_tin"}, "Làng Giữa": {"lang_giua", "nga_tu"}}

// goal is where a run ends: the map, and the point on it unless it goes in by the door.
func (g *Game) goal(place string) (m string, at world.Pt, in bool) {
	if f, ok := fronts[place]; ok {
		if f[1][0] == '@' {
			return f[0], g.doorstep(f[0], f[1][1:]), false
		}
		q := g.W.Maps[f[0]].Places[f[1]]
		return f[0], world.Pt{X: q.X, Y: q.Y}, false
	}
	m = placeOf[place]
	if g.locked(m) == "" || g.S.Story(m) != nil || g.W.Me.Map == m {
		return m, at, true
	}
	for id, o := range g.W.Maps { // shut: he waits before it
		if o.Outdoor {
			if at = g.doorstep(id, m); at.Y > 0 {
				return id, at, false
			}
		}
	}
	return m, at, true
}

func (g *Game) doorstep(m, to string) (at world.Pt) {
	for _, d := range g.W.Maps[m].Doors {
		if d.To == to && !d.Edge {
			at = world.Pt{X: float64(d.X + d.W/2), Y: float64(d.Y + d.H + 12)}
		}
	}
	return at
}

func (c *calendar) icon(g *Game) (s gfx.Sprite) {
	if ic := placeIcon[c.place]; ic != "" {
		s = g.A.S("u/" + ic)
	}
	return s
}

// leave starts the run to the chosen place, or says why not.
func (c *calendar) leave(g *Game) {
	p, _ := g.stack[0].(*play)
	m, at, in := g.goal(c.place)
	b, why := g.W.Me, ""
	switch {
	case p == nil:
		return
	case g.inMine():
		why = "Đang ở dưới hầm. Lên khỏi mỏ rồi hẵng đi."
	case b.Map == m && (in || math.Hypot(at.X-b.X, at.Y-b.Y) < 24):
		why = "Mình đang ở đây rồi."
	case b.Map != m && g.W.Route(b.Map, m) == nil:
		why = "Từ đây chưa có đường chạy tới đó."
	}
	if why != "" {
		g.Snd.Play("sai")
		g.Note(why, c.icon(g))
		return
	}
	g.Snd.Play("dong_y")
	g.Pop()
	p.trip, p.way, p.after = errand{place: c.place}, nil, nil
	if why = g.locked(placeOf[c.place]); why != "" && !in && fronts[c.place][0] == "" {
		g.Note(why, c.icon(g))
	}
}

// travel finds the next stretch of the run whenever the last one is done.
func (p *play) travel(g *Game, m *world.Map) {
	t := &p.trip
	if t.place == "" || len(p.way) > 0 {
		return
	}
	if t.at != m.ID {
		t.at, t.tries = m.ID, 0
	}
	to, at, in := g.goal(t.place)
	if m.ID == to && in {
		*t = errand{}
		return
	}
	b := &g.W.Me
	if t.tries++; t.tries > 30 {
		*t = errand{}
		g.Note("Đường bị chắn, không chạy tiếp được.", g.A.S("u/n_nha"))
		return
	}
	if m.ID == to {
		if math.Hypot(at.X-b.X, at.Y-b.Y) < 14 {
			*t = errand{}
			return
		}
		p.way, p.after = g.W.Way(at.X, at.Y), func() { p.trip = errand{} }
		return
	}
	r := g.W.Route(m.ID, to)
	if len(r) == 0 {
		t.tries = 30
		return
	}
	for i := range m.Doors {
		d := &m.Doors[i]
		if g.W.Real(d.To) != r[0] {
			continue
		}
		x, y := float64(d.X+d.W/2), float64(d.Y+d.H/2)
		if p.way = g.W.Way(x, y); p.way == nil {
			continue
		}
		if n := len(p.way); !m.Free(x, y) && n > 1 {
			p.way = p.way[:n-1]
		}
		p.after = func() {
			if m.DoorAt(b.X, b.Y) == d {
				p.door(g, d)
			}
		}
		return
	}
}
