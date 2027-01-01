package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"strings"
)

// ---------------------------------------------------------------- a name for an animal

// naming asks what an animal is to be called.
type naming struct {
	pic   gfx.Sprite
	word  string
	names []string
	at    int
	name  entry
	then  func(string)
	hits  hits
	t     int
}

// christen opens the board; the first name offered is one nobody here bears yet.
func (g *Game) christen(k *data.Kind, coat string, young bool, word string, then func(string)) {
	n := &naming{pic: g.portrait(k, coat, young), word: word, names: k.Names, then: then}
	taken := map[string]bool{}
	for _, b := range g.S.Beasts {
		taken[b.Name] = true
	}
	n.at = g.S.Count["con"] * 7 % len(k.Names)
	for range k.Names {
		if !taken[k.Names[n.at]] {
			break
		}
		n.at = (n.at + 1) % len(k.Names)
	}
	n.name.text = []rune(k.Names[n.at])
	g.Push(n)
}

func (n *naming) other() {
	n.at = (n.at + 1) % len(n.names)
	n.name = entry{text: []rune(n.names[n.at])}
}

func (n *naming) done(g *Game) {
	s := strings.TrimSpace(string(n.name.text))
	if s == "" {
		g.Snd.Play("sai")
		return
	}
	g.Snd.Play("dong_y")
	g.Pop()
	n.then(data.Upper(s))
}

func (n *naming) Update(g *Game) {
	if g.In.Click {
		switch n.hits.at(g.In.MX, g.In.MY) {
		case 0:
			n.done(g)
		case 1:
			n.other()
			g.Snd.Play("chon")
		}
		return
	}
	if n.t++; n.t > 12 { // the key that opened the board may still be sending letters
		g.write(&n.name)
	}
	switch typed := len(g.In.Text) > 0; {
	case !typed && g.hit(BLeft|BRight|BUp|BDown):
		n.other()
		g.Snd.Play("chon")
	case !typed && g.hit(BOk|BBack):
		n.done(g)
	}
}

func (n *naming) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 110)
	const x, y, w, h = 180, 92, 280, 176
	p.Board(x, y, w, h)
	p.BigLeaf(320, y-14, "Đặt tên")
	for i, l := range g.A.F.Wrap(n.word, w-40) {
		p.TC(l, 320, y+24+i*14, sub)
	}
	q := g.A.Twice(n.pic)
	p.Oval(320, y+122, q.W/2, 4, night, 50)
	p.Draw(q, 320-q.W/2, y+124-q.H)
	Y := y + 128
	p.Fill(x+20, Y, w-40, 18, gfx.RGB(0xe0862e))
	p.Fill(x+21, Y+1, w-42, 16, paper)
	name := string(n.name.text)
	nw := g.A.F.Width(name)
	if !n.name.own {
		p.Fill(320-nw/2-3, Y+2, nw+6, 14, gold)
	}
	p.Flat(name, 320, Y+6, ink, gfx.Center)
	if g.T/20%2 == 0 {
		p.Fill(320+(nw+1)/2+1, Y+3, 1, 12, ink)
	}
	n.hits = n.hits[:0]
	p.Button(x+20, y+h-24, 100, 18, "Tên khác", false)
	p.Button(x+w-120, y+h-24, 100, 18, "Gọi tên này", true)
	n.hits.add(x+w-120, y+h-24, 100, 18, 0)
	n.hits.add(x+20, y+h-24, 100, 18, 1)
}

// ---------------------------------------------------------------- choosing a young one

// litter shows the young ones there are to choose from.
type litter struct {
	k    *data.Kind
	l    []sim.Unborn
	head string
	cur  int
	then func(i int)
	none func() // he may also go without one, nil = he may not
	hits hits
}

func (l *litter) Update(g *Game) {
	n := len(l.l)
	cols := min(3, n)
	old := l.cur
	if g.In.Moved {
		if i := l.hits.at(g.In.MX, g.In.MY); i >= 0 {
			l.cur = i
		} else if g.In.Click {
			return
		}
	}
	switch {
	case g.rep(BLeft) && l.cur > 0:
		l.cur--
	case g.rep(BRight) && l.cur+1 < n:
		l.cur++
	case g.rep(BUp) && l.cur >= cols:
		l.cur -= cols
	case g.rep(BDown):
		l.cur = lower(l.cur, cols, n)
	case g.hit(BOk):
		g.Snd.Play("dong_y")
		g.Pop()
		l.then(l.cur)
		return
	case g.hit(BBack) && l.none != nil:
		g.Snd.Play("dong")
		g.Pop()
		l.none()
		return
	}
	if old != l.cur {
		g.Snd.Play("chon")
	}
}

