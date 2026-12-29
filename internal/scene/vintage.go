package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
)

// What a year is like shows on the ground and in the air: puddles, cracks, wild flowers and rime; mist, wind and bright nights.

// litter100 is a tile's own luck for one kind of thing, 0 to 99.
func litter100(x, y, what int) int {
	h := uint32(x*73856093) ^ uint32(y*19349663) ^ uint32(what*83492791)
	h = (h ^ h>>13) * 1274126177
	return int((h ^ h>>16) % 100)
}

// wear is what the last days and the temper of the year have left on the ground, under everything that stands there.
func (g *Game) wear(m *world.Map, cx, cy int) {
	s, v, look := g.S, g.View, g.S.Look()
	if look == 3 {
		return
	}
	dry, wild, frost, wet := s.Sum("+kho"), s.Sum("+hoa_dai"), s.Frost() && s.Clock() < 9*60+30, 0
	switch rained := s.Day > 0 && (s.Count["uot"] == s.Day || s.Count["mua_dem"] == s.Day); {
	case s.Wet():
		wet, dry = 11, 0
	case rained: // it dries through the day; where it rains all year the ground is full
		wet, dry = (11*60+7*60*b2i(s.Sum("+vung") > 0)-(s.Clock()-6*60))/60, 0
	}
	if dry+wild+max(0, wet) == 0 && !frost {
		return
	}
	put := func(n string, tx, ty, dx, dy int) { v.Draw(g.A.S(n), tx*16+dx-cx, ty*16+dy-cy) }
	digit := func(i int) string { return string(rune('0' + i)) }
	for ty := max(1, cy>>4-1); ty <= min(m.H-2, (cy+v.H)>>4+1); ty++ {
		row := m.Ground[ty]
		for tx := max(1, cx>>4-1); tx <= min(m.W-3, (cx+v.W)>>4+1); tx++ {
			k := row[tx]
			if k != 'g' && k != 'p' && k != 'b' || m.ID == "nong_trai" && g.S.At(tx, ty) != nil {
				continue
			}
			luck := litter100(tx, ty, 1)
			free := m.Free(float64(tx*16+8), float64(ty*16+9)) && m.Free(float64(tx*16+20), float64(ty*16+9))
			switch a := litter100(tx, ty, 2); {
			case luck < wet && free && row[tx+1] == k:
				n := a % 4
				put("v/vung"+digit(n), tx, ty, a%5-2, a%4)
				if s.Wet() { // rings where the drops fall
					if q := (g.T + a*7) % 40; q < 14 {
						x, y := tx*16+7+a%9-cx, ty*16+5+a%4-cy
						v.Fill(x-q/4, y, 1, 1, white)
						v.Fill(x+q/4, y, 1, 1, white)
						v.Fill(x, y-q/7, 1, 1, white)
						v.Fill(x, y+q/7, 1, 1, white)
					}
				} else if q := (g.T/8 + a) % 30; q < 5 {
					v.Fill(tx*16+6+a%7-cx, ty*16+4+a%3-cy, 1+q%3, 1, white)
				}
				continue
			case dry > 0 && luck*2 < dry/2 && free:
				put("v/nut"+digit(a%4), tx, ty, a%5-3, a%5)
				continue
			}
			if k != 'g' {
				continue
			}
			if dry > 0 && litter100(tx, ty, 3)*3 < dry {
				put("v/co_kho"+digit(luck%3), tx, ty, luck%6, luck%8)
			}
			if wild > 0 && litter100(tx/3, ty/3, 4) < 55 && litter100(tx, ty, 5) < wild { // in patches of a kind or two
				kind := litter100(tx/4, ty/4, 6)
				put("v/hoa_dai"+digit((kind+luck%2*3)%8), tx, ty, luck%6, luck%5)
			}
			if frost && litter100(tx, ty, 7) < 70 {
				put("v/suong_muoi"+digit(luck%3), tx, ty, 0, luck%4)
			}
		}
	}
}

