package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
)

// need is one thing an offer asks for.
type need struct {
	icon       gfx.Sprite
	name       string
	have, want int
}

// offer is one line of a workshop's list: what it is, what it takes, what happens.
type offer struct {
	icon  gfx.Sprite
	name  string
	note  string
	desc  string
	needs []need
	cost  int
	verb  string
	done  string        // what the master says when it is agreed
	do    func() string // "" = agreed, else why not
	pic   gfx.Sprite    // the thing itself, in full size
	area  int           // tiles of a charged stroke to show, by level
}

type benchTab struct {
	name  string
	list  func(g *Game) []offer
	open  func(g *Game)        // a tab that is another board altogether
	foot  func(g *Game) string // a line under the list
	shelf []string             // what stands behind the master
}

// bench is a craftsman's counter: offers on the left, what the chosen one takes on the right.
// Without a master it is a board of one's own, like the recipe book, and has a title instead.
type bench struct {
	title string
	who   *data.Person
	then  func()
	tabs  []benchTab
	tab   int
	cur   int
	all   []offer
	word  string
	hits  hits
}

func newBench(g *Game, who *data.Person, word string, then func(), tab int, tabs ...benchTab) *bench {
	b := &bench{who: who, word: word, then: then, tab: tab, tabs: tabs}
	b.load(g)
	g.Snd.Play("mo")
	return b
}

func (b *bench) Covers() bool { return true }

func (b *bench) load(g *Game) {
	b.all = b.tabs[b.tab].list(g)
	b.cur = max(0, min(b.cur, len(b.all)-1))
}

func (b *bench) turn(g *Game, tab int) {
	if f := b.tabs[tab].open; f != nil {
		g.Pop()
		f(g)
		return
	}
	b.tab, b.cur = tab, 0
	b.load(g)
	g.Snd.Play("chon")
}

func (b *bench) agree(g *Game) {
	if len(b.all) == 0 {
		return
	}
	o := b.all[b.cur]
	if o.do == nil {
		g.Snd.Play("sai")
		return
	}
	if why := o.do(); why != "" {
		g.Snd.Play("sai")
		if b.word = why; b.who == nil {
			g.Note(why, gfx.Sprite{})
		}
		return
	}
	if b.word = o.done; b.who != nil {
		g.Snd.Play("tien")
	}
	b.load(g)
}

func (b *bench) Update(g *Game) {
	in := &g.In
	if in.Click {
		switch id := b.hits.at(in.MX, in.MY); {
		case id >= 1000:
			b.turn(g, id-1000)
		case id == 900:
			b.agree(g)
		case id >= 0 && id == b.cur:
			b.agree(g)
		case id >= 0:
			b.cur = id
			g.Snd.Play("chon")
		}
		return
	}
	old := b.cur
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		if b.then != nil {
			b.then()
		}
		return
	case g.hit(BNext) && len(b.tabs) > 1:
		b.turn(g, (b.tab+1)%len(b.tabs))
		return
	case g.hit(BPrev) && len(b.tabs) > 1:
		b.turn(g, (b.tab+len(b.tabs)-1)%len(b.tabs))
		return
	case g.hit(BOk):
		b.agree(g)
		return
	case g.rep(BLeft) && b.cur%2 == 1:
		b.cur--
	case g.rep(BRight) && b.cur%2 == 0 && b.cur+1 < len(b.all):
		b.cur++
	case (g.rep(BUp) || in.Wheel > 0) && b.cur > 1:
		b.cur -= 2
	case g.rep(BDown) || in.Wheel < 0:
		b.cur = lower(b.cur, 2, len(b.all))
	}
	if old != b.cur {
		g.Snd.Play("chon")
	}
}