func (l *litter) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 110)
	n := len(l.l)
	cols := min(3, n)
	w, h := cols*130+40, (n+cols-1)/cols*92+44
	x, y := 320-w/2, 184-h/2
	p.Board(x, y, w, h)
	p.BigLeaf(320, y-14, l.head)
	l.hits = l.hits[:0]
	for i, u := range l.l {
		c := u.Coat
		X, Y := x+20+i%cols*130, y+26+i/cols*92
		e, f := edge, paper
		if i == l.cur {
			e, f = gfx.RGB(0xe0862e), gold
		}
		p.Fill(X+3, Y, 124, 86, e)
		p.Fill(X+4, Y+1, 122, 84, f)
		q := g.A.Twice(g.portrait(l.k, c, true))
		bob := 0
		if i == l.cur {
			bob = g.T / 12 % 2
		}
		p.Oval(X+65, Y+63, q.W/2-4, 3, night, 60)
		p.Draw(q, X+65-q.W/2, Y+65-q.H-bob)
		p.TC(data.Upper(l.k.Colour[c]), X+65, Y+73, ink)
		l.hits.add(X, Y, 130, 90, i)
	}
}

// adopt lets the player choose, then asks for a name; the young one comes home at once.
func (g *Game) adopt(kind, head, word string, done func(b *sim.Beast)) {
	k := g.DB.Kinds[kind]
	var l []sim.Unborn
	for _, c := range k.CoatL {
		l = append(l, sim.Unborn{Coat: c})
	}
	g.Push(&litter{k: k, l: l, head: head, then: func(i int) {
		g.christen(k, l[i].Coat, true, word, func(name string) {
			b := g.S.Join(kind, l[i].Coat, name, 0)
			g.W.Own(b).Tell("tim")
			g.Snd.Play("vang")
			done(b)
		})
	}})
}

// keeper is Thông, who gives away puppies and kittens, and later a foal.
func (g *Game) keeper(p *data.Person, end func()) bool {
	s := g.S
	pets := s.Pet("cho") != nil || s.Pet("meo") != nil
	switch {
	case !pets && s.Day >= 4:
		s.Greet(p)
		g.Ask(p, "cuoi", "Mở mắt cả rồi. Sáu chó, sáu mèo, đứa nào cũng đang tìm nhà. Cậu nhận một đứa đi, tôi không lấy tiền. Chỉ cần cậu thương nó.", []string{"Cho tôi con chó", "Cho tôi con mèo", "Để tôi nghĩ đã"}, func(i int) {
			if i > 1 {
				end()
				return
			}
			g.take(p, i, end)
		})
		return true
	case s.Count["xay:chuong_ngua"] > 0 && s.Own("ngua") == 0:
		s.Greet(p)
		g.Say(p, "cuoi", "Chuồng ngựa dựng xong rồi hả? Trại ông Nghé có mấy con ngựa con chưa ai nhận. Chọn đi. Nuôi khéo thì một năm sau nó cõng cậu chạy khắp làng.", func() {
			g.adopt("ngua", "Chọn ngựa con", "Nó còn run chân, nhưng mắt sáng lắm.", func(b *sim.Beast) {
				if s.Has("coi") == 0 && s.Add("coi", 1, 0) == 0 {
					g.Note("Nhận được còi gọi ngựa.", g.A.S("i/coi"))
				}
				g.Say(p, "", b.Name+" hả, tên hay. Vuốt, chải mỗi ngày, đừng để máng trống. Có cái còi đây, thổi là nó chạy tới.", end)
			})
		})
		return true
	}
	return false
}

func (g *Game) take(p *data.Person, i int, end func()) {
	kind, other := [2]string{"cho", "meo"}[i], [2]string{"meo", "cho"}[i]
	g.adopt(kind, [2]string{"Chọn chó con", "Chọn mèo con"}[i], "Nó ngửi tay bạn, hắt hơi một cái rồi chui vào lòng.", func(b *sim.Beast) {
		if g.S.Pet(other) != nil {
			end()
			return
		}
		g.Say(p, "cuoi", b.Name+". Tên hay. Vuốt nó mỗi ngày, rảnh thì dạy nó vài trò. Sau này muốn nuôi thêm một đứa nữa thì tìm tôi.", end)
	})
}

