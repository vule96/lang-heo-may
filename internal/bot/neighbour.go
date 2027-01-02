package bot

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"slices"
	"strings"
)

// neighbour is the part of the day that belongs to other people: the girl, the board, the market, a day's work for others.
func (f *Farmer) neighbour() {
	s := f.G.S
	if s.Day < 5 {
		return
	}
	f.court()
	if !f.lamplight() {
		f.market()
	}
	if s.Day%4 == 1 {
		f.board()
	}
	f.deliver()
	f.hire()
	f.give()
	if s.Day%6 == 2 {
		f.gig()
	}
	if f.Girl == "nang_nguon" || s.Day%11 == 4 {
		f.spring()
	}
	if s.Day%30 == 17 {
		f.abroad()
	}
	f.boats()
}

// court goes to see the girl: her story first, then a present and a few words.
func (f *Farmer) court() {
	g := f.G
	s := g.S
	if s.Wife != nil || s.Fiancee != "" || f.Girl == "" || f.Girl == "nang_nguon" && !s.Courts() {
		return
	}
	if s.Spouse(f.Girl) != "" || s.Count["hen:"+f.Girl] > 0 { // too late: somebody else then
		f.Girl = ""
		for _, p := range g.DB.Folk {
			if p.Love && p.Kind == "" && s.Spouse(p.ID) == "" && s.Count["hen:"+p.ID] == 0 {
				f.Girl = p.ID
			}
		}
		return
	}
	p := g.DB.People[f.Girl]
	f.attend(p)
	if s.Courts() && s.Count["nha"] >= 2 && s.Has("coi_trau") == 0 && s.Money > 3500 && s.Open(g.DB.Shops["tap_hoa"]) && f.Travel("tap_hoa", "khach") {
		f.Press(scene.BOk)
		f.Hush(func([]string) int { return 0 })
		for t := 0; t < 6 && !slices.Contains(g.Look().Picks, "coi_trau"); t++ {
			f.Press(scene.BNext)
		}
		if slices.Contains(g.Look().Picks, "coi_trau") {
			f.buy("coi_trau")
		} else {
			f.fail("no betel tray for %s", f.Girl)
		}
		for i := 0; i < 5 && g.Look().Screen == "shop"; i++ {
			f.Press(scene.BBack)
		}
		f.Hush(nil)
	}
	if f.Girl == "nang_nguon" {
		if s.Has("coi_trau") > 0 {
			f.spring()
		}
		return
	}
	a := g.W.ByID[p.ID]
	if a.Away || s.Clock() < 8*60 && !g.W.Maps[a.Map].Outdoor || !f.Travel(a.Map, "") {
		return
	}
	gift := f.present(p)
	if s.Has("coi_trau") > 0 && s.Rel(p.ID).Hearts() >= 10 && s.Count["nha"] >= 2 {
		gift = f.toHand("coi_trau")
	}
	if !f.Approach(p.ID) {
		return
	}
	if gift != "" && f.Hold(gift) && (!s.Rel(p.ID).Gifted || gift == "coi_trau") {
		f.Press(scene.BAlt)
		f.Hush(nil)
		if gift == "coi_trau" && s.Fiancee == "" {
			f.fail("%s does not take the betel tray", p.ID)
		}
	}
	f.Greet(p.ID)
}

// attend goes where the next scene of a girl's story waits, if it can be seen now.
func (f *Farmer) attend(p *data.Person) {
	s := f.G.S
	t := s.Next(p)
	if t == nil || s.Clock() < t.From || s.Clock() > t.To-15 || f.G.W.Me.Map == t.Map {
		return
	}
	if q := s.Story(t.Map); q == nil || q.Who != p.ID { // not today
		return
	}
	if f.Travel(t.Map, "") && !s.Seen(t.ID) && s.Clock() < t.To && s.Story(t.Map) == t {
		f.fail("the scene %s does not begin", t.ID)
	}
}

