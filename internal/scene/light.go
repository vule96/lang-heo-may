package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

type tint struct{ mul, add [3]float64 }

// hours: the colour of the air from midnight to midnight.
var hours = []struct {
	at int
	tint
}{
	{0, tint{[3]float64{.40, .45, .80}, [3]float64{0, 0, 8}}}, {290, tint{[3]float64{.42, .47, .82}, [3]float64{0, 0, 8}}}, {345, tint{[3]float64{.90, .82, .90}, [3]float64{14, 4, 8}}}, {390, tint{[3]float64{1.02, .97, .94}, [3]float64{8, 4, 0}}}, {460, tint{[3]float64{1, 1, 1}, [3]float64{}}},
	{940, tint{[3]float64{1, 1, 1}, [3]float64{}}}, {1020, tint{[3]float64{1.04, .92, .76}, [3]float64{8, 2, 0}}}, {1080, tint{[3]float64{1.02, .78, .64}, [3]float64{16, 4, 4}}}, {1130, tint{[3]float64{.74, .60, .78}, [3]float64{8, 0, 8}}}, {1200, tint{[3]float64{.46, .48, .82}, [3]float64{0, 0, 8}}}, {1440, tint{[3]float64{.40, .45, .80}, [3]float64{0, 0, 8}}},
}

func air(min int, weather string, outdoor bool) tint {
	min %= 1440
	if !outdoor {
		if after(min) {
			return tint{[3]float64{.74, .66, .74}, [3]float64{4, 2, 6}}
		}
		return tint{[3]float64{1, 1, 1}, [3]float64{}}
	}
	var t tint
	for i := 1; i < len(hours); i++ {
		if a, b := hours[i-1], hours[i]; min <= b.at {
			k := float64(min-a.at) / float64(b.at-a.at)
			for c := range t.mul {
				t.mul[c], t.add[c] = a.mul[c]+(b.mul[c]-a.mul[c])*k, a.add[c]+(b.add[c]-a.add[c])*k
			}
			break
		}
	}
	m := map[string][3]float64{"mua": {.74, .80, .92}, "bao": {.56, .62, .76}, "tuyet": {.92, .95, 1.02}, "bao_tuyet": {.74, .80, .92}}[weather]
	if m[0] > 0 {
		for c := range t.mul {
			t.mul[c] *= m[c]
		}
	}
	return t
}

var warm = gfx.Curve([3]float64{1.02, .90, .70}, [3]float64{14, 6, 0})

// lamps are blobs of light, stronger as it gets darker.
type lamps struct {
	buf []uint8
	cut map[int][]uint8
	any bool
}

func (l *lamps) start(n int) {
	if len(l.buf) != n {
		l.buf = make([]uint8, n)
	} else {
		clear(l.buf)
	}
	l.any = false
}

func (l *lamps) add(v *gfx.Image, x, y, r int, power float64) {
	if x+r < 0 || y+r < 0 || x-r >= v.W || y-r >= v.H || power <= 0 {
		return
	}
	t := l.cut[r]
	if t == nil {
		if l.cut == nil {
			l.cut = map[int][]uint8{}
		}
		t = make([]uint8, r*r+1)
		for i := range t {
			t[i] = uint8(255 * math.Pow(1-float64(i)/float64(r*r), 1.4))
		}
		l.cut[r] = t
	}
	l.any = true
	for j := max(-r, -y); j <= min(r, v.H-1-y); j++ {
		for i := max(-r, -x); i <= min(r, v.W-1-x); i++ {
			if d := i*i + j*j; d < r*r {
				k := (y+j)*v.W + x + i
				l.buf[k] = uint8(min(235, float64(l.buf[k])+float64(t[d])*power))
			}
		}
	}
}

// particles: rain, snow, petals, leaves, fireflies. They live in screen space and wrap round.
type particles struct {
	kind  string
	p     [260]struct{ x, y, v, k float64 }
	flash int
}

func hash(n int) float64 { v := math.Sin(float64(n)*127.1+31.7) * 43758.5453; return v - math.Floor(v) }

// thunder comes now and then in a storm: a flash, weaker under a roof, and man and beast start.
func (g *Game) thunder(outdoor bool) {
	if g.parts.flash > 0 {
		g.parts.flash--
		if g.parts.flash%5 < 3 {
			g.View.Shade(0, 0, g.View.W, g.View.H, white, map[bool]uint32{true: 90, false: 34}[outdoor])
		}
	} else if hash(g.T/60*13) > .985 && g.T%60 == 0 {
		g.parts.flash = 12
		g.Snd.Play("sam")
		g.Feel("ngac", 34)
		g.W.Startle()
	}
}

