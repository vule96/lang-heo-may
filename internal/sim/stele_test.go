package sim

import (
	"heomay"
	"heomay/internal/data"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// play does to a farm what a scene about the old stone does.
func play(s *State, id string) {
	for _, l := range s.db.Cuts[id] {
		w := strings.Fields(l)
		switch {
		case w[0] == "lam" && (w[1] == "manh" || w[1] == "ghep_bia"):
			s.Do(w[1], w[2:]...)
		case w[0] == "sau" && strings.HasPrefix(w[2], "bia_"):
			n, _ := strconv.Atoi(w[1])
			s.After(n, w[2])
		case l == "co bia_xong 1":
			s.Count["bia_xong"] = 1
		}
	}
}

// The old stone comes together piece by piece: the doorstep first, the largest last, the others as the seasons will, never
// two within seventy days, and in every village before the seventh year is over. One piece is not here.
func TestStele(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	orders, late := map[string]bool{}, 0
	const farms = 24
	for seed := range farms {
		s := New(db, "Vũ", "Heo May", uint64(seed+1))
		var order []string
		last, done := -99, 0
		for s.Day < 7*YearDays && done == 0 {
			s.Money, s.Fodder = 20000, 100
			s.Sleep(false)
			had := s.Pieces()
			for _, m := range s.Morn {
				if id, ok := strings.CutPrefix(m, "chuyen:"); ok {
					s.Begin(db.Omen[id])
					play(s, id)
				}
			}
			if o := db.Omen[s.Omen]; o != nil {
				s.Begin(o)
				play(s, o.ID)
			}
			switch n := s.Pieces(); {
			case n > had+1:
				t.Fatalf("farm %d: %d pieces on one day", seed, n-had)
			case n > had:
				for i := 1; i <= 9; i++ {
					if k := strconv.Itoa(i); s.Count["manh:"+k] == s.Day+1 {
						order = append(order, k)
					}
				}
				if s.Day-last < 70 && n < Here {
					t.Errorf("farm %d: pieces on day %d and %d", seed, last, s.Day)
				}
				last = s.Day
			}
			if s.Count["bia_xong"] > 0 {
				done = s.Day
			}
		}
		if done == 0 {
			t.Errorf("farm %d: %v after seven years", seed, order)
			continue
		}
		if len(order) != Here || order[0] != "6" || order[Here-1] != "1" || slices.Contains(order, "9") {
			t.Errorf("farm %d: %v", seed, order)
		}
		for i := 1; i <= 9; i++ {
			if s.Mounted(i) != (i < 9) {
				t.Errorf("farm %d: piece %d", seed, i)
			}
		}
		if q := s.Legend(true); q != "Tôi đập theo vân. Hết giận thì ghép …" {
			t.Errorf("on its back: %s", q)
		}
		orders[strings.Join(order, "")] = true
		late = max(late, done)
	}
	if len(orders) < farms/2 {
		t.Errorf("only %d ways to find it", len(orders))
	}
	t.Logf("%d ways for %d farms, the last of them whole on day %d", len(orders), farms, late)
}
