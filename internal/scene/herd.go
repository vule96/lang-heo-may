package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"slices"
	"strings"
)

// beast picks the picture of an animal as it is now; flip mirrors it.
func (g *Game) beast(a *world.Animal) (gfx.Sprite, bool) {
	k, f := a.K.ID, a.Pose
	if a.Go && !a.Swim {
		f = [4]int{1, 0, 2, 0}[int(a.Walk/float64(3+a.K.Size/4))%4]
	}
	switch {
	case a.Young:
		k += "_con"
	case k == "cuu" && a.B != nil && a.B.Wait*2 > a.K.Every:
		k = "cuu_tron"
	case k == "ngua" && f < 3 && a.B != nil && a.B.Out:
		k = "ngua_yen"
	}
	return g.A.S(fmt.Sprintf("a/%s.%s.%s%d", k, a.Coat, [4]string{"xuong", "len", "trai", "trai"}[a.Dir], f)), a.Dir == world.Right
}

// portrait is an animal standing sideways, for boards.
func (g *Game) portrait(k *data.Kind, coat string, young bool) gfx.Sprite {
	n := k.ID
	if young {
		n += "_con"
	}
	return g.A.S(fmt.Sprintf("a/%s.%s.trai0", n, coat))
}

// drawHerd paints the animals of a map and what belongs to them.
func (g *Game) drawHerd(m *world.Map, cx, cy int, add func(int, func())) {
	v, w := g.View, g.W
	for _, a := range w.Herd {
		x, y := int(a.X)-cx, int(a.Y)-cy
		if a.Map != m.ID || a.Hid || a == w.Ride || x < -40 || y < -8 || x > v.W+40 || y > v.H+60 {
			continue
		}
		add(int(a.Y), func() {
			s, fl := g.beast(a)
			if a.Swim { // only what is above the water
				up := s.H * 3 / 4
				y += int(math.Sin(float64(g.T)/25+a.X)) - 3
				v.Oval(x, y, s.W/2+2, 3, gfx.RGB(0x8fd0f8), 150)
				v.DrawEx(s.Sub(0, 0, s.W, up), x-s.W/2, y+1-up, fl, 255)
			} else {
				rx := a.K.Size * map[bool]int{true: 13, false: 9}[a.Dir > world.Up] / 10
				if a.Young {
					rx = rx * 7 / 10
				}
				v.Oval(x, y, max(4, rx), 2+a.K.Size/7, night, 62)
				if a.Trembling(g.T) {
					x += g.T / 2 % 2
				}
				if a.B != nil && a.B.Sick > 0 {
					s = g.A.dull(s)
				}
				v.DrawEx(s, x-s.W/2, y+2-s.H-int(a.Z), fl, 255)
			}
			sign := a.Bubble
			if a.BubT == 0 {
				sign = g.wish(a)
			}
			if sign != "" {
				v.Draw(g.A.S("u/b_"+sign), x-8, y-s.H-13+int(1.5*math.Sin(float64(g.T)/12+a.X)))
			}
		})
	}
	if w.Team != nil && w.Team.Map == m.ID {
		g.drawTeam(cx, cy, add)
	}
	house := strings.TrimRight(m.ID, "2")
	if house != "chuong_ga" {
		return
	}
	for i := range g.S.Eggs {
		e := &g.S.Eggs[i]
		if e.House == house {
			add(e.Y-4, func() {
				v.Oval(e.X-cx, e.Y-cy, 4, 1, night, 60)
				v.Draw(g.A.S("p/"+e.ID), e.X-3-cx, e.Y-7-cy)
				if e.Q > 0 && (g.T+e.X*3)%120 < 14 {
					v.Fill(e.X-cx, e.Y-9-cy, 1, 3, white)
					v.Fill(e.X-1-cx, e.Y-8-cy, 3, 1, white)
				}
			})
		}
	}
	for i, n := range g.S.Nests {
		if q := m.Places[fmt.Sprintf("o%d", i+1)]; n.Days > 0 {
			add(int(q.Y)-11, func() { v.Draw(g.A.S("p/o_trung"), int(q.X)-13-cx, int(q.Y)-36-cy) })
		}
	}
}

// dull is the coat of an animal that is ill: the colour has gone out of it.
func (a *Art) dull(s gfx.Sprite) gfx.Sprite {
	return a.keep(fmt.Sprintf("om %d,%d", s.X, s.Y), func() *gfx.Image {
		m := gfx.New(s.W, s.H)
		m.Draw(s, 0, 0)
		for i, c := range m.Pix {
			if c>>24 == 0 {
				continue
			}
			r, g, b := c&255, c>>8&255, c>>16&255
			l := (r*3 + g*5 + b*2) / 10
			mix := func(v, to gfx.Color) gfx.Color { return (v*45 + l*35 + to*20) / 100 }
			m.Pix[i] = c&0xff000000 | mix(r, 120) | mix(g, 128)<<8 | mix(b, 150)<<16
		}
		return m
	}).Whole()
}

