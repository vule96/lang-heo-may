package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// What is different at the feasts of every year (sim/fair.go, data/hoi) beyond other numbers in the old games: riddles made
// of the village itself, a wish, a story, a picture in the sky, and what goes wrong in the middle of it.
//
// Knobs, and where they are read: nho lop chung lui ho vit (cakes.go), co khong re me_con hien sua long (sim/feast.go),
// loai cach an tu_lam (judge.go), bun tho la dai (race.go), san tron (cocks.go), loi lan dua hai_ben (beats.go),
// bo nguoc (puppets.go), doi_phe gio tuong (snow.go), cach moc gio (flight.go), tang (feast.go: the wife's good mood).

func init() {
	contests["uoc"] = wishing
	contests["ke"] = telling
	contests["hinh"] = skywriting
}

// blunt are the games whose offer is already the question.
var blunt = map[string]bool{"uoc": true, "ke": true, "hinh": true}

// feastName is the name of a feast, with what this year makes of it.
func feastName(f *data.Feast) string {
	if f.Theme != nil {
		return f.Name + ": " + data.Lower(f.Theme.Name)
	}
	return f.Name
}

// hitch lets this year's mishap happen, a little after the player has come.
func (g *Game) hitch() bool {
	q, f := g.S.Fair(), g.S.Feasting()
	if q == nil || f == nil || q.Mishap == "" || q.How != "" || g.W.Me.Map != f.Map || q.Came == 0 || g.S.Clock() < q.Came+2 || g.S.Clock() > f.To-30 {
		return false
	}
	if i := slices.IndexFunc(g.DB.Mishaps, func(m *data.Mishap) bool { return m.ID == q.Mishap }); i < 0 || g.S.Clock() < g.DB.Mishaps[i].From {
		return false
	}
	g.CutWith(q.Mishap, map[string]string{}, func() {
		if q.How == "" {
			q.How = "qua"
		}
		g.Fade(func() {})
	})
	return true
}

// gossip is what somebody has to say about a feast of the next days, once.
func (g *Game) gossip(p *data.Person) (l data.Line, ok bool) {
	for d := range 7 {
		f := g.S.FeastOn(g.S.Day + d)
		if f == nil || d == 0 && g.S.Clock() >= f.From {
			continue
		}
		for _, l := range f.Talk {
			if l.Tags[0] == p.ID && !g.saidLately(p.ID, l.Text) {
				g.said = append(g.said, p.ID+l.Text)
				return l, true
			}
		}
	}
	return l, false
}

// ---------------------------------------------------------------- riddles out of the life of the village

func three(right string, wrong ...string) []string { return append([]string{right}, wrong...) }

// aboutPeople asks for villagers whom the player has met.
func (g *Game) aboutPeople(r *rand.Rand) (o []data.Riddle) {
	var l []*data.Person
	for _, p := range g.DB.Folk {
		if p.Kind == "" && !p.Guest && g.S.Lives(p) && g.S.Rel(p.ID).Met {
			l = append(l, p)
		}
	}
	if len(l) < 12 {
		return g.DB.Riddles
	}
	r.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
	others := func(p *data.Person, fits func(q *data.Person) bool) (w []string) {
		for _, q := range l {
			if q != p && len(w) < 2 && !fits(q) && q.Sex == p.Sex {
				w = append(w, data.Upper(q.Name))
			}
		}
		return w
	}
	for i, p := range l[:12] {
		text, fits := "", func(*data.Person) bool { return false }
		switch i % 4 {
		case 0:
			text, fits = "Trong làng, ai là người "+p.Job+"?", func(q *data.Person) bool { return q.Job == p.Job }
		case 1:
			if len(p.Likes) == 0 || g.DB.Items[p.Likes[0]] == nil {
				continue
			}
			id := p.Likes[0]
			text, fits = "Tặng "+data.Lower(g.DB.Items[id].Name)+" thì ai mừng nhất?", func(q *data.Person) bool { return slices.Contains(q.Likes, id) }
		case 2:
			text, fits = fmt.Sprintf("Ai sinh nhật ngày %d mùa %s?", p.Birth[1], data.Seasons[p.Birth[0]]), func(q *data.Person) bool { return q.Birth == p.Birth }
		case 3:
			text, fits = "Ba người này, ai lớn tuổi nhất?", func(q *data.Person) bool { return q.Age+2 > p.Age }
		}
		if w := others(p, fits); len(w) == 2 {
			o = append(o, data.Riddle{Text: text, Answers: three(data.Upper(p.Name), w...)})
		}
	}
	return g.enough(o, r)
}

