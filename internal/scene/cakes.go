package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
)

// wrapping is the first contest of the year: as many square cakes as possible, layer by layer.
// Knobs: lop=4 layers to a cake; nho = the row is covered after a look; chung=88 steps of one huge cake for the whole village.
type wrapping struct {
	arcade
	keys arrows
	at   int // layers done on this cake
	made int
	hers float64 // what the old lady has wrapped
	pace float64
	pop  int // frames of joy over a finished cake
	l    []layer
	huge int  // steps the huge cake takes, 0 = small ones
	mind bool // from memory
	look int  // frames the row can still be seen
}

type layer struct{ pic, name string }

var layers = []layer{{"la", "Trải lá"}, {"gao", "Đổ gạo nếp"}, {"dau", "Rải đậu"}, {"thit", "Đặt thịt"}, {"dau", "Rải đậu"}, {"gao", "Phủ gạo"}, {"goi", "Gấp lá"}, {"lat", "Buộc lạt"}}

const wrapTime = 45 * 60

func newWrapping(g *Game, f *data.Feast, done func(int)) *wrapping {
	w := &wrapping{arcade: newArcade(g, f.Rule, "Phím mũi tên, WASD, hoặc bấm vào bốn nút dưới cùng.", done)}
	w.pace = (7.4 + .9*float64(min(4, g.S.Year()-1))) / wrapTime
	w.l, w.huge, w.mind = layers, int(f.Knob("chung", 0)), f.Knob("nho", 0) > 0
	if f.Knob("lop", 8) == 4 {
		w.l = []layer{layers[0], layers[1], layers[6], layers[7]}
		w.pace *= 1.9
	}
	if w.mind {
		w.pace *= .7
	}
	if w.huge > 0 { // the hands of the others
		w.pace = .3 * float64(w.huge) / wrapTime
	}
	w.next()
	return w
}

// next lays out the leaves for another cake.
func (w *wrapping) next() {
	w.at, w.look = 0, 130
	w.keys.l = w.keys.l[:0]
	w.keys.fill(w.r, len(w.l))
}

func (w *wrapping) Update(g *Game) {
	if !w.tick(g) {
		return
	}
	if w.pop > 0 {
		w.pop--
	}
	w.hers += w.pace * (1 + .35*float64(w.t%240-120)/120)
	w.look--
	switch w.keys.press(g) {
	case 1:
		if w.huge > 0 {
			w.made++
		}
		if w.at++; w.at == len(w.l) {
			w.pop = 26
			w.made += b2i(w.huge == 0)
			w.next()
			g.Snd.Play("dong_y")
			return
		}
		g.Snd.Play("la_goi")
	case -1:
		w.look = 80
		g.Snd.Play("sai")
	}
	if w.huge > 0 {
		switch full := w.made + int(w.hers); {
		case full >= w.huge:
			w.finish(g, 1, fmt.Sprintf("Bánh đầy rồi! Một mình mình đã làm %d việc.", w.made))
		case w.t >= wrapTime:
			w.finish(g, 4-2*b2i(full*10 >= w.huge*8), fmt.Sprintf("Nước sôi rồi mà bánh mới đầy %d phần trăm.", full*100/w.huge))
		}
		return
	}
	if w.t < wrapTime {
		return
	}
	h := int(w.hers)
	rank := 4
	switch {
	case w.made > h:
		rank = 1
	case w.made >= h-2:
		rank = 2
	}
	w.finish(g, rank, fmt.Sprintf("Mình gói được %d cái, bà Hòa gói được %d cái.", w.made, h))
}

// slow is a steady hand of three keys a second, for the bot.
func (q *arrows) slow(g *Game) Btn {
	if g.T%20 == 0 && len(q.l) > 0 && q.bad == 0 {
		return q.l[0]
	}
	return 0
}

func (w *wrapping) help(g *Game) Btn { return w.leave(g) | w.keys.slow(g) }

