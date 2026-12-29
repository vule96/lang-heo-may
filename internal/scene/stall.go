package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math/rand/v2"
	"slices"
	"strings"
)

// stall is a market day behind one's own stand: people come one by one, ask for something and haggle. What is different
// from one market to the next is in data/cho/phien.txt (sim.State.Air).
type stall struct {
	r     *rand.Rand
	who   []caller
	at    caller
	buyer *world.Actor
	stage int // 0 the next one comes, 1 talks, 2 leaves
	sold  int
	sum   int
	by    map[string]int // plain price of what has been sold, by kind of goods
	again map[string]int // how often the same thing has gone today: people get tired of it
	shown []sim.Stack    // what lies on the counter
	air   *data.Air
	cry   string // whom his cry has called: tre, lon, gia
	to    int    // when the market is over
}

// caller is somebody on his way to the stand, some with a reason.
type caller struct {
	p    *data.Person
	need *data.Need
	tale *data.Regular
	junk bool // wants the bad luck of an old shoe
}

// wares are the things in the bag that can be sold over a counter.
func (g *Game) wares() (o []sim.Stack) {
	for _, st := range g.S.Bag {
		if i := g.itemOf(st); st.N > 0 && !i.Gear() && i.Kind != "ky_vat" && i.Kind != "hat" && i.Kind != "vat_lieu" && i.Kind != "dat" && i.Kind != "qua_cho" && g.S.Price(st.ID, st.Q) >= 20 {
			o = append(o, st)
		}
	}
	return o
}

// junk finds something in the bag that only brings bad luck.
func (g *Game) junk() (sim.Stack, bool) {
	for _, st := range g.S.Bag {
		if st.N > 0 && g.itemOf(st).Kind == "rac" {
			return st, true
		}
	}
	return sim.Stack{}, false
}

func newStall(g *Game) *stall {
	s := g.S
	_, to := s.MarketHours()
	q := &stall{r: rand.New(rand.NewPCG(s.Seed+5, uint64(s.Day))), by: map[string]int{}, again: map[string]int{}, air: s.Air(), to: to}
	kids := q.air.Knob("nit", 0) > 0
	var l []*data.Person
	for _, p := range g.DB.Folk {
		if p.Kind == "" && !p.Guest && (p.Age > 7 && !kids || kids && p.Age < 15 && p.Age > 4) && s.Lives(p) && !s.Mine(p.ID) && g.W.ByID[p.ID].Hand == nil && s.Trading(p.ID) == "" {
			l = append(l, p)
		}
	}
	q.r.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
	if q.air.Knob("nom", 0) > 0 { // the neighbours over the fields come first
		var o []*data.Person
		for i := range g.DB.Nom {
			o = append(o, g.DB.Nom[(i+s.Day)%len(g.DB.Nom)])
		}
		l = append(o, l...)
	}
	n := (int(q.air.Knob("khach", sim.MarketBase)) + b2i(s.Widened())) * s.Pct("khach_cho") / 100
	if q.air.Knob("khuya", 0) > 0 {
		for range max(1, min(n-1, (to-10-s.Clock())/15-1)) { // the last one has to come before the night is over
			q.who = append(q.who, caller{p: g.DB.People["nguoi_khuya"]})
		}
		q.who = append(q.who, caller{p: g.DB.People["ong_khuya"], tale: g.DB.Regular("ong_khuya")})
		q.shown = g.wares()
		return q
	}
	in := func(c caller) { // with a reason, at some time of the day
		l = slices.DeleteFunc(l, func(p *data.Person) bool { return p == c.p })
		q.who = append(q.who, c)
	}
	for _, t := range s.Coming() {
		in(caller{p: g.DB.People[s.Step(t).Who], tale: t})
	}
	for _, d := range s.Needed() {
		in(caller{p: g.DB.People[d.Who], need: d})
	}
	_, bad := g.junk()
	for _, p := range l {
		if len(q.who) >= n {
			break
		}
		q.who = append(q.who, caller{p: p, junk: bad && q.air.Knob("may", 0) > 0 && len(q.who) < 5})
	}
	q.r.Shuffle(len(q.who), func(i, j int) { q.who[i], q.who[j] = q.who[j], q.who[i] })
	q.shown = g.wares()
	return q
}

