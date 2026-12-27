package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
)

const lady = "nang_nguon"

// spring is the pool in the forest: one present a day may be let into the water.
func (g *Game) spring(p *play) {
	s, st := g.S, *p.hand(g)
	who, r := g.DB.People[lady], s.Rel(lady)
	it := s.Item(st.ID)
	home := s.Wife != nil && s.Wife.ID == lady
	switch {
	case st.ID == "coi_trau" && r.Met && !home:
		g.propose(who, func() {})
		return
	case st.N == 0 || it.Gear() || st.ID == "coi_trau" || st.ID == "goi_do" || home:
		g.Snd.Play("vung_nuoc")
		g.Tell(g.pickText("*suoi"), nil)
		return
	case r.Gifted:
		g.Tell("Mặt nước vẫn còn vòng sóng của món quà lúc nãy. Mai lại tới vậy.", nil)
		return
	}
	g.Ask(nil, "", "Nước trong veo, thấy tận đáy. Thả "+data.Lower(it.Name)+" xuống suối?", []string{"Thả xuống", "Thôi, giữ lại"}, func(i int) {
		if i != 0 {
			return
		}
		res, boon := s.Offer(p.slot)
		g.Snd.Play("vung_nuoc")
		p.burst(g.W.Me.X, g.W.Me.Y-30, 18, gfx.RGB(0xc8ecff), gfx.RGB(0x7cc8f6))
		after := func() { g.boon(boon) }
		if t := s.Appears(); t != nil {
			after = func() { r.Met = true; g.tell(t, func() { g.boon(boon) }) }
		} else if r.Met {
			first := after
			after = func() {
				l := g.Words(who)
				g.Say(who, l.Mood, l.Text, first)
			}
		}
		if !r.Met {
			g.Tell(map[bool]string{true: "Món đồ nổi lềnh bềnh, rồi trôi ngược dòng, dạt lại đúng chân mình. Suối này biết chê.", false: "Món quà chìm xuống, để lại mấy vòng sóng tròn. Hình như có tiếng ai cười rất khẽ."}[res == "ghet"], after)
			return
		}
		for _, l := range who.Lines {
			if l.Tags[0] == res {
				g.Say(who, l.Mood, l.Text, after)
				return
			}
		}
		after()
	})
}

// boon tells what small wonder a present has brought.
func (g *Game) boon(b string) {
	switch b {
	case "khoe":
		g.Snd.Play("vang")
		g.Note("Nước suối mát lạnh. Người khỏe hẳn ra!", g.A.S("u/tim"))
	case "mua":
		g.Tell("Gió đổi chiều. Phía núi có mây kéo tới: ngày mai trời sẽ mưa, khỏi phải tưới ruộng.", nil)
	case "lon":
		g.Tell("Dòng suối sáng lên một chốc, rồi ánh sáng chảy xuôi về phía nông trại. Cây ngoài ruộng vừa lớn thêm một ngày.", nil)
	case "sao_mai":
		it := g.DB.Items["sao_mai"]
		if g.S.Add("sao_mai", 1, 0) > 0 {
			g.S.Store(g.S.Chest, "sao_mai", 1, 0)
		}
		g.Snd.Play("tim_ra")
		w := g.walker()
		w.lift, w.liftT = g.A.Item(it), 200
		g.Tell("Nước xoáy nhẹ, nâng lên một quả màu vàng, sáng như đèn. Quả sao mai! Ai đó trả lễ cho mười món quà.", nil)
	}
}

// ---------------------------------------------------------------- the little folk

// knock is at the door in the tree: they open to whoever puts something good on their dish.
func (g *Game) knock(p *play) bool {
	st := *p.hand(g)
	it := g.S.Item(st.ID)
	if g.S.Count["quen_ti_hon"] > 0 || st.N == 0 || it.Heal <= 0 && it.Kind != "hoa" {
		return false
	}
	g.Ask(nil, "", "Cái đĩa vỏ sò trên bậc cửa trống không. Đặt "+data.Lower(it.Name)+" vào đĩa?", []string{"Đặt vào", "Thôi"}, func(i int) {
		if i != 0 {
			return
		}
		g.S.TakeAt(p.slot, 1)
		g.S.Count["quen_ti_hon"] = 1
		for _, q := range g.DB.Folk {
			if q.Tiny() {
				g.S.Warm(q.ID, 100)
			}
		}
		g.Snd.Play("tim_ra")
		g.Tell("Im phăng phắc. Rồi chín cái mũ nhỏ xíu ló ra từ sau rễ cây, chín cái mũi hít hít. Một giọng bé tí nói: “Người này biết phép lịch sự. Cho vào!” Cánh cửa trong thân cây mở ra.", nil)
	})
	return true
}

// tiny is a talk with one of the little folk: they chat, and they can be hired.
func (g *Game) tiny(a *world.Actor, end func()) {
	p, s := a.P, g.S
	l := g.Words(p)
	first := s.Greet(p)
	if h := s.Working(p.ID); h != nil {
		t := g.pickText("*ti_hon_lam_" + h.Job)
		if h.Rest {
			t = g.pickText("*ti_hon_nghi")
		}
		g.Say(p, "cuoi", t+fmt.Sprintf(" (Làm tới hết %s, tay nghề %d.)", map[bool]string{true: "hôm nay", false: "ngày " + fmt.Sprint(h.Till%sim.DaysInSeason+1)}[h.Till == s.Day], s.Skill(p.ID, h.Job)), end)
		return
	}
	if first {
		g.Say(p, l.Mood, l.Text, end)
		return
	}
	g.Ask(p, l.Mood, l.Text, []string{"Thuê làm việc", "Chào nhé"}, func(i int) {
		if i != 0 {
			end()
			return
		}
		var picks []string
		for _, c := range sim.Crafts {
			picks = append(picks, fmt.Sprintf("%s (tay nghề %d)", c.Name, s.Skill(p.ID, c.ID)))
		}
		g.Ask(p, "", fmt.Sprintf("Mỗi ngày %d xu, bọn tớ lợp mái bằng xu mà. Bạn cần tớ làm gì?", sim.Wage), append(picks, "Để sau"), func(k int) {
			if k >= len(sim.Crafts) {
				end()
				return
			}
			days := [3]int{1, 3, 7}
			var picks []string
			for _, d := range days {
				picks = append(picks, fmt.Sprintf("%d ngày, %s xu", d, Xu(d*sim.Wage)))
			}
			g.Ask(p, "cuoi", "Được! Làm mấy ngày? Từ sáng mai tớ ra ruộng.", append(picks, "Thôi"), func(j int) {
				if j >= len(days) {
					end()
					return
				}
				if why := s.Engage(p.ID, sim.Crafts[k].ID, days[j]); why != "" {
					g.Snd.Play("sai")
					g.Say(p, "buon", why, end)
					return
				}
				g.Snd.Play("tien")
				g.Say(p, "cuoi", "Xong! Bảy giờ sáng mai có mặt. Đừng giẫm lên tớ là được.", end)
			})
		})
	})
}
