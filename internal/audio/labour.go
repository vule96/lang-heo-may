package audio

import (
	"fmt"
	"maps"
	"math"
)

// labour are the noises of the mine, the rod, the kitchen and the workshop.
var labour = map[string]func() *clip{
	// --- the rod
	"quang": func() *clip { // the line runs out
		p := newPad(.55, 60)
		p.dust(0, .2, 800, 3400, 2.4, .06, .1, 1)
		for i := range 16 {
			p.ring(.14+float64(i)*(.014+float64(i)*.0009), 2600, .008, .28)
		}
		return p.done(.17, .05)
	},
	"tom": func() *clip {
		p := newPad(.7, 61)
		p.dust(0, .22, 700, 2400, .8, .008, .14, .9)
		p.thud(0, 130, .08, .5)
		for i := range 9 {
			drop(p, .04+float64(i)*.034, 420+300*(p.r.next()+1), .7)
		}
		return p.done(.24, .08)
	},
	"ria": func() *clip {
		p := newPad(.16, 62)
		drop(p, 0, 620, 1)
		drop(p, .05, 880, .6)
		return p.done(.16, .1)
	},
	"giat": func() *clip {
		p := newPad(.42, 63)
		p.dust(0, .16, 900, 4200, 2, .02, .1, 1)
		p.glide(.02, .22, 300, 860, .4, 1, .5, .3)
		p.dust(.05, .3, 1100, 2400, .8, .01, .2, .7)
		return p.done(.24, .05)
	},
	"vung_nuoc": func() *clip {
		p := newPad(.6, 64)
		scatter(p, 7, .35, func(t, k float64) { p.dust(t, .12, 800+k*900, 2200, .8, .01, .08, .5+k*.5) })
		for i := range 10 {
			drop(p, .05+float64(i)*.03, 380+420*(p.r.next()+1), .4)
		}
		return p.done(.2, .12)
	},
	"cang": func() *clip { // a line stretched too far
		p := newPad(.13, 65)
		p.glide(0, .12, 1250, 1650, 1, 1, .6, .4, .3)
		return p.done(.07, .05)
	},
	"quay_day": func() *clip {
		p := newPad(.2, 66)
		for i := range 5 {
			p.ring(float64(i)*.034, 2900, .012, 1)
			p.ring(float64(i)*.034, 1700, .01, .6)
		}
		return p.done(.07, .06)
	},
	"dut": func() *clip {
		p := newPad(.5, 67)
		p.ring(0, 2100, .05, 1)
		p.glide(.01, .3, 1500, 240, .5, 1, .4)
		p.dust(0, .05, 4200, 2600, 1, .001, .03, .8)
		return p.done(.24, .04)
	},
	"bat_ca": func() *clip {
		p := newPad(1.1, 68)
		p.dust(0, .2, 800, 2600, .8, .008, .13, .5)
		p.tones("kalimba", .08, .25, 1, a5, d6, f6, a6)
		p.tones("chuong", .08, .3, .4, 0, 0, 0, d7)
		return p.done(.25, 0)
	},
	"hut": func() *clip { p := newPad(.5, 69); p.tones("ken", .15, .13, 1, 247, 208, 175); return p.done(.15, 0) },
	// --- the mine
	"thang": func() *clip { // rungs
		p := newPad(.95, 70)
		for i := range 4 {
			t := float64(i) * .19
			p.ring(t, 250-12*float64(i), .06, 1)
			p.ring(t, 610-20*float64(i), .04, .6)
			p.dust(t, .05, 1700, 900, 1, .002, .03, .5)
		}
		return p.done(.26, .05)
	},
	"day": func() *clip { // a rope that creaks
		p := newPad(1.1, 71)
		for i := range 3 {
			ph := 0.
			p.each(float64(i)*.32, .24, func(t float64) float64 {
				ph += (150 + 420*t + 30*math.Sin(t*90)) / Rate
				return math.Pow(math.Abs(math.Sin(math.Pi*ph)), 12) * .6 * math.Sin(math.Pi*t/.24)
			})
			p.dust(float64(i)*.32+.05, .16, 900, 1600, 1.4, .04, .08, .4)
		}
		return p.done(.2, .05)
	},
	"thang_may": func() *clip { // chain, motor, bell
		p := newPad(1.9, 72)
		for i := range 22 {
			t := float64(i) * .055
			p.ring(t, 1900+300*p.r.next(), .03, .35)
			p.ring(t, 3300, .02, .2)
		}
		p.glide(0, 1.3, 62, 84, 1, 1, .7, .4, .2)
		p.tone("chuong", 1.3, a5, .4, 1.1)
		return p.done(.24, 0)
	},
	"sut": func() *clip { // the floor gives way
		p := newPad(1.7, 73)
		p.thud(0, 62, .4, 1.1)
		scatter(p, 50, .8, func(t, k float64) { p.dust(t, .06, 400+k*2200, 350, 1, .001, .045, .3+k*.7) })
		p.glide(.35, .9, 900, 190, .28, 1, .2)
		p.thud(1.28, 75, .3, 1.3)
		p.dust(1.28, .25, 900, 300, .8, .002, .16, 1)
		return p.done(.4, .03)
	},
	"doi": func() *clip { // a squeak and leather wings
		p := newPad(.5, 74)
		for i := range 4 {
			p.glide(.02+float64(i)*.07, .045, 4600+300*float64(i%2), 3500, .8, 1, .3)
		}
		for i := range 5 {
			p.dust(float64(i)*.085, .05, 500, 900, 1, .015, .03, .8)
		}
		return p.done(.16, .12)
	},
	"ruong": func() *clip {
		p := newPad(1.6, 75)
		ph := 0.
		p.each(0, .32, func(t float64) float64 {
			ph += (120 + 300*t) / Rate
			return math.Pow(math.Abs(math.Sin(math.Pi*ph)), 14) * .5 * math.Sin(math.Pi*t/.32)
		})
		p.thud(.34, 110, .14, .8)
		for i, h := range [6]float64{d5, f5, a5, d6, f6, a6} {
			p.tone("chuong", .42+float64(i)*.075, h, .3, .9)
		}
		return p.done(.27, 0)
	},
	"nguyen": func() *clip { // something that should have stayed shut in
		p := newPad(2.4, 76)
		for _, h := range [4]float64{73.4, 77.8, 110, 116.5} {
			ph := 0.
			p.each(0, 2.3, func(t float64) float64 {
				ph += h * (1 + .01*math.Sin(t*5+h)) / Rate
				return (math.Sin(2*math.Pi*ph) + .5*math.Sin(4*math.Pi*ph) + .3*math.Sin(6*math.Pi*ph)) * .3 * math.Sin(math.Pi*min(1, t/2.3))
			})
		}
		p.tones("chuong", .28, .5, .8, 311, 294, 277, 208)
		return p.done(.3, 0)
	},
	"tim_ra": func() *clip {
		p := newPad(1, 77)
		p.tones("trung", .09, .15, 1, a5, 0, d6, f6)
		return p.done(.24, 0)
	},
	"vang": func() *clip { // a proud moment
		p := newPad(2.2, 78)
		p.tones("trung", .11, .2, 1, d5, f5, a5, d6, 0, a5, d6)
		p.tones("chuong", .11, .5, .8, 0, 0, 0, f6, 0, 0, a6, d7)
		p.tones("tranh", .11, .5, .7, d5, 0, a5, 0, 0, 0, d6)
		return p.done(.3, 0)
	},
	// --- the house
	"nau": func() *clip { // a pot that bubbles
		p := newPad(1.3, 80)
		for i := range 34 {
			drop(p, float64(i)*.035+.01*p.r.next(), 210+110*(p.r.next()+1), .6+.3*p.r.next())
		}
		p.dust(0, 1.2, 1800, 2400, .7, .3, 2, .12)
		for _, t := range [3]float64{.1, .45, .8} { // the lid
			p.ring(t, 1420, .05, .3)
			p.ring(t, 2230, .04, .2)
		}
		return p.done(.24, .04)
	},
	"xao": func() *clip { // hot oil
		p := newPad(1.3, 81)
		p.dust(0, 1.25, 6200, 5200, .6, .03, 1.8, .5)
		scatter(p, 60, 1.1, func(t, k float64) { p.dust(t, .015, 3500+k*4500, 4200, 2.4, .0006, .008, .3+k*.7) })
		return p.done(.17, .05)
	},
	"chum": func() *clip { // the lid of a crock
		p := newPad(.6, 82)
		p.dust(0, .16, 700, 1200, 1.4, .05, .08, .4)
		p.ring(.17, 365, .13, 1)
		p.ring(.17, 880, .07, .5)
		p.ring(.17, 1610, .04, .3)
		p.thud(.17, 120, .1, .7)
		return p.done(.26, .05)
	},
	"dat_do": func() *clip { // furniture put down
		p := newPad(.4, 83)
		p.dust(0, .13, 500, 900, 1.6, .05, .06, .4)
		for _, t := range [2]float64{.12, .19} {
			p.thud(t, 105, .12, 1)
			p.ring(t, 300, .05, .5)
		}
		return p.done(.3, .06)
	},
	"bua_xa": func() *clip { // the carpenters across the yard
		p := newPad(.4, 84)
		p.ring(0, 520, .06, 1)
		p.ring(0, 1240, .035, .5)
		p.thud(0, 170, .06, .6)
		p.dust(.03, .3, 900, 700, .8, .02, .2, .12)
		return p.done(.12, .08)
	},
}

func init() {
	maps.Copy(noises, labour)
	for i, h := range [5]float64{d5, e5, a5, b5, d6} { // strength gathering in a tool, step by step
		noises[fmt.Sprint("don", i+1)] = func() *clip {
			p := newPad(.4, 90+i)
			p.dust(0, .12, 900, 2400+600*float64(i), 2, .05, .05, .3)
			p.tone("trung", .02, h, .12, 1)
			p.tone("chuong", .02, h*2, .12, .3)
			return p.done(.2, 0)
		}
	}
}
