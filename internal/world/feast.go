package world

import (
	"cmp"
	"heomay/internal/data"
	"math"
	"slices"
	"strconv"
)

// posts are decorations that stand on poles: only these stop the feet, given as [from, width] in the picture.
var posts = map[string][][2]int{"co_hoi": {{2, 6}}, "cay_neu": {{13, 7}}, "den_sao": {{13, 6}}, "day_den": {{1, 6}, {105, 6}}, "vach_dua": {{1, 8}, {119, 8}}}

// gather puts up the decorations of today's feast and finds everybody a place to stand.
func (w *World) gather() {
	f := w.S.Feast()
	w.seats = map[string]string{}
	if f == nil {
		return
	}
	m := w.Maps[f.Map]
	for _, p := range f.Props {
		x, foot := int(f.X+p.X*16), int(f.Y+p.Y*16)
		t := Thing{p.Name, x - p.W/2, foot - p.H, p.Flat}
		if p.Flat {
			m.Stalls = append(m.Stalls, Stall{Thing: t})
			continue
		}
		l := posts[p.Name]
		if l == nil {
			l = [][2]int{{2, p.W - 4}}
		}
		for i, q := range l {
			b := Box{t.X + q[0], foot - 9, q[1], 9}
			if i > 0 {
				t.Name = ""
			}
			m.Stalls = append(m.Stalls, Stall{t, b})
		}
	}
	var taken []Pt
	n := 0
	sit := func(id string, x, y float64, d Dir) {
		s := "hoi" + strconv.Itoa(n)
		n++
		m.Places[s] = Spot{x, y, d}
		w.seats[id] = s
		taken = append(taken, Pt{x, y})
	}
	for _, q := range f.Seats {
		sit(q.Who, f.X+q.X*16, f.Y+q.Y*16, dirOf(q.Dir))
	}
	m.Places["hoi_giua"] = Spot{f.X, f.Y + 14, Up}
	if id := w.S.Company(w.S.Day); f.Pair && id != "" && w.seats[id] == "" { // she waits where he will see her first
		if p, ok := w.beside(m, f); ok {
			sit(id, p.X, p.Y, Down)
		}
	}
	free := func(x, y float64) bool {
		if !m.Free(x, y) || !m.Free(x-6, y) || !m.Free(x+6, y) {
			return false
		}
		for _, p := range taken {
			if math.Abs(p.X-x) < 21 && math.Abs(p.Y-y) < 17 {
				return false
			}
		}
		for _, d := range m.Doors {
			if x > float64(d.X-16) && x < float64(d.X+d.W+16) && y > float64(d.Y-6) && y < float64(d.Y+d.H+24) {
				return false
			}
		}
		return true
	}
	l := w.guests(f)
	next := func(x, y float64, d Dir) {
		if len(l) > 0 && free(x, y) {
			sit(l[0].P.ID, x, y, d)
			l = l[1:]
		}
	}
	if f.Shape == "bo" { // along the water, looking out
		for row := 0.; row < f.R[1]; row++ {
			for k := 0.; k < 16; k++ {
				for _, s := range [2]float64{1, -1} {
					next(f.X+s*(k*25+13+math.Mod(row, 2)*12), f.R[0]-row*21, Down)
				}
			}
		}
		return
	}
	for r := f.R[0] * 16; r <= f.R[1]*16; r += 24 {
		k := math.Floor(2 * math.Pi * r * .82 / 25)
		for i := 0.; i < k; i++ {
			a := (i + math.Mod(r/24, 1)) / k * 2 * math.Pi
			if math.Abs(a-math.Pi/2)*r < 20 { // a gap in the south, to walk in
				continue
			}
			x, y := math.Cos(a)*r, math.Sin(a)*r*.66
			d := Down
			switch {
			case math.Abs(x) > math.Abs(y)*1.25 && x < 0:
				d = Right
			case math.Abs(x) > math.Abs(y)*1.25:
				d = Left
			case y > 0:
				d = Up
			}
			next(f.X+x, f.Y+y, d)
		}
	}
}

// beside finds a clear spot near the way in, for the one who has come for the player's sake.
func (w *World) beside(m *Map, f *data.Feast) (Pt, bool) {
	for r := f.R[0] + 1.5; r < 14; r++ {
		for _, dx := range [3]float64{26, -26, 50} {
			y := f.Y + r*16*.66
			if f.Shape == "bo" {
				y = f.R[0] - r*8
			}
			if m.Free(f.X+dx, y) && m.Free(f.X+dx+8, y) && m.Free(f.X+dx-8, y) {
				return Pt{f.X + dx, y}, true
			}
		}
	}
	return Pt{}, false
}

// guests lists who comes, families side by side. People who only pass through the village come when they have something to
// say there, and the pedlar minds his stall.
func (w *World) guests(f *data.Feast) (l []*Actor) {
	for _, a := range w.Folk {
		p := a.P
		if p.Kind != "" && p.Kind != "con" || p.Kind == "con" && p.Age < 7 || !w.S.Lives(p) || w.seats[p.ID] != "" {
			continue
		}
		if p.Guest && (!slices.ContainsFunc(f.Lines, func(l data.Line) bool { return l.Tags[0] == p.ID }) || p.ID == "lai_xa" && w.S.Weekday() == 6) {
			continue
		}
		l = append(l, a)
	}
	key := func(a *Actor) int {
		n := 0
		for _, c := range a.P.Home + f.ID {
			n = (n*31 + int(c)) % 9973
		}
		return n
	}
	slices.SortStableFunc(l, func(a, b *Actor) int { return cmp.Compare(key(a), key(b)) })
	return l
}

// outing is the part of today that a person spends at the feast, nil when he stays away.
func (w *World) outing(p *data.Person) []data.Stop {
	f := w.S.Feast()
	if f == nil || w.seats[p.ID] == "" {
		return nil
	}
	return []data.Stop{{Min: f.From - 50 + p.Index%4*8, Map: f.Map, Spot: w.seats[p.ID]}, {Min: f.To}}
}
