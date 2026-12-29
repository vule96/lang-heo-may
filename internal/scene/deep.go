package scene

import (
	"fmt"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"math"
	"slices"
	"sort"
)

// deep is a storey of a mine as one picture: caves with walls of boulders about them, and what hangs, grows and stands along
// the walls. It is painted once, when somebody comes down; what can be broken, dug or used is drawn over it (cave).
type deep struct {
	f     *sim.Floor
	pic   *gfx.Image
	rock  gfx.Color // overhead, where the picture ends
	glow  [][3]int  // what shines by itself: x, y, how far
	falls [][4]int
}

// face is how high a wall stands, in pixels.
const face = 31

// habit is what one may meet in a kind of rock: how many clusters of crystal, toadstools, props of timber, carts, roots, shells
// in the wall, webs, pools and springs.
var habit = map[string][9]int{
	"dat": {2, 3, 4, 1, 5, 2, 2, 2, 0}, "da": {3, 1, 2, 1, 0, 2, 2, 2, 1}, "tim": {11, 0, 0, 0, 0, 0, 0, 1, 0}, "xanh": {3, 9, 0, 0, 4, 1, 0, 3, 2},
	"bang": {8, 0, 0, 0, 0, 0, 0, 3, 1}, "den": {5, 0, 1, 1, 0, 1, 3, 0, 0}, "lua": {5, 3, 0, 0, 0, 0, 0, 4, 0}, "sao": {10, 0, 0, 0, 0, 0, 0, 0, 0},
}

// storey is the picture of the floor one is on.
func (g *Game) storey() *deep {
	if g.below == nil || g.below.f != g.W.Floor {
		g.below = g.carve(g.W.Floor)
	}
	return g.below
}

func (g *Game) carve(f *sim.Floor) *deep {
	W, H := f.W*16, f.H*16
	d := &deep{f: f, pic: gfx.New(W, H)}
	v, S := d.pic, func(n string) gfx.Sprite { return g.A.S("m/" + f.Look + "." + n) }
	seed := f.N*977 + f.X*31 + f.Y*7
	roll := 0
	dice := func(n int) int { roll++; return int(hash(seed+roll*37) * float64(n)) }

	// a pixel belongs to a cave when enough of what lies about it does, give or take a wobble
	sum := make([]int32, (W+1)*(H+1))
	for y := range H {
		row := int32(0)
		for x := range W {
			if f.Cells[(y>>4)*f.W+x>>4].K != sim.Wall {
				row++
			}
			sum[(y+1)*(W+1)+x+1] = sum[y*(W+1)+x+1] + row
		}
	}
	in := make([]bool, W*H)
	for y := range H {
		for x := range W {
			x0, x1, y0, y1 := max(0, x-6), min(W, x+7), max(0, y-6), min(H, y+7)
			n := sum[y1*(W+1)+x1] - sum[y0*(W+1)+x1] - sum[y1*(W+1)+x0] + sum[y0*(W+1)+x0]
			in[y*W+x] = float64(n)/169+.36*(wobble(x, y, 11, seed)-.5) > .40
		}
	}
	at := func(x, y int) bool { return x >= 0 && y >= 0 && x < W && y < H && in[y*W+x] }
	ground, roof, mau := S("san"), S("tran"), S("mau")
	tone := func(i int) gfx.Color { return mau.Img.Pix[mau.Y*mau.Img.W+mau.X+i] }
	d.rock = tone(6)
	for y := range H {
		for x := range W {
			s, n := roof, 63
			if in[y*W+x] {
				s, n = ground, 127
			}
			v.Pix[y*W+x] = s.Img.Pix[(s.Y+y&n)*s.Img.W+s.X+x&n]
		}
	}

	// where walls end on the ground, column by column
	foot := make([][]int, W)
	for x := range W {
		for y := 1; y < H; y++ {
			if at(x, y) && !at(x, y-1) {
				foot[x] = append(foot[x], y)
				for k := range 8 {
					if at(x, y+k) {
						v.Shade(x, y+k, 1, 1, night, uint32(120-k*14))
					}
				}
				for k := 1; k <= face && !at(x, y-k); k++ {
					v.Set(x, y-k, tone(4))
				}
			}
		}
	}
	for y := range H {
		for x := range W {
			if at(x, y) && !at(x-1, y) {
				for k := range 5 {
					v.Shade(x+k, y, 1, 1, night, uint32(80-k*15))
				}
			}
		}
	}
	stone := func(kind string, n, x, y int) { // a boulder with the middle of its foot at x, y
		s := S(fmt.Sprint(kind, n))
		v.Draw(s, x-s.W/2, y-s.H)
	}
	for j := range 3 { // three courses, the upper ones behind
		for x := -4 - dice(9); x < W+8; {
			n := dice(8)
			w := S(fmt.Sprint("tang", n)).W
			for _, b := range foot[min(W-1, max(0, x+w/2))] {
				stone("tang", n, x+w/2, b-face+13+j*10+dice(4))
			}
			x += w * 3 / 4
		}
	}
	for x := range W { // light does not reach up there
		ends := append([]int(nil), foot[x]...)
		for k := 1; k < 15; k++ { // boulders stick out past the ends of their wall
			for _, q := range [2]int{x - k, x + k} {
				if q < 0 || q >= W {
					continue
				}
				for _, b := range foot[q] {
					if !slices.ContainsFunc(ends, func(e int) bool { return max(e-b, b-e) < 26 }) {
						ends = append(ends, b)
					}
				}
			}
		}
		for _, b := range ends {
			for k := -24; k < 20; k++ {
				if y := b - face - 7 + k; !at(x, y) {
					v.Shade(x, y, 1, 1, d.rock, uint32(min(215, 215-k*11)))
				}
			}
		}
	}
	// smaller boulders along the other sides
	type spot struct{ x, y int }
	var rim []spot
	taken := map[spot]bool{}
	put := func(x, y int) {
		c := spot{x / 9, y / 8}
		if taken[c] || taken[spot{c.x - 1, c.y}] && dice(3) > 0 || taken[spot{c.x, c.y - 1}] && dice(4) > 0 {
			return
		}
		taken[c] = true
		rim = append(rim, spot{x, y})
	}
	for y := range H {
		for x := range W {
			if !at(x, y) {
				continue
			}
			if !at(x, y+1) {
				put(x, y+9)
			}
			if !at(x, y-1) {
				continue // the wall stands there
			}
			if !at(x-1, y) {
				put(x-4, y+6)
			}
			if !at(x+1, y) {
				put(x+4, y+6)
			}
		}
	}
	sort.SliceStable(rim, func(i, j int) bool { return rim[i].y < rim[j].y })
	for _, p := range rim {
		stone("nho", dice(6), p.x, p.y)
	}
	g.adorn(d, foot, seed)
	return d
}

