package scene

import (
	"heomay/internal/data"
	"slices"
)

// Those who only come for a feast (data/hoi/khach.txt) have some business of their own with the player: with some of them it
// happens at the first word, with others after the contest. All they say is in data/loi_thoai/hoi_he.txt, *<id>_...

// visitors are those with a business at the first word. again = he has met them at an earlier feast.
var visitors = map[string]func(g *Game, p *data.Person, again bool, end func()){
	"chu_chop": photograph,
	"anh_hung": catcher,
}

// guesting is the first talk with this year's visitor.
func (g *Game) guesting(f *data.Feast, p *data.Person, end func()) bool {
	s, q := g.S, g.S.Fair()
	if f.Visitor == nil || q == nil || p.ID != f.Visitor.ID || visitors[p.ID] == nil || s.Count["gap_khach"] == s.Day+1 {
		return false
	}
	s.Count["gap_khach"] = s.Day + 1
	l := g.feastWords(f, p)
	s.Greet(p)
	g.Say(p, l.Mood, l.Text, func() { visitors[p.ID](g, p, q.Again, end) })
	return true
}

// parting is what the visitor says when the contest he has come for is over, and gives to whoever has won it.
func (g *Game) parting(f *data.Feast, rank int) {
	if f.Visitor == nil || rank == 0 {
		return
	}
	p, k := g.DB.People[f.Visitor.ID], "_khac"
	if rank == 1 {
		k = "_nhat"
	}
	l := g.DB.Texts["*"+p.ID+k]
	if len(l) == 0 {
		return
	}
	q := l[g.S.Year()%len(l)]
	g.S.Greet(p)
	g.Say(p, q.Mood, q.Text, func() {
		if gift := f.Visitor.Knobs["qua"]; rank == 1 && gift != "" {
			g.prize([]data.Give{{ID: "tien", N: 1500}})
			g.keepsake(gift)
		}
	})
}

// keepsake is given only once; after that there is money for it.
func (g *Game) keepsake(id string) {
	if g.S.Count["giu:"+id] > 0 {
		g.prize([]data.Give{{ID: "tien", N: 300}})
		return
	}
	g.S.Count["giu:"+id] = 1
	g.Snd.Play("qua")
	g.prize([]data.Give{{ID: id, N: 1}})
}

// answer finds the sentence that belongs to a choice.
func (g *Game) answer(key, tag string) data.Line {
	l := g.DB.Texts[key]
	if i := slices.IndexFunc(l, func(q data.Line) bool { return q.Tags[0] == tag }); i >= 0 {
		return l[i]
	}
	return data.Line{Text: "..."}
}

// offer asks with the answers of a text of their own; then gets the tag of the one taken.
func (g *Game) offer(p *data.Person, ask, picks string, then func(tag string)) {
	l := g.DB.Texts[picks]
	o := make([]string, len(l))
	for i, q := range l {
		o[i] = q.Text
	}
	g.Ask(p, "cuoi", g.pickText(ask), o, func(i int) { then(l[i].Tags[0]) })
}

// photograph takes a picture, and brings along the one of last time.
func photograph(g *Game, p *data.Person, again bool, end func()) {
	s := g.S
	shoot := func() {
		g.offer(p, "*chu_chop_moi", "*chu_chop_kieu", func(tag string) {
			s.Count["anh"], s.Count["anh:"+tag] = s.Day+1, s.Day+1
			g.Feel(map[string]string{"tuoi": "vui", "nghiem": "gian", "chung": "vui"}[tag], 90)
			if tag == "chung" {
				g.cheer(g.W.Me.Map)
			}
			g.Snd.Play("tach")
			g.flash = 40
			g.Tell("Tách! Chớp một cái, trước mắt chỉ còn mấy đốm sáng bay bay.", func() {
				l := g.answer("*chu_chop_xong", tag)
				g.Say(p, l.Mood, l.Text, end)
			})
		})
	}
	if s.Count["anh"] == 0 || !again {
		shoot()
		return
	}
	last := "tuoi"
	for _, k := range [2]string{"nghiem", "chung"} {
		if s.Count["anh:"+k] == s.Count["anh"] {
			last = k
		}
	}
	l := g.answer("*chu_chop_ve", last)
	g.Say(p, l.Mood, l.Text, func() {
		g.keepsake("anh_hoi")
		shoot()
	})
}

// catcher catches whatever one throws; the next time it is the other way round.
func catcher(g *Game, p *data.Person, again bool, end func()) {
	s := g.S
	a := g.W.ByID[p.ID]
	if !again {
		g.offer(p, "*anh_hung_moi", "*anh_hung_nem", func(tag string) {
			g.Snd.Play("nem")
			a.Hop = 36
			for _, q := range g.W.Here(g.W.Me.Map) {
				s.Warm(q.P.ID, 5)
			}
			l := g.answer("*anh_hung_bat", tag)
			g.Say(p, l.Mood, l.Text, end)
		})
		return
	}
	way := []string{"trai", "yen", "phai"}[s.Rand().IntN(3)]
	g.offer(p, "*anh_hung_tung", "*anh_hung_huong", func(tag string) {
		k := "truot"
		if tag == way {
			k = "trung"
			g.Cheer()
			g.cheer(g.W.Me.Map)
			g.Snd.Play("vo_tay")
		} else {
			g.Feel("ngac", 60)
			g.Snd.Play("huc")
		}
		l := g.answer("*anh_hung_ket", k)
		g.Say(p, l.Mood, l.Text, func() {
			if tag == way {
				g.keepsake("bong_vai")
			}
			end()
		})
	})
}
