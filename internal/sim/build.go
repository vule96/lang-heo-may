package sim

import (
	"fmt"
	"heomay/internal/data"
	"math/rand/v2"
)

// Job is what the carpenters are working on.
type Job struct {
	ID  string
	End int // the morning it stands
}

// Placed is a piece of furniture in one's own house: X, Y is its lower left corner. Out = still in the store room.
type Placed struct {
	ID   string `json:"i"`
	X, Y int
	Out  bool `json:"o,omitempty"`
}

// Offers lists what the carpenter can build now.
func (s *State) Offers() []*data.Project {
	var o []*data.Project
	for _, p := range s.db.Projects {
		if s.Count["xay:"+p.ID] == 0 && (p.After == "" || s.Count["xay:"+p.After] > 0) {
			o = append(o, p)
		}
	}
	return o
}

// Hire starts a building. "" = agreed.
func (s *State) Hire(p *data.Project) string {
	switch {
	case s.Job != nil:
		return "Đang dở việc kia mà. Làm xong đã."
	case s.Has("go") < p.Wood:
		return fmt.Sprintf("Cần %d gỗ, mới có %d.", p.Wood, s.Has("go"))
	case s.Has("da") < p.Stone:
		return fmt.Sprintf("Cần %d đá, mới có %d.", p.Stone, s.Has("da"))
	case s.Money < p.Cost:
		return "Không đủ tiền công."
	}
	s.Money -= p.Cost
	s.Take("go", p.Wood)
	s.Take("da", p.Stone)
	s.Job = &Job{p.ID, s.Day + p.Days}
	return ""
}

// finish raises what is due this morning.
func (s *State) finish() {
	if s.Job == nil || s.Day < s.Job.End {
		return
	}
	id := s.Job.ID
	s.Job = nil
	s.Count["xay:"+id] = 1
	s.Count["xong"] = s.Day + 1
	s.Built = id
	switch id {
	case "nha2", "nha3", "nha4":
		s.Count["nha"] = int(id[3] - '1')
		for i := range s.Rooms { // everything goes to the store room until it is set out again
			s.Rooms[i].Out = true
		}
	case "nha_kinh":
		s.Glass = make([]Tile, GlassW*GlassH)
		for i := range s.Glass {
			s.Glass[i].K = Bare
		}
	}
}

// Grow enlarges the bag, the chest, the fridge or the rack, or puts a tool in the kitchen.
func (s *State) upgrade(id string) {
	more := func(l *[]Stack, n int) { *l = append(*l, make([]Stack, n)...) }
	switch id {
	case "gui_may", "gui_song":
		more(&s.Bag, 8)
	case "ruong_lim":
		more(&s.Chest, 40)
	case "tu_lanh_lon":
		more(&s.Fridge, 24)
	case "kho_do":
		more(&s.Rack, 8)
	case "chum_sanh":
		s.Jars = append(s.Jars, Jar{})
	case "bep_chao", "bep_lo", "bep_xay":
		s.Count["bep:"+id[4:]] = 1
	}
}

// night is everything that happens to labour between two days.
func (s *State) night(r *rand.Rand) {
	s.floors = nil
	s.spawn(r)
	s.finish()
}
