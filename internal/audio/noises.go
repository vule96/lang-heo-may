package audio

import "math"

// clip is a finished noise. wander = how much its pitch differs from one time to the next.
type clip struct {
	s      []float32
	vol    float64
	wander float64
}

// pad is the bench where noises are put together.
type pad struct {
	s []float64
	r rng
}

func newPad(sec float64, seed int) *pad {
	return &pad{make([]float64, int(sec*Rate)), rng(seed*7919 + 1)}
}

func (p *pad) done(vol, wander float64) *clip {
	top := 1e-9
	for _, v := range p.s {
		top = max(top, math.Abs(v))
	}
	c := &clip{make([]float32, len(p.s)), vol, wander}
	n := len(p.s)
	for i, v := range p.s {
		c.s[i] = float32(v / top * min(1, float64(n-i)/200))
	}
	return c
}

// each runs f over the samples from t0 for d seconds, t counted from t0.
func (p *pad) each(t0, d float64, f func(t float64) float64) {
	a := int(t0 * Rate)
	for i := a; i < min(len(p.s), a+int(d*Rate)); i++ {
		p.s[i] += f(float64(i-a) / Rate)
	}
}

// ring: a struck partial.
func (p *pad) ring(t0, hz, t60, vol float64) {
	p.each(t0, t60*1.2, func(t float64) float64 {
		return vol * math.Sin(2*math.Pi*hz*t) * math.Exp(-t*6.9/t60) * min(1, t*2000)
	})
}

// glide: a tone sliding from hz to hz2 with n partials.
func (p *pad) glide(t0, d, hz, hz2, vol float64, part ...float64) {
	ph := 0.
	p.each(t0, d, func(t float64) float64 {
		k := t / d
		ph += hz * math.Pow(hz2/hz, k) / Rate
		s := 0.
		for i, a := range part {
			s += a * math.Sin(2*math.Pi*ph*float64(i+1))
		}
		return s * vol * math.Sin(math.Pi*math.Pow(k, .6))
	})
}

// dust: filtered noise; the filter slides from hz to hz2; the loudness rises for a seconds and dies in t60.
func (p *pad) dust(t0, d, hz, hz2, q, attack, t60, vol float64) {
	b := newBand(hz, q)
	n := 0
	p.each(t0, d, func(t float64) float64 {
		if n++; n&31 == 1 {
			b.f = 2 * math.Sin(math.Pi*min(hz*math.Pow(hz2/hz, t/d), Rate/6.5)/Rate)
		}
		_, x, _ := b.run(p.r.next())
		return x * vol * min(1, t/attack) * math.Exp(-max(0, t-attack)*6.9/t60)
	})
}

// thud: a short low blow.
func (p *pad) thud(t0, hz, t60, vol float64) {
	ph := 0.
	p.each(t0, t60, func(t float64) float64 {
		ph += hz * (1 + 1.4*math.Exp(-t*60)) / Rate
		return vol * math.Sin(2*math.Pi*ph) * math.Exp(-t*6.9/t60)
	})
}

// tone plays one note of an instrument.
func (p *pad) tone(name string, t0, hz, d, vol float64) {
	in := band_[name]
	v := &voice{kind: in, hz: hz, vel: vol, dur: int(d * Rate), noise: rng(int(hz) + 5)}
	in.play(v)
	for a := int(t0 * Rate); a < len(p.s); a += block {
		b := min(len(p.s), a+block)
		if !in.fill(v, p.s[a:b]) {
			return
		}
		v.age += b - a
	}
}

func (p *pad) tones(name string, gap, d, vol float64, hz ...float64) {
	for i, h := range hz {
		if h > 0 {
			p.tone(name, float64(i)*gap, h, d, vol)
		}
	}
}

func scatter(p *pad, n int, d float64, f func(t, k float64)) { // n small events, denser at the start
	for i := 0; i < n; i++ {
		k := (p.r.next() + 1) / 2
		f(d*k*k, (p.r.next()+1)/2)
	}
}

const ( // the notes the interface sings in: the same scale as the music
	d5, e5, f5, a5, b5 = 587.3, 659.3, 740., 880., 987.8
	d6, e6, f6, a6, d7 = 1174.7, 1318.5, 1480., 1760., 2349.3
)

