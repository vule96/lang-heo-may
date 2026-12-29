package scene

import (
	"fmt"
	"heomay/internal/gfx"
	"math"
)

// Colours of the boards, taken from art/lib_src/e_ui.py.
var (
	ink    = gfx.RGB(0x4a2c42)
	sub    = gfx.RGB(0x93705e)
	shd    = gfx.RGB(0xecd8ae)
	red    = gfx.RGB(0xd23c3c)
	green  = gfx.RGB(0x2f8f4a)
	fill   = gfx.RGB(0xfff8e2)
	white  = gfx.RGB(0xffffff)
	dark   = gfx.RGB(0x40283c)
	night  = gfx.RGB(0x2a2048)
	leafDk = gfx.RGB(0x1c5438)
	line   = gfx.RGB(0xe6d2a2)
	edge   = gfx.RGB(0xd3b27e)
	paper  = gfx.RGB(0xfffdf2)
	gold   = gfx.RGB(0xffe48a)
)

// Pen draws interface parts on the 640x360 board.
type Pen struct {
	*gfx.Image
	A      *Art
	boards [][4]int // those of the screen that has been drawn last,
	caps   []keyCap // and the keys it names
	skip   int      // where the words that skip a scene begin in the upper right corner, 0 = there is no scene
}

// keyCap is the picture of a key together with the word after it: a click there is as good as the key.
type keyCap struct {
	x, y, w int
	name    string
}

func (p *Pen) T(s string, x, y int, c gfx.Color) int {
	if n := len(p.caps) - 1; n >= 0 {
		if k := &p.caps[n]; abs(y-k.y) < 5 && x >= k.x+k.w && x < k.x+k.w+9 {
			k.w = x + p.A.F.Width(s) - k.x
		}
	}
	return p.Text(p.A.F, s, x, y, gfx.Style{Col: c, Shadow: shd})
}
func (p *Pen) TR(s string, x, y int, c gfx.Color) int {
	return p.Text(p.A.F, s, x, y, gfx.Style{Col: c, Shadow: shd, Al: gfx.Right})
}
func (p *Pen) TC(s string, x, y int, c gfx.Color) int {
	return p.Text(p.A.F, s, x, y, gfx.Style{Col: c, Shadow: shd, Al: gfx.Center})
}

// Flat text has no shadow: for coloured plates.
func (p *Pen) Flat(s string, x, y int, c gfx.Color, al gfx.Align) int {
	return p.Text(p.A.F, s, x, y, gfx.Style{Col: c, Al: al})
}
func (p *Pen) Large(s string, x, y int, c, sh gfx.Color, al gfx.Align) int {
	return p.Text(p.A.F, s, x, y, gfx.Style{Col: c, Shadow: sh, Al: al, Big: true})
}

func (a *Art) keep(k string, f func() *gfx.Image) *gfx.Image {
	m := a.made[k]
	if m == nil {
		m = f()
		a.made[k] = m
	}
	return m
}

// cane is a bamboo stick n pixels long and 7 thick, joints included.
func (a *Art) cane(n, seed int, upright bool) *gfx.Image {
	return a.keep(fmt.Sprint("cane", n, seed, upright), func() *gfx.Image {
		D, w, l, g, G, J, c, C := gfx.RGB(0x1f5a3c), gfx.RGB(0xf6ffc4), gfx.RGB(0xd6f486), gfx.RGB(0xa0dc58), gfx.RGB(0x6abc4c), gfx.RGB(0x3f8f42), gfx.RGB(0xf4e6a6), gfx.RGB(0xcaa866)
		m := gfx.New(n, 7)
		for y, q := range []gfx.Color{0, D, l, g, G, D} {
			if q != 0 {
				m.Fill(0, y, n, 1, q)
			}
		}
		for _, x := range [2]int{0, n - 1} {
			m.Fill(x, 1, 1, 5, D)
		}
		for _, x := range [2]int{1, n - 2} {
			m.Fill(x, 2, 1, 2, c)
			m.Set(x, 4, C)
		}
		m.Fill(2, 2, 1, 3, D)
		m.Fill(n-3, 2, 1, 3, D)
		for x := 16 + seed*7%11; x < n-12; x += 27 {
			m.Fill(x-1, 0, 3, 1, D)
			m.Fill(x-1, 6, 3, 1, D)
			m.Fill(x-1, 1, 3, 1, l)
			m.Fill(x-1, 5, 3, 1, G)
			m.Fill(x, 1, 1, 5, J)
			m.Fill(x+1, 2, 1, 2, w)
		}
		if !upright {
			return m
		}
		t := gfx.New(7, n)
		for y := 0; y < 7; y++ {
			for x := 0; x < n; x++ {
				t.Pix[x*7+y] = m.Pix[y*n+x]
			}
		}
		return t
	})
}