// market starts the day at the stand.
func (g *Game) market() {
	s := g.S
	from, to := s.MarketHours()
	late := s.Late()
	switch m := s.Clock(); {
	case s.Count["cho_ngay"] == s.Day+1 && !late:
		g.Tell("Hàng dọn rồi. Thứ Bảy tuần sau lại có chợ.", nil)
	case m < from || m >= to-30:
		g.Tell(fmt.Sprintf("Chợ họp từ %s tới %s.", hour(from), hour(to)), nil)
	case len(g.wares()) == 0:
		g.Tell("Sạp trống cho ai cần thì dùng. Mà trong túi chẳng có gì bày ra được.", nil)
	default:
		ask := "Sạp trống, ai có hàng thì bày. Bán ở đây được giá hơn bỏ thùng, mà phải đứng tới trưa. Bày hàng trong túi ra?"
		switch a := s.Air(); {
		case late:
			ask = "Trước sạp có người đứng sẵn, nón kéo thấp, không nói gì. Bày hàng trong túi ra?"
		case a.Knob("dem", 0) > 0:
			ask = "Đèn thắp rồi, người đi dạo cũng đông. Bày hàng trong túi ra bán tới mười giờ?"
		case a.Knob("doi", 0) > 0:
			ask = "Hôm nay cả chợ đổi hàng lấy hàng, không ai dùng tiền. Bày hàng trong túi ra đổi?"
		case s.Widened():
			ask = "Lều của mình đây, ngay đầu lối vào. Bày hàng trong túi ra bán?"
		}
		g.Ask(nil, "", ask, []string{"Bày ra bán", "Thôi"}, func(i int) {
			if i != 0 {
				return
			}
			s.Count[map[bool]string{false: "cho_ngay", true: "cho_dem_ngay"}[late]] = s.Day + 1
			g.Fade(func() {
				q := g.W.Maps["lang_giua"].Places["dung_ban"]
				g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = q.X, q.Y, world.Down
				st := newStall(g)
				g.Push(st)
				if st.air.Knob("rao", 0) > 0 {
					st.shout(g)
				}
			})
		})
	}
}

// hour writes a time the way people say it.
func hour(m int) string {
	h, part := m/60, "sáng"
	switch {
	case h == 12:
		part = "trưa"
	case h > 12 && h < 18:
		h, part = h-12, "chiều"
	case h >= 18 && h < 24:
		h, part = h-12, "tối"
	case h >= 24:
		h, part = h-24, "khuya"
	}
	if m%60 != 0 {
		return fmt.Sprintf("%d giờ %d %s", h, m%60, part)
	}
	return fmt.Sprintf("%d giờ %s", h, part)
}

// shout: on the day of the crying contest he chooses his cry, and with it who listens.
func (q *stall) shout(g *Game) {
	var l []data.Line
	for _, age := range [3]string{"tre", "lon", "gia"} {
		var o []data.Line
		for _, t := range g.DB.Texts["*rao"] {
			if t.Tags[0] == age {
				o = append(o, t)
			}
		}
		l = append(l, o[q.r.IntN(len(o))])
	}
	g.Ask(g.DB.People["mo_"], "cuoi", "Rao đi em! Cả chợ đang chờ nghe nè!", []string{l[0].Text, l[1].Text, l[2].Text}, func(i int) {
		q.cry = l[i].Tags[0]
		g.Snd.Play("vo_tay")
		g.Cheer()
		slices.SortStableFunc(q.who, func(a, b caller) int { return b2i(ageOf(b.p) == q.cry) - b2i(ageOf(a.p) == q.cry) })
	})
}

func (q *stall) Covers() bool { return true }

