package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

// play is the village itself: walking, working, time.
type play struct {
	slot  int
	leafT int // frames the name of the thing in hand stays up
	act   int // frames left in the present motion
	tool  string
	aim   [2]int // tile the motion is aimed at
	lift  gfx.Sprite
	liftT int
	way   []world.Pt // where a mouse click sends the feet
	after func()
	drops []drop
	hits  hits
	eatT  int // a second press is needed to eat raw things
	shake int
	hint  hint
	step  float64
}

type drop struct { // bits flying up from a tile
	x, y, vx, vy float64
	c            gfx.Color
	t            int
}

type hint struct {
	key  Btn
	text string
	alt  string
	x, y float64
	do   func()
}

const swing = 22 // frames of one tool stroke

func newPlay() *play { return &play{leafT: 150} }

func (p *play) hand(g *Game) *sim.Stack { return &g.S.Bag[p.slot] }

func (p *play) Update(g *Game) {
	s, w := g.S, g.W
	m := w.Maps[w.Me.Map]
	if p.leafT > 0 {
		p.leafT--
	}
	if p.eatT > 0 {
		p.eatT--
	}
	if p.shake > 0 {
		p.shake--
	}
	if p.liftT > 0 {
		p.liftT--
	}
	for i := 0; i < len(p.drops); i++ {
		d := &p.drops[i]
		d.x, d.y, d.vy, d.t = d.x+d.vx, d.y+d.vy, d.vy+.16, d.t-1
		if d.t <= 0 {
			p.drops = append(p.drops[:i], p.drops[i+1:]...)
			i--
		}
	}
	if g.Busy() {
		w.Me.Go = false
		return
	}
	g.tune(m)
	if m.Outdoor {
		collect, faint := s.Tick([3]float64{1. / 58, 1. / 42, 1. / 30}[g.Set.Pace])
		if collect {
			g.cart()
		}
		if faint {
			g.faint()
			return
		}
	}
	w.Step(m.Outdoor)
	if p.act > 0 {
		w.Me.Go = false
		p.motion(g)
		return
	}
	p.menus(g)
	if g.Top() != Scene(p) || g.Busy() {
		return
	}
	p.walk(g, m)
	if g.Busy() {
		return
	}
	p.hint = p.look(g, m)
	switch {
	case g.In.Click:
		p.click(g, m)
	case g.In.Drag && g.T%9 == 0 && p.after == nil: // a held button leads the way
		k := float64(g.Scale) / float64(g.ViewZ)
		p.way = g.W.Way(g.cam[0]+float64(g.In.MX)*k, g.cam[1]+float64(g.In.MY)*k)
	case g.hit(BOk):
		if p.hint.do != nil {
			p.way = nil
			p.hint.do()
		} else {
			p.use(g)
		}
	case g.hit(BAlt):
		p.way = nil
		p.offer(g)
	}
}

func (p *play) menus(g *Game) {
	switch {
	case g.hit(BBag):
		g.Snd.Play("mo")
		g.Push(newBag(g, bagOnly))
	case g.hit(BMap):
		g.Snd.Play("mo")
		g.Push(newCalendar(g))
	case g.hit(BFolk):
		g.Snd.Play("mo")
		g.Push(newFolk(g))
	case g.hit(BBack | BMenu):
		g.Snd.Play("mo")
		g.Push(newPause(g))
	case g.hit(BIn):
		g.Set.Zoom = min(g.Scale, g.Set.Zoom+1)
	case g.hit(BOut):
		g.Set.Zoom = max(0, g.Set.Zoom-1)
	}
	old := p.slot
	if g.In.Slot > 0 && g.In.Slot <= 8 {
		p.slot = g.In.Slot - 1
	}
	if g.rep(BNext) || g.In.Wheel < 0 {
		p.slot = (p.slot + 1) % 8
	}
	if g.rep(BPrev) || g.In.Wheel > 0 {
		p.slot = (p.slot + 7) % 8
	}
	if old != p.slot {
		p.leafT, p.eatT = 130, 0
		g.Snd.Play("chon")
	}
}

