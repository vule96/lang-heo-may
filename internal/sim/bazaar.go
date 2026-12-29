package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strings"
)

// Bazaar is one Saturday market. It is settled the Sunday before, so that people can talk about it all week (data/cho).
type Bazaar struct {
	Day    int
	Air    string   `json:",omitempty"` // "" = a morning like most
	Stands []string `json:",omitempty"` // who comes out besides the three who always do
	Needs  []string `json:",omitempty"`
	Tales  []string `json:",omitempty"` // customers with a story who will come by
	Done   []string `json:",omitempty"` // needs and tales that have had their turn
}

const (
	odd     = 50  // of a hundred markets have something of their own
	mats    = 2   // neighbours who find room in the square
	huts    = 4   // and on the market ground
	leaning = .45 // of what he sells there: then the market is known for it
	fading  = .8  // what an earlier morning still counts a week later
)

// MarketBase is how many people stop at the player's own stand on an ordinary morning.
const MarketBase = 8

// saturday is the next market day, today included: a Wednesday too where the village wants a second one.
func (s *State) saturday() int {
	d := s.Day + (5-s.Day%7+7)%7
	if s.Law("cho_hai") != nil {
		d = min(d, s.Day+(2-s.Day%7+7)%7)
	}
	return d
}

// Market tells whether there is one today: nobody sits in the rain, and a feast in the square leaves no room for it.
func (s *State) Market() bool {
	f := s.Feast()
	return s.saturday() == s.Day && !s.Storm() && !s.Wet() && (f == nil || f.Map != "lang_giua")
}

// Air is what this market day, or the next one, is like; nil = like most.
func (s *State) Air() *data.Air {
	b := s.Bazaar
	if b == nil {
		return nil
	}
	for _, a := range s.db.Airs {
		if a.ID == b.Air {
			if a.Knob("khuya", 0) > 0 && (b.Day != s.Day || s.Clock() < NightFrom) { // the morning before it is a morning like most
				return nil
			}
			return a
		}
	}
	return nil
}

// The market that nobody has announced keeps its own hours.
const NightFrom, NightTo = 23 * 60, 25*60 + 45

// MarketHours are the minutes between which the stands are up.
func (s *State) MarketHours() (from, to int) {
	switch a := s.Air(); {
	case a.Knob("khuya", 0) > 0:
		return NightFrom, NightTo
	case a.Knob("dem", 0) > 0:
		return 18 * 60, 22 * 60
	}
	return 7 * 60, 12 * 60
}

// Tonight tells whether the market nobody has announced will gather before the morning.
func (s *State) Tonight() bool {
	b := s.Bazaar
	return b != nil && b.Day == s.Day && s.Clock() < NightTo && !s.Storm() && s.Count["cho_dem_ngay"] != s.Day+1 &&
		slices.ContainsFunc(s.db.Airs, func(a *data.Air) bool { return a.ID == b.Air && a.Knob("khuya", 0) > 0 })
}

// Late tells whether it is going on: until he has sold there himself.
func (s *State) Late() bool { return s.Tonight() && s.Clock() >= NightFrom }

// Widened tells whether the village has built the market ground.
func (s *State) Widened() bool { return s.Stands("cho") }

// Lean is the kind of goods the market lives on, "" before he has sold anything there.
func (s *State) Lean() string {
	best, sum := "", 0.
	for k, v := range s.Trade {
		if sum += v; best == "" || v > s.Trade[best] || v == s.Trade[best] && k < best {
			best = k
		}
	}
	switch {
	case sum < 200:
		return ""
	case s.Trade[best] < leaning*sum:
		return data.Mixed
	}
	return best
}

// Earn notes what a morning at his own stand has brought, by kind of goods.
func (s *State) Earn(by map[string]int) {
	if s.Trade == nil {
		s.Trade = map[string]float64{}
	}
	for k := range s.Trade {
		if s.Trade[k] *= fading; s.Trade[k] < 5 {
			delete(s.Trade, k)
		}
	}
	for k, v := range by {
		if k != "" {
			s.Trade[k] += float64(v)
		}
	}
	if lean := s.Lean(); s.Sign != "" && lean != "" && lean != s.Sign { // the board over the gate is painted anew when it has been wrong for some weeks
		s.Count["cho_lech"]++
	} else {
		s.Count["cho_lech"] = 0
	}
}

