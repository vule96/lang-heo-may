package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"strings"
)

// beats is a game of keeping time: signs come along a line, and each wants its key the moment it reaches the mark.
// boi: a stroke left, a stroke right. thuyen: one key, the drum. hat: four keys, and every right one sings its note.
// phao: the same keys, and every right one is a rocket.
// Knobs: loi=3 metres back for a missed beat; lan = the signs fade before they arrive; dua = only clean strokes count;
// hai_ben = the drum calls left and right.
type beats struct {
	arcade
	kind  string
	l     []beat
	at    int // the next one to press
	run   [4]float64
	v     [4]float64
	push  float64 // speed of the player
	combo int
	sum   float64 // of the marks so far: 1 for a clean one
	last  string  // the word over the mark
	lastT int
	lit   int // frames of light on the mark
	home  int
	who   [4]string
	step  float64
	back  float64
	fade  bool
	neat  bool
	sides bool
	sung  []string // the words of the song
	bars  int      // eighths of the whole song
	shots []shot
}

// shot is a rocket over the sea.
type shot struct{ x, y, t, c int }

type beat struct {
	t    int
	k    Btn
	note int
	got  bool
}

const (
	course  = 100. // length of a race
	clean   = 5    // frames off the beat
	fair    = 11
	markX   = 132
	beatRow = 322
	eighth  = 15 // frames
)

// songs are what one can sing, a sign for every eighth: a digit is a note, - holds it.
var songs = [3]string{
	"5-6-5-3-4-3-1---3-4-5-7-6-5-4---7-7-6-5-6-5-4-3-5-4-3-1-0-------5-6-5-3-4-345---7-6-5-6-4-3-5---",
	"0-1-3-1-3-4-3---5-4-3-4-5-6-5---7-6-5-6-4-5-3---4-3-1-3-1-0-0---5-565-3-4-343-1-3-4-5-6-7-6-5---",
	"7-8-7-5-6-5-4---5-6-7-5-8-7-7---9-8-7-8-7-5-6---76565-4-3-4-5---7-787-5-6-565-4-3-4-5-7-6-7-5---",
}

func newBeats(g *Game, f *data.Feast, done func(int)) *beats {
	b := &beats{arcade: newArcade(g, f.Rule, "", done), kind: f.Game}
	g.Snd.Music("") // the drum, or the song itself, is all that should be heard
	y := float64(min(4, g.S.Year()-1))
	t := 90
	b.back, b.fade, b.neat, b.sides = f.Knob("loi", 0), f.Knob("lan", 0) > 0, f.Knob("dua", 0) > 0, f.Knob("hai_ben", 0) > 0
	switch b.kind {
	case "boi":
		b.how = "Mũi tên trái, phải, hoặc A và D. Chuột: bấm nửa trái, nửa phải màn hình."
		b.who = [4]string{"long", "yen", "", "phi"}
		for i := 0; t < 60*80; i++ {
			k := ways[i%2]
			b.l = append(b.l, beat{t: t, k: k})
			t += 34 - min(9, i/9)
			if i%8 == 7 { // two quick ones
				b.l = append(b.l, beat{t: t - 14, k: ways[(i+1)%2]})
				t += 6
			}
		}
		b.v = [4]float64{course / (45 - y), course / (42 - y), 0, course / 50}
	case "thuyen":
		b.how = "E, Enter, phím cách hoặc chuột trái."
		if b.sides {
			b.how = "Mũi tên trái, phải, hoặc A và D. Chuột: bấm nửa trái, nửa phải màn hình."
		}
		b.who = [4]string{"long", "yen", "", "kien"}
		for i := 0; t < 60*80; i++ {
			k := BOk
			if b.sides {
				k = ways[b.r.IntN(2)]
			}
			b.l = append(b.l, beat{t: t, k: k})
			t += 40 - min(13, i/6)
			if i%12 == 11 { // a breath before the next push
				t += 26
			}
		}
		b.v = [4]float64{course / (45 - y), course / (43 - y), 0, course / 48}
	case "hat", "phao":
		b.how = "Phím mũi tên hoặc WASD, đúng hướng của nốt."
		song := songs[(g.S.Year()-1)%3]
		if b.kind == "phao" {
			song = volley
		}
		if f.Theme != nil && b.kind == "hat" {
			if b.sung = f.Theme.Verses; f.Theme.Notes != "" {
				song = f.Theme.Notes
			}
		}
		b.bars = len(song)
		for i, c := range song {
			if c >= '0' && c <= '9' {
				n := int(c - '0')
				k := [10]Btn{BLeft, BLeft, BLeft, BDown, BDown, BUp, BUp, BRight, BRight, BRight}[n]
				b.l = append(b.l, beat{t: t + i*eighth, k: k, note: n})
			}
		}
	}
	for i := range b.v {
		b.v[i] /= 60
	}
	return b
}