func (p *play) walk(g *Game, m *world.Map) {
	b := &g.W.Me
	dx, dy := 0., 0.
	if g.down(BLeft) {
		dx--
	}
	if g.down(BRight) {
		dx++
	}
	if g.down(BUp) {
		dy--
	}
	if g.down(BDown) {
		dy++
	}
	sp := 1.45
	if g.Set.Run != g.down(BRun) {
		sp = 2.35
	}
	if g.S.Tired > 80 {
		sp *= .7
	}
	if dx != 0 || dy != 0 {
		p.way, p.after = nil, nil
	} else if len(p.way) > 0 {
		q := p.way[0]
		dx, dy = q.X-b.X, q.Y-b.Y
		if math.Abs(dx) < sp && math.Abs(dy) < sp {
			b.X, b.Y = q.X, q.Y
			if p.way = p.way[1:]; len(p.way) == 0 && p.after != nil {
				f := p.after
				p.after = nil
				f()
			}
			return
		}
		if math.Abs(dx) >= sp {
			dx, dy = math.Copysign(1, dx), 0
		} else {
			dx, dy = 0, math.Copysign(1, dy)
		}
	}
	if dx == 0 && dy == 0 {
		b.Go = false
		return
	}
	if dx != 0 && dy != 0 {
		sp *= .74
	}
	switch { // keep looking the same way on a diagonal
	case dx < 0 && (dy == 0 || b.Dir == world.Left):
		b.Dir = world.Left
	case dx > 0 && (dy == 0 || b.Dir == world.Right):
		b.Dir = world.Right
	case dy < 0:
		b.Dir = world.Up
	case dy > 0:
		b.Dir = world.Down
	}
	if !g.W.Move(dx*sp, dy*sp) {
		p.way, p.after = nil, nil
	}
	if p.step += sp; p.step > 24 && b.Go {
		p.step = 0
		snd := "chan_co"
		switch m.GroundAt(int(b.X), int(b.Y)) {
		case 'p', 's', 'c':
			snd = "chan_dat"
		case 'v', 'f':
			snd = "chan_go"
		}
		if g.S.Season() == 3 && m.Outdoor && snd == "chan_co" {
			snd = "chan_tuyet"
		}
		g.Snd.Play(snd)
	}
	if d := m.DoorAt(b.X, b.Y); d != nil {
		p.door(g, d)
	}
}

// door walks through, or tells why not.
func (p *play) door(g *Game, d *world.Door) {
	to, spot := d.To, d.Spot
	if to == "nha_minh" {
		to = g.home()
	}
	if to == "" {
		return
	}
	if why := g.locked(to); why != "" && !d.Edge {
		g.W.Me.Y += 3
		p.way = nil
		g.Snd.Play("cua_khoa")
		g.Tell(why, nil)
		return
	}
	if d.Edge && g.W.Maps[g.W.Me.Map].Outdoor {
		g.Fade(func() { g.W.Place(to, spot) })
	} else {
		g.Snd.Play("cua")
		g.Fade(func() {
			g.W.Place(to, spot)
			if len(g.W.Me.Map) > 7 && g.W.Me.Map[:8] == "nha_minh" {
				g.W.Me.Dir = world.Up
			}
		})
	}
	p.way, p.after = nil, nil
}

// home is the room behind one's own door: it grows with the house.
func (g *Game) home() string {
	if n := g.S.Count["nha"]; n > 0 {
		return fmt.Sprintf("nha_minh%d", n+1)
	}
	return "nha_minh"
}

// locked says why a door stays shut, or "".
func (g *Game) locked(to string) string {
	s := g.S
	if sh := g.DB.Shops[to]; sh != nil && !s.Open(sh) {
		if s.Storm() {
			return "Bão to, nhà nào cũng then cửa."
		}
		f := func(v int) string { return fmt.Sprintf("%d:%02d", v/100, v%100) }
		t := fmt.Sprintf("%s đóng cửa. Mở %s–%s", sh.Name, f(sh.Open[0]), f(sh.Open[1]))
		if len(sh.Rest) > 0 {
			t += ", nghỉ " + data.Weekdays[sh.Rest[0]]
		}
		return t + "."
	}
	switch to {
	case "nong_trai":
		if s.Storm() {
			return "Gió giật muốn bay cửa. Hôm nay ở trong nhà thôi."
		}
	case "nha_ti_hon":
		return "Có tiếng cười khúc khích trong thân cây, rồi im bặt."
	case "mo_ho":
		if s.Season() != 3 {
			return "Nước mênh mông, không sang được."
		}
	case "nha_truong_lang", "nha_canh", "nha_que", "nha_ba_voi", "nha_hao", "nha_roi", "nha_mo", "nha_rung", "nha_luoi", "den_lang", "dinh_lang":
		if m := s.Clock(); m < 7*60 || m >= 20*60 {
			return "Cửa cài then rồi. Mai quay lại vậy."
		}
	}
	return ""
}