// enough fills up with old riddles where the village has not given five.
func (g *Game) enough(o []data.Riddle, r *rand.Rand) []data.Riddle {
	for _, i := range r.Perm(len(g.DB.Riddles)) {
		if len(o) >= 5 {
			break
		}
		o = append(o, g.DB.Riddles[i])
	}
	return o
}

// aboutPrices asks what the bin pays for things of the farm.
func (g *Game) aboutPrices(r *rand.Rand) (o []data.Riddle) {
	for _, id := range g.DB.Swaps {
		i := g.DB.Items[id]
		if i.Price < 25 || i.Kind == "nau" || g.S.Count["ship:"+id] == 0 && r.IntN(3) > 0 {
			continue
		}
		near := func(k float64) string { return Xu(round5(int(float64(i.Price)*k))) + " xu" }
		o = append(o, data.Riddle{Text: fmt.Sprintf("Nhìn cho kỹ, cầm cho lâu: %s này, bỏ thùng gửi thì được bao nhiêu?", data.Lower(i.Name)), Answers: []string{Xu(i.Price) + " xu", near(1.5 + r.Float64()*.4), near(.45 + r.Float64()*.2)}})
	}
	return o
}

// aboutTheYear asks for what has really happened.
func (g *Game) aboutTheYear(r *rand.Rand) (o []data.Riddle) {
	s := g.S
	add := func(text, right string, wrong ...string) {
		o = append(o, data.Riddle{Text: text, Answers: three(right, wrong...)})
	}
	number := func(text string, n, by int, unit string) {
		a, b := n+by+r.IntN(by+1), n-by-r.IntN(by+1)
		if b < 0 {
			b = n + 3*by + 1
		}
		add(text, fmt.Sprint(n, unit), fmt.Sprint(a, unit), fmt.Sprint(b, unit))
	}
	tall := g.DB.Texts["*chuyen_bia"]
	if l := g.lately(4); len(l) > 0 && len(tall) > 1 {
		p := r.Perm(len(tall))
		add("Chuyện nào có thật trong năm vừa rồi?", l[r.IntN(len(l))], tall[p[0]].Text, tall[p[1]].Text)
	}
	if n := len(s.Beasts); n > 0 {
		number("Nông trại nhà con đang nuôi mấy con vật?", n, 2, " con")
		b := s.Beasts[r.IntN(n)]
		kinds := []string{"ga", "bo", "cuu", "de", "cho"}
		kinds = slices.DeleteFunc(kinds, func(k string) bool { return k == b.Kind })
		if b.Name != "" {
			add("Con tên "+b.Name+" nhà con là con gì?", g.DB.Kinds[b.Kind].Name, g.DB.Kinds[kinds[0]].Name, g.DB.Kinds[kinds[2]].Name)
		}
	}
	met := 0
	for _, q := range s.Rels {
		met += b2i(q.Met)
	}
	number("Con quen được bao nhiêu người trong làng rồi?", met, 6, " người")
	number("Con về làng tới nay được bao nhiêu ngày?", s.Day+1, 20, " ngày")
	if s.Wife != nil {
		p := g.DB.People[s.Wife.ID]
		day := func(d, m int) string { return fmt.Sprintf("Ngày %d mùa %s", d, data.Seasons[m%4]) }
		add("Vợ con sinh ngày nào? Đáp trật thì đừng kể ở nhà.", day(p.Birth[1], p.Birth[0]), day(p.Birth[1]%28+3, p.Birth[0]+1), day(p.Birth[1], p.Birth[0]+2))
	}
	for _, f := range g.DB.Feasts {
		if q := s.Fairs[f.ID]; q != nil && f.Game != "" && f.Game != "dua" && s.Day-q.Day > 0 && s.Day-q.Day < 80 {
			names := []string{"Về nhất", "Hạng nhì, hạng ba", "Hạng chót", "Không thi"}
			i := [5]int{3, 0, 1, 1, 2}[min(4, q.Rank)]
			right := names[i]
			names = slices.Delete(names, i, i+1)
			add("Năm nay ở "+data.Lower(f.Name)+" con đứng hạng mấy?", right, names[0], names[1])
			break
		}
	}
	return g.enough(o, r)
}