// volley is what the drums play while rockets go up.
const volley = "0---4---7---4---0-4-7-4-9---5---0---7---4-9-0-7-5---0-4-7-9-5---0-0-7-7-4-4-9---0-4-7-9-0-7-4-9-5---0-4-9-7-9---"

func (b *beats) say(s string) { b.last, b.lastT = s, 34 }

// stroke judges the key of this frame.
func (b *beats) stroke(g *Game) {
	hit := g.Hit & (BLeft | BRight | BUp | BDown | BOk)
	if g.In.Click && (b.kind == "boi" || b.sides) {
		hit = map[bool]Btn{true: BLeft, false: BRight}[g.In.MX < 320]
	}
	if b.kind == "thuyen" && !b.sides {
		hit &= BOk
	} else {
		hit &^= BOk
	}
	if hit == 0 || b.at >= len(b.l) {
		return
	}
	q := &b.l[b.at]
	off := abs(q.t - b.t)
	switch {
	case off > 24: // nothing is near
		return
	case hit != q.k || off > fair:
		b.miss(g)
	default:
		q.got = true
		b.combo++
		m := .7
		if off <= clean {
			m = 1
			b.say("Đẹp!")
		} else {
			b.say("Được")
			if b.neat { // the melon rolls away
				m = .2
				b.say("Tuột dưa!")
			}
		}
		b.lit = 9
		b.sum += m
		b.push += m * (1.2 + .25*b2f(b.combo >= 10) + .25*b2f(b.combo >= 25))
		switch b.kind {
		case "hat":
			g.Snd.Play(fmt.Sprint("not", q.note))
		case "phao":
			g.Snd.Play("phao_nho")
			at := map[Btn]int{BLeft: 120, BDown: 250, BUp: 390, BRight: 520}[q.k]
			b.shots = append(b.shots, shot{at + b.r.IntN(60) - 30, 60 + b.r.IntN(70), 0, b.r.IntN(6)})
		default:
			g.Snd.Play("quat")
		}
	}
	b.at++
}

func (b *beats) miss(g *Game) {
	b.combo = 0
	b.push *= .6
	b.run[2] = max(0, b.run[2]-b.back)
	b.say("Lỡ nhịp")
	g.Snd.Play(map[string]string{"boi": "tum", "thuyen": "vanh", "hat": "sai", "phao": "xit"}[b.kind])
}

