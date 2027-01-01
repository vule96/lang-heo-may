package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
	"sort"
	"strings"
)

// ---------------------------------------------------------------- calendar and map

// calendar shows the month on bamboo and the painted village beside it.
type calendar struct {
	day   int // chosen day of the season, 1..30
	place string
	asked bool // he has chosen a place with the keys
	hits  hits
	names []string
}

func newCalendar(g *Game) *calendar {
	c := &calendar{day: g.S.Date()}
	for n := range g.A.Places {
		c.names = append(c.names, n)
	}
	sort.Strings(c.names)
	c.place = "Nông trại"
	for n, m := range placeOf {
		if m == g.W.Me.Map {
			c.place = n
		}
	}
	return c
}

// under is what the mouse points at. Names on the map stand close together: the nearest one is meant.
func (c *calendar) under(x, y int) int {
	i := c.hits.at(x, y)
	for best, q := 1<<30, 0; q < len(c.hits); q++ {
		h := c.hits[q]
		if d := abs(h.x+h.w/2-x) + 2*abs(h.y+h.h/2-y); h.id >= 100 && d < best && x >= h.x && x < h.x+h.w && y >= h.y && y < h.y+h.h {
			i, best = h.id, d
		}
	}
	return i
}

func (c *calendar) Covers() bool { return true }

// placeOf ties the names on the painted map to doors or whole maps.
var placeOf = map[string]string{"Nông trại": "nong_trai", "Xưởng mộc": "xuong_moc", "Lò rèn": "lo_ren", "Trại gà": "trai_ga", "Trại bò": "trai_bo", "Thư viện": "thu_vien", "Tạp hóa": "tap_hoa", "Phòng khám": "phong_kham", "Quán Ba Nồi": "quan_ba_noi", "Đình làng": "dinh_lang", "Bến thuyền": "ben_thuyen", "Mỏ Thác": "mo_thac", "Suối nóng": "nui", "Hồ Gương": "nui", "Đồi chè": "doi_che", "Rừng": "rung", "Xóm Trên": "xom_tren", "Xóm Nghề": "xom_nghe", "Làng Giữa": "lang_giua"}

// hamlets are names of a whole neighbourhood, not of a house in it: they are written in another colour.
var hamlets = []string{"Xóm Trên", "Xóm Nghề", "Làng Giữa"}
var placeIcon = map[string]string{"Nông trại": "n_nha", "Xưởng mộc": "n_cua", "Lò rèn": "n_ren", "Trại gà": "n_gatrai", "Trại bò": "n_botrai", "Thư viện": "n_sach", "Tạp hóa": "n_quay", "Phòng khám": "n_thuoc", "Quán Ba Nồi": "n_noi", "Đình làng": "n_dinh", "Bến thuyền": "n_thuyen", "Mỏ Thác": "n_mo", "Suối nóng": "n_nong"}
var placeNote = map[string]string{"Nông trại": "Nhà mình", "Đình làng": "Chỗ họp làng, chỗ mở hội", "Bến thuyền": "Biển, thuyền, cá tươi", "Mỏ Thác": "Hầm sau thác nước", "Suối nóng": "Ngâm một tiếng là khỏe", "Hồ Gương": "Mùa đông đóng băng", "Đồi chè": "Nhà Sương và bà Búp", "Rừng": "Nấm, măng, gỗ và nhiều thứ lạ", "Xóm Trên": "Xưởng mộc, lò gốm, nhà rối", "Xóm Nghề": "Lò rèn, trại gà, trại bò, vườn quả", "Làng Giữa": "Đình, chợ, tạp hóa, quán ăn"}

