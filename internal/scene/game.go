package scene

import (
	"encoding/json"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"os"
	"path/filepath"
)

// Btn is a button of the game, whatever key, mouse button or pad button sends it.
type Btn uint32

const (
	BUp Btn = 1 << iota
	BDown
	BLeft
	BRight
	BOk   // E, Enter, left mouse, pad A
	BAlt  // F, right mouse, pad X: give or eat what is in the hand
	BBack // Esc, pad B
	BBag  // Tab, I, pad Y
	BMap  // M, pad select
	BFolk // J, the book of people
	BRun  // Shift
	BPrev // Q, pad LB
	BNext // R, pad RB
	BIn   // zoom
	BOut
	BMenu    // pad start
	btnCount = iota
)

// Input is one frame of the player's hands.
type Input struct {
	Held   Btn
	MX, MY int  // mouse on the 640x360 board
	Moved  bool // the mouse moved or was pressed
	Click  bool // left button: BOk comes with it
	Drag   bool // the left button stays down
	Wheel  int
	Slot   int // 1..8 when a number key was pressed
	Text   []rune
	Rub    bool // backspace
	Pad    bool // the last button came from a pad
}

// Sound is what the game asks of the loudspeaker. A silent one is used by tests.
type Sound interface {
	Play(name string)
	Music(name string)             // changes tune with a short fade; "" = silence
	Ambient(name string)           // rain, wind, crickets, waves
	Volume(music, effects float64) // 0..1
}

type Mute struct{}

func (Mute) Play(string)             {}
func (Mute) Music(string)            {}
func (Mute) Ambient(string)          {}
func (Mute) Volume(float64, float64) {}

// Scene is one layer: the village, a talk over it, a menu over that.
type Scene interface {
	Update(g *Game)
	Draw(g *Game)
}

// Settings outlive any single farm.
type Settings struct {
	Music, Effects int  // 0..10
	Pace           int  // 0 slow, 1 normal, 2 fast clock
	Dash           bool // runs without Shift, and walks with it
	Full           bool
	Far            int // how many steps the village is seen from farther away than from close by
	Words          int // 0 slow, 1 normal, 2 at once
}

type Game struct {
	DB       *data.DB
	A        *Art
	S        *sim.State
	W        *world.World
	Snd      Sound
	Dir      string // saves
	Slot     int
	Set      Settings
	In       Input
	Hit      Btn // pressed this frame
	Rep      Btn // pressed, or held long enough to repeat
	held     [btnCount]int
	stack    []Scene
	View     *gfx.Image // the village, resized by zoom
	UI       *gfx.Image
	P        Pen
	Scale    int // screen pixels per board pixel
	ViewZ    int // screen pixels per village pixel
	Lens     sight
	Fit      bool
	T        int
	fade     float64
	fadeTo   float64
	mid      func() // runs when the screen is dark
	Quit     bool
	cam      [2]float64
	msg      []note
	parts    particles
	feel     feeling
	lamp     lamps
	below    *deep // the storey of a mine one is on, painted
	bugs     swarm
	airKey   tint
	airLut   *[3][256]uint8
	said     []string // lines heard lately
	lastWho  *data.Person
	lastTalk int
	banner   string // the name of a feast, in large letters
	bannerT  int
	under    string // a second line, smaller
	flash    int    // of a camera
	mouse    bool   // the mouse was used last: an open sheet shows where to close it
	rang     int    // the minute at which the temple bell was last heard
	rumoured int    // the day, plus one, on which something going on has been told
	asked    int    // what a villager has already asked for in this talk: 1 a favour, 2 a hand at his work
}

type note struct {
	text string
	icon gfx.Sprite
	t    int
	last int  // frames it stays
	dawn bool // news of the night: it waits until he is up and about
}

func NewGame(db *data.DB, a *Art, snd Sound, dir string) *Game {
	g := &Game{DB: db, A: a, Snd: snd, Dir: dir, Scale: 3, UI: gfx.New(640, 360), Set: Settings{Music: 7, Effects: 8, Pace: 1, Full: true, Words: 1}}
	if b, err := os.ReadFile(filepath.Join(dir, "caidat.json")); err == nil {
		json.Unmarshal(b, &g.Set)
	}
	g.P = Pen{Image: g.UI, A: a}
	g.applySound()
	g.Push(newTitle(g))
	return g
}

