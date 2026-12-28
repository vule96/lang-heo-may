package bot

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"slices"
	"strings"
)

// boats goes down to the landing when somebody has come from far away: a word or two, a thing to take along, and whatever
// his own way of doing business asks for.
func (f *Farmer) boats() {
	s := f.G.S
	if s.Storm() || s.Clock() > 15*60 || s.Weekday() == 5 { // on Saturday they are at the market
		return
	}
	for _, v := range s.Moored("song") {
		l := s.From(v)
		if v.Met && (v.Sent || v.Odd == "nuoc") || !f.Travel("ben_thuyen", "cau_tau") {
			continue
		}
		f.Hush(nil)
		for range 3 { // a scene comes first, then there is time for business
			was := v.Met
			if !f.Approach(l.Who) {
				break
			}
			f.Press(scene.BOk)
			f.Hush(f.deal(v))
			if !v.Met {
				f.fail("%s says nothing", l.Who)
			}
			if v.Odd == "nuoc" || was && v.Sent {
				break
			}
		}
	}
	if l := s.Moored("nui"); len(l) > 0 && (!l[0].Met || s.Count["ke_no"] > 0 || s.Day%2 == 0) && s.Money > 1500 && f.Travel("nui", "ke_deo") {
		f.Press(scene.BOk)
		if q := f.G.Look(); q.Screen != "talk" && q.Screen != "cut" {
			f.fail("the shelf is empty")
			return
		}
		f.Hush(f.deal(l[0]))
	}
}

// deal chooses for a day of business: every way of theirs once, right answers mostly, and no more than one can pay.
func (f *Farmer) deal(v *sim.Voyage) func([]string) int {
	s := f.G.S
	done := map[string]bool{}
	return func(p []string) int {
		find := func(t string) int {
			return slices.IndexFunc(p, func(q string) bool { return strings.HasPrefix(q, t) })
		}
		var right []string
		if q := s.Riddle(v); q != nil {
			right = append(right, q.Picks[s.Day%5/4])
		}
		if q := s.NextWord(); q != nil {
			right = append(right, q.Picks[s.Day%5/4])
		}
		for _, r := range right {
			if i := slices.Index(p, r); i >= 0 {
				return i
			}
		}
		for _, t := range []string{"Trả ", "Bắt đầu trả giá"} { // an auction
			i := find(t)
			if i < 0 {
				continue
			}
			if s.Money < 4000 || strings.HasPrefix(p[i], "Trả 5") || strings.HasPrefix(p[i], "Trả 6") {
				return len(p) - 1
			}
			return i
		}
		if i := find("Bỏ đủ "); i >= 0 {
			if s.Money > 2500 {
				return i
			}
			return len(p) - 1
		}
		if find("Để bữa khác kể") >= 0 { // the latest story
			return 0
		}
		for _, t := range []string{"Bỏ tiền còn thiếu", "Để lại thứ gì", "Hỏi về cậu thợ", "Dắt ông ấy", "Ra chỗ chú Lưới", "Ngó cây bẹo", "Đấu giá", "Đoán coi", "Đổi hàng", "Xem hàng trên kệ", "Gửi một món", "Nói chuyện chút"} {
			if i := find(t); i >= 0 && !done[t] {
				done[t] = t != "Đoán coi" // as many words as he will teach
				return i
			}
		}
		return len(p) - 1
	}
}
