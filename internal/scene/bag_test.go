package scene

import (
	"heomay/internal/sim"
	"testing"
)

// Whatever is lifted off its place in the bag and then eaten leaves an empty hand behind it, not a crash.
func TestEatWhatIsLifted(t *testing.T) {
	g := load(t)
	g.Begin("Vũ", "Heo May", 1, 1)
	for _, i := range g.DB.Items {
		if i == nil || !i.Eat() {
			continue
		}
		for n := 1; n <= 2; n++ {
			for _, mouse := range []bool{false, true} {
				g.S.Bag[9], g.S.Bag[10] = sim.Stack{ID: i.ID, N: n}, sim.Stack{}
				b := newBag(g, bagOnly)
				b.cur = 9
				b.press(g, mouse)
				b.one(g)
				b.Draw(g)
				b.cur = 10
				b.Draw(g)
				b.press(g, mouse)
				b.Draw(g)
				if got := g.S.Bag[9].N + g.S.Bag[10].N; got != n-1 {
					t.Fatalf("%s: %d left of %d after one was eaten", i.ID, got, n)
				}
			}
		}
	}
}

// Every size of pack leaves the strip at the bottom of the screen free, with its button and every slot in sight.
func TestPackFits(t *testing.T) {
	g := load(t)
	g.Begin("Vũ", "Heo May", 1, 1)
	for _, n := range []int{24, 32, 40} {
		g.S.Bag = make([]sim.Stack, n)
		for m := bagOnly; m <= bagFridge; m++ {
			b := newBag(g, m)
			b.Draw(g)
			slots := 0
			for _, h := range b.hits {
				if h.y < 14 || h.y+h.h > 295 {
					t.Errorf("%d places, page %d: thing %d reaches from %d to %d", n, m, h.id, h.y, h.y+h.h)
				}
				if h.id < 100 {
					slots++
				}
			}
			if slots != n {
				t.Errorf("%d places, page %d: %d drawn", n, m, slots)
			}
		}
	}
}

// Nine kinds of goods lie in the shipping bin in full view with every size of the pack; what is beyond that is reached with the keys and with the wheel.
func TestLongBin(t *testing.T) {
	g := load(t)
	for _, slots := range []int{24, 32, 40} {
		for _, n := range []int{0, 3, 5, 9, 14} {
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Bag = append(s.Bag, make([]sim.Stack, slots-len(s.Bag))...)
			for _, c := range g.DB.CropL[:n] {
				s.Bin = append(s.Bin, sim.Stack{ID: c.ID, N: 3})
			}
			g.Farm(s)
			g.Peek("ship")
			b := g.Top().(*bag)
			seen := func() (l []int) {
				for _, h := range b.hits {
					if h.id >= 100 && h.id < 900 {
						l = append(l, h.id-100)
						if h.y < 14 || h.y+h.h > 295-26+1 {
							t.Errorf("%d slots, %d goods: line %d at %d", slots, n, h.id-100, h.y)
						}
					}
				}
				return l
			}
			if g.Draw(); len(seen()) != min(n, binRows) {
				t.Errorf("%d slots, %d goods: %v shown", slots, n, seen())
			}
			if n <= binRows {
				continue
			}
			for range n {
				g.Update(Input{Wheel: -1})
			}
			if g.Draw(); seen()[binRows-1] != n-1 {
				t.Errorf("the wheel ends at %v", seen())
			}
			b.cur = 100
			for i := range n {
				if b.move(g); i > 0 {
					g.Update(Input{Held: BDown})
					g.Update(Input{})
				}
			}
			if g.Draw(); b.cur != 100+n-1 || seen()[binRows-1] != n-1 {
				t.Errorf("the keys end at %d, showing %v", b.cur-100, seen())
			}
		}
	}
}