// lately lists the names of what has happened within a year, the last first.
func (g *Game) lately(most int) (o []string) {
	for i := len(g.S.Diary) - 1; i >= 0 && len(o) < most; i-- {
		e := g.S.Diary[i]
		what, _, _ := strings.Cut(e.ID, ".")
		if q := g.DB.Omen[what]; q != nil && q.Name != "" && g.S.Day-e.Day <= sim.YearDays && !slices.Contains(o, q.Name) {
			o = append(o, q.Name)
		}
	}
	return o
}

// backwards gives the answer and asks for the riddle.
func backwards(l []data.Riddle, r *rand.Rand) (o []data.Riddle) {
	var short []data.Riddle
	for _, q := range l {
		if len([]rune(q.Text)) <= 62 {
			short = append(short, q)
		}
	}
	r.Shuffle(len(short), func(i, j int) { short[i], short[j] = short[j], short[i] })
	for i, q := range short {
		o = append(o, data.Riddle{Text: "Lời giải là: " + data.Lower(q.Answers[0]) + ". Vậy câu đố nào?", Answers: three(q.Text, short[(i+1)%len(short)].Text, short[(i+2)%len(short)].Text)})
	}
	return o
}

// ---------------------------------------------------------------- the last night of the year

// wishing hangs a wish on the pole of the new year. Whoever has peeped at it helps it along a little.
func wishing(g *Game, f *data.Feast, done func(int)) {
	p, l := g.DB.People[f.Host], g.DB.Texts["*uoc"]
	picks := make([]string, len(l))
	for i, q := range l {
		picks[i] = q.Text
	}
	g.Ask(p, "", f.Ask, picks, func(i int) {
		g.S.Count["thi:"+f.ID] = g.S.Day + 1
		g.Snd.Play("giay")
		g.S.After(1, "uoc."+l[i].Tags[0])
		g.Tell("Mình gấp tờ giấy làm tư, buộc lên cành nêu. Gió đưa nó quay một vòng, đứng yên.", func() {
			g.Say(p, "cuoi", g.pickText("*uoc_nghe"), func() { done(0) })
		})
	})
}

// telling lets the player choose what of the old year he tells the others at the fire.
func telling(g *Game, f *data.Feast, done func(int)) {
	picks := g.lately(3)
	for _, q := range g.DB.Texts["*ke_nho"] {
		if len(picks) < 4 {
			picks = append(picks, q.Text)
		}
	}
	g.Ask(g.DB.People[f.Host], "", f.Ask, picks, func(i int) {
		s := g.S
		s.Count["thi:"+f.ID] = s.Day + 1
		here := g.W.Here(f.Map)
		g.Tell("Mình kể chuyện “"+data.Lower(picks[i])+"”. Lửa nổ lách tách, ai cũng nhích lại gần thêm một chút.", func() {
			for _, a := range here {
				s.Warm(a.P.ID, 12)
			}
			g.cheer(f.Map)
			g.Snd.Play("vo_tay")
			if len(here) == 0 {
				done(0)
				return
			}
			a := here[s.Rand().IntN(len(here))]
			g.Say(a.P, "vui", g.pickText("*ke_nghe"), func() { done(0) })
		})
	})
}

// ---------------------------------------------------------------- a picture in the sky

// skywriting asks what the last rocket shall draw.
func skywriting(g *Game, f *data.Feast, done func(int)) {
	l := g.DB.Texts["*hinh_phao"]
	picks := make([]string, len(l))
	for i, q := range l {
		picks[i] = q.Text
	}
	g.Ask(g.DB.People[f.Host], "", f.Ask, picks, func(i int) {
		g.S.Count["thi:"+f.ID] = g.S.Day + 1
		g.Fade(func() {
			g.Push(&skywriter{pic: g.A.S(strings.ReplaceAll(strings.Replace(l[i].Tags[0], "=", "/", 1), "=", ".")), then: func() {
				for _, a := range g.W.Here(f.Map) {
					g.S.Warm(a.P.ID, 10)
				}
				g.cheer(f.Map)
				done(0)
			}})
		})
	})
}

