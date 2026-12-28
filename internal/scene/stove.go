package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"math"
	"slices"
	"sort"
)

var kitchenTools = []string{"dao", "noi", "chao", "lo", "xay"}

// cookbook opens the recipe book over the stove.
func cookbook(g *Game) {
	b := newBench(g, nil, "", nil, 0, benchTab{name: "Sổ món", list: recipes, foot: func(g *Game) string {
		n := 0
		for _, d := range g.DB.Dishes {
			if g.S.Knows(d.ID) {
				n++
			}
		}
		return fmt.Sprintf("Đã biết %d trên %d món. Xem tivi, thân với dân làng hoặc nấu thử để học thêm.", n, len(g.DB.Dishes))
	}}, benchTab{name: "Nấu thử món mới", open: func(g *Game) { g.Push(newTrial(g)) }})
	b.title = "Bếp nhà"
	g.Push(b)
}

// recipes lists the known dishes, first those that can be cooked now.
func recipes(g *Game) []offer {
	var o []offer
	s := g.S
	for _, d := range g.DB.Dishes {
		if !s.Knows(d.ID) {
			continue
		}
		i := g.DB.Items[d.ID]
		q := offer{icon: g.A.Item(i), name: d.Name, note: "đủ đồ", desc: d.Desc + " " + gain(i), verb: "Nấu"}
		for _, n := range d.Order {
			fits, have := g.DB.Fits(n), 0
			for _, id := range fits {
				if !g.DB.Fishy(id) {
					have += s.Larder(id)
				}
			}
			q.needs = append(q.needs, need{g.A.Item(g.DB.Items[fits[0]]), g.DB.NeedName(n), have, d.Needs[n]})
		}
		for _, t := range d.Tools {
			q.needs = append(q.needs, need{g.A.S("u/bep_" + t), data.Kitchen[t], map[bool]int{true: 1}[s.Kitchen(t)], 1})
		}
		if _, missing := s.Portion(d); len(missing) > 0 {
			q.note = "thiếu đồ"
		}
		q.do = func() string {
			st, why := s.Cook(d)
			if why == "" {
				g.Push(&served{id: st.ID, q: st.Q, tools: d.Tools})
			}
			return why
		}
		o = append(o, q)
	}
	sort.SliceStable(o, func(i, j int) bool { return o[i].note == "đủ đồ" && o[j].note != "đủ đồ" })
	return o
}

// gain is what eating a thing does, in a few words.
func gain(i *data.Item) string {
	t := ""
	if i.Heal != 0 {
		t = fmt.Sprintf("Thể lực %+d", i.Heal)
	}
	if i.Tire < 0 {
		t += ", bớt mệt"
	}
	return t + "."
}

// served is the moment of cooking: the pot at work, then the dish.
type served struct {
	id    string
	q     int
	tools []string
	fresh bool // found by trying
	t     int
}

func (q *served) Update(g *Game) {
	if q.t++; q.t == 1 {
		snd := "nau"
		if slices.Contains(q.tools, "chao") {
			snd = "xao"
		}
		g.Snd.Play(snd)
	}
	if q.t == 64 {
		g.Snd.Play(map[bool]string{true: "sai", false: "vang"}[q.id == "mon_hong"])
	}
	if q.t > 80 && g.hit(BOk|BBack|BAlt) || q.t > 260 {
		g.Pop()
		if b, ok := g.Top().(*bench); ok {
			b.load(g)
		}
	}
}