func (c *calendar) Update(g *Game) {
	if c.asked && g.hit(BOk) && !g.In.Click {
		c.leave(g)
		return
	}
	if g.hit(BBack|BMap|BOk) && !g.In.Click {
		g.Snd.Play("dong")
		g.Pop()
		return
	}
	if g.In.Moved {
		if i := c.under(g.In.MX, g.In.MY); i > 0 && i <= 30 {
			c.day = i
		} else if i >= 100 {
			if c.place = c.names[i-100]; g.In.Click {
				c.leave(g)
				return
			}
		}
	}
	d := 0
	switch {
	case g.rep(BLeft):
		d = -1
	case g.rep(BRight):
		d = 1
	case g.rep(BUp):
		d = -7
	case g.rep(BDown):
		d = 7
	case g.hit(BNext | BPrev):
		for i, n := range c.names {
			if n == c.place {
				c.place, c.asked = c.names[(i+1)%len(c.names)], true
				break
			}
		}
	}
	if n := c.day + d; d != 0 && n >= 1 && n <= 30 {
		c.day = n
		g.Snd.Play("chon")
	}
}

func (c *calendar) Draw(g *Game) {
	g.Still(gfx.RGB(0x9adcf8))
	v, p, s := g.View, &g.P, g.S
	for i, q := range [6]uint32{0x7cc8f4, 0x8cd2f6, 0x9adcf8, 0xaee6fa, 0xc0eefc, 0xd2f4fc} {
		v.Fill(0, i*60, 640, 60, gfx.RGB(q))
	}
	for i, q := range [6][2]int{{-6, 6}, {204, 12}, {262, 12}, {598, 8}, {-14, 352}, {252, 356}} { // clouds behind the boards
		x := q[0] + int(4*hash(i))
		v.Oval(x+20, q[1]+4, 22, 6, white, 255)
		v.Oval(x+14, q[1]-1, 10, 7, white, 255)
		v.Oval(x+27, q[1]-3, 9, 7, white, 255)
	}
	c.hits = c.hits[:0]
	se := s.Season()
	p.Board(8, 16, 256, 252)
	gx, gy, cw, ch := 20, 54, 33, 39
	for i := range 7 {
		q := gfx.RGB(0x58b44c)
		if i == 6 {
			q = gfx.RGB(0xe0463c)
		}
		p.Fill(gx+i*cw, gy-15, cw-1, 13, q)
		p.Flat([7]string{"T2", "T3", "T4", "T5", "T6", "T7", "CN"}[i], gx+i*cw+cw/2, gy-12, white, gfx.Center)
	}
	first := (s.Day - s.Date() + 1) % 7
	rows := (first + 29) / 7
	if rows > 4 {
		ch = 32
	}
	base := s.Day - s.Date()
	for n := 1; n <= 30; n++ {
		k := first + n - 1
		x, y := gx+k%7*cw, gy+k/7*(ch+1)
		past, now := n < s.Date(), n == s.Date()
		e, f, t := edge, paper, ink
		switch {
		case now:
			e, f, t = gfx.RGB(0xa34a24), gfx.RGB(0xffe07a), gfx.RGB(0xd8342f)
		case past:
			f, t = gfx.RGB(0xefdfb8), gfx.RGB(0xa8947c)
		}
		if k%7 == 6 {
			t = gfx.RGB(0xd8342f)
		}
		p.Fill(x, y, cw-1, ch, e)
		p.Fill(x+1, y+1, cw-3, ch-2, f)
		if ev := g.events(base + n); len(ev) > 0 {
			ic := g.A.Big(ev[0].Icon, g.A.S(ev[0].Icon))
			if ic.H > ch-6 {
				ic = g.A.S(ev[0].Icon)
			}
			a := uint32(255)
			if past {
				a = 120
			}
			if w := ev[0].Who; w != nil { // whose birthday it is
				ic = g.A.Head(w.Index, min(24, ch-13))
			}
			p.DrawEx(ic, x+(cw-1-ic.W)/2+2, y+ch-ic.H-2, false, a)
		}
		p.Text(g.A.F, fmt.Sprint(n), x+3, y+4, gfx.Style{Col: t, Bold: now})
		if n == c.day {
			p.Frame(x-1, y-1, cw+1, ch+2, gfx.RGB(0xd8342f))
		}
		c.hits.add(x, y, cw, ch+1, n)
	}
	p.BigLeaf(136, 4, "Mùa "+data.Seasons[se])
	p.Board(8, 280, 256, 72)
	y := 293
	if ev := g.events(base + c.day); c.day != s.Date() || len(ev) > 0 {
		if len(ev) == 0 {
			p.T(fmt.Sprintf("Ngày %d, %s", c.day, strings.ToLower(data.Weekdays[(base+c.day)%7])), 20, y, ink)
			p.TR("chưa có gì", 254, y, sub)
			y += 18
		}
		for _, q := range ev {
			y = c.event(g, q, c.day, y)
		}
	}
	for n := max(s.Date(), 1); n <= 30 && y < 340; n++ {
		if n == c.day {
			continue
		}
		for _, q := range g.events(base + n) {
			if y < 340 {
				y = c.event(g, q, n, y)
			}
		}
	}
	// the village
	p.Board(272, 16, 360, 336)
	p.Fill(281, 25, 342, 288, gfx.RGB(0x5a352c))
	p.Draw(g.A.Lang[se].Whole(), 282, 26)
	mx, my := c.me(g)
	for k := range 2 * len(c.names) { // the chosen name last, so that it lies on top
		i := k % len(c.names)
		n := c.names[i]
		if sel := n == c.place; sel != (k >= len(c.names)) {
			continue
		}
		x, y := g.A.Places[n][0]+282, g.A.Places[n][1]+26
		w := g.A.F.Width(n)
		tx, ty := min(max(284, x-w/2), 620-w), y+1
		if n == c.place {
			p.Fill(tx-4, ty-4, w+8, 14, gfx.RGB(0x8a4a1c))
			p.Fill(tx-5, ty-3, w+10, 12, gfx.RGB(0x8a4a1c))
			p.Fill(tx-4, ty-3, w+8, 12, gfx.RGB(0xffe07a))
			p.Flat(n, tx, ty, ink, gfx.Left)
		} else {
			c := gfx.Style{Col: gfx.RGB(0xfff8e4), Outline: gfx.RGB(0x3c2838)}
			if slices.Contains(hamlets, n) {
				c = gfx.Style{Col: gfx.RGB(0xffe07a), Outline: gfx.RGB(0x1c4a2c)}
			}
			p.Text(g.A.F, n, tx, ty, c)
		}
		c.hits.add(tx-4, y-14, w+8, 28, 100+i)
	}
	hop := g.T / 16 % 2
	for i := range 5 { // a head on a pin
		p.Fill(mx-4+i, my-5+i+hop, 9-2*i, 1, dark)
	}
	p.Oval(mx, my-14+hop, 11, 11, dark, 255)
	p.Oval(mx, my-14+hop, 10, 10, gfx.RGB(0xffe07a), 255)
	q := g.A.S("u/mat_nd")
	p.Draw(q, mx-q.W/2, my-14-q.H/2+hop)
	p.BigLeaf(452, 4, "Làng "+"Heo May")
	if ic := placeIcon[c.place]; ic != "" {
		p.Draw(g.A.S("u/"+ic), 284, 317)
	}
	if sh := g.DB.Shops[placeOf[c.place]]; sh != nil {
		p.T(sh.Name, 304, 321, ink)
		h := func(v int) string { return fmt.Sprintf("%d:%02d", v/100, v%100) }
		if s.Open(sh) {
			p.T("Đang mở, đóng lúc "+h(sh.Open[1]), 420, 321, green)
		} else {
			p.T("Đóng cửa, mở "+h(sh.Open[0])+"–"+h(sh.Open[1]), 420, 321, red)
		}
		if len(sh.Rest) > 0 {
			p.TR("nghỉ "+data.Weekdays[sh.Rest[0]], 620, 321, sub)
		}
	} else {
		p.T(c.place, 304, 321, ink)
		p.T(placeNote[c.place], 400, 321, sub)
	}
	p.T("Bấm vào tên là chạy tới đó.", 304, 334, sub)
	if c.asked {
		w := g.A.F.Width("Chạy tới")
		p.T("Chạy tới", 620-w, 334, sub)
		p.Key(616-w-g.A.F.Width(g.keyName(BOk))-5, 333, g.keyName(BOk))
	}
}

