package bot

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
)

// Cast throws the rod once and fights whatever bites; hold = how long the button is kept down. True = something was landed.
func (b *Bot) Cast(hold int) bool {
	if !b.Hold("can_cau") {
		return false
	}
	before := b.G.S.Count["cau"]
	for i := 0; i < max(2, hold); i++ {
		b.do(scene.Input{Held: scene.BOk})
	}
	if b.G.Look().Screen != "play" { // somebody has spoken to him just now: he throws when that is over
		b.Hush(nil)
	}
	for i := 0; i < 40 && b.G.Look().Rod == ""; i++ { // the arm may still be busy with what he has done before
		b.do(scene.Input{})
	}
	if b.G.Look().Rod == "" {
		b.Quiet()
		return false
	}
	for i := 0; i < 6000; i++ {
		switch q := b.G.Look(); q.Rod {
		case "":
			if b.Hush(nil); b.G.Look().Rod == "" { // it may only have been a word from somebody
				return b.G.S.Count["cau"] > before
			}
		case "can":
			b.Press(scene.BOk)
		case "keo":
			in := scene.Input{}
			if q.Line < q.Safe {
				in.Held = scene.BOk
			}
			b.do(in)
		default:
			b.do(scene.Input{})
		}
	}
	b.fail("a fish that never tires")
	return false
}

// Swing uses a tool of the hand on whatever is ahead, charged so many levels.
func (b *Bot) Swing(level int) {
	for i := 0; i < 2+level*25; i++ {
		b.do(scene.Input{Held: scene.BOk})
	}
	b.do(scene.Input{})
	b.Quiet()
}

// cell stands beside a cell of the mine and looks at it.
func (b *Bot) cell(x, y int) bool {
	w := b.G.W
	m := w.Maps[world.Cave]
	cx, cy := float64(x*16+8), float64(y*16+10)
	for i, o := range [4][2]float64{{0, -13}, {0, 14}, {14, 0}, {-14, 0}} {
		q := world.Pt{X: cx + o[0], Y: cy + o[1]}
		if c := w.Floor.At(int(q.X)>>4, int(q.Y-3)>>4); c == nil || c.K == sim.Crack || !m.Free(q.X, q.Y) || w.Way(q.X, q.Y) == nil {
			continue
		}
		if !b.safe(q) || !b.Go(q.X, q.Y) || w.Me.Map != world.Cave {
			return false
		}
		b.Face(world.Dir(i))
		fx, fy := int(w.Me.X+world.DX[w.Me.Dir]*13)>>4, int(w.Me.Y-4+world.DY[w.Me.Dir]*13)>>4
		return fx == x && fy == y
	}
	return false
}

// safe tells whether the way there keeps clear of the cracks in the floor.
func (b *Bot) safe(p world.Pt) bool {
	w := b.G.W
	at := world.Pt{X: w.Me.X, Y: w.Me.Y}
	for _, q := range w.Way(p.X, p.Y) {
		for at != q {
			at.X += min(4, max(-4, q.X-at.X))
			if at.X == q.X {
				at.Y += min(4, max(-4, q.Y-at.Y))
			}
			if c := w.Floor.At(int(at.X)>>4, int(at.Y-3)>>4); c != nil && c.K == sim.Crack {
				return false
			}
		}
	}
	return true
}

// Mine goes down floor by floor until strength runs low, breaking the rocks that hold what is wanted; every floor costs a few
// idle strokes of the hoe as well, since a person does not find the way at once. It returns the depth reached.
func (b *Bot) Mine(mine string, least int, want func(item string) bool) int {
	g := b.G
	if !b.Travel(mine, "xuong") {
		return 0
	}
	b.Press(scene.BOk)
	b.Quiet()
	if g.Look().Screen == "talk" {
		b.Hush(func([]string) int { return 0 })
	} else if g.Look().Screen == "menu" { // the lift: the deepest stop is chosen already
		b.Press(scene.BOk)
		b.Quiet()
	}
	deep := 0
	for floor := 0; floor < 60 && g.W.Me.Map == world.Cave; floor++ {
		f := g.W.Floor
		deep = f.N
		if f.Bottom {
			break
		}
		b.Break(want, least)
		if g.S.Stam < least || g.W.Me.Map != world.Cave || !b.Down() {
			break
		}
	}
	for i := 0; i < 6 && g.W.Me.Map == world.Cave; i++ { // the floor may give way on the way back
		f := g.W.Floor
		b.Go(float64(f.X*16+8), float64(f.Y*16+12))
		b.Hush(nil)
		b.Face(world.Up)
		b.Press(scene.BOk)
		b.Hush(func([]string) int { return 0 })
		b.Quiet()
	}
	if g.W.Me.Map == world.Cave { // no way to the rope: the farmer would call for help, the bot starts anew
		b.fail("shut in on floor %d of %s", g.W.Floor.N, mine)
		g.W.Place(mine, "xuong")
	}
	return deep
}