func (q *stall) Update(g *Game) {
	if g.Busy() {
		return
	}
	post := g.W.Maps["lang_giua"].Places["khach_cho"]
	if b := q.buyer; b != nil && q.stage != 1 {
		to := post.X
		if q.stage == 2 {
			to = post.X - 120
		}
		if d := to - b.X; d > 1.5 || d < -1.5 {
			b.Go, b.Dir = true, world.Left
			if d > 0 {
				b.Dir = world.Right
			}
			b.X += max(-1.5, min(1.5, d))
			b.Walk += 1.5
			if g.hit(BOk) || g.In.Click { // no need to watch everybody walk
				b.X = to
			}
			return
		}
		b.Go = false
		if q.stage == 2 {
			q.buyer = nil
			return
		}
		b.Dir, q.stage = world.Up, 1
		q.serve(g)
		return
	}
	if q.stage == 1 {
		return
	}
	if g.hit(BBack) || len(q.who) == 0 || len(g.wares()) == 0 || g.S.Clock() >= q.to-10 {
		q.close(g)
		return
	}
	q.at, q.who = q.who[0], q.who[1:]
	q.buyer, q.stage = &world.Actor{P: q.at.p, Body: world.Body{Map: "lang_giua", X: post.X + 130, Y: post.Y, Dir: world.Left}}, 0
}

// leave ends the talk with a buyer.
func (q *stall) leave(g *Game) func() {
	return func() {
		q.stage = 2
		switch {
		case q.air.Knob("khuya", 0) > 0:
			g.S.Tick(15)
		case q.air.Knob("voi", 0) > 0:
			g.S.Tick(20)
		default:
			g.S.Tick(24)
		}
	}
}

// serve is the talk with whoever stands there.
func (q *stall) serve(g *Game) {
	switch a := q.air; {
	case q.at.tale != nil:
		q.visit(g, q.at.tale)
	case q.at.need != nil:
		q.needed(g, q.at.need)
	case a.Knob("khuya", 0) > 0:
		q.silent(g)
	case q.at.junk && q.unlucky(g):
	case a.Knob("doi", 0) > 0:
		q.barter(g)
	case a.Knob("nit", 0) > 0:
		q.child(g)
	default:
		q.haggle(g, nil, sim.Stack{})
	}
}

// mon puts the thing asked for into a sentence.
func mon(s, what string) string {
	return strings.NewReplacer("{mon}", what, "{Mon}", data.Upper(what)).Replace(s)
}

// say picks one of the sentences this day has for a moment, else one of the usual ones.
func (q *stall) say(g *Game, own []string, usual string) string {
	if len(own) > 0 {
		return own[q.r.IntN(len(own))]
	}
	return g.pickText(usual)
}

// voice is who speaks: in the fog one only hears him.
func (q *stall) voice() *data.Person {
	if q.air.Knob("suong", 0) > 0 {
		return nil
	}
	return q.at.p
}

// dull is what is left of the price of a thing that everybody already carries home.
func (q *stall) dull(id string) float64 { return max(.6, 1-.07*float64(q.again[id])) }

// sell hands the goods over.
func (q *stall) sell(g *Game, st sim.Stack, n, xu int) {
	s := g.S
	s.TakeOf(st.ID, st.Q, n)
	s.Money += xu
	s.Earned += xu
	s.Count["ship:"+st.ID] += n
	q.sold, q.sum = q.sold+n, q.sum+xu
	q.again[st.ID]++
	q.by[g.DB.TradeOf(st.ID)] += n * s.Price(st.ID, st.Q)
	if xu > 0 {
		g.Snd.Play("tien")
		g.Note(fmt.Sprintf("+%s xu", Xu(xu)), g.A.S("i/xu"))
	}
	q.buyer.Bubble, q.buyer.BubT = "tim", 90
	if p := q.at.p; g.W.ByID[p.ID] != nil {
		s.Rel(p.ID).Met = true
		s.Warm(p.ID, map[bool]int{false: 8, true: 14}[q.air.Knob("can", 0) > 0])
	}
}

func round5(v int) int { return max(5, (v+2)/5*5) }

func some(n int, name string) string {
	if name = data.Lower(name); n > 1 {
		return fmt.Sprintf("%d %s", n, name)
	}
	return name
}

