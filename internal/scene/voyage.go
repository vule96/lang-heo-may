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
	"strconv"
	"strings"
	"unicode"
)

// Those who come from far away: how each of them does business, what is given to them to take along, the shelf by the pass.
// The words are in data/ghe and data/canh/ghe.txt, the rules in internal/sim/voyage.go.

const (
	barter = 180 // what a story is worth at the least, in goods
	wordy  = 4   // words that can be guessed on one voyage
)

// ashore is the talk with somebody beside his boat. False = he is not there.
func (g *Game) ashore(a *world.Actor, end func()) bool {
	s, p := g.S, a.P
	v := s.Ashore(p.ID)
	if v == nil || a.Go || !strings.HasPrefix(a.Goal.Spot, "ghe_la") {
		return false
	}
	l := s.From(v)
	fresh := !v.Met
	if fresh {
		v.Met = true
		s.Count["ghe:"+l.ID]++
	}
	if name := s.Chapter(v); name != "" && (v.At == 0 || name == "ghe_ao") {
		v.Tale = true
		s.Count["canh:"+name] = s.Day + 1
		if v.Odd != "nuoc" {
			s.Count["dau:"+l.ID] = 1
		}
		s.Greet(p)
		g.CutWith(name, map[string]string{}, func() { end(); g.Fade(func() { g.W.Shift() }) })
		return true
	}
	if v.Odd == "nuoc" {
		s.Greet(p)
		g.say(p, l.Odd["nuoc"], end)
		return true
	}
	menu := func() { g.deck(p, v, l, end) }
	first, odd := s.Count["dau:"+l.ID] == 0, l.Odd[v.Odd]
	switch s.Count["dau:"+l.ID] = 1; {
	case first:
		g.say(p, l.First[0], menu)
	case fresh && l.Kind == "tieng" && len(g.DB.Tongue.Say[v.Odd]) > 0:
		g.say(p, g.foreign(v.Odd), menu)
	case fresh && odd.Text != "" && l.Kind != "tieng":
		g.say(p, odd, menu)
	default:
		menu()
	}
	return true
}

func (g *Game) say(p *data.Person, l data.Line, then func()) { g.Say(p, l.Mood, l.Text, then) }

// foreign is a sentence of the language nobody understands.
func (g *Game) foreign(when string) data.Line {
	l := g.DB.Tongue.Say[when]
	g.S.Count["tieng:"+when]++
	return data.Line{Text: l[g.S.Count["tieng:"+when]%len(l)]}
}

// strange is what one hears when he speaks: the words one knows. What everybody else would say here he says in his own way,
// till he has found whom he looks for.
func (g *Game) strange(p *data.Person, text string) string {
	l := g.DB.Land(p.ID)
	if l == nil || l.Kind != "tieng" {
		return text
	}
	if g.S.Reached(l.ID) < 5 && strings.ContainsFunc(text, func(r rune) bool { return r > 0x7f && unicode.IsLetter(r) }) {
		text = g.foreign("chao").Text
	}
	return g.S.Understood(text)
}

// fitting takes one of the lines whose conditions hold, a different one each time.
func (g *Game) fitting(l []data.Line, key string) data.Line {
	var o, best []data.Line
	for _, q := range l {
		if g.S.Fits(q.Tags...) {
			if o = append(o, q); len(q.Tags) > 0 {
				best = append(best, q)
			}
		}
	}
	if n := g.S.Count[key]; len(best) > 0 && n%3 == 0 { // what is new about him comes more often
		o = best
		g.S.Count[key]++
		return o[n/3%len(o)]
	}
	g.S.Count[key]++
	return o[g.S.Count[key]%len(o)]
}

