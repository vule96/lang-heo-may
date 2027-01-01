package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
)

// Log is a stump or a rock out in the open, on one tile of its map. It stays until somebody breaks it.
type Log struct {
	Map  string `json:"m"`
	X, Y int
	K    uint8 `json:"k"` // Stump, BigStump, Stone, Rock or Boulder
	Hits uint8 `json:"h,omitempty"`
}

// Tool is what breaks it.
func (l *Log) Tool() string {
	if l.K == Stump || l.K == BigStump {
		return "riu"
	}
	return "bua"
}

// stands says how many of a kind a map has when it is full.
type stands struct {
	Map string
	K   uint8
	N   int
}

var woods = []stands{
	{"rung", Stump, 6}, {"rung", BigStump, 2}, {"nui", Stump, 3}, {"nui", BigStump, 1}, {"xom_tren", Stump, 2},
	{"nui", Stone, 4}, {"nui", Rock, 2}, {"nui", Boulder, 1}, {"doi_che", Stone, 3}, {"rung", Rock, 1},
}

// regrow brings back a stump or a rock here and there; all = fill every place at once.
func (s *State) regrow(r *rand.Rand, all bool) {
	for _, w := range woods {
		n := 0
		for _, l := range s.Logs {
			if l.Map == w.Map && l.K == w.K {
				n++
			}
		}
		for ; n < w.N; n++ {
			if s.plantLog(r, w.Map, w.K); !all && r.IntN(100) < 6000/max(60, s.Pct("go")) {
				break
			}
		}
	}
}

// plantLog looks for a tile with free ground all round, away from every path and place.
func (s *State) plantLog(r *rand.Rand, id string, k uint8) {
	m := s.db.Maps[id]
	for try := 0; try < 120; try++ {
		x, y := 2+r.IntN(m.W-4), 3+r.IntN(m.H-6)
		if s.LogAt(id, x, y) != nil || !m.Reached(x, y) || !clear(m, x, y) || m.Behind(x*16+8, y*16+12) || s.near(id, x*16+8, y*16+12, 24) >= 0 {
			continue
		}
		s.Logs = append(s.Logs, Log{Map: id, X: x, Y: y, K: k})
		return
	}
}

// clear: grass on the three by three tiles about this one, nothing in the way, no spot and no door near.
func clear(m *data.Map, x, y int) bool {
	for j := y - 1; j <= y+1; j++ {
		for i := x - 1; i <= x+1; i++ {
			if m.Ground[j][i] != 'g' || !open2(m, i, j) {
				return false
			}
		}
	}
	far := func(px, py float64) bool {
		dx, dy := px-float64(x*16+8), py-float64(y*16+8)
		return dx*dx+dy*dy > 40*40
	}
	for _, q := range m.Spots {
		sx, _ := q[0].(float64)
		sy, _ := q[1].(float64)
		if !far(sx, sy) {
			return false
		}
	}
	return true
}

// LogAt is the stump or rock on a tile of a map, or nil.
func (s *State) LogAt(m string, x, y int) *Log {
	for i := range s.Logs {
		if l := &s.Logs[i]; l.X == x && l.Y == y && l.Map == m {
			return l
		}
	}
	return nil
}

// Woods is the open country as something to swing a tool at.
type Woods struct{ Map string }

// strike treats the log as a plot of one tile, so that it breaks like those on the farm.
func (w Woods) strike(s *State, tool string, power, x, y int) Work {
	l := s.LogAt(w.Map, x, y)
	if l == nil || tool != "riu" && tool != "bua" {
		return Work{}
	}
	p := Plot{X: x, Y: y, W: 1, H: 1, T: []Tile{{K: l.K, Hits: l.Hits}}}
	o := p.strike(s, tool, power, x, y)
	if l.Hits = p.T[0].Hits; p.T[0].K == Bare {
		for i := range s.Logs {
			if &s.Logs[i] == l {
				s.Logs = append(s.Logs[:i], s.Logs[i+1:]...)
				break
			}
		}
		s.Count["don_rung"]++
	}
	return o
}