// haggle: everybody has a price he will still pay, the friendlier the higher. need = he has come for a certain thing, st.
func (q *stall) haggle(g *Game, need *data.Need, st sim.Stack) {
	s, p, leave := g.S, q.at.p, q.leave(g)
	l := g.wares()
	pay := 1.35
	if need == nil {
		st, pay = l[q.r.IntN(len(l))], 1
		look := func(w sim.Stack) int { // his favourite things first, then what the day is good for, then what the market is known for
			t := g.DB.TradeOf(w.ID)
			return 4*b2i(slices.Contains(p.Likes, w.ID)) + 2*b2i(q.air.Likes(t)) + b2i(t != "" && t == s.Lean() && q.r.IntN(2) == 0)
		}
		for _, w := range l {
			if look(w) > look(st) {
				st = w
			}
		}
	}
	it, one := g.itemOf(st), s.Price(st.ID, st.Q)
	n := max(1, min(st.N, 1+q.r.IntN(4), 2400/one+1))
	base := one * n
	most := float64(base*(135+q.r.IntN(75)+s.Rel(p.ID).Hearts()*4)) / 100 * pay * q.dull(st.ID) * q.air.Knob("nhan", 1) * float64(s.Pct("tra_gia")) / 100
	if slices.Contains(p.Likes, st.ID) {
		most *= 1.25
	}
	if q.air.Likes(g.DB.TradeOf(st.ID)) {
		most *= q.air.Knob("gia", 1)
	}
	if q.cry != "" && ageOf(p) == q.cry {
		most *= 1.12
	}
	what := some(n, it.Name)
	words := func(t string) string { return g.Fill(p, mon(t, what)) } // also when only his voice is heard
	asks := []int{round5(base * 11 / 10), round5(base * 14 / 10), round5(base * 175 / 100), round5(base * 23 / 10)}
	names := []string{"bán rẻ lấy khách", "giá phải chăng", "giá cao", "nói thách"}
	if q.air.Knob("can", 0) > 0 { // the village's scales are at the market today
		asks, names = asks[:2], names[:2]
	} else if s.Law("gia_that") != nil { // nobody names a price he does not mean
		asks, names = asks[:3], names[:3]
	}
	var picks []string
	for i, v := range asks {
		picks = append(picks, fmt.Sprintf("%s xu (%s)", Xu(v), names[i]))
	}
	who, mood := q.voice(), ""
	ask, yes := "", func(i int) string {
		return q.say(g, airOr(q.air).Yes, [4]string{"*cho_re", "*cho_mua", "*cho_mua", "*cho_mua"}[i])
	}
	switch {
	case need != nil:
		ask, mood, who = need.Ask.Text, need.Ask.Mood, p
		yes = func(int) string { return need.Got.Text }
	case q.again[st.ID] >= 3:
		ask = g.pickText("*cho_chan")
	default:
		ask = q.say(g, airOr(q.air).Ask, "*cho_hoi")
	}
	sell := func(xu int, word string) {
		q.sell(g, st, n, xu)
		m := "cuoi"
		if need != nil {
			m = need.Got.Mood
			s.Warm(p.ID, 25)
		}
		g.Say(p, m, words(word), leave) // even out of the fog somebody steps forward to pay
	}
	refuse := func(m string) { g.Say(who, m, words(q.say(g, airOr(q.air).Nope, "*cho_di")), leave) }
	g.Ask(who, mood, words(ask), append(picks, "Món này không bán"), func(i int) {
		if i >= len(asks) {
			g.Say(who, "", "Tiếc quá. Thôi để bữa khác vậy.", leave)
			return
		}
		switch xu, bid := asks[i], round5(int(most)); {
		case float64(xu) <= most:
			sell(xu, yes(i))
		case float64(xu) <= most*1.5 && q.air.Knob("voi", 0)+q.air.Knob("may", 0) == 0: // too dear, but worth a try
			g.Ask(who, "ngac", words(strings.ReplaceAll(g.pickText("*cho_mac_ca"), "{gia}", Xu(bid))), []string{"Bán: " + Xu(bid) + " xu", "Giữ giá " + Xu(xu) + " xu"}, func(k int) {
				switch {
				case k == 0:
					sell(bid, yes(1))
				case q.r.IntN(100) < 30+s.Rel(p.ID).Hearts()*4:
					sell(xu, map[bool]string{true: yes(2), false: "Thôi được rồi, chịu {ban} luôn! Lần này thôi đó nha."}[need != nil])
				default:
					refuse("buon")
				}
			})
		default:
			refuse("ngac")
		}
	})
}

// airOr is an ordinary day when there is nothing special about it.
func airOr(a *data.Air) *data.Air {
	if a == nil {
		return &data.Air{}
	}
	return a
}