// front is the point just before the player's feet, and the tile under it.
func (g *Game) front() (x, y float64, tx, ty int) {
	b := g.W.Me
	x, y = b.X+world.DX[b.Dir]*13, b.Y-4+world.DY[b.Dir]*13
	return x, y, int(x) >> 4, int(y) >> 4
}

// look finds what the main button would do right now.
func (p *play) look(g *Game, m *world.Map) hint {
	x, y, tx, ty := g.front()
	if a := g.W.Someone(17); a != nil {
		h := hint{key: BOk, text: "Nói chuyện", x: a.X, y: a.Y - 46, do: func() { g.meet(a) }}
		if m.Outdoor && g.S.Wet() {
			h.y -= 8 // over the umbrella
		}
		if st := p.hand(g); st.N > 0 && g.itemOf(*st).Kind != "dung_cu" && !g.S.Rel(a.P.ID).Gifted {
			h.alt = "Tặng"
		}
		return h
	}
	var best hint
	near := 1.0 // the closest thing wins, measured by its own reach
	for _, sp := range spots[m.ID] {
		q, ok := m.Places[sp.at]
		if !ok {
			continue
		}
		if d := math.Hypot(q.X+world.DX[q.Dir]*10-x, (q.Y+world.DY[q.Dir]*10-y)*1.1) / (sp.reach + 10); d < near {
			if t := sp.text(g); t != "" {
				best, near = hint{key: BOk, text: t, x: q.X, y: q.Y - 30, do: func() { sp.do(g, p) }}, d
			}
		}
	}
	if best.do != nil {
		return best
	}
	st := p.hand(g)
	if k := m.GroundAt(int(x), int(y)); k == 'w' && st.ID == "binh_tuoi" && g.S.Water < g.S.CanSize() {
		return hint{key: BOk, text: "Múc nước", x: x, y: y - 20, do: func() { p.fillCan(g) }}
	}
	if m.ID == "nong_trai" {
		if t := g.S.At(tx, ty); t != nil && t.Ripe && !t.Dead && !(g.DB.Crops[t.Crop] != nil && g.DB.Crops[t.Crop].Grass) {
			n := "Hái"
			if c := g.DB.Crops[t.Crop]; c != nil && c.Again == 0 {
				n = "Thu hoạch"
			}
			return hint{key: BOk, text: n, x: float64(tx*16 + 8), y: float64(ty*16 - 8), do: func() { p.pick(g, tx, ty) }}
		}
		if st.N > 0 && g.S.At(tx, ty) != nil {
			if v := p.verb(g, st); v != "" {
				return hint{key: BOk, text: v, x: float64(tx*16 + 8), y: float64(ty*16 - 12), do: func() { p.use(g) }}
			}
		}
	}
	return hint{}
}

func (p *play) verb(g *Game, st *sim.Stack) string {
	switch i := g.itemOf(*st); i.Kind {
	case "dung_cu":
		return map[string]string{"cuoc": "Cuốc", "liem": "Cắt", "riu": "Bổ", "bua": "Đập", "binh_tuoi": "Tưới"}[i.ID]
	case "hat":
		return "Gieo"
	case "cay_giong":
		return "Trồng"
	case "dat":
		return "Dựng rào"
	}
	if st.ID == "phan_u" {
		return "Bón"
	}
	return ""
}

