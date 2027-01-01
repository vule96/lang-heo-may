package scene

import (
	"heomay/internal/sim"
	"slices"
	"testing"
)

// A click on any name of the painted map runs him there from every corner of the valley: through the door of an open house, up to the door of a shut one.
func TestRunToPlaces(t *testing.T) {
	g := load(t)
	open, shut, longest := 0, 0, 0
	for _, min := range []float64{630, 1300} {
		for _, start := range [][2]string{{"nha_minh", "cua"}, {"nong_trai", "nha_minh"}, {"nui", "ho"}, {"rung", "suoi"}, {"ben_thuyen", "ghe1"}, {"bai_dau", "nha_dau"}, {"dinh_lang", "cua"}} {
			for place, room := range placeOf {
				s := sim.New(g.DB, "Vũ", "Heo May", 3)
				s.Day, s.Min, s.Count["mo_dau"], s.Count["ghep_bia"] = 11, min, 1, 1<<6
				for _, w := range g.DB.Publics {
					s.Count["lang:"+w.ID] = 1
				}
				for _, p := range g.DB.Folk {
					s.Rel(p.ID).Met = true
				}
				g.Farm(s)
				g.Peek("play")
				if _, ok := g.W.Maps[start[0]].Places[start[1]]; !ok {
					t.Fatal(start)
				}
				g.W.Place(start[0], start[1])
				for range 3 {
					g.Update(Input{})
				}
				p := g.stack[0].(*play)
				p.at = start[0]
				c := newCalendar(g)
				g.Push(c)
				g.Draw()
				for i, n := range c.names {
					if n != place {
						continue
					}
					for _, h := range c.hits {
						if h.id == 100+i {
							g.Update(Input{Click: true, Moved: true, Held: BOk, MX: h.x + h.w/2, MY: h.y + h.h - 3})
						}
					}
				}
				to, at, in := g.goal(place)
				if g.Top() == Scene(c) { // he is there already, or the road is not built yet
					if g.W.Me.Map != to && g.W.Route(g.W.Me.Map, to) != nil {
						t.Errorf("%v at %v: %s refused", start, min, place)
					}
					continue
				}
				n, held := 0, Input{Drag: true, Held: BOk}
				for ; n < 12000 && (p.trip.place != "" || g.Busy()) && g.Top() == g.stack[0]; n++ {
					if g.Update(held); n == 5 {
						held = Input{}
					}
				}
				b := g.W.Me
				if g.Top() != g.stack[0] {
					t.Logf("%v at %v: %s: something came up on %s", start, min, place, b.Map)
					continue
				}
				if longest = max(longest, n); b.Map != to || !in && (abs(int(b.X-at.X)) > 20 || abs(int(b.Y-at.Y)) > 20) {
					t.Errorf("%v at %v: %s ends on %s at %.0f,%.0f, not %s %v (%s), after %d frames", start, min, place, b.Map, b.X, b.Y, to, at, room, n)
				}
				if in {
					open++
				} else {
					shut++
				}
			}
		}
	}
	if open < 40 || shut < 40 {
		t.Errorf("only %d runs ended in a room and %d before a door", open, shut)
	}
	t.Logf("%d into rooms, %d outside, the longest %d frames", open, shut, longest)
}

// Somebody near by is spoken to instead of being missed with the hoe; work that waits ahead still comes first, and a stroke at nothing is free.
func TestTalkBeforeHoe(t *testing.T) {
	g := load(t)
	for _, at := range [][2]string{{"lang_giua", "gieng"}, {"nong_trai", "nha_minh"}} {
		s := sim.New(g.DB, "Vũ", "Heo May", 3)
		s.Day, s.Min, s.Count["mo_dau"] = 12, 600, 1
		g.Farm(s)
		g.Peek("play")
		g.W.Place(at[0], at[1])
		p, b := g.stack[0].(*play), &g.W.Me
		b.Y += 30
		m := g.W.Maps[at[0]]
		p.at = at[0]
		for _, a := range g.W.Folk {
			a.Away = true
		}
		g.W.Herd = nil
		a := g.W.ByID["man"]
		for d := range b.Dir + 4 {
			if d > 3 {
				break
			}
			for _, o := range [][2]float64{{24, 0}, {-24, 0}, {0, 20}, {0, -20}, {17, 14}} {
				a.Away, a.Map, a.X, a.Y, a.Go = false, at[0], b.X+o[0], b.Y+o[1], false
				b.Dir, p.slot = d, 0
				if h := p.look(g, m); h.text != "Nói chuyện" {
					t.Errorf("%s: facing %d, she at %v: %q", at[0], d, o, h.text)
				}
			}
		}
		a.X = b.X + 60
		if h := p.look(g, m); h.text == "Nói chuyện" {
			t.Error("too far to talk")
		}
	}
}