// second offers the other pet for money, once the first has settled in.
func (g *Game) second(p *data.Person, chat, end func()) bool {
	s := g.S
	dog, cat := s.Pet("cho"), s.Pet("meo")
	if (dog == nil) == (cat == nil) || s.Day < 30 || s.Rel(p.ID).Talked {
		return false
	}
	i, k := 0, g.DB.Kinds["cho"]
	if cat == nil {
		i, k = 1, g.DB.Kinds["meo"]
	}
	s.Greet(p)
	g.Ask(p, "", fmt.Sprintf("Lứa %s mới lại mở mắt rồi. Lần này tôi xin %s xu tiền sữa. Cậu nuôi thêm một đứa không?", data.Lower(k.Young), Xu(k.Cost)), []string{"Nuôi thêm một đứa", "Nói chuyện chút", "Để sau"}, func(n int) {
		switch {
		case n == 1:
			chat()
		case n == 2:
			end()
		case s.Money < k.Cost:
			g.Snd.Play("sai")
			g.Say(p, "", "Chưa đủ tiền thì để đó. Tụi nó còn bú mẹ mà, không vội.", end)
		default:
			s.Money -= k.Cost
			g.take(p, i, end)
		}
	})
	return true
}

// ---------------------------------------------------------------- the book of animals

// stock lists every animal of the farm, with a card for the chosen one and what can be done with it.
type stock struct {
	cur  int
	act  int // chosen action, -1 while choosing an animal
	hits hits
}

const stockCols, stockRows, stockStep = 4, 6, 44 // the last one in pixels

func newStock(g *Game, b *sim.Beast) *stock {
	q := &stock{act: -1}
	for i, c := range g.S.Beasts {
		if c == b {
			q.cur, q.act = i, 0
		}
	}
	g.Snd.Play("mo")
	return q
}

// choice is one thing to do on a card. do = nil: only shown.
type choice struct {
	name string
	do   func()
}

func (q *stock) acts(g *Game, b *sim.Beast) (l []choice) {
	k := g.S.Of(b)
	a := g.W.Of(b)
	near := a != nil && a.Map == g.W.Me.Map && math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y) < 220
	if k.House == "" {
		l = append(l, choice{map[bool]string{true: "Bảo ở nhà", false: "Rủ đi theo"}[b.Out], func() {
			g.Pop()
			b.Out = !b.Out
			g.W.Follow(a)
			a.Tell("y")
			g.voice(a)
		}})
	}
	if k.ID == "cho" && g.S.Grown(b) {
		for _, t := range g.DB.Tricks {
			switch n := b.Tricks[t.ID]; {
			case b.Knows(t.ID) && t.ID != "dan":
				l = append(l, choice{"Ra lệnh: " + data.Lower(t.Name), func() { g.Pop(); g.perform(a, t.ID, near) }})
			case b.Knows(t.ID):
			case b.Hearts() < t.Hearts:
				l = append(l, choice{fmt.Sprintf("Dạy %s: cần %d tim", data.Lower(t.Name), t.Hearts), nil})
			default:
				l = append(l, choice{fmt.Sprintf("Dạy %s: %d%%", data.Lower(t.Name), n), func() { g.Pop(); g.teach(a, t, near) }})
			}
		}
	}
	l = append(l, choice{"Trò chuyện", func() {
		if g.Pop(); !near || !g.S.Confide(b) {
			g.Snd.Play("sai")
			g.Note(b.Name+map[bool]string{true: " nghe đủ chuyện hôm nay rồi.", false: " ở xa quá, không nghe thấy."}[near], gfx.Sprite{})
			return
		}
		a.Rest(world.Standing, 120)
		a.Tell("nhac")
		g.voice(a)
		g.Tell(strings.ReplaceAll(g.pickText("*tam_su"), "%s", b.Name), nil)
	}})
	return append(l, choice{"Đổi tên", func() {
		g.Pop()
		g.christen(k, b.Coat, !g.S.Grown(b), "Gọi "+b.Name+" bằng tên mới.", func(s string) { b.Name = s })
	}})
}

func (g *Game) teach(a *world.Animal, t data.Trick, near bool) {
	b := a.B
	if !near {
		g.Snd.Play("sai")
		g.Note(b.Name+" ở xa quá, không nghe thấy.", gfx.Sprite{})
		return
	}
	n := g.S.Teach(b, t.ID)
	if n == 0 {
		g.Snd.Play("sai")
		a.Tell("mo_hoi")
		g.Note(b.Name+" chán rồi, mai học tiếp.", gfx.Sprite{})
		return
	}
	if !b.Knows(t.ID) {
		g.perform(a, t.ID, near)
		g.Note(fmt.Sprintf("%s tập %s: %d%%", b.Name, data.Lower(t.Name), b.Tricks[t.ID]), g.portrait(a.K, a.Coat, false))
		return
	}
	g.perform(a, t.ID, near)
	g.Snd.Play("vang")
	word := b.Name + " thuộc bài rồi: " + data.Lower(t.Name) + "."
	switch t.ID {
	case "sua":
		word += " Từ nay chó hoang hết dám bén mảng."
	case "dan":
		word += " Cứ năm rưỡi chiều là nó tự lùa cả đàn về chuồng."
	}
	g.Tell(word, nil)
}

