package sim

import (
	"cmp"
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
)

// Year is the temper of one year and what has become of it. The first one has none: it shows how things always are.
type Year struct {
	N    int
	Is   [3]string // the sky, the earth, the people: ids of data/nam/tinh_net.txt
	Said [3]string // what the elders have made of it at New Year
	Bet  int       `json:",omitempty"` // 1 to 3: whose word the player has taken
	Name string    `json:",omitempty"` // what the village calls it when it is over
}

const elderErrs = 20 // of a hundred times each of them

// Elders look out for the sky, the earth and the people.
var Elders = [3]string{"ong_chai", "ong_nghe", "ba_voi"}

// Vintage is this year's temper, nil in the first year.
func (s *State) Vintage() *Year { return s.vintage(s.Year()) }

// Before is last year's.
func (s *State) Before() *Year { return s.vintage(s.Year() - 1) }

func (s *State) vintage(n int) *Year {
	for i := len(s.Years) - 1; i >= 0; i-- {
		if s.Years[i].N == n {
			return s.Years[i]
		}
	}
	return nil
}

// Has tells whether it is a year of that sort.
func (y *Year) Has(trait string) bool { return y != nil && slices.Contains(y.Is[:], trait) }

// settleYears drops what the data no longer knows, and makes up this year for a farm from before years had a temper.
func (s *State) settleYears() {
	s.Laws = slices.DeleteFunc(s.Laws, func(l *Law) bool { return s.db.Custom[l.ID] == nil })
	s.Motions = slices.DeleteFunc(s.Motions, func(m Motion) bool { return s.db.Custom[m.ID] == nil || s.db.People[m.By] == nil })
	s.temper()
}

// temper makes up the year that has begun. It has luck of its own, so that nothing else in the year depends on it.
func (s *State) temper() {
	n := s.Year()
	if n < 2 || s.Vintage() != nil {
		return
	}
	old := s.vintage(n - 1)
	r := rand.New(rand.NewPCG(s.Seed+uint64(n)*1013, 3301))
	y := &Year{N: n}
	for k := range y.Is {
		draw := func(not string) string {
			w := make([]int, len(s.db.TraitL))
			for i, t := range s.db.TraitL {
				if t.Kind != k || t.ID == not || old.Has(t.ID) || !s.Fits(t.When...) {
					continue
				}
				if w[i] = 2; s.Count["nam:"+t.ID] == 0 { // what nobody has seen yet comes first
					w[i] = 8
				}
				if slices.ContainsFunc(t.Follows, old.Has) {
					w[i] *= 3
				}
			}
			if i := lot(r, w); i >= 0 {
				return s.db.TraitL[i].ID
			}
			return ""
		}
		y.Is[k] = draw("")
		if y.Said[k] = y.Is[k]; r.IntN(100) < elderErrs {
			y.Said[k] = draw(y.Is[k])
		}
	}
	for _, id := range y.Is {
		s.Count["nam:"+id] = n
	}
	s.Years = append(s.Years, y)
}

// Christen gives a year that is over, or nearly so, the name it goes by from then on: made of its sky and its people.
func (s *State) Christen(n int) *Year {
	y := s.vintage(n)
	if y != nil && y.Name == "" {
		y.Name = s.db.YearNames[y.Is[0]+"."+y.Is[2]]
	}
	return y
}

// SetYear gives this year a certain temper, for tests and pictures; what is left empty stays.
func (s *State) SetYear(is ...string) *Year {
	if s.Year() < 2 {
		s.Day += YearDays
	}
	s.temper()
	y := s.Vintage()
	for _, id := range is {
		if t := s.db.Trait[id]; t != nil {
			y.Is[t.Kind], y.Said[t.Kind] = id, id
		}
	}
	return y
}

// knobs goes through the numbers that hold on a day: those of the year and those of the customs in force.
func (s *State) knobs(day int, f func(map[string]int)) {
	n := day/YearDays + 1
	if y := s.vintage(n); y != nil {
		for _, id := range y.Is {
			if t := s.db.Trait[id]; t != nil {
				f(t.Knobs)
			}
		}
	}
	for _, l := range s.Laws {
		if c := s.db.Custom[l.ID]; c != nil && l.Since <= n {
			f(c.Knobs)
		}
	}
}

