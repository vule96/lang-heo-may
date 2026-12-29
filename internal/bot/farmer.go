package bot

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"strings"
)

// Farmer lives whole years: he waters, sells, buys seed, meets people and goes to bed in time.
type Farmer struct {
	*Bot
	Beds     int            // three-by-three beds he keeps
	Money    []int          // at the end of each day
	Visited  map[string]int // people talked to
	Reckless bool           // works until he drops, once in a while
	Worker   bool           // also mines, fishes, forages, cooks and builds
	Breeder  bool           // his animals have young
	Girl     string         // whom he courts; "" = nobody
	Stall    [3]int         // mornings at the market, coins taken there, and what the bin would have paid
}

func NewFarmer(b *Bot, beds int) *Farmer {
	return &Farmer{Bot: b, Beds: beds, Visited: map[string]int{}}
}

// bed k is a square of nine tiles near the path, with one row free between beds.
func bed(k int) (x, y int) { return sim.FieldX + 2 + k%8*4, sim.FieldY + 2 + k/8*4 }

func (f *Farmer) Day() {
	g := f.G
	f.Hush(nil)
	if f.Worker && g.S.Clock() < 9*60 {
		f.home()
	}
	if g.S.Storm() {
		f.sleep()
		return
	}
	f.Travel("nong_trai", "")
	f.Hush(nil)
	f.claim()
	f.spouse()
	f.harvest()
	f.water()
	f.plant()
	if !f.Worker || !g.W.Market() { // on a market day the harvest goes to the square
		f.ship()
	}
	if f.Worker {
		f.chores()
		f.Travel("nong_trai", "")
		f.keeper()
		if f.Breeder {
			f.stroll()
		}
		f.feast()
		f.neighbour()
	}
	if f.Worker && g.S.Clock() < 15*60 {
		f.labour()
		f.Travel("nong_trai", "")
		if !f.lamplight() {
			f.ship()
		}
	}
	if g.S.Clock() < 15*60 {
		f.town()
	}
	if f.Worker && g.S.Day > 4 && g.S.Clock() < 17*60 && f.Girl != "" && !g.S.Rel(f.Girl).Talked {
		f.court()
	}
	f.Travel("nong_trai", "")
	f.spouse()
	f.plant()
	f.water()
	if f.Reckless && g.S.Day%23 == 11 {
		f.clear(400)
	} else if g.S.Clock() < 20*60 {
		f.clear(25)
	}
	if !f.lamplight() {
		f.ship()
	}
	if f.Worker {
		f.bell(false)
		f.feast()
		f.dusk()
		if f.lamplight() {
			f.market()
			f.Travel("nong_trai", "")
			f.ship()
		}
	}
	f.sleep()
}

// lamplight tells whether tonight's market comes first: then the day's goods stay in the bag.
func (f *Farmer) lamplight() bool {
	from, _ := f.G.S.MarketHours()
	return f.Worker && f.G.W.Market() && from > 12*60
}

func (f *Farmer) harvest() {
	g := f.G
	for _, t := range f.Tiles(func(t *sim.Tile) bool {
		c := g.DB.Crops[t.Crop]
		return t.Ripe && !t.Dead && (c == nil || !c.Grass)
	}) {
		if f.Reach(t[0], t[1]) {
			f.Press(scene.BOk)
			f.Quiet()
		}
	}
	for _, t := range f.Tiles(func(t *sim.Tile) bool { return t.Dead }) {
		f.Work(t[0], t[1], "liem")
	}
}

func (f *Farmer) water() {
	g := f.G
	if g.S.Has("binh_tuoi") == 0 { // at the smith's
		return
	}
	for _, t := range f.Tiles(func(t *sim.Tile) bool { return !t.Wet && !t.Dead && t.Crop != "" && t.K == sim.Tilled }) {
		if g.S.At(t[0], t[1]).Wet || f.weary() {
			continue
		}
		if g.S.Water == 0 {
			if !f.Hold("binh_tuoi") || !f.Travel("nong_trai", "gieng") {
				return
			}
			for try := 0; try < 4 && g.S.Water == 0; try++ { // the cat may sit in the way and want a hand first
				f.Press(scene.BOk)
				f.Quiet()
			}
			if g.S.Water == 0 {
				f.fail("the well gives no water")
				return
			}
		}
		f.Work(t[0], t[1], "binh_tuoi")
	}
}

