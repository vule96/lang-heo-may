package audio

import "math"

// air is the sound of a place: rain, wind, crickets, waves. It never repeats, because it is made as it goes.
type air struct {
	name, want string
	gain       float64
	t          int
	r          rng
	a, b, c, d low
	p, q       band
	drops      []blip
}

// blip is a small sound inside the air: a drop, a chirp of a bird, one cricket's call.
type blip struct {
	t, d     int
	hz, bend float64
	am       float64 // trembling, per second
	vol, pan float64
	ph       float64
}

func newAir() *air { return &air{r: 4711} }

func (a *air) reset() {
	a.t, a.drops = 0, nil
	a.a, a.b, a.c, a.d = low{}, low{}, low{}, low{}
	a.p, a.q = newBand(600, 1), newBand(1400, 1)
}

func (a *air) fill(L, R []float64, vol float64) {
	if a.want != a.name {
		a.gain -= block / (.8 * Rate)
		if a.gain <= 0 || a.name == "" {
			a.name, a.gain = a.want, 0
			a.reset()
		}
	} else {
		a.gain = min(1, a.gain+block/(1.6*Rate))
	}
	if a.name == "" {
		return
	}
	t := float64(a.t) / Rate
	g := a.gain * vol
	switch a.name {
	case "mua", "bao", "mua_nha":
		hiss, body, wind := .07, .13, 0.
		if a.name == "bao" {
			hiss, body, wind = .11, .26, .7
		}
		if a.name == "mua_nha" { // heard through the roof
			hiss, body = .008, .2
		}
		a.a.k, a.b.k, a.c.k = pole(7000), pole(1900), pole(420)
		sw := .5 + .5*math.Sin(t*.37)*math.Sin(t*.23+1)
		a.p.f = 2 * math.Sin(math.Pi*(260+240*sw)/Rate)
		for i := range L {
			x, y := a.r.next(), a.r.next()
			h := a.a.run(x) - a.b.run(x)
			lo := a.c.run(y)
			_, w, _ := a.p.run(y)
			w *= wind * (.15 + .5*sw) * .2
			L[i] += (h*hiss + lo*body + w) * g
			R[i] += ((x-h)*hiss*.35 + h*hiss*.7 + lo*body*.9 + w*.9) * g
		}
		n := 2
		if a.name == "mua_nha" {
			n = 1
		}
		for range n {
			if (a.r.next()+1)/2 < .16 {
				a.drops = append(a.drops, blip{d: Rate / 45, hz: 900 + 1500*(a.r.next()+1), bend: 5, vol: .012 + .012*(a.r.next()+1), pan: a.r.next()})
			}
		}
	case "gio", "gio_nhe":
		v := .13
		if a.name == "gio" {
			v = .36
		}
		s1, s2 := .5+.5*math.Sin(t*.31+math.Sin(t*.17)*2), .5+.5*math.Sin(t*.43+2+math.Sin(t*.11)*3)
		a.p.f, a.q.f = 2*math.Sin(math.Pi*(190+330*s1)/Rate), 2*math.Sin(math.Pi*(330+520*s2)/Rate)
		for i := range L {
			_, x, _ := a.p.run(a.r.next())
			_, y, _ := a.q.run(a.r.next())
			x, y = x*v*(.2+.8*s1), y*v*.6*(.1+.9*s2)
			L[i] += (x + y*.5) * g
			R[i] += (x*.6 + y) * g
		}
	case "song":
		a.a.k, a.b.k, a.c.k = pole(2600), pole(700), pole(160)
		for i := range L {
			u := t + float64(i)/Rate
			w1, w2 := math.Pow(.5+.5*math.Sin(u*.74), 3), math.Pow(.5+.5*math.Sin(u*.61+2.1), 3)
			x, y := a.r.next(), a.r.next()
			hi, mid, lo := a.a.run(x), a.b.run(y), a.c.run(y)
			L[i] += (hi*.045*w1 + mid*.10*(.25+w1) + lo*.22) * g
			R[i] += (hi*.045*w2 + mid*.10*(.25+w2) + lo*.22) * g
		}
	case "thac":
		a.a.k, a.b.k, a.c.k = pole(3800), pole(900), pole(200)
		for i := range L {
			x, y := a.r.next(), a.r.next()
			hi, mid, lo := a.a.run(x), a.b.run(y), a.c.run(x+y)
			L[i] += (hi*.035 + mid*.085 + lo*.13) * g
			R[i] += (hi*.028 + mid*.095 + lo*.13) * g
		}
	case "de": // three crickets that do not agree
		for k, c := range [3][4]float64{{4350, 1.13, .034, -.6}, {4720, .87, .024, .5}, {3980, 1.61, .018, .1}} {
			if f := math.Mod(t*c[1]+float64(k)*.37, 1); f < block/float64(Rate)*c[1] {
				for j := range 3 {
					a.drops = append(a.drops, blip{t: -j * Rate / 22, d: Rate / 30, hz: c[0], vol: c[2], pan: c[3]})
				}
			}
		}
		a.c.k = pole(300)
		for i := range L {
			x := a.c.run(a.r.next()) * .03 * g
			L[i] += x
			R[i] += x
		}
	case "ve": // cicadas: a dry shimmer that swells and dies
		a.p.f, a.q.f = 2*math.Sin(math.Pi*5200/Rate), 2*math.Sin(math.Pi*6400/Rate)
		a.p.q, a.q.q = 1./7, 1./9
		s1, s2 := math.Pow(.5+.5*math.Sin(t*.42), 2), math.Pow(.5+.5*math.Sin(t*.33+2.5), 2)
		for i := range L {
			u := t + float64(i)/Rate
			_, x, _ := a.p.run(a.r.next())
			_, y, _ := a.q.run(a.r.next())
			x *= .034 * (.12 + s1) * (.55 + .45*math.Sin(2*math.Pi*96*u))
			y *= .027 * (.12 + s2) * (.55 + .45*math.Sin(2*math.Pi*83*u))
			L[i] += (x + y*.35) * g
			R[i] += (x*.35 + y) * g
		}
	case "hang": // the breath of a cave, and drops that echo
		a.c.k = pole(110)
		for i := range L {
			x := a.c.run(a.r.next()) * .16 * (.7 + .3*math.Sin(t*.5)) * g
			L[i] += x
			R[i] += x * .9
		}
		if (a.r.next()+1)/2 < block/float64(Rate)/1.5 {
			pan, hz := a.r.next()*.8, 850+500*(a.r.next()+1)
			for j, v := range [4]float64{.05, .022, .011, .005} {
				a.drops = append(a.drops, blip{t: -j * Rate * 29 / 100, d: Rate / 26, hz: hz, bend: 8, vol: v, pan: pan * float64(1-2*(j%2))})
			}
		}
	case "chim": // now and then a bird
		if (a.r.next()+1)/2 < block/float64(Rate)/2.6 {
			pan, base := a.r.next()*.8, 2300+900*(a.r.next()+1)
			vol := .022 + .024*(a.r.next()+1)
			switch int((a.r.next() + 1) * 2) {
			case 0: // two notes, again and again
				for j := range 4 {
					a.drops = append(a.drops, blip{t: -j * Rate / 5, d: Rate / 9, hz: base * [2]float64{1.25, 1}[j%2], bend: -.6, vol: vol, pan: pan})
				}
			case 1: // a trill
				for j := range 9 {
					a.drops = append(a.drops, blip{t: -j * Rate / 14, d: Rate / 19, hz: base * 1.3, bend: 3, vol: vol * .8, pan: pan})
				}
			default: // a long whistle that falls
				a.drops = append(a.drops, blip{d: Rate / 3, hz: base * 1.2, bend: -.8, am: 14, vol: vol, pan: pan}, blip{t: -Rate / 2, d: Rate / 4, hz: base, bend: .7, vol: vol * .8, pan: pan})
			}
		}
	}
	for i := 0; i < len(a.drops); i++ {
		b := &a.drops[i]
		l, r := math.Cos((b.pan+1)*math.Pi/4)*g, math.Sin((b.pan+1)*math.Pi/4)*g
		for j := range L {
			if b.t >= 0 && b.t < b.d {
				u := float64(b.t) / Rate
				b.ph += b.hz * (1 + b.bend*u) / Rate
				x := math.Sin(2*math.Pi*b.ph) * b.vol * math.Sin(math.Pi*math.Pow(float64(b.t)/float64(b.d), .5))
				if b.am > 0 {
					x *= .7 + .3*math.Sin(2*math.Pi*b.am*u)
				}
				L[j] += x * l
				R[j] += x * r
			}
			b.t++
		}
		if b.t >= b.d {
			a.drops = append(a.drops[:i], a.drops[i+1:]...)
			i--
		}
	}
	a.t += len(L)
}