// needed is somebody who has come for one thing: the village has talked about it all week.
func (q *stall) needed(g *Game, n *data.Need) {
	g.S.Bazaar.Done = append(g.S.Bazaar.Done, n.ID)
	if st, ok := g.wanted(n.Want, q.r); ok {
		g.S.Count["dung_y"]++
		q.haggle(g, n, st)
		return
	}
	g.Say(q.at.p, n.Ask.Mood, n.Ask.Text, func() { g.Say(q.at.p, n.Sorry.Mood, n.Sorry.Text, q.leave(g)) })
}

// unlucky: on the first market of the year people buy the bad luck of others. False = there is none left.
func (q *stall) unlucky(g *Game) bool {
	st, ok := g.junk()
	if !ok {
		return false
	}
	what := data.Lower(g.itemOf(st).Name)
	g.Ask(q.at.p, "cuoi", mon(g.pickText("*cho_rui"), what), []string{"Bán cái xui: 88 xu", "Giữ lại, quen rồi"}, func(i int) {
		if i == 0 {
			q.sell(g, st, 1, 88)
		}
		g.Say(q.at.p, "cuoi", [2]string{"Xong! Nó là của {toi} rồi! Đừng ngó theo, ngó theo là nó quay lại!", "Trời, có người thương cả cái xui của mình!"}[i], q.leave(g))
	})
	return true
}

// barter: nobody has money today. They offer something of their own that is worth about as much.
func (q *stall) barter(g *Game) {
	s, leave := g.S, q.leave(g)
	l := g.wares()
	st := l[q.r.IntN(len(l))]
	it, one := g.itemOf(st), s.Price(st.ID, st.Q)
	n := max(1, min(st.N, 1+q.r.IntN(3), 1200/one+1))
	worth := float64(one*n) * (1.15 + q.r.Float64()*.6) * q.dull(st.ID)
	var pool []*data.Item
	for _, id := range g.DB.Swaps {
		if i := g.DB.Items[id]; i.ID != st.ID && float64(i.Price) <= worth && float64(i.Price)*9 >= worth {
			pool = append(pool, i)
		}
	}
	if len(pool) == 0 {
		q.haggle(g, nil, sim.Stack{})
		return
	}
	do := pool[q.r.IntN(len(pool))]
	m := max(1, int(worth/float64(do.Price)+.5))
	what, his := some(n, it.Name), some(m, do.Name)
	ask := strings.NewReplacer("{do}", his).Replace(mon(q.say(g, q.air.Ask, "*cho_doi_xin"), what))
	g.Ask(q.at.p, "", ask, []string{"Đổi", "Thôi, không đổi"}, func(i int) {
		if i != 0 {
			g.Say(q.at.p, "", q.say(g, q.air.Nope, "*cho_di"), leave)
			return
		}
		q.sell(g, st, n, 0)
		g.Snd.Play("qua")
		g.prize([]data.Give{{ID: do.ID, N: m}})
		g.Say(q.at.p, "cuoi", q.say(g, q.air.Yes, "*cho_mua"), leave)
	})
}

// child: they have been given money of their own, and count it aloud.
func (q *stall) child(g *Game) {
	s, p, leave := g.S, q.at.p, q.leave(g)
	l := g.wares()
	st := l[q.r.IntN(len(l))]
	for range 6 { // sweet things and small prices first
		if w := l[q.r.IntN(len(l))]; slices.Contains(p.Likes, w.ID) || s.Price(w.ID, w.Q) < s.Price(st.ID, st.Q) {
			st = w
		}
	}
	it, one := g.itemOf(st), s.Price(st.ID, st.Q)
	xu := 30 + q.r.IntN(7)*10
	fill := func(t string) string {
		return strings.ReplaceAll(mon(t, data.Lower(it.Name)), "{xu}", fmt.Sprint(xu))
	}
	g.Ask(p, "", fill(q.say(g, q.air.Ask, "*cho_hoi")), []string{fmt.Sprintf("Bán, lấy %d xu", xu), fmt.Sprintf("Lấy %d xu thôi, còn lại cất đi", xu/2), "Món này đắt hơn thế"}, func(i int) {
		switch i {
		case 0, 1:
			q.sell(g, st, 1, xu/(i+1))
			s.Warm(p.ID, 10+25*i+min(20, one/8)) // they know very well when somebody is kind
			g.Say(p, "cuoi", fill(q.say(g, q.air.Yes, "*cho_mua")), leave)
		default:
			g.Say(p, "buon", fill(q.say(g, q.air.Nope, "*cho_di")), leave)
		}
	})
}