// Board is the bamboo-framed panel.
func (p *Pen) Board(x, y, w, h int) {
	p.boards = append(p.boards, [4]int{x, y, w, h})
	p.Shade(x+3, y+4, w, h, night, 97)
	p.Fill(x+4, y+4, w-8, h-8, fill)
	p.Fill(x+5, y+5, w-10, 1, shd)
	p.Fill(x+5, y+5, 1, h-10, shd)
	p.Draw(p.A.cane(h+6, 1, true).Whole(), x-1, y-3)
	p.Draw(p.A.cane(h+6, 4, true).Whole(), x+w-6, y-3)
	p.Draw(p.A.cane(w+6, 2, false).Whole(), x-3, y-1)
	p.Draw(p.A.cane(w+6, 5, false).Whole(), x-3, y+h-6)
	rope := p.A.keep("rope", func() *gfx.Image {
		m := gfx.New(7, 7)
		for j := 0; j < 7; j++ {
			for i := 0; i < 7; i++ {
				switch {
				case (i == 0 || i == 6) && (j == 0 || j == 6):
				case i == 0 || j == 0 || i == 6 || j == 6:
					m.Set(i, j, gfx.RGB(0x6b4632))
				case (i+j)%2 == 0:
					m.Set(i, j, gfx.RGB(0xf4d79c))
				default:
					m.Set(i, j, gfx.RGB(0xc99656))
				}
			}
		}
		return m
	})
	for _, a := range [2]int{x - 1, x + w - 6} {
		for _, b := range [2]int{y - 1, y + h - 6} {
			p.Draw(rope.Whole(), a, b)
		}
	}
}

// leaf is a strip of banana leaf for a title, half-height hh.
func (a *Art) leaf(w, h int) *gfx.Image {
	return a.keep(fmt.Sprint("leaf", w, h), func() *gfx.Image {
		m := gfx.New(w+2, h+2)
		big := h > 20
		mid, half, l0, l1, r0, r1, tip, vein := 8., 7.6, 3., 8., 2., 10., 3, 7
		if big {
			mid, half, l0, l1, r0, r1, tip, vein = 13, 12.6, 5, 14, 3, 17, 5, 9
		}
		in := func(x, y int) bool {
			if x < tip || y < 0 || x >= w || y >= h {
				return false
			}
			k := math.Min(1, math.Min(math.Pow(math.Max(float64(x)-l0, 0)/l1, .6), math.Pow(math.Max(float64(w)-r0-float64(x), 0)/r1, .6)))
			return math.Abs(float64(y)-mid) <= half*k
		}
		md := int(mid) + 1
		for y := -1; y <= h; y++ {
			for x := -1; x <= w; x++ {
				X, Y := x+1, y+1
				if !in(x, y) {
					if in(x-1, y) || in(x+1, y) || in(x, y-1) || in(x, y+1) {
						m.Set(X, Y, leafDk)
					}
					continue
				}
				c := gfx.RGB(0x3c9848)
				if Y < md {
					c = gfx.RGB(0x54b04c)
				}
				if big && Y < 5 {
					c = gfx.RGB(0x74c85c)
				}
				d, k := Y-md, 1.
				if d < 0 {
					d = -d
				}
				ends := 14
				if big {
					k, ends = .9, 23
				}
				if (X+int(float64(d)*k))%vein == 0 && (X < ends+1 || X > w-ends) {
					c = gfx.RGB(0x2a7a42)
				}
				if Y == md && (X < ends-1 || X > w-ends+1) {
					c = gfx.RGB(0xd6f486)
				}
				m.Set(X, Y, c)
			}
		}
		m.Fill(0, md, tip+1, 1, leafDk)
		if big {
			m.Fill(0, md+1, tip+1, 1, leafDk)
		}
		return m
	})
}

