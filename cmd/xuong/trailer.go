package main

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/bot"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/scene"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// The long clip of a chapter. It is a letter back to the grandfather, whose own letter had one line: every caption is one of
// the answer. What is seen is the game itself, filmed without boards. Each scene goes into a file of its own, so that one can
// be taken again alone; the tune is laid under all of them at the end. How to call it stands in main.go.

//go:embed trailer.txt
var letterTune string

const (
	beat = 30 // frames: the tune has 120 of them a minute
	bar  = 4 * beat
	sw   = 1920
	sh   = 1080
)

// reel is one scene. It lasts so many bars, during which the tune is so many decibels louder than elsewhere.
type reel struct {
	name string
	bars int
	loud float64
	film func(*trailer)
}

type trailer struct {
	db    *data.DB
	art   *scene.Art
	ear   *audio.Mixer
	pic   *gfx.Image // the picture being made
	ink   *gfx.Image // the captions on it
	spare *gfx.Image
	lines []caption
	n     int     // frames of this scene so far
	long  int     // and how many it has
	light float64 // 0 = dark
	white float64 // 1 = white
	near  float64 // how loud the noises are

	pipe  io.WriteCloser
	rgb   []byte
	sound []byte
	sheet int // > 0: no video, only every nth frame, for a contact sheet
	one   int // > 0: no video, only that frame, as large as it is
	shots []*gfx.Image
}

// caption is a line of the letter. It writes itself, stands there and goes.
type caption struct {
	from, to int
	text     string
	his      bool // the grandfather's own words
	bare     bool // no shade behind it
	y        int  // of 270, 0 = where they usually stand
}

// say shows a line from one beat to another.
func (t *trailer) say(from, to float64, text string) *caption {
	t.lines = append(t.lines, caption{from: int(from * beat), to: int(to * beat), text: text})
	return &t.lines[len(t.lines)-1]
}

// b is how many beats of the scene are over.
func (t *trailer) b() float64 { return float64(t.n) / beat }

// roll films until so many beats of the scene are over; draw makes the picture for the part of the way that is done, 0..1.
func (t *trailer) roll(until float64, draw func(k float64)) {
	from, to := t.n, int(until*beat)
	for t.n < to {
		draw(float64(t.n-from) / float64(max(1, to-from-1)))
		t.put()
	}
}

// put finishes the picture and sends it off with its sound.
func (t *trailer) put() {
	t.letters()
	b := make([]byte, audio.Rate/60*8)
	t.ear.Read(b)
	for i := 0; i < len(b); i += 4 {
		binary.LittleEndian.PutUint32(b[i:], bits(frombits(binary.LittleEndian.Uint32(b[i:]))*float32(t.near)))
	}
	t.sound = append(t.sound, b...)
	t.n++
	if t.one > 0 && t.n != t.one || t.sheet > 0 && (t.n-1)%t.sheet != 0 {
		return
	}
	var lut [256]byte
	for i := range lut {
		v := float64(i) * t.light
		lut[i] = byte(min(255, v+(255-v)*t.white))
	}
	if t.pipe == nil {
		k := 3
		if t.one > 0 {
			k = 1
		}
		o := gfx.New(sw/k, sh/k)
		for y := range o.H {
			for x := range o.W {
				c := t.pic.Pix[(y*k+k/2)*sw+x*k+k/2]
				o.Pix[y*o.W+x] = uint32(lut[byte(c)]) | uint32(lut[byte(c>>8)])<<8 | uint32(lut[byte(c>>16)])<<16 | 0xff000000
			}
		}
		t.shots = append(t.shots, o)
		return
	}
	for i, c := range t.pic.Pix {
		t.rgb[i*3], t.rgb[i*3+1], t.rgb[i*3+2] = lut[byte(c)], lut[byte(c>>8)], lut[byte(c>>16)]
	}
	if _, err := t.pipe.Write(t.rgb); err != nil {
		log.Fatal(err)
	}
}

const (
	pen = 1.5 // frames for a letter
	nib = 4   // screen pixels for one of the captions'
	low = 222 // where they stand, of 270
)

