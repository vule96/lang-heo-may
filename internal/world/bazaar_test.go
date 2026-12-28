package world

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/sim"
	"testing"
)

// On a market day the sellers are at their stands and people walk from one to the other, in the square and on the new ground.
func TestMarketDay(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, wide := range []bool{false, true} {
		s := sim.New(db, "Vũ", "Heo May", 4)
		for _, p := range db.Folk {
			s.Rel(p.ID).Met = true
		}
		for _, id := range []string{"cau", "dinh", "ben"} {
			s.Count["lang:"+id] = 1
		}
		if wide {
			s.Count["lang:cho"], s.Count["canh:cho_chat"] = 1, 1
		}
		stands, eyes := 0, 0
		for n := range 9 {
			for s.Weekday() != 5 || !s.Market() || s.Feast() != nil {
				s.Sleep(false)
			}
			w := New(db, s)
			from, to := s.MarketHours()
			for m := from + 5; m < to; m += 45 {
				s.Min = float64(m)
				w.Shift()
				for i := range w.Booths {
					b := &w.Booths[i]
					q := w.Maps["lang_giua"].Places[b.Spot]
					if !w.Maps["lang_giua"].Free(q.X, q.Y) && b.Spot != "sap_minh" {
						t.Fatalf("wide %v: nobody can stand at %s", wide, b.Spot)
					}
					if a := w.ByID[b.Who]; b.Who != "" && (a.Away || w.AtStand(a) != b) {
						t.Fatalf("wide %v, day %d %d:%02d: %s is not at %s but at %+v", wide, s.Day, m/60, m%60, b.Who, b.Spot, a.Goal)
					}
					stands += b2i(b.Who != "")
				}
				for _, a := range w.Here("lang_giua") {
					eyes += b2i(len(a.Goal.Spot) > 3 && a.Goal.Spot[:3] == "xem")
				}
				if w.Me = (Body{Map: "lang_giua", X: 780, Y: 505}); n+m > from+5 {
					continue
				}
				for id, p := range w.Maps["lang_giua"].Places {
					if w.Way(p.X, p.Y) == nil {
						t.Errorf("wide %v: no way to %s", wide, id)
					}
				}
			}
			s.Sleep(false)
		}
		t.Logf("wide %v: %d sellers, %d people looking at the goods", wide, stands, eyes)
		if eyes < 90 {
			t.Errorf("wide %v: an empty market, %d", wide, eyes)
		}
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