func (p *play) pick(g *Game, tx, ty int) {
	st, ok := g.S.Pick(tx, ty)
	if !ok {
		g.Snd.Play("sai")
		g.Note("Túi đồ đầy rồi.", gfx.Sprite{})
		return
	}
	i := g.itemOf(st)
	g.Snd.Play("hai")
	p.lift, p.liftT = g.A.Item(i), 24
	name := i.Name
	if st.Q > 0 {
		name += [4]string{"", " ngon", " hảo hạng", " vàng"}[st.Q]
	}
	g.Note(fmt.Sprintf("+%d %s", st.N, name), g.A.Item(i))
}

func (p *play) fillCan(g *Game) {
	g.S.Water = g.S.CanSize()
	g.Snd.Play("muc_nuoc")
	g.Note(fmt.Sprintf("Bình đầy, tưới được %d ô.", g.S.Water), g.A.S("i/binh_tuoi"))
}

// use does what the thing in the hand is for.
func (p *play) use(g *Game) {
	st := p.hand(g)
	if st.N == 0 {
		return
	}
	i := g.itemOf(*st)
	_, _, tx, ty := g.front()
	farm := g.W.Me.Map == "nong_trai"
	switch i.Kind {
	case "dung_cu":
		if i.ID == "can_cau" {
			return
		}
		p.tool, p.act, p.aim = i.ID, swing, [2]int{tx, ty}
		if !farm {
			p.aim = [2]int{-1, -1}
		}
	case "hat":
		if !farm {
			return
		}
		n, why := g.S.Sow(i.Of, tx, ty)
		if n == 0 {
			g.Snd.Play("sai")
			g.Note(why, g.A.Item(i))
			return
		}
		g.Snd.Play("gieo")
		p.burst(float64(tx*16+8), float64(ty*16+8), 14, gfx.RGB(0xffe9b0), gfx.RGB(0xd8b070))
		g.S.TakeAt(p.slot, 1)
	case "cay_giong":
		if !farm {
			return
		}
		if why := g.S.Plant(i.Of, tx, ty); why != "" {
			g.Snd.Play("sai")
			g.Note(why, g.A.Item(i))
			return
		}
		g.Snd.Play("cuoc")
		g.S.TakeAt(p.slot, 1)
	case "dat":
		if t := g.S.At(tx, ty); farm && t != nil && t.K == sim.Bare {
			t.K = sim.Fence
			g.S.TakeAt(p.slot, 1)
			g.Snd.Play("go")
		}
	default:
		if st.ID == "phan_u" && farm && g.S.Fertilize(tx, ty) {
			g.S.TakeAt(p.slot, 1)
			g.Snd.Play("gieo")
			p.burst(float64(tx*16+8), float64(ty*16+8), 8, gfx.RGB(0x5a3a2a), gfx.RGB(0x8a5a3a))
		}
	}
}

// motion plays a stroke; the blow lands two thirds of the way through.
func (p *play) motion(g *Game) {
	p.act--
	if p.act != swing/3 {
		return
	}
	x, y := p.aim[0], p.aim[1]
	r := g.S.Use(p.tool, x, y)
	if r.Sound != "" {
		g.Snd.Play(r.Sound)
	}
	cx, cy := float64(x*16+8), float64(y*16+8)
	switch {
	case p.tool == "binh_tuoi" && r.Sound == "tuoi":
		fx, fy, _, _ := g.front()
		p.burst(fx, fy-4, 16, gfx.RGB(0xc4ecff), gfx.RGB(0x7cc8f6))
	case r.Hit:
		c := map[string][2]uint32{"cuoc": {0xb57442, 0xe8ae72}, "liem": {0x80d052, 0x42a04a}, "riu": {0xe2a868, 0xa8683e}, "bua": {0xc8c8d4, 0x7c7c94}}[p.tool]
		p.burst(cx, cy, 10, gfx.RGB(c[0]), gfx.RGB(c[1]))
	}
	if p.tool == "bua" || p.tool == "riu" {
		p.shake = 5
	}
	if r.Say != "" {
		g.Note(r.Say, gfx.Sprite{})
	}
	for _, st := range r.Give {
		i := g.itemOf(st)
		if g.S.Add(st.ID, st.N, 0) > 0 {
			g.Note("Túi đồ đầy, rơi lại dưới đất.", g.A.Item(i))
		} else {
			g.Note(fmt.Sprintf("+%d %s", st.N, i.Name), g.A.Item(i))
		}
	}
}