// Rename paints the board over the gate anew when the market has long been another one. "" = it stays.
func (s *State) Rename() *data.Trade {
	lean := s.Lean()
	if lean == "" {
		lean = data.Mixed
	}
	if !s.Widened() || s.Sign == lean || s.Sign != "" && s.Count["cho_lech"] < 3 {
		return nil
	}
	s.Sign, s.Count["cho_lech"] = lean, 0
	return s.db.Trade(lean)
}

// bazaar settles the next market when the last one is over.
func (s *State) bazaar() {
	day := s.saturday()
	if b := s.Bazaar; b != nil && (b.Day == day || b.Day > day && s.Law("cho_hai") == nil) {
		return
	}
	b := &Bazaar{Day: day}
	r := rand.New(rand.NewPCG(s.Seed+uint64(day), 4111))
	old := s.Bazaar
	s.Bazaar = b
	b.Air = s.air(r, day)
	busy := map[string]bool{}
	if s.Wife != nil {
		busy[s.Wife.ID] = true
	}
	for id := range keepers {
		busy[id] = true
	}
	// the stands
	w := make([]int, len(s.db.Stands))
	lean := s.Lean()
	for n := map[bool]int{false: mats, true: huts}[s.Widened()]; n > 0 && b.Air != "e"; n-- {
		for i, t := range s.db.Stands {
			w[i] = 0
			if busy[t.Who] || !s.Lives(s.db.People[t.Who]) || !s.fitsOn(day, t.When) || t.Who == "chu_keo" && len(s.db.Needs) == 0 {
				continue
			}
			if l := s.db.Land(t.Who); l != nil && l.Way == "song" { // they come when their boat does (voyage.go)
				continue
			}
			w[i] = 3
			if t.Trade == lean {
				w[i] += 4
			}
			if s.Count["sap:"+t.Who] == 0 {
				w[i] += 3
			}
			if old != nil && slices.Contains(old.Stands, t.Who) {
				w[i] = 1
			}
		}
		i := lot(r, w)
		if i < 0 {
			break
		}
		who := s.db.Stands[i].Who
		b.Stands = append(b.Stands, who)
		busy[who] = true
	}
	delete(busy, "cua") // he leaves his stand alone for a moment when there is something to eat
	a := s.Air()
	if a.Knob("khuya", 0) == 0 && (a.Knob("nit", 0) > 0 || a.Knob("doi", 0) > 0) { // those mornings have rules of their own
		return
	}
	// what somebody needs
	w = make([]int, len(s.db.Needs))
	for n := 1 + r.IntN(2) + b2i(s.Widened()); n > 0; n-- {
		for i, q := range s.db.Needs {
			w[i] = 0
			if last := s.Count["can:"+q.ID]; busy[q.Who] || !s.Lives(s.db.People[q.Who]) || !s.fitsOn(day, q.When) || last > 0 && day-last < 100 {
				continue
			} else {
				w[i] = 1 + 4*b2i(last == 0)
			}
		}
		i := lot(r, w)
		if i < 0 {
			break
		}
		q := s.db.Needs[i]
		b.Needs = append(b.Needs, q.ID)
		s.Count["can:"+q.ID] = day + 1
		busy[q.Who] = true
	}
	// the customers with a story: one that has begun goes on every other week or so
	w = make([]int, len(s.db.Regulars))
	for n := 1 + b2i(s.Widened()); n > 0; n-- {
		for i, t := range s.db.Regulars {
			step := s.Count["khach_quen:"+t.ID]
			w[i] = 0
			if t.Game == "khuya" || step >= len(t.Steps) || slices.Contains(b.Tales, t.ID) || !s.fitsOn(day, t.When) || busy[t.Steps[step].Who] {
				continue
			}
			w[i] = 2 + 3*b2i(step > 0)
			if day-s.Count["khach_ngay:"+t.ID] < 8 {
				w[i] = 1
			}
		}
		if i := lot(r, w); i >= 0 {
			b.Tales = append(b.Tales, s.db.Regulars[i].ID)
		}
	}
}

// keepers have a stand on every market day: seed, preserves, things from the sea.
var keepers = map[string]string{"co_que": "sap1", "co_sim": "sap2", "cua": "sap3"}

