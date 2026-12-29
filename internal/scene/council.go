package scene

import (
	"cmp"
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"slices"
	"strings"
)

// The commands of scenes in which the village talks about its years and its customs (data/nam):
//
//	doan 1         the first elder says what he makes of the year: 1 the sky, 2 the earth, 3 the people
//	cuoc 1         the player takes his word        loi_cuoc   at the end of the year he comes with the tea; $cu is who he is
//	quyet_le 1     the custom looked back on: 1 he speaks for keeping it, 2 for dropping it, 0 he only listens; the village decides
//	noi_le         somebody tells how that custom has done
//	xin_le 1       the first of two people stands up and asks for something          theo_le 1   the player speaks for it
//	gio_tay        everybody raises a hand; it is counted                            chot_le     what has come of it is written down
//	bau_vang       all of it without him, read out in the morning after
//
// {ten_nam} {dat_nam} the name of the year and what the earth has given; {le_cu} the custom looked back on; {le_1} {le_2}
// {nguoi_1} {nguoi_2} what is asked for and by whom.

// raised is the moment in which the hands are counted.
type raised struct {
	one, two []string
	t        int
}

const countTime = 170 // frames

// agenda puts what the village has to talk about tonight into the words of a scene.
func (g *Game) agenda(vars map[string]string) {
	s := g.S
	n := s.Year()
	if s.Season() == 0 { // the morning after
		n--
	}
	vars["ten_nam"], vars["dat_nam"] = g.yearName(1), "đất nào cũng còn lạ tay"
	if y := s.Christen(n); y != nil {
		vars["ten_nam"] = y.Name
		if t := g.DB.Trait[y.Is[1]]; t != nil {
			vars["dat_nam"] = t.Name
		}
	}
	if l, _ := s.Review(); l != nil {
		vars["le_cu"] = g.DB.Custom[l.ID].Name
	}
	for i, m := range s.Motions {
		k := fmt.Sprint(i + 1)
		vars["le_"+k], vars["nguoi_"+k] = data.Lower(g.DB.Custom[m.ID].Name), g.DB.People[m.By].Name
	}
}

// yearName is what the village calls a year that is over; the first one has the player's own name in it.
func (g *Game) yearName(n int) string {
	if n == 1 {
		return "Năm " + g.S.Name + " về làng"
	}
	if y := g.S.Christen(n); y != nil {
		return y.Name
	}
	return ""
}

// says makes a command of a line that somebody has.
func says(l data.Line) string {
	return "noi " + l.Tags[0] + " " + cmp.Or(l.Mood, "vui") + " " + l.Text
}

func (c *cut) council(g *Game, cmd string, n int) bool {
	s := g.S
	more := func(l ...string) { c.cmds = slices.Insert(c.cmds, c.pc, l...) }
	word := func(key string) string { // how it is announced
		l := g.DB.Texts["*"+key]
		return l[(s.Year()+int(s.Seed%7))%len(l)].Text
	}
	switch cmd {
	case "doan":
		if y := s.Vintage(); y != nil {
			if t := g.DB.Trait[y.Said[n-1]]; t != nil {
				l := t.Guess
				l.Tags = []string{sim.Elders[n-1]}
				more(says(l))
			}
		}
	case "cuoc":
		if y := s.Vintage(); y != nil {
			y.Bet, s.Count["cuoc"] = n, n
		}
	case "loi_cuoc": // the elder he has believed brings the tea
		y := s.Vintage()
		if y == nil || y.Bet == 0 {
			break
		}
		s.Count["cuoc"] = 0
		for _, l := range g.DB.Texts["*cuoc_"+map[bool]string{true: "dung", false: "trat"}[y.Is[y.Bet-1] == y.Said[y.Bet-1]]] {
			if l.Tags[0] == fmt.Sprint(y.Bet) {
				l.Tags = []string{sim.Elders[y.Bet-1]}
				more(says(l))
			}
		}
	case "noi_le":
		if l, well := s.Review(); l != nil {
			q := g.DB.Custom[l.ID].Good
			if !well {
				q = g.DB.Custom[l.ID].Bad
			}
			for _, o := range q {
				more("nhay "+o.Tags[0], says(o))
				c.pc += 2
			}
			c.pc -= 2 * len(q)
		}
	case "quyet_le":
		l, well := s.Review()
		if l == nil {
			break
		}
		yes, no := s.Tally(l, well, n)
		s.Uphold(l, yes >= no)
		c.vars["n1"], c.vars["n2"] = fmt.Sprint(yes), fmt.Sprint(no)
		more("noi ong_thuan vui " + word(map[bool]string{true: "le_giu", false: "le_bo"}[yes >= no]))
	case "xin_le":
		if n > len(s.Motions) {
			break
		}
		m := s.Motions[n-1]
		for _, o := range g.DB.Custom[m.ID].Plea {
			if o.Tags[0] == m.By && s.Fits(o.Tags[1:]...) {
				more("nhay "+m.By, says(o))
				break
			}
		}
	case "theo_le":
		c.side = n
	case "gio_tay":
		one, two := s.Hands(c.side)
		c.hands = &raised{one: one, two: two}
		c.vars["n1"], c.vars["n2"] = fmt.Sprint(len(one)), fmt.Sprint(len(two))
		if !c.fast {
			c.wait = countTime + 60
			g.Snd.Play("trong_hoi")
		}
	case "chot_le":
		h := c.hands
		if h == nil {
			break
		}
		c.hands = nil
		a, b := len(h.one), len(h.two)
		l := s.Resolve(h.one, h.two)
		if l == nil {
			more("noi ong_thuan vui " + word("bau_khong"))
			break
		}
		c.vars["le"], c.vars["nguoi"] = g.DB.Custom[l.ID].Name, g.DB.People[l.By].Name
		key := "bau_ro"
		if max(a, b)-min(a, b) < 6 {
			key = "bau_sat"
		}
		more("noi ong_thuan vui "+word(key), "noi ba_hoa vui Bà ghi: “"+g.DB.Custom[l.ID].Word+"”", "nhay "+l.By, "bong "+l.By+" tim")
	case "bau_vang":
		if l, well := s.Review(); l != nil {
			yes, no := s.Tally(l, well, 0)
			c.vars["n1"], c.vars["n2"] = fmt.Sprint(yes), fmt.Sprint(no)
			s.Uphold(l, yes >= no)
			more("noi ba_hoa vui " + word(map[bool]string{true: "vang_giu", false: "vang_bo"}[yes >= no]))
			c.pc++
			defer func() { c.pc-- }()
		}
		one, two := s.Hands(0)
		if l := s.Resolve(one, two); l != nil {
			c.vars["le"], c.vars["n"] = g.DB.Custom[l.ID].Name, fmt.Sprint(max(len(one), len(two)))
			more("noi ba_hoa vui " + word("vang_bau"))
		}
	default:
		return false
	}
	return true
}