// letters draws the captions of this moment, on a shade that comes and goes with them.
func (t *trailer) letters() {
	f := t.art.F
	for _, c := range t.lines {
		if t.n < c.from || t.n >= c.to {
			continue
		}
		in, out := min(1, float64(t.n-c.from)/14), min(1, float64(c.to-t.n)/10)
		l, mid := strings.Split(c.text, "\n"), c.y
		if mid == 0 {
			mid = low
		}
		if !c.bare {
			for y := range sh { // darkest behind the words
				d := math.Abs(float64(y)-float64(mid+8)*nib) / float64(96+len(l)*44)
				if d < 1 {
					a := uint32(150 * min(in, out) * smooth(1-d))
					row := t.pic.Pix[y*sw : y*sw+sw]
					for x, p := range row {
						row[x] = gfx.Mix(p, night, a)
					}
				}
			}
		}
		t.ink.Clear(0)
		left := float64(t.n-c.from) / pen
		col := gfx.RGB(0xfff6dc)
		if c.his {
			col = gfx.RGB(0xffdc7c)
		}
		for i, s := range l {
			r := []rune(s)
			show := min(len(r), int(left))
			if left -= float64(len(r)); show > 0 {
				t.ink.Text(f, string(r[:show]), t.ink.W/2-f.Width(s), mid+(i*2-len(l)+1)*13, gfx.Style{Col: col, Outline: night, Big: true})
			}
			if w := f.Width(s) * 2 * nib; w > sw-100 {
				log.Fatal("too long: ", s)
			}
		}
		t.lay(t.ink, nib, uint32(255*out))
	}
}

// lay puts a layer over the whole picture, k screen pixels for one of its own.
func (t *trailer) lay(m *gfx.Image, k int, a uint32) {
	for y := range m.H {
		for x, p := range m.Pix[y*m.W : y*m.W+m.W] {
			if p>>24 == 0 {
				continue
			}
			for j := range k {
				o := (y*k+j)*sw + x*k
				for i := range k {
					t.pic.Pix[o+i] = gfx.Mix(t.pic.Pix[o+i], p|0xff000000, a*(p>>24)/255)
				}
			}
		}
	}
}

var night = gfx.RGB(0x1a1020)

// lens says which part of a source fills the picture: the source point in its upper left corner, and screen pixels for one of
// the source. Pixels that lie on the edge of two are mixed, so that a slow camera does not make them crawl.
func (t *trailer) lens(s *gfx.Image, x, y, k float64) { stretch(t.pic, s, x, y, k) }

type tap struct {
	i, n int // the first source pixel, and how many
	w    [6]uint32
}

func taps(n, size int, at, k float64) []tap {
	l := make([]tap, n)
	for i := range l {
		a := at + float64(i)/k
		b := a + 1/k
		q := tap{i: int(math.Floor(a))}
		sum := uint32(0)
		for j := q.i; float64(j) < b && q.n < len(q.w); j++ {
			w := uint32(math.Round(256 * k * (min(b, float64(j+1)) - max(a, float64(j)))))
			if w == 0 && q.n == 0 {
				q.i++
				continue
			}
			q.w[q.n] = w
			q.n++
			sum += w
		}
		for q.n > 1 && q.w[q.n-1] == 0 {
			q.n--
		}
		q.w[0] += 256 - sum
		l[i] = q
	}
	return l
}

// stretch is the sampler behind lens. What lies outside the source is black.
func stretch(o, s *gfx.Image, x, y, k float64) {
	xs, ys := taps(o.W, s.W, x, k), taps(o.H, s.H, y, k)
	rows := map[int][]uint32{}
	row := func(j int) []uint32 {
		if r := rows[j]; r != nil {
			return r
		}
		r := make([]uint32, o.W)
		for a := range rows {
			if a < j-6 {
				r = rows[a]
				delete(rows, a)
				break
			}
		}
		if j < 0 || j >= s.H {
			clear(r)
			rows[j] = r
			return r
		}
		src := s.Pix[j*s.W : j*s.W+s.W]
		at := func(i int) uint32 {
			if i < 0 || i >= len(src) {
				return 0
			}
			return src[i]
		}
		for i := range xs {
			q := &xs[i]
			if q.n == 1 {
				r[i] = at(q.i) & 0xffffff
				continue
			}
			rb, g := uint32(0), uint32(0)
			for n := range q.n {
				c := at(q.i + n)
				rb += c & 0xff00ff * q.w[n]
				g += c >> 8 & 255 * q.w[n]
			}
			r[i] = rb>>8&0xff00ff | g&0xff00
		}
		rows[j] = r
		return r
	}
	for i := range ys {
		q, out := &ys[i], o.Pix[i*o.W:i*o.W+o.W]
		if q.n == 1 {
			for x, c := range row(q.i) {
				out[x] = c | 0xff000000
			}
			continue
		}
		if q.n == 2 {
			a, b, u, v := row(q.i), row(q.i+1), q.w[0], q.w[1]
			for x := range out {
				c, d := a[x], b[x]
				out[x] = (c&0xff00ff*u+d&0xff00ff*v)>>8&0xff00ff | (c>>8&255*u+d>>8&255*v)&0xff00 | 0xff000000
			}
			continue
		}
		var l [6][]uint32
		for n := range q.n {
			l[n] = row(q.i + n)
		}
		for x := range out {
			rb, g := uint32(0), uint32(0)
			for n := range q.n {
				c := l[n][x]
				rb += c & 0xff00ff * q.w[n]
				g += c >> 8 & 255 * q.w[n]
			}
			out[x] = rb>>8&0xff00ff | g&0xff00 | 0xff000000
		}
	}
}

