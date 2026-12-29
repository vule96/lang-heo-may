package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"slices"
	"strings"
)

// album is the page of the book with everything the player has grown, caught, dug up, cooked, picked and lived through.
type album struct {
	leaf, cur int
	top       bool // the arrows choose the leaf, not a thing on it
	from      int  // the first line of the stories that shows
	hits      hits
}

const albumCols, albumCell = 13, 28

const storyRows = 17 // two stories in a row

func (q *album) at(g *Game) *data.Leaf { return g.DB.Leaves[q.leaf] }

// cols is how many things stand in a row: stories have names instead of pictures.
func (q *album) cols(g *Game) int {
	if q.at(g).ID == "chuyen" {
		return 2
	}
	return albumCols
}

func (q *album) Update(g *Game) {
	i := q.hits.at(g.In.MX, g.In.MY)
	leaf, cur, top := q.leaf, q.cur, q.top
	n, cols := len(q.at(g).IDs), q.cols(g)
	switch {
	case g.In.Wheel != 0 && cols == 2:
		q.from = max(0, min((n+1)/2-storyRows, q.from-2*g.In.Wheel))
		q.cur, q.top = min(n-1, max(q.from, min(q.from+storyRows-1, q.cur/2))*2+q.cur%2), false
	case g.In.Click && i >= 700 && i < 800:
		q.leaf, q.cur, q.top = i-700, 0, true
	case (g.In.Click || g.In.Moved) && i >= 0 && i < 200:
		q.cur, q.top = i, false
	case g.hit(BOk) && !g.In.Click || g.In.Click && i == 800:
		if f := q.at(g); g.S.Due(f) > 0 {
			g.Snd.Play("vang")
			g.prize(g.S.Claim(f))
		} else if !q.top && f.ID == "chuyen" {
			q.show(g, f.IDs[q.cur])
		}
		return
	case g.In.Click && i == 801:
		q.show(g, q.at(g).IDs[q.cur])
		return
	case q.top && g.rep(BLeft):
		q.leaf, q.cur = (q.leaf+len(g.DB.Leaves)-1)%len(g.DB.Leaves), 0
	case q.top && g.rep(BRight):
		q.leaf, q.cur = (q.leaf+1)%len(g.DB.Leaves), 0
	case q.top && g.rep(BDown):
		q.top = false
	case q.top:
	case g.rep(BLeft):
		q.cur = max(0, q.cur-1)
	case g.rep(BRight):
		q.cur = min(n-1, q.cur+1)
	case g.rep(BUp):
		if q.cur -= cols; q.cur < 0 {
			q.cur, q.top = q.cur+cols, true
		}
	case g.rep(BDown):
		q.cur = lower(q.cur, cols, n)
	}
	if leaf != q.leaf || cur != q.cur || top != q.top {
		g.Snd.Play("chon")
		return
	}
	g.closing(q.hits, 4)
}

func (q *album) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	p.Board(410, 18, 216, 330)
	q.hits = q.hits[:0]
	g.bookTabs(&q.hits, 4)
	for i, f := range g.DB.Leaves {
		x := 26 + i*52
		on := i == q.leaf
		p.Row(x, 50, 49, on && q.top)
		if on && !q.top {
			p.Frame(x-1, 49, 51, 34, gfx.RGB(0x4a9a44))
		}
		p.Fit(g.A.S(f.Icon), x+13, 50, 24)
		p.Flat(fmt.Sprintf("%d/%d", s.Filled(f), len(f.IDs)), x+25, 72, map[bool]gfx.Color{true: green, false: sub}[s.Filled(f) >= f.Goal], gfx.Center)
		if s.Due(f) > 0 {
			p.Fill(x+39, 52, 8, 11, red)
			p.Flat("!", x+42, 54, white, gfx.Left)
		}
		q.hits.add(x, 50, 50, 33, 700+i)
	}
	f := q.at(g)
	if f.ID == "chuyen" {
		q.stories(g, f)
	} else {
		q.things(g, f)
	}
	q.gifts(g, f)
	if q.top {
		p.BigLeaf(518, 28, f.Name)
		n := s.Filled(f)
		p.TC(fmt.Sprintf("%d trên %d", n, len(f.IDs)), 518, 66, ink)
		p.gauge(430, 80, 176, 100*n/len(f.IDs))
		y := q.para(g, 98, ink, map[bool]string{true: "Đủ trang rồi.", false: "Mỗi thứ mang về một lần là được vào sổ."}[n >= f.Goal])
		y = q.para(g, y+4, sub, "Đủ trang thì có tài lẻ dùng cả đời:")
		q.para(g, y, map[bool]gfx.Color{true: green, false: ink}[s.Count["loc:"+f.ID] > 0], f.Boon)
		return
	}
	q.about(g, f, f.IDs[q.cur])
}