func (g *Game) applySound() { g.Snd.Volume(float64(g.Set.Music)/10, float64(g.Set.Effects)/10) }

func (g *Game) saveSettings() {
	if b, err := json.Marshal(g.Set); err == nil && os.MkdirAll(g.Dir, 0o755) == nil {
		os.WriteFile(filepath.Join(g.Dir, "caidat.json"), b, 0o644)
	}
}

func (g *Game) Push(s Scene) { g.stack = append(g.stack, s) }
func (g *Game) Pop()         { g.stack = g.stack[:len(g.stack)-1] }
func (g *Game) Top() Scene   { return g.stack[len(g.stack)-1] }

// Reset leaves only one scene.
func (g *Game) Reset(s Scene) { g.stack = []Scene{s} }

func (g *Game) hit(b Btn) bool  { return g.Hit&b != 0 }
func (g *Game) rep(b Btn) bool  { return g.Rep&b != 0 }
func (g *Game) down(b Btn) bool { return g.In.Held&b != 0 }

// Typing is true while a name is being written, when letters are not commands.
func (g *Game) Typing() bool {
	switch t := g.Top().(type) {
	case *title:
		return t.mode == 3
	case *naming:
		return true
	}
	return false
}

// Leave is the closing of the window: the day since the last sleep would be lost, so it asks once.
func (g *Game) Leave() {
	if _, asked := g.Top().(*talk); asked || len(g.stack) == 0 {
		g.Quit = true
		return
	}
	if _, ok := g.stack[0].(*title); ok {
		g.Quit = true
		return
	}
	g.Ask(nil, "", "Thoát game? Chuyện từ sáng nay tới giờ sẽ mất, vì game chỉ lưu khi đi ngủ.", []string{"Thoát", "Chơi tiếp"}, func(i int) { g.Quit = i == 0 })
}

// Fade darkens the screen, runs f, and lightens it again.
func (g *Game) Fade(f func()) {
	if g.mid == nil {
		g.fadeTo, g.mid = 1, f
	}
}

// Busy is true while the screen changes; nobody should press anything then.
func (g *Game) Busy() bool {
	switch g.Top().(type) {
	case *swoon, *waking:
		return true
	}
	return g.mid != nil
}

// Note shows a short message at the side.
func (g *Game) Note(s string, icon gfx.Sprite) {
	if icon.Ok() && max(icon.W, icon.H) > 18 { // the picture of an animal
		icon = g.A.Small(icon, 18)
	}
	g.msg = append(g.msg, note{text: s, icon: icon, last: 170 + 2*max(0, len([]rune(s))-24)}) // a long one takes longer to read
	if len(g.msg) > 8 {
		g.msg = g.msg[1:]
	}
}

// News is a note for the morning: eight seconds, counted only when nothing else is on the screen.
func (g *Game) News(s string, icon gfx.Sprite) {
	g.Note(s, icon)
	m := &g.msg[len(g.msg)-1]
	m.last, m.dawn = 480, true
}

// waits tells whether a note of the morning is held back: he is still talking, or looks into his bag.
func (g *Game) waits(m *note) bool { return m.dawn && (len(g.stack) > 1 || g.Busy()) }

