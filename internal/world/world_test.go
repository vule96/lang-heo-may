package world

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/sim"
	"testing"
)

// grown is a farm late in the game: everything built, a wife, two children, three of the little folk hired.
func grown(db *data.DB, wife string) *sim.State {
	s := sim.New(db, "Thử", "Heo May", 3)
	s.Day = 370
	for _, p := range db.Publics {
		s.Count["lang:"+p.ID] = 1
	}
	for _, p := range db.Projects {
		s.Raise(p)
	}
	s.Wife = &sim.Wife{ID: wife, Day: 100, Mood: 90}
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: wife, Born: 90}, {Name: "Na", Girl: true, Mum: wife, Born: 290}}
	for i, id := range []string{"thoc", "ke", "me"} {
		s.Crew = append(s.Crew, &sim.Hand{ID: id, Job: sim.Crafts[i].ID, Till: s.Day + 3})
	}
	return s
}

// Everyone must be able to walk to every stop of every plan, and one full week must leave nobody stranded.
func TestEveryStopCanBeReached(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	w := New(db, grown(db, "man"))
	seen := map[string]bool{}
	for id, m := range w.Maps {
		var anchor *Spot
		for _, k := range []string{"cua", "tu_trai", "tu_xom_nghe", "tu_lang_giua", "tu_xom_tren", "ben"} {
			if s, ok := m.Places[k]; ok {
				anchor = &s
				break
			}
		}
		m.Freeze(true)
		for k, s := range m.Places {
			if k == "truoc_thuy_dinh" || k == "cau_moi" { // stands in the pond; the corner of a picture
				continue
			}
			p := m.Path(Pt{anchor.X, anchor.Y}, Pt{s.X, s.Y})
			if p == nil {
				t.Errorf("%s:%s cannot be reached", id, k)
			} else if q := p[len(p)-2]; (q.X-s.X)*(q.X-s.X)+(q.Y-s.Y)*(q.Y-s.Y) > 20*20 {
				t.Errorf("%s:%s lies inside something", id, k)
			}
		}
	}
	for _, p := range db.Folk {
		for _, pl := range p.Plans {
			for _, st := range pl.Stops {
				if k := p.Home + ">" + st.Map; !seen[k] && p.Home != "" && st.Map != "" && p.Home != st.Map {
					seen[k] = true
					if len(w.Route(p.Home, w.Real(st.Map))) == 0 {
						t.Errorf("no road %s", k)
					}
				}
			}
		}
	}
}

func TestADayPasses(t *testing.T) {
	db, _ := data.Load(heomay.FS)
	passes(t, db, sim.New(db, "Thử", "Heo May", 3))
}

// The same with a family, newcomers and hired hands, whoever the wife is.
func TestAFamilyDayPasses(t *testing.T) {
	db, _ := data.Load(heomay.FS)
	for _, p := range db.Folk {
		if p.Love {
			w := passes(t, db, grown(db, p.ID))
			if a := w.ByID[p.ID]; a.Away || a.Map != w.S.House() || w.ByID["ba_dau"].Map == "" {
				t.Errorf("%s spends the evening at %s", p.ID, a.Map)
			}
			if a := w.ByID["thoc"]; !a.Away {
				t.Error("the hired hand does not go home")
			}
		}
	}
}

func passes(t *testing.T, db *data.DB, s *sim.State) *World {
	w := New(db, s)
	w.Place("lang_giua", "san2")
	late := 0
	for f := 0; s.Min < 21*60; f++ {
		s.Tick(1.0 / 42)
		w.Step(true)
		if f%(42*60) == 0 && f > 0 {
			for _, a := range w.Folk {
				if st, ok := w.Where(a.P); ok && s.Clock()-st.Min > 100 && (a.Map != st.Map || a.Go) {
					late++
					t.Logf("%v %s still walking from %s to %s:%s", s.Clock()/60, a.P.ID, a.Map, st.Map, st.Spot)
				}
			}
		}
	}
	if late > 12 {
		t.Fatalf("%d late arrivals", late)
	}
	return w
}

// Whatever lies about in the open can be walked to, on every seventh day of a year.
func TestFindsCanBeReached(t *testing.T) {
	db, _ := data.Load(heomay.FS)
	s := sim.New(db, "Thử", "Heo May", 8)
	s.Count["hai"] = 200 // the fruit on the peak lies there too
	w := New(db, s)
	from := map[string]string{"rung": "tu_xom_tren", "nui": "tu_xom_tren", "nong_trai": "homthu"}
	for day := 0; day < 120; day++ {
		s.Sleep(false)
		if day%7 > 0 {
			continue
		}
		w.Morning()
		reach := func(m string, x, y float64) bool {
			q := w.Maps[m]
			a, ok := q.Places[from[m]]
			if !ok {
				for k, p := range q.Places {
					if len(k) > 3 && k[:3] == "tu_" {
						a = p
						break
					}
				}
			}
			p := q.Path(Pt{a.X, a.Y}, Pt{x, y})
			if len(p) < 2 {
				return p != nil
			}
			e := p[len(p)-2]
			return (e.X-x)*(e.X-x)+(e.Y-y)*(e.Y-y) < 26*26
		}
		for _, f := range s.Finds {
			if !reach(f.Map, float64(f.X), float64(f.Y+10)) {
				t.Errorf("day %d: %s on %s at %d,%d", s.Day, f.ID, f.Map, f.X/16, f.Y/16)
			}
			if f.ID != "sao_mai" && db.Maps[f.Map].Behind(f.X, f.Y) { // nobody looks for a leaf behind a roof
				t.Errorf("day %d: %s on %s is hidden at %d,%d", s.Day, f.ID, f.Map, f.X/16, f.Y/16)
			}
		}
		for _, l := range s.Logs {
			if !reach(l.Map, float64(l.X*16+8), float64(l.Y*16+24)) {
				t.Errorf("day %d: a stump on %s at %d,%d", s.Day, l.Map, l.X, l.Y)
			}
			if db.Maps[l.Map].Behind(l.X*16+8, l.Y*16+12) {
				t.Errorf("day %d: a stump on %s is hidden at %d,%d", s.Day, l.Map, l.X, l.Y)
			}
		}
	}
}

// Grandfather's jar must lie where one can stand beside it and dig.
func TestTreasuresCanBeDug(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	w := New(db, grown(db, "man"))
	for _, c := range db.Caches {
		m := w.Maps[c.Map]
		x, y := float64(c.X*16+8), float64(c.Y*16+8)
		if !m.Reached(c.X, c.Y) || !m.Free(x, y) || !m.Free(x, y+16) && !m.Free(x, y-10) {
			t.Errorf("%s %d,%d cannot be dug", c.Map, c.X, c.Y)
		}
	}
}