// show goes through the stills of an event again.
func (q *album) show(g *Game, id string) {
	if len(g.stills(id)) > 0 {
		g.Snd.Play("mo")
		g.slides(id)
	}
}

// para writes a paragraph on the right-hand page and returns where the next one goes.
func (q *album) para(g *Game, y int, c gfx.Color, text string) int {
	for _, l := range g.A.F.Wrap(text, 186) {
		g.P.T(l, 424, y, c)
		y += 13
	}
	return y + 4
}

func (q *album) things(g *Game, f *data.Leaf) {
	p := &g.P
	for i, id := range f.IDs {
		x, y := 26+i%albumCols*albumCell, 90+i/albumCols*albumCell
		seen, ic := g.S.Found(f, id) > 0, g.A.Item(g.DB.Items[id])
		p.Slot(x, y, albumCell-2, !q.top && i == q.cur, !seen, 0)
		if seen {
			p.Fit(ic, x, y, albumCell-2)
		} else {
			if ic.W > albumCell-4 || ic.H > albumCell-4 {
				ic = g.A.Small(ic, albumCell-4)
			}
			p.DrawTint(ic, x+(albumCell-2-ic.W)/2, y+(albumCell-1-ic.H)/2, gfx.RGB(0xd2bd92), 255)
		}
		q.hits.add(x, y, albumCell, albumCell, i)
	}
}

// stories are a list of names; what has not happened yet has none.
func (q *album) stories(g *Game, f *data.Leaf) {
	p := &g.P
	if q.top {
		q.from = 0
	} else {
		q.from = max(q.cur/2-storyRows+1, min(q.from, q.cur/2))
	}
	p.Scroll(392, 88, storyRows*12, q.from, storyRows, (len(f.IDs)+1)/2)
	for i, id := range f.IDs {
		if i/2 < q.from || i/2 >= q.from+storyRows {
			continue
		}
		x, y := 26+i%2*183, 90+(i/2-q.from)*12
		o := g.DB.Omen[id]
		name, c := "?  ?  ?", edge
		if g.S.Found(f, id) > 0 {
			name, c = o.Name, ink
		}
		if !q.top && i == q.cur {
			p.Fill(x-2, y-2, 180, 12, gold)
			p.Frame(x-2, y-2, 180, 12, gfx.RGB(0xe0862e))
		}
		if o.Rare {
			p.Star(x+3, y+1, 2)
		}
		p.Flat(name, x+14, y, c, gfx.Left)
		q.hits.add(x-2, y-2, 180, 12, i)
	}
}

// gifts are the two presents of the page at the foot of it.
func (q *album) gifts(g *Game, f *data.Leaf) {
	p, s := &g.P, g.S
	p.Fill(26, 304, 362, 1, line)
	due, had := s.Due(f), s.Count["qua_trang:"+f.ID]
	for i, l := range [2][]data.Give{f.Half, f.Full} {
		x, y := 28, 310+i*16
		need := [2]int{(f.Goal + 1) / 2, f.Goal}[i]
		p.T(fmt.Sprintf("Đủ %d:", need), x, y+2, sub)
		x += 48
		for _, w := range l {
			if w.ID == "tien" {
				p.Draw(g.A.S("i/xu"), x, y-1)
				x += 18 + p.T(Xu(w.N), x+18, y+2, ink) + 10
				continue
			}
			it := g.DB.Items[w.ID]
			p.Fit(g.A.Item(it), x, y-3, 17)
			x += 20 + p.T(fmt.Sprintf("%d %s", w.N, data.Lower(it.Name)), x+20, y+2, ink)
		}
		if had > i {
			p.TR("đã nhận", 300, y+2, green)
		}
	}
	if due > 0 {
		p.RedButton(306, 310, 80, 26, "Nhận quà")
		q.hits.add(306, 310, 80, 28, 800)
	}
}

