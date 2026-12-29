package sim

import "testing"

// TestYears: every farm has another run of years, none is like the one before, and in the long run everything comes round.
func TestYears(t *testing.T) {
	db := farm(t).db
	seen, mixes, wrong, said := map[string]int{}, map[[3]string]int{}, 0, 0
	for seed := range uint64(40) {
		s := New(db, "An", "Heo", seed+1)
		s.Count["sau:mo_thac"] = 5
		for n := 2; n <= 12; n++ {
			s.Day = (n - 1) * YearDays
			s.temper()
			y, old := s.Vintage(), s.vintage(n-1)
			if y == nil || y.N != n {
				t.Fatal("no such year", n)
			}
			for k, id := range y.Is {
				q := db.Trait[id]
				if q == nil || q.Kind != k {
					t.Fatalf("year %d: %q for %d", n, id, k)
				}
				if old.Has(id) {
					t.Errorf("seed %d: year %d is like the one before: %s", seed, n, id)
				}
				seen[id]++
				said++
				if y.Said[k] != id {
					wrong++
					if q := db.Trait[y.Said[k]]; q == nil || q.Kind != k {
						t.Errorf("the elder says %q", y.Said[k])
					}
				}
			}
			mixes[y.Is]++
			if s.Christen(n).Name == "" {
				t.Error("nobody has a name for it", y.Is)
			}
		}
	}
	for _, q := range db.TraitL {
		if seen[q.ID] < 20 {
			t.Errorf("%s has come %d times in 440 years", q.ID, seen[q.ID])
		}
	}
	if p := wrong * 100 / said; p < 14 || p > 26 {
		t.Errorf("the elders are wrong %d times of a hundred", p)
	}
	t.Logf("%d kinds of years of 440, wrong %d of %d", len(mixes), wrong, said)
}

// TestTempers: what a year is said to be like is what happens in it.
func TestTempers(t *testing.T) {
	db := farm(t).db
	wet := func(trait string) (rain, storm, snow, early int) {
		for seed := range uint64(12) {
			s := New(db, "An", "Heo", seed+1)
			s.SetYear(trait)
			for d := s.Day; d < s.Day+YearDays; d++ {
				switch s.roll(d) {
				case "mua":
					rain++
				case "bao", "bao_tuyet":
					storm++
				case "tuyet":
					snow++
					early += b2i(d/DaysInSeason%4 == 2)
				}
			}
		}
		return
	}
	r0, s0, w0, _ := wet("duoc_cu")
	for trait, ok := range map[string]func(r, s, w, e int) bool{
		"han":     func(r, s, w, e int) bool { return r*2 < r0 },
		"mua_dam": func(r, s, w, e int) bool { return r*2 > r0*3 },
		"gio_to":  func(r, s, w, e int) bool { return s*2 > s0*3 },
		"ret_som": func(r, s, w, e int) bool { return e > 5 && w > w0 },
		"dong_am": func(r, s, w, e int) bool { return w*3 < w0*2 },
	} {
		if r, st, w, e := wet(trait); !ok(r, st, w, e) {
			t.Errorf("%s: %d rain, %d storm, %d snow (%d before winter); usual %d %d %d", trait, r, st, w, e, r0, s0, w0)
		}
	}
	// the earth: what does well ripens sooner and brings less
	grown := func(trait string) (n int) {
		for seed := range uint64(6) {
			s := New(db, "An", "Heo", seed+1)
			s.SetYear(trait, "trang_sang", "ham_vui")
			for x := range 30 {
				*s.At(FieldX+x, FieldY) = Tile{K: Tilled, Crop: "khoai_tay", Wet: true}
			}
			for range 5 {
				s.grow()
				s.Day++
				s.soak(false)
			}
			for x := range 30 {
				n += s.At(FieldX+x, FieldY).Age
			}
		}
		return n
	}
	if a, b := grown("duoc_cu"), grown("ca_day"); a*100 < b*125 {
		t.Errorf("roots do well: %d days of growth against %d", a, b)
	}
	s := New(db, "An", "Heo", 1)
	s.SetYear("ca_day", "trang_sang", "ham_vui")
	dear := s.Price("khoai_tay", 0)
	s.SetYear("duoc_cu")
	if s.Price("khoai_tay", 0) >= dear {
		t.Error("everybody has potatoes, and still they are as dear")
	}
	s.SetYear("hoa_thuan")
	s.Warm("ong_thuan", 100)
	if n := s.Rel("ong_thuan").Pts; n != 140 {
		t.Error("a year of peace: 100 are worth", n)
	}
	// caterpillars stop a plant until somebody picks them
	s.SetYear("sau_ray")
	for x := range 40 {
		*s.At(FieldX+x%20, FieldY+x/20) = Tile{K: Tilled, Crop: "bap_cai", Age: 3, Bug: true}
	}
	s.pests(s.Rand())
	if got := s.At(FieldX, FieldY); got.Age != 2 {
		t.Error("a caterpillar sat on it, and it has grown:", got.Age)
	}
	if !s.PickPests(s.At(FieldX, FieldY)) || s.At(FieldX, FieldY).Bug || s.PickPests(s.At(FieldX, FieldY)) {
		t.Error("picking caterpillars")
	}
}

