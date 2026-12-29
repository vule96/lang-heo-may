package sim

import "testing"

// A stroke that hits nothing takes no strength, real work does, and days of it make him stronger up to a limit.
func TestStrength(t *testing.T) {
	db := load(t)
	s := New(db, "Vũ", "Heo May", 1)
	if s.StamMax != Fit || s.Stam != Fit {
		t.Fatalf("he begins with %d of %d", s.Stam, s.StamMax)
	}
	for _, tool := range []string{"cuoc", "riu", "bua", "liem"} {
		s.Swing(Woods{Map: "lang_giua"}, tool, 0, 3, 3, 0, 1)
	}
	if s.Stam != Fit || s.Tired != 0 || s.Count["suc_ngay"] != 0 {
		t.Fatalf("strokes at the air cost %d", Fit-s.Stam)
	}
	p := &Plot{W: 3, H: 3, T: make([]Tile, 9)}
	if w := s.Swing(p, "cuoc", 0, 1, 1, 0, 1); !w.Hit || s.Stam != Fit-2 {
		t.Fatalf("one tile hoed: %+v, strength %d", w, s.Stam)
	}
	for range 200 {
		s.Stam = s.StamMax
		s.Spend(70)
		s.Min = 21 * 60
		s.Sleep(false)
	}
	if s.StamMax != Fit+Hardy {
		t.Fatalf("after 200 days of work %d", s.StamMax)
	}
	old := New(db, "Vũ", "Heo May", 1)
	old.Stam, old.StamMax = 40, 120
	delete(old.Count, "suc_moi")
	old.Attach(db)
	old.Attach(db)
	if old.StamMax != 170 || old.Stam != 90 {
		t.Fatalf("an old farm has %d of %d", old.Stam, old.StamMax)
	}
}