func (c *calendar) event(g *Game, q day, n, y int) int {
	p := &g.P
	ic := g.A.S(q.Icon)
	p.Draw(ic, 28-ic.W/2, y+4-ic.H/2)
	p.TR(fmt.Sprint(n), 50, y, red)
	p.T(q.Name, 56, y, ink)
	d := "hôm nay"
	if k := n - g.S.Date(); k > 0 {
		d = fmt.Sprintf("còn %d ngày", k)
	} else if k < 0 {
		d = "đã qua"
	}
	p.TR(d, 254, y, sub)
	return y + 18
}

// me is where the little head stands on the painted map: where he walks, or at the door of the house he is in.
func (c *calendar) me(g *Game) (int, int) {
	at := func(m string, x, y float64) (int, int) {
		l := g.A.Lands[m]
		return 282 + int(l[0]+x/16*l[2]), 26 + int(l[1]+y/16*l[2])
	}
	b := g.W.Me
	in := b.Map
	switch {
	case in == world.Cave:
		in = g.W.Floor.Mine
	case strings.HasPrefix(in, "nha_minh"):
		in = "nha_minh"
	}
	if g.A.Lands[in][2] > 0 {
		return at(in, b.X, b.Y)
	}
	for m := range g.A.Lands {
		for _, d := range g.W.Maps[m].Doors {
			if d.To == in && !d.Edge {
				return at(m, float64(d.X+d.W/2), float64(d.Y+d.H))
			}
		}
	}
	q := g.A.Places["Đình làng"]
	return 282 + q[0], 26 + q[1]
}

