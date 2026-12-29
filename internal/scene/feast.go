package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"strings"
)

// contest starts what one can join in at a feast. done gets the place reached: 1 the best, 0 = he has thought better of it.
type contest func(g *Game, f *data.Feast, done func(rank int))

var contests = map[string]contest{}

// festive opens a feast when the player walks in, once a year.
func (g *Game) festive() bool {
	s := g.S
	f := s.Feasting()
	if f == nil || g.W.Me.Map != f.Map || s.Count["hoi:"+f.ID] == s.Day+1 {
		return false
	}
	if f.ID == "giao_thua" && s.Meets() { // first the village sits down in the hall
		g.Snd.Play("trong_hoi")
		g.assembly(map[bool]string{true: "hop_lang", false: "hop_lang_lai"}[s.Count["hop_lang"] == 0], func() {
			s.Min = max(s.Min, 19*60+30)
			g.Fade(func() { g.W.Shift() })
		})
		return true
	}
	s.Count["hoi:"+f.ID] = s.Day + 1
	s.Count["di_hoi"]++
	if q := s.Fair(); q != nil {
		q.Came = s.Clock()
	}
	g.W.Shift() // whoever was still on his way is here now
	g.Banner(f.Name)
	if f.Theme != nil {
		g.under = f.Theme.Name
	}
	g.Snd.Play("trong_hoi")
	g.address(g.DB.People[f.Host], f.Open, nil)
	return true
}

// midnight rings in the new year: for those in the square with everybody around, for others from far away.
func (g *Game) midnight() bool {
	s := g.S
	if f := s.Feast(); f == nil || f.ID != "giao_thua" || s.Clock() < 24*60 || s.Count["nua_dem"] == s.Day+1 || !g.W.Maps[g.W.Me.Map].Outdoor {
		return false
	}
	s.Count["nua_dem"] = s.Day + 1
	if g.W.Me.Map != s.Feast().Map {
		g.Snd.Play("chuong_dinh")
		g.Note("Chuông đình vọng lại. Sang năm mới rồi!", g.A.S("u/sao"))
		return false
	}
	g.Cut("dem_giao_thua", func() {
		for _, a := range g.W.Here(g.W.Me.Map) {
			s.Warm(a.P.ID, 10)
		}
		g.Fade(func() {})
		g.Tell("Tàn pháo còn vương trên mái đình. Bà con lục tục về ngủ. Mai là mùng một rồi.", nil)
	})
	return true
}

// address is several sentences by one person.
func (g *Game) address(p *data.Person, l []data.Line, end func()) {
	if len(l) == 0 {
		if end != nil {
			end()
		}
		return
	}
	g.Say(p, l[0].Mood, l[0].Text, func() { g.address(p, l[1:], end) })
}

// atFeast tells whether somebody stands at the feast that is on.
func (g *Game) atFeast(a *world.Actor) *data.Feast {
	if f := g.S.Feasting(); f != nil && a.Map == f.Map && strings.HasPrefix(a.Goal.Spot, "hoi") {
		return f
	}
	return nil
}

// feasting is a talk at a feast; true when it was one.
func (g *Game) feasting(a *world.Actor, end func()) bool {
	f := g.atFeast(a)
	if f == nil {
		return false
	}
	p, s := a.P, g.S
	switch {
	case f.Pair && s.Company(s.Day) == p.ID && s.Count["cap:"+f.ID] != s.Day+1:
		s.Count["cap:"+f.ID] = s.Day + 1
		if s.Escort != nil && s.Escort.ID == p.ID {
			s.Escort.Kept = true
		}
		s.Greet(p)
		end()
		g.CutWith("cap_"+f.ID, map[string]string{"em": p.ID}, func() {
			s.Min = min(s.Min+40, float64(f.To-10))
			g.Fade(func() {})
		})
	case p.ID == f.Host:
		g.host(f, p, end)
	case g.guesting(f, p, end):
	case f.ID == "nam_moi" && g.luck(p, end):
	case f.Game == "dua" && p.ID == "co_vung":
		l := g.feastWords(f, p)
		s.Greet(p)
		g.Ask(p, l.Mood, l.Text, []string{"Đổi phiếu lấy quà", "Để sau"}, func(i int) {
			end()
			if i == 0 {
				g.Snd.Play("mo")
				g.Push(&exchange{})
			}
		})
	default:
		l := g.feastWords(f, p)
		s.Greet(p)
		g.Say(p, l.Mood, l.Text, end)
	}
	return true
}

// host offers the contest, or says that it is over.
func (g *Game) host(f *data.Feast, p *data.Person, end func()) {
	s := g.S
	s.Greet(p)
	if f.Game == "" || s.Played(f) {
		g.Say(p, f.After.Mood, f.After.Text, end)
		return
	}
	run := contests[f.Game]
	if f.Ask == "" || blunt[f.Game] { // the race has its own table
		end()
		run(g, f, func(rank int) { g.award(f, rank) })
		return
	}
	g.Ask(p, "", f.Ask, []string{"Tham gia", "Lát nữa nhé"}, func(i int) {
		end()
		if i == 0 {
			run(g, f, func(rank int) { g.award(f, rank) })
		}
	})
}

