package world

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// Booth is one place of the Saturday market: the middle of its foot, and where the seller stands.
type Booth struct {
	X, Y int
	At   Spot
	Mat  bool   // no stand, only a mat on the ground
	Spot string // its name in Places: sap_minh is the player's own
	Pic  string
	Who  string // who sells there today, "" = nobody
}

// Before the village makes room, the market is a row of four in the square, and two mats above it.
var narrow = []Booth{
	{X: 625, Y: 399, At: Spot{592, 402, Down}, Spot: "sap1", Pic: "sap_rau"},
	{X: 693, Y: 399, At: Spot{659, 402, Down}, Spot: "sap2", Pic: "sap_banh"},
	{X: 829, Y: 399, At: Spot{864, 402, Down}, Spot: "sap3", Pic: "sap_ca"},
	{X: 761, Y: 399, At: Spot{761, 390, Down}, Spot: "sap_minh", Pic: "sap_trong"},
	{X: 716, Y: 326, At: Spot{716, 311, Down}, Spot: "sap4", Mat: true},
	{X: 824, Y: 326, At: Spot{824, 311, Down}, Spot: "sap5", Mat: true},
}

// After that there are two rows of huts over the road, with a gate in the middle.
var wide = []Booth{
	{X: 892, Y: 630, At: Spot{848, 632, Down}, Spot: "sap1"},
	{X: 980, Y: 630, At: Spot{936, 632, Down}, Spot: "sap2"},
	{X: 1158, Y: 630, At: Spot{1202, 632, Down}, Spot: "sap3"},
	{X: 980, Y: 726, At: Spot{980, 717, Down}, Spot: "sap_minh"},
	{X: 1070, Y: 630, At: Spot{1114, 632, Down}, Spot: "sap4"},
	{X: 1070, Y: 726, At: Spot{1114, 728, Down}, Spot: "sap5"},
	{X: 892, Y: 726, At: Spot{848, 728, Down}, Spot: "sap6"},
	{X: 1158, Y: 726, At: Spot{1202, 728, Down}, Spot: "sap7"},
}

// Yard is the ground that is cleared for it; art/ban_do.py has the same in tiles (BAI_CHO).
var Yard = Box{846, 534, 368, 202}

// Gate is where the board with the name of the market hangs.
var Gate = Spot{1025, 580, Down}

// Market tells whether today is a market day.
func (w *World) Market() bool { return w.S.Market() }

// bazaar puts up the stands of the village: on the market ground they stand there all week.
func (w *World) bazaar(m *Map) {
	w.Booths, w.stroll = nil, nil
	open := w.Market()
	plan := narrow
	m.Things = slices.Clone(m.full)
	if w.S.Widened() {
		plan = wide
		yard := Yard
		m.Clear = &yard
		m.Things = slices.DeleteFunc(m.Things, func(t Thing) bool { // trees and tufts make way
			q := w.DB.Pics["v/"+t.Name]
			if q[2] == 0 {
				q = w.DB.Pics["v/"+t.Name+".0"]
			}
			return !t.Flat && t.Name[0] != '@' && t.Name != "gieng" && t.Name != "cot_den" && yard.has(t.X+q[2]/2, t.Y+q[3]-2)
		})
		m.Stalls = append(m.Stalls, Stall{Thing: Thing{"san_cho", Yard[0] - 8, Yard[1] - 16, true}})
		x, y := int(Gate.X), int(Gate.Y)
		m.Stalls = append(m.Stalls, Stall{Thing{"cong_cho", x - 56, y - 92, false}, Box{x - 47, y - 6, 8, 6}}, Stall{Box: Box{x + 39, y - 6, 8, 6}})
	}
	m.Places["cho_cu"] = narrow[3].At // where the market has been from times of old, for a scene
	for _, b := range plan {
		if b.Spot == "sap_minh" { // like the others he stands beside his goods, and they come up in front of them
			m.Places["dung_ban"], m.Places["khach_cho"] = Spot{float64(b.X) - 36, float64(b.Y) + 3, Down}, Spot{float64(b.X) + 15, float64(b.Y) + 17, Up}
		}
		if m.Places[b.Spot] = b.At; !open && (b.Mat || !w.S.Widened()) {
			continue
		}
		for i := range w.DB.Folk {
			if p := w.DB.Folk[i]; open && w.S.Trading(p.ID) == b.Spot {
				b.Who = p.ID
			}
		}
		if b.Mat {
			if b.Who != "" {
				w.Booths = append(w.Booths, b)
				m.Stalls = append(m.Stalls, Stall{Thing: Thing{"chieu_ban", b.X - 30, b.Y - 26, true}}, Stall{Thing: Thing{"thung_ganh", b.X + 26, b.Y - 28, false}}, Stall{Box: Box{b.X - 28, b.Y - 12, 56, 10}})
			}
			continue
		}
		if w.S.Widened() {
			b.Pic = "leu_trong"
			switch t := w.S.StandOf(b.Who); {
			case b.Spot == "sap_minh":
				b.Pic = "leu_minh"
			case t != nil:
				b.Pic = "leu_" + t.Trade
			case b.Who != "":
				b.Pic = map[string]string{"sap1": "leu_rau", "sap2": "leu_an", "sap3": "leu_ca"}[b.Spot]
			}
			m.Stalls = append(m.Stalls, Stall{Thing{b.Pic, b.X - 33, b.Y - 72, false}, Box{b.X - 30, b.Y - 7, 60, 7}})
		} else {
			m.Stalls = append(m.Stalls, Stall{Thing{b.Pic, b.X - 29, b.Y - 54, false}, Box{b.X - 28, b.Y - 7, 56, 7}})
		}
		w.Booths = append(w.Booths, b)
	}
	if !open {
		return
	}
	if w.S.Air().Knob("dem", 0) > 0 { // lanterns for the evening
		l := [2]Pt{{693, 352}, {829, 352}}
		if w.S.Widened() {
			l = [2]Pt{{936, 668}, {1114, 668}}
		}
		for _, q := range l {
			m.Stalls = append(m.Stalls, Stall{Thing: Thing{"day_den", int(q.X) - 56, int(q.Y) - 60, false}})
		}
	}
	w.browse(m)
}

