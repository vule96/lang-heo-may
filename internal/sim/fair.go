package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strings"
)

// Fair is a feast of one year. Whoever runs it settles some days ahead what it will be like (data/hoi); what has come of it
// is remembered until the next one.
type Fair struct {
	Day     int
	Theme   string `json:",omitempty"` // "" = as it has always been
	Visitor string `json:",omitempty"`
	Again   bool   `json:",omitempty"` // the player has met him at an earlier feast
	Mishap  string `json:",omitempty"`
	How     string `json:",omitempty"` // what has been done about it
	Came    int    `json:",omitempty"` // the minute the player walked in, 0 = he has stayed away
	Rank    int    `json:",omitempty"` // his place, 0 = he has only looked on
	Last    *Fair  `json:",omitempty"` // the year before
}

const (
	ahead    = 6   // days: a feast comes about as often as that
	goesBad  = 20  // of a hundred feasts
	hasGuest = 30  // of a hundred; never both at once
	notice   = 4   // days between an event and the feast in its honour
	apart    = 24  // days between two of those
	seldom   = 200 // days before the same thing goes wrong again
)

// dated is the feast of a day as the calendar has it.
func (s *State) dated(day int) *data.Feast {
	for _, f := range s.db.Feasts {
		if f.Season == day/DaysInSeason%4 && f.Date == day%DaysInSeason+1 {
			return f
		}
	}
	for _, f := range s.db.Specials {
		if q := s.Fairs[f.ID]; q != nil && q.Day == day {
			return f
		}
	}
	return nil
}

// FeastOn is the feast of a day, nil when there is none: that of this very year as soon as it is settled.
func (s *State) FeastOn(day int) *data.Feast {
	f := s.dated(day)
	if f == nil {
		return nil
	}
	q := s.Fairs[f.ID]
	if q == nil || q.Day != day {
		return f
	}
	if o := s.held[f.ID]; o != nil {
		return o
	}
	if s.held == nil {
		s.held = map[string]*data.Feast{}
	}
	var v *data.Visitor
	if i := slices.IndexFunc(s.db.Visitors, func(v *data.Visitor) bool { return v.ID == q.Visitor }); i >= 0 {
		v = s.db.Visitors[i]
	}
	s.held[f.ID] = f.Edition(s.db.Theme[q.Theme], v, q.Again, s.echo(f, q))
	return s.held[f.ID]
}

// Fair is what is known about the feast of today, nil when there is none.
func (s *State) Fair() *Fair {
	if f := s.dated(s.Day); f != nil {
		if q := s.Fairs[f.ID]; q != nil && q.Day == s.Day {
			return q
		}
	}
	return nil
}

// fairs settles the feasts of the next days.
func (s *State) fairs() {
	s.occasion()
	for d := range ahead + 1 {
		if f := s.dated(s.Day + d); f != nil {
			if q := s.Fairs[f.ID]; q == nil || q.Day != s.Day+d {
				s.plan(f, s.Day+d)
			}
		}
	}
}

// plan makes up this year's feast. It has luck of its own, so that a new theme changes nothing else in the year.
func (s *State) plan(f *data.Feast, day int) {
	q := &Fair{Day: day}
	if old := s.Fairs[f.ID]; old != nil {
		l := *old
		l.Last = nil
		q.Last = &l
	}
	if s.Fairs == nil {
		s.Fairs = map[string]*Fair{}
	}
	s.Fairs[f.ID] = q
	delete(s.held, f.ID)
	if day < YearDays { // the first year shows how it always is
		return
	}
	r := rand.New(rand.NewPCG(s.Seed+uint64(day), 2027))
	w := make([]int, len(s.db.ThemeL)+1)
	some := false
	for i, t := range s.db.ThemeL {
		if t.Feast != f.ID || !s.Fits(t.When...) {
			continue
		}
		some = true
		switch last := s.Count["de:"+t.ID]; {
		case last == 0:
			w[i] = 5
			if slices.ContainsFunc(t.When, func(k string) bool { return strings.HasPrefix(k, "vua:") }) { // people still talk about it
				w[i] = 25
			}
		case day-last > 2*YearDays-10:
			w[i] = 2
		}
	}
	if some && (q.Last == nil || q.Last.Theme != "") {
		w[len(w)-1] = 1
	}
	if i := lot(r, w); i >= 0 && i < len(s.db.ThemeL) {
		q.Theme = s.db.ThemeL[i].ID
		s.Count["de:"+q.Theme] = day + 1
	}
	switch k := r.IntN(100); {
	case k < goesBad && day-s.Count["hong"] > ahead:
		w = make([]int, len(s.db.Mishaps))
		for i, m := range s.db.Mishaps {
			if last := s.Count["hong:"+m.ID]; slices.Contains(m.Feasts, f.ID) && s.Fits(m.When...) && (last == 0 || day-last > seldom) {
				w[i] = 1 + 3*b2i(last == 0)
			}
		}
		if i := lot(r, w); i >= 0 {
			q.Mishap = s.db.Mishaps[i].ID
			s.Count["hong"], s.Count["hong:"+q.Mishap] = day+1, day+1
		}
	case k >= goesBad && k < goesBad+hasGuest*s.Pct("khach_hoi")/100:
		w = make([]int, len(s.db.Visitors))
		for i, v := range s.db.Visitors {
			if last := s.Count["khach:"+v.ID]; slices.Contains(v.Feasts, f.ID) && s.Fits(v.When...) && (last == 0 || day-last > 50) {
				w[i] = 1 + 2*b2i(last == 0)
			}
		}
		if i := lot(r, w); i >= 0 {
			q.Visitor = s.db.Visitors[i].ID
			q.Again = s.Rel(q.Visitor).Met
			s.Count["khach:"+q.Visitor] = day + 1
		}
	}
}

