package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"strings"
)

// news are the facts of the village and of the player's own house that lines can ask for.
func (g *Game) news(m map[string]bool) {
	s := g.S
	kids := len(s.Kids)
	m["vo"], m["vui"], m["gian"], m["bau"] = false, false, false, false
	if w := s.Wife; w != nil {
		m["vui"], m["gian"], m["bau"] = w.Mood >= 70, w.Mood < 30, w.Due > 0
	}
	m["con"], m["co_be"], m["moi_sinh"] = kids > 0, kids > 0, kids > 0 && s.Age(s.Kids[kids-1]) < 15
	m["da_cuoi"], m["moi_cuoi"] = s.Wife != nil, s.Wife != nil && s.Day-s.Wife.Day < 12
	for _, p := range g.DB.Folk {
		if p.Love {
			m["vo_"+p.ID] = s.Wife != nil && s.Wife.ID == p.ID
			m["dam_"+p.ID] = s.Count["hen:"+p.ID] > 0 && s.Count["cuoi:"+p.ID] == 0
			m["cuoi_"+p.ID] = s.Recent("cuoi:"+p.ID, 14)
		}
	}
	for _, p := range g.DB.Publics {
		m["moi_"+p.ID], m["xong_"+p.ID] = s.Recent("lang:"+p.ID, 14), s.Stands(p.ID)
	}
	for _, l := range g.DB.Lands {
		m["ghe_"+l.ID] = s.Count["ghe:"+l.ID] > 0
	}
	m["ghe_ut"], m["ghe_em"] = s.Reached("xeo_dua") >= 4, s.Reached("tau_la") >= 5
	m["giup_nhieu"], m["ban_cho"] = s.Count["giup"] >= 8, s.Count["ban_cho"] > 0
	for _, k := range []string{"tiem_banh", "tho_ca", "sach_in", "chuong_en", "mau_me", "giay_doi"} {
		m[k] = s.Count[k] > 0
	}
}

// pick takes one of the lines whose words all hold, a different one each time; key keeps count.
func (g *Game) choose(l []data.Line, now map[string]bool, key string) data.Line {
	var ok []data.Line
next:
	for _, q := range l {
		for _, t := range q.Tags {
			if heartTag(t) < 0 && !now[t] && !(t[0] == '-' && !now[t[1:]]) {
				continue next
			}
		}
		ok = append(ok, q)
	}
	if len(ok) == 0 {
		return data.Line{Text: "..."}
	}
	g.S.Count["txt:"+key]++
	return ok[(g.S.Count["txt:"+key]*7+g.S.Day)%len(ok)]
}

// childWords is what a child says, by its age and by how much it sees of its father.
func (g *Game) childWords(p *data.Person) data.Line {
	now, key := g.tags(), "*con_be"
	if p.Age >= 7 {
		key = "*con_lon"
	}
	h := g.S.Rel(p.ID).Hearts()
	now["quy"], now["xa"] = h >= 7, h < 2 && p.Age >= 7
	return g.choose(g.DB.Texts[key], now, key)
}

// nameKid asks for the name of a newborn.
func (g *Game) nameKid(k *sim.Kid) {
	if k == nil {
		return
	}
	sex := map[bool]string{true: "nu", false: "nam"}[k.Girl]
	n := &naming{pic: g.A.S("p/noi_em_be." + sex), word: "Bé " + map[bool]string{true: "gái", false: "trai"}[k.Girl] + " của mình. Đặt tên cho con nhé.", then: func(s string) { k.Name = s }}
	for _, l := range g.DB.Texts["*ten_con"] {
		if l.Tags[0] == sex {
			n.names = append(n.names, l.Text)
		}
	}
	n.at = g.S.Day % len(n.names)
	n.name.text = []rune(n.names[n.at])
	g.Push(n)
}

// couple names the two of a scene: a girl and the other man.
func (g *Game) couple(girl string) map[string]string {
	return map[string]string{"em": girl, "re": g.S.Suitor(girl)}
}

