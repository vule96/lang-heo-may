package main

import (
	"bytes"
	"heomay"
	"heomay/internal/scene"
	"heomay/internal/telex"
	"image"
	"image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var keys = map[ebiten.Key]scene.Btn{
	ebiten.KeyW: scene.BUp, ebiten.KeyArrowUp: scene.BUp, ebiten.KeyS: scene.BDown, ebiten.KeyArrowDown: scene.BDown,
	ebiten.KeyA: scene.BLeft, ebiten.KeyArrowLeft: scene.BLeft, ebiten.KeyD: scene.BRight, ebiten.KeyArrowRight: scene.BRight,
	ebiten.KeyE: scene.BOk, ebiten.KeyEnter: scene.BOk, ebiten.KeyNumpadEnter: scene.BOk, ebiten.KeySpace: scene.BOk,
	ebiten.KeyF: scene.BAlt, ebiten.KeyEscape: scene.BBack, ebiten.KeyTab: scene.BBag, ebiten.KeyI: scene.BBag,
	ebiten.KeyM: scene.BMap, ebiten.KeyJ: scene.BFolk, ebiten.KeyShiftLeft: scene.BRun, ebiten.KeyShiftRight: scene.BRun,
	ebiten.KeyQ: scene.BPrev, ebiten.KeyR: scene.BNext, ebiten.KeyEqual: scene.BIn, ebiten.KeyNumpadAdd: scene.BIn,
	ebiten.KeyMinus: scene.BOut, ebiten.KeyNumpadSubtract: scene.BOut,
}

// letters give way while a name is being typed; these keys keep their meaning.
var plain = map[ebiten.Key]bool{ebiten.KeyArrowUp: true, ebiten.KeyArrowDown: true, ebiten.KeyArrowLeft: true, ebiten.KeyArrowRight: true, ebiten.KeyEnter: true, ebiten.KeyNumpadEnter: true, ebiten.KeyEscape: true, ebiten.KeyTab: true}

var pads = map[ebiten.StandardGamepadButton]scene.Btn{
	ebiten.StandardGamepadButtonLeftTop: scene.BUp, ebiten.StandardGamepadButtonLeftBottom: scene.BDown,
	ebiten.StandardGamepadButtonLeftLeft: scene.BLeft, ebiten.StandardGamepadButtonLeftRight: scene.BRight,
	ebiten.StandardGamepadButtonRightBottom: scene.BOk, ebiten.StandardGamepadButtonRightLeft: scene.BAlt,
	ebiten.StandardGamepadButtonRightRight: scene.BBack, ebiten.StandardGamepadButtonRightTop: scene.BBag,
	ebiten.StandardGamepadButtonFrontTopLeft: scene.BPrev, ebiten.StandardGamepadButtonFrontTopRight: scene.BNext,
	ebiten.StandardGamepadButtonFrontBottomLeft: scene.BRun, ebiten.StandardGamepadButtonFrontBottomRight: scene.BRun,
	ebiten.StandardGamepadButtonCenterLeft: scene.BMap, ebiten.StandardGamepadButtonCenterRight: scene.BMenu,
	ebiten.StandardGamepadButtonLeftStick: scene.BFolk,
}

// hand gathers keyboard, mouse and pads into one frame of input.
type hand struct {
	pad    bool
	mx, my int
	full   bool // F11 or Alt+Enter was pressed
	wheel  float64
	ids    []ebiten.GamepadID
	press  []ebiten.Key
	held   int        // frames the left button has been down
	hidden telex.Keys // what a Vietnamese typing program keeps from us
	heard  bool       // listening at the window
}

func (h *hand) read(w *window) scene.Input {
	var in scene.Input
	typing := w.g.Typing()
	if !h.heard { // there is a window only after the first frame has begun
		h.heard = true
		listen(&h.hidden)
	}
	h.press = inpututil.AppendPressedKeys(h.press[:0])
	alt := ebiten.IsKeyPressed(ebiten.KeyAlt)
	h.full = inpututil.IsKeyJustPressed(ebiten.KeyF11) || alt && inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	if !alt {
		for _, k := range h.press {
			if b, ok := keys[k]; ok && (!typing || plain[k]) {
				in.Held |= b
				h.pad = false
			}
		}
		for _, r := range h.hidden.Held() {
			if b, ok := keys[ebiten.KeyA+ebiten.Key(r-'A')]; ok && !typing {
				in.Held |= b
				h.pad = false
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyZ) && !typing { // one key goes from the closest view to the widest and back
			in.Held |= scene.BOut
			if w.g.Set.Far >= w.g.Scale {
				w.g.Set.Far = -1
			}
		}
	}
	for i := range 8 {
		if inpututil.IsKeyJustPressed(ebiten.KeyDigit1+ebiten.Key(i)) || inpututil.IsKeyJustPressed(ebiten.KeyNumpad1+ebiten.Key(i)) {
			in.Slot = i + 1
		}
	}
	if typing {
		in.Text = ebiten.AppendInputChars(nil)
		if d := inpututil.KeyPressDuration(ebiten.KeyBackspace); inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || d > 24 && d%3 == 0 {
			in.Rub = true
		}
	}
	// mouse, in board pixels
	x, y := ebiten.CursorPosition()
	in.MX, in.MY = int(math.Floor((float64(x)-w.x)/w.k)), int(math.Floor((float64(y)-w.y)/w.k))
	in.Moved = in.MX != h.mx || in.MY != h.my
	h.mx, h.my = in.MX, in.MY
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		in.Click, in.Moved, h.pad = true, true, false
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		in.Held |= scene.BOk
		in.Moved = true
		h.held++
	} else {
		h.held = 0
	}
	in.Drag = h.held > 18
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		in.Held |= scene.BAlt
		in.Moved = true
	}
	_, dy := ebiten.Wheel()
	if h.wheel += dy; math.Abs(h.wheel) >= 1 { // touchpads send fractions
		in.Wheel = int(math.Copysign(1, h.wheel))
		h.wheel = 0
	}
	h.ids = ebiten.AppendGamepadIDs(h.ids[:0])
	for _, id := range h.ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		var b scene.Btn
		for k, v := range pads {
			if ebiten.IsStandardGamepadButtonPressed(id, k) {
				b |= v
			}
		}
		axis := func(a ebiten.StandardGamepadAxis, lim float64, neg, pos scene.Btn) {
			if v := ebiten.StandardGamepadAxisValue(id, a); v < -lim {
				b |= neg
			} else if v > lim {
				b |= pos
			}
		}
		axis(ebiten.StandardGamepadAxisLeftStickHorizontal, .4, scene.BLeft, scene.BRight)
		axis(ebiten.StandardGamepadAxisLeftStickVertical, .4, scene.BUp, scene.BDown)
		axis(ebiten.StandardGamepadAxisRightStickVertical, .7, scene.BIn, scene.BOut)
		if b != 0 {
			h.pad = true
			in.Held |= b
		}
	}
	in.Pad = h.pad
	return in
}

func icon() ([]image.Image, error) {
	b, err := heomay.FS.ReadFile("assets/bieu_tuong.png")
	if err != nil {
		return nil, err
	}
	m, err := png.Decode(bytes.NewReader(b))
	return []image.Image{m}, err
}
