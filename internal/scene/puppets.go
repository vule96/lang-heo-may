package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"math"
	"strings"
)

// puppets is the game behind the bamboo screen: the old man shows a dance, the player makes the clown dance the same.
type puppets struct {
	arcade
	seq   []Btn
	n     int // moves already shown or repeated
	mine  bool
	wait  int
	pose  Btn
	poseT int
	fault int
	done  int // dances finished
	dip   int // the clown is under water
	play  *data.Theme
}

const dances = 6

func newPuppets(g *Game, f *data.Feast, done func(int)) *puppets {
	q := &puppets{arcade: newArcade(g, f.Rule, "Xem trước, làm theo sau. Phím mũi tên, WASD, hoặc bấm vào bốn nút dưới cùng.", done), play: f.Theme}
	q.next()
	return q
}

// next makes up a longer dance.
func (q *puppets) next() {
	k := arrows{}
	k.fill(q.r, 3+q.done)
	q.seq, q.n, q.mine, q.wait = k.l, 0, false, 46
}

func (q *puppets) strike(g *Game, k Btn) {
	q.pose, q.poseT = k, 24
	g.Snd.Play(fmt.Sprint("not", map[Btn]int{BLeft: 2, BRight: 4, BUp: 6, BDown: 0}[k]))
}

func (q *puppets) Update(g *Game) {
	if !q.tick(g) {
		return
	}
	if q.poseT > 0 {
		if q.poseT--; q.poseT == 0 {
			q.pose = 0
		}
	}
	if q.dip > 0 {
		if q.dip--; q.dip == 0 && q.fault >= 3 {
			q.end(g)
		}
		return
	}
	if q.wait > 0 {
		q.wait--
		return
	}
	if !q.mine {
		if q.n < len(q.seq) {
			q.strike(g, q.seq[q.n])
			q.n++
			q.wait = 32 - 2*min(6, q.done)
			return
		}
		q.mine, q.n = true, 0
		g.Snd.Play("vanh")
		return
	}
	hit := g.Hit & (BLeft | BRight | BUp | BDown)
	if g.In.Click {
		for i, h := range arrowPads(320) {
			if g.In.MX >= h[0] && g.In.MX < h[0]+34 && g.In.MY >= h[1] {
				hit = ways[i]
			}
		}
	}
	if hit == 0 {
		return
	}
	if hit != q.seq[q.n] {
		q.fault++
		q.dip = 70
		g.Snd.Play("tum")
		q.n, q.mine, q.wait = 0, false, 30 // he shows it once more
		return
	}
	q.strike(g, hit)
	if q.n++; q.n < len(q.seq) {
		return
	}
	q.wait = 30
	q.done++
	g.Snd.Play("vo_tay")
	if q.done == dances {
		q.end(g)
		return
	}
	q.next()
}

func (q *puppets) end(g *Game) {
	rank := 4
	switch {
	case q.done >= dances:
		rank = 1
	case q.done >= 3:
		rank = 2
	}
	q.finish(g, rank, fmt.Sprintf("Chú Tễu múa trọn %d điệu, úp mặt xuống nước %d lần.", q.done, q.fault))
}

func (q *puppets) help(g *Game) Btn {
	if q.over > 0 {
		return q.leave(g)
	}
	if q.mine && q.wait == 0 && q.dip == 0 && g.T%16 == 0 {
		return q.seq[q.n]
	}
	return 0
}

