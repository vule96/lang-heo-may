package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

// rod is one cast, from the swing to the fish in the hand.
type rod struct {
	stage  int
	t      int
	x, y   float64 // where the float lies
	far    int     // tiles out
	place  string
	wait   int
	nibble int // small pulls still to come before the real one
	catch  sim.Catch
	line   float64 // tension of the line, 0..100
	tired  float64 // how far the fish is worn out, 0..1
	worn   float64 // how far the line is worn out
	slack  float64
	pull   float64 // what the fish does now
	turn   int     // frames until it changes its mind
}

const (
	casting = iota // the button is held: how far?
	flying
	waiting
	biting
	fighting
	landing
)

const biteTime = 44 // frames in which to strike

// shore finds the farthest water straight ahead within so many tiles.
func (g *Game) shore(m *world.Map, reach int) (x, y float64, far int, place string) {
	b := g.W.Me
	for d := 1; d <= reach+1; d++ {
		X, Y := b.X+world.DX[b.Dir]*float64(d*16), b.Y-3+world.DY[b.Dir]*float64(d*16)
		if w := m.Water(int(X), int(Y)); w != "" {
			x, y, place = X, Y, w
			far++
		} else if far > 0 {
			break
		}
	}
	return
}

// cast starts when the rod is in the hand and there is water ahead.
func (p *play) cast(g *Game, m *world.Map) {
	if _, _, far, _ := g.shore(m, 2); far == 0 {
		g.Note("Đứng quay mặt ra nước rồi quăng.", g.A.Item(g.S.Item("can_cau")))
		g.Refuse()
		return
	}
	if g.forbidden("cau", func() { p.cast(g, m) }) {
		return
	}
	if !g.S.Spend(3) {
		g.Note("Tay chân rã rời, không nhấc nổi nữa.", gfx.Sprite{})
		return
	}
	p.rod = &rod{}
	p.way, p.after = nil, nil
}

// fish is one frame of fishing.
func (p *play) fish(g *Game, m *world.Map) {
	r := p.rod
	r.t++
	tier := min(g.S.Tools["can_cau"], data.Best)
	next := func(s int) { r.stage, r.t = s, 0 }
	stop := func(why string) {
		p.rod = nil
		if g.feel.t == 0 && why != "" {
			g.Feel("buon", 80)
		}
		if why != "" {
			g.Note(why, gfx.Sprite{})
		}
	}
	if g.hit(BBack) && r.stage != landing {
		g.Snd.Play("vung")
		stop("")
		return
	}
	switch r.stage {
	case casting:
		if g.down(BOk) && r.t < 100 {
			return
		}
		reach := 1 + int(float64(2+tier)*min(1, float64(r.t)/60)+.5)
		r.x, r.y, r.far, r.place = g.shore(m, reach)
		if r.far == 0 {
			r.x, r.y, r.far, r.place = g.shore(m, 2)
		}
		g.Snd.Play("quang")
		next(flying)
	case flying:
		if r.t < 24 {
			return
		}
		g.Snd.Play("tom")
		ok := false
		if g.W.Me.Map == "nong_trai" && g.S.InPond() > 0 && hash(g.T) < .75 {
			r.catch, ok = g.S.PondCatch(r.far)
		}
		if !ok {
			r.catch = g.S.Bite(r.place, r.far)
		}
		r.wait = (90 + int(hash(g.T*3)*260) - tier*18) * g.S.Pct("can") / 100
		r.nibble = int(hash(g.T*7) * 3)
		next(waiting)
	case waiting:
		if g.hit(BOk) {
			g.Snd.Play("vung")
			g.Feel("ngac", 50)
			stop("Chưa cắn mà! Đợi phao chìm hẳn đã.")
			return
		}
		if r.t >= r.wait {
			if r.nibble > 0 {
				r.nibble--
				r.wait = 40 + int(hash(g.T)*90)
				g.Snd.Play("ria")
				r.t = 0
				return
			}
			g.Snd.Play("can")
			g.Snd.Play("tom")
			g.Feel("ngac", biteTime)
			next(biting)
		}
	case biting:
		if g.hit(BOk) {
			if r.catch.Fish == nil { // old shoes do not fight
				next(landing)
				p.land(g)
				return
			}
			r.line, r.turn = 45, 0
			g.Snd.Play("giat")
			next(fighting)
			return
		}
		if r.t > biteTime+tier*4 {
			stop("Hụt rồi, nó nhả mồi.")
		}
	case fighting:
		p.fight(g, tier, next, stop)
	case landing:
		if r.t > 80 || r.t > 24 && g.hit(BOk|BBack) {
			p.rod, p.liftT = nil, 0
		}
	}
}