func (q *served) Draw(g *Game) {
	p, i := &g.P, g.DB.Items[q.id]
	p.Shade(0, 0, 640, 360, night, 120)
	name := i.Name
	if q.q > 0 {
		name += [4]string{"", " ngon", " hảo hạng", " vàng"}[q.q]
	}
	const y, h = 96, 168
	w := max(220, g.A.F.Width(name)*2+48)
	p.Board(320-w/2, y, w, h)
	if q.t < 64 {
		tool := "dao"
		if n := len(q.tools); n > 0 {
			tool = q.tools[n-1]
		}
		b := g.A.Twice(g.A.Twice(g.A.S("u/bep_" + tool)))
		dx := int(2 * math.Sin(float64(q.t)*1.1))
		p.Draw(b, 320-b.W/2+dx, y+126-b.H)
		for k := 0; k < 5; k++ {
			a := (q.t*2 + k*23) % 60
			p.Oval(296+k*12+int(4*math.Sin(float64(a)/7+float64(k))), y+60-a/2, 3+a/12, 3+a/14, white, uint32(max(0, 190-a*3)))
		}
		p.TC(map[string]string{"dao": "Cộc cộc cộc...", "noi": "Lục bục...", "chao": "Xèo xèo...", "lo": "Thơm quá...", "xay": "Rè rè..."}[tool], 320, y+140, sub)
		return
	}
	if q.id != "mon_hong" {
		for k := 0; k < 12; k++ {
			a := float64(k)*math.Pi/6 + float64(q.t)/90
			for r := 30; r < 46; r += 2 {
				p.Fill(int(320+math.Cos(a)*float64(r)), int(float64(y+62)+math.Sin(a)*float64(r)), 2, 2, gold)
			}
		}
	}
	b := g.A.Twice(g.A.Twice(g.A.Item(i)))
	hop := max(0, 12-(q.t-64))
	p.Draw(b, 320-b.W/2, y+62-b.H/2-hop)
	p.Star(284, y+36, q.q)
	p.Large(name, 320, y+106, ink, shd, gfx.Center)
	t := gain(i)
	if q.fresh {
		t = "Món mới! Đã chép vào sổ. " + t
	}
	p.TC(t, 320, y+134, sub)
}

// trial is cooking without a recipe: pick things and tools, and see what comes of it.
type trial struct {
	food  []string // what there is, one entry for every kind
	in    []string // what goes into the pot
	tools map[string]bool
	cur   int // 0.. food, 200.. tools, 300 cook, 301 empty the pot
	top   int
	hits  hits
}

const (
	trialCols = 9
	trialRows = 7
	potSize   = 8
)

func newTrial(g *Game) *trial {
	t := &trial{tools: map[string]bool{}}
	seen := map[string]bool{}
	for _, d := range g.DB.Dishes {
		for _, n := range d.Order {
			for _, id := range g.DB.Fits(n) {
				seen[id] = true
			}
		}
	}
	for id := range seen {
		if g.S.Larder(id) > 0 && !g.DB.Fishy(id) {
			t.food = append(t.food, id)
		}
	}
	sort.Slice(t.food, func(i, j int) bool {
		a, b := g.DB.Items[t.food[i]], g.DB.Items[t.food[j]]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.ID < b.ID
	})
	return t
}

func (t *trial) Covers() bool { return true }

func (t *trial) left(g *Game, id string) int {
	n := g.S.Larder(id)
	for _, q := range t.in {
		if q == id {
			n--
		}
	}
	return n
}

func (t *trial) press(g *Game, id int) {
	switch {
	case id == 1000:
		g.Pop()
		cookbook(g)
		g.Snd.Play("chon")
	case id >= 1000:
	case id >= 400:
		if k := id - 400; k < len(t.in) {
			t.in = append(t.in[:k], t.in[k+1:]...)
			g.Snd.Play("dat")
		}
	case id == 301:
		t.in = nil
		g.Snd.Play("dat")
	case id == 300:
		t.cook(g)
	case id >= 200:
		n := kitchenTools[id-200]
		if !g.S.Kitchen(n) {
			g.Snd.Play("sai")
			g.Note("Bếp chưa có "+data.Lower(data.Kitchen[n])+".", gfx.Sprite{})
			return
		}
		t.tools[n] = !t.tools[n]
		g.Snd.Play("chon")
	case id < len(t.food):
		if len(t.in) >= potSize || t.left(g, t.food[id]) <= 0 {
			g.Snd.Play("sai")
			return
		}
		t.in = append(t.in, t.food[id])
		g.Snd.Play("dat")
	}
}