func (b *bench) Draw(g *Game) {
	p := &g.P
	b.hits = b.hits[:0]
	const sx, sw = 8, 392
	sy, rows := 100, 6
	if b.who != nil {
		g.counter(b.who, b.word, b.tabs[0].shelf)
	} else {
		g.tiles()
		sy, rows = 30, 8
	}
	sh := 352 - sy
	p.Board(sx, sy, sw, sh)
	if b.who == nil {
		p.BigLeaf(sx+sw/2, sy-24, b.title)
	}
	x := sx + 14
	for i, t := range b.tabs {
		w := p.Tab(x, sy+16, t.name, i == b.tab)
		b.hits.add(x, sy+16, w, 16, 1000+i)
		x += w + 3
	}
	p.Fill(sx+10, sy+32, sw-20, 2, gfx.RGB(0x4a9a44))
	if f := b.tabs[b.tab].foot; f != nil {
		p.T(f(g), sx+16, sy+sh-20, sub)
	}
	if len(b.all) == 0 {
		p.TC("Hôm nay không có gì ở mục này.", sx+sw/2, sy+100, sub)
		return
	}
	top := max(0, min(b.cur/2-rows/2, (len(b.all)+1)/2-rows)) * 2
	for i := top; i < len(b.all) && i < top+rows*2; i++ {
		o := &b.all[i]
		x, y, w := sx+12+i%2*185, sy+38+(i-top)/2*35, 182
		p.Row(x, y, w, i == b.cur)
		p.Slot(x+3, y+3, 26, false, false, 0)
		p.Fit(o.icon, x+3, y+3, 26)
		p.Flat(o.name, x+36, y+6, ink, gfx.Left)
		if o.cost > 0 {
			p.Draw(g.A.S("i/xu"), x+35, y+17)
			p.Flat(Xu(o.cost), x+49, y+19, red, gfx.Left)
		}
		p.Flat(o.note, x+w-6, y+19, sub, gfx.Right)
		b.hits.add(x, y, w, 33, i)
		if i == b.cur {
			p.Draw(g.A.S("u/chuon"), x-9, y-4)
		}
	}
	p.Scroll(sx+sw-11, sy+38, rows*35-4, top/2, rows, (len(b.all)+1)/2)
	b.detail(g, sy, &b.all[b.cur])
}

// detail is the right-hand board about the chosen offer.
func (b *bench) detail(g *Game, y int, o *offer) {
	p := &g.P
	const x, w = 408, 224
	h := 352 - y
	p.Board(x, y, w, h)
	p.Slot(x+14, y+16, 44, false, false, 0)
	p.Fit(g.A.Twice(o.icon), x+14, y+16, 44)
	ty := y + 18
	for _, l := range g.A.F.Wrap(o.name, w-84) {
		p.T(l, x+66, ty, ink)
		ty += 14
	}
	if o.note != "" {
		p.T(o.note, x+66, ty+2, gfx.RGB(0xc8782c))
	}
	ty = y + 68
	for _, l := range g.A.F.Wrap(o.desc, w-32) {
		p.T(l, x+16, ty, sub)
		ty += 14
	}
	ty += 4
	needs := o.needs
	if o.cost > 0 {
		needs = append(needs[:len(needs):len(needs)], need{g.A.S("i/xu"), "Tiền", g.S.Money, o.cost})
	}
	for _, n := range needs {
		p.Slot(x+16, ty, 20, false, false, 0)
		p.Fit(n.icon, x+16, ty, 20)
		p.T(n.name, x+42, ty+6, ink)
		c := green
		if n.have < n.want {
			c = red
		}
		p.TR(Xu(n.have)+" / "+Xu(n.want), x+w-16, ty+6, c)
		ty += 22
	}
	foot := y + h - 14
	if o.verb != "" {
		foot -= 30
	}
	if q := o.pic; q.Ok() {
		if q.H*2 < foot-ty-12 && q.W*2 < w-40 {
			q = g.A.Twice(q)
		}
		if n := min(foot-ty-8, w-40) * max(q.W, q.H) / q.H; q.H > foot-ty-8 && n > 40 {
			q = g.A.Small(q, n)
		}
		if q.H < foot-ty-6 {
			p.Oval(x+w/2, ty+(foot-ty+q.H)/2-1, q.W/2, 4, night, 40)
			p.Draw(q, x+(w-q.W)/2, ty+(foot-ty-q.H)/2)
		}
	}
	if o.area > 0 {
		cx, cy := x+w/2, foot-18
		tiles, far := sim.Area(o.area, 0, 0, 0, -1), 1
		for _, t := range tiles {
			far = max(far, -t[1])
		}
		n := min(13, (cy-24-ty)/far) // from over his hat up to the prices
		for _, t := range tiles {
			X, Y := cx-n/2+t[0]*n, cy-23+t[1]*n
			p.Fill(X, Y, n-1, n-1, gfx.RGB(0x9c6440))
			p.Fill(X+1, Y+1, n-3, n-3, gfx.RGB(0xd09a64))
			for k := 2; k < n-3; k += 3 {
				p.Fill(X+2, Y+k, n-5, 1, gfx.RGB(0x9c6440))
			}
		}
		me, _ := g.A.Me(world.Up, 0, Hatted)
		p.Draw(me, cx-16, cy-24)
	}
	if o.verb != "" {
		p.RedButton(x+w/2-50, y+h-36, 100, 24, o.verb)
		b.hits.add(x+w/2-50, y+h-36, 100, 24, 900)
	}
}