// weary eats when strength is low, and says when nothing helps any more.
func (f *Farmer) weary() bool {
	g := f.G
	if g.S.Stam > 8 {
		return false
	}
	best := -1
	for i, b := range g.S.Bag[:8] {
		if it := g.DB.Items[b.ID]; b.N > 0 && it.Heal > 0 && (best < 0 || it.Price < g.DB.Items[g.S.Bag[best].ID].Price) {
			best = i
		}
	}
	if best < 0 {
		return g.S.Stam < 3
	}
	f.do(scene.Input{Slot: best + 1})
	f.Press(scene.BAlt)
	f.Press(scene.BAlt)
	return false
}

// ready brings every bag of seed that can still ripen to the first eight places.
func (f *Farmer) ready() {
	g := f.G
	for i := 8; i < len(g.S.Bag); i++ {
		if !f.useful(g.S.Bag[i]) {
			continue
		}
		for j := 5; j < 8; j++ {
			if f.useful(g.S.Bag[j]) {
				continue
			}
			f.bring(i, j)
			break
		}
	}
}

// bring swaps two places of the bag on its own screen, j being one of the first eight.
func (b *Bot) bring(i, j int) {
	g := b.G
	b.Press(scene.BBag)
	b.point(i, 8)
	id := g.S.Bag[i].ID
	b.do(scene.Input{Slot: j + 1})
	b.Press(scene.BBag)
	if g.S.Bag[j].ID != id || g.Look().Screen != "play" {
		b.fail("the bag does not sort")
	}
}

func (f *Farmer) useful(b sim.Stack) bool {
	g := f.G
	c := g.DB.Crops[strings.TrimPrefix(b.ID, "hat_")]
	return b.N > 0 && c != nil && b.ID != c.ID && c.Grows(g.S.Season()) && g.S.Date()+c.Days <= sim.DaysInSeason
}

func (f *Farmer) plant() {
	g := f.G
	f.ready()
	for k := 0; k < f.Beds; k++ {
		seed := ""
		for _, b := range g.S.Bag[:8] {
			if f.useful(b) {
				seed = b.ID
				break
			}
		}
		if seed == "" || f.weary() {
			return
		}
		x, y := bed(k)
		free := true
		for j := -1; j <= 1; j++ {
			for i := -1; i <= 1; i++ {
				if t := g.S.At(x+i, y+j); t.Crop != "" && !t.Dead {
					free = false
				}
			}
		}
		if !free {
			continue
		}
		done := true
		for j := -1; j <= 1; j++ {
			for i := -1; i <= 1; i++ {
				for n := 0; n < 14 && g.S.At(x+i, y+j).K != sim.Tilled; n++ {
					tool := map[uint8]string{sim.Bare: "cuoc", sim.Weed: "liem", sim.Stone: "bua", sim.Branch: "riu", sim.Stump: "riu"}[g.S.At(x+i, y+j).K]
					if tool == "" || f.weary() || !f.Work(x+i, y+j, tool) {
						done = false
						break
					}
				}
			}
		}
		if done {
			f.Work(x, y, seed)
			if g.S.At(x, y).Crop == "" {
				f.fail("a sown bed stays empty")
			}
		}
	}
}