// trading is the market day of whoever sells there, or comes to look.
func (w *World) trading(p *data.Person) []data.Stop {
	if at := w.S.Trading(p.ID); at != "" {
		from, to := w.S.MarketHours()
		return []data.Stop{{Min: from, Map: "lang_giua", Spot: at}, {Min: to}}
	}
	return w.stroll[p.ID]
}

// browse sends some people round the stands: two or three stops each, and the customers with a story, who come from elsewhere.
func (w *World) browse(m *Map) {
	w.stroll = map[string][]data.Stop{}
	from, to := w.S.MarketHours()
	r := rand.New(rand.NewPCG(w.S.Seed+77, uint64(w.S.Day)))
	var spots []string
	for i, b := range w.Booths {
		if b.Spot == "sap_minh" || b.Who == "" {
			continue
		}
		for k, dx := range [2]float64{-13, 13} {
			s := Spot{float64(b.X) + dx, float64(b.Y) + 17, Up}
			if b.Mat {
				s.Y -= 4
			}
			if m.Free(s.X, s.Y) {
				id := "xem" + strconv.Itoa(i) + strconv.Itoa(k)
				m.Places[id] = s
				spots = append(spots, id)
			}
		}
	}
	if len(spots) == 0 {
		return
	}
	var who []*data.Person
	for _, p := range w.DB.Folk {
		if p.Kind == "" && !p.Guest && p.Age > 7 && w.S.Lives(p) && !w.DB.Keeps(p.ID) && w.S.Trading(p.ID) == "" && !w.S.Mine(p.ID) {
			who = append(who, p)
		}
	}
	r.Shuffle(len(who), func(i, j int) { who[i], who[j] = who[j], who[i] })
	busy := map[string]int{} // until when a place is taken
	walk := func(p *data.Person, at, last int, leave bool) {
		var l []data.Stop
		for n := 2 + r.IntN(2); n > 0 && at < last-25; n-- {
			id := ""
			for _, k := range r.Perm(len(spots)) {
				if busy[spots[k]] <= at {
					id = spots[k]
					break
				}
			}
			if id == "" {
				break
			}
			stay := 25 + r.IntN(30)
			busy[id] = at + stay + 12
			l = append(l, data.Stop{Min: at, Map: "lang_giua", Spot: id})
			at += stay
		}
		if len(l) > 0 {
			end := data.Stop{Min: min(at, last)}
			if leave {
				end.Map, end.Spot = "lang_giua", w.road("lang_giua")
			}
			w.stroll[p.ID] = append(l, end)
		}
	}
	for _, t := range w.S.Coming() {
		if p := w.DB.People[w.S.Step(t).Who]; p != nil && p.Guest {
			walk(p, from+10, to, true)
		}
	}
	for i, p := range who[:min(len(who), 2*len(spots))] {
		walk(p, from+15+i*11, to, false)
	}
}

// AtStand finds the place of the market where somebody sells, nil = he has none, or has not come yet.
func (w *World) AtStand(a *Actor) *Booth {
	if a.Map != "lang_giua" || a.Go || !strings.HasPrefix(a.Goal.Spot, "sap") {
		return nil
	}
	for i := range w.Booths {
		if b := &w.Booths[i]; b.Who == a.P.ID && b.Spot == a.Goal.Spot {
			return b
		}
	}
	return nil
}
