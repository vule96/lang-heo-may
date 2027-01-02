package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"strings"
)

// talk is the speech board: portrait, name on a leaf, words appearing one by one, answers to choose from.
type talk struct {
	who    *data.Person
	mood   string
	pages  [][]string
	page   int
	shown  float64
	picks  []string
	cur    int
	then   func(int)
	in     int // frames since it opened, for the portrait sliding in
	hits   hits
	quick  bool // no slide: the same person goes on talking
	always bool // hearts and job line are shown
	film   bool // told in the bar under a painted still
}

// Fill puts names into a sentence: {ten} the player, {trai} the farm, {toi} {ban} how this person says I and you.
func (g *Game) Fill(p *data.Person, s string) string {
	r := []string{"{ten}", g.S.Name, "{trai}", g.S.Farm, "{con}", "bé con"}
	if k := g.kid(""); k != nil && k.Name != "" {
		r[5] = k.Name
	}
	if p != nil {
		r = append(r, "{toi}", p.I, "{ban}", p.You, "{Toi}", data.Upper(p.I), "{Ban}", data.Upper(p.You))
	}
	return strings.NewReplacer(r...).Replace(s)
}

func (g *Game) talk(p *data.Person, mood, text string, picks []string, then func(int)) {
	t := &talk{who: p, mood: mood, picks: picks, then: then}
	w := 580
	if c, ok := g.Top().(*cut); ok && c.still != nil && p == nil {
		t.film, w = true, 540
	}
	if p != nil {
		text = g.strange(p, text)
	}
	l := g.A.F.Wrap(g.Fill(p, text), w)
	per := 3
	if p == nil && !t.film {
		per = 4
	}
	for len(l) > 0 {
		n := min(per, len(l))
		t.pages = append(t.pages, l[:n])
		l = l[n:]
	}
	if q, ok := g.Top().(*talk); ok && q.who == p {
		t.quick = true
	}
	if g.lastWho == p && g.T-g.lastTalk < 4 {
		t.quick = true
	}
	g.Push(t)
}

// Say lets a person speak, then runs f.
func (g *Game) Say(p *data.Person, mood, text string, f func()) {
	g.talk(p, mood, text, nil, func(int) {
		if f != nil {
			f()
		}
	})
}

// Tell is a line of the story, nobody's voice.
func (g *Game) Tell(text string, f func()) { g.Say(nil, "", text, f) }

// Ask offers answers; the callback gets the number of the one chosen, the last one on Esc.
func (g *Game) Ask(p *data.Person, mood, text string, picks []string, f func(int)) {
	g.talk(p, mood, text, picks, f)
}

func (t *talk) full() int {
	n := 0
	for _, l := range t.pages[t.page] {
		n += len([]rune(l))
	}
	return n
}

func (t *talk) Update(g *Game) {
	t.in++
	if t.who != nil && t.in == 1 { // the little figure on the map feels the same
		if a := g.W.ByID[t.who.ID]; a != nil && a.Map == g.W.Me.Map && moodNet[t.mood] != "" {
			feels(a, moodNet[t.mood], 200)
		}
	}
	if n := len(g.stack); n > 1 {
		if c, ok := g.stack[n-2].(*cut); ok {
			if g.skipping() {
				g.Pop()
				c.fast = true
				return
			}
			c.animate(g)
		}
	}
	n := t.full()
	if int(t.shown) < n {
		old := int(t.shown)
		t.shown += [3]float64{.45, .9, 999}[g.Set.Words]
		if old/3 != int(t.shown)/3 && g.T%4 < 2 {
			v := "noi_nam"
			if t.who == nil {
				v = "chu"
			} else if t.who.Sex == "nu" {
				v = "noi_nu"
			}
			if t.who != nil && t.who.Age < 14 {
				v = "noi_tre"
			}
			g.Snd.Play(v)
		}
		if g.hit(BOk | BBack) {
			t.shown = float64(n)
		}
		return
	}
	last := t.page == len(t.pages)-1
	if !last || len(t.picks) == 0 {
		if g.hit(BOk|BBack|BAlt) || g.In.Click {
			if !last {
				t.page++
				t.shown = 0
				return
			}
			t.done(g, 0)
		}
		return
	}
	if g.In.Moved {
		if i := t.hits.at(g.In.MX, g.In.MY); i >= 0 {
			t.cur = i
			if g.In.Click {
				t.done(g, i)
				return
			}
		} else if g.In.Click {
			return
		}
	}
	switch {
	case g.rep(BUp):
		t.cur = (t.cur + len(t.picks) - 1) % len(t.picks)
		g.Snd.Play("chon")
	case g.rep(BDown):
		t.cur = (t.cur + 1) % len(t.picks)
		g.Snd.Play("chon")
	case g.In.Slot > 0 && g.In.Slot <= len(t.picks):
		t.done(g, g.In.Slot-1)
	case g.hit(BOk) && !g.In.Click:
		t.done(g, t.cur)
	case g.hit(BBack) && t.in > 30: // not by one tap too many while a scene is being skipped
		t.done(g, len(t.picks)-1)
	}
}

