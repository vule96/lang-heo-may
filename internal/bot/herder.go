package bot

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"strings"
)

// Near walks up to an animal until the player faces it.
func (b *Bot) Near(a *world.Animal) bool {
	w := b.G.W
	at := w.Me.Map
	for try := 0; try < 7 && w.Me.Map == at; try++ {
		if b.G.Look().Who == a {
			return true
		}
		m := w.Maps[at]
		side := float64(a.K.Size) + 8
		best, near := world.Pt{}, 1e9
		for _, o := range [6][2]float64{{0, 13}, {0, -12}, {side, 0}, {-side, 0}, {side, 8}, {-side, 8}} {
			if q := (world.Pt{X: a.X + o[0], Y: a.Y + o[1]}); m.Free(q.X, q.Y) {
				if d := math.Hypot(q.X-w.Me.X, q.Y-w.Me.Y) + float64(try)*hashed(try, o); d < near {
					best, near = q, d
				}
			}
		}
		if near > 1e8 || !b.Go(best.X, best.Y) {
			return false
		}
		b.Face(aim(a.X-w.Me.X, a.Y-w.Me.Y))
		b.Wait(2)
	}
	return b.G.Look().Who == a
}

// hashed prefers another side at every try.
func hashed(try int, o [2]float64) float64 {
	return math.Mod(math.Abs(o[0]*7+o[1]*3)+float64(try*29), 40)
}

// wants tells whether an animal still waits for a hand today.
func (b *Bot) wants(a *world.Animal) bool {
	s := b.G.S
	q := a.B
	return !q.Petted || !q.Brushed && a.K.Size > 9 && s.Owns("ban_chai") || s.Ready(q) && s.Owns(a.K.How) && s.Room(a.K.Give, a.B.Grade()) > 0 || q.Sick > 0 && s.Has("thuoc_thu_y") > 0
}

// Tend sees to every animal of the present map, then gathers the eggs.
func (b *Bot) Tend() {
	g := b.G
	at := g.W.Me.Map
	b.Free()
	tries := map[*world.Animal]int{}
	for range 200 {
		var a *world.Animal
		near := 1e9
		for _, q := range g.W.Herd {
			if d := math.Hypot(q.X-g.W.Me.X, q.Y-g.W.Me.Y); q.B != nil && q.Map == at && !q.Hid && q.K.House != "" && tries[q] < 6 && d < near && b.wants(q) {
				a, near = q, d
			}
		}
		if a == nil || g.W.Me.Map != at {
			break
		}
		tries[a]++
		if !b.Near(a) {
			if a = g.Look().Who; a == nil || a.B == nil || !b.wants(a) { // unless another one stands before it and wants something too
				continue
			}
		}
		for i := 0; i < 5 && b.wants(a); i++ {
			if b.Wait(1); g.Look().Who != a {
				break
			}
			b.Press(scene.BOk)
			b.Quiet()
			for g.Look().Screen == "menu" { // another one stepped in between, and it was only looked at
				b.Press(scene.BBack)
			}
		}
	}
	for a, n := range tries {
		if n >= 6 && b.wants(a) {
			b.fail("%s of %s is never seen to", a.K.ID, at)
		}
	}
	miss := 0 // in a row: a hen may stand on one for a while
	for try := 0; try < 90 && len(g.S.Eggs) > 0 && g.W.Me.Map == at && strings.HasPrefix(at, "chuong_ga") && g.S.Room("trung", 0) > 0; try++ {
		e := g.S.Eggs[try%len(g.S.Eggs)]
		n := len(g.S.Eggs)
		if g.S.Room(e.ID, e.Q) == 0 { // the bag is full
			continue
		}
		if !b.Go(float64(e.X), float64(e.Y+9)) {
			continue
		}
		b.Face(world.Up)
		b.Wait(1)
		if h := g.Look().Hint; h != "" { // the egg, or the hen that wants something first
			b.Press(scene.BOk)
			b.Quiet()
			for g.Look().Screen == "menu" {
				b.Press(scene.BBack)
			}
		}
		if miss++; len(g.S.Eggs) < n {
			miss = 0
		}
		if miss > 25 {
			b.fail("an egg nobody can pick up at %d, %d", e.X, e.Y)
			break
		}
	}
}