// about is the right-hand page for one thing: its picture, how often it was found, where to look for it.
func (q *album) about(g *Game, f *data.Leaf, id string) {
	p, s, n := &g.P, g.S, g.S.Found(f, id)
	y := 40
	if f.ID == "chuyen" {
		o := g.DB.Omen[id]
		if n == 0 {
			p.BigLeaf(518, 28, "?  ?  ?")
			y = q.para(g, 72, sub, "Chuyện này chưa tới.")
			if o.Rare {
				q.para(g, y, sub, "Có sao vàng là chuyện hiếm, vài năm mới gặp một lần.")
			}
			return
		}
		if l := g.stills(id); len(l) > 0 { // a photograph of it; several of them take turns
			pic := g.A.Photo(l[g.T/160%len(l)], 184)
			p.Fill(422, 32, 192, pic.H+8, edge)
			p.Fill(423, 33, 190, pic.H+6, white)
			p.Draw(pic, 426, 36)
			q.hits.add(422, 32, 192, pic.H+8, 801)
			w := p.Key(426, 326, g.keyName(BOk))
			p.T("Xem lại tranh", 430+w, 327, sub)
			y += pic.H + 6
		}
		y = q.para(g, y, red, o.Name)
		y = q.para(g, y-3, sub, fmt.Sprintf("Đã gặp %d lần.", n))
		var told []sim.Entry
		for _, e := range s.Diary {
			if ev, _, _ := strings.Cut(e.ID, "."); ev == id {
				told = append(told, e)
			}
		}
		from, room := len(told), 322-y // the last ones, as many as there is room for
		for ; from > 0; from-- {
			if room -= 24 + 13*len(g.A.F.Wrap(told[from-1].Text, 186)); room < 0 {
				break
			}
		}
		for _, e := range told[from:] {
			p.Fill(424, y+1, 186, 1, line)
			y = q.para(g, y+8, green, fmt.Sprintf("Năm %d, ngày %s", e.Day/(4*sim.DaysInSeason)+1, dateOf(e.Day)))
			y = q.para(g, y-3, ink, e.Text)
		}
		return
	}
	it := g.DB.Items[id]
	p.Fill(484, 36, 68, 68, edge)
	p.Fill(485, 37, 66, 66, gfx.RGB(map[bool]uint32{true: 0xcdeeb0, false: 0xefdcb0}[n > 0]))
	ic := g.A.Item(it)
	if n > 0 {
		p.Fit(g.A.Twice(ic), 485, 37, 66)
	} else {
		b := g.A.Twice(ic)
		if b.W > 62 || b.H > 62 {
			b = g.A.Small(b, 62)
		}
		p.DrawTint(b, 518-b.W/2, 71-b.H/2, gfx.RGB(0xd2bd92), 255)
	}
	y = 112
	for _, l := range g.A.F.Wrap(it.Name, 186) {
		p.TC(l, 518, y, red)
		y += 13
	}
	y += 3
	if n == 0 {
		p.TC("Chưa có", 518, y, sub)
	} else {
		p.TC(g.tellFound(f, id, n), 518, y, green)
	}
	y += 20
	for _, t := range g.whereabouts(f, id) {
		y = q.para(g, y, ink, t)
	}
	if n > 0 && it.Desc != "" {
		p.Fill(424, y, 186, 1, line)
		q.para(g, y+7, sub, it.Desc)
	}
}