// deck is what can be done with somebody from far away.
func (g *Game) deck(p *data.Person, v *sim.Voyage, l *data.Land, end func()) {
	s := g.S
	var o []string
	var do []func()
	add := func(ok bool, t string, f func()) {
		if ok {
			o, do = append(o, t), append(do, func() { s.Greet(p); f() })
		}
	}
	back := func() { g.deck(p, v, l, end) }
	hello := g.fitting(l.Hello, "ghe_chao:"+l.ID)
	switch l.Kind {
	case "tieng":
		hello = g.foreign("chao")
	case "beo":
		add(!v.Done && s.Riddle(v) != nil, "Ngó cây bẹo rồi đoán", func() { g.pole(p, v, l, back) })
	case "hom":
		add(!v.Done && s.Locked(v) != nil, "Đấu giá hòm khóa", func() { g.auction(p, v, back) })
	}
	if l.Kind == "chuyen" {
		add(v.Told < sim.Ears, "Đổi hàng bằng một chuyện", func() { g.trade(p, v, back) })
	} else {
		add(true, "Cho xem hàng", func() { g.hold(p, v, l, end) })
	}
	if l.Kind == "tieng" {
		add(s.NextWord() != nil && v.Told < wordy, "Đoán coi ông ấy nói gì", func() { g.guess(p, v, back) })
		add(s.Reached(l.ID) < 5 && g.grasped(), "Dắt ông ấy đi tìm", func() { g.lead(p, end) })
	}
	add(l.ID == "pho_den" && s.Reached("pho_den") >= 3 && s.Reached("xeo_dua") >= 2 && s.Reached("xeo_dua") < 4 && s.Count["tim_ut"] == 0, "Hỏi về cậu thợ hay vẽ lá dừa", func() {
		s.Count["canh:tim_ut"] = s.Day + 1
		g.CutWith("tim_ut", map[string]string{}, end)
	})
	add(true, "Gửi một món theo ghe", func() { g.sendOff(p, v, l, back) })
	add(true, "Nói chuyện chút", func() { g.yarn(p, l, end) })
	o = append(o, "Để sau")
	g.Ask(p, hello.Mood, hello.Text, o, func(i int) {
		if i < len(do) {
			do[i]()
			return
		}
		end()
	})
}

// hold shows the goods he has on board.
func (g *Game) hold(p *data.Person, v *sim.Voyage, l *data.Land, end func()) {
	sh := &data.Shop{ID: "ghe_" + l.ID, Name: l.Name, Open: [2]int{600, 1800}}
	for _, q := range l.Hello {
		if g.S.Fits(q.Tags...) && l.Kind != "tieng" {
			sh.Hello = append(sh.Hello, q.Text)
		}
	}
	if l.Kind == "tieng" {
		sh.Hello = []string{g.strange(p, g.foreign("hang").Text)}
	}
	sh.Groups = append(sh.Groups, struct {
		Name  string   `json:"ten"`
		Goods []string `json:"do"`
	}{"Trên ghe", g.S.Cargo(v)})
	g.S.Count["giam:"+sh.ID] = v.Off
	g.Snd.Play("mo")
	q := newShop(g, sh, p, end)
	if l.Kind == "tieng" {
		q.thanks = []string{g.strange(p, "Suri!"), g.strange(p, "Suri, suri!")}
	}
	g.Push(q)
}

// yarn is what he tells: now and then a story of this very farm, which has been round the world and does not know itself again.
func (g *Game) yarn(p *data.Person, l *data.Land, end func()) {
	if l.Kind == "tieng" {
		g.say(p, g.foreign("tim"), end)
		return
	}
	if t := g.S.Twisted(); t != "" {
		g.Say(p, "vui", t, end)
		return
	}
	g.say(p, g.fitting(l.Lines, "ghe_noi:"+l.ID), end)
}

// sendOff gives him one thing to take along.
func (g *Game) sendOff(p *data.Person, v *sim.Voyage, l *data.Land, end func()) {
	if v.Sent {
		if l.Kind == "tieng" {
			g.say(p, g.foreign("nhan"), end)
			return
		}
		g.Say(p, "", l.Full, end)
		return
	}
	if !g.fromBag("Gửi theo ghe", "Chọn một món gửi về "+l.Name+". Vài tuần sau có hồi âm.", g.sendable, nil, func(slot int) {
		if slot < 0 {
			end()
			return
		}
		what := data.Lower(g.itemOf(g.S.Bag[slot]).Name)
		q := g.fitting(l.Take, "ghe_nhan:"+l.ID)
		if l.Kind == "tieng" {
			q = g.foreign("nhan")
		}
		g.S.SendOff(v, slot)
		g.Snd.Play("dong_y")
		g.Say(p, q.Mood, mon(q.Text, what), end)
	}) {
		g.Tell("Trong túi chưa có gì để gửi đi xa.", end)
	}
}

