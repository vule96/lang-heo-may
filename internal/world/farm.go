package world

import "heomay/internal/data"

// Builders are the carpenters: the nephew works all day, the master comes after lunch.
var Builders = map[string][]data.Stop{
	"kien":     {{Min: 8 * 60, Map: "nong_trai", Spot: "xay1"}, {Min: 17 * 60}},
	"chu_xoan": {{Min: 13 * 60, Map: "nong_trai", Spot: "xay2"}, {Min: 17 * 60}},
}

// site is what stands about where something is being built, and where the two men work.
type site struct {
	things []Thing
	at     [2]Spot
}

func siteOf(job string) site {
	switch job {
	case "thay_kinh":
		return site{[]Thing{{"dong_go", 216, 300, false}, {"ngua_go", 62, 322, false}}, [2]Spot{{122, 350, Up}, {184, 350, Up}}}
	case "nha_kinh":
		return site{[]Thing{{"nen_mong", 96, 284, true}, {"dong_go", 200, 312, false}, {"ngua_go", 62, 322, false}}, [2]Spot{{122, 332, Down}, {182, 334, Left}}}
	case "guong":
		return site{[]Thing{{"nen_mong", 726, 318, true}, {"dong_go", 676, 332, false}, {"ngua_go", 690, 300, false}}, [2]Spot{{748, 372, Up}, {790, 374, Up}}}
	case "ao":
		return site{[]Thing{{"dong_go", 806, 514, false}, {"ngua_go", 912, 516, false}}, [2]Spot{{872, 516, Up}, {892, 518, Up}}}
	}
	return site{[]Thing{{"gian_giao", 286, 124, false}, {"dong_go", 84, 186, false}, {"ngua_go", 262, 206, false}}, [2]Spot{{278, 238, Up}, {308, 206, Up}}}
}

// Box is a rectangle in pixels: x, y, w, h.
type Box [4]int

func (b Box) has(x, y int) bool { return x >= b[0] && y >= b[1] && x < b[0]+b[2] && y < b[1]+b[3] }

// raise puts up what has been built on the farm, and the building site while the carpenters are at it.
func (w *World) raise() {
	m, s := w.Maps["nong_trai"], w.S
	m.Stalls, m.Decks = nil, nil
	m.Doors = m.Doors[:len(m.Map.Doors)]
	built := func(id string) bool { return s.Count["xay:"+id] > 0 }
	wall := func(b Box) { m.Stalls = append(m.Stalls, Stall{Box: b}) }
	if s.Count["nha"] > 0 { // the kitchen wing beside the old house
		wall(Box{284, 152, 32, 38})
	}
	if built("nha_kinh") {
		q := m.Places["nha_kinh"]
		x, y := int(q.X), int(q.Y)
		name := "@nha_kinh"
		if s.Count["kinh_vo"] > 0 {
			name = "@nha_kinh_vo"
		}
		m.Stalls = append(m.Stalls, Stall{Thing{name, x - 56, y - 96, false}, Box{x - 52, y - 46, 44, 41}})
		wall(Box{x + 8, y - 46, 44, 41})
		wall(Box{x - 8, y - 46, 16, 28})
		m.Doors = append(m.Doors, Door{x - 8, y - 16, 16, 9, "nha_kinh", "cua", false})
	}
	if built("guong") {
		q := m.Places["guong"]
		x, y := int(q.X), int(q.Y)
		m.Stalls = append(m.Stalls, Stall{Thing{"guong", x - 31, y - 62, false}, Box{x - 28, y - 18, 56, 16}})
	}
	if built("ao") {
		m.Stalls = append(m.Stalls, Stall{Thing: Thing{"cau_ca", 864, 446, true}})
		m.Decks = append(m.Decks, Box{864, 446, 32, 64})
	}
	if s.Job == nil {
		return
	}
	q := siteOf(s.Job.ID)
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