// chores is the herdsman's morning: feed, care, gather, run the machines, sell, and let everybody out on a fine day.
func (f *Farmer) chores() {
	g := f.G
	s := g.S
	for _, house := range []string{"chuong_ga", "chuong_bo", "chuong_ngua"} {
		if len(s.Herd(house)) == 0 || s.Clock() > 17*60 || !f.Travel(s.Barn(house), "") {
			continue
		}
		f.Tend()
		if f.Breeder && house == "chuong_ga" {
			f.hatch(s.Barn(house))
		} else if f.Breeder && house == "chuong_bo" {
			f.mate()
		}
		if s.Trough[house] < s.Holds(house) && s.Fed(house) > 0 && f.Travel(s.Barn(house), "kho") {
			f.Press(scene.BOk)
			f.Hush(func([]string) int { return 0 })
		}
		for _, m := range g.DB.Machines {
			if m.House != house || !s.Owns(m.ID) || !slices.ContainsFunc(s.Bag, func(b sim.Stack) bool { to, n := m.Turns(b.ID); return to != "" && b.N >= n }) {
				continue
			}
			if f.Travel(s.Barn(house), m.ID) {
				f.Press(scene.BOk)
				f.Wait(3)
			}
		}
		if house != "chuong_ngua" {
			f.unload(s.Barn(house))
		}
	}
	if s.Grazing() == "" && s.Clock() < 14*60 {
		f.bell(true)
	}
	f.hives()
}

// unload puts what the animals gave into the bin of the barn.
func (f *Farmer) unload(barn string) {
	g := f.G
	mine := func(b sim.Stack) bool { return b.N > 0 && f.fromBeasts(b) }
	if !slices.ContainsFunc(g.S.Bag, mine) || !f.Travel(barn, "thung") {
		return
	}
	f.Press(scene.BOk)
	if g.Look().Screen != "bag" {
		f.fail("the bin of %s does not open", barn)
		return
	}
	for i := range g.S.Bag {
		if mine(g.S.Bag[i]) {
			f.point(i, 6)
			f.Press(scene.BOk)
		}
	}
	f.Press(scene.BBack)
}

// fromBeasts are goods of the barn; what a machine still turns into something dearer stays.
func (f *Farmer) fromBeasts(b sim.Stack) bool {
	s, db := f.G.S, f.G.DB
	if db.Items[b.ID].Kind != "vat_nuoi" {
		return false
	}
	for _, m := range db.Machines {
		if to, _ := m.Turns(b.ID); to != "" && s.Owns(m.ID) {
			return false
		}
	}
	return true
}

// bell sends both barns out or calls them in.
func (f *Farmer) bell(out bool) {
	s := f.G.S
	for i, house := range []string{"chuong_ga", "chuong_bo"} {
		left := func() bool {
			return slices.ContainsFunc(s.Herd(house), func(b *sim.Beast) bool { return b.Out != out && b.Nest == 0 })
		}
		if left() && f.Travel("nong_trai", []string{"chuong1", "chuong2"}[i]) {
			for try := 0; try < 24 && left(); try++ { // a hen in the way is stroked first, a herd on its way must arrive
				f.Press(scene.BOk)
				f.Quiet()
				f.Wait(5 + try/3*20)
			}
			if left() && (!out || s.Grazing() == "") {
				f.fail("the bell of %s is not heard", house)
			}
		}
	}
}

// hives takes the honey.
func (f *Farmer) hives() {
	g := f.G
	for i := range g.S.Hives {
		if g.S.Hives[i].Ready > 0 {
			x, y := world.HiveAt(g.W.Maps["nong_trai"], i)
			if f.Travel("nong_trai", "") && f.Go(float64(x), float64(y+12)) {
				f.Face(world.Up)
				f.Press(scene.BOk)
			}
		}
	}
}