func (g *Game) tellFound(f *data.Leaf, id string, n int) string {
	switch f.ID {
	case "cay", "hai_luom":
		return fmt.Sprintf("Đã hái %s", Xu(n))
	case "ca":
		if cm := g.S.Count["dai:"+id]; cm > 0 {
			return fmt.Sprintf("Đã câu %d, dài nhất %d cm", n, cm)
		}
		return fmt.Sprintf("Đã câu %d", n)
	case "mon":
		return fmt.Sprintf("Đã nấu %d lần", n)
	case "con_trung":
		return fmt.Sprintf("Đã bắt %d", n)
	}
	return "Đã có"
}

// whereabouts says where and when a thing is to be had, one fact a paragraph.
func (g *Game) whereabouts(f *data.Leaf, id string) (o []string) {
	switch f.ID {
	case "cay":
		if c := g.DB.Crops[id]; c != nil {
			t := fmt.Sprintf("%s. Gieo %d ngày thì được hái", data.Upper(seasonsText(c.Seasons)), c.Days)
			if c.Again > 0 {
				t += fmt.Sprintf(", rồi cứ %d ngày một đợt", c.Again)
			}
			return []string{t + "."}
		}
		if c := g.DB.Fruits[id]; c != nil {
			return []string{fmt.Sprintf("Cây ăn quả, ra trái mùa %s. Mua cây con ở vườn bác Nho.", data.Seasons[c.Season])}
		}
	case "ca":
		c := g.DB.Fish[id]
		var w []string
		for _, k := range c.Where {
			w = append(w, map[string]string{"song": "sông", "ho": "hồ", "ao": "ao, đầm", "thac": "chân thác", "bien": "biển"}[k])
		}
		o = append(o, "Ở "+strings.Join(w, ", ")+".", whenText(&c.When))
		if c.Tier > 0 {
			o = append(o, "Cần câu từ bậc "+data.Lower(g.DB.Tiers[c.Tier].Name)+" trở lên.")
		}
	case "khoang":
		for _, m := range []string{"mo_thac", "mo_ho"} {
			from, to := 0, 0
			for _, l := range append(append([]data.Lode{}, g.DB.Mines[m].Ore...), g.DB.Mines[m].Earth...) {
				if l.ID == id {
					if from == 0 || l.From < from {
						from = l.From
					}
					to = max(to, l.To)
				}
			}
			if from > 0 {
				o = append(o, fmt.Sprintf("%s, tầng %d tới %d.", g.DB.Mines[m].Name, from, min(to, g.DB.Mines[m].Floors)))
			}
		}
		if id == "ngoc_trai" {
			o = append(o, "Trong rương nhỏ câu được ngoài biển.")
		}
	case "mon":
		d := g.DB.Dish[id]
		if g.S.Knows(id) || g.S.Count["nau:"+id] > 0 {
			var w []string
			for _, k := range d.Order {
				t := data.Lower(g.DB.NeedName(k))
				if d.Needs[k] > 1 {
					t = fmt.Sprintf("%d %s", d.Needs[k], t)
				}
				w = append(w, t)
			}
			return []string{"Cần " + strings.Join(w, ", ") + "."}
		}
		who, hearts := d.Teacher()
		switch {
		case who != "":
			o = append(o, fmt.Sprintf("%s dạy khi thân tới %d tim.", g.DB.People[who].Title(), hearts))
		case d.From == "tivi":
			o = append(o, "Tivi dạy, đài nấu ăn.")
		case d.From == "hoi":
			o = append(o, "Học ở lễ hội.")
		case d.From == "ruong":
			o = append(o, "Công thức nằm trong rương dưới hầm mỏ.")
		}
		o = append(o, "Nấu thử đúng đồ cũng ra.")
	case "con_trung":
		b := g.DB.Bugs[id]
		o = append(o, g.mapsText(b.Maps), whenText(&b.When))
	case "hai_luom":
		for _, w := range g.DB.Forage {
			if w.ID == id {
				t := data.Upper(seasonsText(w.Season)) + "."
				if w.Sky == "mua" {
					t = data.Upper(seasonsText(w.Season)) + ", sau mưa."
				}
				o = append(o, g.mapsText(w.Maps), t)
			}
		}
	}
	return o
}