// silent: at the market nobody has announced there is no haggling. What they pay is told in the morning (la_kho).
func (q *stall) silent(g *Game) {
	l := g.wares()
	st := l[q.r.IntN(len(l))]
	it := g.itemOf(st)
	g.Ask(q.at.p, "", mon(q.say(g, q.air.Ask, "*cho_hoi"), data.Lower(it.Name)), []string{"Đưa cho người ta", "Lắc đầu"}, func(i int) {
		if i != 0 {
			g.Say(q.at.p, "", "…", q.leave(g))
			return
		}
		q.sell(g, st, 1, 0)
		g.S.Count["la_kho"]++
		g.Say(q.at.p, "", q.say(g, q.air.Yes, "*cho_mua"), func() { g.Tell(g.pickText("*cho_ma_ke"), q.leave(g)) })
	})
}

func (q *stall) close(g *Game) {
	g.Fade(func() {
		g.Pop()
		s := g.S
		s.Min = max(s.Min, float64(min(q.to, s.Clock()+20)))
		if q.sold > 0 {
			s.Count["ban_cho"]++
		}
		s.Earn(q.by)
		g.W.Shift()
		tell := fmt.Sprintf("Dọn hàng. Sáng nay bán được %d món, cầm về %s xu.", q.sold, Xu(q.sum))
		switch {
		case q.air.Knob("khuya", 0) > 0:
			g.midnightOver(q.sold)
			return
		case q.air.Knob("doi", 0) > 0:
			tell = fmt.Sprintf("Dọn hàng. Đổi đi được %d món, túi vẫn nặng như lúc tới.", q.sold)
		case q.air.Knob("dem", 0) > 0:
			tell = fmt.Sprintf("Dọn hàng. Tối nay bán được %d món, cầm về %s xu.", q.sold, Xu(q.sum))
		}
		then := func() { g.crowded(q.sold) }
		if q.air != nil && q.air.End != "" {
			after := then
			then = func() { g.Tell(q.air.End, func() { g.shareOut(q.air, after) }) }
		}
		g.Tell(tell, then)
	})
}

func (q *stall) Draw(g *Game) {
	me, post := g.W.Me, g.W.Maps["lang_giua"].Places["khach_cho"]
	if me.Go, me.Dir = false, world.Down; q.stage == 1 {
		me.Dir = world.Right
	}
	c := cast{Map: "lang_giua", X: post.X - 15, Y: post.Y - 2, Folk: g.W.Here("lang_giua"), Me: &me, Clock: -1}
	if q.air.Knob("khuya", 0) > 0 {
		c.Folk = append(c.Folk, g.shades()...)
	}
	for _, st := range q.shown {
		if g.S.Has(st.ID) > 0 && len(c.Wares) < 4 && !slices.Contains(c.Wares, st.ID) {
			c.Wares = append(c.Wares, st.ID)
		}
	}
	if q.buyer != nil {
		c.Folk = append(slices.DeleteFunc(slices.Clone(c.Folk), func(a *world.Actor) bool { return a.P == q.buyer.P && a.Goal.Spot != "suong" }), q.buyer)
		if q.buyer.BubT > 0 {
			q.buyer.BubT--
		}
	}
	g.village(c)
	if q.air.Knob("suong", 0) > 0 {
		g.View.Shade(0, 0, g.View.W, g.View.H, gfx.RGB(0xf0f4f8), 168)
	}
	if q.air.Knob("khuya", 0) > 0 {
		g.wisps()
	}
	p := &g.P
	p.Plate(6, 6, 196, 40, plateRim, fill, plateDk)
	t, part := ClockText(g.S.Clock())
	n := p.Large(t, 16, 12, ink, shd, gfx.Left)
	p.T(part, 20+n, 18, sub)
	p.T(fmt.Sprintf("Bán %d món, được %s xu", q.sold, Xu(q.sum)), 16, 33, ink)
	if g.Top() == Scene(q) {
		w := p.Key(520, 338, g.keyName(BBack))
		p.Text(g.A.F, "Dọn hàng", 524+w, 339, gfx.Style{Col: white, Outline: dark})
	}
}
