package audio

import (
	"fmt"
	"maps"
	"math"
)

// drum is one stroke on the big drum of the village hall.
func (p *pad) drum(t0, vol float64) {
	p.thud(t0, 74, .55, vol)
	p.thud(t0, 148, .22, vol*.45)
	p.dust(t0, .05, 900, 300, .8, .001, .04, vol*.35)
}

// rim is the stick on the wood beside the skin.
func (p *pad) rim(t0, vol float64) {
	p.ring(t0, 830, .05, vol)
	p.ring(t0, 1730, .03, vol*.5)
}

// feasts are the noises of the village's great days.
var feasts = map[string]func() *clip{
	"trong_hoi": func() *clip { // the drum calls everybody together
		p := newPad(3, 90)
		for i, t := range [11]float64{0, .5, .84, 1.08, 1.24, 1.36, 1.46, 1.55, 1.63, 1.71, 1.79} {
			p.drum(t, .8+.04*float64(i))
		}
		p.drum(2.1, 1.3)
		for _, h := range [4]float64{196, 311, 466, 702} { // a gong over the last one
			p.ring(2.1, h, 1.6, .22)
		}
		return p.done(.4, 0)
	},
	"trong": func() *clip {
		p := newPad(.6, 91)
		p.drum(0, 1)
		return p.done(.42, .02)
	},
	"vanh": func() *clip {
		p := newPad(.12, 92)
		p.rim(0, 1)
		return p.done(.2, .02)
	},
	"thang_hoi": func() *clip { // first place
		p := newPad(3.2, 93)
		p.tones("trung", .13, .25, 1, d5, d5, d5, f5, a5, 0, f5, a5, d6)
		p.tones("chuong", .13, .8, .8, 0, 0, 0, 0, a5, 0, 0, a6, d7)
		p.tones("tranh", .13, .5, .7, d5/2, 0, 0, a5/2, 0, 0, d5, 0, d6)
		for i := range 5 {
			p.drum(1.2+float64(i)*.13, .5)
		}
		claps(p, 1.2, 1.9, 130, .22)
		return p.done(.36, 0)
	},
	"vo_tay": func() *clip {
		p := newPad(2.4, 94)
		claps(p, 0, 2.3, 170, 1)
		return p.done(.24, .04)
	},
	"phao": func() *clip { // up, a moment of nothing, then the whole sky
		p := newPad(2.8, 95)
		p.glide(0, .7, 500, 2300, .3, 1, .2)
		p.dust(0, .7, 2500, 5000, 2, .3, .6, .25)
		p.thud(.86, 58, .7, 1.4)
		p.dust(.86, .7, 500, 160, .6, .002, .5, 1.1)
		scatter(p, 80, 1.5, func(t, k float64) { p.dust(1+t, .03, 2500+k*5000, 3000, 2, .0008, .02, .22+k*.3) })
		return p.done(.42, .08)
	},
	"phao_nho": func() *clip { // one of many, in time with the drum
		p := newPad(1.3, 171)
		p.thud(0, 74, .3, 1)
		p.dust(0, .5, 700, 220, .7, .002, .3, .8)
		scatter(p, 26, .8, func(t, k float64) { p.dust(.1+t, .03, 2500+k*5000, 3000, 2, .0008, .02, .2+k*.25) })
		return p.done(.2, .06)
	},
	"xit": func() *clip { // a rocket that thinks better of it
		p := newPad(.7, 172)
		p.glide(0, .25, 480, 900, .25, 1, .15)
		p.dust(0, .5, 3200, 900, 1.4, .01, .3, .5)
		return p.done(.18, .06)
	},
	"tach": func() *clip { // the shutter of an old camera, then the powder
		p := newPad(.6, 173)
		p.ring(0, 2100, .02, .5)
		p.thud(.01, 320, .04, .8)
		p.dust(.05, .4, 2400, 700, .9, .002, .2, .7)
		p.ring(.12, 1700, .02, .35)
		return p.done(.24, .04)
	},
	"nem": func() *clip {
		p := newPad(.26, 96)
		p.dust(0, .24, 700, 2400, 2.2, .09, .12, 1)
		return p.done(.16, .1)
	},
	"tuyet_vo": func() *clip {
		p := newPad(.3, 97)
		p.dust(0, .26, 1700, 500, .8, .002, .13, 1)
		p.thud(0, 130, .09, .7)
		scatter(p, 14, .2, func(t, k float64) { p.dust(t, .02, 3000+k*2000, 3000, 2, .001, .014, .3) })
		return p.done(.24, .08)
	},
	"tum": func() *clip { // into the water
		p := newPad(1.1, 98)
		p.dust(0, .7, 1500, 420, .7, .004, .5, 1)
		p.thud(0, 90, .2, .8)
		for i := range 8 {
			drop(p, .15+float64(i)*.09, 500+160*p.r.next(), .35)
		}
		return p.done(.3, .06)
	},
	"quat": func() *clip { // one stroke of an arm or an oar
		p := newPad(.36, 99)
		p.dust(0, .32, 520, 1500, 1.1, .05, .2, 1)
		drop(p, .1, 420, .5)
		return p.done(.17, .12)
	},
	"huc": func() *clip { // two chickens run into each other
		p := newPad(.45, 104)
		p.thud(0, 150, .12, 1)
		p.dust(0, .3, 1200, 2600, 1.2, .01, .16, .8)
		for i := range 5 {
			p.dust(.05+float64(i)*.05, .04, 700, 1000, 1, .01, .03, .6)
		}
		return p.done(.26, .1)
	},
	"hi_ngua": func() *clip { // a neigh
		p := newPad(1.5, 100)
		ph := 0.
		p.each(0, 1.25, func(t float64) float64 {
			k := t / 1.25
			ph += (1150 - 620*k) * (1 + .09*math.Sin(2*math.Pi*13*t)) / Rate
			s := 0.
			for i, a := range [5]float64{1, .8, .6, .35, .2} {
				s += a * math.Sin(2*math.Pi*ph*float64(i+1))
			}
			return s * .35 * math.Min(1, t*18) * math.Pow(1-k, .7)
		})
		p.dust(.02, 1.3, 1900, 1200, 1.2, .05, .9, .4)
		return p.done(.24, .05)
	},
	"la_goi": func() *clip { // a leaf folded over
		p := newPad(.2, 101)
		p.dust(0, .18, 3300, 2200, 1.2, .02, .09, 1)
		p.ring(.03, 610, .03, .3)
		return p.done(.14, .12)
	},
	"reo": func() *clip { // the whole square shouts
		p := newPad(1.9, 102)
		for i := range 26 {
			t := (p.r.next() + 1) * .12
			hz := 230 + 260*(p.r.next()+1)/2
			if i%3 == 0 {
				hz *= 1.7
			}
			p.glide(t, 1+.35*p.r.next(), hz, hz*1.25, .3, 1, .7, .5, .25)
		}
		p.dust(0, 1.8, 1300, 1000, .6, .2, 1.3, .7)
		claps(p, .3, 1.5, 60, .5)
		return p.done(.3, .03)
	},
	"chuong_dinh": func() *clip { // the great bell at midnight
		p := newPad(4.5, 103)
		for _, q := range [6][3]float64{{110, 4.4, 1}, {221, 3.6, .7}, {264, 3, .6}, {331, 2.4, .5}, {470, 1.6, .3}, {702, 1, .2}} {
			p.ring(0, q[0], q[1], q[2])
			p.ring(0, q[0]*1.003, q[1], q[2]*.6)
		}
		p.thud(0, 85, .3, .5)
		return p.done(.5, 0)
	},
}

func claps(p *pad, t0, d float64, n int, vol float64) {
	for range n {
		t := t0 + (p.r.next()+1)/2*d
		k := math.Sin(math.Pi * (t - t0) / d)
		p.dust(t, .025, 1100+500*p.r.next(), 1300, 1.6, .0008, .016, vol*(.4+.6*k))
	}
}

func init() {
	for i, hz := range [10]float64{d5 / 2, e5 / 2, f5 / 2, a5 / 2, b5 / 2, d5, e5, f5, a5, b5} { // the notes one sings at the feast of songs
		feasts[fmt.Sprint("not", i)] = func() *clip {
			p := newPad(1.1, 110+i)
			p.tone("sao", 0, hz, .5, .9)
			p.tone("tranh", 0, hz, .5, .8)
			return p.done(.26, 0)
		}
	}
	maps.Copy(noises, feasts)
}
