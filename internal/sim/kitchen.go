package sim

import (
	"heomay/internal/data"
	"slices"
)

// Knows tells whether a dish is in the recipe book.
func (s *State) Knows(dish string) bool {
	return s.Count["biet:"+dish] > 0 || s.db.Dish[dish].From == "san"
}

func (s *State) Learn(dish string) { s.Count["biet:"+dish] = 1 }

// Kitchen tells whether a tool of the kitchen is there: knife and pot come with the stove, the rest is bought.
func (s *State) Kitchen(tool string) bool {
	return s.Count["nha"] > 0 && (tool == "dao" || tool == "noi") || s.Count["bep:"+tool] > 0
}

// Larder counts a thing in the bag and in the fridge.
func (s *State) Larder(id string) int {
	n := s.Has(id)
	for _, b := range s.Fridge {
		if b.ID == id {
			n += b.N
		}
	}
	return n
}

// useUp takes one of a thing for cooking, from the bag first, the plainest first, and says how good it was.
func (s *State) useUp(id string) (q int) {
	for _, l := range [][]Stack{s.Bag, s.Fridge} {
		best := -1
		for k, b := range l {
			if b.N > 0 && b.ID == id && (best < 0 || b.Q < l[best].Q) {
				best = k
			}
		}
		if best >= 0 {
			q = l[best].Q
			if l[best].N--; l[best].N == 0 {
				l[best] = Stack{}
			}
			return q
		}
	}
	return 0
}

// Portion is what a recipe would take: one entry for every single thing, and what is missing.
func (s *State) Portion(d *data.Dish) (use []string, missing []string) {
	left := map[string]int{}
	have := func(id string) int {
		if _, ok := left[id]; !ok {
			left[id] = s.Larder(id)
		}
		return left[id]
	}
	for _, need := range d.Order {
		for i := 0; i < d.Needs[need]; i++ {
			best := ""
			for _, id := range s.db.Fits(need) { // the cheapest that will do
				if have(id) > 0 && (best == "" || s.db.Items[id].Price < s.db.Items[best].Price) && !s.db.Fishy(id) {
					best = id
				}
			}
			if best == "" {
				missing = append(missing, need)
				continue
			}
			left[best]--
			use = append(use, best)
		}
	}
	for _, t := range d.Tools {
		if !s.Kitchen(t) {
			missing = append(missing, "@@"+t)
		}
	}
	return use, missing
}

// Cook makes one dish; good things make a good dish. "" = done.
func (s *State) Cook(d *data.Dish) (Stack, string) {
	use, missing := s.Portion(d)
	if len(missing) > 0 {
		return Stack{}, "Còn thiếu đồ."
	}
	sum := 0
	for _, id := range use {
		sum += s.useUp(id)
	}
	st := Stack{d.ID, 1, min(3, (sum+len(use)/2)/max(1, len(use)))}
	if s.Room(st.ID, st.Q) == 0 {
		return Stack{}, "Túi đồ đầy rồi."
	}
	s.Add(st.ID, 1, st.Q)
	s.Learn(d.ID)
	s.Count["nau:"+d.ID]++
	s.Count["nau"]++
	return st, ""
}

// Try cooks without a recipe: the right things in the right tools make the dish, anything else burns.
func (s *State) Try(tools, things []string) (d *data.Dish) {
	slices.Sort(tools)
	for _, q := range s.db.Dishes {
		t := slices.Clone(q.Tools)
		slices.Sort(t)
		if slices.Equal(t, tools) && s.matches(q, things) {
			d = q
			break
		}
	}
	for _, id := range things {
		s.useUp(id)
	}
	if d == nil {
		s.Add("mon_hong", 1, 0)
		return nil
	}
	s.Learn(d.ID)
	s.Count["nau:"+d.ID]++
	s.Count["nau"]++
	s.Add(d.ID, 1, 0)
	return d
}

func (s *State) matches(d *data.Dish, things []string) bool {
	rest := slices.Clone(things)
	for _, need := range d.Order {
		for i := 0; i < d.Needs[need]; i++ {
			k := slices.IndexFunc(rest, func(id string) bool { return slices.Contains(s.db.Fits(need), id) })
			if k < 0 {
				return false
			}
			rest = slices.Delete(rest, k, k+1)
		}
	}
	return len(rest) == 0
}

// Lesson is the dish someone can teach now, or nil.
func (s *State) Lesson(p *data.Person) *data.Dish {
	for _, d := range s.db.Dishes {
		if who, h := d.Teacher(); who == p.ID && s.Rel(p.ID).Hearts() >= h && !s.Knows(d.ID) {
			return d
		}
	}
	return nil
}

// TVDish is what the cooking programme shows this week.
func (s *State) TVDish() *data.Dish {
	var l []*data.Dish
	for _, d := range s.db.Dishes {
		if d.From == "tivi" {
			l = append(l, d)
		}
	}
	return l[s.Day/7%len(l)]
}

// Jar is a crock in the corner of the house where things wait to become better.
type Jar struct {
	To  string `json:"t,omitempty"`
	N   int    `json:"n,omitempty"`
	Day int    `json:"d,omitempty"` // filled on this day
}

// Aged says how good the contents have become: three days for plain, then a week, two, four.
func (s *State) Aged(j *Jar) (q int, ready bool) {
	d := s.Day - j.Day
	switch {
	case d >= 28:
		return 3, true
	case d >= 14:
		return 2, true
	case d >= 7:
		return 1, true
	}
	return 0, d >= 3
}

// JarSize is how many things one jar takes.
const JarSize = 20

// Fill puts up to twenty of a thing in a jar.
func (s *State) Fill(j *Jar, b *data.Brew) int {
	n := min(JarSize, s.Has(b.From))
	if j.N > 0 || n == 0 {
		return 0
	}
	s.Take(b.From, n)
	*j = Jar{b.To, n, s.Day}
	return n
}

// Empty takes the contents out; what does not fit stays.
func (s *State) Empty(j *Jar) (st Stack) {
	q, ok := s.Aged(j)
	if j.N == 0 || !ok {
		return
	}
	left := s.Add(j.To, j.N, q)
	st = Stack{j.To, j.N - left, q}
	if j.N = left; left == 0 {
		*j = Jar{}
	}
	s.Count["u"] += st.N
	return st
}