// ---------------------------------------------------------------- the book of people

type folk struct {
	cur  int
	hits hits
}

func newFolk(g *Game) *folk { return &folk{} }

const folkCols, folkCell = 13, 28 // ten rows of them fit on the page

func (f *folk) Update(g *Game) {
	if g.turnPage(f.hits, 0) {
		return
	}
	if g.hit(BBack|BFolk) || g.hit(BOk) && !g.In.Click {
		g.Snd.Play("dong")
		g.Pop()
		return
	}
	if g.In.Moved {
		if i := f.hits.at(g.In.MX, g.In.MY); i >= 0 && i < 900 {
			f.cur = i
		}
	}
	d := 0
	switch {
	case g.rep(BLeft):
		d = -1
	case g.rep(BRight):
		d = 1
	case g.rep(BUp):
		d = -folkCols
	case g.rep(BDown):
		d = lower(f.cur, folkCols, len(g.DB.Folk)) - f.cur
	}
	if n := f.cur + d; d != 0 && n >= 0 && n < len(g.DB.Folk) {
		f.cur = n
		g.Snd.Play("chon")
	}
}

func (f *folk) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	f.hits = f.hits[:0]
	g.bookTabs(&f.hits, 0)
	met := 0
	for i, q := range g.DB.Folk {
		x, y := 26+i%folkCols*folkCell, 50+i/folkCols*folkCell
		r := g.S.Rel(q.ID)
		p.Slot(x, y, folkCell-1, i == f.cur, !r.Met, 0)
		h := g.A.Head(i, 25)
		if r.Met {
			met++
			p.Draw(h, x+1, y+1)
			if n := r.Hearts(); n > 0 {
				p.Fill(x+1, y+24, 25, 2, gfx.RGB(0xd8b48c))
				p.Fill(x+1, y+24, 25*n/10, 2, red)
			}
		} else {
			p.DrawTint(h, x+1, y+1, gfx.RGB(0xb89870), 255)
		}
		f.hits.add(x, y, folkCell, folkCell, i)
	}
	p.T(fmt.Sprintf("Đã quen %d trên %d người", met, len(g.DB.Folk)), 26, 334, sub)
	p.Board(410, 18, 216, 330)
	q := g.DB.Folk[f.cur]
	r := g.S.Rel(q.ID)
	if !r.Met {
		p.TC("Chưa gặp người này.", 518, 160, sub)
		return
	}
	b := g.A.Bust(q.Index)
	p.Fill(424, 44, 188, 110, gfx.RGB(0xcdeeb0))
	p.DrawTint(b.Sub(0, 0, 106, 112), 469, 45, night, 60)
	p.Draw(b.Sub(0, 0, 106, 112), 465, 42)
	p.Fill(424, 153, 188, 1, edge)
	p.BigLeaf(518, 146, q.Title())
	if q.ID == lady && g.S.Count["viec_nguon"] > 0 && g.S.Wife == nil {
		g.sevenTasks(180)
		return
	}
	y := 180
	row := func(a, b string) {
		p.T(a, 424, y, sub)
		for _, l := range g.A.F.Wrap(b, 126) {
			p.T(l, 484, y, ink)
			y += 13
		}
		y += 2
	}
	row("Việc", data.Upper(q.Job))
	if m := g.DB.Maps[q.Home]; m != nil {
		row("Ở", m.Name)
	}
	row("Sinh", fmt.Sprintf("%d mùa %s", q.Birth[1], data.Seasons[q.Birth[0]]))
	var likes []string
	for _, id := range q.Likes {
		if g.S.Count["thich:"+q.ID+":"+id] > 0 {
			likes = append(likes, data.Lower(g.DB.Items[id].Name))
		}
	}
	if len(likes) < len(q.Likes) {
		likes = append(likes, "…")
	}
	row("Thích", strings.Join(likes, ", "))
	var hates []string
	for _, id := range q.Hates {
		if g.S.Count["ghet:"+q.ID+":"+id] > 0 {
			hates = append(hates, data.Lower(g.DB.Items[id].Name))
		}
	}
	if len(hates) > 0 {
		row("Ghét", strings.Join(hates, ", "))
	}
	if o := g.S.Spouse(q.ID); o != "" {
		row("Cưới", g.DB.People[o].Name)
	} else if g.S.Mine(q.ID) {
		row("Cưới", g.S.Name)
	}
	p.Hearts(458, 296, r.Hearts())
	n := g.nextStep(q)
	if n == "" {
		n = "Tặng quà, trò chuyện để thân hơn"
		if r.Hearts() >= 10 {
			n = "Thân như người nhà"
		}
	}
	for i, l := range g.A.F.Wrap(n, 190) {
		p.TC(l, 518, 312+i*13, sub)
	}
}