// clear breaks up to n strokes of rubbish.
func (f *Farmer) clear(n int) {
	g := f.G
	for _, t := range f.Tiles(func(t *sim.Tile) bool {
		return t.K == sim.Stone || t.K == sim.Branch || t.K == sim.Weed || t.K == sim.Stump && f.Worker
	}) {
		if n--; n < 0 || g.S.Stam < 30 && n < 100 || g.S.Clock() > 21*60 || g.S.Weather != "nang" {
			return
		}
		for k := g.S.At(t[0], t[1]).K; k != sim.Bare && g.S.At(t[0], t[1]).K == k; {
			if !f.Work(t[0], t[1], map[uint8]string{sim.Weed: "liem", sim.Stone: "bua", sim.Branch: "riu", sim.Stump: "riu"}[k]) {
				break
			}
		}
	}
}

func (f *Farmer) ship() {
	g := f.G
	any := false
	for _, b := range g.S.Bag {
		any = any || f.sells(b)
	}
	if !any || !f.Travel("nong_trai", "thung") {
		return
	}
	f.Press(scene.BOk)
	if f.G.Look().Screen != "bag" {
		f.fail("the bin does not open")
		return
	}
	for i := range g.S.Bag {
		if b := g.S.Bag[i]; f.sells(b) {
			f.point(i, 6)
			f.Press(scene.BOk)
			if g.S.Bag[i].N > 0 {
				f.fail("%s cannot be put in the bin", b.ID)
			}
		}
	}
	f.Press(scene.BBack)
}

// sells tells whether a stack goes into the bin: wood, stone and ore are kept while something can still be made of them.
func (f *Farmer) sells(b sim.Stack) bool {
	if b.N == 0 {
		return false
	}
	i := f.G.DB.Items[b.ID]
	if f.keeps(b) {
		return false
	}
	switch i.Kind {
	case "nong_san", "hoa", "qua", "qua_cho", "hai", "ca", "da_quy", "do_co", "con_trung":
		return i.Price > 0 && b.ID != "ngoc_trai"
	case "vat_lieu", "rac":
		most := map[string]int{"go": 700, "da": 300}[b.ID] // for the carpenter
		return i.Price > 0 && (!f.Worker || f.G.S.Stock(b.ID) > most)
	case "quang":
		return b.N > 25 || f.G.S.Stock(b.ID) > 60
	case "mon":
		return b.N > 4
	case "nau": // presents from far away; flour and sugar are for the kitchen
		return i.Price > 0 && slices.ContainsFunc(f.G.DB.Lands, func(l *data.Land) bool { return slices.Contains(l.Goods, b.ID) })
	}
	return false
}

// best chooses the seed that pays most a day for what is left of the season.
func (f *Farmer) best(goods []string) string {
	g := f.G
	left := sim.DaysInSeason - g.S.Date()
	top, id := 0., ""
	for _, i := range goods {
		c := g.DB.Crops[strings.TrimPrefix(i, "hat_")]
		if c == nil || c.Grass || !c.Grows(g.S.Season()) || c.Days >= left || c.SeedCost > g.S.Money {
			continue
		}
		n := 1
		days := c.Days
		if c.Again > 0 {
			n += (left - c.Days) / c.Again
			days = left
		}
		if v := float64(n*c.Price*9-c.SeedCost) / float64(days); v > top {
			top, id = v, i
		}
	}
	return id
}

// town buys seed when the shop is open and talks to whoever is about.
func (f *Farmer) town() {
	g := f.G
	need := 0
	for k := 0; k < f.Beds; k++ {
		if x, y := bed(k); g.S.At(x, y).Crop == "" {
			need++
		}
	}
	for _, b := range g.S.Bag {
		if strings.HasPrefix(b.ID, "hat_") {
			need -= b.N
		}
	}
	if sh := g.DB.Shops["tap_hoa"]; (need > 0 && g.S.Season() != 3 && g.S.Date() < 26 || len(f.pantry()) > 3) && g.S.Weekday() != 6 && g.S.Money > 60 {
		f.Travel("lang_giua", "san5")
		for i := 0; i < 400 && g.S.Clock() < 8*60; i++ {
			f.Wait(30)
			f.Hush(nil)
		}
		if f.opens(sh) && f.Travel("tap_hoa", "khach") {
			f.shop(need)
		}
	}
	if f.Worker && f.Travel("xom_nghe", "") { // the clock runs only out of doors
		for i := 0; i < 700 && g.S.Clock() < 9*60+5; i++ {
			f.Wait(30)
		}
		f.errands()
		f.livestock()
	}
	f.visit(4)
	if m := [5]string{"lang_giua", "xom_nghe", "xom_tren", "ben_thuyen", "quan_ba_noi"}[g.S.Day%5]; f.Travel(m, "") {
		f.visit(8)
	}
}

