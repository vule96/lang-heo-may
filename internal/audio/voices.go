package audio

import "math"

// voice is one note of one instrument while it sounds.
type voice struct {
	kind   *instrument
	hz, to float64 // to != 0: the pitch slides there
	vel    float64
	l, r   float64
	age    int
	dur    int
	ph     float64
	ph2    float64
	env    float64
	noise  rng
	lp     low
	bp     band
	line   []float32
	pos    int
	last   float64
	len    float64 // of the string, in samples
	modes  []mode
}

type mode struct{ re, im, cr, ci, a float64 }

// instrument describes how a note begins and goes on. fill adds n samples and says whether the note still sounds.
type instrument struct {
	name string
	gain float64
	hall float64 // how much goes to the room
	play func(v *voice)
	fill func(v *voice, out []float64) bool
}

// pluck sets up a string (Karplus-Strong): bright = how hard the nail is, t60 = seconds until silence at 220 Hz.
func pluck(bright, t60, at float64) func(*voice) {
	return func(v *voice) {
		n := int(Rate/v.hz) + 6
		v.line = make([]float32, n)
		f := low{k: pole(bright * (.55 + .6*v.vel))}
		x := make([]float64, n)
		mean := 0.
		for i := range x {
			x[i] = f.run(f.y*.15 + v.noise.next())
			mean += x[i] / float64(n)
		}
		p, top := int(at*float64(n)), 1e-6
		for i := range x { // plucking near the bridge takes some partials away
			y := x[i] - mean - .82*(x[(i+n-p)%n]-mean)
			v.line[i] = float32(y)
			top = max(top, math.Abs(y))
		}
		for i := range v.line {
			v.line[i] /= float32(top)
		}
		v.env = math.Pow(10, -3/(v.hz*t60*math.Pow(220/v.hz, .45)))
	}
}

// string lets the plucked string ring. dull is the loop filter, bend a small shake of long notes (cents).
func string_(dull, bend float64) func(*voice, []float64) bool {
	return func(v *voice, out []float64) bool {
		n := len(v.line)
		top := 0.
		for i := range out {
			t := float64(v.age+i) / Rate
			hz := v.hz
			if bend > 0 && t > .22 {
				hz *= 1 + bend/1731*min(1, (t-.22)*4)*math.Sin(2*math.Pi*5.4*t)
			}
			if v.to > 0 {
				hz *= math.Pow(v.to/v.hz, smooth(t/(float64(v.dur)/Rate*.6)))
			}
			d := Rate/hz - dull
			x := float64(v.pos) - d
			for x < 0 {
				x += float64(n)
			}
			k := int(x)
			f := x - float64(k)
			a, b := float64(v.line[k%n]), float64(v.line[(k+1)%n])
			s := a + (b-a)*f
			y := (s*(1-dull) + v.last*dull) * v.env
			v.last = s
			v.line[v.pos] = float32(y)
			if v.pos++; v.pos == n {
				v.pos = 0
			}
			out[i] += s * v.vel
			top = max(top, math.Abs(s))
		}
		return top > .0012 || v.age < Rate/4
	}
}

func smooth(x float64) float64 { x = min(1, max(0, x)); return x * x * (3 - 2*x) }

// blow is a tone that is held: attack and release in seconds, scoop in cents below, shake = vibrato in cents, air = breath.
func blow(w *wave, attack, release, scoop, shake, air float64) (func(*voice), func(*voice, []float64) bool) {
	return func(v *voice) { v.bp = newBand(v.hz*1.6, 1.3) }, func(v *voice, out []float64) bool {
		for i := range out {
			t := float64(v.age+i) / Rate
			d := float64(v.dur) / Rate
			a := smooth(t / attack)
			if t > d {
				a *= 1 - smooth((t-d)/release)
			}
			vib := shake * min(1, max(0, (t-.28)*2.2)) * math.Sin(2*math.Pi*5.1*t)
			cents := vib - scoop*(1-smooth(t/.09))
			hz := v.hz
			if v.to > 0 {
				hz *= math.Pow(v.to/v.hz, smooth(t/max(.05, d*.55)))
			}
			v.ph += hz * (1 + cents/1731) / Rate
			_, b, _ := v.bp.run(v.noise.next())
			puff := 1 + 2.4*math.Exp(-t*26)
			out[i] += (w.at(v.ph)*(1+vib*.006) + b*air*puff) * a * v.vel
		}
		return v.age < v.dur+int(release*Rate)
	}
}