// ---------------------------------------------------------------- pause and settings

type pause struct {
	cur  int
	hits hits
	set  bool // settings only: opened from the title
}

func newPause(g *Game) *pause { return &pause{} }

func (q *pause) rows(g *Game) [][2]string {
	s := g.Set
	bar := func(n int) string { return fmt.Sprintf("%d", n) }
	on := func(b bool) string {
		if b {
			return "Có"
		}
		return "Không"
	}
	r := [][2]string{{"Nhạc", bar(s.Music)}, {"Tiếng động", bar(s.Effects)}, {"Đồng hồ chạy", [3]string{"Chậm", "Vừa", "Nhanh"}[s.Pace]}, {"Chữ hiện", [3]string{"Chậm", "Vừa", "Hiện ngay"}[s.Words]}, {"Luôn chạy", on(s.Dash)}, {"Toàn màn hình", on(s.Full)}, {"Phím điều khiển", ""}}
	if !q.set {
		r = append(r, [2]string{"Bỏ dòng chỉ dẫn", on(g.S.Count["bo_chi_dan"] > 0)}, [2]string{"Về màn hình đầu", ""}, [2]string{"Chơi tiếp", ""})
	} else {
		r = append(r, [2]string{"Xong", ""})
	}
	return r
}

func (q *pause) Update(g *Game) {
	r := q.rows(g)
	if g.hit(BBack | BMenu) {
		q.close(g)
		return
	}
	if g.In.Moved {
		if i := q.hits.at(g.In.MX, g.In.MY); i >= 0 {
			q.cur = i % 100
			if g.In.Click {
				d := 1
				if i >= 100 && i < 200 {
					d = -1
				}
				q.change(g, d)
				return
			}
		} else if g.In.Click {
			return
		}
	}
	switch {
	case g.rep(BUp):
		q.cur = (q.cur + len(r) - 1) % len(r)
		g.Snd.Play("chon")
	case g.rep(BDown):
		q.cur = (q.cur + 1) % len(r)
		g.Snd.Play("chon")
	case g.rep(BLeft):
		q.change(g, -1)
	case g.rep(BRight) || g.hit(BOk):
		q.change(g, 1)
	}
}