// dusk waits for the evening scenes.
func (f *Farmer) dusk() {
	s := f.G.S
	if s.Wife != nil || s.Fiancee != "" || f.Girl == "" || f.G.W.Me.Map != "nong_trai" {
		return
	}
	p := f.G.DB.People[f.Girl]
	if t := s.Next(p); t != nil && t.From > s.Clock() && t.From < 19*60 && s.Count["chuyen:"+p.ID] != s.Day+1 {
		for s.Clock() < t.From+5 && f.G.Look().Screen == "play" && f.G.W.Me.Map == "nong_trai" {
			f.Wait(40)
		}
		f.Hush(nil)
	}
	f.attend(p)
}

// present finds something in the bag for a person and brings it to the hand; "" = nothing fit.
func (f *Farmer) present(p *data.Person) string {
	s := f.G.S
	best, value := "", 0
	for _, b := range s.Bag {
		it := f.G.DB.Items[b.ID]
		if b.N == 0 || it.Gear() || slices.Contains(p.Hates, b.ID) || it.Kind == "ky_vat" {
			continue
		}
		v := map[string]int{"hoa": 4, "mon": 4, "qua": 3, "nong_san": 2, "hai": 2}[it.Kind]
		if v > 0 && it.Heal < 0 {
			v = 0
		}
		if slices.Contains(p.Likes, b.ID) {
			v = 9
		}
		if v > value {
			best, value = b.ID, v
		}
	}
	if best == "" {
		return ""
	}
	return f.toHand(best)
}

// toHand puts a thing from deep in the bag among the first eight.
func (f *Farmer) toHand(id string) string {
	i := slices.IndexFunc(f.G.S.Bag, func(b sim.Stack) bool { return b.ID == id && b.N > 0 })
	if i < 0 {
		return ""
	}
	if i > 7 { // no tool may leave the first eight for it
		to := 7
		for j := range 8 {
			if b := f.G.S.Bag[j]; b.N == 0 || !f.G.DB.Items[b.ID].Gear() {
				to = j
			}
		}
		f.bring(i, to)
	}
	return id
}

// spouse says a word to the wife, wherever about the house she is.
func (f *Farmer) spouse() {
	g := f.G
	if w := g.S.Wife; w != nil && w.Gone == 0 && !g.S.Rel(w.ID).Talked {
		if a := g.W.ByID[w.ID]; !a.Away && a.Map == g.W.Me.Map {
			f.Greet(w.ID)
		}
	}
}

// home is morning and evening in the house: a word to everybody, a present when the day calls for one.
func (f *Farmer) home() {
	g := f.G
	s := g.S
	if s.Wife == nil && len(s.Kids) == 0 {
		return
	}
	if w := s.Wife; w != nil && w.Gone > 0 && s.Clock() > 9*60 { // to her people, with a good word
		if a := g.W.ByID[w.ID]; !a.Away && f.Travel(a.Map, "") && f.Greet(w.ID) && w.Gone > 0 {
			f.fail("%s cannot be won back", w.ID)
		}
	}
	if !f.Travel(s.House(), "") {
		return
	}
	f.Hush(nil)
	if w := s.Wife; w != nil {
		p := g.DB.People[w.ID]
		if s.AtHome() && !s.Rel(w.ID).Gifted && (s.Birthday(p) || s.Anniversary() > 0 || s.Day%5 == 0) && f.present(p) != "" && f.Approach(w.ID) {
			f.Press(scene.BAlt)
			f.Hush(nil)
		}
		f.spouse()
	}
	for i := range s.Kids {
		if a := g.W.ByID[s.KidPerson(i).ID]; a != nil {
			f.Greet(a.P.ID)
		}
	}
}