func (g *Game) sendable(b sim.Stack) bool {
	i := g.itemOf(b)
	return !i.Gear() && i.Kind != "ky_vat" && i.Kind != "hat" && i.Kind != "dat" && b.ID != "goi_do" && b.ID != "coi_trau" && g.S.Price(b.ID, b.Q) >= 10
}

// echoed is the morning on which something has come back.
func (g *Game) echoed(arg string, next func()) {
	q := strings.Split(arg, ":")
	g.Snd.Play("giay")
	if name, ok := strings.CutPrefix(q[1], "@"); ok {
		g.S.Count["canh:"+name] = g.S.Day + 1
		g.CutWith(name, map[string]string{}, next)
		return
	}
	stars, _ := strconv.Atoi(q[2])
	a, l := g.S.Answer(q[0], q[1], stars)
	g.Tell(mon(a.Text, data.Lower(g.DB.Items[q[1]].Name)), func() {
		g.gifts(l)
		next()
	})
}

// ---- a pole over the boat, and words nobody knows

// quiz asks what something means, the answers in a different order each time.
func (g *Game) quiz(p *data.Person, n *data.Lesson, text string, then func(right bool, l data.Line)) {
	at := rand.New(rand.NewPCG(g.S.Seed+uint64(g.S.Day), uint64(len(n.ID))+uint64(g.S.Count["talk"]))).Perm(len(n.Picks))
	o := make([]string, len(at))
	for i, k := range at {
		o[i] = n.Picks[k]
	}
	g.Tell(n.Scene, func() {
		g.Ask(p, "", text, o, func(i int) {
			if k := at[i]; k > 0 {
				g.Snd.Play("sai")
				then(false, n.Wrong[k-1])
				return
			}
			g.Snd.Play("thich")
			then(true, n.Right)
		})
	})
}

// pole: whoever reads it right pays less this time.
func (g *Game) pole(p *data.Person, v *sim.Voyage, l *data.Land, end func()) {
	s, n := g.S, g.S.Riddle(v)
	g.quiz(p, n, n.Say, func(right bool, q data.Line) {
		v.Done = true
		s.Count["beo:"+n.ID] = s.Day + 1
		s.Further(l.ID, n.Step)
		g.say(p, q, func() {
			over := func() {
				if right {
					v.Off = 20
					s.Count["beo_dung"]++
					g.Note("Chuyến này ông Bảy bớt cho hai phần mười.", g.A.S("i/xu"))
				}
				g.gifts(n.Gift)
				end()
			}
			if n.After == "" {
				over()
				return
			}
			if n.ID == "tau_la" {
				s.Money = max(0, s.Money-1)
				g.Snd.Play("tien")
			}
			g.Tell(n.After, over)
		})
	})
}

// guess is one word of the language: he shows what he means.
func (g *Game) guess(p *data.Person, v *sim.Voyage, end func()) {
	s, n := g.S, g.S.NextWord()
	g.quiz(p, n, n.Say, func(right bool, q data.Line) {
		if v.Told++; right {
			s.Count["chu:"+n.ID] = s.Day + 1
			g.Note("“"+data.Upper(n.ID)+"”: "+g.DB.Tongue.Words[n.ID], gfx.Sprite{})
		}
		g.Tell(q.Text, end)
	})
}

// grasped: the sentence he says to everybody has no word left that one does not know.
func (g *Game) grasped() bool {
	for _, w := range []string{"mi", "sola", "beno", "kela", "astri", "sa", "pami"} {
		if !g.S.Speaks(w) {
			return false
		}
	}
	return true
}

// lead takes him to somebody of the village.
func (g *Game) lead(p *data.Person, end func()) {
	s := g.S
	if s.Count["dat_di"] == s.Day+1 {
		g.Tell("Hôm nay đi một vòng rồi, chân ông ấy phồng rộp. Mai đi tiếp.", end)
		return
	}
	l := g.DB.Texts["*dat_di"]
	var o []string
	for _, q := range l {
		o = append(o, q.Text)
	}
	g.Ask(p, "buon", "Mi sola beno. Beno kela astri sa pami.", append(o, "Để nghĩ thêm"), func(i int) {
		if i >= len(l) {
			end()
			return
		}
		s.Count["dat_di"] = s.Day + 1
		if l[i].Tags[0] == "chu_luoi" {
			s.Count["canh:tau_em"] = s.Day + 1
			g.CutWith("tau_em", map[string]string{}, func() { end(); g.Fade(func() { g.W.Shift() }) })
			return
		}
		g.Tell(g.answer("*dat_nham", l[i].Tags[0]).Text, end)
	})
}