// Break works the rocks that hold what is wanted.
func (b *Bot) Break(want func(string) bool, least int) {
	g := b.G
	f := g.W.Floor
	for y := range f.H {
		for x := range f.W {
			c := f.At(x, y)
			hard := map[uint8]int{sim.Pebble: 0, sim.HardRock: 2, sim.GreatRock: 3}
			t, rock := hard[c.K]
			chest := c.K == sim.ShutChest
			if !(rock && want(c.Item) && g.S.Tools["bua"] >= t || chest) || g.S.Stam < least || !b.cell(x, y) {
				continue
			}
			if chest {
				b.Press(scene.BOk)
				b.Hush(nil)
				continue
			}
			for i := 0; i < 12 && b.Hold("bua") && g.W.Me.Map == world.Cave && f.At(x, y).Solid(); i++ {
				b.Press(scene.BOk)
				b.Quiet()
			}
			if g.W.Me.Map != world.Cave || g.W.Floor != f {
				return
			}
		}
	}
}

// Down finds the hidden ladder: the bot digs where the breath of air rises, as a careful player would.
func (b *Bot) Down() bool {
	g := b.G
	f := g.W.Floor
	for i := range f.Cells {
		c := &f.Cells[i]
		if c.Item != "@thang" && c.K != sim.Ladder {
			continue
		}
		x, y := i%f.W, i/f.W
		if !b.cell(x, y) {
			return false
		}
		if c.K != sim.Ladder && b.Hold("cuoc") {
			b.Press(scene.BOk)
			b.Quiet()
			g.S.Spend(8)
		}
		if c.K != sim.Ladder {
			return false
		}
		b.Press(scene.BOk)
		b.Quiet()
		return g.W.Floor != f
	}
	return false
}

// Forage picks up everything that lies about on this map.
func (b *Bot) Forage() (n int) {
	g := b.G
	at := g.W.Me.Map
	for try := 0; try < 20 && g.W.Me.Map == at; try++ {
		i := slices.IndexFunc(g.S.Finds, func(f sim.Find) bool {
			return f.Map == at && g.W.Way(float64(f.X), float64(f.Y+10)) != nil
		})
		if i < 0 {
			break
		}
		f := g.S.Finds[i]
		if !b.Go(float64(f.X), float64(f.Y+10)) {
			break
		}
		b.Face(world.Up)
		b.Press(scene.BOk)
		b.Hush(nil)
		if g.S.FindAt(at, f.X, f.Y) != nil {
			break // the bag is full, or somebody stands on it
		}
		n++
	}
	return n
}

// Net sneaks up on the nearest insect and closes the net over it. True = caught.
func (b *Bot) Net() bool {
	g := b.G
	had, at, still := g.S.Count["con_trung"], g.W.Me.Map, 0
	var path []world.Pt
	for i := 0; i < 900 && still < 30 && g.W.Me.Map == at && b.Hold("vot"); i++ {
		x, y, ok := g.Prey()
		if !ok {
			break
		}
		me := &g.W.Me
		dx, dy := x-me.X, y-me.Y+4
		if math.Hypot(dx, dy) < 27 {
			for j := 0; j < 5 && me.Dir != aim(dx, dy); j++ {
				b.do(scene.Input{Held: scene.BRun | step[aim(dx, dy)]})
			}
			b.Press(scene.BOk)
			b.Quiet()
			break
		}
		ox, oy := me.X, me.Y
		if i%20 == 0 {
			path = g.W.Way(x, y)
		}
		for len(path) > 1 && math.Hypot(path[0].X-ox, path[0].Y-oy) < 5 {
			path = path[1:]
		}
		if len(path) > 1 {
			dx, dy = path[0].X-ox, path[0].Y-oy
		}
		b.do(scene.Input{Held: scene.BRun | toward(dx, dy, 3)}) // on tiptoe
		if g.W.Me.X == ox && g.W.Me.Y == oy {
			still++
		}
	}
	b.Hush(nil) // the net may have come down before somebody who took it for a greeting
	return g.S.Count["con_trung"] > had
}