func (s *State) pctOn(name string, day int) int {
	n, now := 100, name+"."+data.SeasonID[day/DaysInSeason%4]
	s.knobs(day, func(m map[string]int) {
		if v, ok := m[name]; ok {
			n = n * v / 100
		}
		if v, ok := m[now]; ok {
			n = n * v / 100
		}
	})
	return n
}

func (s *State) sumOn(name string, day int) int {
	n, now := 0, name+"."+data.SeasonID[day/DaysInSeason%4]
	s.knobs(day, func(m map[string]int) { n += m[name] + m[now] })
	return n
}

// Pct is what this year and its customs make of a number of the game, of a hundred (the names: data/year.go).
func (s *State) Pct(name string) int { return s.pctOn(name, s.Day) }

// Sum is what they add to one that is nothing in an ordinary year; its name begins with a plus.
func (s *State) Sum(name string) int { return s.sumOn(name, s.Day) }

// odds100 is the day's dice for one thing, 0 to 99.
func (s *State) odds100(what uint64) int {
	return rand.New(rand.NewPCG(s.Seed+what, uint64(s.Day)*104729)).IntN(100)
}

// part takes a share of small numbers without losing the rest: what is left over counts the next time.
func (s *State) part(key string, n, pct int) int {
	if pct == 100 {
		return n
	}
	n = n*pct + s.Count["du:"+key]
	s.Count["du:"+key] = n % 100
	return n / 100
}

// Mist lies over the valley on some mornings, until the sun has got through.
func (s *State) Mist() bool {
	return s.Clock() < 9*60+40 && !s.Wet() && !s.Snow() && s.Feast() == nil && s.odds100(41) < s.Sum("+suong")
}

// Windy days have leaves in the air.
func (s *State) Windy() bool { return !s.Storm() && s.odds100(43) < s.Sum("+gio") }

// Frost lies on the grass in the last mornings of an autumn that ends too soon.
func (s *State) Frost() bool {
	return s.Season() == 2 && s.Date() > DaysInSeason-s.Sum("+ret_som") && !s.Wet()
}

// Look is the season as the eye sees it: a warm winter keeps its brown grass until the next snow, and early snow makes a
// winter of the last days of autumn.
func (s *State) Look() int {
	since := s.Day - s.Count["tuyet_roi"]
	switch se := s.Season(); {
	case se == 3 && s.Sum("+dong_am") > 0 && !s.Snow() && (since > 2 || s.Count["tuyet_roi"] == 0):
		return 2
	case se == 2 && (s.Snow() || s.Count["tuyet_roi"] > 0 && since < 2):
		return 3
	default:
		return se
	}
}

// Grows tells whether a crop can stand in the open today: in a warm winter those of autumn live on for a while.
func (s *State) Grows(c *data.Crop) bool {
	return c.Grows(s.Season()) || s.Season() == 3 && c.Grows(2) && s.Date() <= s.Sum("+dong_am")
}

// sort is the kind of goods a thing belongs to, as the prices of a year know it: cu, hat, qua, hoa, ca, vat, hai, mon, co or "".
func (s *State) sort(i *data.Item) string {
	switch i.Kind {
	case "ca":
		return "ca"
	case "vat_nuoi":
		return "vat"
	case "hai":
		return "hai"
	case "mon", "nau", "do_u":
		return "mon"
	case "qua":
		return "qua"
	case "do_co", "ky_vat":
		return "co"
	}
	return s.db.Sort(i.ID)
}

// PickPests takes the caterpillars off a plant. The poultry gets them.
func (s *State) PickPests(t *Tile) bool {
	if t == nil || !t.Bug {
		return false
	}
	t.Bug = false
	s.Count["bat_sau"]++
	if len(s.Herd("chuong_ga")) > 0 {
		s.Grain++
	}
	return true
}

// pests is the night in a year of caterpillars: they settle on a plant here and there, and where they have sat for a day the
// plant does not grow. Ducks that have been out in the yard have eaten their fill of them.
func (s *State) pests(r *rand.Rand) {
	n := s.Sum("+sau")
	ducks := 0
	for _, b := range s.Beasts {
		if (b.Kind == "vit" || b.Kind == "ga") && (b.Out || b.Ate) && s.Grown(b) {
			ducks += 4 + 4*b2i(b.Kind == "vit")
		}
	}
	for i := range s.Tiles {
		t := &s.Tiles[i]
		if t.K != Tilled || t.Crop == "" || t.Dead {
			t.Bug = false
			continue
		}
		if t.Bug && ducks > 0 {
			t.Bug = false
			ducks--
		}
		if t.Bug && !t.Ripe {
			t.Age, t.Care = max(0, t.Age-1), max(0, t.Care-1)
		} else if !t.Bug && n > 0 && r.IntN(1000) < n {
			t.Bug = true
		}
	}
}