// daybreak tells what the night brought to the people, one thing after the other.
func (g *Game) daybreak(l []string) {
	s := g.S
	if len(l) == 0 {
		g.weddingDay()
		return
	}
	next := func() { g.daybreak(l[1:]) }
	what, arg, _ := strings.Cut(l[0], ":")
	var em string
	if s.Wife != nil {
		em = s.Wife.ID
	}
	switch what {
	case "chuyen":
		o := g.DB.Omen[arg]
		s.Begin(o)
		g.Fade(func() { g.CutWith(o.ID, nil, func() { g.Fade(func() { g.W.Shift() }); next() }) })
	case "khoe_ra":
		g.Snd.Play("dong_y")
		g.Tell(fmt.Sprintf("Sáng nay nhấc cái cuốc thấy nhẹ tay hẳn. Làm ruộng quen việc, người khỏe ra: thể lực tối đa giờ là %d.", s.StamMax), next)
	case "la_kho": // what the late customers have paid with
		g.Snd.Play("giay")
		g.Tell(g.pickText("*la_kho"), func() {
			if s.Count["quen_xong:ong_khuya"] > 0 {
				g.keepsake("xu_am")
				g.Tell("Dưới đáy còn sót lại một đồng, vẫn ấm. Mà ngoài ruộng kia, đất đã được tưới đẫm từ bao giờ, luống nào cũng có dấu chân.", func() {
					s.Do("tuoi")
					next()
				})
				return
			}
			next()
		})
	case "hoi_am":
		g.echoed(arg, next)
	case "ghe_tham":
		g.CutWith(what, g.advice(), next)
	case "hop_lang_muon":
		g.assembly(what, next)
	case "lo_hen":
		p := g.DB.People[arg]
		g.Say(p, "buon", g.dateText(p, "nho"), next)
	case "thiep":
		c := g.couple(arg)
		d := s.Count["hen:"+arg]
		g.Snd.Play("giay")
		g.Tell(fmt.Sprintf("Dưới khe cửa có tấm thiệp đỏ: “%s và %s mời cả làng tới dự lễ cưới ở đình làng, %s %d mùa %s, từ tám giờ sáng tới ba giờ chiều.”", g.DB.People[c["re"]].Name, g.DB.People[c["em"]].Name, data.Weekdays[d%7], d%sim.DaysInSeason+1, data.Seasons[d/sim.DaysInSeason%4]), next)
	case "xong":
		for _, p := range g.DB.Publics {
			if p.ID == arg {
				g.Snd.Play("vang")
				g.Tell(p.Done, func() {
					if t := g.givers(p); t != "" {
						g.Tell(t, next)
						return
					}
					next()
				})
			}
		}
	case "biet_bo", "biet_di", "biet_noi":
		g.CutWith(what, map[string]string{"em": em, "con": arg}, next)
	case "tu_ve":
		g.Tell(g.DB.People[em].Name+" về rồi. Cô ấy đứng ở cửa, tay xách cái túi vải, nhìn mình một lúc lâu.", func() {
			l := g.wifeText("con_gian")
			g.Say(g.DB.People[em], "buon", l, next)
		})
	default: // bao_tin, sinh_con, bo_ve
		g.CutWith(what, map[string]string{"em": em}, func() { g.W.Shift(); next() })
	}
}

// wifeText is one of the sentences a wife keeps for the great moments.
func (g *Game) wifeText(key string) string {
	for _, l := range g.DB.Texts["*vo_"+g.S.Wife.ID] {
		if l.Tags[0] == key {
			return l.Text
		}
	}
	return "..."
}

// weddingDay is the player's own: it takes the whole day, and the neighbours look after the farm.
func (g *Game) weddingDay() {
	s := g.S
	if s.Fiancee == "" || s.Day < s.WedDay {
		return
	}
	if s.Storm() {
		s.WedDay = s.Day + 1
		g.Tell("Hôm nay là ngày cưới, mà ngoài kia gió giật tung cả lồng đèn. Đành dời lễ sang mai.", nil)
		return
	}
	g.Tell("Hôm nay là ngày cưới. Bà con bảo: cứ lo mặc áo cho ngay ngắn, ruộng với chuồng để đó cả làng trông.", func() {
		g.CutWith("dam_cuoi", map[string]string{"em": s.Fiancee}, func() {
			g.Fade(func() {
				s.Tended()
				s.Wed()
				g.cart()
				s.Min = 19 * 60
				g.W.Morning()
				g.W.Place(s.House(), "giuong")
			})
		})
	})
}

