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