// ---- goods for a story

// brief is the beginning of a sentence, for a list.
func brief(s string, most int) string {
	r := []rune(s)
	if len(r) <= most {
		return s
	}
	i := most
	for i > most/2 && r[i] != ' ' {
		i--
	}
	return strings.TrimRight(string(r[:i]), " ,.:;") + "…"
}

// trade: she takes no money, only what has happened here since she came last. The more she hears, the better the goods.
func (g *Game) trade(p *data.Person, v *sim.Voyage, end func()) {
	s := g.S
	l := s.Untold()
	if len(l) == 0 {
		g.Say(p, "", g.pickText("*khoi_het"), end)
		return
	}
	l = l[:min(4, len(l))]
	var o []string
	for _, e := range l {
		o = append(o, brief(e.Text, 62))
	}
	g.Ask(p, "vui", g.pickText("*khoi_moi"), append(o, "Để bữa khác kể"), func(i int) {
		if i >= len(l) {
			end()
			return
		}
		s.Count["ke:"+l[i].ID] = s.Day + 1
		s.Count["ke_chuyen"]++
		v.Told++
		s.Warm(p.ID, 15)
		g.Say(p, "cuoi", g.pickText("*khoi_nghe"), func() {
			g.thanksFor(v, func() {
				if v.Told < sim.Ears {
					end()
					return
				}
				g.Say(p, "vui", g.pickText("*khoi_du"), end)
			})
		})
	})
}

// thanksFor lets the player choose what he gets for his story.
func (g *Game) thanksFor(v *sim.Voyage, end func()) {
	worth := barter * v.Told
	q := &chooser{title: "Đổi lấy", rule: "Chọn một món. Kể càng nhiều, món càng quý."}
	var ids []string
	var n []int
	for _, w := range g.S.Goods(g.S.Cargo(v)) {
		if k := worth / max(1, w.Cost); k > 0 {
			k = min(k, 6)
			q.l = append(q.l, option{icon: g.A.Item(w.Item), name: w.Item.Name, n: k})
			ids, n = append(ids, w.Item.ID), append(n, k)
		}
	}
	if len(q.l) == 0 { // nothing as cheap as that: coins from her pocket
		g.gifts([]data.Give{{ID: "tien", N: worth / 2}})
		end()
		return
	}
	q.then = func(i int) {
		if i = max(0, i); i < len(ids) {
			g.gifts([]data.Give{{ID: ids[i], N: n[i]}})
		}
		end()
	}
	g.Push(q)
}

// ---- a chest nobody may open