func (p *play) burst(x, y float64, n int, a, b gfx.Color) {
	for i := 0; i < n; i++ {
		c := a
		if i%2 == 1 {
			c = b
		}
		p.drops = append(p.drops, drop{x + hash(i+p.act)*10 - 5, y + hash(i*3)*4 - 2, hash(i*7+3)*2 - 1, -1.2 - hash(i*5)*1.3, c, 16 + i%8})
	}
}

// offer gives the thing in hand to the person ahead, or eats it.
func (p *play) offer(g *Game) {
	st := p.hand(g)
	if st.N == 0 {
		return
	}
	i := g.itemOf(*st)
	if a := g.W.Someone(17); a != nil {
		if i.Kind == "dung_cu" {
			return
		}
		g.gift(a, p.slot)
		return
	}
	if !i.Eat() {
		return
	}
	if i.Kind != "mon" && i.Kind != "dac_biet" && p.eatT == 0 {
		p.eatT = 100
		g.Note(fmt.Sprintf("Bấm %s lần nữa để ăn %s.", g.keyName(BAlt), data.Lower(i.Name)), g.A.Item(i))
		return
	}
	p.eatT = 0
	ic := g.A.Item(i)
	if g.S.Eat(p.slot) {
		g.Snd.Play("an")
		p.lift, p.liftT = ic, 30
		t := fmt.Sprintf("Thể lực +%d", i.Heal)
		if i.Heal < 0 {
			t = "Đắng nghét! Bụng quặn lên."
		}
		g.Note(t, ic)
	}
}

// click: with the mouse alone one can walk, work and talk.
func (p *play) click(g *Game, m *world.Map) {
	if i := p.hits.at(g.In.MX, g.In.MY); i >= 0 {
		if i < 8 {
			if p.slot == i {
				g.Push(newBag(g, bagOnly))
				g.Snd.Play("mo")
			}
			p.slot, p.leafT = i, 130
			g.Snd.Play("chon")
		} else if i == 20 {
			g.Push(newCalendar(g))
			g.Snd.Play("mo")
		}
		return
	}
	k := float64(g.Scale) / float64(g.ViewZ)
	x, y := g.cam[0]+float64(g.In.MX)*k, g.cam[1]+float64(g.In.MY)*k
	b := &g.W.Me
	face := func(tx, ty float64) {
		if dx, dy := tx-b.X, ty-b.Y; math.Abs(dx) > math.Abs(dy) {
			b.Dir = world.Left
			if dx > 0 {
				b.Dir = world.Right
			}
		} else {
			b.Dir = world.Up
			if dy > 0 {
				b.Dir = world.Down
			}
		}
	}
	try := func() { // act on whatever is ahead now
		if h := p.look(g, m); h.do != nil {
			h.do()
		}
	}
	walk := func(tx, ty float64, f func()) {
		if p.way = g.W.Way(tx, ty); p.way != nil {
			if n := len(p.way); !m.Free(tx, ty) && n > 1 {
				p.way = p.way[:n-1]
			}
			p.after = f
		}
	}
	for _, a := range g.W.Here(m.ID) {
		if math.Abs(a.X-x) < 12 && y < a.Y+4 && y > a.Y-40 {
			if math.Hypot(a.X-b.X, a.Y-b.Y) < 46 {
				face(a.X, a.Y)
				g.meet(a)
			} else {
				walk(a.X, a.Y+14, func() { face(a.X, a.Y); try() })
			}
			return
		}
	}
	for _, sp := range spots[m.ID] {
		if q, ok := m.Places[sp.at]; ok && math.Hypot(q.X+world.DX[q.Dir]*12-x, q.Y+world.DY[q.Dir]*14-y) < 22 {
			sp, q := sp, q
			walk(q.X, q.Y, func() {
				b.Dir = q.Dir
				if sp.text(g) != "" {
					sp.do(g, p)
				}
			})
			return
		}
	}
	tx, ty := int(x)>>4, int(y)>>4
	if t := g.S.At(tx, ty); m.ID == "nong_trai" && t != nil {
		cx, cy := float64(tx*16+8), float64(ty*16+10)
		act := func() {
			face(cx, cy)
			if _, _, fx, fy := g.front(); fx == tx && fy == ty {
				try()
			}
		}
		st := p.hand(g)
		if t.Ripe || st.N > 0 && p.verb(g, st) != "" {
			if d := math.Hypot(cx-b.X, cy-b.Y); d < 24 && d > 6 {
				act()
				return
			}
			best, bd := world.Pt{}, 1e9
			for _, o := range [4][2]float64{{0, 14}, {-14, 0}, {14, 0}, {0, -13}} { // stand on the nearest free side
				if q := (world.Pt{X: cx + o[0], Y: cy + o[1]}); m.Free(q.X, q.Y) {
					if d := math.Hypot(q.X-b.X, q.Y-b.Y); d < bd {
						best, bd = q, d
					}
				}
			}
			if bd < 1e9 {
				walk(best.X, best.Y, act)
				return
			}
		}
	}
	if m.GroundAt(int(x), int(y)) == 'w' {
		walk(x, y, func() { face(x, y); try() })
		return
	}
	walk(x, y, nil)
}