// strike rings a few partials of wood or metal: ratio, loudness, seconds.
func strike(click float64, parts ...[3]float64) (func(*voice), func(*voice, []float64) bool) {
	return func(v *voice) {
			for _, p := range parts {
				hz := v.hz * p[0]
				if hz > Rate*.42 {
					continue
				}
				k := math.Pow(10, -3/(p[2]*math.Pow(440/v.hz, .35)*Rate))
				w := 2 * math.Pi * hz / Rate
				v.modes = append(v.modes, mode{0, 1, k * math.Cos(w), k * math.Sin(w), p[1]})
			}
			v.lp = low{k: pole(3800)}
		}, func(v *voice, out []float64) bool {
			top := 0.
			for i := range out {
				s := 0.
				for j := range v.modes {
					m := &v.modes[j]
					m.re, m.im = m.re*m.cr-m.im*m.ci, m.re*m.ci+m.im*m.cr
					s += m.re * m.a
				}
				if t := v.age + i; t < 400 {
					s += v.lp.run(v.noise.next()) * click * (1 - float64(t)/400)
				}
				out[i] += s * v.vel
				top = max(top, math.Abs(s))
			}
			return top > .0012 || v.age < 2000
		}
}

// skin is a drum: a falling tone and a slap.
func skin(drop, t60, slap, tone float64) (func(*voice), func(*voice, []float64) bool) {
	return func(v *voice) { v.lp = low{k: pole(tone)} }, func(v *voice, out []float64) bool {
		k := 6.9 / t60
		for i := range out {
			t := float64(v.age+i) / Rate
			v.ph += v.hz * (1 + drop*math.Exp(-t*38)) / Rate
			out[i] += (math.Sin(2*math.Pi*v.ph)*math.Exp(-t*k) + v.lp.run(v.noise.next())*slap*math.Exp(-t*90)) * v.vel
		}
		return float64(v.age) < t60*Rate
	}
}

// hiss is a shaker or the coins of a clapper.
func hiss(hz, q, attack, t60 float64) (func(*voice), func(*voice, []float64) bool) {
	return func(v *voice) { v.bp = newBand(hz, q) }, func(v *voice, out []float64) bool {
		for i := range out {
			t := float64(v.age+i) / Rate
			_, b, h := v.bp.run(v.noise.next())
			out[i] += (b*.7 + h*.25) * min(1, t/attack) * math.Exp(-max(0, t-attack)*6.9/t60) * v.vel
		}
		return float64(v.age) < (attack+t60)*Rate
	}
}

var band_ = map[string]*instrument{}

func add(name string, gain, hall float64, p func(*voice), f func(*voice, []float64) bool) {
	band_[name] = &instrument{name, gain, hall, p, f}
}

func init() {
	add("tranh", .30, .34, pluck(7200, 2.6, .13), string_(.18, 9))  // sixteen-string zither
	add("nguyet", .34, .26, pluck(2600, 1.5, .27), string_(.40, 0)) // moon lute
	add("tram", .50, .10, pluck(900, 1.7, .35), string_(.5, 0))     // low string
	p, f := blow(newWave(1, .34, .17, .06, .025), .055, .11, 45, 13, .16)
	add("sao", .22, .42, p, f) // bamboo flute
	p, f = blow(newWave(1, .5, .28, .16, .09, .05), .012, .5, 0, 26, .0)
	add("bau", .20, .40, p, f) // one string, all slides
	p, f = blow(newWave(1, .42, .30, .16, .13, .08, .05, .03), .55, .9, 0, 5, .0)
	add("dem", .085, .46, p, f) // soft strings under everything
	p, f = blow(newWave(1, .7, .62, .4, .34, .2, .16, .1, .07, .05), .035, .09, 0, 7, .0)
	add("ken", .10, .24, p, f) // squeeze-box
	p, f = strike(.5, [3]float64{1, 1, .62}, [3]float64{3.02, .30, .16}, [3]float64{6.3, .16, .06})
	add("trung", .30, .28, p, f) // bamboo bars
	p, f = strike(.16, [3]float64{1, 1, 1.9}, [3]float64{2.01, .14, 1.1}, [3]float64{4.02, .22, .7}, [3]float64{8.9, .08, .2})
	add("chuong", .20, .5, p, f) // little bells
	p, f = strike(.28, [3]float64{1, 1, 1.1}, [3]float64{5.43, .20, .14}, [3]float64{2.0, .10, .5})
	add("kalimba", .30, .36, p, f)
	p, f = skin(.75, .30, .34, 2400)
	add("x", .42, .16, p, f) // rice drum, low
	p, f = skin(.45, .19, .30, 3600)
	add("o", .30, .16, p, f) // rice drum, high
	p, f = hiss(6800, 1.6, .012, .07)
	add("s", .16, .10, p, f) // shaker
	p, f = hiss(8600, 6, .002, .16)
	add("t", .17, .20, p, f) // coins of the clapper
	p, f = strike(.7, [3]float64{1, 1, .05}, [3]float64{2.4, .5, .03})
	add("k", .22, .22, p, f) // wood block
	p, f = skin(.5, .9, .22, 900)
	add("D", .62, .30, p, f) // the big drum of the communal house
}

var drums = map[string]float64{"x": 98, "o": 174, "s": 1000, "t": 1000, "k": 1050, "D": 62}