func (b *beats) Update(g *Game) {
	if !b.tick(g) {
		return
	}
	if b.lit > 0 {
		b.lit--
	}
	if b.lastT > 0 {
		b.lastT--
	}
	b.stroke(g)
	if b.at < len(b.l) {
		q := b.l[b.at]
		if b.kind == "thuyen" && b.t == q.t || b.kind == "thuyen" && b.at > 0 && b.t == b.l[b.at-1].t {
			g.Snd.Play("trong")
		}
		if b.t > q.t+fair {
			b.miss(g)
			b.at++
		}
	}
	for i := range b.shots {
		b.shots[i].t++
	}
	if b.kind == "hat" || b.kind == "phao" {
		if (b.t-90)%(2*eighth) == 0 && b.t > 0 {
			g.Snd.Play(map[string]string{"hat": "vanh", "phao": "trong"}[b.kind])
		}
		if b.t > b.l[len(b.l)-1].t+70 {
			n := int(100 * b.sum / float64(len(b.l)))
			rank := 4
			switch {
			case n >= 82:
				rank = 1
			case n >= 55:
				rank = 2
			}
			word := map[int]string{1: "Cả rạp đứng dậy vỗ tay!", 2: "Người ta gõ chân theo suốt bài.", 4: "Hàng ghế đầu vẫn vỗ tay, vỗ rất tử tế."}[rank]
			if b.kind == "phao" {
				word = map[int]string{1: "Trời sáng như giữa trưa!", 2: "Mấy quả xịt cũng được vỗ tay.", 4: "Khói nhiều hơn pháo, mà bọn trẻ vẫn reo."}[rank]
			}
			b.finish(g, rank, fmt.Sprintf("Đúng nhịp %d phần trăm. %s", n, word))
		}
		return
	}
	b.push *= .955
	b.run[2] += b.push * .049
	b.step += b.push
	for i := range b.run {
		if i != 2 && b.run[i] < course {
			b.run[i] += b.v[i] * (.8 + .4*hash(b.t/70*5+i*17))
			if b.run[i] >= course {
				b.home++
			}
		}
	}
	if b.run[2] >= course {
		b.finish(g, b.home+1, [4]string{"Chạm đích đầu tiên, cả bến hò vang!", "Chỉ thua người đầu một sải tay.", "Hạng ba, người ướt sũng mà cười toe.", "Về sau cùng, mà không bỏ cuộc giữa đường."}[b.home])
	} else if b.home == 3 {
		b.finish(g, 4, "Về sau cùng, mà không bỏ cuộc giữa đường.")
	}
}

// help is what a fair player would press now; off = how far from the beat he is.
func (b *beats) help(g *Game) Btn {
	if b.over > 0 {
		return b.leave(g)
	}
	if b.at < len(b.l) && b.t >= b.l[b.at].t-1+int(6*hash(b.at)) {
		return b.l[b.at].k
	}
	return 0
}

func (b *beats) Draw(g *Game) {
	switch b.kind {
	case "hat":
		b.stage(g)
	case "phao":
		b.barge(g)
	default:
		b.water(g)
	}
	if b.fade { // looking through water, or through fog
		g.P.Shade(0, 0, 640, 360, map[string]gfx.Color{"boi": gfx.RGB(0x1c5c8c), "thuyen": gfx.RGB(0xe8f0f8)}[b.kind], map[string]uint32{"boi": 60, "thuyen": 110}[b.kind])
	}
	b.line(g)
	b.frame(g)
}

