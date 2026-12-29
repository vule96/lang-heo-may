package audio

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Tune is a piece of music read from data/nhac/*.txt:
//
//	nhip 104            quarter notes a minute
//	cung D4             the note called 1
//	phach 4 2           beats in a bar, steps in a beat
//	lac 0.1             swing: how late the second half of a beat comes
//	be ten nhac_cu 0.8 -0.2    a part: its name, instrument, loudness, place between left (-1) and right (1)
//	doan A2 : A         a section, here starting as a copy of A
//	hop 1 6m 4 5,1      a chord for each bar
//	ten | 5 - 6 1' | .. notes: 1..7 of the scale, ' higher , lower, # b, - goes on, . rest, 5/6 two in a step, 6^5 grace, 5~6 slide, ! loud
//	ten * 1 5 8 5       a pattern for every bar in steps of the chord: 1 3 5 8 10 12 ...
//	bai A A2 B A        the order of the sections
type Tune struct {
	notes []note
	len   int // samples
}

type note struct {
	at, dur int
	ins     *instrument
	hz, to  float64
	vel     float64
	pan     float64
}

type part struct {
	ins  string
	vol  float64
	pan  float64
	from int
}

type section struct {
	chords []string
	lines  map[string][]string // part -> tokens; the first is "*" for a pattern
}

var scale = [8]int{0, 0, 2, 4, 5, 7, 9, 11}

func ParseTune(src string) (*Tune, error) {
	bpm, beats, sub, swing, key := 100., 4, 2, 0., 62
	parts := map[string]*part{}
	secs := map[string]*section{}
	var cur *section
	var order []string
	for n, l := range strings.Split(src, "\n") {
		l, _, _ = strings.Cut(l, " # ")
		w := strings.Fields(l)
		if len(w) == 0 || w[0][0] == '#' {
			continue
		}
		bad := func(s string) error { return fmt.Errorf("line %d: %s: %s", n+1, s, l) }
		num := func(i int) float64 {
			if i < len(w) {
				v, _ := strconv.ParseFloat(w[i], 64)
				return v
			}
			return 0
		}
		switch w[0] {
		case "nhip":
			bpm = num(1)
		case "phach":
			beats, sub = int(num(1)), int(num(2))
		case "lac":
			swing = num(1)
		case "cung":
			k := strings.IndexByte("C.D.EF.G.A.B", w[1][0])
			if k < 0 {
				return nil, bad("no such note")
			}
			if strings.Contains(w[1], "#") {
				k++
			}
			if strings.Contains(w[1], "b") {
				k--
			}
			o, _ := strconv.Atoi(w[1][len(w[1])-1:])
			key = 12*(o+1) + k
		case "be":
			if len(w) < 5 {
				return nil, bad("a part needs four things")
			}
			if w[2] != "go" && band_[w[2]] == nil {
				return nil, bad("no such instrument")
			}
			parts[w[1]] = &part{ins: w[2], vol: num(3), pan: num(4), from: len(parts)}
		case "doan":
			cur = &section{lines: map[string][]string{}}
			if len(w) == 4 {
				o := secs[w[3]]
				if o == nil {
					return nil, bad("no such section")
				}
				cur.chords = o.chords
				for k, v := range o.lines {
					cur.lines[k] = v
				}
			}
			secs[w[1]] = cur
		case "hop":
			cur.chords = w[1:]
		case "bai":
			order = w[1:]
		default:
			if cur == nil || parts[w[0]] == nil {
				return nil, bad("no such part")
			}
			var t []string
			for _, x := range w[1:] {
				if x != "|" {
					t = append(t, x)
				}
			}
			cur.lines[w[0]] = t
		}
	}
	step := 60 / bpm / float64(sub) * Rate
	per := beats * sub
	t := &Tune{}
	at := 0.
	when := func(i float64) int { // swing pushes the second half of each beat back
		k := math.Floor(i)
		f := i - k
		s := at + i*step
		if int(k)%2 == 1 {
			s += swing * step * (1 - f)
		} else {
			s += swing * step * f
		}
		return int(s)
	}
	for _, name := range order {
		s := secs[name]
		if s == nil {
			return nil, fmt.Errorf("no section %q", name)
		}
		bars := len(s.chords)
		var names []string // in the order the file lists the parts
		for pn := range s.lines {
			names = append(names, pn)
		}
		sort.Slice(names, func(i, j int) bool { return parts[names[i]].from < parts[names[j]].from })
		for _, pn := range names {
			toks, p := s.lines[pn], parts[pn]
			if toks[0] == "*" {
				pat := toks[1:]
				if len(pat)%per != 0 {
					return nil, fmt.Errorf("%s %s: pattern has %d steps, a bar has %d", name, pn, len(pat), per)
				}
				toks = nil
				for len(toks) < bars*per {
					toks = append(toks, pat...)
				}
				toks = toks[:bars*per]
			} else if len(toks) != bars*per {
				return nil, fmt.Errorf("%s %s: %d steps, wanted %d", name, pn, len(toks), bars*per)
			}
			pattern := s.lines[pn][0] == "*"
			for i, tok := range toks {
				if tok == "-" || tok == "." {
					continue
				}
				hold := 1
				for i+hold < len(toks) && toks[i+hold] == "-" {
					hold++
				}
				loud := .78
				if i%per == 0 {
					loud = .92
				} else if i%sub != 0 {
					loud = .68
				}
				if strings.HasSuffix(tok, "!") {
					tok, loud = tok[:len(tok)-1], 1
				}
				if p.ins == "go" {
					split := strings.Split(tok, "/")
					for k, x := range split {
						for _, d := range x {
							ins := band_[string(d)]
							if ins == nil {
								return nil, fmt.Errorf("%s %s: no drum %q", name, pn, d)
							}
							t.notes = append(t.notes, note{when(float64(i) + float64(k)/float64(len(split))), int(step), ins, drums[string(d)], 0, loud * p.vol, p.pan})
						}
					}
					continue
				}
				ch := s.chords[i/per]
				if a, b, two := strings.Cut(ch, ","); two {
					if ch = a; i%per >= per/2 {
						ch = b
					}
				}
				pitch := func(x string) (float64, error) { return pitchOf(x, key, ch, pattern) }
				split := strings.Split(tok, "/")
				for k, x := range split {
					f := float64(k) / float64(len(split))
					a := when(float64(i) + f)
					d := when(float64(i)+f+1/float64(len(split))) - a
					if k == len(split)-1 {
						d = when(float64(i+hold)) - a
					}
					if g, main, ok := strings.Cut(x, "^"); ok {
						hz, err := pitch(g)
						if err != nil {
							return nil, fmt.Errorf("%s %s: %w", name, pn, err)
						}
						q := int(.07 * Rate)
						t.notes = append(t.notes, note{a, q, band_[p.ins], hz, 0, loud * p.vol * .7, p.pan})
						a, d, x = a+q, d-q, main
					}
					x, slide, _ := strings.Cut(x, "~")
					hz, err := pitch(x)
					if err != nil {
						return nil, fmt.Errorf("%s %s: %w", name, pn, err)
					}
					to := 0.
					if slide != "" {
						if to, err = pitch(slide); err != nil {
							return nil, fmt.Errorf("%s %s: %w", name, pn, err)
						}
					}
					t.notes = append(t.notes, note{a, d, band_[p.ins], hz, to, loud * p.vol, p.pan})
				}
			}
		}
		at += float64(bars*per) * step
	}
	t.len = int(at)
	if t.len == 0 {
		return nil, fmt.Errorf("nothing to play")
	}
	r := rng(77)
	for i := range t.notes { // hands are never quite even
		n := &t.notes[i]
		n.at = min(t.len-1, max(0, n.at+int(r.next()*.005*Rate)))
		n.vel *= 1 + r.next()*.07
	}
	sort.SliceStable(t.notes, func(i, j int) bool { return t.notes[i].at < t.notes[j].at })
	return t, nil
}

// pitchOf turns 5' or #4, (or, in a pattern, a step of the chord) into hertz.
func pitchOf(x string, key int, chord string, pattern bool) (float64, error) {
	o := strings.Count(x, "'") - strings.Count(x, ",")
	sharp := strings.Count(x, "#") - strings.Count(x, "b")
	n, err := strconv.Atoi(strings.Trim(x, "',#b"))
	if err != nil || n < 1 || !pattern && n > 7 {
		return 0, fmt.Errorf("cannot read note %q", x)
	}
	semi := 0
	if pattern {
		root, err := strconv.Atoi(strings.TrimRight(strings.TrimPrefix(chord, "b"), "msd"))
		if err != nil || root < 1 || root > 7 {
			return 0, fmt.Errorf("cannot read chord %q", chord)
		}
		semi = scale[root]
		if chord[0] == 'b' {
			semi--
		}
		third, fifth := 4, 7
		switch chord[len(chord)-1] {
		case 'm':
			third = 3
		case 's':
			third = 5
		case 'd':
			third, fifth = 3, 6
		}
		if semi > 5 { // keep accompaniment in one register
			semi -= 12
		}
		k := (n - 1) % 7
		semi += [7]int{0, 2, third, 5, fifth, 9, 10}[k] + 12*((n-1)/7)
	} else {
		semi = scale[n]
	}
	return 440 * math.Pow(2, float64(key+semi+sharp+12*o-69)/12), nil
}
