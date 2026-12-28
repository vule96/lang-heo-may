package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// The market beyond one's own stand: customers with a story, neighbours who sell, what people say in the days before, the
// name over the gate. All the words are in data/cho and data/loi_thoai/cho_phien.txt.

// ---------------------------------------------------------------- customers with a story

// visit is one step of the story of a customer.
func (q *stall) visit(g *Game, t *data.Regular) {
	s, v := g.S, g.S.Step(t)
	if t.Game == "nho_mon" {
		q.taste(g, t)
		return
	}
	p := g.DB.People[v.Who]
	over := func(further bool) {
		end := q.leave(g)
		if !further {
			s.Visited(t, false)
			end()
			return
		}
		s.Rel(p.ID).Met = true
		last := v.Diary != ""
		s.Visited(t, true)
		g.gifts(v.Gift)
		if last {
			g.Snd.Play("vang")
		}
		if v.After != "" {
			g.Tell(v.After, end)
			return
		}
		end()
	}
	talks := slices.Contains(v.Want, "-")
	st, ok := g.wanted(v.Want, q.r)
	what := g.wantName(v.Want)
	if ok {
		what = data.Lower(g.itemOf(st).Name)
	}
	if !ok && !talks {
		g.Say(p, v.Ask.Mood, mon(v.Ask.Text, what), func() { g.Say(p, v.Sorry.Mood, mon(v.Sorry.Text, what), func() { over(false) }) })
		return
	}
	thanks := func() { g.Say(p, v.Got.Mood, mon(v.Got.Text, what), func() { over(true) }) }
	deal := func(text data.Line, times float64) { // the last word before the coins
		if talks {
			g.Say(p, text.Mood, mon(text.Text, what), thanks)
			return
		}
		xu := 0
		yes, no := "Đổi", "Thôi, giữ lại"
		if v.Pay > 0 {
			xu = round5(int(float64(s.Price(st.ID, st.Q)) * v.Pay * times))
			yes, no = fmt.Sprintf("Bán: %s xu", Xu(xu)), "Món này không bán"
		}
		g.Ask(p, text.Mood, mon(text.Text, what), []string{yes, no}, func(i int) {
			if i != 0 {
				g.Say(p, v.Sorry.Mood, mon(v.Sorry.Text, what), func() { over(false) })
				return
			}
			q.sell(g, st, 1, xu)
			thanks()
		})
	}
	if len(v.Picks) == 0 {
		deal(v.Ask, 1)
		return
	}
	var o []string
	for _, r := range v.Picks {
		o = append(o, r.Text)
	}
	g.Ask(p, v.Ask.Mood, mon(v.Ask.Text, what), o, func(i int) { deal(v.Picks[i].Line, v.Picks[i].Pay) })
}

// wanted finds what somebody asks for on the counter; "re" is the poorest thing there.
func (g *Game) wanted(want []string, r *rand.Rand) (st sim.Stack, ok bool) {
	var l []sim.Stack
	for _, w := range g.wares() {
		if g.DB.Wanted(want, w.ID) {
			l = append(l, w)
		}
	}
	for _, id := range want { // a single cheap thing does not have to be worth twenty coins
		if i := g.DB.Items[id]; i != nil && len(l) == 0 {
			for _, b := range g.S.Bag {
				if b.ID == id && b.N > 0 {
					l = append(l, b)
				}
			}
		}
	}
	if len(l) == 0 {
		return st, false
	}
	if slices.Contains(want, "re") {
		slices.SortStableFunc(l, func(a, b sim.Stack) int { return a.Q*10000 + g.S.Price(a.ID, a.Q) - b.Q*10000 - g.S.Price(b.ID, b.Q) })
		return l[0], l[0].Q < 2 // only fine goods: nothing for him
	}
	return l[r.IntN(len(l))], true
}

// wantName is what to call it when there is none.
func (g *Game) wantName(want []string) string {
	w := want[0]
	if i := g.DB.Items[w]; i != nil {
		return data.Lower(i.Name)
	}
	if t := g.DB.Trade(strings.TrimPrefix(w, "#")); t != nil {
		return t.Name
	}
	return "món gì đó"
}

// gifts are small things handed over the counter.
func (g *Game) gifts(l []data.Give) {
	for _, q := range l {
		if i := g.DB.Items[q.ID]; i != nil && i.Kind == "ky_vat" {
			g.keepsake(q.ID)
		} else {
			g.Snd.Play("qua")
			g.prize([]data.Give{q})
		}
	}
}