// guest: whoever walks into the village hall on the day of a wedding is just in time.
func (g *Game) guest() bool {
	s := g.S
	girl := s.Wedding()
	if g.W.Me.Map != "dinh_lang" || girl == "" || s.Clock() < 8*60 || s.Clock() > 15*60 {
		return false
	}
	g.CutWith("dam_cuoi_khac", g.couple(girl), func() {
		s.Attend(girl)
		s.Min += 60
		g.Fade(func() { g.W.Shift(); g.W.Place("lang_giua", "dinh_lang") })
	})
	return true
}

// story starts the scene that waits in this place, if one does.
func (g *Game) story() bool {
	if g.guest() {
		return true
	}
	if g.omen() {
		return true
	}
	t := g.S.Story(g.W.Me.Map)
	if t == nil {
		return false
	}
	g.tell(t, nil)
	return true
}

// tell plays a scene of the story and marks it as seen.
func (g *Game) tell(t *data.Tale, done func()) {
	g.S.Told(t)
	v := map[string]string{"em": t.Who, "re": t.Suitor}
	g.CutWith(t.ID, v, func() {
		g.Fade(func() {})
		if done != nil {
			done()
		}
	})
}

// propose holds out the betel tray.
func (g *Game) propose(p *data.Person, end func()) {
	why := g.S.Propose(p)
	if why == "" {
		g.Snd.Play("vang")
		g.CutWith("cau_hon_"+p.ID, map[string]string{"em": p.ID}, func() {
			d := g.S.WedDay
			g.Tell(fmt.Sprintf("Ông Thuận giở lịch ra xem: lễ cưới là %s %d mùa %s, ở đình làng. Còn %d ngày nữa.", data.Weekdays[d%7], d%sim.DaysInSeason+1, data.Seasons[d/sim.DaysInSeason%4], d-g.S.Day), end)
		})
		return
	}
	l := g.DB.Texts["*trau_"+why]
	if len(l) == 0 {
		end()
		return
	}
	q := l[g.S.Day%len(l)]
	g.Say(p, q.Mood, q.Text, end)
}

// homely is a talk with the wife: what she has done, what she has for him, then what is on her mind.
func (g *Game) homely(p *data.Person, end func()) {
	w := g.S.Wife
	l := g.Words(p)
	g.S.Greet(p)
	after := func() { end(); g.blush(p) }
	if w.Dish != "" || w.Bring != "" {
		after = func() {
			for _, id := range []*string{&w.Dish, &w.Bring} {
				if *id == "" {
					continue
				}
				it := g.DB.Items[*id]
				if g.S.Room(*id, 0) == 0 {
					g.Note("Túi đồ đầy, chưa cầm được "+data.Lower(it.Name)+".", g.A.Item(it))
					continue
				}
				g.S.Add(*id, 1, 0)
				g.Snd.Play("qua")
				g.Note(fmt.Sprintf("%s đưa mình %s", p.Name, data.Lower(it.Name)), g.A.Item(it))
				*id = ""
			}
			end()
		}
	}
	if w.Mood < 30 {
		w.Dish = ""
	}
	g.Say(p, l.Mood, l.Text, after)
}

// playing is a moment with a child.
func (g *Game) playing(a *world.Actor, end func()) {
	p := a.P
	first := !g.S.Rel(p.ID).Talked
	g.S.Greet(p)
	if first {
		a.Bubble, a.BubT = "tim", 100
		g.Snd.Play("thich")
	}
	if strings.HasPrefix(p.Pic, "be_bo") {
		g.Tell(p.Name+" "+g.pickText("*be_bo"), end)
		return
	}
	l := g.childWords(p)
	g.Say(p, l.Mood, l.Text, end)
}