func (g *Game) mapsText(l []string) string {
	var w []string
	for _, m := range l {
		w = append(w, g.DB.Maps[m].Name)
	}
	return strings.Join(w, ", ") + "."
}

func seasonsText(l []int) string {
	if len(l) == 4 {
		return "quanh năm"
	}
	var w []string
	for _, s := range l {
		w = append(w, data.Seasons[s])
	}
	return "mùa " + strings.Join(w, ", ")
}

// whenText is a season, a time of day and a kind of weather in one sentence.
func whenText(w *data.When) string {
	t := data.Upper(seasonsText(w.Seasons))
	if len(w.Hours) > 0 && !slices.ContainsFunc(w.Hours, func(h [2]int) bool { return h[0] == 0 && h[1] >= 2400 }) {
		var l []string
		for _, h := range w.Hours {
			l = append(l, fmt.Sprintf("%d:%02d–%d:%02d", h[0]/100%24, h[0]%100, h[1]/100%24, h[1]%100))
		}
		t += ", " + strings.Join(l, ", ")
	}
	return t + map[string]string{"nang": ", trời tạnh", "mua": ", trời mưa"}[w.Sky] + "."
}

// ---------------------------------------------------------------- the village's book

// years is the page about the village: how the farm stands on every side, and beside it what sort of year this is and what the
// others are called, or the meeting to come and the ways it can end.
type years struct {
	hits hits
	meet bool // the meeting instead of the book
	top  int  // the first of the years that are over
}

func (q *years) Update(g *Game) {
	if b := q.hits.at(g.In.MX, g.In.MY); g.hit(BAlt) || g.In.Click && b == 1 {
		q.meet = !q.meet
		g.Snd.Play("giay")
		return
	}
	if !q.meet {
		most := max(0, g.S.Year()-1-q.rows(g))
		switch {
		case g.rep(BUp) || g.In.Wheel > 0:
			q.top = max(0, q.top-1)
		case g.rep(BDown) || g.In.Wheel < 0:
			q.top = min(most, q.top+1)
		}
	}
	g.closing(q.hits, 5)
}

func (q *years) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	p.Board(14, 18, 386, 330)
	p.Board(410, 18, 216, 330)
	q.hits = q.hits[:0]
	g.bookTabs(&q.hits, 5)
	for i, o := range g.DB.Sides {
		y, v := 53+i*36, s.Mark(o.ID)
		p.Fit(g.A.S(o.Icon), 26, y, 28)
		p.T(o.Name, 60, y+4, ink)
		p.gauge(150, y+3, 200, v)
		p.TR(fmt.Sprint(v), 386, y+4, ink)
		if v < 75 {
			p.T(o.Advice, 60, y+18, sub)
		} else {
			p.T("Làng chẳng còn chê được chỗ nào.", 60, y+18, green)
		}
	}
	other := "Họp làng"
	if q.meet {
		q.meeting(g)
		other = "Sổ làng"
	} else {
		q.book(g)
	}
	w := p.Key(424, 329, g.keyName(BAlt))
	p.T(other, 429+w, 330, sub)
	q.hits.add(420, 326, w+14+g.A.F.Width(other), 16, 1)
}

// meeting is when the village sits down next, and the ways it can turn out.
func (q *years) meeting(g *Game) {
	p, s := &g.P, g.S
	const all = 3 * sim.YearDays
	left := all - 1 - s.Day
	if s.Count["hop_lang"] > 0 || left < 0 {
		left = sim.YearDays - 1 - s.Day%sim.YearDays
	}
	p.BigLeaf(518, 28, "Họp làng")
	p.TC(fmt.Sprintf("Còn %d ngày nữa", left), 518, 62, ink)
	if s.Day < sim.YearDays {
		p.TC("Tối cuối đông năm thứ ba.", 518, 76, sub)
		p.TC("Còn sớm. Cứ làm ruộng đi đã.", 518, 88, sub)
	} else {
		p.TC("Họp ngay hôm nay thì làng nói:", 518, 76, sub)
		p.TC(s.Verdict().Name, 518, 88, red)
	}
	p.Fill(424, 102, 188, 1, line)
	for i, e := range g.DB.Ends {
		y, seen := 105+i*24, s.Count["ket:"+e.ID] > 0
		if ic := g.A.S(e.Icon); seen {
			p.Fit(ic, 422, y, 22)
		} else {
			ic = g.A.Small(ic, 18)
			p.DrawTint(ic, 424+(18-ic.W)/2, y+2+(18-ic.H)/2, gfx.RGB(0xd2bd92), 255)
		}
		p.T(e.Name, 450, y+2, map[bool]gfx.Color{true: green, false: ink}[seen])
		p.T(e.When, 450, y+12, sub)
	}
}

