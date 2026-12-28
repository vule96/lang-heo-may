// Làng Heo May: the window, the hands and the loudspeaker. The game itself is in internal/scene.
package main

import (
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"image"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
	"unsafe"

	"github.com/hajimehoshi/ebiten/v2"
	eaudio "github.com/hajimehoshi/ebiten/v2/audio"
)

const boardW, boardH = 640, 360

const title = "Làng Heo May"

type window struct {
	g        *scene.Game
	hand     hand
	view, ui *ebiten.Image
	board    *ebiten.Image // only for windows that are not a whole multiple of the board
	pm       []gfx.Color   // ui with premultiplied alpha
	x, y, k  float64       // where the board lies on the screen
	full     bool
	seen     bool // the window has had the focus: from then on, losing it stops the clock
}

func (w *window) Update() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = crash(r)
		}
	}()
	in := w.hand.read(w)
	if w.seen = w.seen || ebiten.IsFocused(); !w.seen || ebiten.IsFocused() {
		w.g.Update(in)
	}
	if w.hand.full {
		w.g.Set.Full = !w.g.Set.Full
	}
	if w.full != w.g.Set.Full {
		w.full = w.g.Set.Full
		ebiten.SetFullscreen(w.full)
	}
	if ebiten.IsWindowBeingClosed() {
		w.g.Leave()
	}
	if w.g.Quit {
		return ebiten.Termination
	}
	return nil
}

// Layout works in real pixels, so nothing is stretched twice on screens set to 125% or 150%.
func (w *window) Layout(ow, oh int) (int, int) {
	s := ebiten.Monitor().DeviceScaleFactor()
	W, H := int(float64(ow)*s), int(float64(oh)*s)
	w.k = max(.5, min(float64(W)/boardW, float64(H)/boardH))
	n := int(w.k)
	if w.k-float64(n) < .02 {
		w.k = float64(n)
	} else {
		n++
	}
	w.g.Scale = n
	w.x, w.y = float64(int(float64(W)-boardW*w.k)/2), float64(int(float64(H)-boardH*w.k)/2)
	return W, H
}

func (w *window) Draw(screen *ebiten.Image) {
	w.g.Draw()
	v, u := w.g.View, w.g.UI
	if w.view == nil || w.view.Bounds().Dx() != v.W || w.view.Bounds().Dy() != v.H {
		w.view = ebiten.NewImage(v.W, v.H)
	}
	if w.ui == nil {
		w.ui, w.pm = ebiten.NewImage(boardW, boardH), make([]gfx.Color, boardW*boardH)
	}
	for i, c := range u.Pix {
		if a := c >> 24; a < 255 && a > 0 {
			c = (c&255)*a/255 | (c>>8&255)*a/255<<8 | (c>>16&255)*a/255<<16 | a<<24
		}
		w.pm[i] = c
	}
	w.view.WritePixels(bytesOf(v.Pix))
	w.ui.WritePixels(bytesOf(w.pm))
	n := w.g.Scale
	whole := float64(n) == w.k
	to, x, y := screen, w.x, w.y
	if !whole { // paint at the next whole size, then shrink smoothly
		if w.board == nil || w.board.Bounds().Dx() != boardW*n {
			w.board = ebiten.NewImage(boardW*n, boardH*n)
		}
		to, x, y = w.board, 0, 0
	}
	var o ebiten.DrawImageOptions
	o.GeoM.Scale(float64(w.g.ViewZ), float64(w.g.ViewZ))
	o.GeoM.Translate(x, y)
	to.SubImage(image.Rect(int(x), int(y), int(x)+boardW*n, int(y)+boardH*n)).(*ebiten.Image).DrawImage(w.view, &o)
	o.GeoM.Reset()
	o.GeoM.Scale(float64(n), float64(n))
	o.GeoM.Translate(x, y)
	to.DrawImage(w.ui, &o)
	if !whole {
		o.GeoM.Reset()
		o.GeoM.Scale(w.k/float64(n), w.k/float64(n))
		o.GeoM.Translate(w.x, w.y)
		o.Filter = ebiten.FilterLinear
		screen.DrawImage(w.board, &o)
	}
}

func bytesOf(p []gfx.Color) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&p[0])), len(p)*4)
}

// crash writes what went wrong next to the saves, where it can be found and sent.
func crash(r any) error {
	s := fmt.Sprintf("%s\n%v\n\n%s", time.Now().Format(time.DateTime), r, debug.Stack())
	os.MkdirAll(sim.Dir(), 0o755)
	os.WriteFile(filepath.Join(sim.Dir(), "loi.txt"), []byte(s), 0o644)
	return fmt.Errorf("%v", r)
}

func run() error {
	db, err := data.Load(heomay.FS)
	if err != nil {
		return err
	}
	art, err := scene.LoadArt(heomay.FS)
	if err != nil {
		return err
	}
	mix, err := audio.New(heomay.FS)
	if err != nil {
		return err
	}
	w := &window{g: scene.NewGame(db, art, mix, sim.Dir())}
	w.full = w.g.Set.Full
	if p, err := eaudio.NewContext(audio.Rate).NewPlayerF32(mix); err == nil { // the mixer speaks 32-bit floats: taken for 16-bit numbers they are a roar. No loudspeaker = he plays on in silence
		p.SetBufferSize(70 * time.Millisecond)
		p.Play()
		defer p.Close()
	}
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowSizeLimits(640, 360, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
	ebiten.SetFullscreen(w.full)
	if m, err := icon(); err == nil {
		ebiten.SetWindowIcon(m)
	}
	return ebiten.RunGame(w)
}

func main() {
	if !alone() {
		return
	}
	if err := run(); err != nil {
		crash(err)
		log.Fatal(err)
	}
}