func (t *talk) done(g *Game, i int) {
	g.Snd.Play("dong_y")
	g.Pop()
	g.lastWho, g.lastTalk = t.who, g.T
	if t.then != nil {
		t.then(i)
	}
}

var bonds = [11]string{"Người lạ", "Biết mặt", "Quen biết", "Quen thân", "Thân quen", "Thân quen", "Thân thiết", "Thân thiết", "Tri kỷ", "Tri kỷ", "Như người nhà"}

func (t *talk) Draw(g *Game) {
	p := &g.P
	y0 := 264
	if t.film {
		t.under(g)
		t.choices(g, 360-foot+4)
		return
	}
	if t.who != nil {
		f := g.A.Face(t.who.Face(), t.mood)
		x := 20
		if !t.quick && t.in < 10 {
			x -= (10 - t.in) * (10 - t.in) * 2
		}
		p.DrawTint(f, x+7, y0+6-184+5, gfx.RGB(0x2a1440), 80)
		p.Draw(f, x, y0+6-184)
	}
	p.Board(10, y0, 620, 88)
	tx, ty := 30, 286
	if t.who != nil {
		p.BigLeaf(104, y0-14, t.who.Title())
		n := g.A.F.Width(t.who.Title())*2 + 58
		p.T(g.Fill(nil, data.Upper(t.who.Job)), 104+n/2+12, 280, sub)
		h := g.S.Rel(t.who.ID).Hearts()
		name := bonds[h]
		switch s := g.S; {
		case s.Wife != nil && s.Wife.ID == t.who.ID:
			name = "Vợ mình"
		case s.Fiancee == t.who.ID:
			name = "Vợ chưa cưới"
		case t.who.Kind == "con":
			name = "Con mình"
		case t.who.Love && h >= 8 && s.Spouse(t.who.ID) == "":
			name = "Thương thầm"
		}
		p.TR(name, 494, 280, red)
		p.Hearts(502, 276, h)
		p.Fill(20, 296, 600, 1, line)
		ty = 306
	}
	left := int(t.shown)
	for i, l := range t.pages[t.page] {
		r := []rune(l)
		if left < len(r) {
			r = r[:max(0, left)]
		}
		p.T(string(r), tx, ty+i*14, ink)
		left -= len(r)
		if left <= 0 {
			break
		}
	}
	if t.on(g) {
		w := p.Key(572, 337, g.keyName(BOk))
		p.T("Tiếp", 576+w, 338, sub)
	}
	t.choices(g, y0)
}

// on: the sign that one may go on is lit.
func (t *talk) on(g *Game) bool {
	return int(t.shown) >= t.full() && (t.page < len(t.pages)-1 || len(t.picks) == 0) && g.T/16%2 == 0
}