// wobble is smooth noise from 0 to 1 with a grain of n pixels.
func wobble(x, y, n, seed int) float64 {
	X, Y := x/n, y/n
	u, w := float64(x%n)/float64(n), float64(y%n)/float64(n)
	u, w = u*u*(3-2*u), w*w*(3-2*w)
	h := func(i, j int) float64 { return hash((X+i)*57 + (Y+j)*131 + seed) }
	return (h(0, 0)*(1-u)+h(1, 0)*u)*(1-w) + (h(0, 1)*(1-u)+h(1, 1)*u)*w
}

// adorn sets out along the walls what makes one kind of rock unlike another.
func (g *Game) adorn(d *deep, foot [][]int, seed int) {
	f, v, W := d.f, d.pic, d.pic.W
	roll := 0
	dice := func(n int) int { roll++; return int(hash(seed+5000+roll*41) * float64(n)) }
	own := func(n string) gfx.Sprite { return g.A.S("m/" + f.Look + "." + n) }
	all := func(n string) gfx.Sprite {
		if s := g.A.S("m/" + n + "." + f.Look); s.Ok() {
			return s
		}
		return g.A.S("m/" + n)
	}
	var full [][3]int // stretches of wall already spoken for: from, to, foot
	full = append(full, [3]int{f.X*16 - 8, f.X*16 + 24, f.Y * 16})
	for i, c := range f.Cells {
		if c.K == sim.Lift {
			full = append(full, [3]int{i%f.W*16 - 12, i%f.W*16 + 28, i / f.W * 16})
		}
	}
	// wall finds a stretch of wall w pixels long that runs straight enough
	wall := func(w, slack int) (x, b int, ok bool) {
	next:
		for range 60 {
			x = 6 + dice(W-w-12)
			l := foot[x+w/2]
			if len(l) == 0 {
				continue
			}
			b = l[dice(len(l))]
			for i := 0; i <= w; i += 4 {
				near := false
				for _, q := range foot[min(W-1, x+i)] {
					near = near || q-b <= slack && b-q <= slack
				}
				if !near {
					continue next
				}
			}
			for _, q := range full {
				if x < q[1]+3 && x+w > q[0]-3 && b-q[2] < 26 && q[2]-b < 26 {
					continue next
				}
			}
			return x, b, true
		}
		return 0, 0, false
	}
	glow := func(x, y, r int) { d.glow = append(d.glow, [3]int{x, y, r}) }
	h := habit[f.Look]
	some := func(n int) int { // about so many, often fewer
		if n == 0 {
			return 0
		}
		return dice(n+1)/2 + (n+1)/2
	}
	for range some(h[8]) { // a spring that comes out of the wall
		if x, b, ok := wall(26, 3); ok {
			full = append(full, [3]int{x, x + 26, b})
			s := all("vung0")
			v.Draw(s, x+13-s.W/2, b-3)
			d.falls = append(d.falls, [4]int{x + 6, b - face + 2, 14, face + 1})
			glow(x+13, b-6, 26)
		}
	}
	for range some(h[2]) {
		if x, b, ok := wall(58, 5); ok {
			full = append(full, [3]int{x, x + 58, b})
			s := all("cot")
			v.Draw(s, x, b+6-s.H)
			glow(x+29, b-22, 58)
		}
	}
	for range some(h[3]) { // a cart left on what remains of its rails
		if x, b, ok := wall(76, 4); ok && dice(3) > 0 {
			full = append(full, [3]int{x, x + 76, b})
			for i := range 5 {
				v.Draw(all("ray"), x-2+i*16, b+2)
			}
			s := all("xe")
			v.Oval(x+38, b+13, 17, 3, night, 90)
			v.Draw(s, x+21, b+13-s.H)
		}
	}
	for range some(h[0]) {
		if x, b, ok := wall(20, 7); ok {
			full = append(full, [3]int{x, x + 20, b})
			s := own(fmt.Sprint("tinh", dice(2)))
			v.Oval(x+10, b+3, s.W/2, 2, night, 80)
			v.Draw(s, x+10-s.W/2, b+4-s.H)
			glow(x+10, b-5, 24)
		}
	}
	for range some(h[1]) {
		if x, b, ok := wall(18, 7); ok {
			full = append(full, [3]int{x, x + 18, b})
			s := all(fmt.Sprint("nam", dice(2)))
			v.Draw(s, x-1, b+3-s.H)
			glow(x+9, b-5, 24)
		}
	}
	hang := func(n string, count, w, down int) {
		for range some(count) {
			if x, b, ok := wall(w, 6); ok {
				v.Draw(g.A.S("m/"+n), x, b-face-3+down)
			}
		}
	}
	hang("re", h[4], 20, 2)
	hang("oc", h[5], 15, 14)
	hang("ngu", 2, 7, 5)
	for range W / 26 { // dripstone, above and below
		if x, b, ok := wall(9, 6); ok {
			s := own(fmt.Sprint("nhu", dice(4)))
			v.Draw(s, x, b-face-3)
			if dice(5) == 0 {
				s = own(fmt.Sprint("mam", dice(3)))
				v.Draw(s, x, b+4-s.H)
			}
		}
	}
	for range some(h[6]) { // webs where a wall turns
		for range 40 {
			x := 4 + dice(W-24)
			if l := foot[x]; len(l) > 0 && (len(foot[x-3]) == 0 || foot[x-3][0]-l[0] > 9 || l[0]-foot[x-3][0] > 9) {
				v.Draw(all("mang"), x-1, l[0]-20)
				break
			}
		}
	}
	for range some(h[7]) {
		for range 40 {
			x, y := 1+dice(f.W-3), 3+dice(f.H-5)
			if f.At(x, y).K != sim.Earth || f.At(x+1, y).K != sim.Earth {
				continue
			}
			s := all(fmt.Sprint("vung", dice(2)))
			v.Draw(s, x*16+16-s.W/2, y*16+2)
			if f.Look == "lua" {
				glow(x*16+16, y*16+8, 34)
			}
			break
		}
	}
	if f.Look == "lua" { // the cracks in the ground light what is near them
		for range 26 {
			if x, y := dice(W), dice(v.H); v.Pix[y*W+x]&255 > 0xe8 && v.Pix[y*W+x]>>16&255 < 0x60 {
				glow(x, y, 20)
			}
		}
	}
	glow(f.X*16+8, f.Y*16-6, 40) // some daylight comes down beside the rope
}

