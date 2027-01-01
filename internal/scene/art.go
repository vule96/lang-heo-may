// Package scene is everything on the screen: the village, the boards of bamboo, the talk, the menus.
package scene

import (
	"encoding/json"
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"io/fs"
	"slices"
	"strings"
)

// Art hands out pictures by name. Portraits and grounds are decoded when first needed.
type Art struct {
	fs     fs.FS
	F      *gfx.Font
	sp     map[string]gfx.Sprite
	big    map[string]gfx.Sprite
	face   map[string]*gfx.Image
	ground map[string]*gfx.Image
	made   map[string]*gfx.Image // frames and leaves already drawn, by size
	folk   *gfx.Image
	me     *gfx.Image
	Lang   [4]*gfx.Image
	small  *gfx.Image
	Places map[string][2]int     // labels of the painted village map
	Lands  map[string][3]float64 // where every map lies on it: left, top, pixels for a tile
	Films  map[string][3]int     // the painted stills of the scenes (film.go)
	Soil   [2][3][16]gfx.Sprite  // dry or wet, one of three, by which of its neighbours are tilled
	fw, fh int
	cols   int
	nets   *gfx.Image // what the villagers feel, to be laid over their faces
	net    struct {
		Net []string
		O   [][6]int // two for each row of the sheet, front and side: where it is, how large, and its place in the frame
	}
	feet map[gfx.Sprite][2]int
	lit  map[gfx.Sprite]lit
	rows map[string]int // people in wedding clothes and children stand below the villagers: name -> row
	Skin []gfx.Color    // of each row
	sink []int          // how much lower they are when they sit
}

func (a *Art) png(name string) (*gfx.Image, error) {
	b, err := fs.ReadFile(a.fs, "assets/"+name+".png")
	if err != nil {
		return nil, err
	}
	return gfx.DecodePNG(b)
}