// under tells the story in the lower bar of a film, line by line from the middle.
func (t *talk) under(g *Game) {
	l := t.pages[t.page]
	left := int(t.shown)
	y := 360 - foot/2 - len(l)*15/2 + 3
	for i, s := range l {
		r := []rune(s)
		if left < len(r) {
			r = r[:max(0, left)]
		}
		g.UI.Text(g.A.F, string(r), 320-g.A.F.Width(s)/2, y+i*15, gfx.Style{Col: gfx.RGB(0xfff0d0), Shadow: gfx.RGB(0x3c2430)})
		if left -= len(r); left <= 0 {
			break
		}
	}
	if t.on(g) {
		for i := range 4 { // a small arrow
			g.UI.Fill(622-i, 346-i, i*2+1, 1, gold)
		}
	}
}

// choices are the answers, one above the other over the board.
func (t *talk) choices(g *Game, y0 int) {
	p := &g.P
	ready, last := int(t.shown) >= t.full(), t.page == len(t.pages)-1
	t.hits = t.hits[:0]
	if ready && last && len(t.picks) > 0 {
		n := len(t.picks)
		w := 236
		for _, s := range t.picks {
			w = max(w, g.A.F.Width(g.Fill(t.who, s))+44)
		}
		for i, s := range t.picks {
			y, x, ww := y0-10-(n-i)*25, 632-w, w
			sel := i == t.cur
			p.Shade(x+2, y+3, ww-2, 21, night, 86)
			if sel {
				x, ww = x-8, ww+8
				p.Plate(x, y, ww, 22, gfx.RGB(0xf0a83c), gold, gfx.RGB(0x8a4a1c))
			} else {
				p.Plate(x, y, ww, 22, plateRim, fill, plateDk)
			}
			p.Fill(x+6, y+5, 11, 12, dark)
			c, f := white, dark
			if sel {
				c, f = gfx.RGB(0xee4e40), white
			}
			p.Fill(x+7, y+6, 9, 10, c)
			p.Flat(fmt.Sprint(i+1), x+12, y+8, f, gfx.Center)
			p.T(g.Fill(t.who, s), x+24, y+8, ink)
			if sel {
				p.Draw(g.A.S("u/chuon"), x-8, y+2)
			}
			t.hits.add(x, y, ww, 24, i)
		}
	}
}

// keyName is what the prompt shows for a button, on a pad or on a keyboard.
func (g *Game) keyName(b Btn) string {
	if g.In.Pad {
		return map[Btn]string{BOk: "A", BAlt: "X", BBack: "B", BBag: "Y", BMap: "Back", BPrev: "LB", BNext: "RB", BMenu: "Start"}[b]
	}
	return map[Btn]string{BOk: "E", BAlt: "F", BBack: "Esc", BBag: "Tab", BMap: "M", BFolk: "J", BPrev: "Q", BNext: "R", BMenu: "Esc"}[b]
}

// Chapter is how much of the game exists: lines tagged c2 are kept until the second stage, -c2 only before it.
const Chapter = 5

// Words chooses what a person says now and the face that goes with it: only lines whose every tag holds, the more
// particular the likelier.
func (g *Game) Words(p *data.Person) data.Line {
	if p.Kind == "con" {
		return g.childWords(p)
	}
	if !g.S.Rel(p.ID).Met {
		for _, l := range p.Lines {
			if l.Tags[0] == "gap" {
				return l
			}
		}
	}
	if l, ok := g.chipped(p); ok {
		return l
	}
	if l, ok := g.gossip(p); ok {
		return l
	}
	if l, ok := g.hearsay(p); ok {
		return l
	}
	now, hearts := g.tags(), g.S.Rel(p.ID).Hearts()
	wife := g.S.AtHome() && g.S.Wife.ID == p.ID
	now["vo"] = wife
	for _, l := range g.S.Litters {
		now["sap_"+l.Kind] = l.Host == p.ID && !l.Here(g.S)
	}
	var cs []data.Line
	var ws []int
	sum := 0
	for _, l := range p.Lines {
		if (l.Tags[0] == "vo") != wife { // a wife has her own words, and nobody else may use them
			continue
		}
		w := 2
		for _, t := range l.Tags {
			if n := heartTag(t); n >= 0 && hearts >= n {
				w += n
			} else if now[t] || t[0] == '-' && !now[t[1:]] {
				w += 4
			} else {
				w = 0
				break
			}
		}
		if w > 0 && !g.saidLately(p.ID, l.Text) {
			cs, ws = append(cs, l), append(ws, w)
			sum += w
		}
	}
	if len(cs) == 0 {
		if len(g.said) > 0 { // everything has been said lately: start again
			g.said = nil
			return g.Words(p)
		}
		return data.Line{Text: "..."}
	}
	n := (g.S.Rand().IntN(1<<20) + g.T*7) % sum
	for i, l := range cs {
		if n -= ws[i]; n < 0 {
			g.said = append(g.said, p.ID+l.Text)
			if len(g.said) > 60 {
				g.said = g.said[1:]
			}
			if q := g.S.Expecting(strings.TrimPrefix(l.Tags[0], "sap_")); q != nil {
				l.Text = q.About(l.Text)
			}
			return l
		}
	}
	return cs[0]
}

