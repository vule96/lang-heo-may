package gfx

import (
	"fmt"
	"strconv"
	"strings"
)

type glyph struct {
	adv  int
	rows [17]uint32
}

// Font is the village's own Vietnamese pixel lettering. Big letters are the same drawings doubled.
type Font struct {
	g   map[rune]*glyph
	big map[rune]*[34]uint64

	Lost map[rune]bool // letters that were asked for and are not there: for the tests
}

const above = 6 // rows over the top of a capital letter, room for two accents

func ParseFont(b []byte) (*Font, error) {
	f := &Font{map[rune]*glyph{}, map[rune]*[34]uint64{}, map[rune]bool{}}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		p := strings.Fields(l)
		if len(p) != 19 {
			return nil, fmt.Errorf("font line %q", l)
		}
		c, err := strconv.ParseInt(p[0], 16, 32)
		if err != nil {
			return nil, err
		}
		q := &glyph{}
		q.adv, _ = strconv.Atoi(p[1])
		for i := range q.rows {
			v, _ := strconv.ParseUint(p[2+i], 16, 32)
			q.rows[i] = uint32(v)
		}
		f.g[rune(c)] = q
		f.big[rune(c)] = q.double()
	}
	for _, c := range "“”" { // drawn like the straight ones at this size
		f.g[c], f.big[c] = f.g['"'], f.big['"']
	}
	return f, nil
}

func (q *glyph) double() *[34]uint64 {
	m := New(20, 17)
	for y, r := range q.rows {
		for x := 0; x < 18; x++ {
			if r>>x&1 == 1 {
				m.Pix[y*20+x+1] = 0xffffffff
			}
		}
	}
	d, o := Double(m.Whole()), new([34]uint64)
	for y := range o {
		for x := 0; x < 40; x++ {
			if d.Pix[y*40+x] != 0 {
				o[y] |= 1 << x
			}
		}
	}
	return o
}

func (f *Font) get(c rune) *glyph {
	if q := f.g[c]; q != nil {
		return q
	}
	f.Lost[c] = true
	return f.g['?']
}

// Has reports whether every letter of s can be drawn.
func (f *Font) Has(s string) bool {
	for _, c := range s {
		if f.g[c] == nil && c != '\n' {
			return false
		}
	}
	return true
}

// Width of a line in small letters.
func (f *Font) Width(s string) int {
	w := -1
	for _, c := range s {
		w += f.get(c).adv
	}
	return max(0, w)
}

// Align says which end of the line sits at x.
type Align int

const (
	Left Align = iota
	Center
	Right
)

// Style of a line of text. A zero colour means none.
type Style struct {
	Col, Shadow, Outline Color
	Al                   Align
	Big, Bold            bool
}

// Text draws one line; y is the top of the capitals. It returns the width drawn.
func (m *Image) Text(f *Font, s string, x, y int, st Style) int {
	k := 1
	if st.Big {
		k = 2
	}
	w := f.Width(s) * k
	switch st.Al {
	case Center:
		x -= w / 2
	case Right:
		x -= w
	}
	pass := func(dx, dy int, c Color) {
		X := x + dx
		for _, r := range s {
			q := f.get(r)
			if st.Big {
				for j, row := range f.big[f.key(r)] {
					for i := 0; row != 0; i, row = i+1, row>>1 {
						if row&1 == 1 {
							m.Set(X+i-2, y+dy+j-above*2, c)
						}
					}
				}
			} else {
				for j, row := range q.rows {
					for i := 0; row != 0; i, row = i+1, row>>1 {
						if row&1 == 1 {
							m.Set(X+i, y+dy+j-above, c)
							if st.Bold {
								m.Set(X+i+1, y+dy+j-above, c)
							}
						}
					}
				}
			}
			X += q.adv * k
		}
	}
	if st.Outline != 0 {
		for _, d := range [8][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {1, 1}, {2, 1}, {1, 2}, {0, 1}} {
			pass(d[0], d[1], st.Outline)
		}
	}
	if st.Shadow != 0 {
		pass(1, 1, st.Shadow)
	}
	pass(0, 0, st.Col)
	return w
}

func (f *Font) key(c rune) rune {
	if f.g[c] == nil {
		return '?'
	}
	return c
}

// Wrap breaks text at spaces so that no line is wider than w; '\n' forces a break.
func (f *Font) Wrap(s string, w int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if f.Width(try) > w && line != "" {
				out, line = append(out, line), word
			} else {
				line = try
			}
		}
		out = append(out, line)
	}
	return out
}