// ---- the man who looks for a dish of his childhood: another one on every farm

// traits are what one can say about a dish, first when it is so, then when it is not.
var traits = []struct {
	id, yes, no string
	is          func(g *Game, d *data.Dish) bool
}{
	{"nuoc", "trong bát có con gì sống dưới nước", "không có con gì dưới nước hết", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return i.Kind == "ca" || i.ID == "vo_so" || i.ID == "nuoc_mam" }) || slices.ContainsFunc(d.Order, func(k string) bool { return k == "@ca" || k == "@tom" || k == "@cua" || k == "@muc" })
	}},
	{"com", "ăn no vì có gạo, có bột", "không có hạt gạo hạt bột nào", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return i.ID == "gao" || i.ID == "bot" || i.ID == "bun" || i.ID == "lua_nep" })
	}},
	{"ngot", "ăn vào thấy ngọt", "không ngọt chút nào", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return i.ID == "duong" || strings.HasPrefix(i.ID, "mat_") })
	}},
	{"trung", "có quả trứng trong đó", "không có trứng", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return strings.HasPrefix(i.ID, "trung") }) || slices.Contains(d.Order, "@trung")
	}},
	{"dau", "nghe tiếng mỡ xèo xèo", "không nghe tiếng mỡ xèo", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return i.ID == "dau_an" }) || slices.Contains(d.Tools, "chao")
	}},
	{"noi", "má ngồi canh cái nồi cả buổi", "nhà hồi đó không cần nồi cho món này", func(g *Game, d *data.Dish) bool { return slices.Contains(d.Tools, "noi") }},
	{"cay", "ăn xong nóng ran cả người", "ăn xong không thấy cay", func(g *Game, d *data.Dish) bool {
		return g.holds(d, func(i *data.Item) bool { return i.ID == "ot" || i.ID == "gung" || i.ID == "hanh_tim" })
	}},
}

func (g *Game) holds(d *data.Dish, is func(*data.Item) bool) bool {
	return slices.ContainsFunc(d.Order, func(k string) bool { i := g.DB.Items[k]; return i != nil && is(i) })
}

// childhood is the dish he looks for: one the player could already cook when they first met.
func (g *Game) childhood() *data.Dish {
	s := g.S
	if k := s.Count["vi_mon"]; k > 0 {
		return g.DB.Dishes[k-1]
	}
	var l []int
	for i, d := range g.DB.Dishes {
		if s.Knows(d.ID) && d.ID != "mon_hong" && d.Price >= 40 {
			l = append(l, i)
		}
	}
	if len(l) == 0 {
		return nil
	}
	k := l[int(s.Seed%uint64(len(l)))]
	s.Count["vi_mon"] = k + 1
	t := int(s.Seed / 7 % uint64(len(traits)))
	s.Count["vi_nho:"+traits[t].id] = 1
	return g.DB.Dishes[k]
}

// recall is what he remembers about it so far.
func (g *Game) recall(d *data.Dish) string {
	var o []string
	for _, t := range traits {
		if g.S.Count["vi_nho:"+t.id] > 0 {
			o = append(o, map[bool]string{true: t.yes, false: t.no}[t.is(g, d)])
		}
	}
	return strings.Join(o, "; ")
}