// wish is the sign over an animal that wants something the player can see to.
func (g *Game) wish(a *world.Animal) string {
	if a.B == nil {
		return ""
	}
	switch {
	case a.B.Sick > 0:
		return "om"
	case a.B.Hungry > 0 && !a.B.Ate:
		return "doi"
	case g.S.Ready(a.B) && a.K.How == "keo_xen":
		return "len"
	case g.S.Ready(a.B):
		return "sua"
	}
	return ""
}

// care is the next thing to do for an animal ahead. more = it still waits for something, so it comes before other work.
func (p *play) care(g *Game, a *world.Animal) (h hint, more bool) {
	b, k := a.B, a.K
	top := 30 + k.Size*2
	h = hint{key: BOk, x: a.X, y: a.Y - float64(top)}
	reach := func(f func()) func() { // hands go out before it happens
		return func() {
			a.Rest(world.Standing, 60)
			p.tool, p.act = "", swing/2
			f()
		}
	}
	if b == nil {
		h.text, h.do = "Vuốt", reach(func() {
			a.Tell("tim")
			g.voice(a)
			g.S.Notice(k.ID, a.Coat)
			if own := g.friend(a); own != nil {
				g.romp(a, own)
				return
			}
			g.Note(a.Words, gfx.Sprite{})
		})
		return h, g.friend(a) != nil && g.S.Count["choi_ngay:"+a.Of.Name] != g.S.Day+1
	}
	h.alt = "Xem"
	st := p.hand(g)
	take := func() {
		h.text, h.do = map[string]string{"binh_sua": "Vắt sữa", "keo_xen": "Xén lông"}[k.How], reach(func() { p.milk(g, a) })
	}
	switch {
	case b.Sick > 0 && g.S.Has("thuoc_thu_y") > 0:
		h.text, h.do = "Cho uống thuốc", reach(func() {
			g.S.Cure(b)
			a.Tell("tim")
			g.Snd.Play("uong")
			g.Note(b.Name+" uống ngoan. Mai là khỏe.", g.A.S("i/thuoc_thu_y"))
		})
		return h, true
	case st.ID == "thuoc_giong" && k.Carry > 0 && b.Due == 0:
		h.text, h.do = "Phối giống", reach(func() { g.mate(a) })
		return h, true
	case g.S.Ready(b) && g.S.Owns(k.How) && g.S.Room(k.Give, b.Grade()) > 0:
		take()
		return h, true
	case !b.Petted:
		h.text, h.do = "Vuốt", reach(func() {
			if g.W.Temper(a) == world.Sulky {
				a.Dir = [4]world.Dir{world.Up, world.Down, world.Right, world.Left}[g.W.Me.Dir]
				g.Note(b.Name+" chịu quay đầu lại rồi. Mấy hôm nay chưa ai vuốt nó.", gfx.Sprite{})
			}
			g.S.Stroke(b)
			g.Feel("vui", 60)
			a.Tell("tim")
			g.voice(a)
		})
		return h, true
	case !b.Brushed && big(k) && g.S.Owns("ban_chai"):
		h.text, h.do = "Chải lông", reach(func() {
			g.S.Comb(b)
			a.Tell("tim")
			g.Snd.Play("chai")
		})
		return h, true
	case g.S.Ready(b) && g.S.Owns(k.How): // the bag is full, and will say so
		take()
		return h, false
	case g.S.Ready(b):
		h.text, h.do = "Xem", func() {
			g.Refuse()
			g.Note(fmt.Sprintf("Cần %s. Trại bò ông Nghé có bán.", data.Lower(g.DB.Items[k.How].Name)), g.A.S("i/"+k.How))
		}
		return h, false
	}
	switch {
	case b.Away && (!a.Young || g.S.Pet("ngua") == nil):
		h.text, h.do = "Dắt về", func() { p.swap(g, a) }
	case k.ID == "ngua" && !a.Young && b.Sick == 0 && !b.Away:
		h.text, h.do = "Cưỡi", func() { p.mount(g, a) }
	case k.ID == "trau" && !a.Young && b.Sick == 0 && a != g.W.Team:
		h.text, h.do = "Thắng trâu", func() { p.harness(g, a) }
	case a == g.W.Team:
		h.text, h.alt, h.do = "Bỏ hàng lên xe", "Tháo xe", func() { g.Snd.Play("mo"); g.Push(newBag(g, bagShip)) }
	case st.ID == "banh_thuong" && k.House == "" && g.S.Count["banh"] != g.S.Day+1:
		h.text, h.do = "Cho ăn bánh", reach(func() {
			g.S.TakeAt(p.slot, 1)
			g.S.Count["banh"] = g.S.Day + 1
			b.Warm(20)
			a.Tell("tim")
			g.Snd.Play("an")
		})
	default:
		if t := (map[string]string{"coi": "Thổi còi", "vot": "Vung vợt"})[st.ID]; t != "" { // what is in the hand comes before looking
			h.text, h.do = t, func() { p.use(g) }
			break
		}
		h.text, h.alt, h.do = "Xem", "", func() { g.Push(newStock(g, b)) }
	}
	return h, false
}