// board takes what he can do at once, and parcels.
func (f *Farmer) board() {
	g := f.G
	s := g.S
	if len(s.Board) == 0 || !f.Travel("lang_giua", "bang_tin") {
		return
	}
	f.Press(scene.BOk)
	if g.Look().Screen == "talk" { // somebody stands before it and wants something himself
		f.Hush(nil)
		return
	}
	if g.Look().Screen != "notices" {
		f.fail("the board does not open")
		return
	}
	for i := 0; i < len(s.Board); {
		q := g.DB.Favour[s.Board[i].ID]
		if q.To == "" && s.Brought(q.Item) < q.N && s.Day%8 != 1 || len(s.Taken) >= sim.Carried || q.To != "" && s.Room("goi_do", 0) == 0 {
			i++
			continue
		}
		n := len(s.Board)
		f.point(i, 2)
		f.Press(scene.BOk)
		if len(s.Board) == n {
			f.fail("%s cannot be promised", q.ID)
			i++
		}
	}
	f.Press(scene.BBack)
}

// deliver finishes what has been promised.
func (f *Farmer) deliver() {
	g := f.G
	s := g.S
	for _, a := range slices.Clone(s.Taken) {
		q := g.DB.Favour[a.ID]
		who := q.To
		if who == "" {
			who = q.Who
		}
		b := g.W.ByID[who]
		if k, _ := s.Owed(who); k != a || b.Away || s.Clock() < 8*60 && !g.W.Maps[b.Map].Outdoor || s.Clock() > 15*60 || !f.Travel(b.Map, "") {
			continue
		}
		if f.Greet(who) && slices.Contains(s.Taken, a) {
			f.fail("%s is not settled", q.ID)
		}
	}
}

// give carries timber, stone and money to the works of the village, one after the other.
func (f *Farmer) give() {
	g := f.G
	s := g.S
	if s.Public != nil {
		return
	}
	for _, p := range s.Works() {
		if s.Stands(p.ID) {
			continue
		}
		first := false // ten logs, and the village begins to give too
		if s.Money < s.Lacks(p, "tien")+9000 || s.Stock("go") < s.Lacks(p, "go") || s.Stock("da") < s.Lacks(p, "da") {
			if first = !s.Begun(p) && s.Stock("go") >= 30; !first {
				return
			}
		}
		at := map[string][2]string{"cau": {"xom_nghe", "cau_gay"}, "dinh": {"lang_giua", "nha_khach"}, "ben": {"ben_thuyen", "ra_dao"}, "cho": {"lang_giua", "bai_cho"}}[p.ID]
		if !f.Travel(at[0], at[1]) {
			return
		}
		f.Press(scene.BOk)
		if g.Look().Screen != "giving" {
			f.fail("nobody takes anything for %s", p.ID)
			return
		}
		if first {
			f.Press(scene.BOk)
			f.Press(scene.BBack)
			if !s.Begun(p) {
				f.fail("%s does not take ten logs", p.ID)
			}
			return
		}
		f.Press(scene.BRight)
		f.Press(scene.BRight)
		for range 3 {
			f.Press(scene.BOk)
			if g.Look().Screen != "giving" {
				break
			}
			f.Press(scene.BDown)
		}
		f.Hush(nil)
		if s.Public == nil {
			f.fail("%s has everything and does not begin", p.ID)
			f.Press(scene.BBack)
		}
		return
	}
}

// hire: a present on the dish at the tree, then three of the little folk for a week.
func (f *Farmer) hire() {
	g := f.G
	s := g.S
	if s.Day < 30 || s.Season() == 3 || s.Day%8 != 6 || s.Money < 6000 || len(s.Crew) > 0 {
		return
	}
	if s.Count["quen_ti_hon"] == 0 {
		if id := f.present(g.DB.People["do_"]); id == "" || !f.Travel("rung", "nha_ti_hon") || !f.Hold(id) {
			return
		}
		f.Lean(scene.BUp, 40)
		f.Hush(func([]string) int { return 0 })
		if s.Count["quen_ti_hon"] == 0 {
			f.fail("the little folk do not open")
			return
		}
	}
	if !f.Travel("nha_ti_hon", "") {
		return
	}
	for i, id := range []string{"thoc", "ke", "me"} {
		if s.Rel(id).Met || f.Greet(id) {
			if f.Approach(id) {
				f.Press(scene.BOk)
				f.Hush(func(p []string) int {
					switch len(p) {
					case 2:
						return 0
					default:
						if strings.Contains(p[0], "ngày") {
							return 2
						}
						return i
					}
				})
			}
			if s.Working(id) == nil {
				f.fail("%s cannot be hired", id)
			}
		}
	}
}