// Leaf writes a small title centred at cx.
func (p *Pen) Leaf(cx, y int, s string) {
	w := p.A.F.Width(s) + 34
	x := cx - w/2
	m := p.A.leaf(w, 17)
	p.DrawTint(m.Whole(), x, y+1, night, 90)
	p.Draw(m.Whole(), x-1, y-1)
	p.Text(p.A.F, s, cx+1, y+5, gfx.Style{Col: white, Shadow: leafDk, Al: gfx.Center})
}

// BigLeaf writes a large title centred at cx.
func (p *Pen) BigLeaf(cx, y int, s string) {
	w := p.A.F.Width(s)*2 + 58
	x := cx - w/2
	m := p.A.leaf(w, 27)
	p.DrawTint(m.Whole(), x, y+2, night, 90)
	p.Draw(m.Whole(), x-1, y-1)
	p.Large(s, cx+1, y+7, white, leafDk, gfx.Center)
}

// Plate is the small rounded board used while playing.
func (p *Pen) Plate(x, y, w, h int, rim, face, dk gfx.Color) {
	corner := func(i, j int) int { // how deep a corner pixel is cut
		a, b := min(i, w-1-i), min(j, h-1-j)
		return a + b
	}
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			d := min(i, w-1-i, j, h-1-j)
			c := corner(i, j)
			if c < 2 {
				continue
			}
			q := face
			switch {
			case d == 0 || c == 2:
				q = dk
			case d < 3:
				q = rim
				if (j == 1 || i == 1) && c > 4 && i < w-3 && j < h-3 {
					q = white
					if rim == plateRim {
						q = gfx.RGB(0xd6f486)
					}
				}
			case d == 3 && c == 6:
				q = rim
			}
			p.Set(x+i, y+j, q)
		}
	}
}

var plateRim, plateDk = gfx.RGB(0x6abc4c), gfx.RGB(0x1f5a3c)

func (p *Pen) Green(x, y, w, h int) {
	p.Shade(x+2, y+3, w-2, h-1, night, 86)
	p.Plate(x, y, w, h, plateRim, fill, plateDk)
}

// Slot is one square of a bag. tint 0 = plain.
func (p *Pen) Slot(x, y, n int, sel, empty bool, tint gfx.Color) {
	f, e, hi := gfx.RGB(0xf3e2b8), edge, gfx.RGB(0xe3cc98)
	if empty {
		f = gfx.RGB(0xefdcb0)
	}
	if tint != 0 {
		f = tint
	}
	if sel {
		f, e, hi = gold, gfx.RGB(0xe0862e), gfx.RGB(0xfff2bc)
	}
	p.Fill(x+1, y, n-2, n, e)
	p.Fill(x, y+1, n, n-2, e)
	p.Fill(x+1, y+1, n-2, n-2, f)
	p.Fill(x+1, y+1, n-2, 1, hi)
	p.Fill(x+1, y+1, 1, n-2, hi)
	if sel {
		p.Frame(x-1, y-1, n+2, n+2, gfx.RGB(0xa34a24))
	}
}

// Mid draws a sprite in the middle of a square.
func (p *Pen) Mid(s gfx.Sprite, x, y, n int) { p.Draw(s, x+(n-s.W)/2, y+(n-s.H+1)/2) }

