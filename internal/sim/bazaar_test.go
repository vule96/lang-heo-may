package sim

import (
	"slices"
	"testing"
)

// Ten years of Saturdays: every kind of market day, stand, rumour and customer turns up some time, none too often, and the
// name of the market follows what is sold there.
func TestMarketsOfTenYears(t *testing.T) {
	seen := map[string]int{}
	var days, odd int
	for seed := range uint64(5) {
		s := New(farm(t).db, "Vũ", "Heo May", seed)
		s.Count["mo_dau"] = 1
		for _, p := range s.db.Folk {
			s.Rel(p.ID).Met = !p.Guest
		}
		last, names, late := map[string]int{}, map[string]bool{}, 0
		for s.Day < 10*YearDays {
			switch s.Day {
			case 90:
				s.Count["lang:dinh"], s.Count["lang:cau"], s.Count["lang:ben"] = 1, 1, 1
			case 260:
				s.Count["lang:cho"], s.Count["mien:ban_may"] = 1, 5
			}
			b := s.Bazaar
			if b == nil || b.Day < s.Day || b.Day > s.Day+6 {
				t.Fatalf("day %d: the next market is not settled: %+v", s.Day, b)
			}
			if s.Weekday() == 0 { // settled once, on the Sunday before
				days++
				for _, id := range append([]string{"phien:" + b.Air}, b.Needs...) {
					if id == "phien:" {
						continue
					}
					if d, ok := last[id]; ok && s.Day-d < 50 {
						t.Errorf("day %d: %s again after %d days", s.Day, id, s.Day-d)
					}
					last[id] = s.Day
					seen[id]++
				}
				if b.Air != "" {
					odd++
				}
				if room := map[bool]int{false: mats, true: huts}[s.Widened()]; len(b.Stands) > room {
					t.Errorf("day %d: %d stands and room for %d", s.Day, len(b.Stands), room)
				}
				who := slices.Clone(b.Stands)
				for _, n := range s.Needed() {
					who = append(who, n.Who)
				}
				for _, q := range s.Coming() {
					who = append(who, s.Step(q).Who)
				}
				slices.Sort(who)
				if n := len(who); len(slices.Compact(who)) != n {
					t.Errorf("day %d: somebody is at two places: %v", s.Day, who)
				}
				for _, id := range b.Stands {
					seen["sap:"+id]++
				}
			}
			if s.Market() {
				for _, n := range s.Needed() {
					b.Done = append(b.Done, n.ID)
				}
				for _, q := range s.Coming() {
					s.Visited(q, true)
				}
				if len(s.Needed())+len(s.Coming()) > 0 {
					t.Errorf("day %d: they come twice", s.Day)
				}
				s.Earn(map[string]int{s.db.Trades[s.Year()%7].ID: 900, "rau": 100})
				if q := s.Rename(); q != nil {
					names[q.ID] = true
				}
			}
			if s.Min = NightFrom; s.Late() { // two in five stay up for it
				late++
				if seed%5 < 2 {
					s.Count["quen_xong:ong_khuya"] = s.Day + 1
				}
			}
			s.Min = Morning
			s.Sleep(false)
		}
		if late == 0 || seed%5 < 2 && late > 1 || late > 9 {
			t.Errorf("seed %d: they have come %d times", seed, late)
		}
		if len(names) < 7 {
			t.Errorf("seed %d: only %d names over the gate: %v", seed, len(names), names)
		}
		for _, q := range s.db.Regulars {
			if s.Count["quen_xong:"+q.ID] == 0 && q.Game != "khuya" {
				t.Errorf("seed %d: the story of %s has not come to its end in ten years: step %d", seed, q.ID, s.Count["khach_quen:"+q.ID])
			}
		}
	}
	db := farm(t).db
	for _, a := range db.Airs {
		if n := seen["phien:"+a.ID]; n == 0 {
			t.Errorf("no market is ever %s", a.ID)
		}
	}
	for _, q := range db.Stands {
		l := db.Land(q.Who)
		if afar := l != nil && l.Way == "song"; (seen["sap:"+q.Who] == 0) != afar { // those come with their boats, see TestVoyagesOfTenYears
			t.Errorf("%s sells %d times", q.Who, seen["sap:"+q.Who])
		}
	}
	for _, q := range db.Needs {
		if seen[q.ID] == 0 {
			t.Errorf("nobody ever needs %s", q.ID)
		}
	}
	if odd*100 < 35*days || odd*100 > 65*days {
		t.Errorf("%d of %d markets have something of their own", odd, days)
	}
	t.Logf("%d markets, %d of them odd; %v", days, odd, seen)
}