// award hands out the prizes: the contest is over for this year.
func (g *Game) award(f *data.Feast, rank int) {
	if rank == 0 {
		return
	}
	s := g.S
	s.Count["thi:"+f.ID] = s.Day + 1
	s.Count["du_thi"]++
	if q := s.Fair(); q != nil {
		q.Rank = rank
	}
	k, l, warm := 2, f.Last, 10
	switch {
	case rank == 1:
		k, l, warm = 0, f.First, 40
		s.Count["nhat:"+f.ID]++
		s.Count["thang_hoi"]++
	case rank <= 3:
		k, l, warm = 1, f.Next, 20
	}
	s.Min = min(s.Min+float64(f.Takes), float64(f.To-10))
	p := g.DB.People[f.Host]
	s.Warm(f.Host, warm)
	g.Snd.Play([3]string{"thang_hoi", "vang", "chuong"}[k])
	g.Feel([3]string{"vui", "vui", "buon"}[k], 120)
	if rank == 1 {
		g.Cheer()
		g.cheer(f.Map)
	}
	if n := int(f.Knob("tang", 0)); n > 0 && s.AtHome() { // she only heard her own name, in tune or not
		s.Please(n)
		if a := g.W.ByID[s.Wife.ID]; a != nil {
			feels(a, "ngai", 300)
			a.Bubble, a.BubT = "tim", 160
		}
	}
	g.Say(p, l.Mood, l.Text, func() {
		g.prize(s.Purse(f.Prize[k]))
		g.parting(f, rank)
	})
}

// prize puts it into the bag and tells about each part.
func (g *Game) prize(l []data.Give) {
	if m := g.S.Reward(l); m > 0 {
		g.Snd.Play("tien")
		g.Note("+"+Xu(m)+" xu tiền thưởng", g.A.S("i/xu"))
	}
	for _, q := range l {
		if it := g.DB.Items[q.ID]; it != nil {
			where := ""
			if it.Kind == "do_nha" {
				where = ", trong Kho nội thất"
			}
			g.Note(fmt.Sprintf("+%d %s%s", q.N, it.Name, where), g.A.Item(it))
		}
	}
}

// cheer makes the people of a map jump for joy.
func (g *Game) cheer(m string) {
	for i, a := range g.W.Here(m) {
		feels(a, "vui", 260)
		if i%2 == 0 {
			a.Hop = 36 + i%3*12
		} else {
			a.Bubble, a.BubT = "tim", 90+i%5*10
		}
	}
}

// feastWords is what somebody says at a feast: his own words first, then what people of his age say.
func (g *Game) feastWords(f *data.Feast, p *data.Person) data.Line {
	age := ageOf(p)
	var own, all []data.Line
	for _, l := range f.Lines {
		switch l.Tags[0] {
		case p.ID:
			own = append(own, l)
		case age:
			all = append(all, l)
		}
	}
	n := g.S.Count["loi_hoi:"+p.ID]
	g.S.Count["loi_hoi:"+p.ID]++
	if len(own) > 0 && (n%2 == 0 || len(all) == 0) {
		return own[n/2%len(own)]
	}
	if len(all) == 0 {
		return g.Words(p)
	}
	return all[(p.Index+n)%len(all)]
}

// luck is the first day of the year: the old hand out red envelopes, the young ask for one.
func (g *Game) luck(p *data.Person, end func()) bool {
	s := g.S
	k := "li_xi:" + p.ID
	if s.Count[k] == s.Day+1 {
		return false
	}
	f := s.Feast()
	l := g.feastWords(f, p)
	switch {
	case p.Age >= 60 || p.ID == "ong_hao":
		s.Count[k] = s.Day + 1
		n := 20 + 10*((p.Index*7+s.Year())%7)
		if p.ID == "ong_hao" {
			n = 2
		}
		s.Greet(p)
		g.Say(p, l.Mood, l.Text, func() {
			s.Money += n
			s.Warm(p.ID, 15)
			g.Snd.Play("qua")
			g.Note(fmt.Sprintf("%s lì xì %d xu", p.Name, n), g.A.S("i/xu"))
			end()
		})
	case p.Age < 14 && s.Money >= 30:
		s.Greet(p)
		g.Ask(p, l.Mood, l.Text, []string{"Lì xì 30 xu", "Xoa đầu"}, func(i int) {
			s.Count[k] = s.Day + 1
			end()
			if i == 0 {
				s.Money -= 30
				s.Warm(p.ID, 60)
				g.Snd.Play("thich")
				a := g.W.ByID[p.ID]
				a.Bubble, a.BubT, a.Hop = "tim", 100, 36
				return
			}
			s.Warm(p.ID, 10)
		})
	default:
		return false
	}
	return true
}

