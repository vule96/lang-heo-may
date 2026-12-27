package world

import (
	"heomay/internal/data"
	"heomay/internal/sim"
)

// lot is a piece of ground outside the farm where a house goes up during the game. The spot is its doorstep, which has the
// name of the building everywhere: in the map, in the list of works and as the room behind the door.
type lot struct {
	m, id      string
	w, h, door int // of the picture; door = middle of the doorway from its left edge
}

var lots = []lot{
	{"lang_giua", "nha_khach", 116, 86, 58},
	{"nui", "nghi_nui", 96, 86, 40},
	{"ben_thuyen", "nghi_bien", 96, 88, 48},
	{"doi_che", "nghi_che", 96, 86, 48},
}

// Stands tells whether such a house has been built: the guest house comes with the village hall.
func (w *World) Stands(id string) bool {
	if id == "nha_khach" {
		return w.S.Stands("dinh")
	}
	return w.S.Count["xay:"+id] > 0
}

// The bridge to the mulberry fields: planks from bank to bank.
var bridge = Box{905, 556, 152, 50}

// raiseTown puts up what the village and the carpenters have built outside the farm.
func (w *World) raiseTown() {
	s := w.S
	for _, id := range []string{"lang_giua", "nui", "ben_thuyen", "doi_che", "xom_nghe", "xom_tren"} {
		m := w.Maps[id]
		m.Stalls, m.Decks, m.Doors = nil, nil, m.Doors[:len(m.Map.Doors)]
	}
	w.stalls()
	for _, l := range lots {
		m := w.Maps[l.m]
		q := m.Places[l.id]
		x, y := int(q.X), int(q.Y)
		if !w.Stands(l.id) {
			continue
		}
		left := x - l.door
		m.Stalls = append(m.Stalls, Stall{Thing{"@" + l.id, left, y - l.h, false}, Box{left + 4, y - 46, l.door - 12, 41}}, Stall{Box: Box{x + 8, y - 46, l.w - l.door - 12, 41}}, Stall{Box: Box{x - 8, y - 46, 16, 28}})
		m.Doors = append(m.Doors, Door{x - 8, y - 16, 16, 9, l.id, "cua", false})
	}
	m := w.Maps["xom_nghe"]
	name := "cau_gay"
	if s.Stands("cau") {
		name = "cau_moi"
		m.Decks = append(m.Decks, bridge)
	}
	m.Stalls = append(m.Stalls, Stall{Thing: Thing{name, bridge[0], bridge[1] - 6, true}})
	if s.Flood() {
		m.Stalls = append(m.Stalls, Stall{Thing{"lu", river[0] - 36, river[1], true}, river})
	}
	if id := w.worksite(); id != "" {
		w.scaffold(siteOf(id))
	}
	sign := func(on, id string, x, y int) { // a board on a post tells that something is wanted here
		if !s.Stands(id) {
			w.Maps[on].Stalls = append(w.Maps[on].Stalls, Stall{Thing{"bien_duong", x, y, false}, Box{x + 6, y + 18, 5, 5}})
		}
	}
	sign("xom_nghe", "cau", 872, 612)
	sign("lang_giua", "dinh", 556, 178)
	sign("ben_thuyen", "ben", 664, 612)
	if s.Stands("ben") {
		w.Maps["ben_thuyen"].Stalls = append(w.Maps["ben_thuyen"].Stalls, Stall{Thing: Thing{"thuyen_do", 704, 604, false}})
	}
	if s.Public == nil && !s.Stands("dinh") {
		w.Maps["lang_giua"].Stalls = append(w.Maps["lang_giua"].Stalls, Stall{Thing: Thing{"nen_mong", 489, 144, true}})
	}
}

// worksite is what the carpenters are at: the player's order first, then the village's.
func (w *World) worksite() string {
	switch {
	case w.S.Job != nil:
		return w.S.Job.ID
	case w.S.Public != nil:
		return w.S.Public.ID
	}
	return ""
}