// line is the track along which the signs come.
func (b *beats) line(g *Game) {
	p := &g.P
	p.Shade(0, beatRow-24, 640, 48, night, 130)
	p.Fill(0, beatRow-1, 640, 2, gfx.RGB(0x8f94b8))
	r := 17 + b.lit/3
	p.Oval(markX, beatRow, r+2, r+2, dark, 255)
	p.Oval(markX, beatRow, r, r, map[bool]gfx.Color{true: gold, false: fill}[b.lit > 0], 255)
	p.Oval(markX, beatRow, r-5, r-5, map[bool]gfx.Color{true: fill, false: line}[b.lit > 0], 255)
	for i := len(b.l) - 1; i >= 0; i-- {
		q := b.l[i]
		x := markX + (q.t-b.t)*7/2
		if q.got || x < -20 || x > 660 || b.fade && x < markX+150 {
			continue
		}
		c, k := gfx.RGB(0xee4e40), gfx.RGB(0x7a1c34)
		switch q.k {
		case BRight:
			c, k = gfx.RGB(0x4f8ed0), gfx.RGB(0x28406c)
		case BUp:
			c, k = gfx.RGB(0x58ac64), gfx.RGB(0x1f5a3c)
		case BDown:
			c, k = gfx.RGB(0xf0a83c), gfx.RGB(0x8a5a1c)
		}
		p.Oval(x, beatRow, 14, 14, k, 255)
		p.Oval(x, beatRow, 12, 12, c, 255)
		if q.k == BOk {
			p.Oval(x, beatRow, 7, 7, gfx.RGB(0xf6e6c4), 255)
			if b.kind == "thuyen" && i == b.at && q.t > b.t { // a ring closes in
				d := 14 + (q.t-b.t)/2
				for a := 0.; a < 6.28; a += .12 {
					p.Fill(x+int(float64(d)*math.Cos(a)), beatRow+int(float64(d)*math.Sin(a)), 2, 2, gold)
				}
			}
		} else {
			p.arrow(q.k, x, beatRow, white)
		}
	}
	if b.lastT > 0 {
		c := map[string]gfx.Color{"Đẹp!": gold, "Được": white}[b.last]
		if c == 0 {
			c = gfx.RGB(0xff9a84)
		}
		p.Text(g.A.F, b.last, markX, beatRow-46+b.lastT/8, gfx.Style{Col: c, Outline: dark, Al: gfx.Center})
	}
	if b.combo >= 5 {
		p.Text(g.A.F, fmt.Sprintf("%d nhịp liền", b.combo), markX, beatRow+27, gfx.Style{Col: gold, Outline: dark, Al: gfx.Center})
	}
}

// water is the race seen from the side: four lanes, the player's in the light.
func (b *beats) water(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x4ba2e2))
	off := int(b.run[2] * 26)
	for y := range 9 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(0x9adcf8), gfx.RGB(0xe6f8f4), uint32(y*28)))
	}
	for i := range 30 { // the shore with people on it
		x := (i*73-off/3)%700 + 0
		if x < -30 {
			x += 730
		}
		id := g.DB.Folk[(i*7+3)%70]
		s := g.A.Head(g.A.Row(id), 22)
		p.Draw(s, x-13, 28-int(3*math.Abs(math.Sin(float64(g.T+i*9)/12))))
	}
	p.Fill(0, 48, 640, 10, gfx.RGB(0xf6e4a8))
	p.Fill(0, 56, 640, 2, gfx.RGB(0xd8b878))
	for i := range 4 {
		y := 58 + i*60
		p.Fill(0, y, 640, 60, gfx.RGB([2]uint32{0x4ba2e2, 0x459ada}[i%2]))
		if i == 2 {
			p.Fill(0, y, 640, 60, gfx.RGB(0x5cb4ee))
		}
		for k := range 18 {
			x := (int(hash(k+i*40)*700) - off - g.T/4) % 700
			if x < 0 {
				x += 700
			}
			p.Fill(x-30, y+6+int(hash(k*5+i)*48), 18, 1, gfx.RGB(0xa8dcff))
		}
		for k := range 14 { // the rope between two lanes
			x := (k*50 - off%50)
			p.Oval(x, y+59, 4, 2, gfx.RGB([2]uint32{0xee4e40, 0xfff8e8}[(k+off/50)%2]), 255)
		}
	}
	end := 200 + int((course-b.run[2])*26)
	if end < 700 {
		for y := 58; y < 298; y += 8 {
			p.Fill(end, y, 8, 8, gfx.RGB([2]uint32{0xffffff, 0x40283c}[y/8%2]))
			p.Fill(end+8, y, 8, 8, gfx.RGB([2]uint32{0x40283c, 0xffffff}[y/8%2]))
		}
	}
	for i := range 4 {
		x := 200 + int((b.run[i]-b.run[2])*26)
		if x < -170 {
			x = -170
		}
		y := 58 + i*60
		move := float64(b.t) / 6
		if i == 2 {
			move = b.step / 2.2
		}
		if b.t <= 0 {
			move = 0
		}
		if b.kind == "thuyen" {
			b.boat(g, i, x, y+50, move)
		} else {
			b.swimmer(g, i, x, y+44, move)
		}
	}
}