// Update advances one sixtieth of a second.
func (g *Game) Update(in Input) {
	g.T++
	g.In, g.Hit, g.Rep = in, 0, 0
	for i := range g.held {
		if in.Held>>i&1 == 1 {
			g.held[i]++
			if n := g.held[i]; n == 1 {
				g.Hit |= 1 << i
				g.Rep |= 1 << i
			} else if n > 22 && n%6 == 0 {
				g.Rep |= 1 << i
			}
		} else {
			g.held[i] = 0
		}
	}
	if in.Moved || in.Click {
		g.mouse = true
	} else if in.Held != 0 {
		g.mouse = false
	}
	if g.mid != nil || g.fade > 0 {
		if g.fade < g.fadeTo {
			g.fade = min(1, g.fade+1./16)
		} else if g.fade > g.fadeTo {
			g.fade = max(0, g.fade-1./16)
		}
		if g.mid != nil && g.fade >= 1 {
			f := g.mid
			g.mid, g.fadeTo = nil, 0
			f()
		}
		if g.mid != nil {
			return
		}
	}
	if g.flash > 0 {
		g.flash--
	}
	if g.bannerT > 0 {
		g.bannerT--
	}
	if g.feel.t > 0 {
		g.feel.pass()
	}
	for i := 0; i < len(g.msg); i++ {
		if g.waits(&g.msg[i]) {
			continue
		}
		if g.msg[i].t++; g.msg[i].t > g.msg[i].last {
			g.msg = append(g.msg[:i], g.msg[i+1:]...)
			i--
		}
	}
	if in.Click {
		if b := g.named(); b != 0 {
			g.In.Click, g.Hit = false, b
		} else if x, y, ok := g.shutter(); ok && (g.onShutter(x, y) || g.beside()) {
			g.In.Click, g.Hit = false, BBack
		}
	}
	g.Top().Update(g)
}

// named is the button whose key is drawn under the mouse, 0 when there is none. In the village a prompt floats over things
// that can be clicked on themselves.
func (g *Game) named() Btn {
	if _, ok := g.Top().(*play); ok {
		return 0
	}
	if t, ok := g.Top().(*talk); g.P.skip > 0 && g.In.MX > g.P.skip-4 && g.In.MY < 18 && !(ok && len(t.picks) > 0) { // an answer is not skipped
		return BBack
	}
	for _, k := range g.P.caps {
		if x, y := g.In.MX-k.x, g.In.MY-k.y; x < -2 || x > k.w+2 || y < -3 || y > 13 {
			continue
		}
		for _, b := range [...]Btn{BOk, BAlt, BBack, BBag, BMap, BFolk, BPrev, BNext} {
			if g.keyName(b) == k.name {
				return b
			}
		}
	}
	return 0
}

// shutter is where the mouse puts an open sheet away, as Esc does: at the top right of its boards.
func (g *Game) shutter() (x, y int, ok bool) {
	switch q := g.Top().(type) {
	case *litter:
		if q.none == nil { // one of them has to be taken
			return
		}
	case *bag, *bench, *shop, *calendar, *folk, *household, *stock, *promises, *album, *years, *notices, *giving, *pause, *keys,
		*chooser, *records, *pond, *attic, *jars, *trial, *lift, *bets, *exchange:
	default:
		return
	}
	for _, b := range g.P.boards { // of the upper ones the last to the right
		if r := b[0] + b[2]; !ok || b[1] < y-8 || b[1] < y+8 && r > x {
			x, y, ok = r, b[1], true
		}
	}
	return min(x-4, 632), max(y+5, 8), ok
}

func (g *Game) onShutter(x, y int) bool { return abs(g.In.MX-x) < 9 && abs(g.In.MY-y) < 9 }

// beside tells whether the mouse is well outside the open sheet: not between its boards, and not on the title over them.
func (g *Game) beside() bool {
	for _, b := range g.P.boards {
		if x, y := g.In.MX-b[0], g.In.MY-b[1]; x > -12 && x < b[2]+12 && y > -30 && y < b[3]+12 {
			return false
		}
	}
	return true
}

// covers marks scenes that hide everything under them.
type covers interface{ Covers() bool }