func (t *trial) cook(g *Game) {
	var tools []string
	for _, n := range kitchenTools {
		if t.tools[n] {
			tools = append(tools, n)
		}
	}
	switch {
	case len(t.in) == 0:
		g.Snd.Play("sai")
		g.Note("Bỏ gì đó vào nồi đã.", gfx.Sprite{})
		return
	case g.S.Room("mon_hong", 0) == 0:
		g.Snd.Play("sai")
		g.Note("Túi đồ đầy rồi.", gfx.Sprite{})
		return
	}
	known := map[string]bool{}
	for _, d := range g.DB.Dishes {
		known[d.ID] = g.S.Knows(d.ID)
	}
	q := &served{id: "mon_hong", tools: tools}
	if d := g.S.Try(slices.Clone(tools), slices.Clone(t.in)); d != nil {
		q.id, q.fresh = d.ID, !known[d.ID]
	}
	*t = *newTrial(g)
	g.Push(q)
}

func (t *trial) Update(g *Game) {
	in := &g.In
	if in.Moved {
		id := t.hits.at(in.MX, in.MY)
		if id >= 0 && id < 400 {
			t.cur = id
		}
		if in.Click {
			if id >= 0 {
				t.press(g, id)
			}
			return
		}
	}
	if k := in.Slot - 1; k >= 0 && k < len(kitchenTools) {
		t.press(g, 200+k)
		return
	}
	n := len(t.food)
	old := t.cur
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		return
	case g.hit(BPrev | BNext):
		t.press(g, 1000)
		return
	case g.hit(BAlt): // take back what went in last
		t.press(g, 400+max(0, len(t.in)-1))
		return
	case g.hit(BOk):
		t.press(g, t.cur)
		return
	case in.Wheel != 0:
		t.top -= in.Wheel
	case t.cur >= 300:
		switch {
		case g.rep(BUp):
			t.cur = 200
		case g.rep(BRight):
			t.cur = 301
		case g.rep(BLeft) && t.cur == 301:
			t.cur = 300
		case g.rep(BLeft) && n > 0:
			t.cur = min(n-1, trialCols-1)
		}
	case t.cur >= 200:
		switch k := t.cur - 200; {
		case g.rep(BDown):
			t.cur = 300
		case g.rep(BRight):
			t.cur = 200 + min(len(kitchenTools)-1, k+1)
		case g.rep(BLeft) && k > 0:
			t.cur--
		case g.rep(BLeft) && n > 0:
			t.cur = min(n-1, trialCols-1)
		}
	default:
		switch {
		case g.rep(BLeft) && t.cur%trialCols > 0:
			t.cur--
		case g.rep(BRight) && (t.cur%trialCols == trialCols-1 || t.cur+1 >= n):
			t.cur = 200
		case g.rep(BRight):
			t.cur++
		case g.rep(BUp) && t.cur >= trialCols:
			t.cur -= trialCols
		case g.rep(BDown) && t.cur < n:
			t.cur = lower(t.cur, trialCols, n)
		}
		if n == 0 && t.cur < 200 {
			t.cur = 200
		}
	}
	if old != t.cur {
		g.Snd.Play("chon")
		if t.cur < 200 {
			t.top = max(min(t.top, t.cur/trialCols), t.cur/trialCols-trialRows+1)
		}
	}
	t.top = max(0, min(t.top, (n+trialCols-1)/trialCols-trialRows))
}