// Order goes through a craftsman's list until want says yes, and agrees. False = nothing suited.
func (b *Bot) Order(shop, spot string, answer int, want func(name string) bool) bool {
	g := b.G
	if !b.Travel(shop, spot) {
		return false
	}
	for i := 0; i < 2 && g.Look().Screen != "bench"; i++ { // the first time they may ask for a favour instead
		b.Press(scene.BOk)
		b.Hush(func([]string) int { return answer })
	}
	if g.Look().Screen != "bench" {
		b.Hush(nil)
		return false
	}
	q := g.Look()
	k := slices.IndexFunc(q.Picks, want)
	for i := 0; i < 60 && k >= 0 && g.Look().Cur != k; i++ {
		switch c := g.Look().Cur; {
		case c/2 < k/2:
			b.Press(scene.BDown)
		case c/2 > k/2:
			b.Press(scene.BUp)
		case c < k:
			b.Press(scene.BRight)
		default:
			b.Press(scene.BLeft)
		}
	}
	if k >= 0 {
		b.Press(scene.BOk)
	}
	b.Press(scene.BBack)
	b.Hush(nil)
	return k >= 0
}

// useUp opens caskets and bottles and eats the fruits that make one stronger.
func (f *Farmer) useUp() {
	g := f.G
	for i := range g.S.Bag {
		id := g.S.Bag[i].ID
		if g.S.Bag[i].N == 0 || !slices.Contains([]string{"ruong_nho", "chai_thu", "sao_mai"}, id) {
			continue
		}
		if i >= 8 {
			f.bring(i, 7)
		}
		slot := min(i, 7)
		for g.S.Bag[slot].ID == id && g.S.Bag[slot].N > 0 {
			n := g.S.Bag[slot].N
			f.do(scene.Input{Slot: slot + 1})
			f.do(scene.Input{})
			for i := 0; i < 200 && g.W.Someone(17) != nil; i++ { // not as a present for whoever stands there
				f.Wait(5)
			}
			if g.W.Someone(17) != nil { // he is at home here: another time
				return
			}
			f.Press(scene.BAlt)
			f.Wait(3)
			if g.Look().Screen == "menu" { // an animal at his feet shows its card instead: another time
				f.Press(scene.BBack)
				return
			}
			f.Hush(nil)
			f.Quiet()
			if g.S.Bag[slot].N == n && g.S.Bag[slot].ID == id {
				f.fail("the %s does not open", id)
				break
			}
		}
		if i >= 8 {
			f.bring(i, 7)
		}
	}
}

// labour is the middle of a worker's day: errands with the craftsmen first, then the mine, the rod or the woods.
func (f *Farmer) labour() {
	g := f.G
	s := g.S
	f.useUp()
	switch {
	case s.Clock() > 14*60 || s.Stam < 40:
	case s.Day%3 == 0 && s.Has("bua") > 0 && s.Has("cuoc") > 0:
		mine := "mo_thac"
		if s.Season() == 3 {
			mine = "mo_ho"
		}
		f.lunch()
		deep := s.Count["sau:"+mine]/sim.Stop*sim.Stop + sim.Stop // down to the next stop of the lift first, then for ore
		stone := s.Stock("da") < 320
		f.Mine(mine, 22, func(id string) bool {
			if id == "da" {
				return stone && g.W.Floor.N >= deep
			}
			return g.W.Floor.N >= deep || g.DB.Items[id].Price > 60 || f.short(id)
		})
	case s.Day%3 == 1:
		m, spot := [4]string{"ben_thuyen", "nui", "xom_nghe", "lang_giua"}[s.Day/3%4], [4]string{"mui_cau2", "ho2", "ben_song", "ho_sen2"}[s.Day/3%4]
		if !f.Travel(m, spot) {
			return
		}
		for range 14 {
			if s.Stam < 26 || s.Clock() > 16*60 || !f.fish() {
				break
			}
		}
	default:
		if f.Travel([3]string{"rung", "nui", "doi_che"}[s.Day/3%3], "") {
			f.lunch()
			f.Forage()
			f.fell()
			f.chase()
		}
	}
	f.cook()
}