// zone is the safe part of the line's tension: narrower for the strong, wider with a better rod.
func (r *rod) zone(tier int) (lo, hi float64) {
	k := float64(r.catch.Fish.Power)
	return 30 + k*.6 - float64(tier)*1.5, 78 - k*1.3 + float64(tier)*2.5
}

// fight: hold to reel in, let go when it runs. Inside the zone the fish tires, over it the line frays, under it the hook slips.
func (p *play) fight(g *Game, tier int, next func(int), stop func(string)) {
	r, f := p.rod, p.rod.catch.Fish
	k := float64(f.Power)
	if r.turn--; r.turn <= 0 {
		h := hash(g.T * 13)
		switch f.Style {
		case "em":
			r.turn, r.pull = 60+int(h*50), .15+.3*h
		case "giat":
			r.turn, r.pull = 14+int(h*26), (h-.35)*2.2
		case "lao":
			r.turn, r.pull = 50+int(h*60), map[bool]float64{true: 1.1, false: -.35}[h > .45]
		default: // dives: long, slow, deep
			r.turn, r.pull = 80+int(h*50), .9*math.Sin(float64(g.T)/40)
		}
		r.pull *= .45 + k*.085
		if r.pull > .7 {
			g.Snd.Play("vung_nuoc")
		}
	}
	if g.down(BOk) {
		r.line += 1.35
		g.Feel("gian", 6) // with all his might
	} else {
		r.line -= 1.25
	}
	r.line = min(100, max(0, r.line+r.pull*(1-r.tired*.55)))
	lo, hi := r.zone(tier)
	switch {
	case r.line > hi:
		if r.worn += .9 + (r.line-hi)*.03; g.T%8 == 0 {
			g.Snd.Play("cang")
		}
	case r.line < lo:
		r.slack += 1
	default:
		r.tired += (1 + float64(tier)*.14) / (75 + k*24)
		r.worn, r.slack = max(0, r.worn-.35), max(0, r.slack-.6)
		if g.T%14 == 0 {
			g.Snd.Play("quay_day")
		}
	}
	r.x += math.Sin(float64(g.T)/11) * .5 * (1 - r.tired)
	switch {
	case r.worn >= 100:
		g.Snd.Play("dut")
		g.Feel("gian", 110)
		stop("Đứt dây! Nó mạnh quá.")
	case r.slack >= 150:
		stop("Dây chùng quá, nó vuột mất rồi.")
	case r.tired >= 1:
		next(landing)
		p.land(g)
	}
}

// land lifts the catch out of the water.
func (p *play) land(g *Game) {
	r := p.rod
	c := &r.catch
	st, ok := g.S.Land(c)
	i := g.S.Item(c.ID)
	p.lift, p.liftT = g.A.Item(i), 80
	p.burst(r.x, r.y, 14, gfx.RGB(0xc4ecff), gfx.RGB(0x7cc8f6))
	if !ok {
		g.Note("Túi đồ đầy, đành thả về nước.", g.A.Item(i))
		return
	}
	if g.Feel("vui", 80); c.Fish == nil {
		g.Snd.Play("hut")
		g.Feel("met", 90)
		g.Note("Câu được "+data.Lower(i.Name)+".", g.A.Item(i))
		return
	}
	g.Snd.Play("bat_ca")
	s := fmt.Sprintf("%s, %d cm", i.Name, c.Cm)
	if f := g.S.Feasting(); f != nil && f.Game == "cau" && g.W.Me.Map == f.Map { // it counts for the contest
		if n, unit, better := g.S.Landed(f, c.Fish.ID, c.Cm); better {
			g.Note(fmt.Sprintf("%s: %d %s", map[string]string{"nhieu": "Hôm nay câu được", "be": "Bé nhất hôm nay", "tong": "Cả xâu hôm nay", "": "Dài nhất hôm nay"}[f.Knobs["cach"]], n, unit), g.A.S("u/sao"))
		}
	}
	switch {
	case c.Fish.King:
		g.Feel("vui", 200)
		g.Snd.Play("vang")
		g.Tell(fmt.Sprintf("Mặt nước vỡ tung! %s, dài %d phân, nằm trên bờ mà mắt vẫn nhìn mình như nhìn đứa trẻ. Chuyện này cả làng sẽ kể tới mùa sau.", i.Name, c.Cm), nil)
	case c.First:
		s += ". Lần đầu câu được!"
	case c.Best:
		s += ". Kỷ lục mới!"
	}
	if st.Q > 0 {
		s = [4]string{"", "Con ngon: ", "Hảo hạng: ", "Hạng vàng: "}[st.Q] + s
	}
	g.Note(s, g.A.Item(i))
}