// tiles is the wall of one's own kitchen, behind the boards about food.
func (g *Game) tiles() {
	a, b, c := gfx.RGB(0xdcecf0), gfx.RGB(0xf6fcff), gfx.RGB(0xb4ccd8)
	g.Still(a)
	p := &g.P
	for y := 0; y < 360; y += 24 {
		for x := 0; x < 640; x += 24 {
			p.Fill(x, y, 24, 24, a)
			p.Fill(x, y, 24, 1, b)
			p.Fill(x, y, 1, 24, b)
			p.Fill(x, y+23, 24, 1, c)
			p.Fill(x+23, y, 1, 24, c)
			if (x+y)/24%5 == 0 { // a flower on some
				for _, q := range [4][2]int{{10, 7}, {10, 13}, {7, 10}, {13, 10}} {
					p.Fill(x+q[0], y+q[1], 3, 3, gfx.RGB(0x9cc4e4))
				}
				p.Fill(x+10, y+10, 3, 3, gfx.RGB(0xf4c85c))
			}
		}
	}
}

// counter is the upper part of every shop: the wall with its shelves, the keeper and what he says, the purse and the hour.
func (g *Game) counter(who *data.Person, word string, shelf []string) {
	wall, hi, lo := gfx.RGB(0xe6b070), gfx.RGB(0xf6cc92), gfx.RGB(0xc08a50)
	g.Still(wall)
	p := &g.P
	for y := 84; y < 360; y += 9 { // brick wall
		p.Fill(0, y, 640, 9, wall)
		p.Fill(0, y, 640, 1, hi)
		p.Fill(0, y+8, 640, 1, lo)
		for x := y / 9 % 3 * 27; x < 640; x += 82 {
			p.Fill(x, y, 1, 9, lo)
			p.Fill(x+1, y+1, 1, 7, hi)
		}
	}
	bark := gfx.RGB(0x5a352c)
	p.Fill(0, 0, 640, 82, gfx.RGB(0xf7e8c2))
	p.Fill(0, 0, 640, 6, gfx.RGB(0x985532))
	p.Fill(0, 1, 640, 1, gfx.RGB(0xc98348))
	p.Fill(0, 6, 640, 1, bark)
	p.Fill(0, 7, 640, 4, gfx.RGB(0xdcc594))
	for r, sy := range [2]int{38, 70} {
		p.Fill(150, sy, 370, 1, bark)
		p.Fill(150, sy+1, 370, 3, gfx.RGB(0xd9985e))
		p.Fill(150, sy+4, 370, 1, gfx.RGB(0x7a442f))
		p.Shade(150, sy+5, 370, 4, gfx.RGB(0x8a5a34), 76)
		for i, x := 0, 158; x < 500 && len(shelf) > 0 && i < 60; i++ {
			q := g.A.Item(g.DB.Items[shelf[int(hash(i*7+r*50+len(shelf[0]))*float64(len(shelf)))]])
			if q.H <= 18 && q.W <= 20 {
				p.Draw(q, x, sy-q.H)
				x += q.W + 4 + int(hash(i+r*9)*6)
			}
		}
	}
	for _, x := range [3]int{-4, 144, 518} {
		p.Fill(x, 6, 9, 75, bark)
		p.Fill(x+1, 6, 7, 74, gfx.RGB(0xc98348))
		p.Fill(x+1, 6, 1, 74, gfx.RGB(0xeeb478))
		p.Fill(x+7, 6, 1, 74, gfx.RGB(0x985532))
	}
	p.Fill(0, 80, 640, 1, bark)
	p.Fill(0, 81, 640, 5, gfx.RGB(0xa8683e))
	p.Fill(0, 81, 640, 1, gfx.RGB(0xd9985e))
	p.Fill(0, 86, 640, 1, bark)
	b := g.A.Bust(who.Index)
	p.DrawTint(b.Sub(0, 0, b.W, 98), 29, 2, gfx.RGB(0x3a2048), 76)
	p.Draw(b.Sub(0, 0, b.W, 101), 25, -1)
	g.speech(who, word)
	g.purse()
}

// purse shows the money and the hour in the corner of a full-screen board.
func (g *Game) purse() {
	g.coins()
	p := &g.P
	p.Green(532, 39, 102, 19)
	t, part := ClockText(g.S.Clock())
	p.TC(t+" "+part+", "+data.Weekdays[g.S.Weekday()], 583, 46, ink)
}

// coins is the plate with the money in the corner, which grows with it.
func (g *Game) coins() {
	p, t := &g.P, Xu(g.S.Money)
	w := max(102, 2*g.A.F.Width(t)+48)
	p.Green(634-w, 6, w, 28)
	p.Draw(g.A.S("i/xu"), 641-w, 15)
	p.Large(t, 610, 13, ink, shd, gfx.Right)
	p.T("xu", 615, 19, sub)
}