func (g *Game) perform(a *world.Animal, trick string, near bool) {
	if !near {
		g.Snd.Play("sai")
		g.Note(a.B.Name+" ở xa quá, không nghe thấy.", gfx.Sprite{})
		return
	}
	switch trick {
	case "ngoi":
		a.Rest(world.Sitting, 300)
	case "nam":
		a.Rest(world.Lying, 300)
	default:
		a.Rest(world.Standing, 90)
		a.Tell("cham")
		g.Snd.Play("gau")
	}
}

func (q *stock) Update(g *Game) {
	all, in := g.S.Beasts, &g.In
	if g.turnPage(q.hits, 1) {
		return
	}
	if g.hit(BFolk) && !in.Click {
		g.Pop()
		g.Snd.Play("dong")
		return
	}
	if g.hit(BBack) || len(all) == 0 && g.hit(BOk) && !in.Click {
		if g.Snd.Play("dong"); q.act >= 0 {
			q.act = -1
			return
		}
		g.Pop()
		return
	}
	if in.Moved {
		switch i := q.hits.at(in.MX, in.MY); {
		case i >= 500 && i < 900:
			if q.act = i - 500; in.Click {
				q.press(g)
				return
			}
		case i >= 0 && i < len(all) && in.Click:
			q.cur, q.act = i, -1
			g.Snd.Play("chon")
			return
		}
		if in.Click {
			return
		}
	}
	if len(all) == 0 {
		return
	}
	old, oa := q.cur, q.act
	if q.act >= 0 {
		n := len(q.acts(g, all[q.cur]))
		switch {
		case g.rep(BUp):
			q.act = (q.act + n - 1) % n
		case g.rep(BDown):
			q.act = (q.act + 1) % n
		case g.hit(BLeft):
			q.act = -1
		case g.hit(BOk):
			q.press(g)
			return
		}
	} else {
		switch {
		case g.rep(BLeft) && q.cur > 0:
			q.cur--
		case g.rep(BRight) && q.cur+1 < len(all):
			q.cur++
		case g.rep(BUp) && q.cur >= stockCols:
			q.cur -= stockCols
		case g.rep(BDown):
			q.cur = lower(q.cur, stockCols, len(all))
		case g.hit(BOk):
			q.act = 0
		}
	}
	if old != q.cur || oa != q.act {
		g.Snd.Play("chon")
	}
}

func (q *stock) press(g *Game) {
	l := q.acts(g, g.S.Beasts[q.cur])
	if q.act < len(l) && l[q.act].do != nil {
		l[q.act].do()
		return
	}
	g.Snd.Play("sai")
}

func (q *stock) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	q.hits = q.hits[:0]
	g.bookTabs(&q.hits, 1)
	p.Board(410, 18, 216, 330)
	q.feed(g)
	all := s.Beasts
	if len(all) == 0 {
		p.TC("Nông trại chưa có con vật nào.", 207, 160, sub)
		p.TC("Gà vịt ở trại cô Mơ, trâu bò ở trại ông Nghé.", 207, 176, sub)
		return
	}
	q.cur = min(q.cur, len(all)-1)
	top := max(0, min(q.cur/stockCols-stockRows/2, (len(all)+stockCols-1)/stockCols-stockRows)) * stockCols
	for i := top; i < len(all) && i < top+stockCols*stockRows; i++ {
		b, k := all[i], s.Of(all[i])
		x, y := 26+(i-top)%stockCols*90, 52+(i-top)/stockCols*stockStep
		e, f := edge, paper
		if i == q.cur {
			e, f = gfx.RGB(0xe0862e), gold
		}
		p.Fill(x, y, 87, 42, e)
		p.Fill(x+1, y+1, 85, 40, f)
		pic := g.portrait(k, b.Coat, !s.Grown(b))
		if pic.H > 34 {
			pic = g.A.Small(pic, 34)
		}
		p.Draw(pic, x+20-pic.W/2, y+38-pic.H)
		p.Flat(clip(g.A.F, b.Name, 44), x+40, y+6, ink, gfx.Left)
		n := b.Hearts()
		p.Fill(x+40, y+19, 42, 4, gfx.RGB(0xd8b48c))
		p.Fill(x+40, y+19, 42*n/10, 4, red)
		ic := x + 40
		for _, m := range q.marks(g, b) {
			p.Draw(g.A.S(m), ic, y+25)
			ic += 17
		}
		q.hits.add(x, y, 90, stockStep, i)
	}
	p.Scroll(391, 52, stockRows*stockStep-4, top/stockCols, stockRows, (len(all)+stockCols-1)/stockCols)
	q.card(g, all[q.cur])
}