// invite asks a girl to come along to the next feast that is made for two.
func (g *Game) invite(p *data.Person, end func()) {
	s := g.S
	f, d := s.Together()
	if f == nil || !p.Love || p.Kind != "" || s.Wife != nil || s.Fiancee != "" || s.Spouse(p.ID) != "" || s.Rel(p.ID).Hearts() < 2 || s.Company(s.Day+d) != "" || s.Count["ru:"+p.ID] == s.Day+1 {
		end()
		return
	}
	when := [4]string{"Hôm nay", "Ngày mai", "Ngày kia", "Ba hôm nữa"}[d]
	g.Ask(nil, "", fmt.Sprintf("%s là %s. Rủ %s đi cùng chứ?", when, data.Lower(f.Name), p.Name), []string{"Rủ đi", "Thôi"}, func(i int) {
		if i != 0 {
			end()
			return
		}
		s.Count["ru:"+p.ID] = s.Day + 1
		why := s.Invite(p)
		key, mood := "nhan", "ngai"
		if why != "" {
			l := g.DB.Texts["*ru_"+why]
			g.Say(p, l[s.Day%len(l)].Mood, l[s.Day%len(l)].Text, end)
			return
		}
		g.Snd.Play("tim_ra")
		if d == 0 {
			g.W.Morning()
		}
		g.Say(p, mood, g.dateText(p, key), func() {
			g.Note(fmt.Sprintf("Hẹn với %s: %s, %s", p.Name, data.Lower(f.Name), "từ "+hourText(f.From)), g.A.S("u/tim"))
			end()
		})
	})
}

// dateText is one of the sentences a girl keeps for an evening out.
func (g *Game) dateText(p *data.Person, key string) string {
	for _, l := range g.DB.Texts["*hen_"+p.ID] {
		if l.Tags[0] == key {
			return l.Text
		}
	}
	return "..."
}

func hourText(m int) string { return fmt.Sprintf("%d:%02d", m/60%24, m%60) }

// merry keeps a feast alive: here a note over a head, there a child that jumps.
func (g *Game) merry() {
	f := g.S.Feasting()
	if f == nil || g.W.Me.Map != f.Map || g.T%36 != 0 {
		return
	}
	l := g.W.Here(f.Map)
	if len(l) == 0 {
		return
	}
	a := l[int(hash(g.T)*float64(len(l)))]
	if a.Go || a.BubT > 0 || a.Face > 0 {
		return
	}
	if a.P.Age < 14 {
		a.Hop = 36
		return
	}
	a.Bubble, a.BubT = [4]string{"nhac", "tim", "cham", "nhac"}[g.T/36%4], 80
}

// Banner shows a name in large letters for a moment.
func (g *Game) Banner(s string) { g.banner, g.under, g.bannerT = s, "", 200 }

// fireworks open over the village: every shot goes its own way for a while, one after the other.
func (g *Game) fireworks() {
	v := g.View
	colours := [6][2]uint32{{0xff6a5a, 0xffd0a0}, {0xffd24d, 0xfff8d8}, {0x7cd0ff, 0xe0f4ff}, {0x8ae07c, 0xe8ffd0}, {0xf48eb0, 0xffe0ec}, {0xc89cff, 0xf0e4ff}}
	const life, gap = 110, 34
	for k := g.T / gap; k > g.T/gap-4; k-- {
		t := g.T - k*gap
		if t > life {
			continue
		}
		x, y := int((.12+.76*hash(k*3))*float64(v.W)), int((.1+.34*hash(k*7+1))*float64(v.H))
		c := colours[int(hash(k*11)*6)]
		if t < 22 { // the way up
			q := float64(t) / 22
			Y := int(float64(v.H) - (float64(v.H)-float64(y))*q)
			for i := range 9 {
				v.Shade(x, Y+i*3, 1, 3, gfx.RGB(0xffe9b0), uint32(220-i*24))
			}
			continue
		}
		s := float64(t-22) / (life - 22)
		r := (30 + 34*hash(k*5)) * (1 - math.Pow(1-s, 3))
		a := uint32(255 * (1 - s*s))
		n := 22 + int(hash(k*13)*14)
		for i := range n {
			q := float64(i) / float64(n) * 2 * math.Pi
			for ring := range 3 {
				rr := r * (1 - float64(ring)*.3)
				X, Y := x+int(rr*math.Cos(q+float64(ring)*.2)), y+int(rr*.86*math.Sin(q+float64(ring)*.2)+s*s*22)
				v.Shade(X, Y, 2, 2, gfx.RGB(c[ring%2]), a)
				if ring == 0 && s < .5 {
					v.Shade(X-int(4*math.Cos(q)), Y-int(4*math.Sin(q)), 1, 1, gfx.RGB(c[1]), a/2)
				}
			}
		}
		if s < .16 {
			v.Shade(0, 0, v.W, v.H, gfx.RGB(c[1]), uint32((.16-s)*170))
		}
	}
}