// visit talks to the n nearest people of this map who have not been greeted today.
func (f *Farmer) visit(n int) {
	g := f.G
	tried := map[string]bool{}
	for ; n > 0 && g.S.Clock() < 17*60; n-- {
		var best *world.Actor
		bd := 1e18
		for _, a := range g.W.Here(g.W.Me.Map) {
			if d := math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y); d < bd && !g.S.Rel(a.P.ID).Talked && !tried[a.P.ID] {
				best, bd = a, d
			}
		}
		if best == nil {
			return
		}
		tried[best.P.ID] = true
		if f.Greet(best.P.ID) {
			f.Visited[best.P.ID]++
		}
	}
}

// shop buys seed for so many beds, then what the kitchen lacks.
func (f *Farmer) shop(need int) {
	g := f.G
	for try := 0; try < 3 && g.Look().Screen != "shop"; try++ { // the keeper may have something else on his mind first
		f.Press(scene.BOk)
		f.Hush(func(p []string) int { return 0 })
	}
	if g.Look().Screen != "shop" {
		f.fail("the shop does not open")
		return
	}
	for ; need > 0; need-- {
		if id := f.best(g.Look().Picks); id == "" || g.S.Room(id, 0) == 0 || !f.buy(id) {
			break
		}
	}
	for _, id := range f.pantry() {
		if g.DB.Items[id].Kind != "nang_cap" && g.S.Room(id, 0) == 0 { // the seed has filled the bag
			break
		}
		for t := 0; t < 6 && !slices.Contains(g.Look().Picks, id); t++ {
			f.Press(scene.BNext)
		}
		if !slices.Contains(g.Look().Picks, id) || !f.buy(id) {
			break
		}
	}
	for i := 0; i < 5 && g.Look().Screen == "shop"; i++ {
		f.Press(scene.BBack)
	}
	f.Hush(nil)
	if g.Look().Screen != "play" {
		f.fail("the shop does not close")
	}
}

// buy moves to a thing on the open shelf and takes one.
func (f *Farmer) buy(id string) bool {
	g := f.G
	f.point(slices.Index(g.Look().Picks, id), 2)
	had := g.S.Money
	f.Press(scene.BOk)
	f.Press(scene.BOk)
	if g.S.Money >= had {
		f.fail("buying %s does nothing", id)
		return false
	}
	return true
}

// pantry lists what the kitchen lacks: a tool when there is money, and a few of the plain things.
func (f *Farmer) pantry() (o []string) {
	s := f.G.S
	if !f.Worker || s.Count["nha"] == 0 || s.Money < 3000 {
		return nil
	}
	if s.Has("vot") == 0 {
		o = append(o, "vot")
	}
	for _, t := range []string{"chao", "lo", "xay"} {
		if !s.Kitchen(t) && s.Money > 9000 {
			o = append(o, "bep_"+t)
			break
		}
	}
	for _, id := range []string{"gia_vi", "gao", "dau_an", "bot", "duong"} {
		for n := s.Larder(id); n < 3 && s.Room(id, 0) > 0; n++ {
			o = append(o, id)
		}
	}
	return o
}

// Greet walks up to a person and hears him out.
func (b *Bot) Greet(id string) bool {
	if !b.Approach(id) {
		return false
	}
	b.Press(scene.BOk)
	q := b.G.Look()
	if q.Screen == "play" { // he has just walked on
		return false
	}
	b.Hush(func(p []string) int {
		if len(p) == 3 {
			return 1
		}
		if p[0] == "Rủ đi" { // gladly
			return 0
		}
		return len(p) - 1
	})
	return q.Speaks == "" || q.Speaks == id // or else somebody has stepped between them
}

