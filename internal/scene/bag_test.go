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
