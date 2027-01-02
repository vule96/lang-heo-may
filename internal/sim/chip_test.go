package sim

import "testing"

// Nobody gives before the player has. Then the village carries its share of each kind, within two or three months, and no more.
func TestVillageChipsIn(t *testing.T) {
	for _, friends := range []int{0, 500} {
		s := farm(t)
		s.Count["dem:canh:cho_chat"], s.Count["canh:cho_chat"] = 1, 1
		for _, p := range s.db.Folk {
			s.Rel(p.ID).Pts = friends
		}
		for range 14 {
			s.Sleep(false)
		}
		for _, p := range s.db.Publics {
			if s.Begun(p) || len(s.Gave(p, 0)) > 0 {
				t.Fatalf("%s: somebody gives before the player", p.ID)
			}
		}
		for _, p := range s.db.Publics {
			s.Money = 1000
			if s.Donate(p, "tien", 1000) != 1000 {
				t.Fatalf("%s: does not take the money", p.ID)
			}
			weeks, all := 0, map[string]bool{}
			share := func() (n int) {
				for _, k := range []string{"go", "da", "tien"} {
					if s.Shared(p, k) >= needs(p, k)*VillageShare/100 {
						n++
					}
				}
				return n
			}
			for share() < 3 && weeks < 20 {
				for range 7 {
					s.Sleep(false)
				}
				weeks++
				l := s.Gave(p, 6)
				for _, c := range l {
					if !s.Lives(c.Who) {
						t.Errorf("%s: %s does not live here", p.ID, c.Who.ID)
					}
					all[c.Who.ID] = true
				}
				if weeks == 1 && (len(l) < 4 || l[len(l)-1].What != "loi") {
					t.Errorf("%s: %d households on the first Sunday", p.ID, len(l))
				}
			}
			for range 21 {
				s.Sleep(false)
			}
			for _, k := range []string{"go", "da", "tien"} {
				if got, most := s.Shared(p, k), needs(p, k)*VillageShare/100; got != most {
					t.Errorf("%s: %d %s of %d", p.ID, got, k, most)
				}
			}
			t.Logf("friends %d, %s: %d weeks, %d households", friends, p.ID, weeks, len(all))
			if weeks < 3 || weeks > 13 {
				t.Errorf("%s: %d weeks", p.ID, weeks)
			}
			// the player has given nearly all: the village only fills what is left, and the men begin
			s.Count["lang:"+p.ID] = s.Day + 1
		}
	}
	s := farm(t)
	p := s.db.Publics[0]
	s.Count["gop:cau:go"], s.Count["gop:cau:da"], s.Count["gop:cau:tien"] = p.Wood-1, p.Stone, p.Cost
	for range 8 {
		s.Sleep(false)
	}
	if s.Lacks(p, "go") != 0 || s.Count["gop:cau:go"] != p.Wood || s.Public == nil && !s.Stands("cau") {
		t.Error("the last log does not set the men to work")
	}
}