// breath is the air of a day that is not like most: banks of mist that thin out as the sun gets through, leaves in the wind.
func (g *Game) breath(cx, cy int) {
	s, v, t := g.S, g.View, g.T
	if s.Mist() {
		g.fog(cx, cy, uint32(min(150, max(0, (9*60+40-s.Clock())*3/2))))
	}
	if !s.Windy() || s.Clock() > 19*60 {
		return
	}
	cs := [4][3]uint32{{0x9cdc6c, 0xffd9e6, 0x6cb850}, {0x6cb850, 0x9cdc6c, 0x4c9840}, {0xe88a3c, 0xf4c04c, 0xc85a34}, {0xd8e8f8, 0xc0a078, 0xffffff}}[s.Look()]
	W, H := float64(v.W+40), float64(v.H+20)
	gust := .7 + .5*math.Sin(float64(t)/97) + .3*math.Sin(float64(t)/31)
	for i := range 34 * v.W / 640 {
		sp := 2.6 + 2.2*hash(i)
		x := math.Mod(hash(i+9)*W*3+float64(t)*sp+60*gust-float64(cx), W)
		y := math.Mod(hash(i+3)*H*3+float64(t)*(.4+.5*hash(i+7))+9*math.Sin(float64(t)/19+float64(i))-float64(cy), H)
		if x < 0 {
			x += W
		}
		if y < 0 {
			y += H
		}
		c := gfx.RGB(cs[i%3])
		X, Y := int(x)-20, int(y)-10
		if (t/5+i)%3 == 0 {
			v.Fill(X, Y, 1, 3, c)
		} else {
			v.Fill(X, Y, 3, 1, c)
			v.Set(X+1, Y+1, c)
		}
	}
	for i := range 5 { // and the wind itself: long thin strokes
		q := (t*5 + i*157) % (v.W + 260)
		y := int(hash(i+(t*5+i*157)/(v.W+260)*17) * float64(v.H))
		v.Shade(q-180, y, 90, 1, white, 46)
		v.Shade(q-90, y, 60, 1, white, 80)
	}
}

// fog lies in banks that drift one before the other. a = how thick.
func (g *Game) fog(cx, cy int, a uint32) {
	v, t := g.View, float64(g.T)
	v.Shade(0, 0, v.W, v.H, gfx.RGB(0xe8f0f6), a*3/5)
	W := float64(v.W + 360)
	for i := range 11 {
		sp := .22 + .2*hash(i+61)
		x := math.Mod(hash(i+11)*W*2+t*sp-float64(cx)*.8, W)
		if x < 0 {
			x += W
		}
		y := int(hash(i+23)*float64(v.H+60)) - (cy*4/5+i*31)%60
		rx, ry := 90+int(80*hash(i+5)), 13+int(12*hash(i+7))
		for k := range 3 {
			v.Oval(int(x)-180, y, rx-k*rx/5, ry-k*ry/5, gfx.RGB(0xf8fcff), a/4)
		}
	}
}

// colour is what the year does to the light: the moon of a bright one, the dust of a dry one.
func (g *Game) colour(a tint, clock int) tint {
	s := g.S
	clock %= 1440
	if n := s.Sum("+trang"); n > 0 && !s.Wet() && !s.Storm() && (clock > 18*60+40 || clock < 5*60) {
		k := float64(n) / 100
		for i, c := range [3]float64{.66, .74, 1.02} {
			if a.mul[i] < c {
				a.mul[i] += (c - a.mul[i]) * k
			}
		}
	}
	if n := s.Sum("+kho"); n > 0 && !s.Wet() && s.Look() < 3 && clock > 6*60 && clock < 18*60 {
		k := float64(n) / 100
		for i, c := range [3]float64{.10, -.01, -.24} {
			a.mul[i] *= 1 + c*k
		}
	}
	return a
}