func (p *play) Draw(g *Game) {
	me := &g.W.Me
	c := cast{Map: me.Map, X: me.X, Y: me.Y, Folk: g.W.Here(me.Map), Me: me, Clock: -1, Shake: p.shake}
	if p.act > 0 {
		c.Tool = map[string]string{"binh_tuoi": "tuoi"}[p.tool]
		if c.Tool == "" {
			c.Tool = p.tool
		}
		c.Pose = 4
		if p.act > swing/2 && p.tool != "binh_tuoi" {
			c.Pose = 3
		}
	}
	if p.liftT > 0 {
		c.Lift, c.Pose = p.lift, 3
	}
	g.village(c)
	for _, d := range p.drops {
		g.View.Fill(int(d.x-g.cam[0]), int(d.y-g.cam[1]), 2, 2, d.c)
	}
	m := g.W.Maps[me.Map]
	if len(p.way) > 0 { // a small mark where the click went
		q := p.way[len(p.way)-1]
		x, y := int(q.X-g.cam[0]), int(q.Y-g.cam[1])
		r := 3 + g.T/8%2
		g.View.Frame(x-r, y-r, r*2+1, r*2+1, white)
	}
	if _, _, tx, ty := g.front(); m.ID == "nong_trai" && g.S.At(tx, ty) != nil && p.act == 0 && g.Top() == Scene(p) {
		p.corners(g, tx, ty)
	}
	if g.Top() == Scene(p) || len(g.stack) < 2 {
		p.hud(g)
	}
	if h := p.hint; h.text != "" && g.Top() == Scene(p) && p.act == 0 && !g.Busy() {
		x, y := g.board(h.x, h.y)
		w := g.A.F.Width(h.text) + 14
		if h.alt != "" {
			w += g.A.F.Width(h.alt) + 20
		}
		x, y = min(630-w, max(6, x-w/2)), max(4, y)
		k := g.P.Key(x, y, g.keyName(h.key))
		st := gfx.Style{Col: white, Outline: dark}
		n := g.P.Text(g.A.F, h.text, x+k+3, y+1, st)
		if h.alt != "" {
			x += k + n + 9
			k = g.P.Key(x, y, g.keyName(BAlt))
			g.P.Text(g.A.F, h.alt, x+k+3, y+1, st)
		}
	}
}

func (p *play) corners(g *Game, tx, ty int) {
	st := p.hand(g)
	if st.N == 0 || p.verb(g, st) == "" {
		return
	}
	n, x, y := 16, tx*16-int(g.cam[0]), ty*16-int(g.cam[1])
	if k := g.itemOf(*st).Kind; k == "hat" { // a bag of seed covers three by three
		n, x, y = 48, x-16, y-16
	}
	v := g.View
	for _, a := range [2]int{x - 1, x + n - 4} {
		for _, b := range [2]int{y - 1, y + n} {
			v.Fill(a, b, 5, 1, white)
		}
	}
	for _, a := range [2]int{x - 1, x + n} {
		for _, b := range [2]int{y - 1, y + n - 4} {
			v.Fill(a, b, 1, 5, white)
		}
	}
}