// ---------------------------------------------------------------- what the village agrees on

// Law is a custom in force.
type Law struct {
	ID     string
	By     string // who has asked for it
	Since  int    // the first year in which it holds
	Broken int    `json:",omitempty"` // how often the player has not kept to it
}

// Motion is a custom somebody wants for the next year.
type Motion struct{ ID, By string }

const (
	maxLaws  = 3
	canvass  = 8 // days before the meeting: they go from door to door
	restless = 2 // years before a custom that has been dropped may be asked for again
)

// Law finds a custom in force this year.
func (s *State) Law(id string) *Law {
	for _, l := range s.Laws {
		if l.ID == id && l.Since <= s.Year() {
			return l
		}
	}
	return nil
}

// motions lets two people make up their minds what to ask for, some days before the village meets.
func (s *State) motions() {
	if s.Year() < 3 || s.Season() != 3 || s.Date() <= DaysInSeason-canvass || s.Count["xin_le"] == s.Year() {
		return
	}
	s.Count["xin_le"] = s.Year()
	r := rand.New(rand.NewPCG(s.Seed+uint64(s.Year())*1021, 3307))
	s.Motions = nil
	for range 2 {
		var all []Motion
		var w []int
		for _, c := range s.db.CustomL {
			if slices.ContainsFunc(s.Laws, func(l *Law) bool { return l.ID == c.ID }) || slices.ContainsFunc(s.Motions, func(m Motion) bool { return m.ID == c.ID }) ||
				s.Count["bo_le:"+c.ID] > 0 && s.Year()-s.Count["bo_le:"+c.ID] < restless || !s.Fits(c.When...) {
				continue
			}
			for _, l := range c.Plea {
				who, when := l.Tags[0], l.Tags[1:]
				if !s.Lives(s.db.People[who]) || s.Mine(who) || !s.Fits(when...) || slices.ContainsFunc(s.Motions, func(m Motion) bool { return m.By == who }) {
					continue
				}
				n := 2
				if len(c.When)+len(when) > 0 { // because of something that has happened
					n = 5
				}
				if s.Count["co_le:"+c.ID] == 0 {
					n *= 3
				}
				all, w = append(all, Motion{c.ID, who}), append(w, n)
			}
		}
		if i := lot(r, w); i >= 0 {
			s.Motions = append(s.Motions, all[i])
		}
	}
}

// Voters are the grown people of the village.
func (s *State) Voters() (l []*data.Person) {
	for _, p := range s.db.Folk {
		if p.Kind == "" && !p.Guest && p.Age >= 15 && s.Lives(p) && !s.Mine(p.ID) {
			l = append(l, p)
		}
	}
	return l
}

// opinion is how much somebody is for a custom: his trade, his years, his own ways, whose house he lives in, and some of it
// is only his mood that evening. side = the player has spoken for it.
func (s *State) opinion(p *data.Person, m Motion, side bool) int {
	n := int(rand.New(rand.NewPCG(s.Seed+uint64(s.Year()), hashed(p.ID+m.ID))).IntN(7)) - 3
	for who, v := range s.db.Custom[m.ID].Lean {
		if s.db.In(p, who) {
			n += v
		}
	}
	if by := s.db.People[m.By]; by != nil {
		if by.ID == p.ID {
			return 99
		}
		if by.Home != "" && by.Home == p.Home {
			n += 2
		}
	}
	if h := s.Rel(p.ID).Hearts(); side && h >= 5 {
		n += 1 + h/3
	}
	return n
}

func hashed(id string) uint64 {
	h := uint64(14695981039346656037)
	for i := range len(id) {
		h = (h ^ uint64(id[i])) * 1099511628211
	}
	return h
}