// auction: three things may be known of a chest, and there are others who want it.
func (g *Game) auction(p *data.Person, v *sim.Voyage, end func()) {
	s := g.S
	c := s.Locked(v)
	r := rand.New(rand.NewPCG(s.Seed+uint64(v.Day), 91))
	type rival struct {
		p    *data.Person
		most int
	}
	heavy := strings.HasPrefix(c.Hints[0], "Nặng.") || strings.Contains(c.Hints[0], "bao gạo")
	l := []rival{{g.DB.People["ong_hao"], 150 + r.IntN(200) + 260*b2i(heavy)}, {g.DB.People["ba_ngan"], 120 + r.IntN(330)}}
	over := func() {
		v.Done = true
		s.Count["hom:"+c.ID] = s.Day + 1
	}
	open := func(then func()) {
		g.Snd.Play("mo")
		g.Tell(c.Inside, func() {
			if c.Keep == "" {
				then()
				return
			}
			g.Tell(c.Keep, then)
		})
	}
	lost := func(who *data.Person, bid int) {
		over()
		g.Tell(fmt.Sprintf("%s mua được cái hòm với giá %s xu, mở ra ngay trên bến.", who.Title(), Xu(bid)), func() { open(end) })
	}
	var round func(bid int, who *data.Person)
	round = func(bid int, who *data.Person) { // who has bid so much; nobody yet = the player begins
		next := bid + 50
		if bid >= 400 {
			next = bid + 100
		}
		text := "Bà bắt đầu từ một trăm xu."
		if who != nil {
			text = fmt.Sprintf("%s trả %s xu. Còn ai không?", who.Title(), Xu(bid))
		}
		g.Ask(p, "", text, []string{fmt.Sprintf("Trả %s xu", Xu(next)), "Thôi, nhường người khác"}, func(i int) {
			if who == nil {
				who, bid = l[0].p, 100
			}
			if i != 0 {
				lost(who, bid)
				return
			}
			if s.Money < next {
				g.Snd.Play("sai")
				g.Say(p, "ngai", "Túi cháu nhẹ hơn lời cháu vừa nói. Để lần sau.", func() { lost(who, bid) })
				return
			}
			r.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
			up := next + 50
			if next >= 400 {
				up = next + 100
			}
			for _, q := range l {
				if q.most >= up {
					g.Snd.Play("bong")
					round(up, q.p)
					return
				}
			}
			over()
			s.Money -= next
			s.Count["mua_hom"]++
			g.Snd.Play("vang")
			g.Say(p, "vui", fmt.Sprintf("Một. Hai. Ba. %s xu, về tay cháu.", Xu(next)), func() {
				open(func() { g.gifts(c.Gift); end() })
			})
		})
	}
	var look func(seen int)
	names := []string{"Nhấc thử", "Lắc thử", "Ngửi thử"}
	look = func(seen int) {
		var o []string
		var k []int
		for i, n := range names {
			if seen>>i&1 == 0 {
				o, k = append(o, n), append(k, i)
			}
		}
		g.Ask(p, "", c.Whose+" Ba thứ được biết trước: nặng nhẹ, tiếng kêu, mùi.", append(o, "Bắt đầu trả giá", "Đứng xem thôi"), func(i int) {
			switch {
			case i < len(k):
				g.Snd.Play([]string{"dat_do", "go", "chon"}[k[i]])
				g.Tell(c.Hints[k[i]], func() { look(seen | 1<<k[i]) })
			case i == len(k):
				round(50, nil)
			default:
				lost(l[0].p, l[0].most/50*50)
			}
		})
	}
	look(0)
}

// ---- the shelf by the pass

// shelf: goods with their prices cut into the wood, a tube of bamboo for the money, nobody there to see.
func (g *Game) shelf() {
	s := g.S
	l := s.Moored("nui")
	if len(l) == 0 {
		return
	}
	v := l[0]
	d := s.From(v)
	if !v.Met {
		v.Met = true
		s.Count["ghe:"+d.ID]++
		if s.Count["dau:"+d.ID] == 0 {
			s.Count["dau:"+d.ID] = 1
			g.say(nil, d.First[0], g.shelf)
			return
		}
	}
	if s.Reached(d.ID) < 3 && s.Count["cuoi_trang"] >= 3 && s.Count["ghe:"+d.ID] >= 2 {
		s.Count["canh:cuoi_ra"] = s.Day + 1
		g.CutWith("cuoi_ra", map[string]string{}, func() { g.Fade(func() { g.W.Shift() }) })
		return
	}
	note, asks := "", s.Reached(d.ID) == 3 && s.Count["thuoc_cuoi"] == 0
	switch owed := s.Count["ke_no"]; {
	case owed > 0:
		note = fmt.Sprintf(g.pickText("*ke_no"), Xu(owed))
	case s.Count["ke_du"] > 0:
		n := s.Count["ke_du"]
		s.Count["ke_du"] = 0
		s.Money += n
		g.Snd.Play("tien")
		note = fmt.Sprintf(g.pickText("*ke_du"), Xu(n))
	default:
		note = g.pickText("*ke_trong")
	}
	var o []string
	var do []func()
	add := func(ok bool, t string, f func()) {
		if ok {
			o, do = append(o, t), append(do, f)
		}
	}
	add(true, "Xem hàng trên kệ", func() { g.unattended(v) })
	add(s.Count["ke_no"] > 0 && s.Money >= s.Count["ke_no"], "Bỏ tiền còn thiếu vào ống tre", func() {
		s.Settled()
		g.Snd.Play("tien")
		g.Tell("Tiền rơi xuống đáy ống tre, kêu một tiếng gọn lỏn.", g.shelf)
	})
	add(asks, "Để lại thứ gì cho bà ngoại Cuội xoa chân", g.balm)
	add(!v.Sent, "Để lên kệ một món làm quà", func() {
		if !g.fromBag("Để lại trên kệ", "Chọn một món cho người Bản Mây. Vài tuần sau có hồi âm.", g.sendable, nil, func(slot int) {
			if slot < 0 {
				return
			}
			s.SendOff(v, slot)
			g.Snd.Play("dong_y")
			g.Tell("Mình đặt món quà lên kệ, chỗ khô nhất. Đi được mươi bước, ngoái lại thì không thấy nó nữa.", nil)
		}) {
			g.Tell("Trong túi chưa có gì đáng để lại.", nil)
		}
	})
	g.Ask(nil, "", note, append(o, "Đi tiếp"), func(i int) {
		if i < len(do) {
			do[i]()
		}
	})
}