// Num is the dark tab with a quantity, right edge at x.
func (p *Pen) Num(x, y int, n int) {
	t := fmt.Sprint(n)
	w := p.A.F.Width(t) + 4
	p.Fill(x-w, y, w, 11, dark)
	p.Text(p.A.F, t, x-2, y+2, gfx.Style{Col: white, Al: gfx.Right})
}

// Star marks quality in the corner of a slot.
func (p *Pen) Star(x, y, q int) {
	if q == 0 {
		return
	}
	c := [4]gfx.Color{0, gfx.RGB(0xc8dcec), gfx.RGB(0xffd24d), gfx.RGB(0xff8a3c)}[q]
	p.Fill(x-1, y, 7, 5, dark)
	p.Fill(x, y-1, 5, 7, dark)
	for i, r := range [5]string{"..#..", "#####", ".###.", ".###.", "#...#"} {
		for j := range r {
			if r[j] == '#' {
				p.Set(x+j, y+i, c)
			}
		}
	}
}

// Key draws a key cap and returns its width.
func (p *Pen) Key(x, y int, t string) int {
	w := p.A.F.Width(t) + 5
	p.caps = append(p.caps, keyCap{x, y, w, t})
	p.Fill(x, y, w, 11, dark)
	p.Fill(x+1, y+1, w-2, 7, white)
	p.Fill(x+1, y+8, w-2, 2, gfx.RGB(0xb8b4c0))
	p.Flat(t, x+3, y+1, dark, gfx.Left)
	return w
}

// Cross is the mark that closes a sheet with the mouse; x, y is its middle.
func (p *Pen) Cross(x, y int, on bool) {
	rim, face := gfx.RGB(0x8f2f38), gfx.RGB(0xe05a4c)
	if on {
		face = gfx.RGB(0xff8a6c)
	}
	p.Shade(x-5, y-4, 13, 13, night, 86)
	for i, w := range [13]int{7, 9, 11, 13, 13, 13, 13, 13, 13, 13, 11, 9, 7} {
		p.Fill(x-w/2, y-6+i, w, 1, rim)
		if w > 7 && i > 0 && i < 12 {
			p.Fill(x-w/2+1, y-6+i, w-2, 1, face)
		}
	}
	for i := -2; i <= 2; i++ {
		p.Fill(x+i, y+i, 1, 1, white)
		p.Fill(x+i, y-i, 1, 1, white)
	}
}

// Button is a plain clickable label.
func (p *Pen) Button(x, y, w, h int, s string, on bool) {
	e, f := edge, paper
	if on {
		e, f = gfx.RGB(0xe0862e), gold
	}
	p.Fill(x, y, w, h, e)
	p.Fill(x+1, y+1, w-2, h-2, f)
	p.Flat(s, x+w/2, y+(h-7)/2, ink, gfx.Center)
}

// RedButton is the big button that does the thing.
func (p *Pen) RedButton(x, y, w, h int, s string) {
	p.Shade(x+1, y+4, w, h, night, 76)
	p.Fill(x, y, w, h, gfx.RGB(0x8f2f38))
	p.Fill(x+1, y+1, w-2, h-2, gfx.RGB(0xee4e40))
	p.Fill(x+1, y+1, w-2, 2, gfx.RGB(0xff9a80))
	p.Fill(x+1, y+h-6, w-2, 5, gfx.RGB(0xc23a3c))
	p.Text(p.A.F, s, x+w/2, y+(h-9)/2, gfx.Style{Col: white, Shadow: gfx.RGB(0x8f2f38), Al: gfx.Center})
}