// swimmer: head and shoulders over the water, the arms coming round behind them, foam in his wake.
func (b *beats) swimmer(g *Game, i, x, y int, move float64) {
	p := &g.P
	s, fl := g.A.Me(world.Right, 0, Bare)
	skin := gfx.RGB(0xffe4c6)
	if i != 2 {
		n := g.A.Row(g.DB.People[b.who[i]])
		s, fl = g.A.Folk(n, world.Right, 0)
		skin = g.A.Skin[n]
	}
	bob := int(2 * math.Sin(move))
	for k := range 5 {
		p.Oval(x-26-k*13, y+4+k%2*3, 9-k, 3, white, uint32(150-k*26))
	}
	for a := range 2 - 2*b2i(b.neat) { // half a turn apart: from behind over the head, and under water back again
		t := float64(a)*math.Pi - move
		hx, hy := 38*math.Cos(t), -44*math.Sin(t)
		if hy > 4 {
			continue
		}
		for r, c := range [2]gfx.Color{gfx.Mix(skin, gfx.RGB(0x40283c), 170), skin} {
			for k := range 13 {
				q := float64(k) / 12
				w := 5 - r + k/11
				p.Oval(x-4+int(hx*q), y-6+bob+int(hy*q), w, w, c, 255)
			}
		}
		if hx > 0 && hy > -16 { // the hand goes in
			p.Oval(x-4+int(hx), y+2, 9, 3, white, 220)
		}
	}
	p.DrawEx(g.A.Twice(crown(s, 23)), x-26, y-42+bob, fl, 255)
	if b.neat { // the arms are full of melon; the player's slips away when he is a little late, and he catches up with it
		dx := 13 + int(3*math.Sin(move))
		if i == 2 && b.last == "Tuột dưa!" && b.lastT > 0 {
			dx += 2 * min(b.lastT, 34-b.lastT)
		}
		p.Draw(g.A.Twice(g.A.S("i/dua_hau")), x+dx, y-24+bob)
		p.Oval(x+dx+3, y-7+bob, 6, 5, gfx.Mix(skin, gfx.RGB(0x40283c), 170), 255)
		p.Oval(x+dx+3, y-7+bob, 5, 4, skin, 255)
	}
	p.Oval(x, y+5, 27, 5, gfx.RGB(0x7cc8f6), 255)
	p.Oval(x, y+7, 27, 5, gfx.RGB([2]uint32{0x4ba2e2, 0x5cb4ee}[b2i(i == 2)]), 255)
}

// boat: a dragon, six people and their oars.
func (b *beats) boat(g *Game, i, x, y int, move float64) {
	p := &g.P
	name := [4]string{"xanh", "tim", "do", "luc"}[i]
	s := g.A.S("h/thuyen." + name)
	bob := int(1.5 * math.Sin(float64(g.T)/17+float64(i)))
	crew := [4][6]string{
		{"long", "chu_luoi", "cua", "song_", "chu_noi", "te"},
		{"yen", "phi", "thien", "nep", "chu_keo", "hoa_si"},
		{"", "buoi", "nhien", "thong", "chu_de", "de_nho"},
		{"kien", "chu_xoan", "tung", "chu_da", "truc", "gu"},
	}[i]
	for k := range 4 {
		p.Oval(x-84-k*16, y-3, 11-k*2, 3, white, uint32(140-k*30))
	}
	for k, id := range crew {
		hx := x + 40 - k*17
		lean := int(3 * math.Sin(move-float64(k)*.1))
		var h gfx.Sprite
		if id == "" {
			q, _ := g.A.Me(world.Right, 0, Hatted)
			h = q.Sub(2, 0, 26, 22)
		} else {
			h = g.A.Head(g.A.Row(g.DB.People[id]), 20)
		}
		p.DrawEx(h, hx-13+lean, y-36+bob, id == "", 255)
	}
	p.Draw(s, x-75, y-37+bob)
	for k := range 5 { // oars
		a := math.Sin(move + .3)
		x0, y0 := x+30-k*17, y-13+bob
		x1, y1 := x0-6-int(9*a), y+6
		n := 20
		for j := range n {
			p.Fill(x0+(x1-x0)*j/n, y0+(y1-y0)*j/n, 2, 2, gfx.RGB(0xf0c890))
		}
		if a > .6 {
			p.Oval(x1, y1, 5, 2, white, 200)
		}
	}
}

