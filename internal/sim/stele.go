package sim

import "strings"

// An old stone lies about in nine pieces, eight of them on this side of the fields. Which one turns up when is for the
// weather, the animals and the neighbours to decide (data/bat_ngo/bia.txt); what stands on them is in data/bia.txt.

// Here is how many pieces lie in this village.
const Here = 8

// Pieces tells how many have been found.
func (s *State) Pieces() int { return s.Count["bia"] }

// Mounted tells whether a piece, 1 to 9, stands in the frame.
func (s *State) Mounted(i int) bool { return s.Count["ghep_bia"]>>i&1 == 1 }

// Legend reads the stone as far as it goes: its face or, what only the masons see, its back. A gap is three dots.
func (s *State) Legend(back bool) string {
	var l []string
	for i, q := range s.db.Stone {
		w := q.Face
		if back {
			w = q.Back
		}
		if s.Count["manh:"+number(i+1)] == 0 {
			if w = "…"; len(l) > 0 && l[len(l)-1] == w {
				continue
			}
		}
		l = append(l, w)
	}
	return strings.Join(l, " ")
}

// find notes a piece, once.
func (s *State) find(i int) {
	if k := "manh:" + number(i); s.Count[k] == 0 {
		s.Count[k], s.Count["bia_ngay"] = s.Day+1, s.Day+1
		s.Count["bia"]++
	}
}

// mount puts everything that has been found into the frame.
func (s *State) mount() {
	for i := 1; i <= len(s.db.Stone); i++ {
		if s.Count["manh:"+number(i)] > 0 {
			s.Count["ghep_bia"] |= 1 << i
		}
	}
}