// Tab is one of the ears over a list; it returns its width.
func (p *Pen) Tab(x, y int, s string, on bool) int {
	w := p.A.F.Width(s) + 16
	e, f, c, sd := edge, gfx.RGB(0xefdcb0), sub, gfx.Color(0)
	if on {
		e, f, c, sd = gfx.RGB(0x4a9a44), gfx.RGB(0x6cc050), white, gfx.RGB(0x2a7a42)
	}
	p.Fill(x, y, w, 16, e)
	p.Fill(x+1, y+1, w-2, 15, f)
	p.Text(p.A.F, s, x+8, y+6, gfx.Style{Col: c, Shadow: sd})
	return w
}

// Row is the paper under one line of a two-column list, 32 high.
func (p *Pen) Row(x, y, w int, sel bool) {
	e, f := edge, paper
	if sel {
		e, f = gfx.RGB(0xe0862e), gold
	}
	p.Fill(x+1, y, w-2, 32, e)
	p.Fill(x, y+1, w, 30, e)
	p.Fill(x+1, y+1, w-2, 30, f)
	if sel {
		p.Frame(x-1, y-1, w+2, 34, gfx.RGB(0xa34a24))
	}
}

// Scroll shows how far down a list one is; nothing when all of it fits.
func (p *Pen) Scroll(x, y, h, top, shown, rows int) {
	if rows <= shown {
		return
	}
	p.Fill(x, y, 3, h, line)
	p.Fill(x, y+h*top/rows, 3, max(4, h*shown/rows), gfx.RGB(0x4a9a44))
}

// Fit draws a sprite in the middle of a square, made smaller when it is too large.
func (p *Pen) Fit(s gfx.Sprite, x, y, n int) {
	if n -= 2; s.W > n || s.H > n {
		s = p.A.Small(s, n)
	}
	p.Draw(s, x+1+(n-s.W)/2, y+1+(n-s.H+1)/2)
}

// Hearts draws n of ten doubled hearts.
func (p *Pen) Hearts(x, y, n int) {
	a, b := p.A.Big("tim", p.A.S("u/tim")), p.A.Big("timtrong", p.A.S("u/timtrong"))
	for i := 0; i < 10; i++ {
		s := b
		if i < n {
			s = a
		}
		p.Draw(s, x+i*12, y)
	}
}

// caption is one line of help at the foot of the screen.
func (g *Game) caption(s string) {
	if s == "" {
		return
	}
	w := g.A.F.Width(s) + 26
	g.P.Shade(322-w/2, 335, w-2, 19, night, 86)
	g.P.Plate(320-w/2, 332, w, 20, gfx.RGB(0xf0c050), fill, gfx.RGB(0x8a5a1c))
	g.P.TC(s, 320, 339, ink)
}

// Xu writes money with dots: 1.234.567.
func Xu(n int) string {
	s := fmt.Sprint(n)
	neg := n < 0
	if neg {
		s = s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

// ClockText is 9:40 and the part of the day.
func ClockText(m int) (string, string) {
	h := m / 60 % 24
	part := "đêm"
	switch {
	case h >= 4 && h < 11:
		part = "sáng"
	case h >= 11 && h < 13:
		part = "trưa"
	case h >= 13 && h < 18:
		part = "chiều"
	case h >= 18 && h < 22:
		part = "tối"
	}
	return fmt.Sprintf("%d:%02d", h, m%60/10*10), part
}

// hit is a clickable area made while drawing and read by the next update.
type hit struct{ x, y, w, h, id int }

type hits []hit

func (h *hits) add(x, y, w, hh, id int) { *h = append(*h, hit{x, y, w, hh, id}) }
func (h hits) at(x, y int) int {
	for i := len(h) - 1; i >= 0; i-- {
		if q := h[i]; x >= q.x && y >= q.y && x < q.x+q.w && y < q.y+q.h {
			return q.id
		}
	}
	return -1
}

// lower is where the cursor goes on Down over n things in rows of c: to the last one when there is a shorter row below.
func lower(cur, c, n int) int {
	if cur+c < n {
		return cur + c
	}
	if cur/c < (n-1)/c {
		return n - 1
	}
	return cur
}
