// Package telex finds the keys that a Vietnamese typing program (UniKey, EVKey, OpenKey) keeps for itself. While one is on, a key
// that makes a marked letter never reaches the game; Backspace and the new letter come instead. With A held down, F is only seen
// as "à", the second E of two as "ê", and W alone as "ư". From the letters that change, the key can be told.
package telex

import (
	"strings"
	"sync"
	"unicode"
)

// Keys follows what arrives at a window. The zero value is ready.
type Keys struct {
	mu     sync.Mutex
	text   []rune // what the typing program believes to stand before the cursor
	was    []rune // the same when the present burst of false keys began
	burst  bool
	fresh  bool // false keys came since the last look
	packet bool // the last key down was no key but a letter sent by a program
	down   map[rune]bool
	up     map[rune]bool // let go since the burst began
}

const (
	vkBack   = 0x08
	vkPacket = 0xE7
)

// families: a letter with its variants, each in the order plain, huyền, sắc, hỏi, ngã, nặng; hats: the key that makes the variant.
var families = []struct{ set, hats string }{
	{"aàáảãạăằắẳẵặâầấẩẫậ", " wa"}, {"eèéẻẽẹêềếểễệ", " e"}, {"iìíỉĩị", " "}, {"oòóỏõọôồốổỗộơờớởỡợ", " ow"}, {"uùúủũụưừứửữự", " w"}, {"yỳýỷỹỵ", " "},
}

// Bare is a letter without its marks.
func Bare(r rune) rune {
	r = unicode.ToLower(r)
	if r == 'đ' {
		return 'd'
	}
	for _, f := range families {
		if strings.ContainsRune(f.set, r) {
			return rune(f.set[0])
		}
	}
	return r
}

// marks counts the strokes that have left a mark on a text.
func marks(text []rune) map[byte]int {
	n := map[byte]int{}
	for _, r := range text {
		r = unicode.ToLower(r)
		if r == 'đ' {
			n['d']++
		}
		for _, f := range families {
			if i := strings.IndexRune(f.set, r); i >= 0 {
				i = len([]rune(f.set[:i]))
				n[" fsrxj"[i%6]]++
				n[f.hats[i/6]]++
			}
		}
	}
	return n
}

// guess is the key, 'A' to 'Z', that turned one text into the other, or 0.
func guess(was, is []rune) rune {
	had := marks(was)
	for k, n := range marks(is) {
		if k != ' ' && n > had[k] {
			return unicode.ToUpper(rune(k))
		}
	}
	if n := len(is); n > 0 && n >= len(was) { // a mark taken back leaves the letter itself
		if r := unicode.ToUpper(is[n-1]); r >= 'A' && r <= 'Z' {
			return r
		}
	}
	return 0
}

// Press is told of every key down that does arrive.
func (t *Keys) Press(vk uintptr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.packet = vk == vkPacket; t.packet {
		return
	}
	if vk == vkBack {
		t.begin()
		t.text = t.text[:max(0, len(t.text)-1)]
		return
	}
	t.settle()
	if vk >= 'A' && vk <= 'Z' {
		delete(t.down, rune(vk)) // seen by everybody again
		t.add(unicode.ToLower(rune(vk)))
	} else if vk != 0x10 && vk != 0x14 { // anything but Shift and Caps Lock begins a new word
		t.text = t.text[:0]
	}
}

// Char is told of every letter that arrives.
func (t *Keys) Char(r rune) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if r < ' ' || !t.packet && r < 128 { // the shadow of a real key
		return
	}
	t.begin()
	t.add(r)
}

// Release is told of every key that is let go, hidden ones too.
func (t *Keys) Release(vk uintptr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.down, rune(vk))
	if vk >= '0' && vk <= '9' { // set to VNI, the mark was made with a digit, and the letter guessed would never be let go
		clear(t.down)
	}
	if t.burst {
		t.up[rune(vk)] = true
	}
}

// Forget is for a click or another window: the typing program begins afresh, and no key can be trusted to be down.
func (t *Keys) Forget() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.text, t.burst = t.text[:0], false
	clear(t.down)
}

func (t *Keys) add(r rune) {
	const keep = 12
	if t.text = append(t.text, r); len(t.text) > keep {
		t.text = append(t.text[:0], t.text[len(t.text)-keep:]...)
	}
}

func (t *Keys) begin() {
	t.fresh = true
	if !t.burst {
		t.burst = true
		t.was = append(t.was[:0], t.text...)
		if t.up == nil {
			t.up, t.down = map[rune]bool{}, map[rune]bool{}
		}
		clear(t.up)
	}
}

// settle ends a burst and names its key; quick = it has been let go already.
func (t *Keys) settle() (k rune, quick bool) {
	if !t.burst {
		return 0, false
	}
	t.burst = false
	if k = guess(t.was, t.text); k != 0 && !t.up[k] {
		t.down[k] = true
	}
	return k, t.up[k]
}

// Held lists the hidden keys that are down in this frame. A burst is read when a whole frame has brought nothing more to it.
func (t *Keys) Held() (o []rune) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.fresh {
		if k, quick := t.settle(); quick {
			o = append(o, k)
		}
	}
	t.fresh = false
	for k := range t.down {
		o = append(o, k)
	}
	return o
}