// lunch is rice from the inn, paid for and eaten on the way: a person would walk there, the bot saves the steps.
func (f *Farmer) lunch() {
	const price, gain = 80, 18
	s := f.G.S
	for s.Stam+gain <= s.StamMax && s.Eaten < 130 && s.Money > 1500 {
		s.Money -= price
		s.Eaten += gain
		s.Heal(gain, 0)
	}
}

// chase goes after a few insects with the net.
func (f *Farmer) chase() {
	i := slices.IndexFunc(f.G.S.Bag, func(b sim.Stack) bool { return b.ID == "vot" })
	if i < 0 {
		return
	}
	if i > 7 {
		f.bring(i, 7)
	}
	for range 6 {
		f.Net()
	}
	if i > 7 {
		f.bring(i, 7)
	}
}

// fell breaks the stumps and rocks of this map while strength lasts.
func (f *Farmer) fell() {
	g := f.G
	at := g.W.Me.Map
	for _, l := range slices.Clone(g.S.Logs) {
		if l.Map != at || g.S.Stam < 30 || g.S.Has(l.Tool()) == 0 || l.K == sim.BigStump && g.S.Tools["riu"] < data.Silver || l.K == sim.Rock && g.S.Tools["bua"] < data.Silver || l.K == sim.Boulder && g.S.Tools["bua"] < data.Gold {
			continue
		}
		for i := 0; i < 12 && g.S.LogAt(at, l.X, l.Y) != nil && f.Work(l.X, l.Y, l.Tool()); i++ {
		}
	}
}

// fish casts from where the farmer stands, turning to the water first. False = there is none.
func (f *Farmer) fish() bool {
	g := f.G
	before := g.S.Stam
	for d := range 4 {
		f.Face(world.Dir(d))
		if f.Cast(60); g.S.Stam < before {
			return true
		}
		f.Hush(nil)
	}
	return false
}

// rod fetches the one grandfather left with the old fisherman.
func (f *Farmer) rod() {
	g := f.G
	a := g.W.ByID["ong_chai"]
	if a.Away || !f.Travel(a.Map, "") {
		return
	}
	f.Greet("ong_chai")
	f.Hush(nil)
	for i := 8; i < len(g.S.Bag); i++ { // into the hand's reach, in place of the sickle
		if g.S.Bag[i].ID == "can_cau" {
			f.bring(i, 1)
		}
	}
}

// short tells whether the smith wants more of an ore for one of the tools.
func (f *Farmer) short(id string) bool {
	s, db := f.G.S, f.G.DB
	for _, t := range s.Tools {
		if t < data.Best && db.Tiers[t+1].Ore == id && s.Stock(id) < 2*db.Tiers[t+1].N {
			return true
		}
	}
	return false
}

// keeps holds back a few of everything the known dishes need, while there is room and a kitchen.
func (f *Farmer) keeps(b sim.Stack) bool {
	s, db := f.G.S, f.G.DB
	free := 0
	for _, q := range s.Bag {
		if q.N == 0 {
			free++
		}
	}
	if !f.Worker || s.Count["nha"] == 0 || b.N > 3 || free < 6 {
		return false
	}
	for _, d := range db.Dishes {
		for _, n := range d.Order {
			if s.Knows(d.ID) && slices.Contains(db.Fits(n), b.ID) {
				return true
			}
		}
	}
	return false
}

