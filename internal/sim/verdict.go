package sim

import (
	"heomay/internal/data"
	"slices"
)

// Rich is the income of three years that nobody in the valley can beat.
const Rich = 450_000

// Mark is how well the farmer has done on one of the eight sides of data/hop_lang.txt, of a hundred.
func (s *State) Mark(side string) int {
	part := func(have, need, worth int) int { return worth * min(have, need) / need }
	n := 0
	switch side {
	case "ruong":
		n = part(s.Filled(s.db.Leaves[0]), 28, 60) + part(s.Count["pick"], 1500, 40)
	case "tien":
		n = part(s.Earned, Rich, 100)
	case "vat":
		hearts, medals := 0, 0
		for _, b := range s.Beasts {
			hearts += b.Hearts()
			if b.Medal {
				medals++
			}
		}
		n = part(hearts, 80, 90) + part(medals, 2, 10)
	case "tinh":
		n = part(s.Friends(), 40, 100)
	case "nha":
		things := 0
		for _, r := range s.Rooms {
			if !r.Out {
				things++
			}
		}
		n = part(s.Count["nha"], 3, 30) + part(len(s.Kids), 2, 25) + part(things, 10, 10)
		if s.Wife != nil && s.Wife.Gone == 0 {
			n += 35
		}
	case "hoi":
		n = part(s.Count["di_hoi"], 40, 60) + part(s.Count["thang_hoi"], 16, 40)
	case "suu_tam":
		for _, f := range s.db.Leaves {
			n += part(s.Filled(f), f.Goal, 100)
		}
		n = min(100, n/len(s.db.Leaves)*10/8) // four fifths of the book are as good as all of it
	case "gop":
		up, all := 0, 0
		for _, p := range s.db.Publics {
			all += b2i(!p.Extra)
			up += b2i(s.Stands(p.ID))
		}
		n = part(up, all, 60) + part(s.Count["giup"], 30, 25) + part(s.Count["lam_thue_tong"], 8, 15)
	}
	return n
}

// Friends is the number of people of the village who hold him dear.
func (s *State) Friends() int {
	n := 0
	for _, p := range s.db.Folk {
		if p.Kind == "" && s.Rel(p.ID).Hearts() >= 5 {
			n++
		}
	}
	return n
}

// spirits tells how fond the lady of the spring and the little people are of him, of a hundred.
func (s *State) spirits() int {
	n, all := 0, 0
	for _, p := range s.db.Folk {
		if p.Kind == "ti_hon" {
			all += 5
			n += min(5, s.Rel(p.ID).Hearts())
		}
	}
	return 50*n/max(1, all) + 5*min(10, s.Rel("nang_nguon").Hearts())
}

// Verdict is the way the three years turn out: the title he deserves most among those he has not been given yet.
func (s *State) Verdict() *data.End {
	m, sum, low := map[string]int{}, 0, 100
	for _, q := range s.db.Sides {
		m[q.ID] = s.Mark(q.ID)
		sum += m[q.ID]
		low = min(low, m[q.ID])
	}
	avg := sum / len(s.db.Sides)
	built := !slices.ContainsFunc(s.db.Publics, func(p *data.Public) bool { return !s.Stands(p.ID) && !p.Extra })
	// how far beyond what the title asks for; below zero = not deserved
	worth := map[string]int{
		"nguoi_cua_lang": min(avg-72, low-50) + 60, // the best of all, where it is deserved
		"vua_cho":        m["tien"] - 90,
		"mai_nha":        min(m["nha"]-80, m["vat"]-50),
		"ban_cua_lang":   m["tinh"] - 99,
		"tay_san":        m["suu_tam"] - 80,
		"dung_lai":       m["gop"] - 78,
		"giu_suoi":       s.spirits() - 75,
	}
	if min(avg-72, low-50) < 0 {
		worth["nguoi_cua_lang"] = -1
	}
	if !built {
		worth["dung_lai"] = -1
	}
	if s.Wife == nil || len(s.Kids) == 0 {
		worth["mai_nha"] = -1
	}
	var best *data.End
	top := -1
	for _, e := range s.db.Ends {
		w, ok := worth[e.ID]
		if !ok || w < 0 {
			continue
		}
		if s.Count["ket:"+e.ID] == 0 {
			w += 1000
		}
		if w > top {
			best, top = e, w
		}
	}
	switch {
	case best != nil:
		return best
	case avg < 14:
		return s.db.End("chia_tay")
	}
	return s.db.End("them_nam")
}

// visit lets the mayor come by early in the morning: the day before a year ends, and after a meeting nobody came to.
func (s *State) visit() {
	switch last := s.Season() == 3 && s.Date() == DaysInSeason-1; {
	case last && s.Year() < 3:
		s.Morn = append(s.Morn, "ghe_tham")
	case last && s.Count["hop_lang"] == 0:
		s.Morn = append(s.Morn, "nhac_hop")
	case s.Year() > 3 && s.Season() == 0 && s.Date() == 1 && s.Count["hop_lang"] == 0:
		s.Morn = append(s.Morn, "hop_lang_muon")
	}
}

// Meets tells whether the village sits down tonight to judge the farm: at the end of the third year and of every later one.
func (s *State) Meets() bool {
	return s.Year() >= 3 && s.Season() == 3 && s.Date() == DaysInSeason && s.Count["hop_lang"] != s.Year()
}

// Judge writes the verdict down.
func (s *State) Judge() *data.End {
	e := s.Verdict()
	s.Count["hop_lang"] = s.Year()
	if s.Season() == 0 { // he has not come, and they tell him in the morning after
		s.Count["hop_lang"]--
	}
	s.Count["ket:"+e.ID]++
	return e
}