// scaffold shows a building site and the two places where the men work.
func (w *World) scaffold(q site) {
	m := w.Maps[q.m]
	for _, t := range q.things {
		st := Stall{Thing: t}
		switch t.Name {
		case "dong_go":
			st.Box = Box{t.X + 2, t.Y + 14, 40, 11}
		case "ngua_go":
			st.Box = Box{t.X + 2, t.Y + 12, 28, 9}
		}
		m.Stalls = append(m.Stalls, st)
	}
	m.Places["xay1"], m.Places["xay2"] = q.at[0], q.at[1]
}

// The market morning of the player: Saturdays from seven to noon.
const MarketFrom, MarketTo = 7 * 60, 12 * 60

// Market tells whether today is a market day: a feast in the square leaves no room for it.
func (w *World) Market() bool {
	f := w.S.Feast()
	return w.S.Weekday() == 5 && !w.S.Storm() && !w.S.Wet() && (f == nil || f.Map != "lang_giua")
}

// stalls puts up what stands in the square today only.
func (w *World) stalls() {
	m := w.Maps["lang_giua"]
	if w.S.Weekday() == 6 && !w.S.Storm() { // the pedlar's stand, left of where he waits
		s := m.Places["xa"]
		x, y := int(s.X)-46, int(s.Y)+4
		m.Stalls = append(m.Stalls, Stall{Thing{"sap_vai", x - 29, y - 54, false}, Box{x - 28, y - 14, 56, 14}})
	}
	if w.Market() { // three stands of the neighbours, and an empty one for whoever has something to sell
		s := m.Places["sap_minh"]
		for i, name := range [4]string{"sap_rau", "sap_banh", "sap_trong", "sap_ca"} {
			x, y := int(s.X)-136+i*68, int(s.Y)+9
			m.Stalls = append(m.Stalls, Stall{Thing{name, x - 29, y - 54, false}, Box{x - 28, y - 7, 56, 7}})
		}
	}
}

// Real turns the name of the player's house or barn in a door or a timetable into the one that stands there by now.
func (w *World) Real(m string) string {
	switch m {
	case "nha_minh", data.Hearth:
		return w.S.House()
	case "chuong_ga", "chuong_bo":
		return w.S.Barn(m)
	}
	return m
}

// indoors is the day of the player's family when a storm keeps everybody in; ok = false for people of other houses.
func (w *World) indoors(p *data.Person) ([]data.Stop, bool) {
	if p.Kind == "con" {
		spot := "con"
		if w.S.Wife != nil && w.S.AtHome() && p.ID == "con1" {
			spot = "tivi"
		}
		return []data.Stop{{Min: 0, Map: w.S.House(), Spot: spot}}, true
	}
	if w.S.AtHome() && w.S.Wife.ID == p.ID {
		return []data.Stop{{Min: 0, Map: w.S.House(), Spot: "bep_vo"}}, true
	}
	return nil, false
}

// kids are the days of a child that runs about by itself: fine weather, and bad.
var kids = [2][]data.Stop{
	{{Min: 6 * 60, Map: data.Hearth, Spot: "con"}, {Min: 8 * 60, Map: yard, Spot: "san3"}, {Min: 9*60 + 30, Map: "lang_giua", Spot: "cho_choi1"}, {Min: 11*60 + 30, Map: data.Hearth, Spot: "tivi"}, {Min: 14 * 60, Map: yard, Spot: "san3"}, {Min: 16 * 60, Map: yard, Spot: "san2"}, {Min: 17*60 + 30, Map: data.Hearth, Spot: "con"}},
	{{Min: 6 * 60, Map: data.Hearth, Spot: "con"}, {Min: 10 * 60, Map: data.Hearth, Spot: "tivi"}, {Min: 16 * 60, Map: data.Hearth, Spot: "con"}},
}

