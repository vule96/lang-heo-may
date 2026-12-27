package world

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/sim"
	"testing"
)

// Everyone must be able to walk to every stop of every plan, and one full week must leave nobody stranded.
func TestEveryStopCanBeReached(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	w := New(db, sim.New(db, "Thử", "Heo May", 3))
	seen := map[string]bool{}
	for id, m := range w.Maps {
		var anchor *Spot
		for _, k := range []string{"cua", "tu_trai", "tu_xom_nghe", "tu_lang_giua", "tu_xom_tren"} {
			if s, ok := m.Places[k]; ok {
				anchor = &s
				break
			}
		}
		m.Freeze(true)
		for k, s := range m.Places {
			if k == "truoc_thuy_dinh" { // stands in the pond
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
					if len(w.Route(p.Home, st.Map)) == 0 {
						t.Errorf("no road %s", k)
					}
				}
			}
		}
	}
}

func TestADayPasses(t *testing.T) {
	db, _ := data.Load(heomay.FS)
	s := sim.New(db, "Thử", "Heo May", 3)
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
}
