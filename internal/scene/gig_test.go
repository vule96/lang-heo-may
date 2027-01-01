package scene

import "testing"

// Whoever comes too late for the work of the season hears when to come, once a day, and then the ordinary talk.
func TestLateForWork(t *testing.T) {
	g := load(t)
	g.Begin("Vũ", "Heo May", 1, 1)
	s := g.S
	for i := range gigs {
		j := &gigs[i]
		p := g.DB.People[j.Boss]
		s.Rel(p.ID).Met = true
		s.Weather = "nang"
		ask := func(date, hour int) bool {
			s.Day, s.Min = j.Season*30+date-1, float64(hour*60)
			if g.season() != j && date <= j.To {
				t.Fatalf("%s: day %d is not in the season", j.Boss, s.Day)
			}
			return g.hiring(p, func() {}, func() {})
		}
		if !ask(j.From, 17) || ask(j.From, 17) {
			t.Errorf("%s: should say it once", j.Boss)
		}
		if ask(j.To, 17) {
			t.Errorf("%s: speaks of a tomorrow that has no work", j.Boss)
		}
		if !ask(j.From+1, 10) {
			t.Errorf("%s: does not offer the work in the morning", j.Boss)
		}
	}
}