// hush lets everything end that is still to be heard, of the last scene or of what happened before this one began.
func (t *trailer) hush() { t.ear.Read(make([]byte, 3*audio.Rate*8)) }

// see puts what a game shows into the picture: the village, and with ui the boards over it.
func (t *trailer) see(g *scene.Game, ui bool) {
	k, x, y := float64(g.ViewZ), 0., 0.
	if l := g.Lens; l.K > 0 {
		k, x, y = k*l.K, l.X, l.Y
	}
	t.lens(g.View, x, y, k*3/float64(g.Scale))
	if !ui {
		return
	}
	for y := range sh {
		for x := range sw {
			if u := g.UI.Pix[y/3*640+x/3]; u>>24 > 0 {
				p := &t.pic.Pix[y*sw+x]
				*p = gfx.Mix(*p, u|0xff000000, u>>24)
			}
		}
	}
}

// crop shows only a part of the picture, from x, y on and k times as large.
func (t *trailer) crop(x, y, k float64) {
	t.pic, t.spare = t.spare, t.pic
	stretch(t.pic, t.spare, x, y, k)
}

// still is a painted picture; the camera looks at a point of it, z times as near as it takes to fill the screen.
func (t *trailer) still(l []*gfx.Image, every int, x, y, z float64) {
	s := l[t.n/every%len(l)]
	k := max(sw/float64(s.W), sh/float64(s.H)) * z
	w, h := sw/k, sh/k
	t.lens(s, max(0, min(float64(s.W)-w, x-w/2)), max(0, min(float64(s.H)-h, y-h/2)), k)
}

// painted loads the pictures of a still.
func (t *trailer) painted(name string) (l []*gfx.Image) {
	for i := 0; ; i++ {
		b, err := heomay.FS.ReadFile(fmt.Sprintf("assets/phim/%s.%d.png", name, i))
		if err != nil {
			if i == 0 {
				log.Fatal(err)
			}
			return l
		}
		p, err := gfx.DecodePNG(b)
		if err != nil {
			log.Fatal(err)
		}
		l = append(l, p)
	}
}

// farm is a running game of its own, heard or not, in which everybody knows everybody and no love story comes in between.
func (t *trailer) farm(loud bool) *bot.Bot {
	var snd scene.Sound = scene.Mute{}
	if loud {
		snd = t.ear
	}
	dir, _ := os.MkdirTemp("", "xuong")
	g := scene.NewGame(t.db, t.art, snd, dir)
	f := &film{Bot: bot.New(g)}
	neighbourly(f)
	g.Set.Music, g.Set.Effects = 0, 8
	t.ear.Volume(0, .8)
	g.S.Count["bo_chi_dan"] = 1
	f.Frame = func() {}
	return f.Bot
}

// smooth is a way that starts and ends gently.
func smooth(k float64) float64 { k = max(0, min(1, k)); return k * k * (3 - 2*k) }

// between is the point k of the way from a to b.
func between(a, b, k float64) float64 { return a + (b-a)*k }