func (g *Game) saidLately(id, s string) bool {
	for _, q := range g.said {
		if q == id+s {
			return true
		}
	}
	return false
}

func heartTag(t string) int {
	n := 0
	for _, c := range t {
		if c < '0' || c > '9' {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// tags are the facts of the moment that lines can ask for.
func (g *Game) tags() map[string]bool {
	s := g.S
	m := map[string]bool{data.SeasonID[s.Season()]: true, data.DayKeys[s.Weekday()]: true, "sang": s.Clock() < 660, "trua": s.Clock() >= 660 && s.Clock() < 840, "chieu": s.Clock() >= 840 && s.Clock() < 1080, "toi": s.Clock() >= 1080}
	m["mua"] = s.Wet()
	m["tuyet"] = s.Snow()
	m["mai_mua"] = s.Tomorrow == "mua"
	m["mai_bao"] = s.Tomorrow == "bao" || s.Tomorrow == "bao_tuyet"
	m["sau_bao"] = s.Count["wreck"] > 0 && s.Count["wreck_day"] == s.Day
	m["dau_mua"] = s.Date() <= 4
	m["cuoi_mua"] = s.Date() >= 26
	m["met_moi"] = s.Tired > 55
	m["dau_game"] = s.Day < 8
	m["giau"] = s.Earned > 60000
	m["moi_ngat"] = s.Count["faint_day"] > 0 && s.Day-s.Count["faint_day"] < 3
	for i := 2; i <= 6; i++ { // so many years, or more, since he has come
		m[fmt.Sprint("nam", i)] = s.Year() >= i
	}
	for _, b := range s.Beasts {
		m["co_"+b.Kind] = true
	}
	for _, l := range s.Flocks {
		for _, b := range l {
			m["gui_"+b.Kind] = m["gui_"+b.Kind] || b.Sold > 0
		}
	}
	g.news(m)
	for k, d := range s.Count { // what has happened lately
		if e, ok := strings.CutPrefix(k, "su:"); ok && s.Day-d < 12 {
			m[e] = true
		}
	}
	if n := s.Day % sim.YearDays; n >= 8 { // by now everybody knows what sort of year it is
		if y := s.Vintage(); y != nil {
			for k, id := range y.Is {
				m["nam_"+id] = true
				m["trat_"+y.Said[k]] = y.Said[k] != id && n >= sim.DaysInSeason
			}
		}
	}
	if y := s.Before(); y != nil {
		for _, id := range y.Is {
			m["nam_ngoai_"+id] = true
		}
	}
	for _, c := range g.DB.CustomL {
		m["le_"+c.ID] = s.Law(c.ID) != nil
		m["bo_"+c.ID] = s.Count["bo_le:"+c.ID] == s.Year()
	}
	for _, q := range s.Motions {
		m["mom_"+q.ID] = true
	}
	m["bia"], m["bia_xong"] = s.Count["ghep_bia"] > 0 && s.Count["bia_xong"] == 0, s.Count["bia_xong"] > 0
	for i := 2; i <= Chapter; i++ {
		m[fmt.Sprint("c", i)] = true
	}
	return m
}
