// Package gfx draws the whole game on the CPU: packed RGBA pixels, sprites from one atlas, pixel text.
package gfx

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"io"
)

// Color is packed as R | G<<8 | B<<16 | A<<24, the byte order of image.RGBA.
type Color = uint32

// RGB builds an opaque colour from 0xRRGGBB.
func RGB(h uint32) Color { return h>>16&255 | h&0xff00 | h&255<<16 | 0xff000000 }

// Image is a canvas. Alpha 0 is clear, 255 solid, anything else is blended when drawn.
type Image struct {
	W, H int
	Pix  []Color
}

func New(w, h int) *Image { return &Image{w, h, make([]Color, w*h)} }

func DecodePNG(b []byte) (*Image, error) {
	src, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	r := src.Bounds()
	m := New(r.Dx(), r.Dy())
	if p, ok := src.(*image.Paletted); ok { // almost every file: straight table lookup
		var pal [256]Color
		for i, c := range p.Palette {
			R, G, B, A := c.RGBA()
			if A > 0 && A < 0xffff {
				R, G, B = R*0xffff/A, G*0xffff/A, B*0xffff/A
			}
			pal[i] = R>>8 | G>>8<<8 | B>>8<<16 | A>>8<<24
		}
		for y := 0; y < m.H; y++ {
			row := p.Pix[y*p.Stride:]
			for x := 0; x < m.W; x++ {
				m.Pix[y*m.W+x] = pal[row[x]]
			}
		}
		return m, nil
	}
	n := image.NewNRGBA(image.Rect(0, 0, m.W, m.H))
	draw.Draw(n, n.Bounds(), src, r.Min, draw.Src)
	for i := range m.Pix {
		q := n.Pix[i*4:]
		m.Pix[i] = uint32(q[0]) | uint32(q[1])<<8 | uint32(q[2])<<16 | uint32(q[3])<<24
	}
	return m, nil
}

// PNG writes the picture as a file, solid.
func (m *Image) PNG(w io.Writer) error {
	o := image.NewNRGBA(image.Rect(0, 0, m.W, m.H))
	for i, c := range m.Pix {
		o.Pix[i*4], o.Pix[i*4+1], o.Pix[i*4+2], o.Pix[i*4+3] = uint8(c), uint8(c>>8), uint8(c>>16), 255
	}
	return (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(w, o)
}

func (m *Image) Clear(c Color) {
	for i := range m.Pix {
		m.Pix[i] = c
	}
}

func mix(d, s Color, a uint32) Color {
	rb, g := d&0xff00ff, d&0xff00
	return (rb+((s&0xff00ff-rb)*a>>8))&0xff00ff | (g+((s&0xff00-g)*a>>8))&0xff00 | 0xff000000
}

// Mix is a colour between two: a = 0 the first, 255 nearly the second.
func Mix(a, b Color, k uint32) Color { return mix(a, b, k) }

// Fill paints a solid rectangle.
func (m *Image) Fill(x, y, w, h int, c Color) {
	x0, y0, x1, y1 := max(0, x), max(0, y), min(m.W, x+w), min(m.H, y+h)
	for ; y0 < y1 && x0 < x1; y0++ {
		row := m.Pix[y0*m.W+x0 : y0*m.W+x1]
		for i := range row {
			row[i] = c
		}
	}
}

// Shade blends a rectangle, a = 0..255. Clear pixels become the colour with that alpha.
func (m *Image) Shade(x, y, w, h int, c Color, a uint32) {
	x0, y0, x1, y1 := max(0, x), max(0, y), min(m.W, x+w), min(m.H, y+h)
	for ; y0 < y1 && x0 < x1; y0++ {
		row := m.Pix[y0*m.W+x0 : y0*m.W+x1]
		for i := range row {
			row[i] = over(row[i], c, a)
		}
	}
}

func over(d, c Color, a uint32) Color {
	if d>>24 == 0 {
		return c&0xffffff | a<<24
	}
	if da := d >> 24; da < 255 {
		return mix(d, c, a)&0xffffff | min(255, da+a)<<24
	}
	return mix(d, c, a)
}

// Oval is the soft shadow under things.
func (m *Image) Oval(cx, cy, rx, ry int, c Color, a uint32) {
	for y := -ry; y <= ry; y++ {
		if cy+y < 0 || cy+y >= m.H {
			continue
		}
		for x := -rx; x <= rx; x++ {
			if x*x*ry*ry+y*y*rx*rx <= rx*rx*ry*ry && cx+x >= 0 && cx+x < m.W {
				i := (cy+y)*m.W + cx + x
				m.Pix[i] = over(m.Pix[i], c, a)
			}
		}
	}
}

func (m *Image) Set(x, y int, c Color) {
	if x >= 0 && y >= 0 && x < m.W && y < m.H {
		m.Pix[y*m.W+x] = c
	}
}

// Frame draws a one-pixel outline.
func (m *Image) Frame(x, y, w, h int, c Color) {
	m.Fill(x, y, w, 1, c)
	m.Fill(x, y+h-1, w, 1, c)
	m.Fill(x, y, 1, h, c)
	m.Fill(x+w-1, y, 1, h, c)
}

// Sprite is a rectangle of an image.
type Sprite struct {
	Img        *Image
	X, Y, W, H int
}

func (m *Image) Whole() Sprite { return Sprite{m, 0, 0, m.W, m.H} }

// Sub cuts a smaller rectangle out of a sprite.
func (s Sprite) Sub(x, y, w, h int) Sprite { return Sprite{s.Img, s.X + x, s.Y + y, w, h} }

func (s Sprite) Ok() bool { return s.Img != nil }

// Draw copies a sprite with its top-left corner at x, y.
func (m *Image) Draw(s Sprite, x, y int) { m.DrawEx(s, x, y, false, 255) }

// DrawEx can mirror the sprite and fade it (a = 0..255).
func (m *Image) DrawEx(s Sprite, x, y int, flip bool, a uint32) {
	if s.Img == nil {
		return
	}
	x0, y0, x1, y1 := max(0, -x), max(0, -y), min(s.W, m.W-x), min(s.H, m.H-y)
	if x0 >= x1 {
		return
	}
	for j := y0; j < y1; j++ {
		src := s.Img.Pix[(s.Y+j)*s.Img.W+s.X:][:s.W]
		dst := m.Pix[(y+j)*m.W+x+x0:][:x1-x0]
		for i := range dst {
			k := x0 + i
			if flip {
				k = s.W - 1 - k
			}
			c := src[k]
			switch q := c >> 24; {
			case q == 0:
			case q == 255 && a == 255:
				dst[i] = c
			default:
				dst[i] = over(dst[i], c, q*a/255)
			}
		}
	}
}

// DrawTint paints only the shape of a sprite in one colour.
func (m *Image) DrawTint(s Sprite, x, y int, c Color, a uint32) {
	for j := max(0, -y); j < min(s.H, m.H-y); j++ {
		for i := max(0, -x); i < min(s.W, m.W-x); i++ {
			if s.Img.Pix[(s.Y+j)*s.Img.W+s.X+i]>>24 > 0 {
				k := (y+j)*m.W + x + i
				m.Pix[k] = over(m.Pix[k], c, a)
			}
		}
	}
}

// Copy moves the ground under the camera: no alpha, whole rows.
func (m *Image) Copy(s *Image, sx, sy int) { m.CopyRows(s, sx, sy, 0, s.H) }

// CopyRows is Copy for the rows y0 to y1 of the ground only.
func (m *Image) CopyRows(s *Image, sx, sy, y0, y1 int) {
	for y := max(0, y0-sy); y < min(m.H, y1-sy, s.H-sy); y++ {
		x0, x1 := max(0, -sx), min(m.W, s.W-sx)
		if x0 < x1 {
			copy(m.Pix[y*m.W+x0:y*m.W+x1], s.Pix[(sy+y)*s.W+sx+x0:])
		}
	}
}

// Double enlarges twice and rounds the steps of diagonals (EPX), so big pictures keep the look of small ones.
func Double(s Sprite) *Image {
	o := New(s.W*2, s.H*2)
	at := func(x, y int) Color {
		if x < 0 || y < 0 || x >= s.W || y >= s.H {
			return 0
		}
		return s.Img.Pix[(s.Y+y)*s.Img.W+s.X+x]
	}
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			c, u, d, l, r := at(x, y), at(x, y-1), at(x, y+1), at(x-1, y), at(x+1, y)
			a, b, e, f := c, c, c, c
			if l == u && l != d && u != r {
				a = u
			}
			if u == r && u != l && r != d {
				b = r
			}
			if d == l && d != r && l != u {
				e = l
			}
			if r == d && r != u && d != l {
				f = d
			}
			i := y*2*o.W + x*2
			o.Pix[i], o.Pix[i+1], o.Pix[i+o.W], o.Pix[i+o.W+1] = a, b, e, f
		}
	}
	return o
}