func (g *Game) speech(who *data.Person, word string) {
	p := &g.P
	l := g.A.F.Wrap(g.Fill(who, word), 230)
	w := 0
	for _, q := range l {
		w = max(w, g.A.F.Width(q))
	}
	w += 18
	h := 11 + 14*len(l)
	x, y := 159, 12
	p.Shade(x+2, y+3, w, h, night, 76)
	p.Fill(x+1, y, w-2, h, dark)
	p.Fill(x, y+1, w, h-2, dark)
	p.Fill(x+1, y+1, w-2, h-2, white)
	for i, b := range [7]int{2, 4, 6, 8, 9, 6, 3} {
		p.Fill(x-b, y+h/2-3+i, b+1, 1, dark)
		if b > 2 && i > 0 && i < 6 {
			p.Fill(x-b+2, y+h/2-3+i, b, 1, white)
		}
	}
	for i, q := range l {
		p.Flat(q, x+9, y+8+14*i, ink, gfx.Left)
	}
}

// smith lists the tools as they are and what the next step of each takes.
func smith(g *Game) []offer {
	var o []offer
	s := g.S
	if q := s.Order; q != nil {
		i := g.DB.Tools[q.Tool][q.Tier]
		note := "đang rèn"
		if s.Day >= q.Day {
			note = "xong rồi"
		}
		o = append(o, offer{icon: g.A.Item(i), name: i.Name, note: note, desc: "Lò nhận hôm trước. " + i.Desc, verb: "Lấy đồ", done: "Đây, cầm cho chắc tay.", do: func() string {
			if s.Day < q.Day {
				return "Chưa xong đâu. " + map[bool]string{true: "Mai", false: "Ngày kia"}[q.Day-s.Day == 1] + " quay lại."
			}
			if _, ok := s.Fetch(); !ok {
				return "Túi {ban} chật cứng rồi, lấy gì mà cầm."
			}
			return ""
		}})
	}
	for _, id := range []string{"cuoc", "liem", "riu", "bua", "binh_tuoi", "can_cau"} {
		t, own := s.Tools[id]
		if !own || s.Order != nil && s.Order.Tool == id || t >= data.Best {
			continue
		}
		i, q := g.DB.Tools[id][t+1], g.DB.Tiers[t+1]
		ore := g.DB.Items[q.Ore]
		o = append(o, offer{icon: g.A.Item(i), name: i.Name, note: "đang " + map[bool]string{true: "bậc thường", false: g.DB.Tiers[t].Name}[t == 0], desc: g.gain(id, t+1), cost: s.Fee(t + 1), verb: "Nâng cấp",
			needs: []need{{g.A.Item(ore), ore.Name, s.Stock(q.Ore), q.N}},
			done:  "Để đấy cho {toi}. Hai ngày nữa quay lại lấy.", do: func() string { return s.Upgrade(id) }, area: map[bool]int{true: t + 1}[id != "can_cau"]})
	}
	return o
}

// gain says what a better tool does.
func (g *Game) gain(tool string, tier int) string {
	switch tool {
	case "can_cau":
		return [5]string{"", "Quăng xa hơn, cá lớn hơn. Dây đỡ đứt.", "Câu được cá hiếm, dây chịu căng tốt.", "Quăng tới chỗ nước sâu nhất.", "Con cá nào trong làng cũng kéo lên được."}[tier]
	case "binh_tuoi":
		return g.DB.Tiers[tier].Desc + fmt.Sprintf(" Chứa đủ nước cho %d ô.", 20+15*tier)
	case "bua":
		return g.DB.Tiers[tier].Desc + [5]string{"", "", " Đập vỡ đá cứng.", " Đập vỡ tảng đá lớn.", ""}[tier]
	case "riu":
		return g.DB.Tiers[tier].Desc + [5]string{"", "", " Bổ được gốc cây to.", "", ""}[tier]
	}
	return g.DB.Tiers[tier].Desc
}

// fetched reminds that nothing heavy has to be carried here.
func fetched(*Game) string { return "Tính cả đồ cất trong rương ở nhà." }

func jewels(g *Game) []offer {
	var o []offer
	s := g.S
	for _, j := range g.DB.JewelL {
		i := g.DB.Items[j.ID]
		q := offer{icon: g.A.Item(i), name: j.Name, desc: j.Desc, cost: j.Fee, verb: "Đặt làm", done: "Xong. Đeo hay tặng ai thì tùy {ban}.", do: func() string { return s.Craft(j) }}
		if j.Ease > 0 {
			q.note = fmt.Sprintf("đỡ tốn %d%% sức", j.Ease)
		}
		for _, n := range j.Order {
			m := g.DB.Items[n]
			q.needs = append(q.needs, need{g.A.Item(m), m.Name, s.Stock(n), j.Needs[n]})
		}
		o = append(o, q)
	}
	return o
}