// Hands is how the village raises them: who is for the first motion and who for the second. speak = 1 or 2 for the one the
// player has spoken for, 0 when he only listens.
func (s *State) Hands(speak int) (one, two []string) {
	if len(s.Motions) == 0 {
		return
	}
	for _, p := range s.Voters() {
		a, b := s.opinion(p, s.Motions[0], speak == 1), 0
		if len(s.Motions) > 1 {
			b = s.opinion(p, s.Motions[1], speak == 2)
		}
		switch {
		case a <= 0 && b <= 0:
		case a >= b:
			one = append(one, p.ID)
		default:
			two = append(two, p.ID)
		}
	}
	return one, two
}

// Resolve writes the outcome into the book: the motion with more hands holds from New Year on. nil = nobody cared enough.
func (s *State) Resolve(one, two []string) *Law {
	if len(s.Motions) == 0 {
		return nil
	}
	m := s.Motions[0]
	if len(two) > len(one) {
		m = s.Motions[1]
	}
	s.Motions = nil
	if max(len(one), len(two)) < len(s.Voters())/5 {
		return nil
	}
	next := s.Year() + 1
	if s.Season() == 0 { // told in the morning after
		next--
	}
	l := &Law{ID: m.ID, By: m.By, Since: next}
	s.Laws = append(s.Laws, l)
	s.Count["co_le:"+m.ID] = next
	if len(s.Laws) > maxLaws { // the oldest has become a habit, nobody needs it in a book any more
		s.Count["nep:"+s.Laws[0].ID] = next
		s.Laws = s.Laws[1:]
	}
	return l
}

// Review is the custom that the village looks back on tonight, the newest one that has held for a year, and whether it has
// done well. nil = there is none.
func (s *State) Review() (l *Law, well bool) {
	for i := len(s.Laws) - 1; i >= 0 && l == nil; i-- {
		if q := s.Laws[i]; q.Since < s.Year()+b2i(s.Season() == 3) && s.Count["xet:"+q.ID] < q.Since {
			l = q
		}
	}
	if l == nil {
		return nil, false
	}
	n := 58 - 9*min(4, l.Broken) + s.odds100(uint64(len(l.ID))) - 50
	if y := s.vintage(l.Since); y != nil {
		n += s.Pct("than") - 100
	}
	return l, n >= 50 || s.Count["le_hay:"+l.ID] > 0
}

// Tally is how many want to keep the custom they look back on, and how many want to be rid of it: those it has served well, the
// more if it has gone well. speak = 1 when the player has spoken for it, 2 when against.
func (s *State) Tally(l *Law, well bool, speak int) (yes, no int) {
	for _, p := range s.Voters() {
		n := s.opinion(p, Motion{l.ID, l.By}, speak == 1) + 4*b2i(well) - 4*b2i(!well)
		if h := s.Rel(p.ID).Hearts(); speak == 2 && h >= 5 {
			n -= 1 + h/3
		}
		if n > 0 {
			yes++
		} else {
			no++
		}
	}
	return yes, no
}

// Uphold ends the review: the village keeps the custom or drops it.
func (s *State) Uphold(l *Law, keep bool) {
	s.Count["xet:"+l.ID] = l.Since
	if !keep {
		s.Laws = slices.DeleteFunc(s.Laws, func(q *Law) bool { return q == l })
		s.Count["bo_le:"+l.ID] = cmp.Or(s.Year()+b2i(s.Season() == 3), 1)
	}
}

// Banned is the custom that forbids something on a map today, nil when none does.
func (s *State) Banned(what, m string) *Law {
	day := s.Day%YearDays + 1
	for _, l := range s.Laws {
		if c := s.db.Custom[l.ID]; c != nil && l.Since <= s.Year() {
			for _, b := range c.Bans {
				if b.What == what && b.Map == m && day >= b.From && day <= b.To {
					return l
				}
			}
		}
	}
	return nil
}

// Break notes that the player has done it all the same. By the next morning everybody knows.
func (s *State) Break(l *Law) {
	if s.Count["pham_ngay"] != s.Day+1 {
		s.Count["pham_ngay"] = s.Day + 1
		s.Warm(l.By, -15)
		if l.Broken++; l.Broken == 1 {
			s.After(1, "pham_le")
		}
	}
}

// SetMotions lets two people ask for certain customs, for tests and pictures.
func (s *State) SetMotions(ids ...string) {
	s.Motions = nil
	for _, id := range ids {
		if c := s.db.Custom[id]; c != nil {
			s.Motions = append(s.Motions, Motion{id, c.Plea[0].Tags[0]})
		}
	}
}