func (q *stall) taste(g *Game, t *data.Regular) {
	s, p, leave := g.S, q.at.p, q.leave(g)
	v := s.Step(t)
	s.Bazaar.Done = append(s.Bazaar.Done, t.ID)
	s.Count["khach_ngay:"+t.ID] = s.Day + 1
	var l []sim.Stack
	for _, w := range g.wares() {
		if g.DB.Dish[w.ID] != nil && len(l) < 4 && !slices.ContainsFunc(l, func(o sim.Stack) bool { return o.ID == w.ID }) {
			l = append(l, w)
		}
	}
	want := g.childhood()
	if want == nil || len(l) == 0 {
		dau := "một chút khói bếp"
		if want != nil {
			dau = g.recall(want)
		}
		g.Say(p, v.Ask.Mood, strings.ReplaceAll(v.Ask.Text, "{dau}", dau), func() { g.Say(p, v.Sorry.Mood, v.Sorry.Text, leave) })
		return
	}
	s.Rel(p.ID).Met = true
	var o []string
	for _, w := range l {
		o = append(o, fmt.Sprintf("%s: %s xu", g.itemOf(w).Name, Xu(round5(int(float64(s.Price(w.ID, w.Q))*v.Pay)))))
	}
	g.Ask(p, v.Ask.Mood, strings.ReplaceAll(v.Ask.Text, "{dau}", g.recall(want)), append(o, "Hôm nay không có món nào hợp"), func(i int) {
		if i >= len(l) {
			g.Say(p, v.Sorry.Mood, v.Sorry.Text, leave)
			return
		}
		w := l[i]
		d := g.DB.Dish[w.ID]
		q.sell(g, w, 1, round5(int(float64(s.Price(w.ID, w.Q))*v.Pay)))
		if d == want { // that is the end of his search
			fin := t.Steps[len(t.Steps)-1]
			name := data.Lower(d.Name)
			s.Count["khach_quen:"+t.ID] = len(t.Steps) - 1
			g.Snd.Play("vang")
			g.Say(p, fin.Ask.Mood, mon(fin.Ask.Text, name), func() {
				g.Say(p, fin.Got.Mood, mon(fin.Got.Text, name), func() {
					g.gifts(fin.Gift)
					s.Count["khach_quen:"+t.ID]++
					s.Count["quen_xong:"+t.ID] = s.Day + 1
					s.Write("khach_quen."+t.ID, fin.Diary)
					g.Tell(fin.After, leave)
				})
			})
			return
		}
		word := "Ngon. Mà không phải. Lạ thật, giống tới từng chút, chỉ là… không phải."
		for _, k := range traits {
			if a, b := k.is(g, d), k.is(g, want); a != b {
				s.Count["vi_nho:"+k.id] = 1
				word = fmt.Sprintf("Ngon. Mà không phải. Món cậu nấu thì %s. Còn món má tôi thì tôi nhớ ra rồi: %s.", map[bool]string{true: k.yes, false: k.no}[a], map[bool]string{true: k.yes, false: k.no}[b])
				break
			}
		}
		s.Count["khach_quen:"+t.ID] = 1
		g.Say(p, "ngac", word, func() { g.Say(p, v.Got.Mood, v.Got.Text, leave) })
	})
}

// ---------------------------------------------------------------- before and around the market

// hearsay is what somebody has to say about the next market, once: who will need something, who will come with a stand, what
// the day will be like.
func (g *Game) hearsay(p *data.Person) (o data.Line, ok bool) {
	s := g.S
	b := s.Bazaar
	pick := func(l []data.Line) bool {
		for _, t := range l {
			if t.Tags[0] == p.ID && !g.saidLately(p.ID, t.Text) {
				g.said = append(g.said, p.ID+t.Text)
				o, ok = t, true
				return true
			}
		}
		return false
	}
	for _, v := range s.Boats { // somebody nobody knows is on his way here
		if l := s.From(v); v.Day-s.Day <= 3 && s.Count["ghe:"+l.ID] == 0 && pick(l.Talk) {
			return o, true
		}
	}
	if l, ok := g.lookout(p); ok {
		return l, true
	}
	if b == nil {
		return o, false
	}
	if s.Market() && p.Kind == "" {
		if from, to := s.MarketHours(); g.W.Me.Map == "lang_giua" && s.Clock() >= from && s.Clock() < to {
			if t := g.DB.Trade(s.Sign); t != nil && pick(t.Talk) {
				return o, true
			}
			if p.Guest && s.Trading(p.ID) == "" && p.ID != "lai_xa" {
				return data.Line{Text: g.pickText("*cho_dung_" + ageOf(p))}, true
			}
		}
	}
	if b.Day == s.Day && s.Clock() >= 12*60 {
		return o, false
	}
	for _, a := range g.DB.Airs {
		if a.ID == b.Air && b.Day-s.Day <= 3 && pick(a.Talk) {
			return o, true
		}
	}
	for _, id := range b.Stands {
		if s.Count["sap:"+id] == 0 && pick(s.StandOf(id).Talk) {
			return o, true
		}
	}
	for _, n := range s.Needed() {
		if n.Who != p.ID && pick(n.Talk) {
			s.Count["nghe:"+n.ID] = s.Day + 1
			return o, true
		}
	}
	return o, false
}