// barge is the raft out at sea from which the rockets go up.
func (b *beats) barge(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x141c40))
	for y := range 26 {
		p.Fill(0, y*8, 640, 8, gfx.Mix(gfx.RGB(0x101836), gfx.RGB(0x3c3468), uint32(y*9)))
	}
	for i := range 70 {
		p.Fill(int(hash(i)*640), int(hash(i+90)*180), 1, 1, gfx.RGB([2]uint32{0xfff8d8, 0x9ab0e0}[(g.T/30+i)%7/6]))
	}
	glow := uint32(0)
	for _, s := range b.shots {
		if s.t < 90 {
			burst(p, s)
			glow = max(glow, uint32(max(0, 60-s.t)))
		}
	}
	p.Fill(0, 208, 640, 152, gfx.RGB(0x1c2c58))
	p.Shade(0, 208, 640, 90, gfx.RGB(0xffc878), glow)
	for i := range 70 {
		x := int(hash(i)*700) - 30 + int(8*math.Sin(float64(g.T)/30+float64(i)))
		p.Fill(x, 212+int(hash(i+40)*84), 24, 1, gfx.RGB([2]uint32{0x4468a0, 0xd89c60}[b2i(i%6 == 0)]))
	}
	bob := int(3 * math.Sin(float64(g.T)/26))
	p.Fill(150, 268+bob, 340, 14, gfx.RGB(0x6d3f22))
	p.Fill(150, 268+bob, 340, 3, gfx.RGB(0xb87c48))
	for i, k := range [4]Btn{BLeft, BDown, BUp, BRight} { // four tubes, one for each key
		x := 200 + i*80
		p.Fill(x-9, 238+bob, 18, 31, dark)
		p.Fill(x-7, 239+bob, 14, 30, gfx.RGB([4]uint32{0xc8463c, 0xd89030, 0x3f8a50, 0x3f70b8}[i]))
		p.arrow(k, x, 254+bob, white)
	}
	p.folk(g, "song_", 164, 270+bob, world.Right, 0)
	p.hero(g, 476, 270+bob, world.Left, [2]int{0, 3}[b2i(b.lit > 0)])
	for i := range 24 { // heads along the beach
		s, _ := g.A.Folk(g.A.Row(g.DB.Folk[(i*7+2)%70]), world.Up, 0)
		p.Draw(s.Sub(0, 0, s.W, 26), i*28-12, 336+i%3*3)
	}
}