// market looks at what the neighbours have brought, then sells for as long as people come.
func (f *Farmer) market() {
	g := f.G
	s := g.S
	from, to := s.MarketHours()
	if !g.W.Market() || s.Count["cho_ngay"] == s.Day+1 || s.Clock() > to-120 || !f.Travel("lang_giua", "sap_minh") {
		return
	}
	for i := 0; i < 1200 && s.Clock() < from+5; i++ { // by lamplight he may be hours early
		f.Wait(30)
		f.Hush(nil)
	}
	if s.Day/7%2 == 0 {
		f.stands()
	}
	if !f.Travel("lang_giua", "sap_minh") {
		return
	}
	for try := 0; try < 3 && s.Count["cho_ngay"] != s.Day+1; try++ { // somebody may step in between, and needs a moment to pass
		f.Wait(60 * min(try, 1))
		f.Press(scene.BOk)
		f.Hush(func(p []string) int { return 0 })
		f.Quiet()
	}
	if s.Count["cho_ngay"] != s.Day+1 {
		if g.S.Clock() < to-60 && f.wares() {
			f.fail("the stand does not open")
		}
		return
	}
	n, asked, sold := 0, 0, s.Count["ban_cho"]
	had, worth := s.Money, f.worth()
	for ; n < 20000 && g.Look().Screen != "play"; n++ {
		if g.Look().Screen == "talk" {
			f.Hush(func(p []string) int {
				asked++
				switch {
				case len(p) == 5: // four prices, or four dishes
					return 1 + s.Day/7%2
				case len(p) == 3 && strings.Contains(p[0], "xu ("): // two fair prices
					return 1
				case strings.HasPrefix(p[0], "Bán, lấy"): // a child with its own money
					return s.Day / 7 % 2
				case len(p) == 3:
					return s.Day / 7 % 3
				}
				return 0
			})
			continue
		}
		f.do(scene.Input{})
	}
	if n == 20000 {
		f.fail("the market does not end")
	}
	f.Quiet()
	f.Hush(nil)
	if s.Count["ban_cho"] == sold && asked > 5 { // two or three may well find it too dear
		f.fail("nothing sold on a market day")
	}
	f.Stall[0]++
	f.Stall[1] += s.Money - had
	f.Stall[2] += worth - f.worth()
}

// worth is what the bin would pay for all there is in the bag.
func (f *Farmer) worth() (n int) {
	for _, b := range f.G.S.Bag {
		if b.N > 0 {
			n += b.N * f.G.S.Price(b.ID, b.Q)
		}
	}
	return n
}

// wares tells whether there is anything in the bag to lay out.
func (f *Farmer) wares() bool {
	return slices.ContainsFunc(f.G.S.Bag, func(b sim.Stack) bool {
		return b.N > 0 && f.G.DB.TradeOf(b.ID) != "" && f.G.S.Price(b.ID, b.Q) >= 20
	})
}