func (w *wrapping) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x9a5f38))
	for x := 0; x < 640; x += 64 { // the mat under everything
		for y := 0; y < 360; y += 40 {
			p.Fill(x, y, 64, 40, gfx.RGB([2]uint32{0xe2b878, 0xd8aa68}[(x/64+y/40)%2]))
			for i := 3; i < 40; i += 5 {
				p.Fill(x, y+i, 64, 1, gfx.RGB(0xc89a5c))
			}
		}
	}
	p.Fill(0, 0, 640, 8, gfx.RGB(0xc8463c))
	p.Fill(0, 8, 640, 2, gfx.RGB(0xffd24d))
	p.folk(g, "ba_hoa", 540, 176, world.Down, [2]int{0, 1}[g.T/14%2*b2i(w.t > 0 && w.over == 0)])
	p.hero(g, 100, 176, world.Down, [2]int{0, 3}[b2i(w.keys.good > 0)])
	pile := func(x, n int) { // finished cakes
		for i := range min(n, 24) {
			s := g.A.S("i/banh_chung")
			p.Draw(g.A.Twice(s), x+i%4*30-60, 246-i/4*16)
		}
	}
	if w.huge == 0 {
		pile(100, w.made)
		pile(540, int(w.hers))
	} else { // everybody has a hand in it
		for i, id := range [4]string{"ong_thuan", "chu_noi", "nep", "kien"} {
			p.folk(g, id, [4]int{176, 464, 206, 434}[i], [4]int{150, 150, 268, 268}[i], [2]world.Dir{world.Right, world.Left}[i%2], [2]int{0, 1}[(g.T/16+i)%2*b2i(w.t > 0 && w.over == 0)])
		}
	}
	// the cake in the making, three times its size
	const cx, cy = 320, 176
	p.Oval(cx, cy+62, 84, 14, night, 60)
	p.Oval(cx, cy, 92, 82, gfx.RGB(0x8a5a2c), 255)
	p.Oval(cx, cy-2, 88, 78, gfx.RGB(0xf0c890), 255)
	n, up := w.at, 0
	if w.pop > 0 {
		n, up = len(w.l), w.pop/2
	}
	full := 0
	if w.huge > 0 { // it grows as a whole
		full = min(w.huge, w.made+int(w.hers))
		n, up = full*len(w.l)/w.huge, 0
	}
	for i, q := range w.l[:n] {
		s := g.A.Big("banh3."+q.pic, g.A.S("h/banh."+q.pic))
		p.Draw(s, cx-s.W/2, cy-s.H/2-i*2-up)
	}
	if w.t > 0 && w.over == 0 {
		p.TC(w.l[w.at].name, 320, 272, ink)
		if w.mind && w.look <= 0 {
			w.keys.veil(p, 320-len(w.keys.l)*16, 284)
		} else {
			w.keys.row(p, 320-len(w.keys.l)*16, 284, 8)
		}
		p.pads(g)
	}
	p.Plate(38, 22, 124, 34, plateRim, fill, plateDk)
	p.Large(fmt.Sprint(w.made), 52, 30, ink, shd, gfx.Left)
	p.T(map[bool]string{true: "việc của mình", false: "cái của mình"}[w.huge > 0], 84, 36, sub)
	p.Plate(478, 22, 124, 34, plateRim, fill, plateDk)
	if w.huge > 0 {
		p.Large(fmt.Sprintf("%d%%", full*100/w.huge), 492, 30, ink, shd, gfx.Left)
		p.TR("đầy bánh", 594, 36, sub)
	} else {
		p.Large(fmt.Sprint(int(w.hers)), 492, 30, ink, shd, gfx.Left)
		p.T("cái của bà Hòa", 520, 36, sub)
	}
	left := max(0, wrapTime-max(0, w.t))
	p.Fill(200, 30, 240, 10, dark)
	p.Fill(202, 32, 236*left/wrapTime, 6, gfx.RGB(0x58c84c))
	w.frame(g)
}

// planting is the race through the wet field: four rows, a seedling for every right key.
// Knobs: lui = backwards, every arrow means its opposite; ho = two at once on the beat of the drum; vit = ducks pull out what
// has just been planted when he dawdles.
type planting struct {
	arcade
	keys arrows
	at   [4]float64 // seedlings in every row, the player's is the third
	v    [4]float64
	who  [4]string
	home int // how many have finished
	bent int
	back bool
	sung bool
	duck bool
	idle int // frames since his last seedling
	on   int // frames of joy over one on the beat
}

const drum = 40 // frames from beat to beat

const rowLen = 46

func newPlanting(g *Game, f *data.Feast, done func(int)) *planting {
	q := &planting{arcade: newArcade(g, f.Rule, "Phím mũi tên, WASD, hoặc bấm vào bốn nút dưới cùng.", done)}
	q.who = [4]string{"buoi", "truc", "", "co_hong"}
	y := float64(min(4, g.S.Year()-1))
	q.v = [4]float64{(1.62 + .09*y) / 60, (1.42 + .08*y) / 60, 0, (1.5 + .08*y) / 60}
	q.keys.fill(q.r, 12)
	q.back, q.sung, q.duck = f.Knob("lui", 0) > 0, f.Knob("ho", 0) > 0, f.Knob("vit", 0) > 0
	q.keys.turned = q.back
	if q.sung { // the others keep time as well
		for i := range q.v {
			q.v[i] *= 1.35
		}
	}
	return q
}