var rims = [4][2]gfx.Color{{gfx.RGB(0xf48eb0), gfx.RGB(0x8a3f68)}, {gfx.RGB(0x5cbc50), gfx.RGB(0x1f5a3c)}, {gfx.RGB(0xf0924e), gfx.RGB(0x8a4a2c)}, {gfx.RGB(0x7cbcec), gfx.RGB(0x34588c)}}

// skyIcon paints the little landscape in the corner: sky, sun or cloud, hills, the house.
func (g *Game) skyIcon(x, y int) {
	p, s := &g.P, g.S
	m := s.Clock()
	c := [5]uint32{0x7cc8f4, 0x9adcf8, 0xb4e6fc, 0xccf0fc, 0xe6f8f4}
	switch {
	case s.Storm():
		c = [5]uint32{0x4c5470, 0x5c6684, 0x6c7898, 0x808cac, 0x98a4c0}
	case s.Wet() || s.Snow():
		c = [5]uint32{0x8ca4bc, 0x9cb4ca, 0xacc2d6, 0xbcd0e0, 0xccdce8}
	}
	if m >= 1140 || m < 330 {
		c = [5]uint32{0x1c2450, 0x28326a, 0x364482, 0x485a98, 0x6070a8}
	} else if m >= 1020 {
		c = [5]uint32{0xe88a5c, 0xf0a068, 0xf8b878, 0xfccc8c, 0xffe0a8}
	}
	for i, q := range c {
		p.Fill(x, y+i*7, 36, min(8, 36-i*7), gfx.RGB(q))
	}
	switch {
	case s.Weather != "nang":
		p.Draw(g.A.S("u/"+s.Weather), x+3, y+3)
	case m >= 1140 || m < 330:
		p.Oval(x+12, y+11, 6, 6, gfx.RGB(0xfff4c0), 255)
		p.Oval(x+15, y+9, 5, 5, gfx.RGB(c[1]), 255)
		for i := 0; i < 5; i++ {
			p.Set(x+4+i*7, y+4+i*5%13, white)
		}
	default:
		p.Draw(g.A.S("u/nang"), x+5, y+4)
	}
	h1, h2 := gfx.RGB(0x8fd860), gfx.RGB(0x58b04c)
	switch s.Season() {
	case 2:
		h1, h2 = gfx.RGB(0xe8c85c), gfx.RGB(0xc09a3c)
	case 3:
		h1, h2 = gfx.RGB(0xffffff), gfx.RGB(0xd4e2f4)
	}
	for i := 0; i < 36; i++ {
		a := int(8 + 3*math.Sin(float64(i)*.22))
		p.Fill(x+i, y+36-a, 1, a, h1)
		b := int(5 + 2*math.Sin(float64(i)*.33+2))
		p.Fill(x+i, y+36-b, 1, b, h2)
	}
	p.Draw(g.A.S("u/n_nha"), x+20, y+18)
}