func big(k *data.Kind) bool { return k.Size > 9 }

// mate asks a neighbour for the father, if he is a friend; a stranger gets whichever comes along.
func (g *Game) mate(a *world.Animal) {
	b, k := a.B, a.K
	give := func(father *sim.Beast) {
		if why := g.S.Mate(b, father); why != "" {
			g.Refuse()
			g.Note(why, gfx.Sprite{})
			return
		}
		a.Tell("tim")
		g.Snd.Play("quen")
		g.Note(fmt.Sprintf("Chừng %d ngày nữa %s sinh.", k.Carry, b.Name), g.A.S("i/thuoc_giong"))
	}
	who, l := g.S.Fathers(b.Kind)
	if len(l) < 2 || !g.S.Grown(b) || b.Sick > 0 || g.S.Stalls(k.House) <= 0 { // nothing to choose, or it will not come to that
		give(nil)
		return
	}
	q := &chooser{title: "Xin giống con nào?", rule: data.Upper(g.DB.People[who].Name) + " cho chọn. Con non theo mẹ, theo bố, có khi theo đời trước nữa."}
	for _, f := range l {
		q.l = append(q.l, option{icon: g.portrait(k, f.Coat, false), name: k.Name + " " + k.Colour[f.Coat], note: f.Name})
	}
	q.then = func(i int) {
		if i >= 0 {
			give(l[i])
		}
	}
	g.Push(q)
}

// milk takes what the animal gives and lifts it for all to see.
func (p *play) milk(g *Game, a *world.Animal) {
	st, ok := g.S.Milk(a.B)
	i := g.DB.Items[st.ID]
	if !ok {
		g.Refuse()
		g.Note("Túi đồ đầy rồi.", g.A.Item(i))
		return
	}
	g.Snd.Play(map[string]string{"binh_sua": "vat_sua", "keo_xen": "xen"}[a.K.How])
	p.lift, p.liftT = g.A.Item(i), 50
	g.Note("+1 "+graded(i, st.Q), g.A.Item(i))
}

// graded is a name with its quality: "Sữa bò hảo hạng".
func graded(i *data.Item, q int) string {
	return i.Name + [4]string{"", " ngon", " hảo hạng", " vàng"}[q]
}

// voice lets an animal be heard; young ones squeak.
func (g *Game) voice(a *world.Animal) {
	n := a.K.Voice
	if a.Young {
		n += "_con"
	}
	g.Snd.Play(n)
}

// chatter is the now and then of animals within hearing.
func (g *Game) chatter() {
	if g.T%97 != 0 {
		return
	}
	var near []*world.Animal
	for _, a := range g.W.Herd {
		if a.Map == g.W.Me.Map && !a.Hid && a.Pose != world.Lying && math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y) < 240 {
			near = append(near, a)
		}
	}
	if len(near) == 0 || hash(g.T) > .16+.03*float64(min(8, len(near))) {
		return
	}
	a := near[int(hash(g.T*3)*float64(len(near)))]
	n := a.K.Voice
	if a.Young {
		n += "_con"
	}
	g.Snd.Play(n + "_xa")
}

// ---- the barns

