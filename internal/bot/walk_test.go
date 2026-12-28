package bot

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"testing"
)

// The road through everything one does with a horse, a buffalo and a dog, with nothing but the buttons.
func TestCompanions(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 4)
	s := g.S
	b := New(g)
	b.Hush(nil)
	for _, p := range g.DB.Projects {
		if p.ID == "chuong_ngua" {
			s.Raise(p)
		}
	}
	join := func(kind, coat, name string) *sim.Beast {
		q := s.Join(kind, coat, name, 200)
		q.Pts, q.Petted, q.Brushed = 600, true, true
		return q
	}
	dog, horse, buffalo := join("cho", "vang", "Vàng"), join("ngua", "nau", "Gió"), join("trau", "xam", "Mực")
	s.Bag[6], s.Bag[7] = sim.Stack{ID: "coi", N: 1}, sim.Stack{ID: "dia", N: 1}
	s.Day, s.Min = 3, 10*60 // not on New Year, when every shop is shut
	g.W.Morning()
	ok := func(good bool, what string) {
		t.Helper()
		if !good {
			q := g.Look()
			t.Fatalf("%s (at %s %.0f,%.0f, screen %s, hint %q) %v", what, g.W.Me.Map, g.W.Me.X, g.W.Me.Y, q.Screen, q.Hint, b.Bad)
		}
	}

	// the horse: out of the stable, over the border, through a door on foot, and back by the whistle
	ok(b.Travel("chuong_ngua", ""), "to the stable")
	ok(b.Near(g.W.Of(horse)), "to the horse")
	ok(g.Look().Hint == "Cưỡi", "it can be ridden")
	b.Press(scene.BOk)
	b.Quiet()
	ok(g.W.Ride != nil && g.W.Me.Map == "nong_trai", "in the saddle")
	ok(b.Travel("xom_tren", "xuong_moc") && g.W.Ride != nil, "riding to the next map")
	ok(b.Travel("xuong_moc", "") && g.W.Ride == nil, "nobody rides into a workshop")
	ok(b.Travel("xom_tren", "nga_ba"), "out again")
	ok(b.Travel("rung", ""), "on foot into the woods")
	b.Hold("coi")
	b.Press(scene.BOk)
	b.Wait(400)
	ok(g.W.Of(horse).Map == "rung", "the whistle is heard")
	ok(b.Near(g.W.Of(horse)), "up to the horse again")
	b.Press(scene.BOk)
	b.Quiet()
	ok(g.W.Ride != nil, "mounted in the woods")
	b.Press(scene.BAlt)
	ok(g.Look().Screen == "bag", "the panniers")
	b.Press(scene.BBack)
	ok(b.Travel("nong_trai", "gieng"), "home")
	b.Press(scene.BOk)
	ok(g.W.Ride == nil, "dismounted")

	// the buffalo: three rows at once
	for i := range s.Tiles {
		s.Tiles[i] = sim.Tile{}
	}
	ok(b.Travel("chuong_bo", "") && b.Near(g.W.Of(buffalo)), "to the buffalo")
	ok(g.Look().Hint == "Thắng trâu", "it can be harnessed")
	b.Press(scene.BOk)
	b.Hush(func([]string) int { return 0 })
	ok(g.W.Team != nil && g.W.Plough && g.W.Me.Map == "nong_trai", "before the plough")
	x, y := float64((sim.FieldX+3)*16+8), float64((sim.FieldY+4)*16+10)
	ok(b.Go(x, y), "to the field")
	before := s.Count["till"]
	for range 160 {
		b.do(scene.Input{Held: scene.BRight})
	}
	ok(s.Count["till"]-before > 24, "a furrow three wide")
	b.Press(scene.BOk)
	ok(g.W.Team == nil, "unharnessed")

	// the cart follows and takes the wood
	ok(b.Near(g.W.Of(buffalo)), "to the buffalo again")
	b.Press(scene.BOk)
	b.Hush(func([]string) int { return 1 })
	ok(g.W.Team != nil && !g.W.Plough, "before the cart")
	s.At(sim.FieldX+20, sim.FieldY).K = sim.Branch
	had := s.Has("go")
	ok(b.Work(sim.FieldX+20, sim.FieldY, "riu"), "a branch to cut")
	stored := false
	for _, q := range s.Chest {
		stored = stored || q.ID == "go"
	}
	ok(stored && s.Has("go") == had, "wood goes on the cart")
	g.W.Release()

	// the dog: along with its master, and after the disc
	b.G.W.Place("nong_trai", "nha_minh")
	dog.Out = true
	g.W.Follow(g.W.Of(dog))
	b.Wait(60)
	b.Go(g.W.Me.X+90, g.W.Me.Y+44)
	b.Wait(60)
	ok(near(g.W.Of(dog), g.W, 60), "the dog follows")
	caught := 0
	for range 8 {
		b.Hold("dia")
		b.Face(world.Right)
		b.Press(scene.BOk)
		for i := 0; i < 900 && !g.Look().Ready; i++ {
			if d := g.Disc(); d > 10 && d < 17 {
				b.Press(scene.BOk)
			}
			b.do(scene.Input{})
		}
	}
	if caught = s.Count["dia"]; caught < 8 {
		t.Errorf("the longest catch is %d steps", caught)
	}
	for _, q := range b.Bad {
		t.Error(q)
	}
}

func near(a *world.Animal, w *world.World, d float64) bool {
	return a.Map == w.Me.Map && (a.X-w.Me.X)*(a.X-w.Me.X)+(a.Y-w.Me.Y)*(a.Y-w.Me.Y) < d*d
}