// marketNews is what the notice board and the television say about the next market.
func (g *Game) marketNews() string {
	s := g.S
	b := s.Bazaar
	name, where := "Chợ phiên", "ở sân đình"
	if t := g.DB.Trade(s.Sign); t != nil {
		name = t.Market
	}
	if s.Widened() {
		where = "ngoài bãi chợ"
	}
	if b != nil {
		for _, a := range g.DB.Airs {
			if a.ID == b.Air && a.News != "" && a.Knob("khuya", 0) == 0 {
				return a.News
			}
		}
	}
	return name + " sáng thứ Bảy " + where + ", từ bảy giờ tới trưa. Ai có hàng thì bày ra bán."
}

// marketday greets whoever comes to the market: with its name, and with what is special about this one.
func (g *Game) marketday() bool {
	s := g.S
	from, to := s.MarketHours()
	if s.Market() && g.W.Me.Map == "lang_giua" && s.Reached("ban_may") == 4 && s.Season() != 3 && s.Clock() >= from && s.Clock() < to && !s.Late() {
		s.Count["canh:cuoi_xuong"] = s.Day + 1
		g.CutWith("cuoi_xuong", map[string]string{}, func() { g.Fade(func() { g.W.Shift() }) })
		return true
	}
	if !s.Market() || g.W.Me.Map != "lang_giua" || s.Count["di_cho"] == s.Day+1 || s.Clock() < from || s.Clock() >= to || s.Late() {
		return false
	}
	s.Count["di_cho"] = s.Day + 1
	name := "Chợ phiên"
	first := s.Sign == ""
	t := s.Rename()
	if q := g.DB.Trade(s.Sign); q != nil {
		name = q.Market
	}
	a := s.Air()
	g.Banner(name)
	if a != nil {
		g.under = a.Name
	}
	g.Snd.Play("chuong")
	var l []func(func())
	say := func(id string, q data.Line) {
		if p := g.DB.People[id]; s.Lives(p) && s.Rel(id).Met {
			l = append(l, func(next func()) { g.Say(p, q.Mood, q.Text, next) })
		}
	}
	if t != nil && first {
		say("ong_thuan", t.Why)
	} else if t != nil {
		say("co_lim", t.Turn)
	}
	if a != nil {
		for _, q := range a.Open {
			say(q.Tags[0], q)
		}
	}
	var run func(int)
	run = func(i int) {
		if i < len(l) {
			l[i](func() { run(i + 1) })
		}
	}
	run(0)
	return len(l) > 0
}

// crowded: once he has sold well for some weeks there is no room left in the square, and the village head has an idea.
func (g *Game) crowded(sold int) {
	s := g.S
	if s.Widened() || s.Seen("cho_chat") || s.Count["ban_cho"] < 4 || sold < 5 || s.Public != nil {
		return
	}
	s.Count["canh:cho_chat"] = s.Day + 1
	g.CutWith("cho_chat", map[string]string{}, func() { g.Fade(func() { g.W.Shift() }) })
}

// shareOut: after a bad morning the sellers give each other what is left.
func (g *Game) shareOut(a *data.Air, then func()) {
	if a.Knob("e", 0) > 0 {
		l := g.DB.Shops["co_sim"].Groups[0].Goods
		g.Snd.Play("qua")
		g.prize([]data.Give{{ID: l[g.S.Day%len(l)], N: 1}})
	}
	then()
}

// ---- the market nobody has announced

// carrying: whoever is still out of doors that night hears them go by.
func (g *Game) carrying() bool {
	s := g.S
	if s.Clock() < sim.NightFrom-40 || !s.Tonight() || s.Count["nghe_ganh"] == s.Day+1 || !g.W.Maps[g.W.Me.Map].Outdoor || g.W.Me.Map == "lang_giua" {
		return false
	}
	s.Count["nghe_ganh"] = s.Day + 1
	g.Tell(g.pickText("*ganh_gan"), nil)
	return true
}

// shades are the people one sees between the stands at that hour, till one comes nearer.
func (g *Game) shades() (l []*world.Actor) {
	p := g.DB.People["nguoi_khuya"]
	m := g.W.Maps["lang_giua"]
	for i, b := range g.W.Booths {
		if b.Spot == "sap_minh" || b.Mat {
			continue
		}
		for k, q := range [2]world.Spot{b.At, {X: float64(b.X + 12 - i%3*12), Y: float64(b.Y) + 17, Dir: world.Up}} {
			if (k == 0 || i%2 == 0) && m.Free(q.X, q.Y) {
				a := &world.Actor{P: p, Body: world.Body{Map: "lang_giua", X: q.X, Y: q.Y, Dir: q.Dir}}
				a.Goal.Spot = "suong"
				l = append(l, a)
			}
		}
	}
	return l
}