// lot draws one of the weights, -1 when all are nothing.
func lot(r *rand.Rand, w []int) int {
	sum := 0
	for _, n := range w {
		sum += n
	}
	if sum == 0 {
		return -1
	}
	k := r.IntN(sum)
	for i, n := range w {
		if k -= n; k < 0 {
			return i
		}
	}
	return -1
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// echo is what the host still has to say about last year.
func (s *State) echo(f *data.Feast, q *Fair) *data.Line {
	l := q.Last
	if l == nil {
		return nil
	}
	key := "vang"
	switch {
	case l.How != "":
		key = l.Mishap + "." + l.How
	case l.Rank == 1:
		key = "nhat"
	case l.Rank == 2 || l.Rank == 3:
		key = "nhi"
	case l.Rank > 3:
		key = "thua"
	case l.Came > 0:
		key = "xem"
	}
	var o []*data.Line
	for i := range s.db.Echoes {
		if e := &s.db.Echoes[i]; e.Key == key && (e.Feast == f.ID || e.Feast == "*") {
			o = append(o, &e.Line)
		}
	}
	if len(o) == 0 {
		return nil
	}
	return o[(q.Day/YearDays+f.Date)%len(o)]
}

// occasion calls a feast that is in no calendar: the village has finished something, or come through something.
func (s *State) occasion() {
	if s.Day-s.Count["hoi_them"] < apart*100/max(1, s.Pct("hoi_them")) && s.Count["hoi_them"] > 0 {
		return
	}
	day := s.Day + notice
	for _, f := range s.db.Specials {
		if s.Fairs[f.ID] != nil || !s.Fits(f.When...) {
			continue
		}
		for ; day < s.Day+2*notice; day++ {
			if s.free(day) {
				if s.Fairs == nil {
					s.Fairs = map[string]*Fair{}
				}
				s.Fairs[f.ID] = &Fair{Day: day}
				s.Count["hoi_them"] = day + 1
				return
			}
		}
		return
	}
}

// free tells whether nothing else is on that day: no feast around it, no market, no wedding.
func (s *State) free(day int) bool {
	if day%7 >= 5 || s.Fiancee != "" && s.WedDay == day {
		return false
	}
	for d := -1; d < 2; d++ {
		if s.dated(day+d) != nil {
			return false
		}
	}
	return !slices.ContainsFunc(s.db.Couples, func(c data.Couple) bool { return s.Count["hen:"+c.Girl] == day })
}

// Hold puts the farm on the day of a feast that is the way one wants it: for tests and for the workshop. what is a feast, or
// feast.theme; the others may be empty. again = the visitor has been here before. What is on file becomes last year's.
func (s *State) Hold(what, visitor, mishap string, again bool) *data.Feast {
	id, _, _ := strings.Cut(what, ".")
	q := &Fair{Visitor: visitor, Mishap: mishap, Again: again, Last: s.Fairs[id]}
	if s.db.Theme[what] != nil {
		q.Theme = what
	}
	q.Day = YearDays + 4 // for one that is in no calendar
	for _, f := range s.db.Feasts {
		if f.ID == id {
			q.Day = YearDays + f.Season*DaysInSeason + f.Date - 1
		}
	}
	s.Day, s.held = q.Day, nil
	if s.Fairs == nil {
		s.Fairs = map[string]*Fair{}
	}
	s.Fairs[id] = q
	if f := s.Feast(); f != nil {
		s.Min = float64(max(f.From+30, 9*60))
	}
	return s.Feast()
}
