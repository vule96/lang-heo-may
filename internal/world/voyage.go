package world

import (
	"heomay/internal/data"
	"slices"
)

// Berth is where a boat can lie. X, Y is the middle of its foot.
type Berth struct {
	X, Y int
	Boat string // the land whose boat lies here today, "" = none
}

// At the end of the landing, and beside the long pier when two come at once. The traders stand at ghe_la1 and ghe_la2.
var berths = [2]Berth{{X: 408, Y: 676}, {X: 676, Y: 602}}

// Ripening is how many days it takes, Patch how long it bears.
const Ripening, Patch = 18, 50

// landing shows who is here from far away today, and what has stayed.
func (w *World) landing() {
	m := w.Maps["ben_thuyen"]
	m.Things = slices.Clone(m.full)
	if _, ok := m.Places["do_cu"]; !ok {
		m.Places["do_cu"] = m.Places["do"]
	}
	m.Places["do"] = m.Places["do_cu"]
	for i := range berths {
		berths[i].Boat = ""
	}
	if l := w.S.Moored("song"); len(l) > 0 && !w.S.Storm() {
		m.Things = slices.DeleteFunc(m.Things, func(t Thing) bool { return t.Name == "thuyen_do" }) // the ferryman makes room
		for _, v := range l {
			b, pic := &berths[v.At], w.S.From(v).Pic
			if b.Boat = v.Land; v.At == 0 { // whoever rows people over waits further along
				m.Places["do"] = m.Places["do_xa"]
			}
			size := w.DB.Pics["v/"+pic]
			m.Stalls = append(m.Stalls, Stall{Thing: Thing{pic, b.X - size[2]/2, b.Y - size[3], false}})
		}
	}
	put := func(pic string, x, y int, flat bool) {
		size := w.DB.Pics["v/"+pic]
		m.Stalls = append(m.Stalls, Stall{Thing: Thing{pic, x - size[2]/2, y - size[3], flat}})
	}
	if w.S.Count["den_ben"] > 0 {
		put("den_ben", 700, 622, false)
	}
	if w.S.Reached("xeo_dua") >= 6 {
		put("xuong_con", 640, 694, false)
	}
	if n := w.Vines(); n >= 0 {
		put("bai_dua"+string(rune('0'+n)), int(m.Places["bai_dua"].X), int(m.Places["bai_dua"].Y)-12, true)
	}
	m = w.Maps["nui"]
	at := m.Places["ke_deo"]
	if len(w.S.Moored("nui")) > 0 {
		x, y := int(at.X), int(at.Y)-10
		m.Stalls = append(m.Stalls, Stall{Thing{"ke_deo", x - 25, y - 44, false}, Box{x - 23, y - 7, 46, 7}})
	}
	if n := min(6, w.S.Count["cuoi_trang"]); n > 0 { // one white pebble for every honest customer
		m.Stalls = append(m.Stalls, Stall{Thing{"dong_cuoi" + string(rune('0'+n)), int(at.X) + 32, int(at.Y) - 22, false}, Box{int(at.X) + 33, int(at.Y) - 14, 14, 5}})
	}
}

// Vines is what stands on the beach of what he has planted: 0 = just come up, 1 = creeping, 2 = ripe, -1 = nothing.
func (w *World) Vines() int {
	d := w.S.Day + 1 - w.S.Count["bai_dua"]
	switch {
	case w.S.Count["bai_dua"] == 0 || d > Patch || w.S.Season() == 3:
		return -1
	case d < 7:
		return 0
	case d < Ripening:
		return 1
	}
	return 2
}

// Boats tells where the boats lie that are here today.
func (w *World) Boats() (l []Berth) {
	for _, b := range berths {
		if b.Boat != "" {
			l = append(l, b)
		}
	}
	return l
}

// visiting is the day of somebody who has come by boat and lives on it: business on the planks, the inn in the evening. Those
// who stay longer have a timetable of their own (data/lich.txt, o_lai).
func (w *World) visiting(p *data.Person) []data.Stop {
	switch p.ID {
	case "cuoi_": // she no longer hides from him
		if len(w.S.Moored("nui")) > 0 {
			return []data.Stop{{Min: 7 * 60, Map: "nui", Spot: "ke_canh"}, {Min: 17*60 + 30, Map: "nui", Spot: w.road("nui")}}
		}
	case "ut_": // every other time he comes along with his father
		if v := w.S.Ashore("bay_beo"); v != nil && v.Day%2 == 0 && w.S.Reached("xeo_dua") >= 4 {
			return []data.Stop{{Map: "ben_thuyen", Spot: "ghe_ut" + string(rune('1'+v.At))}, {Min: 18 * 60, Map: "quan_ba_noi", Spot: "khach_ghe3"}, {Min: 20*60 + 30, Map: "ben_thuyen", Spot: "ghe_ut" + string(rune('1'+v.At))}}
		}
	}
	for _, v := range w.S.Moored("song") {
		if w.S.From(v).Who != p.ID {
			continue
		}
		at := "ghe_la" + string(rune('1'+v.At))
		if v.Odd == "nuoc" {
			return []data.Stop{{Map: "ben_thuyen", Spot: at}}
		}
		return []data.Stop{{Map: "ben_thuyen", Spot: at}, {Min: 18 * 60, Map: "quan_ba_noi", Spot: "khach_ghe" + string(rune('1'+v.At))}, {Min: 20*60 + 30, Map: "ben_thuyen", Spot: at}}
	}
	return nil
}
