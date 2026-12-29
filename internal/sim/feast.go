package sim

import (
	"heomay/internal/data"
	"slices"
	"strings"
)

// Escort is whom the player has asked to come to a feast with him.
type Escort struct {
	ID   string
	Day  int
	Kept bool // they have met there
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

// Purse is a feast's prize with the money it is worth this year.
func (s *State) Purse(l []data.Give) []data.Give {
	l = slices.Clone(l)
	for i := range l {
		if l[i].ID == "tien" {
			l[i].N = l[i].N * s.Pct("giai") / 100
		}
	}
	return l
}

// Show is what the judges make of an animal, of a hundred.
func (s *State) Show(f *data.Feast, b *Beast) int {
	n, k := b.Hearts()*7+10, s.Of(b)
	switch {
	case f.Knob("long", 0) > 0: // nothing but wool
		n = 16 + b.Hearts()*2 + 60*(k.Every-min(b.Wait, k.Every))/max(1, k.Every)
	case f.Knob("hien", 0) > 0: // nothing but its temper
		n = 10 + b.Hearts()*8
	case f.Knob("sua", 0) > 0: // a glass of milk
		n = 6 + b.Hearts()*5 + b.Grade()*11
	default:
		if b.Brushed {
			n += 8
		}
		if k.How == "keo_xen" { // full wool
			n += max(0, 8-4*b.Wait)
		}
	}
	if f.Knob("me_con", 0) > 0 {
		n = n*2/3 + 30*b2i(s.HasKin(b))
	}
	if b.Petted {
		n += 4
	}
	if b.Sick > 0 || b.Hungry > 0 {
		n -= 40
	}
	if !b.Brushed || !b.Petted {
		n -= int(f.Knob("nghiem", 0))
	}
	return max(5, min(100, n+int(s.Seed%5)+b.ID%4))
}

// HasKin tells whether its mother or a young one of its own lives on the farm as well.
func (s *State) HasKin(b *Beast) bool {
	return slices.ContainsFunc(s.Beasts, func(o *Beast) bool {
		return o != b && o.Kind == b.Kind && (b.Mom != "" && o.Name == b.Mom || o.Mom != "" && o.Mom == b.Name)
	})
}

// Taste is what the judges make of a dish. Knobs: co= it must have one of these in it; khong= none of these; re= costs at most
// so much; nghiem= taken off what is only good enough, as at a show from an animal nobody has brushed and stroked that day.
func (s *State) Taste(f *data.Feast, st Stack) int {
	d := s.db.Dish[st.ID]
	if d == nil {
		return 0
	}
	n := 12 + min(46, d.Price/9) + 5*len(d.Needs) + 5*st.Q
	if !s.Apt(f, d) {
		n -= 38
	} else if most := int(f.Knob("re", 0)); most > 0 { // to make much out of little
		n = 34 + 6*len(d.Needs) + 5*st.Q + (most-d.Price)/6
	}
	for id := range d.Needs { // what is ripe now tastes best
		if c := s.db.Crops[id]; c != nil && c.Grows(s.Season()) {
			n += 6
			break
		}
	}
	if st.Q == 0 {
		n -= int(f.Knob("nghiem", 0))
	}
	return min(100, n)
}

// Apt tells whether a dish is what this year's contest asks for.
func (s *State) Apt(f *data.Feast, d *data.Dish) bool {
	has := func(l string) bool {
		return slices.ContainsFunc(strings.Split(l, ","), func(w string) bool { return d.Needs[w] > 0 })
	}
	return (f.Knobs["co"] == "" || has(f.Knobs["co"])) && (f.Knobs["khong"] == "" || !has(f.Knobs["khong"])) && (f.Knobs["re"] == "" || float64(d.Price) <= f.Knob("re", 0))
}

// Landed notes a fish that counts for the contest at the pier; the answer is what counts so far.
func (s *State) Landed(f *data.Feast, id string, cm int) (n int, unit string, better bool) {
	c := s.Count
	if c["thi_cau_ngay"] != s.Day+1 {
		c["thi_cau_ngay"], c["thi_cau"] = s.Day+1, 0
	}
	old := c["thi_cau"]
	switch f.Knobs["cach"] {
	case "nhieu":
		if c["thi_loai:"+id] != s.Day+1 {
			c["thi_loai:"+id] = s.Day + 1
			c["thi_cau"]++
		}
		return c["thi_cau"], "loài", c["thi_cau"] > old
	case "be":
		if old == 0 || cm < old {
			c["thi_cau"] = cm
		}
		return c["thi_cau"], "cm", c["thi_cau"] != old
	case "tong":
		c["thi_cau"] += cm
		return c["thi_cau"], "cm", true
	}
	c["thi_cau"] = max(old, cm)
	return c["thi_cau"], "cm", cm > old
}

// Rivals are the marks of the others in a contest: they learn something every year.
func (s *State) Rivals(f *data.Feast, base ...int) []int {
	r := s.Rand()
	o := make([]int, len(base))
	for i, b := range base {
		o[i] = min(97, b+3*min(5, s.Year()-1)+r.IntN(9)-4+s.Sum("+doi_thu"))
	}
	return o
}