// barnSpots is what there is to do in a barn: the store, the troughs, the nests and the machines.
func barnSpots(house string) []act {
	fill := func(g *Game, _ *play) { g.fill(house) }
	food := map[bool]string{true: "cám", false: "cỏ"}[house == "chuong_ga"]
	l := []act{{"kho", 14, func(g *Game) string { return "Đổ " + food + " vào máng" }, fill}}
	if house != "chuong_ngua" {
		l = append(l, act{"thung", 14, say("Thùng gửi bán"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagShip)) }})
	}
	for i := 1; i <= 8; i++ {
		l = append(l, act{fmt.Sprint("mang", i), 9, func(g *Game) string {
			if g.S.Trough[house] < g.S.Holds(house) && g.S.Fed(house) > 0 {
				return "Đổ " + food + " vào máng"
			}
			return ""
		}, fill})
	}
	for i := 0; i < sim.Brood && house == "chuong_ga"; i++ {
		l = append(l, act{fmt.Sprint("o", i+1), 7, func(g *Game) string {
			switch {
			case slices.ContainsFunc(g.S.Beasts, func(b *sim.Beast) bool { return b.Nest == i+1 }): // the bird on it is stroked instead
				return ""
			case g.S.Nests[i].Days > 0:
				return "Xem ổ ấp"
			}
			return "Ấp trứng"
		}, func(g *Game, p *play) { g.nest(p, i) }})
	}
	for _, id := range []string{"may_xot", "may_pho_mai", "may_len", "khung_cui"} {
		l = append(l, act{id, 9, func(g *Game) string {
			if m := g.machine(id); m.House == house && g.S.Owns(id) {
				return map[string]string{"may_xot": "Đánh xốt", "may_pho_mai": "Làm phô mai", "may_len": "Cuộn len", "khung_cui": "Dệt lụa"}[id]
			}
			return ""
		}, func(g *Game, p *play) { g.work(p, g.machine(id)) }})
	}
	return l
}

