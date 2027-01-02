package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
)

// The village gives its share once the player has begun: a few households every Sunday, until they have carried VillageShare
// of each kind. The rest stays with the player.
const VillageShare = 30 // percent

// chipSlices is how many plain gifts make up the whole share; friends from chipHearts on give two at once.
const chipSlices, chipHearts = 11, 3

func needs(p *data.Public, what string) int {
	return map[string]int{"go": p.Wood, "da": p.Stone, "tien": p.Cost}[what]
}

// Begun tells whether anything lies there for a work that is not finished.
func (s *State) Begun(p *data.Public) bool {
	return !s.Stands(p.ID) && s.Count["gop:"+p.ID+":go"]+s.Count["gop:"+p.ID+":da"]+s.Count["gop:"+p.ID+":tien"] > 0
}

// Shared is what the village has given so far.
func (s *State) Shared(p *data.Public, what string) int {
	return s.Count["lang_gop:"+p.ID+":"+what]
}

// Gave lists who has given to a work within the last days, 0 = ever. Those with nothing but advice stand last.
func (s *State) Gave(p *data.Public, days int) (l []data.Chip) {
	for _, loi := range []bool{false, true} {
		for _, c := range s.db.Chips {
			if k := "nha_gop:" + p.ID + ":" + c.Who.ID; (c.What == "loi") == loi && s.Count[k] > 0 && (days == 0 || s.Recent(k, days)) {
				l = append(l, c)
			}
		}
	}
	return l
}

// chipIn is the village's Sunday.
func (s *State) chipIn() {
	if s.Weekday() != 6 || s.Public != nil {
		return
	}
	for _, p := range s.Works() {
		if !s.Begun(p) {
			continue
		}
		r := rand.New(rand.NewPCG(s.Seed+61, uint64(s.Day)))
		left, kinds, gave := 3+r.IntN(3), map[string]int{}, false
		first := len(s.Gave(p, 0)) == 0
		for round := range 2 { // one of each kind first, so that no heap is forgotten
			for _, i := range r.Perm(len(s.db.Chips)) {
				c := s.db.Chips[i]
				k := "nha_gop:" + p.ID + ":" + c.Who.ID
				room := min(needs(p, c.What)*VillageShare/100-s.Shared(p, c.What), s.Lacks(p, c.What))
				if left == 0 || room <= 0 || !s.Lives(c.Who) || s.Recent(k, 8) || round == 0 && kinds[c.What] > 0 {
					continue
				}
				n := max(1, needs(p, c.What)*VillageShare/100/chipSlices)
				if s.Rel(c.Who.ID).Hearts() >= chipHearts {
					n *= 2
				}
				n = min(n, room)
				s.Count["gop:"+p.ID+":"+c.What] += n
				s.Count["lang_gop:"+p.ID+":"+c.What] += n
				s.Count[k] = s.Day + 1
				kinds[c.What]++
				left--
				gave = true
			}
		}
		if gave && first {
			for _, c := range s.db.Chips {
				if c.What == "loi" {
					s.Count["nha_gop:"+p.ID+":"+c.Who.ID] = s.Day + 1
				}
			}
		}
		if gave {
			s.enough(p)
			return
		}
	}
}

// enough sets the men to work once nothing is missing.
func (s *State) enough(p *data.Public) {
	if s.Lacks(p, "go")+s.Lacks(p, "da")+s.Lacks(p, "tien") == 0 {
		s.Public = &Job{p.ID, s.Day + p.Days}
	}
}