// Withered plants are in the way in the new season: whatever he holds, the prompt leads to the sickle, and then the soil takes seed again.
func TestWitheredBed(t *testing.T) {
	g := load(t)
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Min, s.Count["mo_dau"] = 32, 600, 1
	s.Bag[6] = sim.Stack{ID: "hat_hanh_tim", N: 1}
	g.Farm(s)
	g.Peek("play")
	p, b, m := g.stack[0].(*play), &g.W.Me, g.W.Maps["nong_trai"]
	for _, a := range g.W.Folk {
		a.Away = true
	}
	g.W.Herd = nil
	x, y := sim.FieldX+14, sim.FieldY+3
	for j := -2; j <= 2; j++ {
		for i := -2; i <= 2; i++ {
			*s.At(x+i, y+j) = sim.Tile{K: sim.Tilled, Crop: "cu_cai", Dead: true}
		}
	}
	b.Map, b.X, b.Y, b.Dir, p.at = "nong_trai", float64(x*16+8), float64(y*16+12), 0, "nong_trai"
	_, _, tx, ty := g.front()
	if s.At(tx, ty) == nil || !s.At(tx, ty).Dead {
		t.Fatal("he does not face the bed")
	}
	for range 200 {
		if !s.At(tx, ty).Dead {
			break
		}
		g.Update(Input{})
		if p.act == 0 {
			h := p.look(g, m)
			if h.do == nil {
				t.Fatalf("holding %s: no prompt", p.hand(g).ID)
			}
			h.do()
		}
	}
	if s.At(tx, ty).Dead || p.hand(g).ID != "liem" {
		t.Error("the prompt did not lead to the sickle")
	}
	p.slot = 6
	if h := p.look(g, m); h.text != "Gieo" {
		t.Errorf("seed: %q", h.text)
	}
}

// The news of the night can be read: it stays for eight seconds, and waits while something else is on the screen.
func TestMorningNews(t *testing.T) {
	g := load(t)
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Min, s.Count["mo_dau"] = 32, 360, 1
	s.News = []sim.News{{Text: "Đêm qua chuột ăn mất 3 suất cám, cỏ trong kho. Nuôi mèo là hết."}}
	g.Farm(s)
	g.Peek("play")
	g.wake()
	there := func() bool {
		for _, m := range g.msg {
			if m.text == s.News[0].Text {
				return true
			}
		}
		return false
	}
	g.Push(newBag(g, bagOnly))
	for range 1000 {
		g.Update(Input{})
	}
	if !there() {
		t.Fatal("gone while he looked into his bag")
	}
	for len(g.stack) > 1 {
		g.Pop()
	}
	for range 400 {
		g.Update(Input{})
	}
	if g.Draw(); !there() {
		t.Error("gone within seven seconds")
	}
	for range 200 {
		g.Update(Input{})
	}
	if there() {
		t.Error("it never leaves")
	}
}

// Three answers to a present that can be told apart, and the book keeps what was liked and what was not. Every page has room for all of it.
func TestPresentsAreTold(t *testing.T) {
	g := load(t)
	for _, p := range g.DB.Folk {
		for _, c := range []struct{ id, net, key string }{{p.Likes[0], "vui", "thich:"}, {p.Hates[0], "gian", "ghet:"}, {"com_nam", "", ""}} {
			if c.key == "" && (slices.Contains(p.Likes, c.id) || slices.Contains(p.Hates, c.id)) {
				continue
			}
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Min, s.Count["mo_dau"] = 12, 600, 1
			s.Rel(p.ID).Met = true
			s.Bag[0] = sim.Stack{ID: c.id, N: 1}
			g.Farm(s)
			g.Peek("play")
			a := g.W.ByID[p.ID]
			if a == nil || s.Birthday(p) {
				continue
			}
			g.gift(a, 0)
			if a.Net != c.net || c.key != "" && s.Count[c.key+p.ID+":"+c.id] != 1 {
				t.Errorf("%s gets %s: face %q, noted %d", p.ID, c.id, a.Net, s.Count[c.key+p.ID+":"+c.id])
			}
		}
	}
}