// drawRod paints rod, line and float into the village.
func (p *play) drawRod(g *Game) {
	r, b, v := p.rod, g.W.Me, g.View
	cx, cy := g.cam[0], g.cam[1]
	hx, hy := b.X-cx, b.Y-20-cy
	dx, dy := world.DX[b.Dir], world.DY[b.Dir]
	bend := 0.
	if r.stage == fighting {
		bend = r.line / 12
	}
	tx, ty := hx+dx*21, hy-15+bend // tip of the rod
	if dx == 0 {                   // held beside the body, so that it does not cross the face
		hx += 8
		tx, ty = hx+6, hy-12+dy*14+bend
	}
	if r.stage == casting || r.stage == landing { // drawn back over the shoulder
		tx, ty = hx-dx*14+4, hy-24
	}
	wood, dark2 := gfx.RGB(0xcd8649), dark
	if t := g.S.Tools["can_cau"]; t > 0 {
		wood = [7]gfx.Color{0, gfx.RGB(0xe08c4c), gfx.RGB(0xc8d8ec), gfx.RGB(0xfbce50), gfx.RGB(0x4c5c94), gfx.RGB(0x7c3478), gfx.RGB(0xb8f8f0)}[t]
	}
	line := func(x0, y0, x1, y1, sag float64, c gfx.Color, thick bool) {
		n := int(math.Hypot(x1-x0, y1-y0)) + 1
		for i := 0; i <= n; i++ {
			k := float64(i) / float64(n)
			x, y := int(x0+(x1-x0)*k), int(y0+(y1-y0)*k+sag*4*k*(1-k))
			if thick {
				v.Fill(x-1, y-1, 3, 3, dark2)
			} else {
				v.Set(x, y, c)
			}
		}
		if thick {
			for i := 0; i <= n; i++ {
				k := float64(i) / float64(n)
				v.Set(int(x0+(x1-x0)*k), int(y0+(y1-y0)*k), c)
			}
		}
	}
	line(hx+dx*4, hy+4, tx, ty, 0, wood, true)
	if r.stage == casting || r.stage == landing {
		return
	}
	fx, fy := r.x-cx, r.y-cy
	if r.stage == flying {
		k := min(1, float64(r.t)/24)
		fx, fy = tx+(fx-tx)*k, ty+(fy-ty)*k-math.Sin(k*math.Pi)*26
	}
	sag := 10.
	if r.stage == fighting {
		sag = max(0, 8-r.line/9)
	}
	line(tx, ty, fx, fy, sag, gfx.RGB(0xf4f4fa), false)
	if r.stage == flying {
		v.Fill(int(fx)-1, int(fy)-2, 3, 3, red)
		return
	}
	// rings and float
	ring := func(rad int, a uint32) {
		for i := 0; i < 28; i++ {
			q := float64(i) * math.Pi / 14
			v.Shade(int(fx+float64(rad)*math.Cos(q)), int(fy+float64(rad)*.45*math.Sin(q)), 1, 1, white, a)
		}
	}
	switch r.stage {
	case waiting:
		dip := 0
		if r.t < 14 && r.nibble >= 0 && r.wait < 140 {
			dip = 2
		}
		ring(4+g.T/12%5, 150-uint32(g.T/12%5)*26)
		if r.catch.Fish != nil && r.wait-r.t < 70 { // a shadow comes closer
			d := float64(max(0, r.wait-r.t)) * .35
			v.Oval(int(fx+d+6), int(fy+4), 6+r.catch.Cm/40, 2+r.catch.Cm/90, gfx.RGB(0x2c5c94), 90)
		}
		v.Fill(int(fx)-1, int(fy)-4+dip, 3, 3, red)
		v.Fill(int(fx)-1, int(fy)-1+dip, 3, 2-min(2, dip), white)
	case biting:
		ring(3+r.t%12, 220)
		ring(8+r.t%14, 130)
		b := g.A.S("u/b_than")
		v.Draw(b, int(g.W.Me.X-cx)-8, int(g.W.Me.Y-cy)-60)
	case fighting:
		ring(4+g.T%9, 220)
		w := 8 + r.catch.Cm/24
		v.Oval(int(fx), int(fy+3), w, 3, gfx.RGB(0x2c5c94), 130)
		for i := 0; i < 5; i++ {
			q := float64(g.T/3*7 + i*41)
			v.Fill(int(fx+math.Sin(q)*9), int(fy-3-math.Abs(math.Cos(q))*7), 2, 2, gfx.RGB(0xd8f2ff))
		}
	}
}

