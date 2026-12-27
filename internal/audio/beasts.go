package audio

import (
	"maps"
	"math"
)

// curve is a line through points {when 0..1, value}, rounded at the corners.
type curve [][2]float64

func (c curve) at(k float64) float64 {
	for i := 1; i < len(c); i++ {
		if a, b := c[i-1], c[i]; k <= b[0] {
			return a[1] + (b[1]-a[1])*smooth((k-a[0])/max(1e-6, b[0]-a[0]))
		}
	}
	return c[len(c)-1][1]
}

// throat is how an animal sounds: the pitch, the two resonances of its mouth as it opens, how it trembles and how hoarse it is.
type throat struct {
	d            float64
	hz, f1, f2   curve
	loud         curve
	shake, speed float64 // depth and rate of the tremble
	hoarse, air  float64
}

// cry sings a throat into the pad.
func (p *pad) cry(t0, vol float64, q throat) {
	ph, breath, grit := 0., newBand(1600, 1.2), low{k: pole(90)}
	p.each(t0, q.d, func(t float64) float64 {
		k := t / q.d
		w := math.Sin(2 * math.Pi * q.speed * t)
		hz := q.hz.at(k) * (1 + q.shake*.12*w + q.hoarse*grit.run(p.r.next())*2)
		ph += hz / Rate
		a, b, s := q.f1.at(k), q.f2.at(k), 0.
		for i := 1.; i < 46 && hz*i < 7000; i++ {
			f := hz * i
			g := .05 + math.Exp(-math.Pow((f-a)/(90+a*.22), 2)) + .7*math.Exp(-math.Pow((f-b)/(130+b*.14), 2))
			s += g / math.Sqrt(i) * math.Sin(2*math.Pi*ph*i)
		}
		_, n, _ := breath.run(p.r.next())
		return vol * q.loud.at(k) * (1 - q.shake*(.5+.5*w)) * (s + n*q.air)
	})
}

var swell = curve{{0, 0}, {.12, 1}, {.7, .9}, {1, 0}}

// peep is a very young bird.
func (p *pad) peep(t0, hz, vol float64) {
	p.glide(t0, .075, hz*.8, hz*1.25, vol, 1, .15)
	p.glide(t0+.05, .06, hz*1.25, hz*.7, vol*.8, 1, .15)
}