func step(seed int, hz, hz2, q, t60, low float64) func() *clip {
	return func() *clip {
		p := newPad(.16, seed)
		p.dust(0, .15, hz, hz2, q, .006, t60, 1)
		p.dust(.045, .10, hz*1.2, hz2, q, .006, t60*.7, .5)
		p.thud(0, low, .06, .5)
		return p.done(.13, .12)
	}
}

func speech(hz, formant float64) func() *clip {
	return func() *clip {
		p := newPad(.085, int(hz))
		p.glide(0, .08, hz*1.06, hz*.96, 1, 1, .7*formant, .5, .35*formant, .2, .1)
		return p.done(.10, .16)
	}
}

// noises are made once, at the start.
var noises = map[string]func() *clip{
	// --- the interface
	"chu":    func() *clip { p := newPad(.03, 1); p.ring(0, 1250, .02, 1); return p.done(.05, .05) },
	"chon":   func() *clip { p := newPad(.09, 2); p.tone("trung", 0, a5, .05, 1); return p.done(.16, .01) },
	"dong_y": func() *clip { p := newPad(.5, 3); p.tones("kalimba", .055, .2, 1, a5, d6); return p.done(.22, 0) },
	"sai":    func() *clip { p := newPad(.36, 4); p.tones("ken", .11, .09, 1, 233, 185); return p.done(.16, 0) },
	"mo": func() *clip {
		p := newPad(.5, 5)
		p.dust(0, .09, 900, 2600, 1.2, .02, .08, .35)
		p.tones("trung", .05, .1, 1, d5, a5, d6)
		return p.done(.2, 0)
	},
	"dong": func() *clip {
		p := newPad(.45, 6)
		p.dust(0, .08, 2200, 800, 1.2, .01, .07, .3)
		p.tones("trung", .05, .1, 1, a5, d5)
		return p.done(.17, 0)
	},
	"dat": func() *clip {
		p := newPad(.14, 7)
		p.thud(0, 190, .09, 1)
		p.dust(0, .05, 1500, 900, 1, .002, .04, .4)
		return p.done(.2, .06)
	},
	"tha": func() *clip {
		p := newPad(.32, 8)
		p.thud(0, 130, .13, 1)
		p.ring(0, 410, .07, .5)
		p.thud(.11, 150, .1, .5)
		p.dust(0, .16, 1200, 700, 1, .004, .1, .5)
		return p.done(.3, .06)
	},
	"giay": func() *clip {
		p := newPad(.42, 9)
		scatter(p, 26, .34, func(t, k float64) { p.dust(t, .03, 3200+k*3600, 4200, 1.4, .003, .02, .3+k*.7) })
		return p.done(.17, .08)
	},
	"quen": func() *clip {
		p := newPad(1, 10)
		p.tones("kalimba", .085, .3, 1, d5, f5, a5, d6)
		return p.done(.24, 0)
	},
	"thich": func() *clip {
		p := newPad(1.3, 11)
		p.tones("chuong", .06, .3, 1, a5, d6, f6, a6, d7)
		return p.done(.22, 0)
	},
	"tim": func() *clip { p := newPad(1.2, 12); p.tones("chuong", .11, .3, 1, f6, a6); return p.done(.2, 0) },
	"qua": func() *clip {
		p := newPad(1.5, 13)
		p.tones("kalimba", .1, .3, 1, d5, a5, d6, 0, f6)
		p.tones("chuong", .1, .3, .6, 0, 0, d6, 0, a6)
		return p.done(.26, 0)
	},
	"tien": func() *clip {
		p := newPad(.7, 14)
		for i, t := range [5]float64{0, .05, .11, .16, .25} {
			h := 2900 + 420*float64(i%3)
			p.ring(t, h, .22, 1)
			p.ring(t, h*1.53, .14, .7)
			p.ring(t, h*2.41, .08, .4)
		}
		return p.done(.17, .03)
	},
	"bong":    func() *clip { p := newPad(.13, 15); p.glide(0, .1, 380, 900, 1, 1, .2); return p.done(.18, .05) },
	"noi_nam": speech(150, 1), "noi_nu": speech(262, .8), "noi_tre": speech(370, .6),
	// --- the day
	"ngu": func() *clip {
		p := newPad(2.6, 16)
		p.tones("chuong", .3, .5, 1, f6, d6, a5, f5, d5)
		return p.done(.22, 0)
	},
	"ga_gay": func() *clip { // ò ó o o
		p := newPad(1.75, 17)
		crow := func(t0, d, h0, h1, h2, vol float64) {
			ph, rough := 0., newBand(1700, 1.6)
			p.each(t0, d, func(t float64) float64 {
				k := t / d
				h := h0 + (h1-h0)*smooth(k*2.2)
				if k > .5 {
					h = h1 + (h2-h1)*smooth((k-.5)*2)
				}
				ph += h * (1 + .012*math.Sin(2*math.Pi*31*t)) / Rate
				s := 0.
				for i := 1; i < 9; i++ {
					s += math.Sin(2*math.Pi*ph*float64(i)) / float64(i) * (1 + 1.3*math.Exp(-math.Pow((h*float64(i)-1900)/700, 2)))
				}
				_, b, _ := rough.run(p.r.next())
				return (s + b*.25) * vol * min(1, t*50) * min(1, (d-t)*14)
			})
		}
		crow(0, .17, 520, 700, 660, .7)
		crow(.21, .20, 700, 900, 840, .85)
		crow(.45, .24, 780, 1010, 930, .95)
		crow(.73, .85, 860, 1060, 560, 1)
		return p.done(.17, .04)
	},
	"ngat": func() *clip {
		p := newPad(1.1, 18)
		p.glide(0, .7, 520, 130, 1, 1, .3, .1)
		p.thud(.72, 80, .3, 1.2)
		return p.done(.3, 0)
	},
	"choang": func() *clip { // the world goes round
		p := newPad(1.7, 21)
		ph := 0.
		p.each(0, 1.7, func(t float64) float64 {
			ph += (420 - 170*t + 46*math.Sin(2*math.Pi*3.1*t)) / Rate
			return (math.Sin(2*math.Pi*ph) + .35*math.Sin(4.01*math.Pi*ph)) * min(1, t*5) * min(1, (1.7-t)*1.6)
		})
		p.dust(0, 1.6, 300, 900, 1.5, .5, .9, .5)
		return p.done(.2, 0)
	},
	"khuyu": func() *clip { // knees on the ground
		p := newPad(.4, 22)
		p.thud(0, 104, .16, 1)
		p.dust(.01, .2, 1100, 500, 1, .01, .12, .5)
		return p.done(.3, .04)
	},
	"nga": func() *clip { // and all of him
		p := newPad(.8, 23)
		p.thud(0, 64, .34, 1.3)
		p.thud(.08, 92, .2, .6)
		p.dust(0, .5, 620, 220, 1, .012, .3, .7)
		return p.done(.42, .03)
	},
	"nem_giuong": func() *clip { // a mattress takes him in: something soft, then the springs
		p := newPad(.7, 26)
		p.thud(0, 88, .22, 1)
		p.dust(0, .3, 900, 380, 1, .01, .18, .7)
		p.glide(.05, .09, 260, 420, .22, 1, .4)
		p.glide(.17, .09, 400, 300, .16, 1, .4)
		p.glide(.29, .08, 300, 390, .10, 1, .4)
		return p.done(.28, .03)
	},
	"chan_keo": func() *clip { // a quilt pulled up
		p := newPad(.5, 27)
		p.dust(0, .22, 1400, 2600, 1.2, .08, .1, .8)
		p.dust(.18, .26, 2300, 1200, 1.2, .05, .16, .7)
		return p.done(.14, .05)
	},
	"ngap": func() *clip { // a long yawn
		p := newPad(1.5, 24)
		p.glide(.02, .5, 210, 330, .8, 1, .5, .3, .1)
		p.glide(.45, .95, 330, 150, 1, 1, .45, .25, .1)
		p.dust(0, 1.4, 700, 1500, 1.4, .5, .6, .35)
		return p.done(.17, .05)
	},
	"tho": func() *clip { // out of breath
		p := newPad(.95, 25)
		p.dust(0, .3, 1300, 2100, 2, .16, .12, .8)
		p.dust(.42, .5, 1700, 800, 2, .1, .32, 1)
		return p.done(.12, .06)
	},
	"tim_dap": func() *clip {
		p := newPad(.5, 26)
		p.thud(0, 58, .14, 1)
		p.thud(.19, 50, .16, .75)
		return p.done(.26, 0)
	},
	"chuong": func() *clip { // the temple bell
		p := newPad(5.2, 19)
		for i, m := range [7][3]float64{{1, 1, 5}, {2.01, .6, 3.6}, {2.42, .5, 3}, {3.02, .35, 2.2}, {4.1, .3, 1.6}, {5.4, .2, 1}, {.5, .5, 5}} {
			p.ring(0, 214*m[0]*(1+float64(i)*.0004), m[2], m[1])
		}
		p.dust(0, .1, 700, 500, 1, .002, .06, .8)
		return p.done(.3, 0)
	},
	"bat_tivi": func() *clip {
		p := newPad(.5, 20)
		p.ring(0, 2100, .012, .8)
		p.dust(.02, .38, 5200, 2600, .8, .01, .3, .5)
		p.glide(.03, .2, 300, 1500, .25, 1)
		return p.done(.14, 0)
	},
	"cua": func() *clip {
		p := newPad(.55, 21)
		ph := 0.
		p.each(0, .3, func(t float64) float64 { // hinge
			ph += (210 + 260*t/.3 + 40*math.Sin(t*70)) / Rate
			return math.Pow(math.Abs(math.Sin(math.Pi*ph)), 14) * .5 * math.Sin(math.Pi*t/.3)
		})
		p.thud(.32, 120, .14, 1)
		p.ring(.32, 330, .06, .4)
		return p.done(.24, .06)
	},
	"cua_khoa": func() *clip {
		p := newPad(.42, 22)
		for i := range 4 {
			t := float64(i) * .085
			p.ring(t, 380, .04, 1)
			p.ring(t, 950, .03, .6)
			p.dust(t, .04, 2600, 1800, 1.5, .002, .03, .7)
		}
		return p.done(.26, .04)
	},
	"chan_co": step(30, 2300, 1500, .9, .06, 120), "chan_dat": step(31, 1100, 700, .9, .05, 100), "chan_tuyet": step(33, 3600, 2200, 1.6, .09, 90),
	"chan_go": func() *clip {
		p := newPad(.13, 32)
		p.ring(0, 240, .05, 1)
		p.ring(0, 520, .03, .5)
		p.dust(0, .04, 1500, 900, 1, .002, .03, .4)
		return p.done(.12, .14)
	},
	// --- tools
	"vung": func() *clip {
		p := newPad(.24, 40)
		p.dust(0, .22, 700, 2600, 2.2, .09, .1, 1)
		return p.done(.16, .08)
	},
	"cuoc": func() *clip {
		p := newPad(.32, 41)
		p.dust(0, .07, 900, 2200, 2, .04, .03, .25)
		p.thud(.06, 92, .16, 1)
		p.dust(.06, .2, 1300, 500, .8, .003, .13, 1)
		scatter(p, 9, .16, func(t, k float64) { p.dust(.1+t, .02, 1800+k*1500, 1500, 1.5, .002, .015, .3) })
		return p.done(.34, .1)
	},
	"cham": func() *clip {
		p := newPad(.4, 42)
		p.ring(0, 1480, .22, 1)
		p.ring(0, 2310, .16, .6)
		p.ring(0, 3890, .08, .4)
		p.thud(0, 160, .07, .7)
		return p.done(.2, .05)
	},
	"liem": func() *clip {
		p := newPad(.26, 43)
		p.dust(0, .14, 1800, 5200, 2.4, .06, .06, 1)
		scatter(p, 12, .12, func(t, k float64) { p.dust(.07+t, .02, 3000+k*2500, 2600, 1.6, .002, .014, .4) })
		return p.done(.2, .1)
	},
	"riu": func() *clip {
		p := newPad(.3, 44)
		p.thud(0, 150, .1, 1)
		p.ring(0, 340, .07, .8)
		p.ring(0, 790, .045, .5)
		p.dust(0, .1, 2600, 1100, 1, .001, .05, .9)
		return p.done(.34, .08)
	},
	"bua": func() *clip {
		p := newPad(.34, 45)
		p.thud(0, 170, .07, .8)
		p.ring(0, 1890, .11, .7)
		p.ring(0, 2740, .08, .5)
		p.dust(0, .12, 3000, 1400, .9, .001, .06, .9)
		scatter(p, 7, .2, func(t, k float64) { p.dust(.05+t, .02, 2400+k*2500, 2000, 2, .001, .012, .3) })
		return p.done(.3, .08)
	},
	"vo_riu": func() *clip {
		p := newPad(.75, 46)
		scatter(p, 22, .4, func(t, k float64) {
			p.dust(t, .05, 900+k*2300, 700, 1.4, .001, .03, .5+k*.5)
			p.ring(t, 260+k*500, .04, .4)
		})
		p.thud(.3, 78, .3, 1.2)
		p.thud(.42, 100, .2, .7)
		return p.done(.38, .05)
	},
	"vo_bua": func() *clip {
		p := newPad(.8, 47)
		p.thud(0, 70, .3, 1.1)
		scatter(p, 34, .55, func(t, k float64) { p.dust(t, .05, 500+k*2600, 500, 1.1, .001, .035, .4+k*.6) })
		return p.done(.38, .06)
	},
	"can": func() *clip {
		p := newPad(.4, 48)
		p.ring(0, 620, .16, 1)
		p.ring(0, 1390, .1, .5)
		drop(p, .13, 900, .4)
		drop(p, .24, 1200, .3)
		return p.done(.2, .05)
	},
	"tuoi": func() *clip {
		p := newPad(.62, 49)
		p.dust(0, .5, 3400, 2500, .7, .06, .5, .5)
		for i := range 26 {
			drop(p, .02+float64(i)*.018, 900+700*(p.r.next()+1), .5)
		}
		return p.done(.2, .06)
	},
	"muc_nuoc": func() *clip {
		p := newPad(.95, 50)
		p.dust(0, .35, 900, 2600, .8, .03, .3, 1)
		for i := range 20 {
			drop(p, .08+float64(i)*.036, 420+float64(i)*32+120*p.r.next(), .7)
		}
		return p.done(.26, .05)
	},
	"gieo": func() *clip {
		p := newPad(.4, 51)
		p.dust(0, .14, 1400, 3200, 1.6, .06, .07, .5)
		scatter(p, 40, .26, func(t, k float64) { p.dust(.06+t, .012, 3800+k*3400, 4200, 3, .0006, .008, .5+k*.5) })
		return p.done(.16, .08)
	},
	"go": func() *clip {
		p := newPad(.5, 52)
		for _, t := range [2]float64{0, .2} {
			p.ring(t, 420, .06, 1)
			p.ring(t, 1010, .04, .6)
			p.dust(t, .04, 2600, 1500, 1.2, .001, .03, .7)
		}
		return p.done(.3, .05)
	},
	"hai": func() *clip {
		p := newPad(.4, 53)
		p.dust(0, .06, 2600, 1800, 1.4, .012, .03, .5)
		p.glide(.03, .07, 420, 980, .9, 1, .15)
		p.tone("kalimba", .08, d6, .2, .8)
		return p.done(.24, .04)
	},
	"an": func() *clip {
		p := newPad(.62, 54)
		for i := range 3 {
			t := float64(i) * .19
			scatter(p, 9, .07, func(u, k float64) { p.dust(t+u, .025, 1500+k*2200, 1200, 1.2, .001, .02, .4+k*.6) })
			p.thud(t, 170, .05, .5)
		}
		return p.done(.24, .06)
	},
	"sam": func() *clip {
		p := newPad(4.2, 55)
		var a, b low
		a.k, b.k = pole(150), pole(70)
		p.each(0, 4.2, func(t float64) float64 {
			n := p.r.next()
			roll := .55 + .45*math.Sin(t*5.1+math.Sin(t*2.3)*2)
			return (a.run(n)*.8*math.Exp(-t*2.6) + b.run(n)*2.2*roll*math.Exp(-t*.95)) * min(1, t*60)
		})
		scatter(p, 16, .3, func(t, k float64) { p.dust(t, .06, 500+k*1200, 300, .8, .001, .05, .10) })
		return p.done(.5, .1)
	},
}

// drop is a bubble of water: a tone that rises as the bubble shrinks.
func drop(p *pad, t0, hz, vol float64) {
	ph := 0.
	p.each(t0, .05, func(t float64) float64 {
		ph += hz * (1 + t*9) / Rate
		return vol * math.Sin(2*math.Pi*ph) * math.Exp(-t*90)
	})
}