// stands goes from one neighbour's stand to the next: a word, then his goods or whatever else he does there.
func (f *Farmer) stands() {
	g := f.G
	for _, b := range slices.Clone(g.W.Booths) {
		a := g.W.ByID[b.Who]
		if a == nil || g.W.AtStand(a) == nil || g.S.StandOf(b.Who) == nil || !f.Approach(b.Who) {
			continue
		}
		f.Press(scene.BOk)
		f.Hush(func(p []string) int { return 0 })
		if g.Look().Screen != "shop" {
			continue
		}
		if id := g.Look().Picks[0]; g.S.Money > 3000 && g.S.Room(id, 0) > 0 {
			f.buy(id)
		}
		for i := 0; i < 5 && g.Look().Screen == "shop"; i++ {
			f.Press(scene.BBack)
		}
		f.Hush(nil)
		if g.Look().Screen != "play" {
			f.fail("the stand of %s does not let him go", b.Who)
		}
	}
}

// gig does the job of the season for a day.
func (f *Farmer) gig() {
	g := f.G
	s := g.S
	boss := [4]string{"ba_bup", "chu_luoi", "bac_nho", "ong_thuan"}[s.Season()]
	if a := g.W.ByID[boss]; s.Date() < 8 || s.Date() > 22 || s.Stam < 50 || s.Clock() < 8*60 || s.Clock() > 15*60 || s.Feast() != nil || a.Away || !s.Rel(boss).Met || !f.Travel(a.Map, "") || !f.Approach(boss) {
		return
	}
	for i := 0; i < 3 && g.Look().Screen != "catch" && f.Approach(boss); i++ { // he may have other things to say first
		f.Press(scene.BOk)
		f.Hush(func([]string) int { return 0 })
		f.Quiet()
	}
	if g.Look().Screen != "catch" {
		f.fail("no work from %s", boss)
		for i := 0; i < 5 && g.Look().Screen != "play"; i++ {
			f.Press(scene.BBack)
		}
		return
	}
	for n := 0; n < 4000 && g.Look().Screen == "catch"; n++ {
		q := g.Look()
		switch {
		case q.Ready:
			f.Press(scene.BOk)
		case q.Aim < q.Me-5:
			f.do(scene.Input{Held: scene.BLeft})
		case q.Aim > q.Me+5:
			f.do(scene.Input{Held: scene.BRight})
		default:
			f.do(scene.Input{})
		}
	}
	f.Hush(nil)
}

// spring lets a present into the water, or the betel tray.
func (f *Farmer) spring() {
	g := f.G
	s := g.S
	if s.Rel("nang_nguon").Gifted || s.Wife != nil && s.Wife.ID == "nang_nguon" {
		return
	}
	id := f.toHand("coi_trau")
	if id == "" {
		id = f.present(g.DB.People["nang_nguon"])
	}
	if id == "" || !f.Travel("rung", "suoi") || !f.Hold(id) || g.W.Someone(17) != nil {
		return
	}
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	if !s.Rel("nang_nguon").Gifted && id != "coi_trau" {
		f.fail("the spring takes no %s", id)
	}
}

// abroad visits what has been opened: across the bridge, the guest house, and the island by boat.
func (f *Farmer) abroad() {
	g := f.G
	s := g.S
	if s.Stands("cau") && f.Travel("bai_dau", "") {
		f.visit(4)
	}
	if s.Stands("dinh") && s.Clock() < 19*60 && f.Travel("nha_khach", "") {
		f.visit(3)
	}
	if !s.Stands("ben") || s.Wet() || s.Clock() > 15*60 || !f.Travel("ben_thuyen", "ra_dao") {
		return
	}
	f.Press(scene.BOk)
	f.Quiet()
	f.Hush(nil)
	if g.W.Me.Map != "dao_dua" {
		f.fail("the boat does not leave")
		return
	}
	f.visit(2)
	if f.Travel("hai_dang", "") {
		f.visit(2)
	}
	if !f.Travel("dao_dua", "ben") {
		return
	}
	f.Press(scene.BOk)
	f.Quiet()
	f.Hush(nil)
	if g.W.Me.Map != "ben_thuyen" {
		f.fail("the boat does not come back")
	}
}
