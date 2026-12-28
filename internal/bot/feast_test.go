package bot

import (
	"heomay/internal/sim"
	"strings"
	"testing"
)

// Every feast of the year opens, its game can be played to the end, somebody can be talked to, and whoever was asked to come is there.
func TestFeasts(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 9)
	f := NewFarmer(New(g), 2)
	f.Girl = "man"
	f.Hush(nil)
	s := g.S
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = p.Kind == ""
	}
	s.Rel("man").Pts = 600
	for _, k := range []string{"ga", "bo", "cuu", "cho", "ngua"} {
		b := s.Join(k, g.DB.Kinds[k].CoatL[0], g.DB.Kinds[k].Names[0], 200)
		b.Pts = 700
	}
	for i := range s.Bag {
		s.Bag[i] = sim.Stack{}
	}
	s.Tools["can_cau"], s.Count["nha"] = 1, 2
	for _, q := range g.DB.Feasts {
		day := q.Season*sim.DaysInSeason + q.Date - 1
		s.Day, s.Weather, s.Tomorrow, s.Tired, s.Stam, s.Money = day, "nang", "nang", 0, s.StamMax, 5000
		s.Bag[0], s.Bag[1], s.Bag[2] = sim.Stack{ID: "ca_kho", N: 3}, sim.Stack{ID: "bi_do", N: 3}, sim.Stack{ID: "can_cau", N: 1}
		s.Escort = nil
		if q.Pair {
			s.Escort = &sim.Escort{ID: "man", Day: day}
		}
		s.Min = float64(max(sim.Morning, q.From-90))
		g.W.Morning()
		g.W.Place("nong_trai", "nha_minh")
		f.Quiet()
		f.feast()
		if s.Count["hoi:"+q.ID] != day+1 {
			t.Errorf("%s has not begun", q.ID)
		}
		if q.Game != "" && !s.Played(q) {
			t.Errorf("%s: nothing was played", q.ID)
		}
		if q.Pair && s.Count["cap:"+q.ID] != day+1 {
			t.Errorf("%s: no evening for two", q.ID)
		}
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	t.Logf("won %d of %d", s.Count["thang_hoi"], s.Count["du_thi"])
}

// Whoever asks a girl to a feast and does not turn up hears of it in the morning.
func TestStoodUp(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 9)
	b := New(g)
	b.Hush(nil)
	s := g.S
	s.Rel("man").Met, s.Rel("man").Pts = true, 500
	for _, q := range g.DB.Feasts {
		if q.Pair {
			s.Day = q.Season*sim.DaysInSeason + q.Date - 1
			break
		}
	}
	s.Escort = &sim.Escort{ID: "man", Day: s.Day}
	s.Sleep(false)
	if !strings.Contains(strings.Join(s.Morn, " "), "lo_hen:man") || s.Rel("man").Pts > 430 {
		t.Errorf("she says nothing: %v, %d", s.Morn, s.Rel("man").Pts)
	}
	g.W.Morning()
	g.Peek("wake")
	b.Hush(nil)
	for _, e := range b.Bad {
		t.Error(e)
	}
}