// skywriter draws a picture of the game with sparks, over the heads of the village.
type skywriter struct {
	pic  gfx.Sprite
	t    int
	then func()
}

const skyTime = 420

func (q *skywriter) Covers() bool { return true }

func (q *skywriter) Update(g *Game) {
	if g.Busy() {
		return
	}
	switch q.t++; q.t {
	case 40:
		g.Snd.Play("phao")
	case 110:
		g.Snd.Play("vo_tay")
	}
	if q.t > skyTime || q.t > 200 && (g.hit(BOk|BBack) || g.In.Click) {
		q.t = -1 << 20
		g.Fade(func() { g.Pop(); q.then() })
	}
}

func (q *skywriter) help(g *Game) Btn { return 0 }

func (q *skywriter) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x141c40))
	for y := range 32 {
		p.Fill(0, y*9, 640, 9, gfx.Mix(gfx.RGB(0x0e1430), gfx.RGB(0x34305c), uint32(y*7)))
	}
	for i := range 90 {
		p.Fill(int(hash(i)*640), int(hash(i+90)*250), 1, 1, gfx.RGB([2]uint32{0xfff8d8, 0x8aa0d0}[(g.T/30+i)%7/6]))
	}
	p.Fill(0, 282, 640, 78, gfx.RGB(0x1a2850))
	t := q.t
	if t < 0 { // fading out
		t = skyTime
	}
	s := q.pic
	step := 1 + s.H/40 // big pictures are drawn with every second point
	k := min(20, 190*step/max(1, s.H))
	cx, cy := 320, 142
	if t > 14 && t < 48 { // the way up
		y := 282 - (282-cy)*(t-14)/34
		for i := range 10 {
			p.Shade(cx, y+i*5, 2, 5, gfx.RGB(0xffe9b0), uint32(230-i*22))
		}
	}
	if t >= 48 {
		open := 1 - math.Pow(1-min(1, float64(t-48)/36), 3)
		fall := max(0, float64(t-270)/150)
		p.Shade(0, 0, 640, 360, gfx.RGB(0xffe0a0), uint32(max(0, 60-(t-48))))
		for i := range 9 { // the glow in the smoke
			p.Oval(cx, cy, 60+i*20, 40+i*14, gfx.RGB(0x9a86c8), uint32(7*open*(1-min(1, fall))))
		}
		for y := 0; y < s.H; y += step {
			for x := 0; x < s.W; x += step {
				c := s.Img.Pix[(s.Y+y)*s.Img.W+s.X+x]
				if c>>24 < 128 {
					continue
				}
				if r, g, b := c&255, c>>8&255, c>>16&255; r*3+g*6+b < 1000 { // dark lines are drawn in gold
					c = gfx.RGB(0xffc850)
				}
				n := x*31 + y*57
				h := hash(n)
				if h < fall*1.1 { // they go out one by one
					continue
				}
				X := cx + int((float64(x)-float64(s.W)/2)*float64(k)/float64(step)*open)
				Y := cy + int((float64(y)-float64(s.H)/2)*float64(k)/float64(step)*open+fall*fall*70*h)
				a := uint32(200 + 55*math.Sin(float64(t)/6+h*20))
				p.Oval(X, Y, max(1, (k-1)/2), max(1, (k-1)/2), gfx.Mix(c, white, 60), a)
				p.Fill(X, Y, max(1, k/6), max(1, k/6), gfx.Mix(c, white, 190))
			}
		}
	}
	for i := range 24 { // the village looks up
		w, _ := g.A.Folk(g.A.Row(g.DB.Folk[(i*7+2)%70]), 1, 0)
		p.Draw(w.Sub(0, 0, w.W, 34), i*28-12, 326+i%3*4-int(2*math.Abs(math.Sin(float64(g.T+i*11)/14))))
	}
}
