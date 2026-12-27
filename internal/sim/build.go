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

// Offers lists what the carpenter can build now.
func (s *State) Offers() []*data.Project {
	var o []*data.Project
	for _, p := range s.db.Projects {
		if p.ID == "thay_kinh" && s.Count["kinh_vo"] == 0 {
			continue
		}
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
	case s.Stock("go") < p.Wood:
		return fmt.Sprintf("Cần %d gỗ, mới có %d.", p.Wood, s.Stock("go"))
	case s.Stock("da") < p.Stone:
		return fmt.Sprintf("Cần %d đá, mới có %d.", p.Stone, s.Stock("da"))
	case s.Money < p.Cost:
		return "Không đủ tiền công."
	}
	s.Money -= p.Cost
	s.Draw("go", p.Wood)
	s.Draw("da", p.Stone)
	s.Job = &Job{p.ID, s.Day + p.Days}
	return ""
}

// finish raises what is due this morning.
func (s *State) finish() {
	if s.Job == nil || s.Day < s.Job.End {
		return
	}
	s.Built = s.Job.ID
	s.Job = nil
	for _, p := range s.db.Projects {
		if p.ID == s.Built {
			s.Raise(p)
		}
	}
}

// Raise is a building finished.
func (s *State) Raise(p *data.Project) {
	s.Count["xay:"+p.ID] = 1
	switch p.ID {
	case "nha2", "nha3", "nha4":
		s.Count["nha"] = int(p.ID[3] - '1')
	case "nha_kinh":
		s.Glass = make([]Tile, GlassW*GlassH)
		for i := range s.Glass {
			s.Glass[i].K = Bare
		}
	case "thay_kinh": // can be needed again
		s.Count["xay:thay_kinh"], s.Count["kinh_vo"] = 0, 0
	}
	s.furnish(p)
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
		s.Rooms = append(s.Rooms, Placed{ID: "chum_to", Out: true})
	case "bep_chao", "bep_lo", "bep_xay":
		s.Count["bep:"+id[4:]] = 1
	case "ban_chai", "binh_sua", "keo_xen":
		s.Count["co:"+id] = 1
	case "cam_ga":
		s.Grain += 10
	case "bo_co":
		s.Fodder += 10
	case "thung_ong":
		s.Hives = append(s.Hives, Hive{})
	case "nong_tre":
		s.Trays = append(s.Trays, Tray{})
		s.Rooms = append(s.Rooms, Placed{ID: "nong_tam", Out: true})
	}
}

// night is everything that happens to labour between two days.
func (s *State) night(r *rand.Rand) {
	s.floors = nil
	s.regrow(r, false)
	s.spawn(r)
	s.finish()
}