func (q *pause) close(g *Game) {
	g.saveSettings()
	g.Snd.Play("dong")
	g.Pop()
}

func (q *pause) change(g *Game, d int) {
	s := &g.Set
	switch q.rows(g)[q.cur][0] {
	case "Nhạc":
		s.Music = max(0, min(10, s.Music+d))
	case "Tiếng động":
		s.Effects = max(0, min(10, s.Effects+d))
	case "Đồng hồ chạy":
		s.Pace = (s.Pace + d + 3) % 3
	case "Chữ hiện":
		s.Words = (s.Words + d + 3) % 3
	case "Luôn chạy":
		s.Dash = !s.Dash
	case "Toàn màn hình":
		s.Full = !s.Full
	case "Phím điều khiển":
		g.Push(&keys{})
		return
	case "Bỏ dòng chỉ dẫn":
		g.S.Count["bo_chi_dan"] ^= 1
	case "Về màn hình đầu":
		g.saveSettings()
		g.Ask(nil, "", "Về màn hình đầu? Chuyện từ sáng nay tới giờ sẽ mất, vì game chỉ lưu khi đi ngủ.", []string{"Về", "Ở lại"}, func(i int) {
			if i == 0 {
				g.Fade(func() { g.Reset(newTitle(g)) })
			}
		})
		return
	default:
		q.close(g)
		return
	}
	g.applySound()
	g.Snd.Play("chon")
}

func (q *pause) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 120)
	r := q.rows(g)
	h := len(r)*23 + 46
	x, y, w := 160, (360-h)/2+6, 320
	p.Board(x, y, w, h)
	p.BigLeaf(320, y-14, "Cài đặt")
	q.hits = q.hits[:0]
	for i, l := range r {
		Y := y + 24 + i*23
		sel := i == q.cur
		if sel {
			p.Fill(x+12, Y-3, w-24, 21, gold)
			p.Draw(g.A.S("u/chuon"), x+4, Y-1)
		}
		p.T(l[0], x+26, Y+4, ink)
		q.hits.add(x+12, Y-3, w-24, 21, i)
		if l[1] == "" {
			continue
		}
		if i < 2 {
			n := [2]int{g.Set.Music, g.Set.Effects}[i]
			for k := range 10 {
				c := gfx.RGB(0x58c84c)
				if k >= n {
					c = line
				}
				p.Fill(x+w-128+k*10, Y+3, 8, 9, c)
			}
		} else {
			p.TC(l[1], x+w-80, Y+4, red)
		}
		p.T("<", x+w-142, Y+4, sub)
		p.T(">", x+w-24, Y+4, sub)
		q.hits.add(x+w-152, Y-3, 22, 21, 100+i)
	}
}

type keys struct{}

func (k *keys) Update(g *Game) {
	if g.hit(BBack | BOk | BMenu) {
		g.Snd.Play("dong")
		g.Pop()
	}
}