func (q *puppets) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x1c2450))
	for x := 0; x < 640; x += 8 { // the bamboo screen
		c := [3]uint32{0xc8963c, 0xdcae54, 0xb8842c}[x/8%3]
		p.Fill(x, 40, 8, 130, gfx.RGB(c))
		p.Fill(x, 40, 1, 130, gfx.RGB(0x8a5a1c))
	}
	for _, y := range [3]int{70, 110, 150} {
		p.Fill(0, y, 640, 3, gfx.RGB(0x8a3c2c))
	}
	for y := range 40 { // the roof of the pavilion
		p.Fill(60-y, y, 520+2*y, 1, gfx.RGB([2]uint32{0xc84c3c, 0xa83c34}[y/6%2]))
	}
	p.Fill(18, 40, 604, 4, gfx.RGB(0x6d2a24))
	for _, x := range [4]int{40, 210, 420, 590} {
		p.Fill(x-7, 40, 14, 132, gfx.RGB(0x942f38))
		p.Fill(x-5, 40, 4, 132, gfx.RGB(0xd8605c))
	}
	for i := range 5 {
		x := 90 + i*115
		p.Fill(x, 44, 1, 10, dark)
		p.Oval(x, 62, 10, 10, gfx.RGB(0x7a1c34), 255)
		p.Oval(x, 62, 8, 9, gfx.RGB([5]uint32{0xee4e40, 0xffd24d, 0x58ac64, 0x4f8ed0, 0xf48eb0}[i]), 255)
	}
	p.Fill(0, 170, 640, 190, gfx.RGB(0x2c5c8c)) // water in the evening
	for i := range 60 {
		x := int(hash(i)*680) + int(10*math.Sin(float64(g.T)/40+float64(i)))
		p.Fill(x-20, 176+int(hash(i+70)*120), 22, 1, gfx.RGB([2]uint32{0x5c94c4, 0xf0b060}[b2i(i%5 == 0)]))
	}
	rx := 640 - g.T%1000 // the dragon swims by
	pic := "h/rong"
	if q.play != nil && q.play.Pic != "" {
		pic = q.play.Pic
	}
	if s := g.A.Twice(g.A.S(pic)); rx > -200 && q.t > 0 {
		p.DrawEx(s, rx, 202-s.H+int(5*math.Sin(float64(g.T)/16)), pic == "h/rong", 255)
		for i := range 8 {
			t := (g.T/2 + i*5) % 40
			p.Oval(rx-t, 186+t*t/40-t/2, 2, 2, gfx.RGB(0xc4ecff), 200)
		}
	}
	n := map[Btn]string{BLeft: "trai", BRight: "phai", BUp: "len", BDown: "xuong"}[q.pose]
	if n == "" {
		n = "dung"
	}
	s := g.A.Twice(g.A.S("h/teu." + n))
	y := 104 + int(3*math.Sin(float64(g.T)/18))
	if q.dip > 0 {
		y += int(110 * math.Sin(float64(q.dip)/70*math.Pi))
	}
	if cut := 262 - y; cut > 4 { // only what is over the water
		p.Draw(s.Sub(0, 0, s.W, min(s.H, cut)), 320-s.W/2, y)
	}
	p.Oval(320, 262, 50, 7, gfx.RGB(0x7cb4dc), 255)
	p.Oval(320, 264, 50, 6, gfx.RGB(0x2c5c8c), 255)
	if q.t > 0 && q.over == 0 {
		w := "Ông Rối múa mẫu"
		if q.mine {
			w = "Tới lượt mình"
		}
		p.BigLeaf(320, 6, w)
		for i := range q.seq {
			x := 320 - len(q.seq)*13 + i*26
			on := q.mine && i < q.n
			p.Oval(x+13, 292, 10, 10, dark, 255)
			p.Oval(x+13, 292, 8, 8, map[bool]gfx.Color{true: gold, false: gfx.RGB(0x5a5478)}[on || !q.mine && i < q.n], 255)
			if on {
				p.arrow(q.seq[i], x+13, 292, ink)
			}
		}
		if q.mine {
			p.pads(g)
		}
		if q.play != nil && q.done < len(q.play.Verses) { // what the old man sings behind the screen
			l := strings.Split(q.play.Verses[q.done], " / ")
			w := 0
			for _, s := range l {
				w = max(w, g.A.F.Width(s))
			}
			p.Plate(12, 206, w+24, 14+15*len(l), plateRim, fill, plateDk)
			for i, s := range l {
				p.T(s, 24, 214+i*15, ink)
			}
		}
		for i := range 3 { // three times under water and the show is over
			p.DrawEx(g.A.S("u/i_roi"), 14+i*20, 336, false, map[bool]uint32{true: 70, false: 255}[i < q.fault])
		}
		p.Text(g.A.F, fmt.Sprintf("Điệu %d trên %d", min(dances, q.done+1), dances), 626, 340, gfx.Style{Col: white, Outline: dark, Al: gfx.Right})
	}
	q.frame(g)
}

func init() {
	contests["roi"] = func(g *Game, f *data.Feast, done func(int)) {
		g.Fade(func() { g.Push(newPuppets(g, f, done)) })
	}
	contests["do"] = riddles
}

// riddles are asked under the lanterns, five in a row. The first answer in the file is the right one; they are shuffled.
func riddles(g *Game, f *data.Feast, done func(int)) {
	s := g.S
	l := g.DB.Riddles
	r := s.Rand()
	switch {
	case f.Knobs["bo"] == "nguoi":
		l = g.aboutPeople(r)
	case f.Knobs["bo"] == "chuyen":
		l = g.aboutTheYear(r)
	case f.Knobs["bo"] == "gia":
		l = g.aboutPrices(r)
	case f.Knob("nguoc", 0) > 0:
		l = backwards(l, r)
	}
	order := r.Perm(len(l))
	p := g.DB.People[f.Host]
	good := 0
	var ask func(k int)
	ask = func(k int) {
		if k == 5 {
			rank := 4
			switch {
			case good == 5:
				rank = 1
			case good >= 3:
				rank = 2
			}
			g.Tell(fmt.Sprintf("Đáp trúng %d trên 5 câu.", good), func() { done(rank) })
			return
		}
		q := l[order[k]]
		at := r.Perm(len(q.Answers))
		picks := make([]string, len(at))
		for i, a := range at {
			picks[i] = q.Answers[a]
		}
		g.Ask(p, "", fmt.Sprintf("Câu %d. %s", k+1, q.Text), picks, func(i int) {
			if at[i] == 0 {
				good++
				g.Snd.Play("dong_y")
				g.Say(p, "vui", g.pickText("*do_dung"), func() { ask(k + 1) })
				return
			}
			g.Snd.Play("sai")
			g.Say(p, "", g.pickText("*do_sai")+" Đáp án là: "+data.Lower(q.Answers[0])+".", func() { ask(k + 1) })
		})
	}
	ask(0)
}
