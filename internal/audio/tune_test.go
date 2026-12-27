package audio

import (
	"math"
	"testing"
)

// Instruments must be in tune with each other: the strings by less than six cents.
func TestInTune(t *testing.T) {
	for _, name := range []string{"tranh", "nguyet", "tram", "sao", "trung", "chuong", "kalimba", "ken"} {
		for _, hz := range []float64{110, 196, 293.66, 440, 659.26, 987.77, 1318.5} {
			if name == "tram" && hz > 300 || name != "tram" && hz < 150 {
				continue
			}
			p := newPad(1.2, 1)
			p.tone(name, 0, hz, 1.2, 1)
			a := p.s[Rate/5 : Rate]
			best, at := 0., 0.
			for c := -60.; c <= 60; c += 1 { // how much of each nearby pitch is in it
				w := 2 * math.Pi * hz * math.Pow(2, c/1200) / Rate
				re, im := 0., 0.
				for i, v := range a {
					h := .5 - .5*math.Cos(2*math.Pi*float64(i)/float64(len(a)))
					re += v * h * math.Cos(w*float64(i))
					im += v * h * math.Sin(w*float64(i))
				}
				if e := re*re + im*im; e > best {
					best, at = e, c
				}
			}
			if math.Abs(at) > 6 {
				t.Errorf("%s at %.0f Hz is %+.0f cents off", name, hz, at)
			}
		}
	}
}