// livestock buys animals, their feed and what goes with them, a little at a time.
func (f *Farmer) livestock() {
	g := f.G
	s := g.S
	hens, cattle := s.Herd("chuong_ga"), s.Herd("chuong_bo")
	if sh := g.DB.Shops["trai_ga"]; f.opens(sh) {
		if f.Breeder {
			f.cull("chuong_ga", "trai_ga")
		}
		if s.Money > 3200 && len(hens) < 8 && s.Season() != 3 {
			kind := []string{"Gà", "Vịt"}[len(hens)/3%2]
			f.trade("trai_ga", func(n string) bool { return strings.HasPrefix(n, kind) })
		}
		for n := 0; n < 12 && len(s.Herd("chuong_ga")) > 0 && s.Money > 400 && s.Grain < 6*len(s.Herd("chuong_ga"))+10; n++ {
			if !f.trade("trai_ga", func(n string) bool { return n == "Bao cám" }) {
				break
			}
		}
		if slices.ContainsFunc(s.Beasts, func(b *sim.Beast) bool { return b.Sick > 0 }) && s.Has("thuoc_thu_y") == 0 && s.Money > 900 {
			f.trade("trai_ga", func(n string) bool { return n == "Thuốc thú y" })
		}
	}
	if sh := g.DB.Shops["trai_bo"]; f.opens(sh) {
		if f.Breeder {
			f.cull("chuong_bo", "trai_bo")
			if s.Money > 9000 && s.Has("thuoc_giong") == 0 && s.Stalls("chuong_bo") > 0 && slices.ContainsFunc(cattle, f.ripe) {
				f.trade("trai_bo", func(n string) bool { return n == g.DB.Items["thuoc_giong"].Name })
			}
		}
		if s.Money > 11000 && len(cattle) < 6 && s.Season() != 3 {
			kind := []string{"Bò", "Dê", "Cừu", "Trâu"}[len(cattle)%4]
			f.trade("trai_bo", func(n string) bool { return strings.HasPrefix(n, kind) })
		}
		if len(s.Herd("chuong_bo")) > 0 {
			for _, id := range []string{"ban_chai", "binh_sua", "keo_xen"} {
				if i := g.DB.Items[id]; !s.Owns(id) && s.Money > i.Buy+500 {
					f.trade("trai_bo", func(n string) bool { return n == i.Name })
				}
			}
			for n := 0; n < 12 && s.Money > 500 && s.Fodder < 5*len(s.Herd("chuong_bo"))+10; n++ {
				if !f.trade("trai_bo", func(n string) bool { return n == "Mười bó cỏ khô" }) {
					break
				}
			}
		}
	}
	if sh := g.DB.Shops["lo_ren"]; f.opens(sh) && s.Order == nil {
		for _, m := range g.DB.Machines {
			if !s.Owns(m.ID) && len(s.Herd(m.House)) > 1 && m.ID != "khung_cui" && s.Money > m.Cost+4000 && s.Stock(m.Ore) >= m.N {
				f.Order("lo_ren", "khach", 2, func(x string) bool { return x == m.Name })
				break
			}
		}
	}
}

// trade buys the first thing that suits from any shelf of a dealer. A name is asked for: the offered one will do.
func (b *Bot) trade(shop string, want func(string) bool) bool {
	g := b.G
	if !b.Travel(shop, "khach") {
		return false
	}
	had := g.S.Money
	b.Press(scene.BOk)
	b.Hush(func([]string) int { return 0 })
	for t := 0; t < 4 && g.Look().Screen == "bench" && !slices.ContainsFunc(g.Look().Picks, want); t++ {
		b.Press(scene.BNext)
	}
	if k := slices.IndexFunc(g.Look().Picks, want); g.Look().Screen == "bench" && k >= 0 {
		b.point(k, 2)
		b.Press(scene.BOk)
		b.name()
	}
	for i := 0; i < 5 && g.Look().Screen == "bench"; i++ {
		b.Press(scene.BBack)
	}
	b.Hush(nil)
	return g.S.Money < had
}

// name accepts whatever name is offered.
func (b *Bot) name() {
	for i := 0; i < 9 && b.G.Look().Screen == "naming"; i++ {
		b.Press(scene.BOk)
	}
}

// keeper fetches a puppy, and later a foal, from Thông when he waits on the farm.
func (f *Farmer) keeper() {
	g := f.G
	s := g.S
	pets := s.Pet("cho") != nil || s.Pet("meo") != nil
	a := g.W.ByID["thong"]
	if s.Day < 4 || pets && (s.Pet("ngua") != nil || s.Count["xay:chuong_ngua"] == 0) || a.Away || a.Map != g.W.Me.Map {
		return
	}
	for try := 0; try < 4 && g.W.Someone(17) != a; try++ {
		f.Go(a.X, a.Y+15)
		f.Face(aim(a.X-g.W.Me.X, a.Y-g.W.Me.Y))
	}
	if g.W.Someone(17) != a {
		return
	}
	f.Press(scene.BOk)
	f.pick(s.Day % 5)
	if !pets && s.Pet("cho") == nil && s.Pet("meo") == nil {
		f.fail("no puppy to be had")
	}
}
