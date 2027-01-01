package sim

import (
	"fmt"
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strings"
)

// Asked is a favour on the board, or one the player has taken on.
type Asked struct {
	ID   string
	Till int  // last day
	Got  bool `json:",omitempty"` // the parcel has been fetched
}

// Pinned is how many favours hang on the board at most, Carried how many one can take on.
const Pinned, Carried = 4, 5

// pin renews the board in the night: old papers come down, a new one or two go up.
func (s *State) pin(r *rand.Rand) {
	s.Board = slices.DeleteFunc(s.Board, func(a *Asked) bool {
		f := s.db.Favour[a.ID]
		return a.Till < s.Day || f == nil || f.To == "" && !s.InReach(f.Item, f.N, a.Till-s.Day)
	})
	s.Taken = slices.DeleteFunc(s.Taken, func(a *Asked) bool {
		f := s.db.Favour[a.ID]
		if f == nil || a.Till < s.Day {
			if f != nil {
				s.Warm(f.Who, -20) // he said he would
				s.Count["tre:"+a.ID] = s.Day
				if a.Got {
					s.Take("goi_do", 1)
				}
			}
			return true
		}
		return false
	})
	if s.Day < 6 {
		return
	}
	for n := 1 + r.IntN(2); n > 0 && len(s.Board) < Pinned+s.Sum("+viec"); n-- {
		var l []*data.Favour
		for _, f := range s.db.FavourL {
			if s.asks(f) {
				l = append(l, f)
			}
		}
		if len(l) == 0 {
			return
		}
		f := l[r.IntN(len(l))]
		s.Board = append(s.Board, &Asked{ID: f.ID, Till: s.Day + f.Days})
		s.Count["dan:"+f.ID] = s.Day
	}
}

// asks: whether a favour may go up now.
func (s *State) asks(f *data.Favour) bool {
	p := s.db.People[f.Who]
	if !s.Lives(p) || f.To != "" && (!s.Lives(s.db.People[f.To]) || !s.Rel(f.To).Met) || !s.Rel(f.Who).Met || s.Rel(f.Who).Hearts() < f.Hearts {
		return false
	}
	if last := s.Count["dan:"+f.ID]; last > 0 && s.Day-last < 25 {
		return false
	}
	if len(f.Seasons) > 0 && !slices.Contains(f.Seasons, s.Season()) {
		return false
	}
	for _, a := range append(append([]*Asked{}, s.Board...), s.Taken...) {
		if q := s.db.Favour[a.ID]; q == nil || q.Who == f.Who {
			return false
		}
	}
	return f.To != "" || s.InReach(f.Item, f.N, f.Days-1) // a day to spare
}

// Lives tells whether somebody lives in the village yet.
func (s *State) Lives(p *data.Person) bool {
	if p != nil && strings.Contains(p.After, ":") { // somebody a story brings here
		return s.Fits(p.After)
	}
	return p != nil && (p.After == "" || s.Count["lang:"+p.After] > 0)
}

// Accept takes a favour down from the board. "" = taken on.
func (s *State) Accept(i int) string {
	if len(s.Taken) >= Carried {
		return fmt.Sprintf("Đang nhận %d việc rồi, làm bớt đã.", Carried)
	}
	a := s.Board[i]
	if f := s.db.Favour[a.ID]; f.To != "" {
		if s.Add("goi_do", 1, 0) > 0 {
			return "Túi đồ đầy, không cầm được gói đồ."
		}
		a.Got = true
	}
	s.Board = slices.Delete(s.Board, i, i+1)
	s.Taken = append(s.Taken, a)
	return ""
}

// Brought is how many of a thing can be handed over now. Hay is fetched from the barn: it never lies in the bag.
func (s *State) Brought(id string) int {
	if id == "co_kho" {
		return s.Has(id) + s.Fodder
	}
	return s.Has(id)
}

// Owed finds a favour that can be finished with this person now: things brought, or a parcel delivered.
func (s *State) Owed(id string) (*Asked, *data.Favour) {
	for _, a := range s.Taken {
		f := s.db.Favour[a.ID]
		if f.To == id && a.Got && s.Has("goi_do") > 0 || f.To == "" && f.Who == id && s.Brought(f.Item) >= f.N {
			return a, f
		}
	}
	return nil, nil
}

// PayFor is what a favour is worth to them this year.
func (s *State) PayFor(f *data.Favour) int { return f.Pay * s.Pct("viec") / 100 }

// Settle finishes it: money, warmth, sometimes a present. It returns what did not fit in the bag.
func (s *State) Settle(a *Asked, f *data.Favour) (left int) {
	if f.To != "" {
		s.Take("goi_do", 1)
		s.Warm(f.To, 25)
	} else {
		n := min(f.N, s.Has(f.Item))
		s.Take(f.Item, n)
		if f.Item == "co_kho" {
			s.Fodder -= f.N - n
		}
	}
	s.Money += s.PayFor(f)
	s.Earned += s.PayFor(f)
	s.Warm(f.Who, 60)
	s.Count["giup"]++
	s.Taken = slices.DeleteFunc(s.Taken, func(b *Asked) bool { return b == a })
	if f.Gift != "" {
		if left = s.Add(f.Gift, f.GiftN, 0); left > 0 {
			left = s.Store(s.Chest, f.Gift, left, 0)
		}
	}
	return left
}