// feed is the foot of the page: how full the barns are, what there is to eat, and for how long.
func (q *stock) feed(g *Game) {
	p, s := &g.P, g.S
	for i, r := range [2][3]string{{"Gà vịt", "chuong_ga", "Cám"}, {"Gia súc", "chuong_bo", "Cỏ khô"}} {
		y := 318 + 13*i
		p.T(fmt.Sprintf("%s %d/%d", r[0], len(s.Herd(r[1])), s.Cap(r[1])), 26, y, sub)
		n, trough, days := s.Lasts(r[1])
		p.T(fmt.Sprintf("%s: kho %d, máng %d", r[2], n, trough), 118, y, ink)
		switch {
		case days == 0:
			p.TR("không đủ cho hôm nay", 389, y, red)
		case days > 0:
			p.TR(fmt.Sprintf("đủ %d ngày", days), 389, y, map[bool]gfx.Color{true: red, false: green}[days < 3])
		}
	}
}

// marks are the little signs of what an animal wants today.
func (q *stock) marks(g *Game, b *sim.Beast) (l []string) {
	k := g.S.Of(b)
	if b.Sick > 0 {
		l = append(l, "i/thuoc_thu_y")
	} else if b.Hungry > 0 {
		l = append(l, map[string]string{"cam": "i/cam_ga", "co": "i/co_kho"}[k.Feed])
	}
	if g.S.Ready(b) {
		l = append(l, "i/"+k.Give)
	}
	return l
}

func clip(f *gfx.Font, s string, w int) string {
	r := []rune(s)
	for len(r) > 0 && f.Width(string(r)) > w {
		r = r[:len(r)-1]
	}
	return string(r)
}

func (q *stock) card(g *Game, b *sim.Beast) {
	p, s, k := &g.P, g.S, g.S.Of(b)
	const x, w = 424, 188
	l := q.acts(g, b)
	tall, step := 104, 19
	if len(l) > 5 { // a dog has much to learn: the picture makes room
		tall, step = 70, 17
	}
	p.Fill(x, 34, w, tall, gfx.RGB(0xcdeeb0))
	p.T("Đã gặp", x+4, 38, sub)
	for i, c := range s.Noticed(k) { // in the corner: the coats of this kind he has met so far
		q := g.A.Small(g.portrait(k, c, false), 13)
		p.Draw(q, x+13+i%2*20-q.W/2, 65+i/2*15-q.H)
	}
	pic := g.A.Twice(g.portrait(k, b.Coat, !s.Grown(b)))
	if pic.H*2 < tall-2 {
		pic = g.A.Twice(pic)
	}
	y, mid := 34+tall, max(518, x+48+pic.W/2) // a horse makes room for the corner
	p.Oval(mid, y-8, pic.W/2-4, 4, night, 60)
	p.Draw(pic, mid-pic.W/2, y-5-pic.H)
	p.Fill(x, y-1, w, 1, edge)
	p.BigLeaf(518, y-6, b.Name)
	kind := k.Name
	if !s.Grown(b) {
		kind = k.Young
	}
	if c := k.Colour[b.Coat]; c != "" {
		kind += " " + c
	}
	p.TC(fmt.Sprintf("%s, %d ngày tuổi", kind, b.Age+1), 518, y+28, sub)
	p.Hearts(458, y+42, b.Hearts())
	y += 60
	row := func(a string, c gfx.Color) {
		for _, l := range g.A.F.Wrap(a, w) {
			p.T(l, x, y, c)
			y += 13
		}
	}
	switch {
	case b.Sick > 0:
		row(fmt.Sprintf("Ốm %d ngày rồi, cần thuốc thú y.", b.Sick), red)
	case b.Hungry > 0:
		row(fmt.Sprintf("Nhịn đói %d ngày.", b.Hungry), red)
	default:
		t := "Khỏe mạnh"
		if b.Petted {
			t += ", hôm nay đã được vuốt"
			if b.Brushed {
				t += " và chải lông"
			}
		}
		row(t+".", green)
	}
	if !s.Grown(b) {
		row(fmt.Sprintf("Còn %d ngày nữa thì lớn.", k.Grow-b.Age), ink)
	}
	if b.Mom != "" {
		t := "Con của " + b.Mom
		if b.Dad != "" {
			t += " và " + b.Dad
		}
		switch {
		case b.Like != "":
			t += ", lông giống hệt bà là " + b.Like
		case b.Gran != "":
			t += ", cháu của " + b.Gran
		}
		row(t+".", ink)
	}
	if b.Away {
		row("Đang ở trại ông Nghé.", ink)
	}
	if b.Due > 0 {
		row(fmt.Sprintf("Đang mang thai, còn %d ngày.", b.Due), ink)
	}
	if b.Nest > 0 {
		row(fmt.Sprintf("Đang ngồi ổ, còn %d ngày thì trứng nở.", s.Nests[b.Nest-1].Days), ink)
	} else if k.Give != "" && s.Grown(b) && b.Sick == 0 {
		what, grade := data.Lower(g.DB.Items[k.Give].Name), [4]string{"thường", "ngon", "hảo hạng", "vàng"}[b.Grade()]
		switch {
		case k.How == "nhat" && k.Every == 1:
			row("Mỗi ngày một "+what+", hạng "+grade+".", ink)
		case s.Ready(b):
			row("Đang có "+what+", hạng "+grade+".", ink)
		default:
			row(fmt.Sprintf("Còn %d ngày nữa có %s, hạng %s.", b.Wait, what, grade), ink)
		}
	}
	if n := s.Count["dia"]; k.ID == "cho" && n > 0 {
		row(fmt.Sprintf("Bắt đĩa xa nhất %d bước.", n), ink)
	}
	Y := 340 - len(l)*step
	for i, c := range l {
		sel := i == q.act
		p.Button(x, Y+i*step, w, step-2, c.name, sel)
		if sel {
			p.Draw(g.A.S("u/chuon"), x-9, Y+i*step-1)
		}
		q.hits.add(x, Y+i*step, w, step-1, 500+i)
	}
}