func (g *Game) machine(id string) *data.Machine {
	for _, m := range g.DB.Machines {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// fill carries food from the store to the troughs.
func (g *Game) fill(house string) {
	food, icon, unit := "cỏ khô", "i/co_kho", "suất"
	if house == "chuong_ga" {
		food, icon = "cám", "i/cam_ga"
		if n := g.S.Has("bap"); n > 0 && g.S.Trough[house] >= g.S.Holds(house) || n > 0 && g.S.Grain == 0 {
			g.Ask(nil, "", fmt.Sprintf("Trong túi có %d trái bắp. Xay ra được %d suất cám.", n, n*3), []string{"Xay hết", "Để dành"}, func(i int) {
				if i == 0 {
					g.S.Take("bap", n)
					g.S.Grain += n * 3
					g.Snd.Play("gieo")
					g.Note(fmt.Sprintf("Kho có %d suất cám.", g.S.Grain), g.A.S(icon))
				}
			})
			return
		}
	}
	n := g.S.FillTrough(house)
	switch {
	case n > 0:
		g.Snd.Play("gieo")
		g.Note(fmt.Sprintf("Đổ %d %s %s. Kho còn %d.", n, unit, food, g.S.Fed(house)), g.A.S(icon))
	case g.S.Fed(house) == 0:
		g.Refuse()
		g.Note(map[bool]string{true: "Hết cám rồi. Mua ở trại gà, hay xay bắp cũng được.", false: "Hết cỏ khô rồi. Cắt cỏ ngoài ruộng, hay mua ở trại bò."}[house == "chuong_ga"], g.A.S(icon))
	default:
		g.Note(fmt.Sprintf("Máng còn đầy. Kho có %d suất.", g.S.Fed(house)), g.A.S(icon))
	}
}

// nest lays an egg to be hatched: the one in the hand, or the best in the bag.
func (g *Game) nest(p *play, i int) {
	if n := g.S.Nests[i]; n.Days > 0 {
		g.Tell(fmt.Sprintf("Ổ rơm ấm sực. Áp tai vào nghe lạo xạo. Còn %d ngày nữa thì nở.", n.Days), nil)
		return
	}
	slot := -1
	for k, st := range g.S.Bag {
		if (st.ID == "trung" || st.ID == "trung_vit") && st.N > 0 && (slot < 0 || k == p.slot) {
			slot = k
		}
	}
	if slot < 0 {
		g.Refuse()
		g.Note("Chưa có trứng nào để ấp.", g.A.S("i/trung"))
		return
	}
	if g.S.Stalls("chuong_ga") <= 0 {
		g.Refuse()
		g.Note("Chuồng gà chật rồi, nở ra không có chỗ.", gfx.Sprite{})
		return
	}
	name := data.Lower(g.itemOf(g.S.Bag[slot]).Name)
	lay := func(hen *sim.Beast) {
		if why := g.S.Hatch(i, slot, hen); why != "" {
			g.Refuse()
			g.Note(why, gfx.Sprite{})
			return
		}
		g.Snd.Play("dat")
		g.Note(fmt.Sprintf("Đặt %s vào ổ, %d ngày nữa nở.", name, g.S.Nests[i].Days), g.A.S("p/o_trung"))
		if hen != nil {
			if a := g.W.Of(hen); a != nil {
				g.W.Home(a)
				g.voice(a)
			}
		}
	}
	hens := g.S.Sitters(map[string]string{"trung": "ga", "trung_vit": "vit"}[g.S.Bag[slot].ID])
	if len(hens) == 0 {
		lay(nil)
		return
	}
	q := &chooser{title: "Con nào ngồi ổ?", rule: "Con non theo dòng nó. Trong lúc ấp nó không đẻ."}
	for _, b := range hens {
		q.l = append(q.l, option{icon: g.portrait(g.S.Of(b), b.Coat, false), name: b.Name, note: fmt.Sprintf("%d tim", b.Hearts())})
	}
	q.l = append(q.l, option{icon: g.A.S("p/o_trung"), name: "Để ổ rơm", note: "không rõ mẹ"})
	q.then = func(n int) {
		switch {
		case n < 0:
		case n < len(hens):
			lay(hens[n])
		default:
			lay(nil)
		}
	}
	g.Push(q)
}

// work runs a machine on everything in the bag that it takes.
func (g *Game) work(p *play, m *data.Machine) {
	out := g.S.Run(m)
	if len(out) == 0 {
		g.Refuse()
		g.Note(map[string]string{"may_xot": "Bỏ trứng vào túi rồi quay lại đây.", "may_pho_mai": "Bỏ sữa vào túi rồi quay lại đây.", "may_len": "Bỏ lông cừu vào túi rồi quay lại đây.", "khung_cui": "Đủ năm cái kén mới dệt được một tấm."}[m.ID], g.A.S("p/"+m.ID))
		return
	}
	g.Snd.Play(m.ID)
	for _, st := range out {
		i := g.itemOf(st)
		g.Note(fmt.Sprintf("+%d %s", st.N, graded(i, st.Q)), g.A.Item(i))
		p.lift, p.liftT = g.A.Item(i), 60
	}
}

// egg finds what lies in the straw at a point.
func (g *Game) egg(x, y float64) (best *sim.Egg) {
	const reach = 17.
	near := 2 * reach
	for i := range g.S.Eggs {
		e := &g.S.Eggs[i]
		if e.House != strings.TrimRight(g.W.Me.Map, "2") {
			continue
		}
		d := math.Hypot(float64(e.X)-x, float64(e.Y)-3-y)
		if d >= reach {
			continue
		}
		if g.S.Room(e.ID, e.Q) == 0 { // one that still fits in the bag comes first
			d += reach
		}
		if d < near {
			best, near = e, d
		}
	}
	return best
}

func (p *play) gather(g *Game, e *sim.Egg) {
	st, ok := g.S.PickEgg(e)
	i := g.itemOf(st)
	if !ok {
		g.Refuse()
		g.Note("Túi đồ đầy rồi.", g.A.Item(i))
		return
	}
	g.Snd.Play("hai")
	p.lift, p.liftT = g.A.Item(i), 24
	g.Note("+1 "+graded(i, st.Q), g.A.Item(i))
}

// ring is the bell that opens the pasture and calls everybody home.
func ring(house string) act {
	return act{map[string]string{"chuong_ga": "chuong1", "chuong_bo": "chuong2"}[house], 13, func(g *Game) string {
		if l := g.S.Herd(house); slices.ContainsFunc(l, (*sim.Beast).Shut) || !slices.ContainsFunc(l, func(b *sim.Beast) bool { return b.Out }) {
			return map[string]string{"chuong_ga": "Thả gà vịt", "chuong_bo": "Lùa ra đồng cỏ"}[house]
		}
		return "Gọi về chuồng"
	}, func(g *Game, _ *play) {
		g.Snd.Play("chuong_dan")
		if why := g.W.Ring(house); why != "" {
			g.Note(why, gfx.Sprite{})
		}
	}}
}

// dusk: a dog that has learnt it drives everybody home by itself.
func (g *Game) dusk() {
	d := g.S.Herds()
	if d == nil || g.S.Count["lua_dan"] == g.S.Day+1 || g.S.Clock() < sim.Gather {
		return
	}
	g.S.Count["lua_dan"] = g.S.Day + 1
	any := false
	for _, h := range [2]string{"chuong_ga", "chuong_bo"} {
		for _, b := range g.S.Herd(h) {
			if b.Out {
				any = true
				g.W.Ring(h)
				break
			}
		}
	}
	if any {
		g.Snd.Play("gau")
		g.Note(d.Name+" lùa cả đàn về chuồng.", g.portrait(g.DB.Kinds["cho"], d.Coat, false))
	}
}