func (q *planting) Update(g *Game) {
	if !q.tick(g) {
		return
	}
	for i := range q.at {
		if i == 2 || q.at[i] >= rowLen {
			continue
		}
		q.at[i] += q.v[i] * (.75 + .5*hash(q.t/50*7+i*31))
		if q.at[i] >= rowLen {
			q.home++
		}
	}
	q.bent, q.on = max(0, q.bent-1), max(0, q.on-1)
	if q.sung && q.t%drum == 0 {
		g.Snd.Play("trong")
	}
	if q.idle++; q.duck && q.idle > 70 && q.idle%45 == 0 && q.at[2] > 0 {
		q.at[2]--
		g.Snd.Play("cap_cap")
	}
	switch q.keys.press(g) {
	case 1:
		q.at[2]++
		if b := q.t % drum; q.sung && (b < 8 || b > drum-7) {
			q.at[2] = min(rowLen, q.at[2]+1)
			q.on = 20
		}
		q.bent, q.idle = 7, 0
		q.keys.fill(q.r, 12)
		g.Snd.Play("gieo")
	case -1:
		g.Snd.Play("sai")
	}
	if q.at[2] >= rowLen {
		q.finish(g, q.home+1, [4]string{"Thẳng hàng, thẳng lối, về trước tất cả!", "Chỉ thua đúng một người, mà lưng còn chưa mỏi.", "Hạng ba, mà hàng mạ xanh đều.", "Người ta đã lên bờ ngồi ăn cơm nắm rồi."}[q.home])
	} else if q.home == 3 && q.t > 60*45 {
		q.finish(g, 4, "Người ta đã lên bờ ngồi ăn cơm nắm rồi.")
	}
}

func (q *planting) help(g *Game) Btn { return q.leave(g) | q.keys.slow(g) }

func (q *planting) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x9adcf8))
	for y := range 12 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(0x9adcf8), gfx.RGB(0xe6f8f4), uint32(y*21)))
	}
	for x := range 320 {
		h := 52 + int(8*hash(x/14)) - x%14/3
		p.Fill(x*2, h, 2, 30, gfx.RGB(0x7cc85c))
	}
	p.Fill(0, 72, 640, 10, gfx.RGB(0xb8834c))
	p.Fill(0, 72, 640, 2, gfx.RGB(0xdcae74))
	for i := range 4 {
		y := 82 + i*58
		p.Fill(0, y, 640, 58, gfx.RGB([2]uint32{0x8ccfd8, 0x82c6d2}[i%2]))
		for k := range 14 {
			x := int(hash(k+i*50)*640) + g.T/9%40
			p.Fill(x, y+10+int(hash(k*3+i)*40), 16, 1, gfx.RGB(0xc4ecf0))
		}
		if i == 2 {
			p.Fill(0, y, 640, 2, gold)
			p.Fill(0, y+56, 640, 2, gold)
		}
		for k := range int(q.at[i]) { // what has been planted
			x := 40 + k*12
			p.Fill(x, y+34, 2, 12, gfx.RGB(0x4a9a44))
			p.Fill(x-3, y+36, 2, 9, gfx.RGB(0x7cc84c))
			p.Fill(x+3, y+35, 2, 10, gfx.RGB(0x62b848))
			p.Fill(x-4, y+46, 10, 1, gfx.RGB(0x5a9cac))
		}
		x := 52 + int(q.at[i]*12)
		step := [2]int{0, 1}[int(q.at[i])%2]
		d := map[bool]world.Dir{false: world.Right, true: world.Left}[q.back]
		if i == 2 {
			pose := step
			if q.bent > 0 {
				pose = 4
			}
			if p.hero(g, x, y+48, d, pose); q.on > 0 {
				p.Large("+2", x, y-36-(20-q.on)/2, gold, ink, gfx.Center)
			}
			if q.duck { // it comes nearer the longer he waits
				s := g.A.Twice(g.A.S("a/vit.trang.trai" + [2]string{"0", "1"}[g.T/12%2]))
				p.DrawEx(s, max(30, x-60-max(0, 170-q.idle*2)), y+52-s.H+g.T/18%2, true, 255)
			}
		} else {
			p.folk(g, q.who[i], x, y+48, d, step*b2i(q.t > 0 && q.at[i] < rowLen))
		}
	}
	if q.sung { // she sings on the bank, and the drum shows the beat
		b := q.t % drum
		p.folk(g, "ba_dong", 590, 78, world.Down, b2i(b < 10))
		s := g.A.S("v/trong_cai")
		p.Draw(s, 520, 78-s.H-map[bool]int{true: 3}[b < 8])
		if b < 8 && q.t > 0 {
			p.Oval(520+s.W/2, 60, 26+b*2, 18+b, white, uint32(120-b*14))
		}
	}
	p.Fill(40+rowLen*12, 82, 4, 232, gfx.RGB(0xc8463c))
	p.Fill(0, 314, 640, 46, gfx.RGB(0xb8834c))
	p.Fill(0, 314, 640, 2, gfx.RGB(0xdcae74))
	if q.t > 0 && q.over == 0 {
		q.keys.row(p, 330, 20, 9)
		p.pads(g)
	}
	q.frame(g)
}

func init() {
	contests["banh"] = func(g *Game, f *data.Feast, done func(int)) {
		g.Fade(func() { g.Push(newWrapping(g, f, done)) })
	}
	contests["cay"] = func(g *Game, f *data.Feast, done func(int)) {
		g.Fade(func() { g.Push(newPlanting(g, f, done)) })
	}
}