// ---------------------------------------------------------------- the disc

// disc is a flight of the bamboo disc and the dog after it.
type disc struct {
	x, y, z float64
	vx, vy  float64
	t, last int // frames flown, frames of the whole flight
	x0, y0  float64
	dog     *world.Animal
	leap    int  // frames since the call, 0 = none
	luck    bool // it leaps in time without being called
	stage   int  // 0 flying, 1 the dog has it and comes back
	caught  bool
}

const (
	leapT = 16 // frames of a leap: the dog snaps at the top of it
	early = 19 // frames before the landing when the first good call can come, and the last one
	late  = 10
)

// catcher is the dog that is to fetch the disc: the nearest one that is old enough, else any.
func (g *Game) catcher() *sim.Beast {
	best, near := g.S.Pet("cho"), 1e9
	for _, a := range g.W.Herd {
		if d := math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y); a.B != nil && a.K.ID == "cho" && !a.Young && a.B.Sick == 0 && a.Map == g.W.Me.Map && d < near {
			best, near = a.B, d
		}
	}
	return best
}

// throw sends the disc off; the better the dog knows the game, the farther it dares to follow.
func (p *play) throw(g *Game) {
	b := g.catcher()
	a := (*world.Animal)(nil)
	if b != nil {
		a = g.W.Of(b)
	}
	m := g.W.Maps[g.W.Me.Map]
	switch {
	case b == nil:
		g.Note("Ném cho ai bắt bây giờ?", g.A.S("i/dia"))
		return
	case !m.Outdoor:
		g.Note("Ra ngoài kia rộng hơn.", g.A.S("i/dia"))
		return
	case !g.S.Grown(b):
		g.Note(b.Name+" còn nhỏ, chạy còn vấp.", g.A.S("i/dia"))
		return
	case a.Map != m.ID || math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y) > 260 || b.Sick > 0:
		g.Note(b.Name+" không ở gần đây.", g.A.S("i/dia"))
		return
	}
	me := &g.W.Me
	far := 90 + float64(b.Tricks["dia"]) + hash(g.T)*30
	d := &disc{x: me.X, y: me.Y, z: 22, x0: me.X, y0: me.Y, dog: a, last: int(far / 2.3), luck: hash(g.T*3) < .15+float64(b.Tricks["dia"])/160}
	d.vx, d.vy = world.DX[me.Dir]*far/float64(d.last), world.DY[me.Dir]*far/float64(d.last)
	p.disc, p.tool, p.act = d, "", 0
	a.Pose = world.Standing
	g.Snd.Play("vung")
}