// checkCouncil is for the tests: known tells whether it is one of these.
func checkCouncil(cmd string, a []string) (known bool, e string) {
	most, ok := map[string]int{"doan": 3, "cuoc": 3, "quyet_le": 2, "noi_le": 0, "xin_le": 2, "theo_le": 2, "gio_tay": 0, "chot_le": 0, "bau_vang": 0, "loi_cuoc": 0}[cmd]
	if ok && most > 0 && (len(a) != 1 || a[0] < "0" || a[0] > string(rune('0'+most))) {
		e = "a number up to " + fmt.Sprint(most)
	}
	return ok, e
}

// up is how many hands of n have gone up so far.
func (h *raised) up(n, t int) int { return min(n, (n*t+countTime/2)/countTime) }

// step lets more and more of them go up.
func (h *raised) step(g *Game, c *cut) {
	h.t++
	for i, l := range [2][]string{h.one, h.two} {
		n := h.up(len(l), h.t)
		if n > h.up(len(l), h.t-1) && h.t%3 == 0 {
			g.Snd.Play([2]string{"chon", "vanh"}[i])
		}
		for _, id := range l[:n] {
			if a := c.actor(id); a != nil {
				a.Bubble, a.BubT = [2]string{"tay_do", "tay_xanh"}[i], 30
			}
		}
	}
}

// count shows how many there are on either side.
func (h *raised) count(g *Game, c *cut) {
	p := &g.P
	p.Shade(144, 24, 356, 38, night, 86)
	p.Plate(140, 21, 360, 39, gfx.RGB(0xf0c050), fill, gfx.RGB(0x8a5a1c))
	for i, l := range [2][]string{h.one, h.two} {
		x := 152 + i*182
		p.Draw(g.A.S("u/b_"+[2]string{"tay_do", "tay_xanh"}[i]), x, 32)
		p.Large(fmt.Sprint(h.up(len(l), h.t)), x+36, 32, [2]gfx.Color{red, gfx.RGB(0x2f6fc0)}[i], shd, gfx.Center)
		name := c.vars["le_"+fmt.Sprint(i+1)]
		if g.A.F.Width(name) > 112 {
			w := g.A.F.Wrap(name, 112)
			p.T(w[0], x+56, 28, ink)
			p.T(strings.Join(w[1:], " "), x+56, 41, ink)
		} else {
			p.T(name, x+56, 35, ink)
		}
	}
}

// forbidden asks before the player does what the village has agreed not to do: true = he has been asked, and goOn runs if he
// does it all the same. Whoever has made up his mind is not asked twice a day.
func (g *Game) forbidden(what string, goOn func()) bool {
	l := g.S.Banned(what, g.W.Me.Map)
	if l == nil || g.S.Count["pham_ngay"] == g.S.Day+1 {
		return false
	}
	g.Ask(nil, "", "Lệ làng năm nay: “"+g.DB.Custom[l.ID].Word+"”", []string{"Thôi, theo lệ.", "Không ai thấy đâu."}, func(i int) {
		if i == 1 {
			g.S.Break(l)
			goOn()
		}
	})
	return true
}

// curfew: the village has agreed to put its lamps out at ten, and it is past that.
func (g *Game) curfew(clock int) bool {
	clock %= 1440
	return (clock >= 22*60 || clock < 5*60) && g.S.Law("tat_den") != nil && g.S.Feast() == nil
}

var doorCats = [...]string{"muop", "vang", "tam_the", "xam", "trang", "mun"}

// doorCat is one of the cats that sit before the houses: it sleeps away the noon and the small hours.
func (g *Game) doorCat(i, clock int) gfx.Sprite {
	n := 5
	switch blink := (g.T/7 + i*37) % 90; {
	case clock > 11*60+i*9 && clock < 15*60+i*6 || clock > 21*60+i*8 || clock < 5*60:
		n = 4
	case blink < 2:
		n = 3
	}
	return g.A.S(fmt.Sprintf("a/meo.%s.xuong%d", doorCats[i%len(doorCats)], n))
}