// Approach walks up to a person until he can be spoken to.
func (b *Bot) Approach(id string) bool {
	g := b.G
	a := g.W.ByID[id]
	for try := 0; try < 5; try++ {
		if a == nil || a.Away || a.Map != g.W.Me.Map || g.W.Abed(a) {
			return false
		}
		if q := g.W.Someone(17); q == a {
			return true
		}
		m := g.W.Maps[a.Map]
		x, y, ok := a.X, a.Y+15, false
		for _, o := range [4][2]float64{{0, 15}, {15, 0}, {-15, 0}, {0, -14}} {
			taken := slices.ContainsFunc(g.W.Here(a.Map), func(c *world.Actor) bool {
				return c != a && math.Abs(c.X-a.X-o[0]) < 10 && math.Abs(c.Y-a.Y-o[1]) < 7
			})
			if m.Free(a.X+o[0], a.Y+o[1]) && !taken {
				x, y, ok = a.X+o[0], a.Y+o[1], true
				break
			}
		}
		if !ok || !b.Go(x, y) || g.W.Me.Map != a.Map {
			return false
		}
		b.Face(aim(a.X-g.W.Me.X, a.Y-g.W.Me.Y))
	}
	return false
}

// stow puts wood, stone and ore into the chest at home, once there is a load of it, and with them what only fills the bag:
// keepsakes, and seed for another season.
func (f *Farmer) stow() {
	g := f.G
	heavy := func(b sim.Stack) bool {
		if b.N == 0 {
			return false
		}
		kind := g.DB.Items[b.ID].Kind
		return b.ID == "go" || b.ID == "da" || kind == "quang" || kind == "ky_vat" || kind == "hat" && !f.useful(b)
	}
	n := 0
	for _, b := range g.S.Bag {
		if heavy(b) {
			n++
		}
	}
	free := slices.ContainsFunc(g.S.Chest, func(b sim.Stack) bool { return b.N == 0 })
	if n < 3 || !free || !f.Travel(g.S.House(), "ruong") {
		return
	}
	f.Press(scene.BOk)
	for i := 0; i < 3 && g.Look().Screen == "talk"; i++ { // a child of his has run in between
		f.Hush(nil)
		f.Wait(40)
		f.Press(scene.BOk)
	}
	if g.Look().Screen != "bag" {
		f.fail("the chest does not open")
		return
	}
	for i := range g.S.Bag {
		if b := g.S.Bag[i]; heavy(b) {
			f.point(i, 6)
			f.Press(scene.BOk)
		}
	}
	f.Press(scene.BBack)
}

// point moves the cursor of a grid of so many columns to a place in it.
func (b *Bot) point(want, cols int) {
	for n := 0; n < 60 && b.G.Look().Cur != want; n++ {
		switch c := b.G.Look().Cur; {
		case c/cols < want/cols:
			b.Press(scene.BDown)
		case c/cols > want/cols:
			b.Press(scene.BUp)
		case c < want:
			b.Press(scene.BRight)
		default:
			b.Press(scene.BLeft)
		}
	}
}

func (f *Farmer) sleep() {
	g := f.G
	day := g.S.Day
	if f.Worker {
		f.stow()
	}
	f.home()
	if !f.Travel(g.S.House(), "giuong") {
		f.fail("cannot reach the bed")
	}
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	for i := 0; i < 900 && g.Look().Screen != "play"; i++ {
		switch g.Look().Screen {
		case "naming":
			f.name()
		case "talk", "cut":
			f.Hush(nil)
		default:
			f.Press(scene.BOk)
			f.Wait(4)
		}
	}
	if g.S.Day == day {
		f.fail("the night does not come")
		g.S.Sleep(false)
		g.W.Morning()
	}
	f.Money = append(f.Money, g.S.Money)
}