// Shrink makes a sprite fit into n by n pixels; every new pixel is the average of the ones it stands for.
func Shrink(s Sprite, n int) *Image {
	big := max(s.W, s.H)
	o := New(max(1, s.W*n/big), max(1, s.H*n/big))
	for y := 0; y < o.H; y++ {
		for x := 0; x < o.W; x++ {
			var sum [4]uint32
			k := uint32(0)
			for j := y * s.H / o.H; j < max(y*s.H/o.H+1, (y+1)*s.H/o.H); j++ {
				for i := x * s.W / o.W; i < max(x*s.W/o.W+1, (x+1)*s.W/o.W); i++ {
					c := s.Img.Pix[(s.Y+j)*s.Img.W+s.X+i]
					a := c >> 24
					sum[0], sum[1], sum[2], sum[3], k = sum[0]+c&255*a, sum[1]+c>>8&255*a, sum[2]+c>>16&255*a, sum[3]+a, k+1
				}
			}
			if a := sum[3]; a > k*90 { // edges stay hard, as everywhere in the game
				o.Pix[y*o.W+x] = sum[0]/a | sum[1]/a<<8 | sum[2]/a<<16 | 0xff000000
			}
		}
	}
	return o
}

// Grade multiplies and lifts every pixel through three tables: the light of the hour and the weather.
func (m *Image) Grade(lut *[3][256]uint8, light []uint8, warm *[3][256]uint8) {
	for i, c := range m.Pix {
		r, g, b := uint32(lut[0][c&255]), uint32(lut[1][c>>8&255]), uint32(lut[2][c>>16&255])
		if light != nil && light[i] > 0 {
			k := uint32(light[i])
			r = (r*(255-k) + uint32(warm[0][c&255])*k) / 255
			g = (g*(255-k) + uint32(warm[1][c>>8&255])*k) / 255
			b = (b*(255-k) + uint32(warm[2][c>>16&255])*k) / 255
		}
		m.Pix[i] = r | g<<8 | b<<16 | 0xff000000
	}
}

// Curve builds the table for Grade: v*mul + add per channel.
func Curve(mul, add [3]float64) *[3][256]uint8 {
	t := new([3][256]uint8)
	for k := range t {
		for v := range t[k] {
			t[k][v] = uint8(min(255, max(0, float64(v)*mul[k]+add[k])))
		}
	}
	return t
}
