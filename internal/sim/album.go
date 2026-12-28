package sim

import "heomay/internal/data"

// tallies says under which name the farm counts what belongs on a page of the collection book.
var tallies = map[string]string{"cay": "gat:", "ca": "bat:", "khoang": "dao:", "mon": "nau:", "con_trung": "bat:", "hai_luom": "gap:", "chuyen": "chuyen_lan:"}

// Found is how often a thing on a page has been brought home, or a story lived through.
func (s *State) Found(f *data.Leaf, id string) int { return s.Count[tallies[f.ID]+id] }

// Filled is how many places of a page are taken.
func (s *State) Filled(f *data.Leaf) int {
	n := 0
	for _, id := range f.IDs {
		if s.Found(f, id) > 0 {
			n++
		}
	}
	return n
}

// Due is the present that waits for a page: 1 when half of it is full, 2 when all of it is, 0 for none.
func (s *State) Due(f *data.Leaf) int {
	n, had := s.Filled(f), s.Count["qua_trang:"+f.ID]
	switch {
	case n >= f.Goal && had < 2:
		return 2
	case n >= (f.Goal+1)/2 && had < 1:
		return 1
	}
	return 0
}

// Claim takes the present; whoever has filled a page before asking for the first half gets both.
func (s *State) Claim(f *data.Leaf) []data.Give {
	var l []data.Give
	if s.Due(f) > 0 && s.Count["qua_trang:"+f.ID] == 0 {
		l = append(l, f.Half...)
	}
	if s.Due(f) == 2 {
		l = append(l, f.Full...)
		s.Count["loc:"+f.ID] = 1
	}
	s.Count["qua_trang:"+f.ID] = max(s.Due(f), s.Count["qua_trang:"+f.ID])
	s.Reward(l)
	return l
}

// boon tells whether the reward of a full page is at work.
func (s *State) boon(leaf string) bool { return s.Count["loc:"+leaf] > 0 }

// recall fills the book of a farm that was begun before there was one, from what it has sold and still owns.
func (s *State) recall() {
	if s.Count["so_suu_tam"] > 0 {
		return
	}
	s.Count["so_suu_tam"] = 1
	have := map[string]int{}
	for _, l := range [3][]Stack{s.Bag, s.Chest, s.Fridge} {
		for _, b := range l {
			have[b.ID] += b.N
		}
	}
	for _, f := range s.db.Leaves {
		if f.ID != "cay" && f.ID != "khoang" {
			continue
		}
		for _, id := range f.IDs {
			if n := have[id] + s.Count["ship:"+id]; n > 0 {
				s.Count[tallies[f.ID]+id] = n
			}
		}
	}
}