// TestWarmWinter: what stands in the field in autumn lives on, and dies when the cold comes after all.
func TestWarmWinter(t *testing.T) {
	s := New(farm(t).db, "An", "Heo", 3)
	s.SetYear("dong_am")
	s.Day = YearDays + 3*DaysInSeason - 1
	*s.At(FieldX, FieldY) = Tile{K: Tilled, Crop: "ca_rot", Age: 2}
	for s.Day < YearDays+3*DaysInSeason+11 {
		s.Sleep(false)
		if s.At(FieldX, FieldY).Dead {
			t.Fatal("dead on winter day", s.Date())
		}
	}
	s.At(FieldX+5, FieldY).K = Tilled
	if n, why := s.Sow(s.Plot("nong_trai"), "ca_rot", FieldX+5, FieldY); n == 0 {
		t.Error("nothing can be sown:", why)
	}
	s.Sleep(false)
	if s.Date() != 13 || !s.At(FieldX, FieldY).Dead {
		t.Error("winter day", s.Date(), "and it still stands")
	}
}

// TestCustoms: two people ask, the village raises its hands, what has more of them holds for a year and is looked at again.
func TestCustoms(t *testing.T) {
	db := farm(t).db
	if len(db.CustomL) == 0 {
		t.Skip("nothing written yet")
	}
	had, kept, dropped, none, leaning := map[string]int{}, 0, 0, 0, 0
	for seed := range uint64(30) {
		s := New(db, "An", "Heo", seed+1)
		for i, p := range db.Folk {
			s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, i%8*100
		}
		for _, k := range []string{"ban_cho", "don_rung", "till", "cau"} { // he has done a little of everything
			s.Count[k] = 10
		}
		for n := 3; n <= 10; n++ {
			s.Day = (n-1)*YearDays + 3*DaysInSeason + 23
			s.temper()
			s.motions()
			s.Day = n*YearDays - 1
			if l, well := s.Review(); l != nil {
				if s.Uphold(l, well); well {
					kept++
				} else {
					dropped++
				}
				if q, _ := s.Review(); q == l {
					t.Fatal("the same custom twice in one night")
				}
			}
			if len(s.Motions) != 2 || s.Motions[0].ID == s.Motions[1].ID || s.Motions[0].By == s.Motions[1].By {
				t.Fatalf("seed %d year %d: %v", seed, n, s.Motions)
			}
			a, _ := s.Hands(0)
			a1, _ := s.Hands(1)
			a2, _ := s.Hands(2)
			if len(a1) > len(a) || len(a2) < len(a) {
				leaning++
			}
			if len(a1) < len(a) || len(a2) > len(a) {
				t.Error("speaking for something costs hands")
			}
			one, two := s.Hands(int(seed) % 3)
			l := s.Resolve(one, two)
			if l == nil {
				none++
				continue
			}
			had[l.ID]++
			if s.Day++; s.Law(l.ID) == nil {
				t.Error("voted, and not in force on New Year's day:", l.ID)
			}
			if len(s.Laws) > maxLaws {
				t.Error("too many customs", len(s.Laws))
			}
		}
	}
	t.Logf("%d customs of %d have been voted for; kept %d, dropped %d, none %d; the player's word changed %d of 240", len(had), len(db.CustomL), kept, dropped, none, leaning)
	for _, c := range db.CustomL {
		if had[c.ID] == 0 {
			t.Errorf("%s never wins", c.ID)
		}
	}
	if none > 24 {
		t.Error("nobody cares too often:", none)
	}
}