func (k *keys) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(70, 34, 500, 300)
	p.BigLeaf(320, 20, "Phím điều khiển")
	for i, h := range [3]string{"Việc", "Bàn phím, chuột", "Tay cầm"} {
		p.T(h, [3]int{92, 236, 440}[i], 60, sub)
	}
	p.Fill(86, 72, 468, 1, line)
	for i, r := range [][3]string{{"Đi lại", "WASD, mũi tên, bấm chuột xuống đất", "Cần trái"}, {"Làm, nói chuyện, chọn", "E, Enter, chuột trái", "A"}, {"Tặng, ăn, xem vật nuôi", "F, chuột phải", "X"}, {"Đổi đồ trên tay", "1–8, Q, R, lăn chuột", "LB, RB"}, {"Chạy", "Giữ Shift", "LT, RT"}, {"Túi đồ", "Tab, bấm vào ô đang cầm", "Y"}, {"Lịch và bản đồ", "M, bấm vào đồng hồ", "Back"}, {"Người làng, vật nuôi", "J, bấm vào ô tiền", "Nhấn cần trái"}, {"Phóng to, thu nhỏ", "Phím + và –, Z", "Lên, xuống trên cần phải"}, {"Cài đặt, quay lại", "Esc, bấm vào mặt mình, dấu x đỏ", "Start, B"}, {"Toàn màn hình", "F11", ""}} {
		y := 80 + i*21
		if i%2 == 1 {
			p.Fill(86, y-4, 468, 19, gfx.RGB(0xf8ecc8))
		}
		p.T(r[0], 92, y+2, ink)
		p.T(r[1], 236, y+2, ink)
		p.T(r[2], 440, y+2, ink)
	}
}

// ---------------------------------------------------------------- going to bed

type bed struct {
	stage int // -1 he hops in, 0 the day's account, 1 lights out, 2 the new day on a leaf, 3 that goes too
	lair  berth
	from  world.Pt // where he takes his run
	fluff play     // lends its flying bits: down from the pillow
	t     int
	sold  []sim.Sale
	sum   int
}

func newSleep(g *Game) *bed {
	b := &bed{}
	b.sold = append(b.sold, g.S.Sold...)
	for _, q := range g.S.Bin { // left after the cart: counted tonight
		b.sold = append(b.sold, sim.Sale{Stack: q, Xu: g.S.Price(q.ID, q.Q) * q.N})
	}
	for _, q := range b.sold {
		b.sum += q.Xu
	}
	return b
}

func (b *bed) Update(g *Game) {
	b.t++
	if b.stage < 0 {
		b.hop(g)
		return
	}
	if b.stage == 0 && b.t > 20 && (g.hit(BOk|BBack) || g.In.Click) {
		b.stage = 1
		g.Snd.Play("ngu")
		g.Snd.Music("")
		g.Fade(func() {
			g.S.Count["nights"]++
			at := g.W.Me.Map // a lodge, or home
			away := strings.HasPrefix(at, "nghi_")
			if away {
				g.S.Count["ngu_ngoai"] = g.S.Day + 1
			}
			g.S.Sleep(false)
			if !away {
				at = g.S.House() // the carpenters may have finished a bigger one overnight
			}
			g.W.Morning()
			g.W.Place(at, "giuong")
			g.save()
			b.stage, b.t = 2, 0
			g.Snd.Play("ga_gay")
		})
	}
	if b.stage == 2 && (b.t > 150 || b.t > 40 && (g.hit(BOk|BBack) || g.In.Click)) {
		b.stage = 3
		g.Fade(func() { g.Pop(); g.Push(&rising{}) })
	}
}

// wake is where the morning's news is told.
func (g *Game) wake() {
	s := g.S
	people := func() { g.daybreak(s.Morn) }
	if s.Storm() {
		g.Tell("Ngoài kia gió rít, mái nhà rung bần bật. Hôm nay không ra ngoài được rồi.", func() { g.stories(s.News, people) })
		return
	}
	for _, p := range g.DB.Projects {
		if p.ID == s.Built && p.Done != "" {
			g.Snd.Play("vang")
			g.Tell(p.Done, nil)
		}
	}
	g.feel = feeling{net: "ngap", pose: Raise, t: 64} // he stretches
	if s.Count["wreck_day"] == s.Day && s.Count["wreck"] > 0 {
		g.feel = feeling{net: "buon", t: 240}
		g.Tell("Bão tan. Phải ra xem ruộng nương thế nào.", nil)
	}
	if s.Count["kinh_vo"] == s.Day {
		g.Tell("Đêm qua gió hất vỡ mấy ô nhà kính. Cây trái mùa sẽ đứng yên tới khi xưởng mộc thay kính mới.", nil)
	}
	g.herald(s.Day, "Hôm nay")
	for _, e := range g.events(s.Day) {
		if f := s.Feast(); f == nil || feastName(f) != e.Name {
			g.News("Hôm nay: "+e.Name, g.A.S(e.Icon))
		}
	}
	if w := s.Wife; w != nil && w.Help != "" {
		g.News(g.DB.People[w.ID].Name+map[string]string{"tuoi": " đã tưới giúp mấy luống gần nhà.", "cho_an": " đã cho vật nuôi ăn rồi."}[w.Help], g.A.S("u/tim"))
	}
	g.stories(s.News, people)
}

