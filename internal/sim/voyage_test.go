package sim

import (
	"heomay"
	"heomay/internal/data"
	"maps"
	"slices"
	"testing"
)

func load(t *testing.T) *data.DB {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func items(db *data.DB) (l []*data.Item) {
	for _, id := range slices.Sorted(maps.Keys(db.Items)) {
		l = append(l, db.Items[id])
	}
	return l
}

// Ten years at the landing, for somebody who comes down there every time, and for somebody who never does.
func TestVoyagesOfTenYears(t *testing.T) {
	db := load(t)
	for seed := range uint64(6) {
		s := New(db, "Vũ", "Heo May", seed+1)
		s.Day = 60
		s.Count["lang:ben"], s.Count["lang:dinh"] = 60, 50
		s.Attach(db)
		opened := map[string]int{}
		trips, days := map[string]int{}, 0
		odd := map[string]int{}
		stalls := 0
		for s.Day < 60+10*YearDays {
			s.Stam, s.Tired = s.StamMax, 0
			s.Sleep(false)
			s.Morn = nil
			l := s.Moored("song")
			if len(l) > 2 || len(l) == 2 && l[0].At == l[1].At {
				t.Fatalf("seed %d day %d: %d boats at two berths", seed, s.Day, len(l))
			}
			if f := s.Feast(); f != nil && f.Map == "ben_thuyen" && len(l) > 0 {
				t.Errorf("seed %d day %d: a boat lies in the way of %s", seed, s.Day, f.ID)
			}
			if len(l) > 0 {
				days++
			}
			for _, v := range slices.Concat(l, s.Moored("nui")) {
				who := s.From(v)
				if v.Day != s.Day {
					continue
				}
				trips[who.ID]++
				odd[v.Odd]++
				if opened[who.ID] == 0 {
					for id, d := range opened {
						if s.Day-d < between-8 {
							t.Errorf("seed %d: %s and %s open within %d days", seed, id, who.ID, s.Day-d)
						}
					}
					opened[who.ID] = s.Day
				}
				if v.Load != "" && (v.Odd != "nham" || v.Load == who.ID || db.Land(v.Load) == nil) {
					t.Errorf("%+v", v)
				}
				if n := len(s.Cargo(v)); n < 4 {
					t.Errorf("%s has only %d goods", who.ID, n)
				}
				if who.Kind == "beo" && s.Riddle(v) == nil && v.Odd != "nuoc" || who.Kind == "hom" && s.Locked(v) == nil {
					t.Errorf("%s has nothing to ask: %+v", who.ID, v)
				}
				// he is met, and his way of doing business has its turn
				if s.Count["ghe:"+who.ID]++; v.Odd == "nuoc" {
					s.Count["canh:ghe_xeo_dua"] = 1
					continue
				}
				if q := s.Riddle(v); who.Kind == "beo" && q != nil {
					s.Count["beo:"+q.ID] = s.Day + 1
					s.Further(who.ID, q.Step)
				}
				if c := s.Locked(v); who.Kind == "hom" && c != nil {
					s.Count["hom:"+c.ID] = s.Day + 1
				}
			}
			if b := s.Bazaar; b != nil && b.Day == s.Day {
				for _, id := range b.Stands {
					if db.Land(id) != nil {
						stalls++
					}
				}
			}
		}
		for _, l := range db.Lands {
			if d := opened[l.ID]; d == 0 || d > 60+2*YearDays {
				t.Errorf("seed %d: %s opens on day %d", seed, l.ID, d)
			}
			if trips[l.ID] < 14 {
				t.Errorf("seed %d: %s comes only %d times in ten years", seed, l.ID, trips[l.ID])
			}
		}
		if odd["nuoc"] != 1 || odd["tre"] == 0 || odd["ket"] == 0 || odd["nham"] == 0 || odd["hai"] == 0 {
			t.Errorf("seed %d: %v", seed, odd)
		}
		if stalls < 6 {
			t.Errorf("seed %d: they bring their goods to the market only %d times", seed, stalls)
		}
		if days < 10*YearDays/7 || days > 10*YearDays/2 {
			t.Errorf("seed %d: a boat at the landing on %d of %d days", seed, days, 10*YearDays)
		}
		t.Logf("seed %d: opened %v, trips %v, odd %v, on %d days, stands %d", seed, opened, trips, odd, days, stalls)
	}
	s := New(db, "Vũ", "Heo May", 3) // nobody ever goes there: only the first one keeps trying
	s.Day = 60
	s.Count["lang:ben"] = 60
	n := 0
	for range 200 {
		s.Sleep(false)
		for _, v := range s.Boats {
			if v.Odd != "nuoc" && s.From(v).Way == "song" || v.Land != db.Lands[0].ID {
				t.Fatalf("%s comes before anybody has met the first one", v.Land)
			}
			if v.Day == s.Day {
				n++
			}
		}
	}
	if n < 8 {
		t.Errorf("he tries only %d times", n)
	}
}

// Whatever is sent away brings an answer, which is never worth less than the thing itself.
func TestAnswers(t *testing.T) {
	db := load(t)
	seen := map[string]bool{}
	for _, l := range db.Lands {
		for _, i := range items(db) {
			if i.Gear() || i.Kind == "ky_vat" || i.Kind == "hat" || i.Kind == "dat" || i.Price < 10 {
				continue
			}
			for q := range 4 {
				s := New(db, "Vũ", "Heo May", 9)
				s.Day = 200 + q*7
				a, gifts := s.Answer(l.ID, i.ID, q)
				seen[a.ID] = true
				worth := 0
				for _, g := range gifts {
					if g.ID == "tien" {
						worth += g.N
					} else if w := db.Items[g.ID]; w != nil {
						worth += g.N * max(w.Price, w.Buy/3)
					}
				}
				if had := s.Price(i.ID, q); worth < had*12/10 || worth > had*32/10+260 {
					t.Errorf("%s sends for %s (%d stars, %d xu): %v, worth %d", l.ID, i.ID, q, had, gifts, worth)
				}
			}
		}
	}
	for _, a := range db.Answers {
		if !seen[a.ID] && a.Step == 0 && len(a.When) == 0 {
			s := New(db, "Vũ", "Heo May", 9)
			ok := false
			for d := range 60 { // the lot has not fallen on it yet
				s.Day = 100 + d
				for _, i := range items(db) {
					if i.Price >= 10 && db.Wanted(a.Want, i.ID) && !ok {
						b, _ := s.Answer(a.Land, i.ID, 0)
						ok = b.ID == a.ID
					}
				}
			}
			if !ok {
				t.Errorf("nobody ever gets the answer %s", a.ID)
			}
		}
	}
	// the story of a street goes on letter by letter
	s := New(db, "Vũ", "Heo May", 9)
	for step := 2; step <= 5; step++ {
		if s.Day += 20; true {
			if _, _ = s.Answer("pho_den", "cu_cai", 0); s.Reached("pho_den") != step {
				t.Errorf("letter %d: the story stands at %d", step, s.Reached("pho_den"))
			}
		}
	}
}

// Words one knows stand in a sentence in one's own language, the others stay as they are.
func TestTongue(t *testing.T) {
	db := load(t)
	s := New(db, "Vũ", "Heo May", 1)
	const all = "Mi sola beno. Beno kela astri sa pami."
	if got := s.Understood(all); got != all {
		t.Errorf("he knows no word and hears %q", got)
	}
	s.Count["chu:beno"], s.Count["chu:mi"] = 1, 1
	if got := s.Understood(all); got != "Tôi sola em trai. Em trai kela astri sa pami." {
		t.Errorf("%q", got)
	}
	for n := s.NextWord(); n != nil; n = s.NextWord() {
		s.Count["chu:"+n.ID] = 1
	}
	if got := s.Understood(all); got != "Tôi tìm em trai. Em trai có ngôi sao ở bàn tay." {
		t.Errorf("%q", got)
	}
}

// The shelf nobody watches: a pebble for whoever pays what is due, once a day, and debts are remembered.
func TestShelf(t *testing.T) {
	s := New(load(t), "Vũ", "Heo May", 1)
	s.Money = 1000
	s.Drop(100, 100)
	s.Drop(100, 120)
	if s.Count["cuoi_trang"] != 1 || s.Count["ke_du"] != 20 || s.Money != 780 {
		t.Errorf("paid in full: %d pebbles, %d too much, %d xu", s.Count["cuoi_trang"], s.Count["ke_du"], s.Money)
	}
	s.Day++
	s.Drop(100, 0)
	s.Drop(100, 50)
	if s.Count["ke_no"] != 150 || s.Count["cuoi_trang"] != 1 {
		t.Errorf("owes %d, %d pebbles", s.Count["ke_no"], s.Count["cuoi_trang"])
	}
	s.Settled()
	if s.Count["ke_no"] != 0 || s.Count["cuoi_trang"] != 2 || s.Money != 580 {
		t.Errorf("settled: owes %d, %d pebbles, %d xu", s.Count["ke_no"], s.Count["cuoi_trang"], s.Money)
	}
}

// Furniture that comes from far away goes to the attic, not into the bag.
func TestFurnitureFromAfar(t *testing.T) {
	db := load(t)
	s := New(db, "Vũ", "Heo May", 1)
	n := 0
	for _, i := range items(db) {
		if i.Kind != "do_nha" {
			continue
		}
		n++
		if db.Furn[i.ID] == nil {
			t.Errorf("%s: no such piece", i.ID)
		}
		had := len(s.Rooms)
		if s.Add(i.ID, 2, 0) != 0 || len(s.Rooms) != had+2 || s.Has(i.ID) != 0 || !s.Rooms[had].Out {
			t.Errorf("%s: %v", i.ID, s.Rooms[had:])
		}
	}
	if n == 0 {
		t.Error("there is none")
	}
}