// unattended: one takes what one likes, and puts into the tube what one thinks right.
func (g *Game) unattended(v *sim.Voyage) {
	s := g.S
	l := s.Goods(s.Cargo(v))
	q := &chooser{title: "Kệ hàng trên đèo", rule: "Giá khắc trên gỗ. Tiền bỏ vào ống tre."}
	for _, w := range l {
		q.l = append(q.l, option{icon: g.A.Item(w.Item), name: w.Item.Name, note: Xu(w.Cost) + " xu"})
	}
	q.then = func(i int) {
		if i < 0 {
			return
		}
		w := l[i]
		name := data.Lower(w.Item.Name)
		take := func(pay int, text string) {
			if s.Room(w.Item.ID, 0) == 0 {
				g.Tell("Túi đầy rồi, không cầm thêm được.", nil)
				return
			}
			s.Drop(w.Cost, pay)
			g.Snd.Play(map[bool]string{true: "tien", false: "dat_do"}[pay > 0])
			g.gifts([]data.Give{{ID: w.Item.ID, N: 1}})
			g.Tell(text, func() { g.W.Refresh() })
		}
		o := []string{fmt.Sprintf("Bỏ đủ %s xu", Xu(w.Cost)), fmt.Sprintf("Bỏ dư: %s xu", Xu(w.Cost+w.Cost/5/10*10+10)), fmt.Sprintf("Bỏ %s xu, coi như đủ", Xu(w.Cost/2)), "Lấy luôn, có ai đâu", "Để lại chỗ cũ"}
		g.Ask(nil, "", fmt.Sprintf("%s. Dưới món hàng khắc: %s xu. Bốn bề chỉ có gió với tiếng suối.", w.Item.Name, Xu(w.Cost)), o, func(k int) {
			pay := [4]int{w.Cost, w.Cost + w.Cost/5/10*10 + 10, w.Cost / 2, 0}
			switch {
			case k > 3:
			case s.Money < pay[k]:
				g.Snd.Play("sai")
				g.Tell("Trong túi không có từng ấy tiền.", nil)
			case k < 2:
				take(pay[k], "Mình bỏ tiền vào ống tre, cầm "+name+" lên. Đâu đó trong bụi có tiếng gì như tiếng đếm.")
			case k == 2:
				take(pay[k], "Ống tre kêu một tiếng, nghe nhẹ hơn thường lệ. Trong bụi có tiếng ngừng lại, rồi im luôn.")
			default:
				take(0, "Mình cầm "+name+" rồi đi. Không ai gọi lại. Mà sao đường xuống núi hôm nay dài vậy.")
			}
		})
	}
	g.Push(q)
}

// balms are what helps a bad leg.
var balms = []string{"gung", "ngai_cuu", "tra_gung", "ruou_sim", "ruou_nep", "linh_chi"}

func (g *Game) balm() {
	s := g.S
	if !g.fromBag("Cho bà ngoại Cuội", "Thứ gì xoa vào, uống vào thì ấm.", func(b sim.Stack) bool { return slices.Contains(balms, b.ID) }, nil, func(slot int) {
		if slot < 0 {
			return
		}
		what := data.Lower(g.itemOf(s.Bag[slot]).Name)
		s.TakeAt(slot, 1)
		s.Count["thuoc_cuoi"] = s.Day + 1
		s.Expect("ban_may", "cuoi_thu", 9)
		g.Snd.Play("qua")
		cu := g.DB.People["cuoi_"]
		if a := g.W.ByID["cuoi_"]; a.Map != g.W.Me.Map {
			g.Tell("Mình gói "+what+" vào lá, để ngay ngắn giữa kệ. Bụi cây bên cạnh khẽ cảm ơn.", nil)
			return
		}
		g.Say(cu, "cuoi", data.Upper(what)+"! Bà ngoại nói thứ này ấm từ trong ra! Con chạy về liền! … Con để bốn mươi xu lại đây nha chú!", nil)
	}) {
		g.Tell("Trong túi không có thứ gì ấm: gừng, ngải cứu, hay ít rượu xoa cũng được.", nil)
	}
}