func (t *trial) Draw(g *Game) {
	p := &g.P
	t.hits = t.hits[:0]
	g.tiles()
	p.Board(8, 30, 392, 322)
	p.BigLeaf(204, 6, "Bếp nhà")
	w := p.Tab(22, 46, "Sổ món", false)
	t.hits.add(22, 46, w, 16, 1000)
	p.Tab(25+w, 46, "Nấu thử món mới", true)
	p.Fill(18, 62, 372, 2, gfx.RGB(0x4a9a44))
	const x0, y0, size = 37, 72, 36
	if len(t.food) == 0 {
		p.TC("Trong túi và tủ lạnh chưa có gì nấu được.", 204, 150, sub)
	}
	for i := t.top * trialCols; i < len(t.food) && i < (t.top+trialRows)*trialCols; i++ {
		x, y := x0+i%trialCols*size, y0+(i/trialCols-t.top)*size
		left := t.left(g, t.food[i])
		p.Slot(x, y, size-2, i == t.cur, left == 0, 0)
		ic := g.A.Item(g.DB.Items[t.food[i]])
		p.DrawEx(ic, x+(size-2-ic.W)/2, y+(size-2-ic.H+1)/2, false, map[bool]uint32{true: 80, false: 255}[left == 0])
		if left > 1 {
			p.Num(x+size-2, y+size-14, left)
		}
		t.hits.add(x, y, size, size, i)
		if i == t.cur {
			p.Draw(g.A.S("u/chuon"), x-8, y-6)
		}
	}
	p.Scroll(389, y0, trialRows*size, t.top, trialRows, (len(t.food)+trialCols-1)/trialCols)
	word := "Chọn đồ bỏ vào nồi, chọn cách nấu, rồi thử xem ra món gì."
	if t.cur < len(t.food) {
		word = g.DB.Items[t.food[t.cur]].Name
	}
	p.T(word, 28, 331, sub)
	// the pot
	const X = 408
	p.Board(X, 30, 224, 322)
	p.TC("Trong nồi", X+112, 48, ink)
	for i := 0; i < potSize; i++ {
		x, y := X+32+i%4*41, 62+i/4*41
		p.Slot(x, y, 38, false, i >= len(t.in), 0)
		if i < len(t.in) {
			ic := g.A.Item(g.DB.Items[t.in[i]])
			p.Mid(ic, x, y, 38)
			t.hits.add(x, y, 40, 40, 400+i)
		}
	}
	p.TC("Nấu bằng", X+112, 156, ink)
	for i, n := range kitchenTools {
		x, y := X+13+i*40, 170
		own := g.S.Kitchen(n)
		tint := gfx.Color(0)
		if t.tools[n] {
			tint = gfx.RGB(0xb8f08c)
		}
		p.Slot(x, y, 38, t.cur == 200+i, !own, tint)
		ic := g.A.S("u/bep_" + n)
		p.DrawEx(ic, x+(38-ic.W)/2, y+(38-ic.H)/2, false, map[bool]uint32{true: 255, false: 60}[own])
		t.hits.add(x, y, 40, 40, 200+i)
		if t.tools[n] {
			p.Frame(x, y, 38, 38, gfx.RGB(0x2f9a48))
		}
	}
	if k := t.cur - 200; k >= 0 && k < len(kitchenTools) {
		s := data.Kitchen[kitchenTools[k]]
		if !g.S.Kitchen(kitchenTools[k]) {
			s += " (chưa có, tạp hóa có bán)"
		}
		p.TC(s, X+112, 216, sub)
	}
	p.RedButton(X+32, 244, 74, 26, "Nấu")
	t.hits.add(X+32, 244, 74, 26, 300)
	p.Button(X+118, 246, 74, 22, "Bỏ ra hết", t.cur == 301)
	t.hits.add(X+118, 246, 74, 22, 301)
	if t.cur == 300 {
		p.Frame(X+30, 242, 78, 30, gold)
	}
	for i, l := range g.A.F.Wrap("Nấu sai thì ra món cháy, mất đồ. Nấu đúng thì món tự vào sổ.", 192) {
		p.T(l, X+16, 290+i*14, sub)
	}
	w = p.Key(X+16, 332, g.keyName(BAlt))
	p.T("lấy lại", X+20+w, 333, sub)
	w2 := p.Key(X+90, 332, g.keyName(BBack))
	p.T("đóng", X+94+w2, 333, sub)
}