// stories tells what the night brought to the animals, one after the other; a newborn is given its name. Then it goes on.
func (g *Game) stories(l []sim.News, then func()) {
	for i, n := range l {
		b := g.S.Beast(n.Who)
		if !n.Big {
			g.News(n.Text, gfx.Sprite{})
			continue
		}
		rest := func() { g.stories(l[i+1:], then) }
		if b == nil || b.Name != "" {
			g.Tell(n.Text, rest)
			return
		}
		k := g.S.Of(b)
		g.Snd.Play(k.Voice + "_con")
		g.Tell(n.Text, func() {
			g.christen(k, b.Coat, true, "Đặt cho nó một cái tên.", func(s string) { b.Name = s; rest() })
		})
		return
	}
	then()
}

func (b *bed) Covers() bool { return b.stage >= 2 || b.lair.s.Ok() }

func (b *bed) Draw(g *Game) {
	p := &g.P
	if b.stage >= 2 { // the new day on a leaf
		g.Still(gfx.RGB(0x1c1830))
		s := g.S
		p.BigLeaf(320, 120, data.Weekdays[s.Weekday()]+fmt.Sprintf(" %d, mùa %s", s.Date(), data.Seasons[s.Season()]))
		p.Text(g.A.F, fmt.Sprintf("Năm thứ %d", s.Year()), 320, 162, gfx.Style{Col: gfx.RGB(0xffe48a), Al: gfx.Center})
		w := map[string]string{"nang": "Trời nắng", "mua": "Trời mưa", "bao": "Trời bão", "tuyet": "Tuyết rơi", "bao_tuyet": "Bão tuyết"}[s.Weather]
		p.Mid(g.A.Big("troi"+s.Weather, g.A.S("u/"+s.Weather)), 296, 180, 48)
		p.Text(g.A.F, w, 320, 236, gfx.Style{Col: white, Al: gfx.Center})
		return
	}
	if b.lair.s.Ok() {
		if b.stage < 0 {
			b.room(g, b.t)
			return
		}
		b.room(g, dims+b.t)
	}
	p.Shade(0, 0, 640, 360, night, 90)
	n := len(b.sold)
	h := 84 + max(1, min(n, 9))*20
	x, y := 170, (360-h)/2
	p.Board(x, y, 300, h)
	p.BigLeaf(320, y-14, "Sổ hôm nay")
	if n == 0 {
		p.TC("Hôm nay chưa gửi bán gì.", 320, y+34, sub)
	}
	for i, q := range b.sold {
		yy := y + 26 + i*20
		if i == 8 && n > 9 {
			p.TC(fmt.Sprintf("và %d thứ nữa", n-8), 320, yy+5, sub)
			break
		}
		it := g.itemOf(q.Stack)
		p.Mid(g.A.Item(it), x+16, yy-2, 20)
		p.T(fmt.Sprintf("%s × %d", it.Name, q.N), x+42, yy+5, ink)
		p.TR(Xu(q.Xu)+" xu", x+282, yy+5, green)
	}
	p.Fill(x+14, y+h-50, 272, 1, line)
	p.T("Tổng cộng", x+18, y+h-42, ink)
	p.TR(Xu(b.sum)+" xu", x+282, y+h-42, green)
	w := p.Key(x+18, y+h-24, g.keyName(BOk))
	p.T("Ngủ và lưu game", x+22+w, y+h-23, sub)
}
