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
		x, y := f.X+q.X*16, f.Y+q.Y*16
		sit(q.Who, x, y, dirOf(q.Dir))
		taken = append(taken, Pt{x, y + 18}, Pt{x, y + 34}) // one must be able to walk up to them
	}
	mid := Spot{f.X, f.Y + 14, Up}
	for r := 12.; r < 260 && !m.Free(f.X, f.Y+52); r += 12 { // the middle may be a pond: then scenes play on its shore, where the camera can follow
		ok := false
		for _, d := range [4][2]float64{{0, 1}, {-1, .2}, {1, .2}, {0, -1}} {
			x, y := f.X+d[0]*r, f.Y+14+d[1]*r
			if ok = m.Free(x, y+38) && m.Free(x, y+54) && m.Free(x-36, y+22) && m.Free(x+36, y+22) && y+120 < float64(m.H*16); ok {
				mid.X, mid.Y = x, y
				break
			}
		}
		if ok {
			break
		}
	}
	m.Places["hoi_giua"] = mid
	if id := w.S.Company(w.S.Day); f.Pair && id != "" && w.seats[id] == "" { // she waits where he will see her first
		if p, ok := w.beside(m, f); ok {
			sit(id, p.X, p.Y, Down)
		}
	}
	var tall []Box // nobody likes to stand behind a tree, a roof or a notice board
	for _, t := range append(m.Things[:len(m.Things):len(m.Things)], stalls(m)...) {
		if q := w.pic(t.Name); !t.Flat && q[2] > 26 && q[3] > 34 && !slices.Contains([]string{"day_den", "co_hoi", "cay_neu"}, t.Name) { // through these one sees well enough
			tall = append(tall, Box{t.X, t.Y, q[2], q[3]})
		}
	}
	lanes := w.lanes(m, f)
	free := func(x, y float64) bool {
		for _, p := range lanes {
			if math.Abs(p.X-x) < 17 && math.Abs(p.Y-y) < 11 {
				return false
			}
		}
		for _, b := range tall {
			if x+8 > float64(b[0]) && x-8 < float64(b[0]+b[2]) && y > float64(b[1]+12) && y < float64(b[1]+b[3]-2) {
				return false
			}
		}
		if !m.Free(x, y) || !m.Free(x-8, y) || !m.Free(x+8, y) || !m.Free(x, y-10) || !m.Free(x, y+14) { // room to walk up to him
			return false
		}
		for _, p := range taken {
			if math.Abs(p.X-x) < 23 && math.Abs(p.Y-y) < 19 {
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
	from, to := f.R[0], f.R[1]
	if f.Shape == "hang" { // rows before a stage; whoever finds no room there stands at the side
		for row := 0.; row < f.R[1]; row++ {
			for k := 0.; k < 9; k++ {
				for _, s := range [2]float64{1, -1} {
					next(f.X+s*(k*25+24+math.Mod(row, 2)*12), f.Y+f.R[0]*16+row*21, Up)
				}
			}
		}
		from, to = 5, 15
	}
	for r := from * 16; r <= to*16; r += 26 {
		k := math.Floor(2 * math.Pi * r * .82 / 26)
		for i := 0.; i < k; i++ {
			a := (i + math.Mod(r/26, 1)) / k * 2 * math.Pi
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

func stalls(m *Map) (o []Thing) {
	for _, s := range m.Stalls {
		o = append(o, s.Thing)
	}
	return o
}

// pic is where the picture of a thing outdoors lies in the atlas.
func (w *World) pic(name string) [4]int {
	n := "v/" + name
	if name != "" && name[0] == '@' {
		n = "n/" + name[1:]
	}
	if q := w.DB.Pics[n+".0"]; q[2] > 0 {
		return q
	}
	return w.DB.Pics[n]
}

// lanes are the ways that must stay open: from every door and every road to the middle of the feast.
func (w *World) lanes(m *Map, f *data.Feast) (o []Pt) {
	to := Pt{f.X, f.Y + 30}
	for _, d := range m.Doors {
		from := Pt{float64(d.X + d.W/2), float64(d.Y + d.H + 8)}
		if d.Edge {
			s, ok := m.Places["tu_"+d.To]
			if !ok {
				continue
			}
			from = Pt{s.X, s.Y}
		} else if math.Hypot(from.X-f.X, from.Y-f.Y) > f.R[1]*16+80 {
			continue
		}
		l := m.Path(from, to)
		for i := 1; i < len(l); i++ {
			a, b := l[i-1], l[i]
			n := math.Ceil(math.Hypot(b.X-a.X, b.Y-a.Y) / 8)
			for k := 0.; k < n; k++ {
				if p := (Pt{a.X + (b.X-a.X)*k/n, a.Y + (b.Y-a.Y)*k/n}); f.Shape != "bo" || p.Y < f.R[0]-70 || math.Abs(p.X-f.X) < 24 {
					o = append(o, p)
				}
			}
		}
	}
	return o
}

// beside finds a clear spot near the way in, for the one who has come for the player's sake: south of a round crowd, behind
// one that stands along the water.
func (w *World) beside(m *Map, f *data.Feast) (Pt, bool) {
	for i := range 12 {
		for _, dx := range [3]float64{26, -26, 50} {
			y := f.Y + (f.R[0]+1.5+float64(i))*16*.66
			if f.Shape == "bo" {
				y = f.R[0] - f.R[1]*21 - float64(i)*8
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
		if f.Visitor != nil && a.P.ID == f.Visitor.ID { // he has come a long way: the first place is his
			return -1
		}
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