func (g *Game) weatherFX(cx, cy int, outdoor bool) {
	v, s, t := g.View, g.S, g.T
	if s.Weather == "bao" && !g.inMine() {
		g.thunder(outdoor)
	}
	if !outdoor {
		return
	}
	W, H := float64(v.W), float64(v.H)
	defer g.breath(cx, cy)
	wrap := func(a, m float64) float64 { a = math.Mod(a, m); return a + m*b2f(a < 0) }
	switch s.Weather {
	case "mua", "bao":
		n, sl := 120*v.W/640, .30
		if s.Weather == "bao" {
			n, sl = 250*v.W/640, .75
		}
		for i := 0; i < n; i++ {
			sp := 7 + 3*hash(i)
			y := wrap(hash(i+500)*(H+40)+float64(t)*sp-float64(cy), H+40) - 20
			x := wrap(hash(i+900)*W-float64(t)*sp*sl-float64(cx), W)
			for k := 0; k < 9; k++ {
				v.Set(int(x+float64(k)*sl*-1+4), int(y)+k, gfx.RGB(0xa8d0f4))
			}
		}
		for i := 0; i < n/3; i++ { // drops on the ground
			if q := (t + i*7) % 24; q < 8 {
				x, y := int(wrap(hash(i+t/24*31)*W*3-float64(cx), W)), int(wrap(hash(i+77+t/24*17)*H*3-float64(cy), H))
				v.Fill(x-q/3, y, 1+q/3*2, 1, gfx.RGB(0xc8e4fa))
			}
		}
	case "tuyet", "bao_tuyet":
		n, sl := 110*v.W/640, .4
		if s.Weather == "bao_tuyet" {
			n, sl = 420*v.W/640, 3.2
		}
		for i := 0; i < n; i++ {
			sp := .6 + .8*hash(i)
			y := wrap(hash(i+500)*H+float64(t)*sp*(1+sl/2)-float64(cy), H)
			x := wrap(hash(i+900)*W-float64(t)*sl*sp+6*math.Sin(float64(t+i*40)/40)-float64(cx), W)
			r := 1 + int(hash(i+40)*2.2)
			v.Fill(int(x)+1, int(y)+1, r, r, gfx.RGB(0x9cb4dc)) // a blue edge shows them against the snow
			v.Fill(int(x), int(y), r, r, white)
		}
	default:
		m := s.Clock()
		switch se := s.Look(); {
		case se == 0 && m < 1110 || se == 2 && m < 1110: // petals and leaves
			cs := [3]gfx.Color{gfx.RGB(0xffd9e6), gfx.RGB(0xf9b4cc), gfx.RGB(0xfff0f4)}
			if se == 2 {
				cs = [3]gfx.Color{gfx.RGB(0xe88a3c), gfx.RGB(0xf4c04c), gfx.RGB(0xc85a34)}
			}
			for i := 0; i < 16*v.W/640; i++ {
				y := wrap(hash(i+3)*H+float64(t)*(.35+.3*hash(i))-float64(cy), H+10) - 5
				x := wrap(hash(i+9)*W-float64(t)*.35+14*math.Sin(float64(t)/50+float64(i))-float64(cx), W+10) - 5
				w := 2 + (t/10+i)%2
				v.Fill(int(x), int(y), w, 1, cs[i%3])
				v.Set(int(x)+1, int(y)+1, cs[(i+1)%3])
			}
		case se == 1 && m > 1140: // fireflies
			for i := 0; i < 22*v.W/640; i++ {
				b := math.Sin(float64(t)/26 + float64(i)*2.3)
				if b < 0 {
					continue
				}
				x := wrap(hash(i+3)*W*1.5+22*math.Sin(float64(t)/90+float64(i))-float64(cx), W)
				y := wrap(hash(i+5)*H*1.5+16*math.Cos(float64(t)/70+float64(i)*1.7)-float64(cy), H)
				v.Oval(int(x), int(y), 3, 3, gfx.RGB(0xd8f46c), uint32(b*90))
				v.Fill(int(x), int(y), 1, 1, gfx.RGB(0xfaffc0))
			}
		}
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ambientSound picks the background noise of a place.
func (g *Game) ambientSound(m *world.Map) {
	n := ""
	switch s := g.S; {
	case m.ID == world.Cave:
		n = "hang"
	case s.Weather == "bao":
		n = "bao"
	case s.Weather == "mua" && m.Outdoor:
		n = "mua"
	case s.Weather == "mua":
		n = "mua_nha"
	case s.Weather == "bao_tuyet":
		n = "gio"
	case !m.Outdoor:
	case m.ID == "ben_thuyen":
		n = "song"
	case m.ID == "nui" && s.Clock() < 1140:
		n = "thac"
	case s.Clock() >= 1140 && s.Season() < 3:
		n = "de"
	case s.Season() == 1:
		n = "ve"
	case s.Season() == 3:
		n = "gio_nhe"
	case s.Clock() < 1110:
		n = "chim"
	}
	g.Snd.Ambient(n)
}