// errands: fetch and order tools, have the house enlarged.
func (f *Farmer) errands() {
	g := f.G
	s := g.S
	if s.Count["qua:can_cau"] == 0 && s.Day > 2 {
		f.rod()
	}
	if sh := g.DB.Shops["lo_ren"]; f.opens(sh) {
		if o := s.Order; o != nil && s.Day >= o.Day {
			f.Order("lo_ren", "khach", 0, func(string) bool { return false })
			if s.Order != nil && g.W.Me.Map == "lo_ren" && g.W.Someone(17) != nil && s.Room(o.Tool, 0) > 0 { // with a full bag he cannot take it
				f.fail("the smith keeps the finished tool")
			}
		} else if o == nil {
			for _, t := range []string{"bua", "cuoc", "binh_tuoi", "riu", "liem", "can_cau"} {
				n, own := s.Tools[t]
				if !own || n >= data.Best || s.Has(t) == 0 || t == "binh_tuoi" && s.Season() != 3 && s.Tomorrow != "mua" {
					continue
				}
				if q := g.DB.Tiers[n+1]; s.Stock(q.Ore) >= q.N && s.Money >= q.Cost+600 {
					name := g.DB.Tools[t][n+1].Name
					f.Order("lo_ren", "khach", 0, func(x string) bool { return x == name })
					if g.W.Me.Map == "lo_ren" && s.Order == nil && g.W.Someone(17) != nil {
						f.fail("the smith does not take the %s", t)
					}
					break
				}
			}
		}
	}
	if sh := g.DB.Shops["xuong_moc"]; s.Job == nil && f.opens(sh) {
		offers := s.Offers()
		if want := map[bool]string{true: "nha4", false: "nha3"}[s.Count["nha"] > 1]; (f.Girl != "" || s.Wife != nil) && s.Count["xay:"+want] == 0 { // first of all a house for two, then a room for the child
			offers = slices.DeleteFunc(offers, func(p *data.Project) bool { return p.ID != want && p.ID != "nha2" })
		}
		for _, p := range offers {
			if s.Stock("go") >= p.Wood && s.Stock("da") >= p.Stone && s.Money >= p.Cost+1500 {
				f.Order("xuong_moc", "khach", 0, func(x string) bool { return x == p.Name })
				if g.W.Me.Map == "xuong_moc" && s.Job == nil && g.W.Someone(17) != nil && s.Stock("go") >= p.Wood { // he may have asked for wood himself
					f.fail("the carpenter does not build %s", p.ID)
				}
				break
			}
		}
	}
}

// opens tells whether it is worth walking to a shop now.
func (f *Farmer) opens(sh *data.Shop) bool {
	s := f.G.S
	q := s.Feast() // the keepers leave for it before they lock up
	return s.Open(sh) && s.Clock() < sh.Open[1]/100*60-90 && (q == nil || s.Clock() < q.From-90)
}

// cook makes whatever the recipe book and the larder allow, and eats it when tired.
func (f *Farmer) cook() {
	g := f.G
	s := g.S
	if s.Count["nha"] == 0 {
		return
	}
	can := slices.IndexFunc(g.DB.Dishes, func(d *data.Dish) bool {
		_, missing := s.Portion(d)
		return s.Knows(d.ID) && len(missing) == 0 && s.Room(d.ID, 0) > 0
	})
	place := slices.ContainsFunc(s.Bag, func(b sim.Stack) bool { return b.N == 0 }) // it may turn out better than those he has
	if can < 0 || !place || !f.Travel(s.House(), "bep") {
		return
	}
	n := s.Count["nau"]
	f.Press(scene.BOk)
	f.Quiet()
	for range s.Day % 7 { // not the same dish every day
		f.Press(scene.BDown)
	}
	for i := 0; i < 9 && s.Count["nau"] == n; i++ { // up the list to one that can be made
		f.Press(scene.BOk)
		f.Wait(90)
		if s.Count["nau"] == n {
			f.Press(scene.BUp)
		}
	}
	for i := 0; i < 9 && g.Look().Screen != "play"; i++ {
		f.Press(scene.BOk)
		f.Wait(2)
		f.Press(scene.BBack)
		f.Quiet()
	}
	f.Hush(nil)
	if s.Count["nau"] == n {
		f.fail("the stove does not cook %s", g.DB.Dishes[can].ID)
	}
}
