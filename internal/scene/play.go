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

// play is the village itself: walking, working, time.
type play struct {
	slot  int
	leafT int // frames the name of the thing in hand stays up
	act   int // frames left in the present motion
	hold  int // frames a tool has been held back to gather strength
	level int // how wide the stroke will be
	rod   *rod
	tool  string
	aim   [2]int // tile the motion is aimed at
	lift  gfx.Sprite
	liftT int
	way   []world.Pt // where a mouse click sends the feet
	after func()
	mean  [2]int // the plant behind another that a click was for
	trip  errand // the place on the painted map he is running to
	drops []drop
	seed  []grain
	hits  hits
	eatT  int // a second press is needed to eat raw things
	shake int
	hint  hint
	step  float64
	fast  bool // the last step was a run
	trek  int  // frames on foot, as long as he does not know that he can run
	disc  *disc
	worn  int    // how worn out he was in the last frame
	still int    // frames without a step, for hints that would only be in the way while riding
	at    string // the map of the last frame: a new one may begin with a scene
	last  [3]int // tile and direction of the last furrow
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
	who  *world.Animal // when it is about one
	idle bool          // it can wait: a person close by comes first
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
	p.stepSeed()
	if g.Busy() {
		w.Me.Go = false
		return
	}
	if p.at != m.ID {
		if p.at = m.ID; g.story() {
			p.trip = errand{}
			return
		}
	}
	if p.rod == nil && p.hold == 0 && p.act == 0 && p.disc == nil && (g.festive() || g.hitch() || g.midnight() || g.marketday() || g.carrying() || g.rumour()) { // not while he fights a fish
		p.trip = errand{}
		return
	}
	g.merry()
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
	p.weigh(g)
	w.Step(m.Outdoor)
	g.chatter()
	if m.Outdoor {
		p.stepBugs(g, m)
		g.dusk()
		g.bell(m)
	} else if g.inMine() && p.caveStep(g) {
		return
	}
	if p.rod != nil || p.hold > 0 || p.act > 0 || p.disc != nil {
		w.Me.Go = false
		switch {
		case p.disc != nil:
			p.fetch(g)
		case p.rod != nil:
			p.fish(g, m)
		case p.hold > 0:
			p.charge(g)
		default:
			p.motion(g)
		}
		return
	}
	if p.trip.place != "" && g.hit(BBack) { // enough running
		p.trip, p.way, p.after = errand{}, nil, nil
		return
	}
	p.menus(g)
	if g.Top() != Scene(p) || g.Busy() {
		return
	}
	p.travel(g, m)
	p.walk(g, m)
	if g.Busy() {
		return
	}
	p.hint = p.look(g, m)
	switch {
	case g.In.Click:
		p.click(g, m)
	case g.In.Drag && g.T%9 == 0 && p.after == nil && p.trip.place == "": // a held button leads the way
		k := float64(g.Scale) / float64(g.ViewZ)
		p.way = g.W.Way(g.cam[0]+float64(g.In.MX)*k, g.cam[1]+float64(g.In.MY)*k)
	case g.hit(BOk):
		p.trip = errand{}
		if p.hint.do != nil {
			p.way = nil
			p.hint.do()
		} else {
			p.use(g)
		}
	case g.hit(BAlt):
		p.trip, p.way = errand{}, nil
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
		g.Set.Far = max(0, g.Set.Far-1)
	case g.hit(BOut):
		g.Set.Far = min(g.Scale, g.Set.Far+1)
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
	sp, ride, plough := 1.45, g.W.Ride != nil, g.W.Team != nil && g.W.Plough
	if p.fast = g.Set.Dash != g.down(BRun) || p.trip.place != ""; p.fast {
		sp = 2.35
	}
	if b.Go && p.trip.place == "" && g.S.Count["biet_chay"] == 0 { // told once, on the first long way he goes at a walk
		if p.trek++; p.fast {
			g.S.Count["biet_chay"] = 1
		} else if p.trek > 360 {
			g.S.Count["biet_chay"] = 1
			g.Note(map[bool]string{true: "Giữ LT để chạy", false: "Giữ Shift để chạy"}[g.In.Pad], gfx.Sprite{})
		}
	}
	if g.worn() == spent { // he can hardly put one foot before the other
		p.fast, sp = false, 1.1
	}
	switch {
	case ride:
		sp = map[bool]float64{true: 3.7, false: 2.2}[p.fast]
	case plough:
		sp = 1.3
	}
	p.still++
	if dx != 0 || dy != 0 {
		p.trip, p.way, p.after = errand{}, nil, nil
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
	if b.Go && p.still > 0 {
		p.still = 0
	}
	if plough {
		p.furrow(g)
	}
	if p.step += sp; ride && p.step > 34 && b.Go {
		p.step = 0
		g.Snd.Play("vo_ngua")
	} else if !ride && p.step > 24 && b.Go {
		p.step = 0
		snd := "chan_co"
		switch m.GroundAt(int(b.X), int(b.Y)) {
		case 'p', 's', 'c':
			snd = "chan_dat"
		case 'v', 'f':
			snd = "chan_go"
		}
		if g.S.Look() == 3 && m.Outdoor && snd == "chan_co" {
			snd = "chan_tuyet"
		}
		g.Snd.Play(snd)
		if p.fast {
			p.kick(g, snd)
		}
	}
	if d := m.DoorAt(b.X, b.Y); d != nil {
		p.door(g, d)
	}
}

// door walks through, or tells why not.
func (p *play) door(g *Game, d *world.Door) {
	to, spot := g.W.Real(d.To), d.Spot
	if to == "" {
		return
	}
	inside := !g.W.Maps[g.W.Me.Map].Outdoor
	if why := g.locked(to); why != "" && (!d.Edge || inside) && g.S.Story(to) == nil { // when a story waits, she has left the door open
		g.W.Me.Y += map[bool]float64{true: -9, false: 9}[inside] // far enough that the way back does not begin on the doorstep
		p.trip, p.way = errand{}, nil
		if to == "nha_ti_hon" && g.knock(p) {
			return
		}
		g.Snd.Play("cua_khoa")
		g.Tell(why, nil)
		return
	}
	if d.Edge && g.W.Maps[g.W.Me.Map].Outdoor {
		if g.W.Team != nil && g.W.Plough { // nobody ploughs the road
			g.W.Release()
		}
		g.Fade(func() { g.W.Place(to, spot) })
	} else {
		g.W.Dismount()
		g.Snd.Play("cua")
		g.Fade(func() {
			g.W.Place(to, spot)
			if len(g.W.Me.Map) > 7 && g.W.Me.Map[:8] == "nha_minh" {
				g.W.Me.Dir = world.Up
			}
			if g.S.Wet() && !inside { // he shakes the rain off
				g.feel = feeling{net: "nham", t: 34, shake: true}
				p.burst(g.W.Me.X, g.W.Me.Y-26, 14, gfx.RGB(0xc4ecff), gfx.RGB(0x7cc8f6))
			}
		})
	}
	p.way, p.after = nil, nil
}

// locked says why a door stays shut, or "".
func (g *Game) locked(to string) string {
	s := g.S
	if sh := g.DB.Shops[to]; sh != nil && !s.Open(sh) {
		if s.Storm() {
			return "Bão to, nhà nào cũng then cửa."
		}
		f := func(v int) string { return fmt.Sprintf("%d:%02d", v/100, v%100) }
		if q := s.Feast(); q != nil && s.Clock() >= q.From-30 && s.Clock() < q.To {
			return fmt.Sprintf("%s đóng cửa. Cả nhà đi %s ở %s rồi.", sh.Name, data.Lower(q.Name), g.W.Maps[q.Map].Name)
		}
		t := fmt.Sprintf("%s đóng cửa. Mở %s–%s", sh.Name, f(sh.Open[0]), f(sh.Open[1]))
		if len(sh.Rest) > 0 {
			t += ", nghỉ " + data.Weekdays[sh.Rest[0]]
		}
		return t + "."
	}
	if s.Storm() && g.W.Maps[to].Outdoor && !g.W.Maps[g.W.Me.Map].Outdoor {
		return "Gió giật muốn bay cửa. Hôm nay ở trong nhà thôi."
	}
	switch to {
	case "nha_ti_hon":
		if s.Count["quen_ti_hon"] == 0 {
			return "Có tiếng cười khúc khích trong thân cây, rồi im bặt. Trên bậc cửa có cái đĩa bằng vỏ sò, trống không."
		}
	case "mo_ho":
		if s.Season() != 3 {
			return "Nước mênh mông, không sang được."
		}
	case "nha_truong_lang", "nha_canh", "nha_que", "nha_ba_voi", "nha_hao", "nha_roi", "nha_mo", "nha_rung", "nha_luoi", "den_lang", "dinh_lang", "nha_khach", "nha_dau", "nha_phu", "nha_muoi", "hai_dang":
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

// wants tells whether a plant has something to do for the thing in his hand.
func (p *play) wants(g *Game, t *sim.Tile) bool {
	c := g.DB.Crops[t.Crop]
	return c != nil && t.K == sim.Tilled && !t.Dead && (t.Ripe && !c.Grass || t.Bug || !t.Wet && p.hand(g).ID == "binh_tuoi" && g.S.Water > 0)
}

// reach is the tile he works on: the one before him or, across corn too tall to walk through, the plant behind it once
// only that one wants something. Nobody could stand beside the middle of a bed otherwise.
func (p *play) reach(g *Game) (tx, ty int) {
	_, _, tx, ty = g.front()
	pl, d := g.S.Plot(g.W.Me.Map), g.W.Me.Dir
	if pl == nil {
		return
	}
	far := [2]int{tx + int(world.DX[d]), ty + int(world.DY[d])}
	a, b := pl.At(tx, ty), pl.At(far[0], far[1])
	if a != nil && b != nil && a.K == sim.Tilled && a.Solid() && p.wants(g, b) && (!p.wants(g, a) || p.mean == far) {
		return far[0], far[1]
	}
	return
}

// look finds what the main button would do right now. Work that waits ahead comes first; without any, somebody close by is spoken to even when he does not quite face them.
func (p *play) look(g *Game, m *world.Map) hint {
	h := p.ahead(g, m)
	if h.do != nil && !h.idle || g.W.Ride != nil || g.W.Team != nil && g.W.Plough {
		return h
	}
	if a := g.W.Near(32); a != nil {
		h = hint{key: BOk, text: "Nói chuyện", x: a.X, y: a.Y - 46, do: func() { g.W.Me.Dir = toward(a.X-g.W.Me.X, a.Y-g.W.Me.Y); g.meet(a) }}
		if m.Outdoor && g.S.Wet() {
			h.y -= 8 // over the umbrella
		}
	}
	return h
}

// ahead finds what there is to do straight before him.
func (p *play) ahead(g *Game, m *world.Map) hint {
	x, y, tx, ty := g.front()
	if a := g.W.Someone(17); a != nil {
		h := hint{key: BOk, text: "Nói chuyện", x: a.X, y: a.Y - 46, do: func() { g.meet(a) }}
		if m.Outdoor && g.S.Wet() {
			h.y -= 8 // over the umbrella
		}
		if st := p.hand(g); st.N > 0 && !g.itemOf(*st).Gear() && !g.S.Rel(a.P.ID).Gifted {
			h.alt = "Tặng"
		}
		return h
	}
	if g.W.Ride != nil {
		return hint{key: BOk, text: "Xuống ngựa", alt: "Gùi hàng", x: g.W.Me.X, y: g.W.Me.Y - 74, do: func() { g.Snd.Play("chan_dat"); g.W.Dismount() }}
	}
	if g.W.Team != nil && g.W.Plough {
		return hint{key: BOk, text: "Tháo cày", x: g.W.Me.X, y: g.W.Me.Y - 50, do: func() { g.Snd.Play("dat"); g.W.Release() }}
	}
	if b := g.catcher(); p.hand(g).ID == "dia" && m.Outdoor && b != nil && g.S.Grown(b) && b.Petted { // play comes before everything else
		return hint{key: BOk, text: "Ném đĩa", x: g.W.Me.X, y: g.W.Me.Y - 50, do: func() { p.throw(g) }}
	}
	var best, card hint
	near := 1.0                      // the closest thing wins, measured by its own reach
	for _, a := range g.W.Beside() { // one that still waits for something comes before the others
		h, more := p.care(g, a.Animal)
		if h.who = a.Animal; more {
			best, near = h, a.Off
			break
		}
		if card.do == nil {
			card = h
			card.idle = true
		}
	}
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
	if e := g.egg(x, y); e != nil {
		return hint{key: BOk, text: "Nhặt trứng", x: float64(e.X), y: float64(e.Y - 28), do: func() { p.gather(g, e) }}
	}
	if h := g.hive(m, x, y); h.do != nil {
		return h
	}
	st := p.hand(g)
	if k := m.GroundAt(int(x), int(y)); k == 'w' && st.ID == "binh_tuoi" && g.S.Water < g.S.CanSize() {
		return hint{key: BOk, text: "Múc nước", x: x, y: y - 20, do: func() { p.fillCan(g) }}
	}
	if g.inMine() {
		if h := g.caveHint(x, y, tx, ty); h.do != nil {
			return h
		}
	}
	if m.ID == g.S.House() {
		if h := g.roomHint(x, y); h.do != nil {
			return h
		}
		return card
	}
	if f := g.S.FindAt(m.ID, int(x), int(y)+2); f != nil {
		return hint{key: BOk, text: "Nhặt " + data.Lower(g.DB.Items[f.ID].Name), x: float64(f.X), y: float64(f.Y - 26), do: func() { p.pickUp(g, f) }}
	}
	if l := g.S.LogAt(m.ID, tx, ty); l != nil && st.N > 0 && st.ID == l.Tool() {
		return hint{key: BOk, text: p.verb(g, st), x: float64(tx*16 + 8), y: float64(ty*16 - 12), do: func() { p.use(g) }}
	}
	if pl := g.S.Plot(m.ID); pl != nil {
		tx, ty := p.reach(g)
		if t := pl.At(tx, ty); t != nil && t.Bug {
			return hint{key: BOk, text: "Bắt sâu", x: float64(tx*16 + 8), y: float64(ty*16 - 8), do: func() { p.pests(g, t, tx, ty) }}
		}
		if t := pl.At(tx, ty); t != nil && t.Ripe && !t.Dead && !(g.DB.Crops[t.Crop] != nil && g.DB.Crops[t.Crop].Grass) {
			n := "Hái"
			if c := g.DB.Crops[t.Crop]; c != nil && c.Again == 0 {
				n = "Thu hoạch"
			}
			return hint{key: BOk, text: n, x: float64(tx*16 + 8), y: float64(ty*16 - 8), do: func() { p.pick(g, tx, ty) }}
		}
		if t := pl.At(tx, ty); st.N > 0 && t != nil {
			if i := p.fitter(g, st, t.Needs()); i >= 0 { // the wrong tool would only cost strength
				return hint{key: BOk, text: "Lấy " + data.Lower(g.itemOf(g.S.Bag[i]).Name), x: float64(tx*16 + 8), y: float64(ty*16 - 12), do: func() { p.slot, p.leafT = i, 90; g.Snd.Play("chon") }}
			}
			if v := p.verb(g, st); v != "" && !g.idle(t, st.ID) {
				return hint{key: BOk, text: v, x: float64(tx*16 + 8), y: float64(ty*16 - 12), do: func() { p.use(g) }, idle: st.ID == "cuoc"}
			}
		}
	}
	if _, _, far, _ := g.shore(m, 2); far > 0 && st.ID == "can_cau" {
		return hint{key: BOk, text: "Quăng câu", x: x, y: y - 20, do: func() { p.use(g) }}
	}
	return card
}

// idle tells whether a stroke would change nothing on a tile: done already, or not its place. A better tool reaches beyond it.
func (g *Game) idle(t *sim.Tile, tool string) bool {
	return g.S.Tools[tool] == 0 && (tool == "cuoc" && t.K != sim.Bare && !t.Dead || tool == "binh_tuoi" && (t.K != sim.Tilled || t.Wet))
}

// fitter finds the tool a tile asks for among the things at hand, when another one is held out to it; -1 = none.
func (p *play) fitter(g *Game, st *sim.Stack, need string) int {
	if need == "" || st.ID == need || !slices.Contains([]string{"cuoc", "liem", "riu", "bua"}, st.ID) {
		return -1
	}
	return slices.IndexFunc(g.S.Bag[:8], func(b sim.Stack) bool { return b.N > 0 && b.ID == need })
}

func (p *play) verb(g *Game, st *sim.Stack) string {
	switch i := g.itemOf(*st); i.Kind {
	case "dung_cu":
		if g.inMine() {
			return map[string]string{"cuoc": "Đào", "bua": "Đập"}[i.ID]
		}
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
	st, ok := g.S.Pick(g.S.Plot(g.W.Me.Map), tx, ty)
	if !ok {
		g.Refuse()
		g.Note("Túi đồ đầy rồi.", gfx.Sprite{})
		return
	}
	i := g.itemOf(st)
	g.Snd.Play("hai")
	p.lift, p.liftT = g.A.Item(i), 24
	name := i.Name
	if st.Q > 0 {
		name += [4]string{"", " ngon", " hảo hạng", " vàng"}[st.Q]
		g.Feel("vui", 30+20*st.Q)
	}
	g.Note(fmt.Sprintf("+%d %s", st.N, name), g.A.Item(i))
}

// pests takes the caterpillars off a plant.
func (p *play) pests(g *Game, t *sim.Tile, tx, ty int) {
	grain := g.S.Grain
	if !g.S.PickPests(t) {
		return
	}
	g.Snd.Play("hai")
	p.burst(float64(tx*16+8), float64(ty*16+6), 7, gfx.RGB(0xa0e45c), gfx.RGB(0x3c8c40))
	if g.S.Count["bat_sau"]%12 == 1 {
		g.Note(map[bool]string{true: "Bắt sâu, để dành cho gà.", false: "Bắt được mấy con sâu."}[g.S.Grain > grain], g.A.S("c/sau0"))
	}
}

func (p *play) fillCan(g *Game) {
	g.S.Water = g.S.CanSize()
	g.Snd.Play("muc_nuoc")
	g.Note(fmt.Sprintf("Bình đầy, tưới được %d ô.", g.S.Water), g.A.S("i/binh_tuoi"))
}

// ground is what lies ahead for a tool: ploughland, the floor of a mine, or nothing.
func (g *Game) ground() sim.Ground {
	if g.inMine() {
		return g.W.Floor
	}
	if pl := g.S.Plot(g.W.Me.Map); pl != nil {
		return pl
	}
	if g.W.Maps[g.W.Me.Map].Outdoor {
		return sim.Woods{Map: g.W.Me.Map}
	}
	return nil
}

// use does what the thing in the hand is for.
func (p *play) use(g *Game) {
	st := p.hand(g)
	if st.N == 0 {
		return
	}
	i := g.itemOf(*st)
	_, _, tx, ty := g.front()
	pl := g.S.Plot(g.W.Me.Map)
	fail := func(why string) {
		g.Refuse()
		g.Note(why, g.A.Item(i))
	}
	switch i.Kind {
	case "dung_cu":
		if i.ID == "can_cau" {
			p.cast(g, g.W.Maps[g.W.Me.Map])
			return
		}
		if i.ID == "riu" && g.S.LogAt(g.W.Me.Map, tx, ty) != nil && g.forbidden("chat", func() { p.use(g) }) {
			return
		}
		if i.ID == "binh_tuoi" {
			tx, ty = p.reach(g)
		}
		p.tool, p.aim, p.level = i.ID, [2]int{tx, ty}, 0
		if g.S.Reach(i.ID) > 0 && g.ground() != nil {
			p.hold = 1
			return
		}
		p.act = swing
	case "hat":
		if pl == nil {
			return
		}
		if _, why := g.S.Bed(pl, i.Of, tx, ty); why != "" {
			fail(why)
			return
		}
		p.tool, p.aim, p.act = handful, [2]int{tx, ty}, cast1+8
	case "do_nghe":
		switch i.ID {
		case "dia":
			p.throw(g)
		case "coi":
			g.Snd.Play("huyt")
			if why := g.W.Whistle(); why != "" {
				g.Note(why, g.A.Item(i))
			}
		default:
			g.Note("Để trong túi là dùng được, khỏi cầm tay.", g.A.Item(i))
		}
	case "cay_giong":
		if pl == nil {
			return
		}
		if why := pl.Plant(i.Of, tx, ty); why != "" {
			fail(why)
			return
		}
		g.Snd.Play("cuoc")
		g.S.TakeAt(p.slot, 1)
	case "dat":
		if pl != nil && !pl.Glass && pl.Build(i.ID, tx, ty) {
			g.S.TakeAt(p.slot, 1)
			g.Snd.Play("go")
		}
	default:
		if st.ID == "phan_u" && pl != nil && pl.Fertilize(tx, ty) {
			g.S.TakeAt(p.slot, 1)
			g.Snd.Play("gieo")
			p.burst(float64(tx*16+8), float64(ty*16+8), 8, gfx.RGB(0x5a3a2a), gfx.RGB(0x8a5a3a))
		}
	}
}

const gather = 24 // frames for every step of a charge

// charge holds the tool back; the longer, the wider the stroke. Letting go swings it.
func (p *play) charge(g *Game) {
	if g.down(BOk) {
		p.hold++
		if p.hold%gather == 0 && p.level < g.S.Reach(p.tool) {
			p.level++
			g.Snd.Play(fmt.Sprint("don", p.level))
		}
		return
	}
	p.hold, p.act = 0, swing
}

// motion plays a stroke; the blow lands two thirds of the way through.
func (p *play) motion(g *Game) {
	p.act--
	if p.tool == handful {
		p.scatter(g)
		return
	}
	if p.act != swing/3 || p.tool == "" {
		return
	}
	d := g.W.Me.Dir
	if g.inMine() {
		x, y, _, _ := g.front()
		if g.W.Scare(x, y, 24) > 0 {
			g.Snd.Play("doi")
		}
	}
	if p.tool == "vot" {
		if g.S.Spend(1) {
			p.swat(g)
		}
		return
	}
	if p.tool == "cuoc" && g.S.Unearth(g.W.Me.Map, p.aim[0], p.aim[1]) {
		g.Cut("kho_bau.dao", nil)
		return
	}
	r := g.S.Swing(g.ground(), p.tool, p.level, p.aim[0], p.aim[1], int(world.DX[d]), int(world.DY[d]))
	if r.Sound != "" {
		g.Snd.Play(r.Sound)
	}
	if p.tool == "binh_tuoi" && r.Sound == "tuoi" {
		fx, fy, _, _ := g.front()
		p.burst(fx, fy-4, 16, gfx.RGB(0xc4ecff), gfx.RGB(0x7cc8f6))
	} else {
		c := map[string][2]uint32{"cuoc": {0xb57442, 0xe8ae72}, "liem": {0x80d052, 0x42a04a}, "riu": {0xe2a868, 0xa8683e}, "bua": {0xc8c8d4, 0x7c7c94}}[p.tool]
		for _, t := range r.Cells {
			p.burst(float64(t[0]*16+8), float64(t[1]*16+8), 10/min(5, len(r.Cells))+1, gfx.RGB(c[0]), gfx.RGB(c[1]))
		}
	}
	if p.tool == "bua" || p.tool == "riu" {
		p.shake = 5 + p.level
	}
	if r.Say != "" {
		g.Note(r.Say, gfx.Sprite{})
	}
	if r.Stair {
		g.Snd.Play("tim_ra")
		g.Note("Tìm thấy lối xuống rồi!", g.A.S("m/bac"))
	}
	p.receive(g, r.Give)
}

// receive puts what a stroke brought into the bag, each kind of thing told once.
func (p *play) receive(g *Game, give []sim.Stack) {
	var sum []sim.Stack
next:
	for _, st := range give {
		for k := range sum {
			if sum[k].ID == st.ID {
				sum[k].N += st.N
				continue next
			}
		}
		sum = append(sum, st)
	}
	for _, st := range sum {
		i := g.itemOf(st)
		if t := g.W.Team; t != nil && !g.W.Plough && t.Map == g.W.Me.Map && i.Kind == "vat_lieu" && g.S.Store(g.S.Chest, st.ID, st.N, 0) == 0 {
			g.Note(fmt.Sprintf("+%d %s, chất lên xe", st.N, i.Name), g.A.Item(i))
			continue
		}
		if left := g.S.Add(st.ID, st.N, 0); left > 0 {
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
	switch {
	case g.W.Ride != nil:
		g.Snd.Play("mo")
		g.Push(newBag(g, bagShip))
		return
	case p.hint.alt == "Tháo xe":
		g.Snd.Play("dat")
		g.W.Release()
		return
	case p.hint.alt == "Xem":
		if a := p.hint.who; a != nil && a.B != nil {
			g.Push(newStock(g, a.B))
			return
		}
	}
	st := p.hand(g)
	if st.N == 0 {
		return
	}
	i := g.itemOf(*st)
	if a := g.W.Someone(17); a != nil {
		if i.Gear() {
			return
		}
		g.gift(a, p.slot)
		return
	}
	if g.special(p, i) {
		return
	}
	if !i.Eat() {
		return
	}
	if i.Kind != "mon" && i.Kind != "dac_biet" && i.Kind != "thuoc" && i.Kind != "do_u" && p.eatT == 0 {
		p.eatT = 100
		g.Note(fmt.Sprintf("Bấm %s lần nữa để ăn %s.", g.keyName(BAlt), data.Lower(i.Name)), g.A.Item(i))
		return
	}
	p.eatT = 0
	ic := g.A.Item(i)
	if g.eat(p.slot) {
		p.lift, p.liftT = ic, 30
	}
}

// eat takes something from the bag into the mouth and says how it was.
func (g *Game) eat(slot int) bool {
	i := g.itemOf(g.S.Bag[slot])
	pale := g.worn() == spent
	n, ok := g.S.Eat(slot)
	if !ok {
		return false
	}
	g.Snd.Play("an")
	g.feel = feeling{net: "an", t: 70}
	if pale && g.worn() < spent || i.Heal >= 40 { // the colour comes back into his cheeks
		g.feel.then = "vui"
	}
	if i.Heal < 0 {
		g.feel.then = "choang"
	}
	t := fmt.Sprintf("Thể lực +%d", n)
	switch {
	case i.Heal < 0:
		t = "Đắng nghét! Bụng quặn lên."
	case g.S.Eaten > sim.Full:
		t += ". No căng rồi, ăn thêm chẳng được bao nhiêu."
	case i.Tire < 0:
		t += ", bớt mệt"
	}
	g.Note(t, g.A.Item(i))
	return true
}

// signs are the pictures that stand for a place some steps away from it: the board of a building site, the boat by the jetty.
var signs = map[string][]string{"nha_khach": {"bien_duong", "nen_mong"}, "bai_cho": {"bien_duong"}, "cau_gay": {"bien_duong"}, "ra_dao": {"bien_duong", "thuyen_do"}, "ben": {"thuyen_do"}}

// spotAt is the thing to use that a click means: the one whose picture is there, else the nearest within a step.
func (p *play) spotAt(g *Game, m *world.Map, x, y float64) (sp act, q world.Spot, ok bool) {
	hand := p.hand(g).ID
	pool := m.Water(int(x), int(y)) != "" && hand != "can_cau" && hand != "binh_tuoi"
	on := func(t world.Thing) bool {
		l, u, w, h := g.box(m, t)
		return w > 0 && x > l-2 && x < l+w+2 && y > u-2 && y < u+h+6
	}
	best := 1e9
	for _, a := range spots[m.ID] {
		s, there := m.Places[a.at]
		if !there {
			continue
		}
		dx, dy := x-s.X-world.DX[s.Dir]*12, y-s.Y-world.DY[s.Dir]*14
		d := math.Hypot(dx, dy)
		t, seen := g.thing(m, s)
		sign := func(t world.Thing) bool { return slices.Contains(signs[a.at], t.Name) && on(t) }
		idle := a.text(g) == ""
		switch {
		case seen && on(t) && !(idle && t.Flat): // a bridge that stands is there to be walked on
			d /= 100
		case d < 22:
		case idle:
			continue
		case !seen && s.Dir == world.Up && math.Abs(dx) < 22 && dy < 0 && dy > -36, // an opening in the rock
			d < 110 && pool && (a.at == "ao" || a.at == "suoi"),
			d < 110 && (slices.ContainsFunc(m.Things, sign) || slices.ContainsFunc(m.Stalls, func(q world.Stall) bool { return sign(q.Thing) })):
			d += 100
		default:
			continue
		}
		if idle { // two may share a place: the one that has something to offer
			d += 1000
		}
		if d < best {
			sp, q, ok, best = a, s, true, d
		}
	}
	return
}

// target is the tile that a click means and what is on it: a boulder and the crown of a fruit tree are larger than their tile.
func (p *play) target(g *Game, m *world.Map, x, y float64) (tx, ty int, t *sim.Tile, log *sim.Log) {
	pl, hand := g.S.Plot(m.ID), p.hand(g).ID
	tx, ty = int(x)>>4, int(y)>>4
	over := func(i, j int, w, h float64) bool {
		return math.Abs(x-float64(i*16+8)) < w && y > float64(j*16)-h && y < float64(j*16+17)
	}
	lump := func(k uint8, i, j int) bool {
		s := map[uint8][2]float64{sim.BigStump: {14, 16}, sim.Rock: {18, 13}, sim.Boulder: {21, 14}}[k]
		return s[0] > 0 && over(i, j, s[0], s[1])
	}
	for j := ty + 3; j >= ty; j-- {
		for i := tx - 1; i <= tx+1; i++ {
			if t := pl.At(i, j); t != nil && t.K == sim.Sapling && t.Ripe && over(i, j, 21, 36) {
				return i, j, t, nil
			}
		}
	}
	if t, log = pl.At(tx, ty), g.S.LogAt(m.ID, tx, ty); log != nil || t != nil && t.Solid() {
		return
	}
	for j := ty + 1; j >= ty; j-- {
		for i := tx - 1; i <= tx+1; i++ {
			if l := g.S.LogAt(m.ID, i, j); l != nil && (lump(l.K, i, j) || i == tx && over(i, j, 9, 8)) {
				return i, j, pl.At(i, j), l
			}
			if q := pl.At(i, j); q != nil && lump(q.K, i, j) && hand == map[bool]string{true: "riu", false: "bua"}[q.K == sim.BigStump] {
				return i, j, q, nil // with the hoe in his hand he means the ground beside it
			}
		}
	}
	return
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
		} else if i == 21 {
			g.Push(newPause(g))
			g.Snd.Play("mo")
		} else if i == 22 {
			g.Push(newFolk(g))
			g.Snd.Play("mo")
		}
		return
	}
	k := float64(g.Scale) / float64(g.ViewZ)
	x, y := g.cam[0]+float64(g.In.MX)*k, g.cam[1]+float64(g.In.MY)*k
	b := &g.W.Me
	face := func(tx, ty float64) {
		b.Dir = toward(tx-b.X, ty-b.Y)
	}
	p.trip = errand{}
	try := func() { // act on whatever is ahead now
		if h := p.ahead(g, m); h.do != nil {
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
	if (g.W.Ride != nil || g.W.Team != nil && g.W.Plough) && math.Abs(x-b.X) < 18 && y < b.Y+4 && y > b.Y-62 { // on himself: down from the horse
		p.way = nil
		try()
		return
	}
	for _, a := range g.W.Here(m.ID) {
		on := math.Abs(a.X-x) < 12 && y < a.Y+4 && y > a.Y-40
		if s := g.W.AtStand(a); s != nil { // his goods are as good as he is
			on = on || math.Abs(float64(s.X)-x) < 30 && y < float64(s.Y)+4 && y > float64(s.Y)-52
		}
		if on {
			if math.Hypot(a.X-b.X, a.Y-b.Y) < 46 {
				face(a.X, a.Y)
				g.meet(a)
			} else {
				walk(a.X, a.Y+14, func() { face(a.X, a.Y); try() })
			}
			return
		}
	}
	if a := g.W.At(x, y); a != nil && g.W.Ride == nil {
		do := func() { face(a.X, a.Y-2); try() }
		if math.Hypot(a.X-b.X, a.Y-b.Y) < float64(a.K.Size)+18 {
			do()
		} else {
			walk(a.X, a.Y+13, do)
		}
		return
	}
	if e := g.egg(x, y); e != nil {
		walk(float64(e.X), float64(e.Y+9), func() { face(float64(e.X), float64(e.Y-6)); try() })
		return
	}
	for i := range g.S.Hives {
		if hx, hy := world.HiveAt(m, i); m.ID == "nong_trai" && math.Abs(float64(hx)-x) < 10 && y < float64(hy) && y > float64(hy-18) {
			walk(float64(hx), float64(hy+9), func() { face(float64(hx), float64(hy-6)); try() })
			return
		}
	}
	switch p.hand(g).ID {
	case "coi", "dia": // they need no target: a click on himself will do
		if math.Abs(x-b.X) < 10 && y < b.Y+4 && y > b.Y-34 {
			p.use(g)
			return
		}
	case "vot":
		for _, q := range g.bugs.l {
			if bx, by := q.x, q.y-q.z*.4; math.Hypot(bx-x, by-y) < 16 {
				hit := func() { face(bx, by); p.use(g) }
				if math.Hypot(bx-b.X, by-b.Y) < 34 {
					p.way = nil
					hit()
				} else {
					walk(bx, by+14, hit)
				}
				return
			}
		}
	}
	if d := m.DoorSeen(x, y); d != nil {
		cx, cy := float64(d.X+d.W/2), float64(d.Y+d.H/2)
		walk(cx, cy, func() {
			if m.DoorAt(b.X, b.Y) == d {
				p.door(g, d)
			}
		})
		return
	}
	if sp, q, ok := p.spotAt(g, m, x, y); ok {
		walk(q.X, q.Y, func() {
			b.Dir = q.Dir
			if sp.text(g) != "" {
				sp.do(g, p)
			}
		})
		return
	}
	if f := g.S.FindAt(m.ID, int(x), int(y)+6); f != nil {
		walk(float64(f.X), float64(f.Y+9), func() { face(float64(f.X), float64(f.Y-6)); try() })
		return
	}
	if m.ID == g.S.House() {
		for i := range g.S.Rooms {
			if q, f := g.furniture(i); !q.Out && f.Kind == "" && x >= float64(q.X) && x < float64(q.X+f.W) && y >= float64(q.Y-f.H) && y < float64(q.Y) {
				walk(float64(q.X+f.W/2), float64(q.Y+8), func() { face(float64(q.X+f.W/2), float64(q.Y-6)); try() })
				return
			}
		}
	}
	if tx, ty, t, log := p.target(g, m, x, y); t != nil || log != nil || g.inMine() && g.W.Floor.At(tx, ty) != nil {
		cx, cy := float64(tx*16+8), float64(ty*16+10)
		act := func() {
			face(cx, cy)
			if _, _, fx, fy := g.front(); fx == tx && fy == ty {
				try()
			}
		}
		st := p.hand(g)
		busy := st.N > 0 && p.verb(g, st) != ""
		if log != nil {
			for i := range 8 { // the right tool comes to the hand by itself
				if st.ID != log.Tool() && g.S.Bag[i].ID == log.Tool() {
					p.slot, p.leafT = i, 130
					st = p.hand(g)
				}
			}
			busy = st.ID == log.Tool()
		}
		if g.inMine() {
			c := g.W.Floor.At(tx, ty)
			busy = busy && (c.K == sim.Earth || c.Solid()) || c.K >= sim.Ladder
			if c.K == sim.Wall {
				walk(x, y, nil)
				return
			}
		}
		if t != nil && (t.Ripe || t.Bug) || busy {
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
			if t != nil && p.wants(g, t) { // shut in by tall corn: from two steps away, across it
				for i, o := range [4][2]float64{{0, 30}, {-30, 0}, {30, 0}, {0, -29}} {
					side := [4][2]int{{0, 1}, {-1, 0}, {1, 0}, {0, -1}}[i]
					q, c := world.Pt{X: cx + o[0], Y: cy + o[1]}, g.S.Plot(m.ID).At(tx+side[0], ty+side[1])
					if d := math.Hypot(q.X-b.X, q.Y-b.Y); c != nil && c.K == sim.Tilled && m.Free(q.X, q.Y) && d < bd {
						best, bd = q, d
					}
				}
				over := func() {
					face(cx, cy)
					p.mean = [2]int{tx, ty}
					try()
					p.mean = [2]int{}
				}
				if bd < 5 {
					over()
					return
				}
				if bd < 1e9 {
					walk(best.X, best.Y, over)
					return
				}
			}
		}
	}
	if m.Water(int(x), int(y)) != "" {
		was := b.Dir
		if face(x, y); p.hand(g).ID == "can_cau" && p.ahead(g, m).text == "Quăng câu" { // already on the bank
			p.way = nil
			try()
			return
		}
		b.Dir = was
		walk(x, y, func() { face(x, y); try() })
		return
	}
	walk(x, y, nil)
}

func (p *play) Draw(g *Game) {
	me := &g.W.Me
	c := cast{Map: me.Map, X: me.X, Y: me.Y, Folk: g.W.Here(me.Map), Me: me, Clock: -1, Shake: p.shake}
	if p.act > 0 && p.tool == handful {
		c.Pose, c.Off[1] = p.throwing()
	} else if p.act > 0 || p.hold > 0 {
		c.Tool = p.tool
		if p.tool == "binh_tuoi" {
			c.Tool = "tuoi"
		}
		if t := g.S.Tools[p.tool]; t > 0 {
			c.Tool += fmt.Sprint(t)
		}
		c.Pose = 4
		if (p.act > swing/2 || p.hold > 0) && p.tool != "binh_tuoi" {
			c.Pose = 3
		}
		if p.hold > gather && p.level > 0 && g.T/3%2 == 0 {
			c.Shake = 1
		}
	}
	if p.rod != nil && p.rod.stage != landing {
		c.Pose = 4
	}
	if p.liftT > 0 {
		c.Lift, c.Pose = p.lift, 3
	}
	still := p.still
	if me.Go || c.Pose != 0 {
		still = 0
	}
	b := g.bearing(still)
	if c.Net = b.net; c.Pose == 0 && !me.Go {
		c.Pose = b.pose
	}
	c.Off = [2]int{b.dx, b.dy + c.Off[1]}
	late := me.Map == "lang_giua" && g.S.Late()
	if late {
		c.Folk = append(c.Folk, g.shades()...)
	}
	g.village(c)
	if late {
		g.wisps()
	}
	g.aura(b, int(me.X-g.cam[0]), int(me.Y-g.cam[1]), still)
	if g.worn() == spent {
		g.gloom(.3 + .1*math.Sin(float64(g.T)/14))
	}
	if p.rod != nil {
		p.drawRod(g)
	}
	if p.disc != nil {
		p.drawDisc(g)
	}
	p.drawSeed(g)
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
	if _, _, tx, ty := g.front(); p.act == 0 && p.rod == nil && g.Top() == Scene(p) {
		if g.S.Plot(m.ID).At(tx, ty) != nil || g.S.LogAt(m.ID, tx, ty) != nil || g.inMine() {
			p.corners(g, tx, ty)
		}
	}
	if g.Top() == Scene(p) || len(g.stack) < 2 {
		p.hud(g)
		if p.rod != nil {
			p.drawFight(g)
		}
	}
	if h := p.hint; h.text != "" && (p.still > 40 || g.W.Ride == nil && (g.W.Team == nil || !g.W.Plough)) && g.Top() == Scene(p) && p.act == 0 && p.hold == 0 && p.rod == nil && p.disc == nil && !g.Busy() {
		g.prompt(h)
	}
}

// prompt says on a slip what the main button would do: over the thing itself, but never across the player's face.
func (g *Game) prompt(h hint) {
	p, me := &g.P, &g.W.Me
	w := g.A.F.Width(h.text) + g.A.F.Width(g.keyName(h.key)) + 17
	if h.alt != "" {
		w += g.A.F.Width(h.alt) + g.A.F.Width(g.keyName(BAlt)) + 19
	}
	x, y := g.board(h.x, h.y)
	x0, top := g.board(me.X-14, me.Y-45)
	x1, foot := g.board(me.X+14, me.Y)
	if x -= w / 2; x < x1 && x+w > x0 && y < foot && y+17 > top {
		x, y = (x0+x1-w)/2, top-20
	}
	x, y = min(634-w, max(6, x)), max(4, y)
	p.Shade(x+1, y+2, w, 17, night, 80)
	p.Fill(x, y+1, w, 15, dark)
	p.Fill(x+1, y, w-2, 17, dark)
	p.Fill(x+1, y+1, w-2, 15, fill)
	p.Fill(x+1, y+15, w-2, 1, shd)
	x += 4
	x += p.Key(x, y+3, g.keyName(h.key)) + 4
	x += p.T(h.text, x, y+5, ink)
	if h.alt != "" {
		x += 9
		x += p.Key(x, y+3, g.keyName(BAlt)) + 4
		p.T(h.alt, x, y+5, ink)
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
	if p.hold > 0 { // everything the stroke will reach
		d := g.W.Me.Dir
		for _, t := range sim.Area(p.level, tx, ty, int(world.DX[d]), int(world.DY[d])) {
			X, Y := t[0]*16-int(g.cam[0]), t[1]*16-int(g.cam[1])
			v.Shade(X+1, Y+1, 14, 14, gold, uint32(70+30*math.Sin(float64(g.T)/6)))
			v.Frame(X, Y, 16, 16, gfx.RGB(0xf0a83c))
		}
		return
	}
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
	day := fmt.Sprintf("%s %d, mùa %s", data.Weekdays[s.Weekday()], s.Date(), data.Seasons[s.Season()])
	b.T(day, 54, 35, ink)
	if g.inMine() {
		f := g.W.Floor
		t := fmt.Sprintf("%s, tầng %d", g.DB.Mines[f.Mine].Name, f.N)
		if f.Bottom {
			t += ", đáy hầm"
		}
		w := g.A.F.Width(t) + 34
		b.Shade(320-w/2+2, 9, w-2, 21, night, 86)
		b.Plate(320-w/2, 6, w, 22, gfx.RGB(0x8c7ca8), fill, gfx.RGB(0x3c3054))
		b.Draw(g.A.S("m/bac"), 320-w/2+7, 9)
		b.T(t, 320-w/2+26, 14, ink)
	}
	g.coins()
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
	g.mug(8, 334)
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
	p.hits = p.hits[:0]
	if p.rod != nil { // nothing over the water while the line is out
		return
	}
	// the eight things at hand
	x0, y0 := 320-8*26/2, 321
	under := func(x, y float64) bool {
		mx, my := g.board(x, y)
		return my > 312 && mx > x0-24 && mx < 640-x0+24
	}
	if under(g.W.Me.X, g.W.Me.Y) || slices.ContainsFunc(g.W.Maps[g.W.Me.Map].Doors, func(d world.Door) bool { return under(float64(d.X+d.W/2), float64(d.Y+d.H/2)) }) {
		y0 = 4 // never over one's own feet, nor over the way out
	}
	b.Board(x0-9, y0, 8*26+17, 37)
	p.hits.add(6, 6, 152, 46, 20)
	p.hits.add(4, 332, 130, 24, 21)
	p.hits.add(532, 6, 102, 28, 22)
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
	case s.Storm() && m.ID != world.Cave:
		n = ""
	case m.ID == world.Cave:
		n = "ham"
		if f := g.W.Floor; f.N > 60 || f.Mine == "mo_ho" {
			n = "ham_sau"
		}
	case s.Feasting() != nil && s.Feasting().Map == m.ID:
		n = s.Feasting().Tune()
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
	if g.T%32 == 0 && m.Outdoor { // the carpenters can be heard before they are seen
		for _, id := range [2]string{"kien", "chu_xoan"} {
			if a := g.W.ByID[id]; !a.Away && !a.Go && a.Map == m.ID && strings.HasPrefix(a.Goal.Spot, "xay") && math.Hypot(a.X-g.W.Me.X, a.Y-g.W.Me.Y) < 260 {
				g.Snd.Play("bua_xa")
			}
		}
	}
}
