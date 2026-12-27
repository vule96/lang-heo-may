package audio

import "math"

// rng is a tiny noise source: every sound keeps its own, so the same sound is the same each time.
type rng uint32

func (r *rng) next() float64 {
	x := uint32(*r)
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	*r = rng(x)
	return float64(x)/(1<<31) - 1
}

// low is a one-pole lowpass; k from pole().
type low struct{ k, y float64 }

func pole(hz float64) float64 { return 1 - math.Exp(-2*math.Pi*hz/Rate) }

func (f *low) run(x float64) float64 { f.y += f.k * (x - f.y); return f.y }

// band is a state-variable filter: band output, with low and high beside it.
type band struct{ f, q, l, b float64 }

func newBand(hz, q float64) band {
	return band{f: 2 * math.Sin(math.Pi*min(hz, Rate/6.5)/Rate), q: 1 / q}
}

func (s *band) run(x float64) (lo, bp, hi float64) {
	s.l += s.f * s.b
	h := x - s.l - s.q*s.b
	s.b += s.f * h
	return s.l, s.b, h
}

// wave is one cycle of a tone, made from its partials.
type wave [2049]float32

func newWave(part ...float64) *wave {
	w := new(wave)
	sum := 0.
	for _, a := range part {
		sum += math.Abs(a)
	}
	for i := range w {
		v := 0.
		for n, a := range part {
			v += a * math.Sin(2*math.Pi*float64(i)*float64(n+1)/2048)
		}
		w[i] = float32(v / sum)
	}
	return w
}

func (w *wave) at(ph float64) float64 {
	x := (ph - math.Floor(ph)) * 2048
	i := int(x)
	f := float32(x - float64(i))
	return float64(w[i] + (w[i+1]-w[i])*f)
}

// hall is a small wooden room: eight delays that feed each other.
type hall struct {
	line [8][]float32
	pos  [8]int
	damp [8]float64
	gain [8]float64
	in   low
}

func newHall(seconds float64) *hall {
	h := &hall{in: low{k: pole(5200)}}
	for i, ms := range [8]float64{29.7, 37.1, 41.3, 43.7, 53.1, 59.3, 67.1, 73.9} {
		n := int(ms * Rate / 1000)
		h.line[i] = make([]float32, n)
		h.gain[i] = math.Pow(10, -3*float64(n)/Rate/seconds)
	}
	return h
}

func (h *hall) run(x float64) (l, r float64) {
	x = h.in.run(x)
	var o [8]float64
	sum := 0.
	for i := range h.line {
		o[i] = float64(h.line[i][h.pos[i]])
		sum += o[i]
	}
	for i := range h.line {
		v := (o[i] - sum/4) * h.gain[i] // a Householder mirror keeps the energy
		h.damp[i] += .42 * (v - h.damp[i])
		h.line[i][h.pos[i]] = float32(h.damp[i] + x*.35)
		if h.pos[i]++; h.pos[i] == len(h.line[i]) {
			h.pos[i] = 0
		}
	}
	return o[0] + o[2] - o[4] + o[6], o[1] - o[3] + o[5] + o[7]
}