// air picks what the day will be like. It is called while the market is being settled.
func (s *State) air(r *rand.Rand, day int) string {
	w := make([]int, len(s.db.Airs))
	usual := r.IntN(100) >= odd
	for i, a := range s.db.Airs {
		if !s.fitsOn(day, a.When) {
			continue
		}
		last := s.Count["phien:"+a.ID]
		switch {
		case a.Weight >= 100: // those of the turn of the year are always held
			s.Count["phien:"+a.ID] = day + 1
			return a.ID
		case a.Knob("khuya", 0) > 0 && (s.Count["quen_xong:ong_khuya"] > 0 || last > 0 && day-last < 100): // once, unless he has slept through it
		case last > 0 && day-last < 60:
		default:
			w[i] = a.Weight * (1 + 3*b2i(last == 0))
		}
	}
	if usual {
		return ""
	}
	i := lot(r, w)
	if i < 0 {
		return ""
	}
	s.Count["phien:"+s.db.Airs[i].ID] = day + 1
	return s.db.Airs[i].ID
}

// fitsOn checks conditions for a day of the coming week: the season is that of the day, the rest is as it is now.
func (s *State) fitsOn(day int, words []string) bool {
	for _, w := range words {
		q, no := strings.CutPrefix(w, "-")
		yes := false
		switch i := slices.Index(data.SeasonID[:], q); {
		case i >= 0:
			yes = day/DaysInSeason%4 == i
		case q == "tet":
			yes = day%YearDays >= YearDays-7
		case q == "dau_nam":
			yes = day >= YearDays && day%YearDays < 7
		default:
			yes = s.Fits(q)
		}
		if yes == no {
			return false
		}
	}
	return true
}

// Trading is the stand somebody has at today's market: "sap1" and so on, "" = none.
func (s *State) Trading(id string) string {
	if !s.Market() || s.Late() {
		return ""
	}
	if at := keepers[id]; at != "" {
		return at
	}
	if b := s.Bazaar; b != nil && b.Day == s.Day {
		if i := slices.Index(b.Stands, id); i >= 0 {
			return "sap" + number(i+4)
		}
	}
	return ""
}

// StandOf finds what somebody sells at the market, nil = he has no stand of that sort.
func (s *State) StandOf(id string) *data.Stand {
	for _, t := range s.db.Stands {
		if t.Who == id {
			return t
		}
	}
	return nil
}

// Wares are the few things that lie on a stand this week.
func (s *State) Wares(t *data.Stand) []string {
	if v := s.Ashore(t.Who); v != nil {
		return s.Cargo(v)
	}
	l := slices.Clone(t.Shop.Groups[0].Goods)
	r := rand.New(rand.NewPCG(s.Seed+uint64(s.Day/7), uint64(len(t.Who))*31+uint64(t.Who[0])))
	r.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
	return l[:min(4, len(l))]
}

// Needed are those who will come for something and have not come yet.
func (s *State) Needed() (l []*data.Need) {
	if b := s.Bazaar; b != nil {
		for _, q := range s.db.Needs {
			if slices.Contains(b.Needs, q.ID) && !slices.Contains(b.Done, q.ID) {
				l = append(l, q)
			}
		}
	}
	return l
}

// Coming are the customers with a story who come by today, and the step each of them has reached.
func (s *State) Coming() (l []*data.Regular) {
	if b := s.Bazaar; b != nil {
		for _, t := range s.db.Regulars {
			if slices.Contains(b.Tales, t.ID) && !slices.Contains(b.Done, t.ID) && s.Count["khach_quen:"+t.ID] < len(t.Steps) {
				l = append(l, t)
			}
		}
	}
	return l
}

// Step is where the story of a customer stands.
func (s *State) Step(t *data.Regular) *data.Visit {
	return t.Steps[min(s.Count["khach_quen:"+t.ID], len(t.Steps)-1)]
}

// Visited ends a visit: further = the story has gone on by a step.
func (s *State) Visited(t *data.Regular, further bool) {
	s.Bazaar.Done = append(s.Bazaar.Done, t.ID)
	s.Count["khach_ngay:"+t.ID] = s.Day + 1
	if !further {
		return
	}
	v := s.Step(t)
	if s.Count["khach_quen:"+t.ID]++; v.Diary != "" {
		s.Count["quen_xong:"+t.ID] = s.Day + 1
		s.Write("khach_quen."+t.ID, v.Diary)
	}
}

// SetMarket makes today a market day of a certain kind, for tests and pictures: "" = one like most.
func (s *State) SetMarket(air string, stands, needs, tales []string) {
	for s.Weekday() != 5 || s.Feast() != nil && s.Feast().Map == "lang_giua" {
		s.Day++
	}
	s.Weather = "nang"
	s.Bazaar = &Bazaar{Day: s.Day, Air: air, Stands: stands, Needs: needs, Tales: tales}
}