// lull rocks the cradle: once a day it counts.
func (g *Game) lull() {
	k := g.S.Baby()
	id := fmt.Sprint("con", len(g.S.Kids)-1)
	if r := g.S.Rel(id); !r.Talked {
		r.Talked, r.Met = true, true
		g.S.Warm(id, 10)
		g.S.Please(2)
	}
	g.Tell(k.Name+" "+g.pickText("*trong_noi"), nil)
}

// crawler draws a baby on all fours: legs and arms go while it moves.
func (g *Game) crawler(a *world.Actor, cx, cy int, shadow func(x, y, rx, ry int)) {
	d := [4]string{"xuong", "len", "trai", "trai"}[a.Dir]
	f := 0
	if a.Go {
		f = int(a.Walk/5) % 2
	}
	s := g.A.S(fmt.Sprintf("a/%s.%s.%d", a.P.Pic, d, f))
	shadow(int(a.X), int(a.Y), s.W/2, 2)
	g.View.DrawEx(s, int(a.X)-s.W/2-cx, int(a.Y)-s.H-cy, a.Dir == world.Right, 255)
	if a.BubT > 0 {
		g.View.Draw(g.A.S("u/b_"+a.Bubble), int(a.X)-8-cx, int(a.Y)-30-cy+int(1.5*math.Sin(float64(g.T)/12)))
	}
}

// abed shows a head on the pillow and draws the quilt up to the chin.
func (g *Game) abed(a *world.Actor, cx, cy int) {
	if strings.HasPrefix(a.P.Pic, "be_bo") { // in the cradle
		return
	}
	name := map[string]string{"con0": "giuong_hong", "con1": "giuong_vang"}[a.P.ID]
	if name == "" {
		name = "giuong2_"
	}
	for _, t := range g.W.Maps[a.Map].Things {
		if !strings.HasPrefix(t.Name, name) {
			continue
		}
		s := g.A.S("p/" + t.Name)
		x := t.X + s.W/2
		if name == "giuong2_" { // his side is on the left
			x = t.X + s.W - 14
		}
		g.tuck(s, t.X, t.Y, x, g.A.Head(g.A.Row(a.P), 18), cx, cy, 0)
		if g.T/40%3 > 0 {
			g.View.Draw(g.A.S("u/b_ngu"), x-2-cx, t.Y-12-cy+int(1.5*math.Sin(float64(g.T)/20)))
		}
		return
	}
}

// The quilt of a bed begins at this row of its picture (art/do_go.py), the pillow lies above it.
const quilt = 31

// tuck lays a head on the pillow of the bed at bx, by, its middle at x, and draws the quilt over what is below it; low = how
// far the quilt is still pushed down.
func (g *Game) tuck(bed gfx.Sprite, bx, by, x int, head gfx.Sprite, cx, cy, low int) {
	g.View.Draw(head, x-head.W/2-cx, by+quilt+1-head.H-cy)
	g.View.Draw(bed.Sub(0, quilt+low, bed.W, bed.H-quilt-low), bx-cx, by+quilt+low-cy)
}

// toiling shows what one of the little folk is doing: drops from a can, or a sheaf over the head.
func (g *Game) toiling(a *world.Actor, cx, cy int) {
	x, y, t := int(a.X)-cx, int(a.Y)-cy, g.T/5
	switch a.Hand.Job {
	case "tuoi":
		for i := range 5 {
			g.View.Fill(x-8+i*3+t%2, y-6+(t+i*3)%7, 1, 2, gfx.RGB(0x8fd0f8))
		}
	case "gat":
		if a.Hand.X > 0 {
			if t := g.S.At(a.Hand.X, a.Hand.Y); t != nil && t.Crop != "" {
				if it := g.DB.Items[t.Crop]; it != nil {
					g.View.Draw(g.A.Item(it), x-8, y-44+g.T/14%2)
				}
			}
		}
	}
}
