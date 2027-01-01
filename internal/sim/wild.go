package sim

import "heomay/internal/data"

// Find is a thing lying somewhere in the open, in pixels of its map.
type Find struct {
	Map  string `json:"m"`
	X, Y int
	ID   string `json:"i"`
}

// lots is how many things a map offers each morning.
var lots = map[string]int{"rung": 9, "nui": 7, "doi_che": 6, "ben_thuyen": 6, "xom_tren": 3, "xom_nghe": 3, "lang_giua": 3, "nong_trai": 2}

// scatter lays out what can be picked today.
func (s *State) scatter() {
	r := s.Rand()
	s.Finds = s.Finds[:0]
	if s.Count["hai"] >= 150 && s.Count["sao:nui"] == 0 { // one of the ten, on the peak, for whoever knows the woods
		if q := s.db.Maps["nui"].Spots["dinh_nui"]; q[0] != nil {
			x, _ := q[0].(float64)
			y, _ := q[1].(float64)
			s.Finds = append(s.Finds, Find{"nui", int(x) + 26, int(y), "sao_mai"})
		}
	}
	for _, id := range []string{"rung", "nui", "doi_che", "ben_thuyen", "xom_tren", "xom_nghe", "lang_giua", "nong_trai"} {
		m := s.db.Maps[id]
		var l []data.Lode
		for _, f := range s.db.Forage {
			if in(f.Maps, id) && inInts(f.Season, s.Season()) && (f.Sky == "" || s.Wet()) {
				l = append(l, data.Lode{ID: f.ID + "|" + f.Ground, To: 1, Weight: f.Weight})
			}
		}
		if m == nil || len(l) == 0 {
			continue
		}
		n := lots[id] * s.Pct("hai") / 100
		if s.Windy() { // it has shaken the trees
			n += 1 + n/4
		}
		if s.Count["chuong_bac"] > 0 && (id == "rung" || id == "nui") { // the fox's bell
			n = n * 3 / 2
		}
		if s.boon("hai_luom") {
			n += (n + 3) / 4
		}
		for i := 0; i < n; i++ {
			q := pick(r, l, 0)
			thing, ground := q[:len(q)-2], q[len(q)-1]
			for try := 0; try < 120; try++ {
				x, y := 1+r.IntN(m.W-2), 2+r.IntN(m.H-3)
				if m.Ground[y][x] != ground || !m.Reached(x, y) || id == "nong_trai" && s.At(x, y) != nil || !open2(m, x, y) || s.LogAt(id, x, y) != nil || s.near(id, x*16+8, y*16+12, 30) >= 0 || m.Behind(x*16+8, y*16+12) {
					continue
				}
				s.Finds = append(s.Finds, Find{id, x*16 + 8, y*16 + 12, thing})
				break
			}
		}
	}
}

func inInts(l []int, v int) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// open2: the tile and the one below it are free to step on.
func open2(m *data.Map, x, y int) bool {
	if a, ok := m.Areas["nen"]; ok && float64(x) >= a[0]-1 && float64(x) < a[0]+a[2] && float64(y) >= a[1]-1 && float64(y) < a[1]+a[3] {
		return false // kept for a lodge
	}
	for j := 0; j < 4; j++ {
		for i := 0; i < 2; i++ {
			if m.Block[min(len(m.Block)-1, y*2+j)][x*2+i] == '#' {
				return false
			}
		}
	}
	return true
}

func (s *State) near(m string, x, y, reach int) int {
	best, bd := -1, reach*reach
	for i, f := range s.Finds {
		if f.Map == m {
			if dx, dy := f.X-x, f.Y-y; dx*dx+dy*dy < bd {
				best, bd = i, dx*dx+dy*dy
			}
		}
	}
	return best
}

// FindAt is the thing on the ground close to a point, or nil.
func (s *State) FindAt(m string, x, y int) *Find {
	if i := s.near(m, x, y, 15); i >= 0 {
		return &s.Finds[i]
	}
	return nil
}

// Gather picks it up.
func (s *State) Gather(f *Find) bool {
	if s.Add(f.ID, 1, 0) > 0 {
		return false
	}
	s.Count["hai"]++
	s.Count["gap:"+f.ID]++
	if f.ID == "sao_mai" {
		s.Count["sao:nui"] = 1
	}
	for i := range s.Finds {
		if &s.Finds[i] == f {
			s.Finds = append(s.Finds[:i], s.Finds[i+1:]...)
			break
		}
	}
	return true
}

// Net puts an insect in the bag.
func (s *State) Net(b *data.Bug) bool {
	if s.Add(b.ID, 1, 0) > 0 {
		return false
	}
	s.Count["bat:"+b.ID]++
	s.Count["con_trung"]++
	return true
}