func (p *play) hud(g *Game) {
	b, s := &g.P, g.S
	rim := rims[s.Season()]
	b.Shade(8, 9, 150, 45, night, 86)
	b.Plate(6, 6, 152, 46, rim[0], fill, rim[1])
	b.Fill(10, 10, 38, 38, rim[1])
	g.skyIcon(11, 11)
	t, part := ClockText(s.Clock())
	n := b.Large(t, 54, 13, ink, shd, gfx.Left)
	b.T(part, 58+n, 19, sub)
	b.T(fmt.Sprintf("%s %d, mùa %s", data.Weekdays[s.Weekday()], s.Date(), data.Seasons[s.Season()]), 54, 35, ink)
	b.Green(532, 6, 102, 28)
	b.Draw(g.A.S("i/xu"), 539, 15)
	b.Large(Xu(s.Money), 610, 13, ink, shd, gfx.Right)
	b.T("xu", 615, 19, sub)
	if s.Count["xem_tv"] == s.Day+1 {
		w := map[string]string{"nang": "Mai nắng", "mua": "Mai mưa", "bao": "Mai bão", "tuyet": "Mai tuyết", "bao_tuyet": "Mai bão tuyết"}[s.Tomorrow]
		ww := g.A.F.Width(w) + 34
		b.Shade(636-ww, 42, ww-2, 18, night, 86)
		b.Plate(634-ww, 39, ww, 19, gfx.RGB(0x8fb4e4), fill, gfx.RGB(0x3f5a94))
		ic := g.A.S("u/" + s.Tomorrow)
		b.Draw(ic.Sub(0, 0, ic.W, min(ic.H, 14)), 638-ww, 42)
		b.TR(w, 628, 46, ink)
	}
	if q := g.task(); q != "" { // what to do first
		w := g.A.F.Width(q) + 26
		b.Shade(8, 58, w-2, 18, night, 86)
		b.Plate(6, 55, w, 19, gfx.RGB(0xf0c050), fill, gfx.RGB(0x8a5a1c))
		b.Draw(g.A.S("i/hat_cu_cai").Sub(0, 0, 16, 15), 8, 57)
		b.T(q, 26, 62, ink)
	}
	// strength
	b.Green(16, 336, 118, 18)
	b.Draw(g.A.S("u/mat_nd"), 6, 337)
	b.Fill(26, 342, 78, 7, gfx.RGB(0x5a352c))
	b.Fill(27, 343, 76, 5, line)
	k := 76 * s.Stam / s.StamMax
	cs := [3]uint32{0x58c84c, 0xa4f078, 0x2f9a48}
	if s.Stam*4 < s.StamMax {
		cs = [3]uint32{0xf0704c, 0xffa880, 0xb83c34}
	}
	b.Fill(27, 343, k, 5, gfx.RGB(cs[0]))
	b.Fill(27, 343, k, 2, gfx.RGB(cs[1]))
	b.Fill(27, 347, k, 1, gfx.RGB(cs[2]))
	for i := 1; i < 10; i++ {
		b.Fill(27+i*76/10, 343, 1, 5, gfx.RGB(0x5a352c))
	}
	b.TR(fmt.Sprint(s.Stam), 128, 342, ink)
	if s.Tired > 55 {
		b.Draw(g.A.S("u/b_"+map[bool]string{true: "ngu", false: "mo_hoi"}[s.Tired > 80]), 136, 332+g.T/20%2)
	}
	// the eight things at hand
	x0, y0 := 320-8*26/2, 321
	if mx, my := g.board(g.W.Me.X, g.W.Me.Y); my > 312 && mx > x0-24 && mx < 640-x0+24 {
		y0 = 4 // never over one's own feet
	}
	b.Board(x0-9, y0, 8*26+17, 37)
	p.hits = p.hits[:0]
	p.hits.add(6, 6, 152, 46, 20)
	for i := 0; i < 8; i++ {
		st, x := s.Bag[i], x0+i*26
		b.Slot(x, y0+6, 25, i == p.slot, false, 0)
		p.hits.add(x, y0+6, 26, 26, i)
		if st.N == 0 {
			continue
		}
		it := g.itemOf(st)
		b.Mid(g.A.Item(it), x, y0+6, 25)
		if st.N > 1 {
			b.Num(x+25, y0+20, st.N)
		}
		b.Star(x+3, y0+9, st.Q)
		if st.ID == "binh_tuoi" {
			h := 19 * s.Water / s.CanSize()
			b.Fill(x+21, y0+8, 3, 21, dark)
			b.Fill(x+22, y0+28-h, 1, h, gfx.RGB(0x5cb4ee))
		}
	}
	if st := s.Bag[p.slot]; st.N > 0 && p.leafT > 0 {
		y := y0 - 18
		if y < 0 {
			y = y0 + 39
		}
		b.Leaf(x0+p.slot*26+12, y, g.itemOf(st).Name)
	}
}

// tune picks music and background noise.
func (g *Game) tune(m *world.Map) {
	s := g.S
	n := [4]string{"xuan", "ha", "thu", "dong"}[s.Season()]
	switch {
	case s.Storm():
		n = ""
	case m.Outdoor && s.Clock() >= 1140:
		n = "dem"
	case m.ID == "quan_ba_noi":
		n = "quan"
	case !m.Outdoor && len(m.ID) > 7 && m.ID[:8] != "nha_minh":
		n = "trong_nha"
	case m.ID == "rung":
		n = "rung"
	}
	g.Snd.Music(n)
	g.ambientSound(m)
}
