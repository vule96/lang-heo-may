package bot

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
)

// feast spends a great day with the village: he joins in whatever there is, meets the girl he has asked, talks to a few.
func (f *Farmer) feast() {
	g := f.G
	s := g.S
	q := s.Feast()
	if q == nil || s.Count["hoi:"+q.ID] == s.Day+1 && (s.Played(q) || q.Game == "") || s.Clock() > q.To-70 || s.Clock() < q.From-100 || s.Tired > 60 && !s.Meets() {
		return
	}
	f.pack(q)
	if !f.Travel(q.Map, "") {
		return
	}
	if m := g.W.Maps[q.Map]; m.Free(q.X, q.Y+30) && !f.Go(q.X, q.Y+30) { // in the middle of the pond there is nothing to do
		f.Go(q.X, q.Y+70)
	}
	for i := 0; i < 600 && s.Clock() < q.From+2; i++ {
		f.Wait(20)
	}
	f.Hush(nil)
	if s.Count["hoi:"+q.ID] != s.Day+1 {
		f.fail("the feast %s does not open", q.ID)
		return
	}
	if q.Game != "" {
		f.join(q)
	}
	if id := s.Company(s.Day); q.Pair && id != "" && f.Approach(id) {
		f.Press(scene.BOk)
		f.Hush(func(p []string) int { return s.Day % len(p) })
		if s.Count["cap:"+q.ID] != s.Day+1 {
			f.fail("no evening for two at %s with %s", q.ID, id)
		}
	}
	met := 0
	for _, a := range g.W.Here(q.Map) {
		if met < 5 && !a.Go && a.P.ID != q.Host && a.P.ID != "co_vung" && f.Greet(a.P.ID) {
			met++
		}
	}
	if met == 0 {
		f.fail("nobody to talk to at %s", q.ID)
	}
	if q.ID == "giao_thua" && s.Year() == 1 { // once he stays up until the bell
		for i := 0; i < 3000 && s.Clock() < 24*60+2 && g.Look().Screen == "play"; i++ {
			f.Wait(20)
		}
		f.Hush(nil)
		if s.Count["nua_dem"] != s.Day+1 {
			f.fail("no bell at midnight")
		}
	}
}

// claim opens the book of finds whenever one of its pages has a present to give.
func (f *Farmer) claim() {
	g := f.G
	due := func(l *data.Leaf) bool { return g.S.Due(l) > 0 }
	if !slices.ContainsFunc(g.DB.Leaves, due) {
		return
	}
	f.Press(scene.BFolk)
	f.Press(scene.BPrev)
	f.Press(scene.BPrev)
	for i := 0; i < 30 && slices.ContainsFunc(g.DB.Leaves, due); i++ {
		q := g.Look()
		if q.Screen != "album" {
			f.fail("the book of finds does not open")
			return
		}
		f.Press(map[bool]scene.Btn{true: scene.BOk, false: scene.BRight}[q.Picks[q.Cur] != ""])
	}
	if slices.ContainsFunc(g.DB.Leaves, due) {
		f.fail("a page of the book keeps its present")
	}
	f.Press(scene.BBack)
}

// pack puts into the bag what the contest of the day asks for.
func (f *Farmer) pack(q *data.Feast) {
	s := f.G.S
	want := map[string]func(sim.Stack) bool{
		"nau":  func(b sim.Stack) bool { return s.DB().Dish[b.ID] != nil },
		"canh": func(b sim.Stack) bool { return s.DB().Crops[b.ID] != nil },
		"qua":  func(b sim.Stack) bool { return s.Price(b.ID, b.Q) > 60 && !s.DB().Items[b.ID].Gear() },
	}[q.Game]
	if want == nil {
		return
	}
	for _, b := range s.Bag {
		if b.N > 0 && want(b) {
			return
		}
	}
	for _, l := range [2][]sim.Stack{s.Fridge, s.Chest} { // his hands are quicker than the game's boards here
		for i := range l {
			if l[i].N > 0 && want(l[i]) && s.Add(l[i].ID, 1, l[i].Q) == 0 {
				if l[i].N--; l[i].N == 0 {
					l[i] = sim.Stack{}
				}
				return
			}
		}
	}
}

// join asks the host for the game and plays it.
func (f *Farmer) join(q *data.Feast) {
	g := f.G
	s := g.S
	if q.Game == "cau" { // a fish first
		if s.Tools["can_cau"] == 0 && s.Has("can_cau") == 0 {
			return
		}
		for i := 0; i < 8 && s.Count["thi_cau_ngay"] != s.Day+1 && f.Hold("can_cau"); i++ {
			if !f.Go(610, 560) { // at the edge of the pier
				return
			}
			f.Face(world.Right)
			f.Cast(40)
			f.Hush(nil)
		}
	}
	tries := map[string]int{"dua": 3, "canh": 1, "qua": 1}[q.Game] + 1
	for i := 0; i < tries && !s.Played(q); i++ {
		if !f.Approach(q.Host) {
			f.fail("the host of %s cannot be reached", q.ID)
			return
		}
		f.Press(scene.BOk)
		f.Hush(func(p []string) int { return 0 })
	}
}