func (t *trailer) shoot(r reel, dir string) {
	t.n, t.long, t.lines, t.light, t.white, t.near = 0, r.bars*bar, nil, 1, 0, 1
	t.sound, t.shots = t.sound[:0], nil
	t.ear.Volume(0, .8)
	t.ear.Ambient("")
	t.hush()
	name := filepath.Join(dir, r.name)
	var cmd *exec.Cmd
	if t.sheet+t.one == 0 {
		cmd = exec.Command("ffmpeg", "-y", "-v", "error", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", "1920x1080", "-r", "60", "-i", "-", "-c:v", "libx264", "-preset", "fast", "-crf", "17", "-pix_fmt", "yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-vf", "scale=out_color_matrix=bt709", "-video_track_timescale", "15360", name+".tmp.mp4")
		cmd.Stderr = os.Stderr
		var err error
		if t.pipe, err = cmd.StdinPipe(); err != nil {
			log.Fatal(err)
		}
		if err = cmd.Start(); err != nil {
			log.Fatal(err)
		}
	}
	r.film(t)
	if t.n != t.long {
		log.Fatalf("%s: %d frames, wanted %d", r.name, t.n, t.long)
	}
	if cmd == nil {
		return
	}
	t.pipe.Close()
	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(name+".f32", t.sound, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.Rename(name+".tmp.mp4", name+".mp4"); err != nil {
		log.Fatal(err)
	}
}

// letter makes the trailer, or pictures of it: canh=a+b takes only these scenes again, khung=30 is a contact sheet, hinh=200
// one frame of a scene.
func letter(db *data.DB, art *scene.Art, out string, m map[string]string) {
	ear, err := audio.New(heomay.FS)
	if err != nil {
		log.Fatal(err)
	}
	ear.Wait()
	if err := ear.Learn("thu_gui_ong", letterTune); err != nil {
		log.Fatal(err)
	}
	t := &trailer{db: db, art: art, ear: ear, pic: gfx.New(sw, sh), ink: gfx.New(sw/nib, sh/nib), spare: gfx.New(sw, sh), rgb: make([]byte, sw*sh*3), sheet: num(m, "khung", 0), one: num(m, "hinh", 0)}
	dir := out + ".canh"
	os.MkdirAll(dir, 0o755)
	only := strings.FieldsFunc(m["canh"], func(r rune) bool { return r == '+' })
	var shots []*gfx.Image
	for _, r := range reels {
		if len(only) == 0 || slices.Contains(only, r.name) {
			t.shoot(r, dir)
			shots = append(shots, t.shots...)
			fmt.Print(r.name, " ")
		}
	}
	fmt.Println()
	if t.pipe == nil {
		save(out, grid(shots, num(m, "cols", 4)))
		return
	}
	t.join(out, dir)
}

// join puts the scenes one after the other and the tune under them.
func (t *trailer) join(out, dir string) {
	var list strings.Builder
	var noises []byte
	for _, r := range reels {
		p, err := filepath.Abs(filepath.Join(dir, r.name))
		if err != nil {
			log.Fatal(err)
		}
		b, err := os.ReadFile(p + ".f32")
		if err != nil {
			fmt.Println("not yet filmed:", r.name)
			return
		}
		fmt.Fprintf(&list, "file '%s.mp4'\n", p)
		noises = append(noises, b...)
	}
	t.ear.Volume(1, 0)
	t.ear.Ambient("")
	t.hush()
	t.ear.Music("thu_gui_ong")
	music := make([]byte, len(noises))
	t.ear.Read(music)
	at, now, want := 0, math.Pow(10, reels[0].loud/20), 1.
	for _, r := range reels {
		want = math.Pow(10, r.loud/20)
		for range r.bars * bar * audio.Rate / 60 {
			now += (want - now) * .0006
			for range 2 {
				v := frombits(binary.LittleEndian.Uint32(music[at:]))*float32(now) + frombits(binary.LittleEndian.Uint32(noises[at:]))
				binary.LittleEndian.PutUint32(noises[at:], bits(v*.5)) // room for both; the level is set below
				at += 4
			}
		}
	}
	must(os.WriteFile(filepath.Join(dir, "noi.txt"), []byte(list.String()), 0o644))
	must(os.WriteFile(filepath.Join(dir, "tieng.wav"), wave(noises), 0o644))
	c := exec.Command("ffmpeg", "-y", "-v", "error", "-f", "concat", "-safe", "0", "-i", filepath.Join(dir, "noi.txt"), "-i", filepath.Join(dir, "tieng.wav"), "-map", "0:v", "-map", "1:a", "-c:v", "copy", "-af", "volume=6dB,alimiter=limit=0.84:attack=4:release=80:level=false", "-c:a", "aac", "-b:a", "256k", "-movflags", "+faststart", out)
	c.Stderr = os.Stderr
	must(c.Run())
	fmt.Printf("%s: %.1f s\n", out, float64(len(noises))/8/audio.Rate)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