// beasts are the voices of the farm and the work with animals.
var beasts = map[string]func() *clip{
	"bo": func() *clip { // ùm… bò…
		p := newPad(1.75, 201)
		p.cry(0, 1, throat{d: 1.7, hz: curve{{0, 88}, {.3, 128}, {.7, 122}, {1, 78}}, f1: curve{{0, 230}, {.25, 260}, {.5, 520}, {.85, 480}, {1, 300}}, f2: curve{{0, 700}, {.5, 980}, {1, 760}}, loud: swell, hoarse: .35, air: .1})
		return p.done(.2, .1)
	},
	"trau": func() *clip { // nghé… ọ…
		p := newPad(1.5, 202)
		p.cry(0, 1, throat{d: 1.45, hz: curve{{0, 150}, {.25, 172}, {.45, 118}, {1, 74}}, f1: curve{{0, 340}, {.3, 620}, {.5, 420}, {1, 300}}, f2: curve{{0, 1500}, {.3, 1300}, {.55, 820}, {1, 700}}, loud: swell, hoarse: .7, air: .25})
		return p.done(.2, .08)
	},
	"em_be": func() *clip { // oa… oa…
		p := newPad(2.1, 231)
		for i := range 3 {
			k := float64(i)
			p.cry(k*.66, 1-k*.1, throat{d: .56, hz: curve{{0, 380}, {.25, 520 + k*18}, {.7, 470}, {1, 330}}, f1: curve{{0, 600}, {.3, 1050}, {1, 760}}, f2: curve{{0, 1500}, {.3, 1950}, {1, 1500}}, loud: swell, shake: .1, speed: 9, hoarse: .5, air: .14})
		}
		return p.done(.16, .04)
	},
	"de": func() *clip { // be he he
		p := newPad(.95, 203)
		p.cry(0, 1, throat{d: .92, hz: curve{{0, 300}, {.2, 370}, {1, 300}}, f1: curve{{0, 320}, {.15, 780}, {1, 700}}, f2: curve{{0, 1500}, {.2, 1950}, {1, 1700}}, loud: swell, shake: .62, speed: 11, hoarse: .4, air: .12})
		return p.done(.15, .12)
	},
	"cuu": func() *clip { // be… e…
		p := newPad(1.15, 204)
		p.cry(0, 1, throat{d: 1.1, hz: curve{{0, 215}, {.2, 252}, {1, 205}}, f1: curve{{0, 300}, {.18, 640}, {1, 560}}, f2: curve{{0, 1200}, {.2, 1560}, {1, 1380}}, loud: swell, shake: .45, speed: 7.5, hoarse: .5, air: .15})
		return p.done(.16, .1)
	},
	"ngua": func() *clip { // hí hí hí, and a snort
		p := newPad(1.95, 205)
		p.cry(0, 1, throat{d: 1.35, hz: curve{{0, 620}, {.14, 1050}, {.5, 780}, {1, 380}}, f1: curve{{0, 900}, {1, 700}}, f2: curve{{0, 2300}, {1, 1800}}, loud: curve{{0, 0}, {.08, 1}, {.6, .8}, {1, 0}}, shake: .55, speed: 12.5, hoarse: .5, air: .35})
		for i := range 6 {
			p.dust(1.42+float64(i)*.045, .07, 420, 300, 1.2, .01, .05, .8-float64(i)*.1)
		}
		return p.done(.17, .08)
	},
	"gau": func() *clip { // gâu gâu
		p := newPad(.55, 206)
		for i, t := range [2]float64{0, .24} {
			p.cry(t, 1-.15*float64(i), throat{d: .17, hz: curve{{0, 260}, {.25, 460}, {1, 210}}, f1: curve{{0, 500}, {.3, 900}, {1, 480}}, f2: curve{{0, 1200}, {.3, 1700}, {1, 1000}}, loud: curve{{0, 0}, {.08, 1}, {.5, .7}, {1, 0}}, hoarse: 1.1, air: .8})
			p.dust(t, .05, 900, 1500, 1, .004, .04, .8)
		}
		return p.done(.17, .1)
	},
	"meo": func() *clip { // m e o
		p := newPad(.8, 207)
		p.cry(0, 1, throat{d: .75, hz: curve{{0, 430}, {.3, 700}, {.6, 640}, {1, 400}}, f1: curve{{0, 380}, {.35, 1050}, {.7, 760}, {1, 420}}, f2: curve{{0, 2300}, {.35, 1900}, {.7, 1200}, {1, 820}}, loud: curve{{0, 0}, {.25, .8}, {.45, 1}, {1, 0}}, hoarse: .12, air: .06})
		return p.done(.13, .14)
	},
	"cuc_tac": func() *clip { // cục cục cục tác
		p := newPad(1.05, 208)
		for i, t := range [3]float64{0, .17, .32} {
			p.cry(t, .7, throat{d: .09, hz: curve{{0, 420 + 20*float64(i)}, {1, 300}}, f1: curve{{0, 800}, {1, 600}}, f2: curve{{0, 1700}, {1, 1400}}, loud: curve{{0, 0}, {.15, 1}, {1, 0}}, hoarse: .6, air: .4})
		}
		p.cry(.5, 1, throat{d: .42, hz: curve{{0, 420}, {.25, 760}, {.7, 700}, {1, 420}}, f1: curve{{0, 900}, {.3, 1500}, {1, 900}}, f2: curve{{0, 2200}, {1, 2500}}, loud: curve{{0, 0}, {.15, 1}, {.6, .7}, {1, 0}}, hoarse: .8, air: .3})
		return p.done(.12, .12)
	},
	"cap_cap": func() *clip { // cạp cạp cạp
		p := newPad(.75, 209)
		for i, t := range [3]float64{0, .22, .44} {
			p.cry(t, 1-.2*float64(i), throat{d: .17, hz: curve{{0, 330}, {.3, 290}, {1, 210}}, f1: curve{{0, 700}, {.3, 1250}, {1, 800}}, f2: curve{{0, 2100}, {.3, 2700}, {1, 2000}}, loud: curve{{0, 0}, {.1, 1}, {.6, .8}, {1, 0}}, hoarse: 1.2, air: .25})
		}
		return p.done(.13, .1)
	},
	"cuc_tac_con": func() *clip { // chiêm chiếp
		p := newPad(.6, 210)
		for i, t := range [4]float64{0, .15, .27, .42} {
			p.peep(t, 3300+180*float64(i%3), 1)
		}
		return p.done(.07, .1)
	},
	"cap_cap_con": func() *clip {
		p := newPad(.5, 211)
		for i, t := range [3]float64{0, .15, .31} {
			p.peep(t, 2350-120*float64(i), 1)
		}
		return p.done(.07, .1)
	},

	// --- the work
	"vat_sua": func() *clip {
		p := newPad(.85, 220)
		for i, t := range [4]float64{0, .2, .4, .6} {
			p.dust(t, .15, 2600, 4600-300*float64(i), 2.2, .03, .09, 1)
			p.ring(t+.03, 1350-90*float64(i), .06, .16)
		}
		return p.done(.14, .06)
	},
	"xen": func() *clip {
		p := newPad(.75, 221)
		for _, t := range [4]float64{0, .17, .34, .51} {
			p.dust(t, .07, 3200, 5200, 3, .02, .04, 1)
			p.ring(t+.065, 3900, .035, .5)
			p.ring(t+.065, 2700, .03, .4)
		}
		return p.done(.12, .06)
	},
	"chai": func() *clip {
		p := newPad(.7, 222)
		for i, t := range [3]float64{0, .22, .44} {
			p.dust(t, .2, 1500+250*float64(i), 2700, .9, .07, .1, 1)
		}
		return p.done(.13, .1)
	},
	"uong": func() *clip {
		p := newPad(.55, 223)
		for i, t := range [3]float64{0, .17, .34} {
			p.glide(t, .1, 190+15*float64(i), 330, 1, 1, .3)
			drop(p, t+.05, 520, .3)
		}
		return p.done(.17, .08)
	},
	"chuong_dan": func() *clip { // the bell on its post, twice
		p := newPad(2.3, 224)
		for i, t := range [2]float64{0, .42} {
			v := 1 - .25*float64(i)
			for _, r := range [5][3]float64{{784, 1.7, 1}, {1568, 1.1, .5}, {1881, .8, .45}, {2352, .6, .3}, {3340, .25, .25}} {
				p.ring(t, r[0], r[1], r[2]*v)
			}
			p.dust(t, .02, 3000, 2500, 1, .002, .015, .6)
		}
		return p.done(.16, .02)
	},
	"vo_ngua": func() *clip { // lộp cộp
		p := newPad(.26, 225)
		for i, t := range [2]float64{0, .11} {
			p.thud(t, 175-25*float64(i), .05, 1)
			p.ring(t, 640-110*float64(i), .022, .5)
			p.dust(t, .05, 700, 500, 1, .003, .035, .5)
		}
		return p.done(.15, .1)
	},
	"huyt": func() *clip {
		p := newPad(.8, 226)
		p.glide(0, .2, 1700, 2350, 1, 1, .05)
		p.glide(.23, .5, 2350, 1500, 1, 1, .05)
		p.dust(0, .75, 2100, 2000, 5, .05, .7, .16)
		return p.done(.12, .02)
	},
	"may_xot": func() *clip { // a crank and a whisk, then ready
		p := newPad(1.75, 227)
		for i := range 11 {
			t := float64(i) * .1
			p.dust(t, .09, 1900, 2900, 1.4, .03, .05, .8)
			p.ring(t, 1500+float64(i%2)*260, .02, .4)
		}
		p.tone("chuong", 1.15, a6, .3, .7)
		return p.done(.17, .02)
	},
	"may_pho_mai": func() *clip {
		p := newPad(1.8, 228)
		for i := range 5 {
			t := float64(i) * .23
			p.thud(t, 82, .12, 1)
			p.dust(t+.1, .12, 700, 420, 1, .02, .08, .6)
		}
		p.tone("chuong", 1.2, e6, .3, .8)
		return p.done(.18, .02)
	},
	"may_len": func() *clip {
		p := newPad(1.75, 229)
		for i := range 22 {
			p.ring(float64(i)*.05, 2100+float64(i%3)*160, .014, .7)
		}
		p.dust(0, 1.1, 420, 520, .8, .2, 1.2, .5)
		p.tone("chuong", 1.15, f6, .3, .8)
		return p.done(.16, .02)
	},
	"khung_cui": func() *clip { // the shuttle and the reed
		p := newPad(1.9, 230)
		for i := range 4 {
			t := float64(i) * .33
			p.dust(t, .13, 900, 2200, 1.6, .05, .06, .5)
			p.ring(t+.15, 410, .05, 1)
			p.ring(t+.15, 980, .03, .5)
			p.thud(t+.15, 120, .06, .7)
		}
		p.tone("chuong", 1.36, d6, .3, .7)
		return p.done(.18, .02)
	},
}

func init() { maps.Copy(noises, beasts) }