// cave draws the storey one is on, by its cells.
func (g *Game) cave(cx, cy int, add func(int, func())) {
	v, f, A := g.View, g.W.Floor, g.A
	d := g.storey()
	v.Clear(d.rock)
	v.Copy(d.pic, cx, cy)
	S := func(n string) gfx.Sprite { return A.S("m/" + f.Look + "." + n) }
	for _, q := range d.falls {
		g.fall(q, cx, cy)
	}
	for y := max(0, cy/16-1); y <= min(f.H-1, (cy+v.H)/16+2); y++ {
		for x := max(0, cx/16-1); x <= min(f.W-1, (cx+v.W)/16+1); x++ {
			X, Y, c := x*16-cx, y*16-cy, f.At(x, y)
			switch c.K {
			case sim.Dug:
				v.Draw(A.S("m/dao"), X, Y+1)
			case sim.Crack:
				v.Draw(A.S("m/nut"), X-2, Y)
			case sim.Ladder:
				v.Draw(A.S("m/thang"), X-3, Y-8)
			case sim.Earth:
				if c.Item == "@thang" && (g.T+x*37)%260 < 34 { // a breath of air from below now and then
					k := (g.T + x*37) % 260
					for i := 0; i < 4; i++ {
						v.Oval(X+8+int(6*math.Sin(float64(i*2)+float64(k)/9)), Y+10-k/3-i*2, 2, 1, white, uint32(150-k*4))
					}
				}
			case sim.Pebble, sim.HardRock, sim.GreatRock:
				s, ore := S(fmt.Sprint("da", int(c.K-sim.Pebble)+1)), A.S("m/q."+c.Item)
				gem := g.DB.Items[c.Item].Kind == "da_quy"
				add(y*16+13, func() {
					v.Oval(X+8, Y+13, s.W/2, 3, night, 90)
					dx := 0
					if c.Hits > 0 && g.T%40 < 3 {
						dx = 1
					}
					v.Draw(s, X+8-s.W/2+dx, Y+15-s.H)
					if ore.Ok() {
						v.Draw(ore, X+4+dx, Y+14-s.H/2-ore.H/2)
						if k := (g.T + x*53 + y*29) % 150; k < 12 && (gem || c.K == sim.GreatRock) { // it catches the lamp
							n := 1 + min(k, 11-k)/2
							v.Fill(X+10-n, Y+10-s.H/2, 2*n+1, 1, white)
							v.Fill(X+10, Y+10-s.H/2-n, 1, 2*n+1, white)
						}
					}
				})
			case sim.ShutChest, sim.OpenChest:
				s := A.S("m/ruong" + map[bool]string{true: "0", false: "1"}[c.K == sim.ShutChest])
				add(y*16+13, func() { v.Oval(X+8, Y+13, 12, 3, night, 90); v.Draw(s, X+8-s.W/2, Y+15-s.H) })
			case sim.Lift:
				s := A.S("m/thang_may")
				add(y*16+14, func() { v.Oval(X+8, Y+14, 15, 3, night, 90); v.Draw(s, X+8-s.W/2, Y+16-s.H) })
			case sim.Rope:
				s := A.S("m/day")
				add(y*16+1, func() { v.Draw(s, X+5, Y+8-s.H) })
			}
		}
	}
	bat := "m/doi"
	switch f.Look {
	case "bang", "xanh":
		bat = "m/doi_bang"
	case "lua", "sao":
		bat = "m/doi_lua"
	}
	for _, b := range g.W.Bats {
		x, y := int(b.X)-cx, int(b.Y+6*math.Sin(float64(b.T)/9))-cy
		s := A.S(fmt.Sprintf("%s.%d", bat, b.T/6%2))
		add(int(b.Y)+18, func() { v.Oval(x, y+20, 6, 2, night, 60); v.Draw(s, x-s.W/2, y-s.H/2) })
	}
}

// caveLight is the lantern on the hat, and what shines by itself: props with a lamp, crystals, toadstools, stones worth something.
func (g *Game) caveLight(l *lamps, cx, cy int) {
	f, v := g.W.Floor, g.View
	l.add(v, int(g.W.Me.X)-cx, int(g.W.Me.Y)-14-cy, 132, 1.05)
	for i, q := range g.storey().glow {
		l.add(v, q[0]-cx, q[1]-cy, q[2], .62+.10*math.Sin(float64(g.T)/26+float64(i)*1.7))
	}
	for y := max(0, cy/16); y <= min(f.H-1, (cy+v.H)/16+1); y++ {
		for x := max(0, cx/16); x <= min(f.W-1, (cx+v.W)/16); x++ {
			switch c := f.At(x, y); {
			case c.K == sim.Lift || c.K == sim.Ladder:
				l.add(v, x*16+8-cx, y*16-6-cy, 44, .7)
			case c.K >= sim.Pebble && c.K <= sim.GreatRock && g.DB.Items[c.Item].Kind == "da_quy":
				l.add(v, x*16+8-cx, y*16+6-cy, 15, .34+.12*math.Sin(float64(g.T)/20+float64(x)))
			}
		}
	}
}
