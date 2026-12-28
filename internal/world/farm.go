package world

import "heomay/internal/data"

// builders are the carpenters: the nephew works all day, the master comes after lunch.
func (w *World) builders(id string) []data.Stop {
	job := w.worksite()
	if job == "" {
		return nil
	}
	switch m := siteOf(job).m; id {
	case "kien":
		return []data.Stop{{Min: 8 * 60, Map: m, Spot: "xay1"}, {Min: 17 * 60}}
	case "chu_xoan":
		return []data.Stop{{Min: 13 * 60, Map: m, Spot: "xay2"}, {Min: 17 * 60}}
	}
	return nil
}

// site is what stands about where something is being built, and where the two men work.
type site struct {
	m      string
	things []Thing
	at     [2]Spot
}

func siteOf(job string) site {
	switch job {
	case "thay_kinh":
		return site{yard, []Thing{{"dong_go", 216, 300, false}, {"ngua_go", 62, 322, false}}, [2]Spot{{122, 350, Up}, {184, 350, Up}}}
	case "nha_kinh":
		return site{yard, []Thing{{"nen_mong", 96, 284, true}, {"dong_go", 200, 312, false}, {"ngua_go", 62, 322, false}}, [2]Spot{{122, 332, Down}, {182, 334, Left}}}
	case "guong":
		return site{yard, []Thing{{"nen_mong", 726, 318, true}, {"dong_go", 676, 332, false}, {"ngua_go", 690, 300, false}}, [2]Spot{{748, 372, Up}, {790, 374, Up}}}
	case "chuong_ga_lon":
		return site{yard, []Thing{{"gian_giao", 668, 116, false}, {"dong_go", 540, 186, false}, {"ngua_go", 656, 196, false}}, [2]Spot{{676, 206, Up}, {592, 204, Up}}}
	case "chuong_bo_lon":
		return site{yard, []Thing{{"gian_giao", 912, 128, false}, {"dong_go", 770, 200, false}, {"ngua_go", 896, 206, false}}, [2]Spot{{912, 216, Up}, {800, 212, Up}}}
	case "chuong_ngua":
		return site{yard, []Thing{{"nen_mong", 512, 292, true}, {"dong_go", 612, 318, false}, {"ngua_go", 476, 330, false}}, [2]Spot{{536, 340, Up}, {588, 340, Up}}}
	case "cau":
		return site{"xom_nghe", []Thing{{"dong_go", 846, 540, false}, {"ngua_go", 838, 624, false}}, [2]Spot{{892, 566, Right}, {892, 600, Right}}}
	case "dinh":
		return site{"lang_giua", []Thing{{"nen_mong", 489, 144, true}, {"dong_go", 420, 176, false}, {"ngua_go", 600, 178, false}}, [2]Spot{{514, 214, Up}, {560, 214, Up}}}
	case "cho":
		return site{"lang_giua", []Thing{{"dong_go", 1052, 528, false}, {"ngua_go", 906, 530, false}}, [2]Spot{{1030, 552, Right}, {934, 552, Left}}}
	case "ben":
		return site{"ben_thuyen", []Thing{{"dong_go", 560, 566, false}}, [2]Spot{{640, 643, Right}, {664, 643, Right}}}
	case "nghi_nui":
		return site{"nui", []Thing{{"nen_mong", 678, 276, true}, {"dong_go", 780, 316, false}, {"ngua_go", 640, 322, false}}, [2]Spot{{704, 350, Up}, {750, 350, Up}}}
	case "nghi_bien":
		return site{"ben_thuyen", []Thing{{"nen_mong", 156, 282, true}, {"dong_go", 256, 322, false}, {"ngua_go", 116, 328, false}}, [2]Spot{{182, 356, Up}, {226, 356, Up}}}
	case "nghi_che":
		return site{"doi_che", []Thing{{"nen_mong", 784, 106, true}, {"dong_go", 730, 150, false}, {"ngua_go", 890, 152, false}}, [2]Spot{{810, 180, Up}, {856, 180, Up}}}
	case "ao":
		return site{yard, []Thing{{"dong_go", 806, 514, false}, {"ngua_go", 912, 516, false}}, [2]Spot{{872, 516, Up}, {892, 518, Up}}}
	}
	return site{yard, []Thing{{"gian_giao", 286, 124, false}, {"dong_go", 84, 186, false}, {"ngua_go", 262, 206, false}}, [2]Spot{{278, 238, Up}, {308, 206, Up}}}
}

// Box is a rectangle in pixels: x, y, w, h.
type Box [4]int

func (b Box) has(x, y int) bool { return x >= b[0] && y >= b[1] && x < b[0]+b[2] && y < b[1]+b[3] }

// keepsakes are what unexpected things have left on the farm: the stone from the sky, the scarecrow, the dog at the gate.
var keepsakes = []struct {
	key string
	Stall
}{
	{"da_troi", Stall{Thing{"da_troi", 674, 560, false}, Box{677, 582, 42, 16}}},
	{"bu_nhin", Stall{Thing{"bu_nhin", 76, 440, false}, Box{84, 478, 14, 6}}},
	{"cho_canh", Stall{Thing{"a/cho.muc.xuong4", 44, 232, false}, Box{46, 246, 18, 6}}},
}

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
	if s.Pet("cho") != nil {
		q := m.Places["cho_cho"]
		x, y := int(q.X), int(q.Y)-6
		m.Stalls = append(m.Stalls, Stall{Thing{"chuong_cho", x - 15, y - 26, false}, Box{x - 14, y - 12, 28, 11}})
	}
	for i := range s.Hives {
		x, y := HiveAt(m, i)
		m.Stalls = append(m.Stalls, Stall{Thing{"to_ong", x - 9, y - 16, false}, Box{x - 9, y - 7, 18, 7}})
	}
	for _, q := range keepsakes {
		if s.Count[q.key] > 0 {
			m.Stalls = append(m.Stalls, q.Stall)
		}
	}
	for id, b := range map[string][3]int{"chuong_ga_lon": {624, 176, 52}, "chuong_bo_lon": {841, 188, 80}} { // wider than what stood here before
		if built(id) {
			x, foot, half := b[0], b[1], b[2]
			wall(Box{x - half, foot - 40, half - 8, 38})
			wall(Box{x + 8, foot - 40, half - 8, 38})
			wall(Box{x - 8, foot - 40, 16, 22})
		}
	}
	if built("chuong_ngua") {
		q := m.Places["chuong_ngua"]
		x, y := int(q.X), int(q.Y)
		m.Stalls = append(m.Stalls, Stall{Thing{"@chuong_ngua", x - 43, y - 92, false}, Box{x - 38, y - 46, 30, 40}})
		wall(Box{x + 8, y - 46, 32, 40})
		wall(Box{x - 8, y - 46, 16, 28})
		m.Doors = append(m.Doors, Door{x - 8, y - 16, 16, 9, "chuong_ngua", "cua", false})
	}
}