// fetch plays one frame of the game. A call just before the disc comes down makes the dog leap for it.
func (p *play) fetch(g *Game) {
	d, m := p.disc, g.W.Maps[g.W.Me.Map]
	b := d.dog.B
	d.dog.Keep()
	run := func(x, y, sp float64) bool {
		q := math.Hypot(x-d.dog.X, y-d.dog.Y)
		if q < sp+1 {
			return true
		}
		d.dog.Trot((x-d.dog.X)/q*sp, (y-d.dog.Y)/q*sp)
		return false
	}
	if d.leap > 0 {
		d.leap++
		d.dog.Z = 15 * math.Sin(min(1, float64(d.leap)/leapT)*math.Pi)
	}
	if d.stage == 1 {
		d.t++
		if d.leap > 0 && d.leap < leapT {
			return
		}
		if run(g.W.Me.X-world.DX[g.W.Me.Dir]*-14, g.W.Me.Y+6, 3) || d.t > 400 {
			p.disc, d.dog.Z = nil, 0
			d.dog.Rest(world.Sitting, 200)
			d.dog.Tell("tim")
			g.voice(d.dog)
		}
		return
	}
	d.t++
	if x, y := d.x+d.vx, d.y+d.vy; !m.Solid(int(x), int(y)) || d.z > 16 && x > 8 && y > 40 && x < float64(m.W*16-8) && y < float64(m.H*16-8) {
		d.x, d.y = x, y
	}
	k := float64(d.t) / float64(d.last)
	d.z = 20*(1-k) + 34*math.Sin(k*math.Pi)
	if d.t > 8 {
		run(d.x, d.y+2, 2.9)
	}
	if d.leap == 0 && (g.hit(BOk) && d.t > 12 || d.luck && d.t == d.last-(early+late)/2) {
		d.leap = 1
		g.Snd.Play("gau")
	}
	good := d.leap == leapT/2 && d.z < 27 && math.Hypot(d.x-d.dog.X, d.y-d.dog.Y) < 26
	if d.t < d.last && !good {
		return
	}
	steps := int(math.Hypot(d.x-d.x0, d.y-d.y0) / 8)
	if b.Tricks == nil {
		b.Tricks = map[string]int{}
	}
	d.stage, d.t = 1, 0
	if d.caught = good; d.caught {
		b.Tricks["dia"] = min(100, b.Tricks["dia"]+4)
		b.Warm(3)
		word := fmt.Sprintf("%s bắt gọn! %d bước.", b.Name, steps)
		if steps > g.S.Count["dia"] {
			g.S.Count["dia"] = steps
			word = fmt.Sprintf("%s bắt gọn! %d bước, xa nhất từ trước tới giờ.", b.Name, steps)
		}
		g.Snd.Play("thich")
		g.Note(word, g.A.S("i/dia"))
		return
	}
	b.Tricks["dia"] = min(100, b.Tricks["dia"]+1)
	g.Snd.Play("dat")
	g.Note(map[bool]string{true: b.Name + " nhảy sớm quá.", false: b.Name + " nhặt đĩa dưới đất."}[d.leap > 0], g.A.S("i/dia"))
}

func (p *play) drawDisc(g *Game) {
	d, v := p.disc, g.View
	s := g.A.S("p/dia_bay")
	x, y := int(d.x-g.cam[0]), int(d.y-g.cam[1])
	if d.stage == 1 { // in the dog's mouth
		x, y = int(d.dog.X-g.cam[0])+int(world.DX[d.dog.Dir]*13), int(d.dog.Y-g.cam[1]-d.dog.Z)
		v.Draw(s, x-4, y-13)
		return
	}
	v.Oval(x, y, 4, 1, night, 70)
	v.Draw(s, x-4, y-int(d.z)-2-g.T/3%2)
	if k := d.last - d.t; k <= early && k >= late && d.leap == 0 { // now
		X, Y := g.board(d.x, d.y-d.z-26)
		g.P.Key(X-4, Y, g.keyName(BOk))
	}
}

// ---------------------------------------------------------------- the horse and the buffalo

// mount climbs into the saddle; out of the stable first, if need be.
func (p *play) mount(g *Game, a *world.Animal) {
	p.way, p.still = nil, -120
	if g.W.Maps[a.Map].Outdoor {
		g.W.Mount(a)
		g.voice(a)
		return
	}
	g.Snd.Play("cua")
	g.Fade(func() {
		g.W.Place("nong_trai", "chuong_ngua")
		a.Map, a.X, a.Y = "nong_trai", g.W.Me.X, g.W.Me.Y
		g.W.Mount(a)
		g.voice(a)
	})
}

// harness puts the buffalo before the plough or the cart.
func (p *play) harness(g *Game, a *world.Animal) {
	g.Ask(nil, "", "Cho "+a.B.Name+" kéo gì?", []string{"Kéo cày", "Kéo xe", "Thôi, để nó gặm cỏ"}, func(i int) {
		if i > 1 {
			return
		}
		p.way, p.still = nil, -120
		g.voice(a)
		if i == 0 && g.S.Count["day_cay"] == 0 {
			g.S.Count["day_cay"] = 1
			g.Note("Cứ đi trên ruộng là đất lật lên ba luống.", g.A.S("v/cay_trau.trai"))
		}
		if i == 1 && g.S.Count["day_xe"] == 0 {
			g.S.Count["day_xe"] = 1
			g.Note("Gỗ, đá, quặng nhặt được chất thẳng lên xe.", g.A.S("i/go"))
		}
		if g.W.Maps[a.Map].Outdoor {
			g.W.Harness(a, i == 0)
			return
		}
		g.Snd.Play("cua")
		g.Fade(func() {
			g.W.Harness(a, i == 0)
			g.W.Place("nong_trai", "chuong_bo")
		})
	})
}

