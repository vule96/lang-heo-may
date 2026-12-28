package bot

import (
	"fmt"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
)

// A farmer who breeds: eggs under a hen, the potion for the cattle, the oldest sold to make room, walks with a dog or a cat to
// its friend, and one of the young ones brought home.

// hatch lays an egg into every empty basket, under another hen each time.
func (f *Farmer) hatch(barn string) {
	g := f.G
	s := g.S
	for i := range sim.Brood {
		if s.Nests[i].Days > 0 || s.Stalls("chuong_ga") <= 0 || s.Has("trung")+s.Has("trung_vit") == 0 || !f.Travel(barn, fmt.Sprint("o", i+1)) {
			continue
		}
		f.Press(scene.BOk)
		if q := g.Look(); q.Screen == "choose" {
			f.point((s.Day+i)%len(q.Picks), 9)
			f.Press(scene.BOk)
		}
		f.Hush(nil)
		if s.Nests[i].Days == 0 {
			f.fail("no egg can be laid into basket %d", i+1)
		}
	}
}

// Free takes the potion out of the hand: as long as it is there, everybody is offered it.
func (b *Bot) Free() {
	for i := 0; i < 8 && b.G.S.Bag[b.G.Look().Cur].ID == "thuoc_giong"; i++ {
		b.do(scene.Input{Slot: i + 1})
		b.do(scene.Input{})
	}
}

// shut closes whatever board has opened instead of what he was after.
func (b *Bot) shut() {
	for i := 0; i < 6 && b.G.Look().Screen != "play"; i++ {
		b.Press(scene.BBack)
		b.Hush(nil)
	}
}

// ripe is an animal of the cattle barn that could have a calf now.
func (f *Farmer) ripe(b *sim.Beast) bool {
	s := f.G.S
	return s.Of(b).Carry > 0 && s.Grown(b) && b.Due == 0 && b.Sick == 0
}

// mate gives the potion to one after the other as long as there is some.
func (f *Farmer) mate() {
	g := f.G
	s := g.S
	if s.Has("thuoc_giong") == 0 || s.Stalls("chuong_bo") <= 0 {
		return
	}
	defer f.Free()
	if !f.Hold("thuoc_giong") {
		f.bring(slices.IndexFunc(s.Bag, func(b sim.Stack) bool { return b.ID == "thuoc_giong" && b.N > 0 }), 7)
		f.Hold("thuoc_giong")
	}
	for _, a := range slices.Clone(g.W.Herd) {
		if a.B == nil || a.Map != g.W.Me.Map || !f.ripe(a.B) || s.Has("thuoc_giong") == 0 || !f.Near(a) {
			continue
		}
		f.Press(scene.BOk)
		if q := g.Look(); q.Screen == "choose" {
			f.point(s.Day%len(q.Picks), 9)
			f.Press(scene.BOk)
		}
		f.Hush(nil)
		if a.B.Due == 0 {
			f.fail("the potion does not work on %s", a.K.ID)
		}
		return
	}
}

// cull sells the oldest of a barn that is full.
func (f *Farmer) cull(house, shop string) {
	g := f.G
	l := g.S.Herd(house)
	if g.S.Stalls(house) > 0 || len(l) < 6 {
		return
	}
	old := slices.MaxFunc(l, func(a, b *sim.Beast) int { return a.Age - b.Age })
	if !f.Travel(shop, "khach") {
		return
	}
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Press(scene.BNext)
	f.Press(scene.BNext)
	if q := g.Look(); q.Screen == "bench" && slices.Contains(q.Picks, old.Name) {
		f.point(slices.Index(q.Picks, old.Name), 2)
		f.Press(scene.BOk)
		f.Hush(func([]string) int { return 0 })
	}
	for i := 0; i < 5 && g.Look().Screen == "bench"; i++ {
		f.Press(scene.BBack)
	}
	f.Hush(nil)
	if g.S.Beast(old.ID) != nil && len(g.S.Herd(house)) >= len(l) {
		f.fail("nobody buys an animal of %s", house)
	}
}

// stroll takes his only dog or cat to a friend of its kind, and fetches one of their young when they are there.
func (f *Farmer) stroll() {
	g := f.G
	s := g.S
	for _, a := range slices.Clone(g.W.Herd) { // whoever has the run of the yard is stroked first
		if a.B != nil && a.K.House == "" && !a.B.Petted && a.Map == g.W.Me.Map && f.Near(a) {
			f.Press(scene.BOk)
			f.Hush(nil)
			f.shut()
		}
	}
	for _, l := range s.Litters {
		if l.Here(s) && s.Own(l.Kind) < 2 && s.Count["lua_hoi:"+l.Kind] != s.Day+1 {
			if a := g.W.ByID[l.Host]; a != nil && !a.Away && f.Travel(a.Map, "") && f.Approach(l.Host) {
				f.Press(scene.BOk)
				f.pick(1)
				return
			}
		}
	}
	if s.Wet() || s.Snow() || s.Clock() > 15*60 {
		return
	}
	for _, kind := range [2]string{"cho", "meo"} {
		b := s.Pet(kind)
		if b == nil || !s.Pairs(b) {
			continue
		}
		var at []*world.Animal
		for _, a := range g.W.Herd {
			if a.Of != nil && a.K.ID == kind {
				at = append(at, a)
			}
		}
		if len(at) == 0 || !f.Travel("nong_trai", "") {
			return
		}
		a := at[(s.Day/30)%len(at)]
		if !f.along(b, true) {
			continue
		}
		had := s.Count["choi:"+a.Of.Name]
		if f.Travel(a.Map, a.Of.Spot) && f.Near(a) {
			f.Press(scene.BOk)
			f.Hush(nil)
			f.shut()
			if s.Count["choi:"+a.Of.Name] == had {
				f.fail("%s and %s take no notice of each other", b.Name, a.Of.Name)
			}
		}
		f.along(b, false) // or it would stand in the way of everything else today
		return
	}
}

// along asks a pet to come with him, or to stay at home, on its card.
func (f *Farmer) along(b *sim.Beast, come bool) bool {
	g := f.G
	if a := g.W.Of(b); b.Out != come && a.Map == g.W.Me.Map && f.Near(a) {
		for i := 0; i < 4 && g.Look().Screen == "play"; i++ {
			f.Press(scene.BOk)
			f.Quiet()
		}
		if g.Look().Screen == "menu" {
			f.Press(scene.BOk)
		}
		f.Hush(nil)
		f.shut()
	}
	return b.Out == come
}

// pick goes through with an offer of young ones: the one after so many steps, with the first name that comes.
func (f *Farmer) pick(steps int) {
	g := f.G
	for i := 0; i < 60 && g.Look().Screen != "play"; i++ {
		switch g.Look().Screen {
		case "litter":
			for range steps {
				f.Press(scene.BRight)
			}
			f.Press(scene.BOk)
		case "naming":
			f.name()
		default:
			f.Hush(func(p []string) int { return g.S.Day % max(1, len(p)-1) })
		}
	}
}