// burst is one rocket: the way up, then a flower of sparks.
func burst(p *Pen, s shot) {
	c := [6][2]uint32{{0xff6a5a, 0xffd0a0}, {0xffd24d, 0xfff8d8}, {0x7cd0ff, 0xe0f4ff}, {0x8ae07c, 0xe8ffd0}, {0xf48eb0, 0xffe0ec}, {0xc89cff, 0xf0e4ff}}[s.c]
	if s.t < 10 {
		y := 240 - (240-s.y)*s.t/10
		for i := range 8 {
			p.Shade(s.x, y+i*4, 2, 4, gfx.RGB(0xffe9b0), uint32(220-i*26))
		}
		return
	}
	q := float64(s.t-10) / 80
	r := 62 * (1 - math.Pow(1-q, 3))
	a := uint32(255 * (1 - q*q))
	for i := range 26 {
		w := float64(i) / 26 * 2 * math.Pi
		for ring := range 3 {
			d := r * (1 - float64(ring)*.3)
			p.Shade(s.x+int(d*math.Cos(w)), s.y+int(d*.9*math.Sin(w)+q*q*26), 3, 3, gfx.RGB(c[ring%2]), a)
		}
	}
}

// stage is the open theatre in the evening: the player in the light, the band behind him, heads in front.
func (b *beats) stage(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x3a1c34))
	for x := 0; x < 640; x += 16 { // the curtain
		for i := range 16 {
			c := gfx.Mix(gfx.RGB(0xc83c44), gfx.RGB(0x7a1c34), uint32(128+120*math.Sin(float64(i)/16*6.28)))
			p.Fill(x+i, 0, 1, 204, c)
		}
	}
	for x := 0; x < 640; x += 40 {
		p.Oval(x+20, 0, 22, 18, gfx.RGB(0x942f38), 255)
		p.Oval(x+20, -2, 20, 15, gfx.RGB(0xe8a83c), 255)
	}
	p.Fill(0, 200, 640, 60, gfx.RGB(0xc98348))
	for y := 200; y < 260; y += 10 {
		p.Fill(0, y, 640, 1, gfx.RGB(0x985532))
	}
	p.Fill(0, 200, 640, 2, gfx.RGB(0xf0c890))
	p.Oval(320, 238, 90, 16, gfx.RGB(0xffe9a0), 110)
	for i := range 90 { // the cone of light
		p.Shade(320-24-i*3/4, 40+i*2, 48+i*3/2, 2, gfx.RGB(0xfff2c0), 26)
	}
	if n := len(b.sung); n > 0 && b.t > 0 && b.over == 0 { // the line that is being sung
		i := max(0, min(n-1, (b.t-90+eighth)*n/(b.bars*eighth)))
		for k, l := range strings.Split(b.sung[i], " / ") {
			p.Text(g.A.F, l, 320, 26+k*24, gfx.Style{Col: white, Outline: dark, Al: gfx.Center, Big: true})
		}
	}
	p.folk(g, "trong_", 150, 232, world.Right, 0)
	p.Draw(g.A.Twice(g.A.S("v/trong_cai")), 176, 156)
	p.folk(g, "cu_nhi", 486, 232, world.Left, 0)
	p.folk(g, "khue", 420, 240, world.Left, [2]int{0, 1}[g.T/30%2])
	hop := 0
	if b.lit > 0 {
		hop = b.lit / 2
	}
	p.hero(g, 320, 244-hop, world.Down, [2]int{0, 3}[b2i(b.lit > 0)])
	for i := 0; i < 3 && b.lit > 0; i++ {
		n := (g.T/3 + i*9) % 26
		p.Draw(g.A.S("u/b_nhac"), 336+i*10+n, 150-n)
	}
	for i := range 22 { // the front rows
		id := g.DB.Folk[(i*11+5)%70]
		s, _ := g.A.Folk(g.A.Row(id), world.Up, 0)
		x := i*30 - 10 + i%2*4
		y := 268 - int(2*math.Abs(math.Sin(float64(g.T+i*13)/15)))
		p.Draw(s.Sub(0, 0, s.W, 32), x, y-14)
	}
}

func init() {
	for _, k := range []string{"boi", "thuyen", "hat", "phao"} {
		contests[k] = func(g *Game, f *data.Feast, done func(int)) {
			g.Fade(func() { g.Push(newBeats(g, f, done)) })
		}
	}
}