// furrow turns the earth under the ploughman's feet, three rows at a time.
func (p *play) furrow(g *Game) {
	me := &g.W.Me
	tx, ty := int(me.X)>>4, int(me.Y-4)>>4
	at := [3]int{tx, ty, int(me.Dir)}
	if at == p.last || me.Map != "nong_trai" {
		return
	}
	p.last = at
	dx, dy := int(world.DX[me.Dir]), int(world.DY[me.Dir])
	done := g.S.Furrow(g.S.Plot(me.Map), [2]int{tx, ty}, [2]int{tx + dy, ty + dx}, [2]int{tx - dy, ty - dx})
	if len(done) == 0 {
		return
	}
	g.Snd.Play("cuoc")
	for _, t := range done {
		p.burst(float64(t[0]*16+8), float64(t[1]*16+8), 5, gfx.RGB(0xb57442), gfx.RGB(0xe8ae72))
	}
}

// drawTeam is the plough between the buffalo and the ploughman, or the cart behind it.
func (g *Game) drawTeam(cx, cy int, add func(int, func())) {
	v, w := g.View, g.W
	rope := gfx.RGB(0x8a5a34)
	a := w.Team
	if w.Plough {
		me := &w.Me
		s, fl := g.A.S("v/cay_trau."+[4]string{"xuong", "len", "trai", "trai"}[me.Dir]), me.Dir == world.Right
		x, y := int(me.X+world.DX[me.Dir]*17)-cx, int(me.Y+world.DY[me.Dir]*13)-cy
		add(int(me.Y)+map[world.Dir]int{world.Up: -6}[me.Dir]+1, func() {
			switch me.Dir {
			case world.Left, world.Right:
				q := int(me.X+world.DX[me.Dir]*24) - cx
				b := int(a.X-world.DX[me.Dir]*18) - cx
				v.Fill(min(q, b), y-12, max(q, b)-min(q, b), 1, rope)
			}
			v.DrawEx(s, x-s.W/2, y+1-s.H, fl, 255)
		})
		return
	}
	c := &w.Cart
	if c.Map != a.Map {
		return
	}
	d := [4]string{"xuong", "len", "trai", "trai"}[c.Dir]
	s := g.A.S(fmt.Sprintf("v/xe_trau.%s%d", d, int(c.Walk/7)%2))
	x, y := int(c.X)-cx, int(c.Y)-cy
	left := x - s.W/2
	switch c.Dir {
	case world.Left:
		left = x - 30
	case world.Right:
		left = x - 16
	}
	add(int(c.Y), func() {
		v.Oval(x, y, 17, 4, night, 62)
		v.DrawEx(s, left, y+2-s.H, c.Dir == world.Right, 255)
	})
}

// rider draws the player on horseback.
func (g *Game) rider(b *world.Body, cx, cy int, shadow func(x, y, rx, ry int)) {
	v := g.View
	x, y := int(b.X)-cx, int(b.Y)-cy
	h, fl := g.beast(&world.Animal{Body: world.Body{Dir: b.Dir, Walk: b.Walk * .55, Go: b.Go}, K: g.W.Ride.K, Coat: g.W.Ride.Coat, B: g.W.Ride.B})
	me, mf := g.A.Me(b.Dir, 0, Hatted)
	bob := 0
	if b.Go {
		bob = int(b.Walk/16) % 2
	}
	shadow(int(b.X), int(b.Y), map[bool]int{true: 21, false: 10}[b.Dir > world.Up], 4)
	horse := func() { v.DrawEx(h, x-h.W/2, y+2-h.H, fl, 255) }
	body := func(dx, top, rows int) { v.DrawEx(me.Sub(0, 0, me.W, rows), x-15+dx, y-top-bob, mf, 255) }
	switch b.Dir {
	case world.Down:
		body(0, 71, 37)
		horse()
	case world.Up:
		horse()
		body(0, 61, 37)
	default:
		s := int(world.DX[b.Dir])
		horse()
		body(-s*3, 60, 33)
		for i := range 10 { // the leg on this side
			X, Y := x-s*3-2+i*s/4, y-29-bob+i
			v.Fill(X-1, Y, 6, 1, dark)
			v.Fill(X, Y, 4, 1, map[bool]gfx.Color{true: gfx.RGB(0xc8553a), false: gfx.RGB(0x8a5236)}[i < 7])
		}
		v.Fill(x-s*3-3+2*s, y-19-bob, 7, 1, dark)
	}
}
