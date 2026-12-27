package sim

import (
	"heomay/internal/data"
)

// Escort is whom the player has asked to come to a feast with him.
type Escort struct {
	ID   string
	Day  int
	Kept bool // they have met there
}

// FeastOn is the feast of a day, nil when there is none.
func (s *State) FeastOn(day int) *data.Feast {
	for _, f := range s.db.Feasts {
		if f.Season == day/DaysInSeason%4 && f.Date == day%DaysInSeason+1 {
			return f
		}
	}
	return nil
}

func (s *State) Feast() *data.Feast { return s.FeastOn(s.Day) }

// Feasting is the feast that is going on at this hour.
func (s *State) Feasting() *data.Feast {
	if f := s.Feast(); f != nil && s.Clock() >= f.From && s.Clock() < f.To {
		return f
	}
	return nil
}

// Played tells whether this year's contest is over for the player.
func (s *State) Played(f *data.Feast) bool { return s.Count["thi:"+f.ID] == s.Day+1 }

// Together is the next feast one goes to with somebody, if it is no more than three days off.
func (s *State) Together() (f *data.Feast, days int) {
	for d := range 4 {
		if f := s.FeastOn(s.Day + d); f != nil && f.Pair && (d > 0 || s.Clock() < f.To-60) {
			return f, d
		}
	}
	return nil, 0
}

// Company says who comes along to a feast on that day: whoever was asked, else one's wife.
func (s *State) Company(day int) string {
	switch {
	case s.Escort != nil && s.Escort.Day == day:
		return s.Escort.ID
	case s.AtHome():
		return s.Wife.ID
	case s.Fiancee != "":
		return s.Fiancee
	}
	return ""
}

// Invite asks a girl to come to the next feast. The answer is "" when she will, else why not.
func (s *State) Invite(p *data.Person) string {
	_, d := s.Together()
	r := s.Rel(p.ID)
	switch {
	case s.Escort != nil && s.Escort.Day == s.Day+d:
		return "roi"
	case r.Hearts() < 3:
		return "xa"
	case s.Duyen[p.ID] >= 500 && r.Hearts() < 6: // the other man has asked before him
		return "nguoi_ta"
	}
	s.Escort = &Escort{ID: p.ID, Day: s.Day + d}
	return ""
}

// stood notes a girl who has waited in vain; the morning tells it.
func (s *State) stood() {
	if e := s.Escort; e != nil && e.Day == s.Day && !e.Kept {
		s.Warm(e.ID, -80)
		s.Morn = append(s.Morn, "lo_hen:"+e.ID)
	}
}

// Reward puts a prize into the bag, and into the chest at home what does not fit. money = what of it was money.
func (s *State) Reward(l []data.Give) (money int) {
	for _, g := range l {
		if g.ID == "tien" {
			s.Money += g.N
			s.Earned += g.N
			money += g.N
			continue
		}
		if left := s.Add(g.ID, g.N, 0); left > 0 {
			s.Store(s.Chest, g.ID, left, 0)
		}
	}
	return money
}

// Show is what the judges make of an animal, of a hundred.
func (s *State) Show(b *Beast) int {
	n := b.Hearts()*7 + 10
	if b.Brushed {
		n += 8
	}
	if b.Petted {
		n += 4
	}
	if b.Sick > 0 || b.Hungry > 0 {
		n -= 40
	}
	if s.Of(b).How == "keo_xen" { // full wool
		n += max(0, 8-4*b.Wait)
	}
	return max(5, min(100, n+int(s.Seed%5)+b.ID%4))
}

// Taste is what the judges make of a dish.
func (s *State) Taste(st Stack) int {
	d := s.db.Dish[st.ID]
	if d == nil {
		return 0
	}
	n := 12 + min(46, d.Price/9) + 5*len(d.Needs) + 5*st.Q
	for id := range d.Needs { // what is ripe now tastes best
		if c := s.db.Crops[id]; c != nil && c.Grows(s.Season()) {
			n += 6
			break
		}
	}
	return min(100, n)
}

// Rivals are the marks of the others in a contest: they learn something every year.
func (s *State) Rivals(f *data.Feast, base ...int) []int {
	r := s.Rand()
	o := make([]int, len(base))
	for i, b := range base {
		o[i] = min(97, b+3*min(5, s.Year()-1)+r.IntN(9)-4)
	}
	return o
}
