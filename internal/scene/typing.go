package scene

import (
	"slices"
	"strings"
	"unicode"
)

// entry is a line where a name is typed.
type entry struct {
	text   []rune
	own    bool   // the player has typed here; before that the offered name is marked, and typing replaces it
	before []rune // as it was before the last run of rub-outs
	rubbed int    // frame of the last rub-out
}

const nameLen = 12

// write takes this frame's typing into a name.
func (g *Game) write(e *entry) {
	in := slices.DeleteFunc(slices.Clone(g.In.Text), func(r rune) bool { return r < ' ' || !g.A.F.Has(string(r)) })
	if e.feed(g.In.Rub, in, g.T) {
		g.Snd.Play("chu")
	}
}

// feed works for plain keyboards and for Vietnamese ones, which rub letters out and send them again with their marks.
func (e *entry) feed(rub bool, in []rune, now int) bool {
	if !rub && len(in) == 0 {
		return false
	}
	if !e.own {
		e.own, e.text = true, nil
	}
	quick := now-e.rubbed < 3
	if rub {
		if !quick {
			e.before = slices.Clone(e.text)
		}
		e.rubbed, quick = now, true
		e.text = e.text[:max(0, len(e.text)-1)]
	}
	if len(in) > 0 && quick && len(e.before) > 0 {
		e.text = slices.Clone(e.before[:len(e.before)-remade(e.before, in)])
		e.before = nil
	}
	e.text = append(e.text, in...)
	e.text = e.text[:min(len(e.text), nameLen)]
	return true
}

// remade counts the letters at the end of old that come again in now: a keyboard that turns "ông" into "ồng" rubs out
// three letters in an instant, and only one stroke of the three is seen.
func remade(old, now []rune) int {
	for k := min(len(old), len(now)); k > 1; k-- {
		if slices.EqualFunc(old[len(old)-k:], now[:k], func(a, b rune) bool { return bare(a) == bare(b) }) {
			return k
		}
	}
	return 1
}

var families = []string{"aàáảãạăằắẳẵặâầấẩẫậ", "eèéẻẽẹêềếểễệ", "iìíỉĩị", "oòóỏõọôồốổỗộơờớởỡợ", "uùúủũụưừứửữự", "yỳýỷỹỵ", "dđ"}

// bare is a letter without its marks.
func bare(r rune) rune {
	r = unicode.ToLower(r)
	for _, f := range families {
		if strings.ContainsRune(f, r) {
			return rune(f[0])
		}
	}
	return r
}