// wisps is the mist that comes with them.
func (g *Game) wisps() {
	v := g.View
	v.Shade(0, 0, v.W, v.H, gfx.RGB(0xb8c8ec), 26)
	for i := range 9 {
		t := float64(g.T)/260 + float64(i)*2.3
		x, y := (i*97+g.T/(5+i%3))%(v.W+240)-120, v.H*(i+1)/10+int(6*math.Sin(t))
		v.Oval(x, y, 70+i%4*16, 7+i%3*3, gfx.RGB(0xdce6fa), 20)
	}
}

// midnightOver: they are gone from one moment to the next.
func (g *Game) midnightOver(sold int) {
	g.Tell("Quay đi cất cái đòn gánh, quay lại thì chợ vắng hoe. Không hàng, không người. Chỉ có sương.", func() {
		if sold > 0 {
			g.S.Morn = append(g.S.Morn, "la_kho")
			g.S.Count["la_kho_sang"] = g.S.Day + 1
		}
	})
}

// ---------------------------------------------------------------- the neighbours' stands

// standing is the talk with somebody who sells at the market. False = he has only come to look.
func (g *Game) standing(a *world.Actor, end func()) bool {
	s, p := g.S, a.P
	t := s.StandOf(p.ID)
	if t == nil || g.W.AtStand(a) == nil {
		return false
	}
	greet := func(then func()) {
		if k := "sap:" + p.ID; s.Count[k] == 0 { // why he stands here
			s.Count[k] = s.Day + 1
			s.Greet(p)
			g.Say(p, t.First.Mood, t.First.Text, then)
			return
		}
		then()
	}
	hi := t.Shop.Hello[(s.Day/7+s.Count["talk"])%len(t.Shop.Hello)]
	talk := func() {
		s.Greet(p)
		if l, ok := g.hearsay(p); ok {
			g.Say(p, l.Mood, l.Text, end)
			return
		}
		l := t.Lines[(s.Count["sap_noi:"+p.ID])%len(t.Lines)]
		s.Count["sap_noi:"+p.ID]++
		g.Say(p, l.Mood, l.Text, end)
	}
	first := map[string]string{"": "Cho xem hàng", "thu": "Mua một lá thư: 15 xu", "toc": "Cạo mặt nghe chuyện: 20 xu", "ve": "Vẽ một bức: 50 xu"}[t.Job]
	greet(func() {
		g.Ask(p, "", hi, []string{first, "Nói chuyện chút", "Để sau"}, func(i int) {
			switch {
			case i == 0 && t.Job == "":
				s.Greet(p)
				g.Snd.Play("mo")
				sh := *t.Shop
				sh.Groups = slices.Clone(sh.Groups)
				sh.Groups[0].Goods = s.Wares(t)
				g.Push(newShop(g, &sh, p, end))
			case i == 0:
				s.Greet(p)
				g.service(p, t.Job, end)
			case i == 1:
				talk()
			default:
				end()
			}
		})
	})
	return true
}

