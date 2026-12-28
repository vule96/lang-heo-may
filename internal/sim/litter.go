package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strings"
)

// Dogs, cats and horses have friends of their own in the village. When the player's own has met a neighbour's often enough on
// his walks there are young ones, and he may keep one of them: two of a kind are the most. Horses meet at the races.

const (
	romps  = 3  // days on which two must have met
	suckle = 14 // days the young ones look for a home
	pair   = 2  // of a kind, at most
	liking = 3  // hearts the player's own must have
)

// Litter is what a neighbour's animal has with the player's own: on its way first, then young ones that look for a home.
type Litter struct {
	Kind, Mom  string
	Host       string // who tells of it and gives them away
	Born, Gone int    // the day they are there, and the day the last one has found a home
	Pups       []Unborn
}

// Here tells whether the young ones can be seen already.
func (l *Litter) Here(s *State) bool { return s.Day >= l.Born }

// Dad is the player's own.
func (l *Litter) Dad() string { return l.Pups[0].Dad }

// About fills in the names of both.
func (l *Litter) About(s string) string {
	return strings.NewReplacer("{thu}", l.Dad(), "{me}", l.Mom).Replace(s)
}

// Own counts the player's animals of a kind, wherever they live.
func (s *State) Own(kind string) (n int) {
	for _, b := range s.Beasts {
		if b.Kind == kind {
			n++
		}
	}
	return n
}

// Expecting finds the litter of a kind, nil = there is none.
func (s *State) Expecting(kind string) *Litter {
	for _, l := range s.Litters {
		if l.Kind == kind {
			return l
		}
	}
	return nil
}

// Romp is an hour the player's own spends with one of the village's. It returns the days they have met so far.
func (s *State) Romp(r *data.Resident, b *Beast) int {
	days, last := "choi:"+r.Name, "choi_ngay:"+r.Name
	if s.Count[last] == s.Day+1 {
		return s.Count[days]
	}
	s.Count[last] = s.Day + 1
	s.Count[days]++
	if s.Count[days]%romps == 0 && s.Pairs(b) {
		s.Breed(b, &Beast{Kind: r.Kind, Coat: r.Coat, Name: r.Name}, r.Owner, 26, suckle)
	}
	return s.Count[days]
}

// Pairs tells whether an animal of the player may have young ones with one of the village's now.
func (s *State) Pairs(b *Beast) bool {
	return s.Grown(b) && b.Sick == 0 && b.Hearts() >= liking && s.Own(b.Kind) < pair && s.Expecting(b.Kind) == nil
}

// Breed puts a litter on its way: about so many days until it is born, and then so many to choose from it. One at least shows
// whose it is.
func (s *State) Breed(b, mom *Beast, host string, days, stay int) {
	k := s.Of(b)
	own := uint64(0) // what runs in her line is the same every time
	for _, c := range mom.Name {
		own = own*31 + uint64(c)
	}
	mom.Line = AnyCoat(k, rand.New(rand.NewPCG(s.Seed, own)))
	r := s.Rand2(b.ID)
	n := 1
	if k.House == "" {
		n = 3 + r.IntN(3)
	}
	l := &Litter{Kind: b.Kind, Mom: mom.Name, Host: host, Born: s.Day + days + r.IntN(8)}
	l.Gone = l.Born + stay
	for range n {
		l.Pups = append(l.Pups, s.expect(mom, b, r))
	}
	if n > 1 && !slices.ContainsFunc(l.Pups, func(u Unborn) bool { return u.Coat == b.Coat }) {
		l.Pups[r.IntN(n)].Coat = b.Coat
	}
	s.Litters = append(s.Litters, l)
}

// Keep brings one of a litter home. The stable holds one horse: another one lodges with ông Nghé.
func (s *State) Keep(l *Litter, i int, name string) *Beast {
	full := s.db.Kinds[l.Kind].House == "chuong_ngua" && len(s.Herd("chuong_ngua")) > 0
	b := s.Join(l.Kind, l.Pups[i].Coat, name, s.Day-l.Born)
	b.Kin, b.Away = l.Pups[i].Kin, full
	if l.Pups = slices.Delete(l.Pups, i, i+1); len(l.Pups) == 0 {
		s.Litters = slices.DeleteFunc(s.Litters, func(q *Litter) bool { return q == l })
	}
	return b
}

// Swap brings the horse that lodges elsewhere home; the one of the stable goes there instead.
func (s *State) Swap(b *Beast) {
	for _, q := range s.Herd("chuong_ngua") {
		q.Away, q.Out = true, false
	}
	b.Away = false
}

// Best is the grown animal of a kind that is well, knows a trick best and likes the player most. nil = there is none.
func (s *State) Best(kind, trick string) (best *Beast) {
	worth := func(b *Beast) int { return b.Tricks[trick]*2000 + b.Pts - min(1, b.Sick)*1_000_000 }
	for _, b := range s.Beasts {
		if b.Kind == kind && s.Grown(b) && (best == nil || worth(b) > worth(best)) {
			best = b
		}
	}
	return best
}