// children brings the player's children into the world: one that lies in its cradle is furniture, the others are people.
func (w *World) children() {
	n := len(w.DB.Folk)
	for _, id := range []string{"nha_minh", "nha_minh2", "nha_minh3", "nha_minh4"} {
		w.Maps[id].Stalls = nil
	}
	if q, ok := w.Maps[w.S.House()].Places["noi"]; ok && w.S.Baby() != nil {
		x, y := int(q.X), int(q.Y)
		w.Maps[w.S.House()].Stalls = []Stall{{Thing{"noi_em_be", x - 13, y - 19, false}, Box{x - 12, y - 7, 25, 7}}}
	}
	w.Folk, w.days = w.Folk[:n], w.days[:n]
	for i, k := range w.S.Kids {
		g := w.S.Growth(k)
		p := w.S.KidPerson(i)
		if delete(w.ByID, p.ID); g == sim.Cradle {
			continue
		}
		p.Index = len(w.Folk)
		a := &Actor{P: p, Speed: [4]float64{0, .35, .6, 1.3}[g]}
		switch g {
		case sim.Crawls, sim.Totters:
			p.Plans = []data.Plan{{Stops: kids[1]}}
		default:
			p.Plans = []data.Plan{{Stops: kids[0]}, {When: []string{"mua"}, Stops: kids[1]}, {When: []string{"dong"}, Stops: kids[1]}}
		}
		w.Folk, w.days = append(w.Folk, a), append(w.days, nil)
		w.ByID[p.ID] = a
	}
}

// Abed tells whether one of the family is asleep: the children from half past eight, their mother from ten.
func (w *World) Abed(a *Actor) bool {
	if a.Go || a.Map != w.S.House() {
		return false
	}
	c := w.S.Clock()
	if a.P.Kind == "con" {
		return c >= 20*60+30 || c < 6*60
	}
	return w.S.AtHome() && w.S.Wife.ID == a.P.ID && (c >= 22*60 || c < 6*60)
}

// crew sends the hired little folk about the field: they walk straight through the rows, being no higher than the leaves.
func (w *World) crew() {
	c := w.S.Clock()
	for _, h := range w.S.Crew {
		a := w.ByID[h.ID]
		if a == nil || w.S.Working(h.ID) == nil {
			continue
		}
		if a.Hand = h; c < sim.CrewFrom || c >= sim.CrewTo || w.S.Storm() {
			a.Away, a.Go = true, false
			continue
		}
		x, y := 254+float64(a.P.Index%9)*15, 334. // on the grass above the field when there is nothing left to do
		switch {
		case h.Rest:
		case h.Job == "chan":
			b := w.S.Beast(h.Y)
			q := w.Maps[yard].Places["chuong_bo"]
			if b != nil && w.S.Of(b).House == "chuong_ga" {
				q = w.Maps[yard].Places["chuong_ga"]
			}
			x, y = q.X+float64(a.P.Index%9)*14-50, q.Y+16
		case h.X > 0:
			x, y = float64(h.X*16+8), float64(h.Y*16+15)
		}
		if a.Away || a.Map != yard {
			a.Away, a.Map, a.X, a.Y, a.path, a.think = false, yard, x, y, nil, false
		}
		if a.Face > 0 {
			a.Face--
			a.Go = false
			continue
		}
		dx, dy := x-a.X, y-a.Y
		const sp = 1.6
		a.Go = abs2(dx) > sp || abs2(dy) > sp
		if !a.Go {
			a.Dir = Down
			continue
		}
		a.Walk += sp
		if abs2(dx) > sp {
			a.X += sp * sign(dx)
			a.Dir = Left
			if dx > 0 {
				a.Dir = Right
			}
		} else {
			a.Y += sp * sign(dy)
			a.Dir = Up
			if dy > 0 {
				a.Dir = Down
			}
		}
	}
}

func abs2(v float64) float64 { return max(v, -v) }

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// Refresh looks again at what may have changed during a scene: closed bridges, animals that came or went.
func (w *World) Refresh() {
	clear(w.routes)
	w.raise()
	w.raiseTown()
	w.gather()
	w.muster()
}

// flooded marks the way over the river while the water has taken the bridge.
func (w *World) flooded(a, b string) bool {
	return w.S.Flood() && (a == "xom_nghe" && b == "lang_giua" || a == "lang_giua" && b == "xom_nghe")
}

// river lies where the bridge between the two villages was.
var river = Box{934, 266, 92, 64}