// builds is what the carpenters can raise now.
func builds(g *Game) []offer {
	var o []offer
	s := g.S
	if s.Job != nil {
		for _, p := range g.DB.Projects {
			if p.ID == s.Job.ID {
				o = append(o, offer{icon: g.A.S("i/riu"), name: p.Name, note: fmt.Sprintf("còn %d ngày", s.Job.End-s.Day), desc: "Thợ đang làm. Bão thì nghỉ tay, tạnh lại làm."})
			}
		}
		return o
	}
	wood, stone := g.DB.Items["go"], g.DB.Items["da"]
	for _, p := range s.Offers() {
		q := offer{icon: g.sitePic(p.ID), pic: g.sitePic(p.ID), name: p.Name, note: fmt.Sprintf("%d ngày", p.Days), desc: p.Desc, cost: p.Cost, verb: "Thuê thợ", done: fmt.Sprintf("Chốt. Sáng mai chú cháu {toi} xuống, %d ngày là xong.", p.Days), do: func() string { return s.Hire(p) }}
		if p.Wood > 0 {
			q.needs = append(q.needs, need{g.A.Item(wood), wood.Name, s.Stock("go"), p.Wood})
		}
		if p.Stone > 0 {
			q.needs = append(q.needs, need{g.A.Item(stone), stone.Name, s.Stock("da"), p.Stone})
		}
		o = append(o, q)
	}
	return o
}

// sitePic is the picture of a building for the carpenter's list.
func (g *Game) sitePic(id string) gfx.Sprite {
	switch id {
	case "nha2", "nha3", "nha4":
		return g.A.S(fmt.Sprintf("n/nha_minh%c.%d", id[3], g.S.Paint[2]))
	case "nha_kinh", "thay_kinh":
		return g.A.S("n/nha_kinh")
	case "guong":
		return g.A.S("v/guong0")
	case "ao":
		return g.A.S("v/cau_ao")
	case "phong_tam":
		return g.A.S("p/bon_tam")
	case "chuong_ga_lon", "chuong_bo_lon", "chuong_ngua", "nghi_nui", "nghi_bien", "nghi_che":
		return g.A.S("n/" + id)
	}
	return g.A.S("i/riu")
}

// pieces is the furniture for sale.
func pieces(g *Game) []offer {
	var o []offer
	for _, f := range g.DB.FurnL {
		if f.Cost > 0 {
			o = append(o, offer{icon: g.A.S(f.Pic), pic: g.A.S(f.Pic), name: f.Name, note: map[string]string{"tuong": "treo tường", "tham": "trải sàn"}[f.Kind], cost: f.Cost, verb: "Mua", done: "Lát nữa có người khiêng xuống tận nhà.",
				desc: "Thợ chở về tận nhà, cất trong kho. Mở rương rồi sang mục Kho nội thất để bày.", do: func() string { return g.S.BuyFurniture(f) }})
		}
	}
	return o
}

func coats(g *Game) []offer {
	var o []offer
	for k, kind := range data.CoatKinds {
		for i, c := range g.DB.Coats[kind] {
			q := offer{icon: g.A.Swatch(k, i), name: c.Name, note: [3]string{"tường", "sàn", "mái"}[k], cost: c.Cost, verb: "Đổi màu", done: "Sơn xong rồi đấy, về nhà coi thử đi.", desc: [3]string{"Quét lại tường trong nhà.", "Lát lại sàn trong nhà.", "Lợp lại mái nhà."}[k], do: func() string { return g.S.Coat(k, i) }}
			if g.S.Paint[k] == i {
				q.note, q.cost, q.do, q.verb = "đang dùng", 0, nil, ""
			}
			o = append(o, q)
		}
	}
	return o
}

// goods turns shop goods into offers, for a workshop that also sells a few things.
func goods(ids ...string) func(*Game) []offer {
	return func(g *Game) []offer {
		var o []offer
		for _, q := range g.S.Goods(ids) {
			o = append(o, offer{icon: g.A.Item(q.Item), name: q.Item.Name, desc: q.Item.Desc, cost: q.Cost, verb: "Mua", done: "Cảm ơn nhé, lần sau lại ghé!", do: func() string { return g.S.Buy(q, 1) }})
		}
		return o
	}
}
