package scene

import (
	"heomay/internal/data"
	"heomay/internal/sim"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// through presses on until nothing but the village is on the screen, playing every game as it comes. It says whether it got there.
func through(g *Game) bool {
	for n := 0; n < 40000; n++ {
		if g.Look().Screen == "play" && !g.Busy() {
			return true
		}
		in := Input{}
		if k, ok := g.Help(); ok {
			in.Held = k
		} else if n%2 == 1 {
			in.Held = BOk
		}
		g.Update(in)
		if n%50 == 0 {
			g.Draw()
		}
	}
	return false
}

// fairground is a farm with a bit of everything on the day of a feast.
func fairground(g *Game, what, visitor, mishap string, again bool) *data.Feast {
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Money, s.Count["mo_dau"], s.Count["nha"] = 90000, 1, 3
	for _, k := range g.DB.KindL {
		b := s.Join(k.ID, k.CoatL[0], k.Names[0], k.Grow+5)
		b.Pts = 700
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = p.ID != visitor || again
	}
	for _, id := range []string{"trung", "ca_kho", "bi_do", "quang_bac", "go"} {
		s.Add(id, 3, 1)
	}
	s.Write("bao_quat.minh", "Bão quật ruộng.")
	s.Hold(what, visitor, mishap, again)
	f := s.Feast()
	g.Farm(s)
	g.Reset(newPlay())
	g.W.Me.Map, g.W.Me.X, g.W.Me.Y = f.Map, f.X, f.Y+40
	return f
}

// Whatever the village makes of a feast can be read, seen and played, and leaves its mark.
func TestFairs(t *testing.T) {
	g := load(t)
	what := []string{}
	for _, t := range g.DB.ThemeL {
		what = append(what, t.ID)
	}
	for _, f := range g.DB.Specials {
		what = append(what, f.ID)
	}
	for _, id := range what {
		f := fairground(g, id, "", "", false)
		if q := g.DB.Theme[id]; q != nil && f.Theme != q {
			t.Fatalf("%s is not held", id)
		}
		if !g.festive() || !through(g) {
			t.Errorf("%s does not open", id)
		}
		if g.S.Fair().Came == 0 {
			t.Errorf("%s: nobody has seen him come", id)
		}
		if f.Game == "" || f.Game == "dua" {
			continue
		}
		if f.Game == "cau" {
			g.S.Landed(f, "ca_thu", 45)
		}
		g.host(f, g.DB.People[f.Host], func() {})
		g.Update(Input{})
		for n := 0; n < 4000 && len(g.Look().Picks) == 0; n++ { // "Tham gia" comes first
			g.Update(Input{Held: []Btn{0, BOk}[n%2]})
		}
		if !through(g) {
			t.Fatalf("%s does not end: %+v", id, g.Look())
		}
		if !g.S.Played(f) {
			t.Errorf("%s has not been played", id)
		}
	}
}

// What stands about for a feast leaves the well, the notice board and every door as they are on other days.
func TestFeastsLeaveTheWay(t *testing.T) {
	g := load(t)
	var what []string
	for _, l := range [][]*data.Feast{g.DB.Feasts, g.DB.Specials} {
		for _, f := range l {
			what = append(what, f.ID)
		}
	}
	for _, q := range g.DB.ThemeL {
		what = append(what, q.ID)
	}
	for _, id := range what {
		f := fairground(g, id, "", "", false)
		m := g.W.Maps[f.Map]
		for _, a := range spots[f.Map] {
			if q := m.Places[a.at]; a.at != "sap_minh" && (!m.Free(q.X, q.Y) || g.W.Way(q.X, q.Y) == nil) {
				t.Errorf("%s stands before %s", id, a.at)
			}
		}
		for _, d := range m.Doors {
			if g.W.Way(float64(d.X+d.W/2), float64(d.Y+d.H/2)) == nil {
				t.Errorf("%s bars the way to %s", id, d.To)
			}
		}
	}
}

// Everybody who comes for a feast has his say there, at the first time and at the next.
func TestVisitors(t *testing.T) {
	g := load(t)
	for _, v := range g.DB.Visitors {
		for _, id := range v.Feasts {
			for _, again := range []bool{false, true} {
				f := fairground(g, id, v.ID, "", again)
				if again {
					g.S.Count["anh"], g.S.Count["anh:chung"] = 5, 5
				}
				a := g.W.ByID[v.ID]
				if g.atFeast(a) == nil {
					t.Errorf("%s does not come to %s", v.ID, id)
					continue
				}
				g.feasting(a, func() {})
				if !through(g) {
					t.Fatalf("%s at %s does not come to an end", v.ID, id)
				}
				for _, rank := range []int{1, 3} {
					g.parting(f, rank)
					if !through(g) {
						t.Fatalf("%s at %s does not say goodbye", v.ID, id)
					}
				}
				if gift := v.Knobs["qua"]; gift != "" && g.S.Has(gift) != 1 {
					t.Errorf("%s has given %d of %s", v.ID, g.S.Has(gift), gift)
				}
			}
		}
	}
}

// All that is written for the feasts fits on the boards, and what is said about people and years has one right answer.
func TestFairWords(t *testing.T) {
	g := load(t)
	read := func(where, s string, wide int) {
		q := g.Fill(g.DB.People["chu_noi"], s)
		if strings.ContainsAny(q, "{}") {
			t.Errorf("%s: unknown name in braces: %s", where, s)
		}
		for _, r := range q {
			if !g.A.F.Has(string(r)) {
				t.Errorf("%s: no letter %q in: %s", where, r, s)
			}
		}
		if n := len(g.A.F.Wrap(q, 580)); n > 3 {
			t.Errorf("%s: %d lines long: %s", where, n, s)
		}
		if w := g.A.F.Width(q); wide > 0 && w > wide {
			t.Errorf("%s: %d wide: %s", where, w, s)
		}
	}
	say := func(where string, l ...data.Line) {
		for _, q := range l {
			read(where, q.Text, 0)
			if _, ok := moods[q.Mood]; !ok {
				t.Errorf("%s: no face %q", where, q.Mood)
			}
		}
	}
	for _, q := range g.DB.ThemeL {
		read(q.ID, q.Name, 150)
		read(q.ID, q.News, 0)
		read(q.ID, q.Ask, 0)
		read(q.ID, q.Rule, 0)
		say(q.ID, slices.Concat(q.Open, q.Lines, q.Talk, []data.Line{q.First, q.Next, q.Last, q.After})...)
		for _, v := range q.Verses {
			for _, half := range strings.Split(v, " / ") {
				read(q.ID, half, 230)
			}
		}
	}
	for _, f := range g.DB.Specials {
		read(f.ID, f.News, 0)
		say(f.ID, slices.Concat(f.Open, f.Lines, []data.Line{f.First, f.Next, f.Last, f.After})...)
	}
	for _, v := range g.DB.Visitors {
		say(v.ID, slices.Concat(v.Lines, v.Talk)...)
	}
	for _, e := range g.DB.Echoes {
		say(e.Feast+" "+e.Key, e.Line)
	}
	fairground(g, "trung_thu.nguoi", "", "", false)
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 1))
		for name, l := range map[string][]data.Riddle{"nguoi": g.aboutPeople(r), "chuyen": g.aboutTheYear(r), "nguoc": backwards(g.DB.Riddles, r)} {
			if len(l) < 5 {
				t.Fatalf("%s: only %d riddles", name, len(l))
			}
			for _, q := range l {
				read(name, q.Text, 0)
				a := slices.Clone(q.Answers)
				slices.Sort(a)
				if len(slices.Compact(a)) != 3 {
					t.Errorf("%s: %q has the answers %q", name, q.Text, q.Answers)
				}
			}
		}
	}
}