// drawFight is the gauge beside the player.
func (p *play) drawFight(g *Game) {
	r, b := p.rod, &g.P
	if g.S.Count["cau"] < 4 { // the first fish are caught with a little help
		k := g.keyName(BOk)
		g.caption([6]string{"Giữ " + k + " càng lâu quăng càng xa, thả ra là quăng.", "", "Đợi phao chìm hẳn rồi hãy bấm " + k + ".", "Cắn rồi! Bấm " + k + "!", "Giữ " + k + " để kéo, cá giật mạnh thì thả. Giữ vạch trắng trong khoảng xanh.", ""}[r.stage])
	}
	switch r.stage {
	case casting:
		x, y := g.board(g.W.Me.X, g.W.Me.Y)
		b.Plate(x-24, y+8, 48, 12, plateRim, fill, plateDk)
		b.Fill(x-20, y+12, int(40*min(1, float64(r.t)/60)), 4, gfx.RGB(0xf0a83c))
		return
	case fighting:
	default:
		return
	}
	x, y := g.board(g.W.Me.X, g.W.Me.Y)
	x, y = x+34, max(20, y-86)
	if x > 560 {
		x -= 110
	}
	const h = 96
	b.Green(x, y-8, 44, h+16)
	tier := min(g.S.Tools["can_cau"], data.Best)
	lo, hi := r.zone(tier)
	at := func(v float64) int { return y + h - int(v*h/100) }
	b.Fill(x+9, y, 12, h, gfx.RGB(0x5a352c))
	b.Fill(x+10, y+1, 10, h-2, gfx.RGB(0xf2a08c))
	b.Fill(x+10, at(lo), 10, y+h-1-at(lo), gfx.RGB(0xc8dcf0))
	b.Fill(x+10, at(hi), 10, at(lo)-at(hi), gfx.RGB(0x7cd860))
	b.Fill(x+10, at(hi), 10, 2, gfx.RGB(0xc8f49c))
	ly := at(r.line)
	b.Fill(x+6, ly-2, 18, 5, dark)
	b.Fill(x+7, ly-1, 16, 3, white)
	b.Fill(x+28, y, 8, h, gfx.RGB(0x5a352c))
	n := int(r.tired * (h - 2))
	b.Fill(x+29, y+1, 6, h-2, line)
	b.Fill(x+29, y+h-1-n, 6, n, gfx.RGB(0xf0a83c))
	b.Fill(x+29, y+h-1-n, 2, n, gfx.RGB(0xffe48a))
	if r.worn > 30 && g.T/5%2 == 0 {
		b.TC("Căng quá!", x+22, y+h+14, red)
	} else if r.slack > 50 {
		b.TC("Chùng quá!", x+22, y+h+14, gfx.RGB(0x3c64a8))
	}
}

// records is the board at the fisherman's house, and the page of one's own best catches.
type records struct {
	top  int
	hits hits
}

const recRows = 4

func (q *records) Update(g *Game) {
	rows := (len(g.DB.FishL) + 5) / 6
	old := q.top
	switch {
	case g.hit(BBack | BOk):
		g.Snd.Play("dong")
		g.Pop()
	case g.rep(BDown) || g.In.Wheel < 0:
		q.top = min(rows-recRows, q.top+1)
	case g.rep(BUp) || g.In.Wheel > 0:
		q.top = max(0, q.top-1)
	}
	if old != q.top {
		g.Snd.Play("chon")
	}
}

func (q *records) Draw(g *Game) {
	p := &g.P
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(20, 34, 600, 306)
	p.BigLeaf(320, 20, "Kỷ lục cá")
	n := 0
	for i, f := range g.DB.FishL {
		cm := g.S.Count["dai:"+f.ID]
		if cm > 0 {
			n++
		}
		r := i/6 - q.top
		if r < 0 || r >= recRows {
			continue
		}
		x, y := 34+i%6*96, 56+r*63
		p.Fill(x, y, 92, 59, edge)
		p.Fill(x+1, y+1, 90, 57, paper)
		ic := g.A.Item(g.DB.Items[f.ID])
		if cm == 0 {
			p.DrawTint(g.A.Big("big:"+f.ID, ic), x+46-ic.W, y+3, gfx.RGB(0xd8c49c), 255)
			p.Flat("chưa gặp", x+46, y+42, sub, gfx.Center)
			continue
		}
		p.Draw(g.A.Big("big:"+f.ID, ic), x+46-ic.W, y+3)
		p.Flat(f.Name, x+46, y+36, ink, gfx.Center)
		p.Flat(fmt.Sprintf("%d cm", cm), x+46, y+47, green, gfx.Center)
	}
	p.Scroll(610, 56, recRows*63-4, q.top, recRows, (len(g.DB.FishL)+5)/6)
	p.T(fmt.Sprintf("Đã câu được %d trên %d loại", n, len(g.DB.FishL)), 36, 318, sub)
	w := p.Key(560, 316, g.keyName(BBack))
	p.T("Đóng", 564+w, 317, sub)
}
