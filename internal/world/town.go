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
	for _, id := range []string{"lang_giua", "nui", "ben_thuyen", "doi_che", "xom_nghe"} {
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
	if q := m.Places["cau_gay"]; !s.Stands("cau") {
		m.Stalls = append(m.Stalls, Stall{Thing: Thing{"cau_gay", int(q.X), int(q.Y), true}})
	} else {
		m.Stalls = append(m.Stalls, Stall{Thing: Thing{"cau_moi", bridge[0], bridge[1] - 6, true}})
		m.Decks = append(m.Decks, bridge)
	}
	if id := w.worksite(); id != "" {
		w.scaffold(siteOf(id))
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

// Market tells whether today is a market day.
func (w *World) Market() bool { return w.S.Weekday() == 5 && !w.S.Storm() && !w.S.Wet() }

// stalls puts up what stands in the square today only.
func (w *World) stalls() {
	m := w.Maps["lang_giua"]
	if w.S.Weekday() == 6 && !w.S.Storm() { // the pedlar's stand, left of where he waits
		s := m.Places["xa"]
		x, y := int(s.X)-46, int(s.Y)+4
		m.Stalls = append(m.Stalls, Stall{Thing{"sap_vai", x - 29, y - 54, false}, Box{x - 28, y - 14, 56, 14}})
	}
	if w.Market() { // three stands of the neighbours, and an empty one for whoever has something to sell
		for spot, name := range map[string]string{"sap1": "sap_rau", "sap2": "sap_banh", "sap3": "sap_ca", "sap_minh": "sap_trong"} {
			s := m.Places[spot]
			x, y := int(s.X), int(s.Y)+9
			m.Stalls = append(m.Stalls, Stall{Thing{name, x - 29, y - 54, false}, Box{x - 28, y - 7, 56, 7}})
		}
	}
}

// real turns the name of the player's house in a door or a timetable into the house he lives in.
func (w *World) real(m string) string {
	if m == "nha_minh" || m == data.Hearth {
		return w.S.House()
	}
	return m
}

// indoors is the day of the player's family when a storm keeps everybody in; ok = false for people of other houses.
func (w *World) indoors(p *data.Person) ([]data.Stop, bool) {
	if p.Kind == "con" {
		spot := "con"
		if w.S.Wife != nil && w.S.AtHome() && p.ID == "con2" {
			spot = "tivi"
		}
		return []data.Stop{{Min: 0, Map: w.S.House(), Spot: spot}}, true
	}
	if w.S.AtHome() && w.S.Wife.ID == p.ID {
		return []data.Stop{{Min: 0, Map: w.S.House(), Spot: "bep"}}, true
	}
	return nil, false
}

// kids are the days of a child that runs about by itself: fine weather, and bad.
var kids = [2][]data.Stop{
	{{Min: 6 * 60, Map: data.Hearth, Spot: "con"}, {Min: 8 * 60, Map: yard, Spot: "gieng"}, {Min: 9*60 + 30, Map: "lang_giua", Spot: "cho_choi1"}, {Min: 11*60 + 30, Map: data.Hearth, Spot: "tivi"}, {Min: 14 * 60, Map: yard, Spot: "xe"}, {Min: 16 * 60, Map: yard, Spot: "homthu"}, {Min: 17*60 + 30, Map: data.Hearth, Spot: "con"}},
	{{Min: 6 * 60, Map: data.Hearth, Spot: "con"}, {Min: 10 * 60, Map: data.Hearth, Spot: "tivi"}, {Min: 16 * 60, Map: data.Hearth, Spot: "con"}},
}

// children brings the player's children into the world: one that lies in its cradle is furniture, the others are people.
func (w *World) children() {
	n := len(w.DB.Folk)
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
		x, y := 340., 214.+float64(a.P.Index%9)*2 // by the well when there is nothing left to do
		x += float64(a.P.Index%9)*18 - 40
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
		if a.Away || a.Map != yard { // they come out from behind the well
			a.Away, a.Map, a.X, a.Y, a.path, a.think = false, yard, 330+float64(a.P.Index%9)*8, 214, nil, false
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