// Draw paints both layers: the village (View) and the boards over it (UI).
func (g *Game) Draw() {
	g.UI.Clear(0)
	g.P.skip = 0
	from := 0
	for i, s := range g.stack {
		if c, ok := s.(covers); ok && c.Covers() {
			from = i
		}
	}
	for _, s := range g.stack[from:] {
		g.P.boards, g.P.caps = g.P.boards[:0], g.P.caps[:0]
		s.Draw(g)
	}
	if x, y, ok := g.shutter(); ok && g.mouse {
		g.P.Cross(x, y, g.onShutter(x, y))
	}
	if g.bannerT > 0 {
		y := 34 - max(0, max(g.bannerT-188, 12-g.bannerT))*7
		if g.under != "" {
			g.P.Leaf(320, y+32, g.under)
		}
		g.P.BigLeaf(320, y, g.banner)
	}
	if g.flash > 0 {
		g.UI.Shade(0, 0, g.UI.W, g.UI.H, white, uint32(min(255, g.flash*g.flash/5)))
	}
	y := 66
	for _, m := range g.msg {
		if g.waits(&m) {
			continue
		}
		w := g.A.F.Width(m.text) + 16
		if m.icon.Ok() {
			w += 18
		}
		x := 634 - w
		if m.t < 12 {
			x += (12 - m.t) * 12
		} else if m.t > m.last-14 {
			x += (m.t - m.last + 14) * 14
		}
		g.P.Green(x, y, w, 20)
		if m.icon.Ok() {
			g.P.Mid(m.icon, x+5, y+1, 18)
		}
		g.P.TR(m.text, x+w-8, y+7, ink)
		y += 23
	}
	if g.fade > 0 {
		a := uint32(g.fade * 255)
		g.View.Shade(0, 0, g.View.W, g.View.H, gfx.RGB(0x140c1c), a)
		g.UI.Shade(0, 0, 640, 360, gfx.RGB(0x140c1c), a)
	}
}

// sight looks at the village canvas a little closer than its pixels are drawn: K times, beginning at X, Y. While a camera
// moves, it moves by pixels of the screen, and comes closer without steps.
type sight struct{ K, X, Y float64 }

// Sight is what the window needs to show the canvas: how large its pixels are, and where its corner lies.
func (g *Game) Sight() (k, x, y float64) {
	k = float64(g.ViewZ)
	if l := g.Lens; l.K > 0 {
		k *= l.K
		x, y = -math.Round(l.X*k), -math.Round(l.Y*k)
	}
	return k, x, y
}

// zoom sizes the village canvas: z screen pixels for each of its pixels.
func (g *Game) zoom(z int) { g.canvas(z, 0) }

// canvas makes it larger than the screen by some pixels more, for a lens that lies between two of them.
func (g *Game) canvas(z, more int) {
	z = max(g.Scale, min(g.Scale*3, z))
	w, h := (640*g.Scale+z-1)/z+more, (360*g.Scale+z-1)/z+more
	if g.View == nil || g.View.W != w || g.View.H != h {
		g.View = gfx.New(w, h)
	}
	g.ViewZ, g.Lens = z, sight{}
}

// Still fills the village layer with one colour: for full-screen boards.
func (g *Game) Still(c gfx.Color) {
	g.zoom(g.Scale)
	g.View.Clear(c)
}

// Shot flattens both layers into one picture, k times the board: used for screenshots and films.
func (g *Game) Shot(k int) *gfx.Image {
	o := gfx.New(640*k, 360*k)
	z, x0, y0 := g.Sight()
	at := func(i int, off float64, n int) int {
		return max(0, min(n-1, int((float64(i)*float64(g.Scale)/float64(k)-off)/z)))
	}
	cols := make([]int, o.W)
	for x := range cols {
		cols[x] = at(x, x0, g.View.W)
	}
	for y := 0; y < o.H; y++ {
		row, uy := at(y, y0, g.View.H)*g.View.W, y/k
		for x, vx := range cols {
			c := g.View.Pix[row+vx]
			if u := g.UI.Pix[uy*640+x/k]; u>>24 == 255 {
				c = u
			} else if a := u >> 24; a > 0 {
				c = blend(c, u, a)
			}
			o.Pix[y*o.W+x] = c | 0xff000000
		}
	}
	return o
}

func blend(d, s gfx.Color, a uint32) gfx.Color {
	r := func(sh uint) uint32 { x, y := d>>sh&255, s>>sh&255; return (x*(255-a) + y*a) / 255 << sh }
	return r(0) | r(8) | r(16)
}