func LoadArt(f fs.FS) (*Art, error) {
	a := &Art{fs: f, sp: map[string]gfx.Sprite{}, big: map[string]gfx.Sprite{}, face: map[string]*gfx.Image{}, ground: map[string]*gfx.Image{}, made: map[string]*gfx.Image{}, feet: map[gfx.Sprite][2]int{}, lit: map[gfx.Sprite]lit{}}
	sheet, err := a.png("hinh")
	if err != nil {
		return nil, err
	}
	var at map[string][4]int
	var folk struct {
		W, H, Cot int
		DS        []string
		DA        []uint32
		Ngoi      []int
	}
	var lang struct {
		Ten  map[string][2]int
		Vung map[string][3]float64
	}
	for n, v := range map[string]any{"hinh": &at, "nguoi": &folk, "lang": &lang, "net": &a.net, "phim/phim": &a.Films} {
		b, err := fs.ReadFile(f, "assets/"+n+".json")
		if err == nil {
			err = json.Unmarshal(b, v)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
	}
	a.Places, a.Lands = lang.Ten, lang.Vung
	for n, r := range at {
		a.sp[n] = gfx.Sprite{Img: sheet, X: r[0], Y: r[1], W: r[2], H: r[3]}
	}
	for _, end := range []string{"", ".3"} { // the player's own is as tall as he is: the small ones stand in far fields
		a.sp["v/bu_nhin_lon"+end] = a.Twice(a.sp["v/bu_nhin"+end])
	}
	for i, n := range [2]string{"dat", "datuot"} {
		for v := range 3 {
			for m := range 16 {
				a.Soil[i][v][m] = a.sp[fmt.Sprintf("c/%s%d.%d", n, v, m)]
			}
		}
	}
	a.fw, a.fh, a.cols, a.rows, a.sink = folk.W, folk.H, folk.Cot, map[string]int{}, folk.Ngoi
	for i, n := range folk.DS {
		a.rows[n] = i
		a.Skin = append(a.Skin, gfx.RGB(folk.DA[i]))
	}
	b, err := fs.ReadFile(f, "assets/chu.txt")
	if err != nil {
		return nil, err
	}
	if a.F, err = gfx.ParseFont(b); err != nil {
		return nil, err
	}
	for n, p := range map[string]**gfx.Image{"nguoi": &a.folk, "nguoi_choi": &a.me, "nho": &a.small, "net": &a.nets, "lang.0": &a.Lang[0], "lang.1": &a.Lang[1], "lang.2": &a.Lang[2], "lang.3": &a.Lang[3]} {
		if *p, err = a.png(n); err != nil {
			return nil, err
		}
	}
	return a, nil
}

// Photo is a painted still made n pixels wide.
func (a *Art) Photo(name string, n int) gfx.Sprite {
	k := fmt.Sprintf("phim:%s:%d", name, n)
	if a.made[k] == nil {
		p, err := a.png("phim/" + name + ".0")
		if err != nil {
			return gfx.Sprite{}
		}
		a.made[k] = gfx.Shrink(p.Whole(), n)
	}
	return a.made[k].Whole()
}

// S finds a sprite; a name nobody drew gives an empty one.
func (a *Art) S(n string) gfx.Sprite { return a.sp[n] }

// Has reports whether a picture exists.
func (a *Art) Has(n string) bool { return a.sp[n].Ok() }

// In finds the picture for a season: name.2 before plain name.
func (a *Art) In(n string, season int) gfx.Sprite {
	switch {
	case n[0] == '@':
		n = "n/" + n[1:]
	case !strings.Contains(n, "/"): // a full name stays as it is
		n = "v/" + n
	}
	if s, ok := a.sp[fmt.Sprintf("%s.%d", n, season)]; ok {
		return s
	}
	return a.sp[n]
}

// Item is the 16-pixel picture of a thing in the bag.
func (a *Art) Item(i *data.Item) gfx.Sprite {
	if i.Icon != "" {
		return a.sp[i.Icon]
	}
	if s, ok := a.sp["i/"+i.ID]; ok {
		return s
	}
	return a.sp["i/co_dai"]
}

// Big is a sprite enlarged twice.
func (a *Art) Big(key string, s gfx.Sprite) gfx.Sprite {
	if b, ok := a.big[key]; ok {
		return b
	}
	b := gfx.Double(s).Whole()
	a.big[key] = b
	return b
}

// Twice is Big for a sprite without a name of its own.
func (a *Art) Twice(s gfx.Sprite) gfx.Sprite {
	return a.Big(fmt.Sprintf("%p %d,%d %dx%d x2", s.Img, s.X, s.Y, s.W, s.H), s)
}

// Small is a sprite shrunk to fit into n by n pixels: every new pixel is the average of the old ones it covers.
func (a *Art) Small(s gfx.Sprite, n int) gfx.Sprite {
	k := fmt.Sprintf("%p %d,%d %dx%d in %d", s.Img, s.X, s.Y, s.W, s.H, n)
	if b, ok := a.big[k]; ok {
		return b
	}
	b := gfx.Shrink(s, n).Whole()
	a.big[k] = b
	return b
}

// Swatch is a sample of a colour for walls (0), floors (1) or roofs (2).
func (a *Art) Swatch(kind, i int) gfx.Sprite {
	if kind == 2 {
		return a.S(fmt.Sprintf("n/mau_mai.%d", i))
	}
	return a.Room("nha_minh", i).Whole().Sub(20, [2]int{12, 64}[kind], 22, 22)
}

// Feet is where a building stands on the ground, from its left to its right side: roofs and climbers reach out farther.
func (a *Art) Feet(s gfx.Sprite) (l, r int) {
	f, ok := a.feet[s]
	if !ok {
		f = [2]int{s.W, 0}
		for x := range s.W {
			n := 0
			for y := s.H - 14; y < s.H-3; y++ {
				n += b2i(s.Img.Pix[(s.Y+y)*s.Img.W+s.X+x]>>24 == 255)
			}
			if n > 6 {
				f = [2]int{min(f[0], x), x + 1}
			}
		}
		a.feet[s] = f
	}
	return f[0], f[1]
}

// lit is a building in the evening, and the middle and reach of each of its windows.
type lit struct {
	gfx.Sprite
	at [][3]int
}

// panes are the colours of glass by day and by lamplight; bars and paper windows are yellow at any time (art/bo_nha.py).
var panes = func() map[gfx.Color]gfx.Color {
	o := map[gfx.Color]gfx.Color{}
	for _, q := range [][2]uint32{{0x8ed4f0, 0xffd868}, {0x5cacd8, 0xf4ac48}, {0xd8f4ff, 0xfff6c0}, {0xa4dcf0, 0xffe08c}, {0xffe298, 0xffe298}, {0xffe9a8, 0xffe9a8}, {0xffc84c, 0xffc84c}} {
		o[gfx.RGB(q[0]&0xf8f8f8|q[0]>>5&0x070707)] = gfx.RGB(q[1]) // sprites are packed with five bits for each colour
	}
	return o
}()

// Lit is a building with lamps behind its windows.
func (a *Art) Lit(s gfx.Sprite) lit {
	if q, ok := a.lit[s]; ok {
		return q
	}
	m := gfx.New(s.W, s.H)
	m.Draw(s, 0, 0)
	var box [][4]int
	for i, c := range m.Pix {
		w, ok := panes[c]
		if !ok {
			continue
		}
		m.Pix[i] = w
		x, y, k := i%m.W, i/m.W, 0
		for k < len(box) && (x < box[k][0]-3 || x > box[k][2]+3 || y > box[k][3]+3) {
			k++
		}
		if k == len(box) {
			box = append(box, [4]int{x, y, x, y})
		}
		box[k] = [4]int{min(box[k][0], x), box[k][1], max(box[k][2], x), y}
	}
	q := lit{Sprite: m.Whole()}
	for _, b := range box {
		if w, h := b[2]-b[0], b[3]-b[1]; w > 3 && h > 3 {
			q.at = append(q.at, [3]int{(b[0] + b[2]) / 2, (b[1] + b[3]) / 2, max(w, h)/2 + 13})
		}
	}
	a.lit[s] = q
	return q
}

// Room is a room of the player's house in one of its colours.
func (a *Art) Room(id string, coat int) *gfx.Image {
	k := "ban_do/" + id
	if coat > 0 {
		k = fmt.Sprintf("%s.%d", k, coat)
	}
	return a.keep(k, func() *gfx.Image {
		m, err := a.png(k)
		if err != nil {
			m = gfx.New(640, 360)
		}
		return m
	})
}

var moods = map[string]int{"": 0, "vui": 0, "cuoi": 1, "buon": 2, "gian": 3, "ngac": 4, "ngai": 5}

// Face is a portrait in one of six moods.
func (a *Art) Face(id, mood string) gfx.Sprite {
	m, ok := a.face[id]
	if !ok {
		m, _ = a.png("chan_dung/" + id)
		a.face[id] = m
	}
	if m == nil {
		return gfx.Sprite{}
	}
	return m.Whole().Sub(moods[mood]*168, 0, 168, m.H)
}

// Bust is the small portrait used at counters and in the book of people: villagers only.
func (a *Art) Bust(index int) gfx.Sprite {
	return gfx.Sprite{Img: a.small, X: index % 10 * 106, Y: index / 10 * 116, W: 106, H: 116}
}

// Ground is the painted floor of a map. Only a few are kept: each is a few megabytes.
func (a *Art) Ground(m *data.Map, season int) *gfx.Image {
	k := "ban_do/" + m.ID
	if m.Outdoor {
		k = fmt.Sprintf("%s.%d", k, season)
	}
	if g, ok := a.ground[k]; ok {
		return g
	}
	if len(a.ground) > 5 {
		clear(a.ground)
	}
	g, err := a.png(k)
	if err != nil {
		g = gfx.New(m.W*16, m.H*16)
	}
	a.ground[k] = g
	return g
}

// stand picks the walking frame: 0 still, then left step, still, right step.
func stand(b *world.Body) int {
	if !b.Go {
		return 0
	}
	return [4]int{1, 0, 2, 0}[int(b.Walk/9)%4]
}

// Row of a person in the sheet, in the clothes he wears now.
func (a *Art) Row(p *data.Person) int { return a.rows[p.Face()] }

const sitting = 3 // the frame of a villager on a stool

// Folk is a villager's frame; flip mirrors it.
func (a *Art) Folk(index int, d world.Dir, f int) (s gfx.Sprite, flip bool) {
	row, col := int(d), 0
	if d == world.Right {
		row, flip = 2, true
	}
	col = index%a.cols*12 + row*4 + f
	return gfx.Sprite{Img: a.folk, X: col * a.fw, Y: index / a.cols * a.fh, W: a.fw, H: a.fh}, flip
}

// Mien lays a feeling over the face of a villager whose frame f stands with its corner at x, y.
func (a *Art) Mien(v *gfx.Image, index int, d world.Dir, f int, net string, x, y int, al uint32) {
	k := slices.Index(a.net.Net, net)
	if k < 0 || d == world.Up {
		return
	}
	o := a.net.O[index*2+b2i(d != world.Down)]
	flip := d == world.Right || d == world.Down && f == 2 // the second step is the first one in a mirror
	X := x + o[4]
	if flip {
		X = x + a.fw - o[4] - o[2]
	}
	y += o[5]
	if f == sitting {
		y += a.sink[index]
	} else if f > 0 { // the head rises with every step
		y--
	}
	v.DrawEx(gfx.Sprite{Img: a.nets, X: o[0] + k*o[2], Y: o[1], W: o[2], H: o[3]}, X, y, flip, al)
}

// Head is the head and shoulders of a villager's sprite, whatever his height: 26 wide, h tall.
func (a *Art) Head(index, h int) gfx.Sprite {
	s, _ := a.Folk(index, world.Down, 0)
	return crown(s, h)
}

// crown cuts the uppermost h rows off a figure, from the top of its head down.
func crown(s gfx.Sprite, h int) gfx.Sprite {
	top := 0
scan:
	for ; top < s.H-h; top++ {
		for x := 0; x < s.W; x++ {
			if s.Img.Pix[(s.Y+top)*s.Img.W+s.X+x]>>24 > 0 {
				break scan
			}
		}
	}
	return s.Sub(2, top, 26, h)
}

// What the player wears.
const (
	Hatted = iota
	Bare
	Groom
)

// The poses of the player besides standing and the two steps.
const (
	Raise = iota + 3
	Swing
	Spent // hands on his knees
	Kneel
	Brow // a hand to his brow
	Seated
)

// The faces he makes, in the order of NET in art/nguoi.py.
var nets = [...]string{"", "nham", "vui", "met", "xanh", "choang", "gian", "buon", "ngac", "ngai", "ret", "nong", "an", "an1", "ngap"}

// Me is the player with his everyday face.
func (a *Art) Me(d world.Dir, f, look int) (s gfx.Sprite, flip bool) { return a.MeAs(d, f, look, "") }

func (a *Art) MeAs(d world.Dir, f, look int, net string) (s gfx.Sprite, flip bool) {
	row := int(d)
	if d == world.Right {
		row, flip = 2, true
	}
	x := row*9 + f
	if f >= Scoop {
		x = 27 + row*3 + f - Scoop
	}
	return gfx.Sprite{Img: a.me, X: x * a.fw, Y: (look*len(nets) + slices.Index(nets[:], net)) * a.fh, W: a.fw, H: a.fh}, flip
}