// knownBy is the day of a year by which the village has made up its mind what sort of year it is.
const knownBy = 24

// now lists what is to be said about this year: a heading and a few words for each.
func (q *years) now(g *Game) (l [][2]string) {
	s := g.S
	y, day := s.Vintage(), s.Day%sim.YearDays
	switch {
	case y == nil:
		return [][2]string{{"Năm đầu tiên", "Chưa ai biết năm nay là năm gì. Cứ làm tới đâu hay tới đó."}}
	case day < 2:
		return [][2]string{{"Năm vừa sang", "Mùng ba các cụ mới ngồi đoán. Chờ thêm chút nữa."}}
	case day < knownBy:
		for i, id := range y.Said {
			if t := g.DB.Trait[id]; t != nil {
				l = append(l, [2]string{data.Upper(g.DB.People[sim.Elders[i]].Name) + " đoán", "Năm " + t.Name + "."})
			}
		}
		return append(l, [2]string{"", "Đúng hay trật thì vài tuần nữa biết."})
	}
	for _, id := range y.Is {
		if t := g.DB.Trait[id]; t != nil {
			l = append(l, [2]string{"Năm " + t.Name, t.Sign})
		}
	}
	return l
}

// rows is how many of the older years find room under it.
func (q *years) rows(g *Game) int { return max(1, (318-q.under(g))/13) }

// under is the height at which the list of older years begins.
func (q *years) under(g *Game) int {
	y := 82
	for _, o := range q.now(g) {
		y += 13*b2i(o[0] != "") + 11*len(g.A.F.Wrap(o[1], 190)) + 3
	}
	if len(g.S.Laws) > 0 {
		y += 14 + 12*len(g.S.Laws) + 3
	}
	return y + 17
}

// book is what Mrs. Hòa has written down.
func (q *years) book(g *Game) {
	p, s := &g.P, g.S
	p.BigLeaf(518, 28, "Sổ làng")
	p.TC(fmt.Sprintf("Năm thứ %d", s.Year()), 518, 62, red)
	y := 78
	for _, o := range q.now(g) {
		if o[0] != "" {
			p.T(o[0], 424, y, ink)
			y += 13
		}
		for _, l := range g.A.F.Wrap(o[1], 190) {
			p.T(l, 424, y, sub)
			y += 11
		}
		y += 3
	}
	if len(s.Laws) > 0 {
		p.T("Lệ làng", 424, y, green)
		y += 14
		for _, l := range s.Laws {
			w := p.T("- ", 424, y, ink)
			p.T(g.DB.Custom[l.ID].Name, 424+w, y, ink)
			y += 12
		}
		y += 3
	}
	if s.Year() < 2 {
		return
	}
	p.Fill(424, y+2, 188, 1, line)
	y += 8
	n := q.rows(g)
	q.top = min(q.top, max(0, s.Year()-1-n))
	for i := range min(n, s.Year()-1-q.top) { // the last one first
		k := s.Year() - 1 - q.top - i
		name := g.yearName(k)
		if name == "" {
			name = "chưa có tên"
		}
		p.TR(fmt.Sprint(k), 434, y, sub)
		p.T(strings.TrimPrefix(name, "Năm "), 440, y, ink)
		y += 13
	}
	p.Scroll(613, y-13*n-2, 13*n-2, q.top, n, s.Year()-1)
}
