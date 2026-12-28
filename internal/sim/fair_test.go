package sim

import (
	"heomay/internal/data"
	"testing"
)

// Ten years of feasts: the first year as they have always been, then no two years running alike, everything comes up at
// last, and all of it is still there when a saved farm is opened again.
func TestFairsOfTenYears(t *testing.T) {
	seen := map[string]int{}
	var themes, guests, troubles, feasts int
	for seed := range uint64(6) {
		s := New(farm(t).db, "Vũ", "Heo May", seed)
		s.Count["mo_dau"] = 1
		last := map[string]string{}
		for s.Day < 10*YearDays {
			if s.Day == 30 { // things happen, and are remembered for a year
				s.Rel("ong_hao").Met = true
			}
			if s.Day%YearDays == 50 {
				for i, id := range []string{"bao_quat.minh", "mo_sap.chong", "chay_bep.mo_lai", "sinh_doi.be", "tre_lac.cho", "trom_dem.bat", "thuyen_mat.lua", "cay_khong_lo.an", "ho_ly.go"} {
					if (i+s.Year())%2 == 0 {
						s.Write(id, "…")
					}
				}
			}
			if s.Day == 200 {
				s.Count["lang:cau"] = s.Day
				s.Wife = &Wife{ID: "man", Day: s.Day, Mood: 90}
			}
			if s.Day == 222 {
				s.Count["lang:cho"] = s.Day
			}
			f := s.Feast()
			if f == nil {
				s.Sleep(false)
				continue
			}
			feasts++
			q := s.Fair()
			switch {
			case q == nil:
				t.Fatalf("day %d: %s has not been settled", s.Day, f.ID)
			case s.Day < YearDays && f.Season >= 0 && (q.Theme != "" || q.Visitor != "" || q.Mishap != ""):
				t.Errorf("the first %s is not as it has always been: %+v", f.ID, q)
			case q.Theme != "" && last[f.ID] == q.Theme:
				t.Errorf("day %d: %s two years running", s.Day, q.Theme)
			case q.Theme != "" && f.Theme == nil || q.Visitor != "" && f.Visitor == nil:
				t.Errorf("day %d: %+v is not held", s.Day, q)
			}
			last[f.ID] = q.Theme
			for _, id := range []string{q.Theme, q.Visitor, q.Mishap} {
				seen[id]++
			}
			themes, guests, troubles = themes+b2i(q.Theme != ""), guests+b2i(q.Visitor != ""), troubles+b2i(q.Mishap != "")
			if f.Season < 0 {
				if seen[f.ID]++; seen[f.ID] > int(seed)+1 {
					t.Errorf("%s is held twice", f.ID)
				}
			}
			q.Came, q.Rank = 600, int(seed)%5
			if q.Mishap != "" {
				q.How = "x"
			}
			if s.Day%YearDays == 0 { // the farm is closed and opened again
				dir := t.TempDir()
				if err := s.Save(dir, 0); err != nil {
					t.Fatal(err)
				}
				o, err := Load(s.db, dir, 0)
				if err != nil {
					t.Fatal(err)
				}
				if a, b := o.FeastOn(o.Day), f; a.Name != b.Name || (a.Theme == nil) != (b.Theme == nil) || a.Theme != nil && a.Theme.ID != b.Theme.ID {
					t.Errorf("day %d: %s has changed over night", s.Day, f.ID)
				}
				s = o
			}
			s.Sleep(false)
		}
	}
	db := farm(t).db
	for _, q := range db.ThemeL {
		if seen[q.ID] == 0 {
			t.Errorf("%s is never held", q.ID)
		}
	}
	for _, v := range db.Visitors {
		if seen[v.ID] == 0 {
			t.Errorf("%s never comes", v.ID)
		}
	}
	for _, m := range db.Mishaps {
		if seen[m.ID] == 0 {
			t.Errorf("%s never happens", m.ID)
		}
	}
	for _, f := range db.Specials {
		if seen[f.ID] == 0 && f.ID != "hoi_dinh" && f.ID != "hoi_ben" {
			t.Errorf("%s is never held", f.ID)
		}
	}
	t.Logf("%d feasts: %d with a theme, %d with a visitor, %d with trouble", feasts, themes, guests, troubles)
}

// The host remembers last year, whatever it was.
func TestEchoes(t *testing.T) {
	s := farm(t)
	for _, f := range s.db.Feasts {
		for want, l := range map[string]*Fair{"vang": {}, "xem": {Came: 600}, "nhat": {Came: 600, Rank: 1}, "nhi": {Came: 600, Rank: 3}, "thua": {Came: 600, Rank: 4}} {
			q := s.echo(f, &Fair{Day: 2 * YearDays, Last: l})
			if q == nil {
				t.Errorf("%s: nothing about last year (%s)", f.ID, want)
			}
		}
	}
	if q := s.echo(s.db.Feasts[0], &Fair{Day: YearDays}); q != nil {
		t.Error("there was no last year")
	}
	f := &data.Feast{ID: "x"}
	if o := f.Edition(nil, nil, false, nil); o == f || o.ID != "x" {
		t.Error("an edition is a copy")
	}
}