// service is what one can have at a stand that sells no goods.
func (g *Game) service(p *data.Person, job string, end func()) {
	s := g.S
	fee := map[string]int{"thu": 15, "toc": 20, "ve": 50}[job]
	if s.Money < fee {
		g.Say(p, "", "{Ban} đếm lại coi, hình như chưa đủ. {Toi} đợi được.", end)
		return
	}
	pay := func() {
		s.Money -= fee
		g.Snd.Play("tien")
	}
	switch job {
	case "thu":
		for _, t := range g.DB.Strays {
			if k := "thu_cu:" + t.No; s.Count[k] == 0 && s.Fits(t.When...) {
				s.Count[k] = s.Day + 1
				pay()
				if t.Mark != "" {
					s.Count[t.Mark] = s.Day + 1
				}
				g.Snd.Play("giay")
				g.Tell(t.Text, func() {
					if t.Back {
						s.Money += fee
					}
					if t.Diary != "" {
						s.Write("thu_cu."+t.No, t.Diary)
					}
					g.Say(p, "", t.Word, end)
				})
				return
			}
		}
		g.Say(p, "", "Hết rồi cháu. Thư trong thùng có người đọc hết. Chú đóng dấu lên cái thùng: “Đã giao”.", end)
	case "toc":
		pay()
		l := slices.DeleteFunc(s.Needed(), func(n *data.Need) bool { return s.Count["keo:"+n.ID] == s.Day+1 })
		if len(l) == 0 {
			g.Say(p, "", g.pickText("*keo_het"), end)
			return
		}
		n := l[0]
		s.Count["keo:"+n.ID] = s.Day + 1
		names := func(ids []string) string {
			var o []string
			for _, id := range ids[:min(3, len(ids))] {
				o = append(o, data.Lower(g.DB.Items[id].Name))
			}
			return strings.Join(o, " hay ")
		}
		key, said := "*keo_that", n.Want
		if n.Said != nil {
			key, said = "*keo_sai", n.Said
		}
		who := g.DB.People[n.Who].Name
		word := strings.NewReplacer("{ai}", who, "{Ai}", data.Upper(who), "{that}", names(n.Want), "{That}", data.Upper(names(n.Want))).Replace(mon(g.pickText(key), names(said)))
		g.Say(p, "cuoi", word, end)
	case "ve":
		pay()
		s.Tick(20)
		g.Snd.Play("giay")
		g.Tell(g.pickText("*chan_dung"), end)
	}
}

// evening tells whether the market is held by lamplight just now.
func (g *Game) evening() bool {
	from, to := g.S.MarketHours()
	return g.S.Market() && g.S.Air().Knob("dem", 0) > 0 && g.S.Clock() >= from-20 && g.S.Clock() < to
}

// ---------------------------------------------------------------- pictures

// boothFX lays the goods on the stands, own on that of the player, and paints the name on the board over the gate.
func (g *Game) boothFX(m *world.Map, cx, cy int, own []string, add func(int, func())) {
	if m.ID != "lang_giua" {
		return
	}
	s := g.S
	for i := range g.W.Booths {
		b := &g.W.Booths[i]
		p := g.W.ByID[b.Who]
		mine := b.Spot == "sap_minh"
		if !mine && (p == nil || g.W.AtStand(p) == nil) {
			continue
		}
		var l []string
		if t := s.StandOf(b.Who); mine {
			l = own
		} else if t != nil && t.Job == "" {
			l = s.Wares(t)
		} else if t != nil {
			l = map[string][]string{"thu": {"thu", "thu", "thu"}, "toc": {"keo_xen"}, "ve": {"tranh_hoa", "giay_khen"}}[t.Job]
		} else if s.Widened() { // the pictures of the three old stands have their goods painted on
			l = map[string][]string{"co_que": {"hat_cu_cai", "hat_ca_chua", "hat_bap", "hat_bi_do"}, "co_sim": {"mut_dau", "cu_cai_muoi", "banh_ran", "tra_hoa"}, "cua": {"ca_nuc", "muc_ong", "vo_so", "rong_bien"}}[b.Who]
		}
		x, y := b.X-cx, b.Y-cy
		add(b.Y+map[bool]int{false: 1, true: -8}[b.Mat], func() {
			for k, id := range l {
				ic := g.A.S("i/" + id)
				if it := g.DB.Items[id]; it != nil {
					ic = g.A.Item(it)
				}
				dx, dy := (2*k-len(l)+1)*13/2-ic.W/2, -28
				if b.Mat {
					dy = -20 + k%2*4
				}
				g.View.Draw(ic, x+dx, y+dy)
			}
		})
	}
	behind := g.W.Me.Map == m.ID && math.Abs(g.W.Me.X-world.Gate.X) < 52 && g.W.Me.Y < world.Gate.Y-4 && g.W.Me.Y > world.Gate.Y-82 // one looks through the board
	if t := g.DB.Trade(s.Sign); t != nil && s.Widened() && !behind {
		x, y := int(world.Gate.X)-cx, int(world.Gate.Y)-92-cy
		add(int(world.Gate.Y)+1, func() {
			g.View.Text(g.A.F, t.Market, x, y+41, gfx.Style{Col: gfx.RGB(0xffe9a8), Shadow: gfx.RGB(0x5a2420), Al: gfx.Center})
		})
	}
}