// melon: one a day may be picked on the beach while they are ripe.
func (g *Game) melon() {
	g.S.Count["hai_dua"] = g.S.Day + 1
	g.Snd.Play("hai")
	g.S.Reward([]data.Give{{ID: "dua_cat", N: 1}})
	i := g.DB.Items["dua_cat"]
	w := g.walker()
	w.lift, w.liftT = g.A.Item(i), 90
	g.Note("+1 "+i.Name, g.A.Item(i))
}

// ---- what one sees and hears of them

// boatNews is what the notice board says about whoever is expected, "" = nobody.
func (g *Game) boatNews() string {
	v := g.S.Expected()
	if v == nil || g.S.Count["ghe:"+g.DB.Lands[0].ID] == 0 {
		return ""
	}
	when := dayWord(v.Said)
	switch {
	case g.S.Day >= v.Day:
		when = "đang"
	case g.S.Day > v.Said:
		return "Ghe " + g.S.From(v).Name + " hẹn " + when + " mà chưa thấy. Ông Chài nói cứ để đèn ở đầu bến."
	}
	return strings.ReplaceAll(g.S.From(v).News, "{hen}", when)
}

// dayWord is a day as people name it: mùng 3, ngày 17.
func dayWord(day int) string {
	n := day%sim.DaysInSeason + 1
	if n <= 10 {
		return "mùng " + strconv.Itoa(n)
	}
	return "ngày " + strconv.Itoa(n)
}

// lookout: those who live by the water have seen or heard who comes next.
func (g *Game) lookout(p *data.Person) (o data.Line, ok bool) {
	v := g.S.Expected()
	if v == nil || g.S.Day >= v.Day || g.S.Day > v.Said || g.S.Count["ghe:"+v.Land] == 0 {
		return o, false
	}
	for _, l := range g.DB.Texts["*ghe_sap"] {
		if l.Tags[0] == p.ID && !g.saidLately(p.ID, l.Text) {
			g.said = append(g.said, p.ID+l.Text)
			l.Text = strings.NewReplacer("{cho}", g.S.From(v).Name, "{hen}", dayWord(v.Said)).Replace(l.Text)
			return l, true
		}
	}
	return o, false
}

// poleFX hangs the goods on the pole of the boat that shows them there.
func (g *Game) poleFX(m *world.Map, cx, cy int, add func(int, func())) {
	if m.ID != "ben_thuyen" {
		return
	}
	for _, b := range g.W.Boats() {
		v := g.S.Ashore(g.DB.Land(b.Boat).Who)
		if v == nil || v.Odd == "nuoc" {
			continue
		}
		q := g.S.Riddle(v)
		if q == nil {
			continue
		}
		hang := q.Hang
		if n := g.S.Reached(b.Boat); (n == 2 || n == 3) && !slices.Contains(hang, "ao_ut") { // it is always there, whatever he sells
			hang = append(slices.Clone(hang), "ao_ut")
		}
		s := g.A.S("v/" + g.S.From(v).Pic)
		x, y := b.X-s.W/2-cx, b.Y-s.H-cy
		bob := int(1.4 * math.Sin(float64(g.T)/38+float64(b.X-s.W/2)))
		add(b.Y+1, func() {
			for i, id := range hang {
				w := g.A.Item(g.DB.Items[id])
				dx := 90 - i*13
				sway := int(1.2 * math.Sin(float64(g.T)/31+float64(i)*1.7))
				g.View.Fill(x+dx, y+bob+8, 1, 5, gfx.RGB(0x5a352c))
				g.View.Draw(w, x+dx-w.W/2+sway, y+bob+12+i%2*3)
			}
		})
	}
}

// floats tells which things rock on the water.
func floats(n string) bool {
	return strings.HasPrefix(n, "thuyen") || strings.HasPrefix(n, "ghe_") || n == "tau_la" || n == "xuong_con"
}
