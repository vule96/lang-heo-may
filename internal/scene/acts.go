package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
	"strings"
)

// act is something to do at a named spot. text returns "" when it makes no sense now.
type act struct {
	at    string
	reach float64
	text  func(g *Game) string
	do    func(g *Game, p *play)
}

func say(s string) func(*Game) string { return func(*Game) string { return s } }

var spots map[string][]act

func init() {
	well := act{"gieng", 14, func(g *Game) string {
		if g.S.Has("binh_tuoi") > 0 && g.S.Water < g.S.CanSize() {
			return "Múc nước"
		}
		return ""
	}, func(g *Game, p *play) { p.fillCan(g) }}
	board := act{"bang_tin", 12, say("Đọc bảng tin"), func(g *Game, _ *play) { g.Snd.Play("giay"); g.Push(&notices{}) }}
	works := func(at, id, text string) act { // where the village can build something together
		return act{at, 22, func(g *Game) string {
			for _, p := range g.S.Works() {
				if p.ID == id && !g.S.Stands(id) {
					return text
				}
			}
			return ""
		}, func(g *Game, _ *play) { g.civic(id) }}
	}
	spots = map[string][]act{
		"nong_trai": {well,
			{"thung", 14, say("Thùng gửi bán"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagShip)) }},
			{"homthu", 10, say("Xem hộp thư"), func(g *Game, _ *play) { g.letters() }},
			{"ao", 14, func(g *Game) string {
				if st := g.S.Bag[g.walker().slot]; st.ID == "can_cau" {
					return "" // the rod knows better
				}
				return "Xem ao cá"
			}, func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(&pond{}) }}},
		"nha_kinh": {well},
		"nha_chai": {{"ky_luc", 12, say("Xem kỷ lục cá"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(&records{}) }}},
		"mo_thac":  {{"xuong", 14, say("Xuống hầm"), func(g *Game, _ *play) { g.shaft("mo_thac") }}},
		"mo_ho":    {{"xuong", 14, say("Xuống hầm"), func(g *Game, _ *play) { g.shaft("mo_ho") }}},
		"xom_tren": {well},
		"lang_giua": {well, board, {"bia", 16, func(g *Game) string { return map[bool]string{true: "Đọc bia"}[g.S.Count["ghep_bia"] > 0] }, func(g *Game, _ *play) { g.legend() }}, {"bia_lang", 14, func(g *Game) string { return map[bool]string{true: "Đọc bia"}[!g.S.Mounted(1)] }, func(g *Game, _ *play) { g.Snd.Play("bong"); g.Tell(g.pickText("*bia_lang"), nil) }},
			works("nha_khach", "dinh", "Góp sửa đình"), works("bai_cho", "cho", "Góp dựng chợ"), {"sap_minh", 20, func(g *Game) string { return map[bool]string{true: "Bày hàng ra bán"}[g.W.Market() || g.S.Late()] }, func(g *Game, _ *play) { g.market() }}},
		"xom_nghe": {board, works("cau_gay", "cau", "Góp dựng cầu")},
		"ben_thuyen": {works("ra_dao", "ben", "Góp làm bến"), {"ra_dao", 18, func(g *Game) string { return map[bool]string{true: "Ra Đảo Dừa"}[g.S.Stands("ben")] }, func(g *Game, _ *play) { g.ferry("dao_dua", "ben") }}, {"bai_dua", 24, func(g *Game) string {
			return map[bool]string{true: "Hái một trái dưa cát"}[g.W.Vines() == 2 && g.S.Count["hai_dua"] != g.S.Day+1]
		}, func(g *Game, _ *play) { g.melon() }}},
		"dao_dua": {{"ben", 18, say("Về làng"), func(g *Game, _ *play) { g.ferry("ben_thuyen", "ra_dao") }}},
		"rung": {{"suoi", 14, func(g *Game) string {
			if st := g.S.Bag[g.walker().slot]; st.ID == "can_cau" || st.ID == "binh_tuoi" {
				return ""
			} else if st.N > 0 && !g.itemOf(st).Gear() {
				return "Thả xuống suối"
			}
			return "Ngắm suối"
		}, func(g *Game, p *play) { g.spring(p) }}},
		"nui": {{"suoi_nong", 20, say("Ngâm suối nóng"), func(g *Game, _ *play) { g.bathe() }}, {"ke_deo", 14, func(g *Game) string {
			return map[bool]string{true: "Xem cái kệ bên đường"}[len(g.S.Moored("nui")) > 0]
		}, func(g *Game, _ *play) { g.shelf() }}},
		"den_lang": {{"le", 12, say("Thắp hương"), func(g *Game, _ *play) { g.pray() }}},
		"thu_vien": {{"ke", 12, say("Đọc sách"), func(g *Game, _ *play) { g.readBook() }}},
	}
	for _, house := range []string{"chuong_ga", "chuong_bo", "chuong_ngua"} {
		spots[house] = barnSpots(house)
		spots[house+"2"] = spots[house]
	}
	atGate := ring("chuong_bo")
	atGate.at = "chuong3"
	spots["nong_trai"] = append(spots["nong_trai"], ring("chuong_ga"), ring("chuong_bo"), atGate)
	home := []act{
		{"giuong", 22, say("Đi ngủ"), func(g *Game, _ *play) {
			ask := "Ngủ tới sáng mai chứ?"
			if g.S.Tonight() && g.S.Clock() >= 18*60 {
				ask = g.pickText("*ganh_xa") + " " + ask
			}
			g.Ask(nil, "", ask, []string{"Ngủ thôi", "Chưa buồn ngủ"}, func(i int) {
				if i == 0 {
					g.Push(turnIn(g))
				}
			})
		}},
		{"tivi", 10, say("Xem tivi"), func(g *Game, _ *play) { g.telly() }},
		{"ruong", 10, say("Mở rương"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagChest)) }},
		{"lich", 8, say("Xem lịch"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newCalendar(g)) }},
		{"bep", 10, say("Nấu ăn"), func(g *Game, _ *play) { cookbook(g) }},
		{"tu_lanh", 10, say("Mở tủ lạnh"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagFridge)) }},
		{"noi", 16, func(g *Game) string {
			if k := g.S.Baby(); k != nil && g.S.Growth(k) == sim.Cradle {
				return "Ru con"
			}
			return ""
		}, func(g *Game, _ *play) { g.lull() }},
	}
	for _, n := range []string{"nha_minh", "nha_minh2", "nha_minh3", "nha_minh4"} {
		spots[n] = home
	}
	for _, n := range []string{"nghi_nui", "nghi_bien", "nghi_che"} { // a lodge has a bed, the chest and a stove
		spots[n] = []act{home[0], home[2], home[4]}
	}
}

// walker is the village scene at the bottom of the stack.
func (g *Game) walker() *play { return g.stack[0].(*play) }

// meet starts a conversation: at a counter in opening hours it offers the goods first.
func (g *Game) meet(a *world.Actor) {
	p := a.P
	a.Face = 100000
	a.Dir = [4]world.Dir{world.Up, world.Down, world.Right, world.Left}[g.W.Me.Dir]
	end := func() {
		a.Face = 0
		if a.Hand == nil && !a.Go {
			a.Dir = g.W.Maps[a.Map].Places[a.Goal.Spot].Dir
		}
	}
	then := func(n int) func() { return func() { g.asked = n; g.meet(a); g.asked = 0 } }
	w := g.S.Wife
	switch {
	case p.Kind == "con":
		g.playing(a, end)
		return
	case w != nil && w.ID == p.ID && w.Gone > 0:
		g.S.Greet(p)
		g.CutWith("xin_loi", map[string]string{"em": p.ID}, func() { end(); g.Fade(g.W.Shift) })
		return
	case g.settle(a, end):
		return
	case g.feasting(a, end):
		return
	case w != nil && w.ID == p.ID && !strings.HasPrefix(a.Goal.Spot, "quay"):
		g.homely(p, end)
		return
	case p.Tiny():
		g.tiny(a, end)
		return
	case g.asked < 1 && g.plea(p, then(1)):
		return
	case g.asked < 2 && g.hiring(p, then(2), end):
		return
	}
	chat := func() {
		if k := "thay_xanh:" + p.ID; g.worn() == spent && g.S.Count[k] != g.S.Day+1 { // anybody can see it
			g.S.Count[k] = g.S.Day + 1
			g.S.Greet(p)
			g.Say(p, "ngac", g.pickText("*xanh_mat_"+ageOf(p)), end)
			return
		}
		if g.present(p, end) || p.ID == "thong" && g.keeper(p, end) || g.lesson(p, end) {
			return
		}
		l := g.Words(p)
		if g.S.Greet(p) {
			g.Snd.Play("quen")
		} else if g.S.Birthday(p) && !g.S.Rel(p.ID).Gifted {
			l = data.Line{Text: "Hôm nay sinh nhật {toi} đó! {Ban} có nhớ không?", Mood: "cuoi"}
		}
		g.Say(p, l.Mood, l.Text, func() { g.invite(p, func() { end(); g.blush(p) }) })
	}
	sh := g.DB.Shops[a.Map]
	counter := strings.HasPrefix(a.Goal.Spot, "quay") || a.Goal.Spot == "bep" || a.Goal.Spot == "chay_ban"
	if q := g.DB.Shops[p.ID]; q != nil && (p.Guest || strings.HasPrefix(a.Goal.Spot, "sap")) { // a pedlar carries his shop with him, a neighbour has a stand at the market
		sh, counter = q, true
	}
	if g.ashore(a, end) || g.standing(a, end) || g.nursery(p, end) || p.ID == "thong" && g.second(p, chat, end) {
		return
	}
	if sh == nil || !g.S.Open(sh) || !counter || len(sh.Hello) == 0 {
		chat()
		return
	}
	if f := trades[sh.ID]; f != nil {
		f(g, p, sh.Hello[(g.S.Day+g.S.Count["talk"])%len(sh.Hello)], chat, end)
		return
	}
	hi := sh.Hello[(g.S.Day+g.S.Count["talk"])%len(sh.Hello)]
	if se := g.S.Season(); se > 0 && len(sh.Season) >= se && g.S.Day%3 == 0 {
		hi = sh.Season[se-1]
	}
	g.Ask(p, "", hi, []string{"Cho xem hàng", "Nói chuyện chút", "Để sau"}, func(i int) {
		switch i {
		case 0:
			g.S.Greet(p)
			g.Snd.Play("mo")
			g.Push(newShop(g, sh, p, end))
		case 1:
			chat()
		default:
			end()
		}
	})
}

var (
	forge   = []benchTab{{name: "Nâng dụng cụ", list: smith, foot: fetched, shelf: []string{"bua", "than_da", "quang_dong", "riu", "quang_bac", "liem", "quang_vang"}}, {name: "Trang sức", list: jewels}, {name: "Máy trong chuồng", list: machines, foot: fetched}}
	joinery = []benchTab{{name: "Xây dựng", list: builds, foot: fetched, shelf: []string{"go", "riu", "rao", "bua", "go", "rao_tre"}}, {name: "Nội thất", list: pieces}, {name: "Sơn nhà", list: coats}, {name: "Đồ dùng", list: goods("ruong_lim", "tu_lanh_lon", "kho_do")}}
)

// trades are the counters where things are made to order.
var trades = map[string]func(g *Game, p *data.Person, hi string, chat, end func()){
	"lo_ren": func(g *Game, p *data.Person, hi string, chat, end func()) {
		if i, ok := g.S.Fetch(); ok { // a finished tool comes before everything else
			g.S.Greet(p)
			g.Snd.Play("vang")
			w := g.walker()
			w.lift, w.liftT = g.A.Item(i), 200
			g.Feel("vui", 200)
			word := i.Name + " của {ban} đây. Nhấc thử coi, vừa tay không?"
			if g.S.Count["nang_do"] == 1 {
				word = i.Name + " của {ban} đây. Đồ này khác đồ cũ: giữ " + g.keyName(BOk) + " một lúc rồi hãy thả, một nhát làm được mấy ô liền."
			}
			g.Say(p, "cuoi", word, end)
			return
		}
		g.Ask(p, "", hi, []string{"Nâng dụng cụ", "Làm trang sức", "Đặt máy chế biến", "Nói chuyện chút", "Để sau"}, func(i int) {
			switch i {
			case 0, 1, 2:
				g.S.Greet(p)
				g.Push(newBench(g, p, hi, end, i, forge...))
			case 3:
				chat()
			default:
				end()
			}
		})
	},
	"xuong_moc": func(g *Game, p *data.Person, hi string, chat, end func()) {
		g.Ask(p, "", hi, []string{"Bàn việc xây dựng", "Xem nội thất", "Nói chuyện chút", "Để sau"}, func(i int) {
			switch i {
			case 0, 1:
				g.S.Greet(p)
				g.Push(newBench(g, p, hi, end, i, joinery...))
			case 2:
				chat()
			default:
				end()
			}
		})
	},
}

// present is a thing somebody has kept for the newcomer and hands over once.
func (g *Game) present(p *data.Person, end func()) bool {
	q, ok := map[string]struct{ item, words string }{
		"ong_chai": {"can_cau", "{Ban} là cháu ông Lành phải không? Cần này ông Lành gửi {toi} giữ từ hồi còn khỏe. Giờ trả lại đúng chủ. Đứng quay mặt ra nước, giữ nút cho lâu thì quăng xa."},
	}[p.ID]
	if !ok || g.S.Count["qua:"+q.item] > 0 {
		return false
	}
	if g.S.Room(q.item, 0) == 0 {
		g.Say(p, "", "{Toi} có món này để dành cho {ban}, mà túi {ban} đầy quá. Dọn bớt rồi quay lại nhé.", end)
		return true
	}
	g.S.Count["qua:"+q.item] = 1
	g.S.Add(q.item, 1, 0)
	if q.item == "can_cau" {
		g.S.Tools["can_cau"] = 0
	}
	g.S.Greet(p)
	g.Say(p, "cuoi", q.words, func() {
		i := g.S.Item(q.item)
		w := g.walker()
		w.lift, w.liftT = g.A.Item(i), 90
		g.Snd.Play("vang")
		g.Note("Nhận được "+data.Lower(i.Name)+"!", g.A.Item(i))
		end()
	})
	return true
}

// lesson: whoever likes the player well enough teaches him a dish, one a day.
func (g *Game) lesson(p *data.Person, end func()) bool {
	d := g.S.Lesson(p)
	if d == nil || g.S.Count["hoc"] == g.S.Day+1 {
		return false
	}
	g.S.Count["hoc"] = g.S.Day + 1
	g.S.Learn(d.ID)
	g.S.Greet(p)
	i := g.DB.Items[d.ID]
	word := fmt.Sprintf(g.pickText("*day_nau"), data.Lower(d.Name))
	g.Say(p, "cuoi", word, func() {
		g.Snd.Play("quen")
		g.Note("Học được món "+data.Lower(d.Name)+"!", g.A.Item(i))
		end()
	})
	return true
}

// gift hands over one thing and shows how it was taken.
func (g *Game) gift(a *world.Actor, slot int) {
	p := a.P
	a.Dir = [4]world.Dir{world.Up, world.Down, world.Right, world.Left}[g.W.Me.Dir]
	a.Face = 100000
	end := func() { a.Face = 0 }
	switch g.S.Bag[slot].ID {
	case "coi_trau":
		g.propose(p, end)
		return
	case "goi_do":
		if !g.settle(a, end) {
			g.Say(p, "", "Gói này có đề tên {toi} đâu. {Ban} đưa đúng người đi.", end)
		}
		return
	}
	if g.S.Rel(p.ID).Gifted {
		g.Say(p, "", "Hôm nay {ban} cho {toi} rồi mà. Để dành đi.", end)
		return
	}
	first := !g.S.Rel(p.ID).Met
	g.S.Rel(p.ID).Met = true
	if first {
		g.S.Count["met"]++
	}
	id := g.S.Bag[slot].ID
	res := g.S.Gift(p, slot)
	for _, l := range p.Likes {
		if l == id {
			g.S.Count["thich:"+p.ID+":"+id] = 1
		}
	}
	if slices.Contains(p.Hates, id) { // the book warns of it from now on
		g.S.Count["ghet:"+p.ID+":"+id] = 1
	}
	a.Bubble, a.BubT = map[string]string{"thich": "tim", "sinh_nhat": "tim", "ghet": "gian", "qua": "cham"}[res], 120
	g.Snd.Play(map[string]string{"thich": "thich", "sinh_nhat": "thich", "ghet": "sai", "qua": "dong_y"}[res])
	g.Feel(map[string]string{"thich": "vui", "sinh_nhat": "vui", "ghet": "buon"}[res], 110)
	feels(a, map[string]string{"thich": "vui", "sinh_nhat": "vui", "ghet": "gian"}[res], map[string]int{"ghet": 1800}[res]+300)
	say, now := data.Line{}, g.tags()
	now["vo"] = g.S.AtHome() && g.S.Wife.ID == p.ID
	for _, l := range p.Lines { // the most particular answer that fits
		if l.Tags[0] == res && len(l.Tags) >= len(say.Tags) && !slices.ContainsFunc(l.Tags[1:], func(t string) bool { return !now[t] }) {
			say = l
		}
	}
	if say.Text == "" {
		say = data.Line{Text: g.pickText("*" + res + "_" + ageOf(p)), Mood: map[string]string{"thich": "cuoi", "sinh_nhat": "cuoi", "ghet": "buon"}[res]}
	}
	if res == "qua" && !now["vo"] { // polite: only what they really like makes them beam. A wife is glad of anything
		say.Mood = ""
	}
	g.Say(p, say.Mood, say.Text, end)
}

// pickText takes one of a group of free texts, a different one each time.
func (g *Game) pickText(key string) string {
	l := g.DB.Texts[key]
	if len(l) == 0 {
		return "..."
	}
	g.S.Count["txt:"+key]++
	return l[(g.S.Count["txt:"+key]+g.S.Day)%len(l)].Text
}

// cart is Bưởi's round at five o'clock.
func (g *Game) cart() {
	if n := g.S.Ship(); n > 0 {
		g.Snd.Play("tien")
		g.Note(fmt.Sprintf("Bưởi lấy hàng rồi: +%s xu", Xu(n)), g.A.S("i/xu"))
	}
	g.herald(g.S.Day+1, "Mai")
}

// herald says that a feast is near, when it begins and where.
func (g *Game) herald(day int, when string) {
	if f := g.S.FeastOn(day); f != nil {
		g.Note(fmt.Sprintf("%s: %s, từ %s ở %s", when, feastName(f), hourText(f.From), data.Lower(g.W.Maps[f.Map].Name)), g.A.S(f.Icon))
	}
}

func (g *Game) save() {
	if err := g.S.Save(g.Dir, g.Slot); err != nil {
		g.Tell("Không lưu được game: "+err.Error(), nil)
	}
}

// task is the one line that leads through the first days.
func (g *Game) task() string {
	c := g.S.Count
	if c["mo_dau"] == 0 || c["bo_chi_dan"] > 0 {
		return ""
	}
	for _, t := range []struct {
		key  string
		need int
		text string
	}{{"till", 9, "Chọn cuốc, xới 9 ô đất"}, {"sow", 9, "Gieo gói hạt vào giữa đất cuốc"}, {"water", 9, "Múc nước ở giếng rồi tưới 9 ô"}, {"met", 12, "Vào làng làm quen thêm người"}, {"nights", 1, "Tối về giường ngủ"}, {"buy", 1, "Ghé tạp hóa bà Đong mua hạt"}, {"ship:cu_cai", 1, "Củ cải chín thì hái, bỏ vào thùng"}} {
		if n := c[t.key]; n < t.need {
			if t.need > 1 {
				return fmt.Sprintf("%s (%d/%d)", t.text, n, t.need)
			}
			return t.text
		}
	}
	return g.firstCare()
}

// firstCare leads through the first day with an animal in the same way.
func (g *Game) firstCare() string {
	s := g.S
	for _, house := range []string{"chuong_ga", "chuong_bo"} {
		if len(s.Herd(house)) == 0 {
			continue
		}
		name := map[string]string{"chuong_ga": "chuồng gà", "chuong_bo": "chuồng bò"}[house]
		switch {
		case s.Count["do:"+house] == 0:
			return "Vào " + name + ", đổ thức ăn vào máng"
		case s.Count["vuot"] == 0:
			return "Vuốt con vật một cái cho nó quen"
		}
	}
	return ""
}

// ferry is the boat between the quay and the island.
func (g *Game) ferry(to, spot string) {
	late, how := g.S.Clock() < 6*60 || g.S.Clock() >= 21*60 && to == "dao_dua", "Đò máy chạy hai mươi phút."
	if g.S.Reached("xeo_dua") >= 6 && !g.S.Storm() && (late || g.S.Wet()) { // his own little boat asks nobody
		late, how = false, "Tự chèo xuồng con, hai mươi phút."
	} else if g.S.Wet() && to == "dao_dua" {
		g.Tell("Mưa mù mặt biển, đò không ra đảo hôm nay.", nil)
		return
	}
	if late {
		g.Tell("Tối rồi, ông Chài neo đò. Sáng mai sáu giờ có chuyến.", nil)
		return
	}
	g.W.Dismount()
	g.Snd.Play("vung_nuoc")
	g.Fade(func() {
		was := g.S.Clock()
		g.S.Tick(20)
		if was < sim.Collect && g.S.Clock() >= sim.Collect {
			g.cart()
		}
		g.W.Shift()
		g.W.Place(to, spot)
		g.Note(how, g.A.S("u/n_thuyen"))
	})
}

// mail is the next letter not read yet; its tag is the day it comes.
func (g *Game) mail() *data.Line {
	for i, l := range g.DB.Texts["*thu"] {
		if n := heartTag(l.Tags[0]); n >= 0 && g.S.Day >= n && g.S.Count["thu:"+l.Tags[0]] == 0 {
			return &g.DB.Texts["*thu"][i]
		}
	}
	return nil
}

func (g *Game) letters() {
	if l := g.mail(); l != nil {
		g.S.Count["thu:"+l.Tags[0]] = 1
		g.Snd.Play("giay")
		g.Tell(l.Text, func() { g.letters() })
		return
	}
	if g.T-g.lastTalk > 4 {
		g.Tell("Hộp thư trống không.", nil)
	}
}

func (g *Game) bathe() {
	if g.S.Clock() > 23*60 {
		g.Tell("Khuya quá rồi, ngâm nữa là ngủ quên dưới nước.", nil)
		return
	}
	g.Ask(nil, "", "Nước nóng bốc khói nghi ngút. Ngâm một tiếng cho giãn gân cốt?", []string{"Ngâm chứ", "Thôi, còn việc"}, func(i int) {
		if i != 0 {
			return
		}
		g.Snd.Play("muc_nuoc")
		g.Fade(func() {
			was := g.S.Clock()
			g.S.Tick(60)
			if was < sim.Collect && g.S.Clock() >= sim.Collect {
				g.cart()
			}
			g.S.Heal(50, -20)
			g.W.Shift()
			g.Note("Khỏe hẳn: thể lực +50, bớt mệt.", g.A.S("u/n_nong"))
		})
	})
}

func (g *Game) pray() {
	if t, missing := g.S.Bless(); t != "" {
		i := g.S.Item(t)
		if missing > 0 {
			g.Snd.Play("nguyen")
			g.Tell(fmt.Sprintf("%s rung lên bần bật trước bàn thờ. Nó còn đòi thêm %d nhát nữa mới chịu buông.", i.Name, missing), nil)
			return
		}
		g.Snd.Play("vang")
		w := g.walker()
		w.lift, w.liftT = g.A.Item(i), 200
		g.Tell("Khói hương quấn quanh, lớp han đen bong ra từng mảng. Bên dưới là "+data.Lower(i.Name)+", sáng như trăng rằm, nhẹ như không.", nil)
		return
	}
	if g.S.Count["le"] == g.S.Day+1 {
		g.Tell("Nén hương lúc nãy còn chưa tàn.", nil)
		return
	}
	g.S.Count["le"] = g.S.Day + 1
	g.S.Count["le_tong"]++
	g.Snd.Play("chuong")
	g.Tell(g.pickText("*le"), nil)
}

func (g *Game) readBook() {
	g.Snd.Play("giay")
	g.Tell(g.pickText("*sach"), nil)
}

// telly has five channels.
func (g *Game) telly() {
	s := g.S
	g.Snd.Play("bat_tivi")
	g.Ask(nil, "", "Tivi nhà ông nội vẫn bắt được năm đài.", []string{"Thời tiết ngày mai", "Mẹo nhà nông", "Vào bếp", "Tin trong làng", "Phim dài tập", "Tắt"}, func(i int) {
		again := func() { g.telly() }
		switch i {
		case 0:
			s.Count["xem_tv"] = s.Day + 1
			g.Tell(map[string]string{"nang": "Dự báo thời tiết: ngày mai trời nắng, gió nhẹ. Bà con nhớ tưới ruộng.", "mua": "Dự báo thời tiết: ngày mai có mưa cả ngày. Ruộng khỏi phải tưới.", "bao": "Tin bão khẩn cấp! Ngày mai bão vào làng Heo May. Bà con ở yên trong nhà.", "tuyet": "Dự báo thời tiết: ngày mai có tuyết. Ra đường nhớ mặc ấm.", "bao_tuyet": "Tin khẩn cấp! Ngày mai bão tuyết lớn. Bà con ở yên trong nhà, đóng kín cửa chuồng."}[s.Tomorrow], again)
		case 1:
			l := g.DB.Texts["*meo_"+data.SeasonID[s.Season()]]
			g.Tell("Mẹo nhà nông: "+l[s.Day%len(l)].Text, again)
		case 2:
			d := s.TVDish()
			t := g.DB.Items[d.ID].Desc
			l := g.DB.Texts["*bep"]
			if s.Knows(d.ID) {
				g.Tell("Vào bếp cùng cô Tám: "+l[s.Day%len(l)].Text, again)
				return
			}
			s.Learn(d.ID)
			g.Tell("Vào bếp cùng cô Tám. Hôm nay làm món "+data.Lower(d.Name)+". "+t, func() {
				g.Snd.Play("quen")
				g.Note("Chép được món "+data.Lower(d.Name)+"!", g.A.Item(g.DB.Items[d.ID]))
				again()
			})
		case 3:
			g.Tell("Tin trong làng: "+g.bulletin(), again)
		case 4:
			l := g.DB.Texts["*phim"]
			if s.Count["xem_phim"] == s.Day+1 {
				g.Tell("Tập mới mai mới chiếu.", again)
				return
			}
			s.Count["xem_phim"] = s.Day + 1
			t := l[s.TV%len(l)].Text
			s.TV++
			g.Tell("“Chuyến đò cuối mùa”, tập "+fmt.Sprint((s.TV-1)%len(l)+1)+". "+t, again)
		}
	})
}

// bulletin is the village news on the television: a feast that is near, what has happened lately, or nothing much.
func (g *Game) bulletin() string {
	s := g.S
	for d := range 3 {
		if f := s.FeastOn(s.Day + d); f != nil && (d > 0 || s.Clock() < f.To) {
			return data.Lower(f.News)
		}
	}
	if t := g.boatNews(); t != "" && s.Day%2 == 0 {
		return t
	}
	now := g.tags()
	var fresh, old []string
	for _, l := range g.DB.Texts["*tin"] {
		if t := l.Tags[0]; now[t] {
			fresh = append(fresh, l.Text)
		} else if t == "0" {
			old = append(old, l.Text)
		}
	}
	if len(fresh) > 0 {
		return fresh[s.Day%len(fresh)]
	}
	return old[(s.Day*5+3)%len(old)]
}

// day is something written in the calendar.
type day struct {
	Name, Icon string
	Who        *data.Person
}

// events of an absolute day: festivals and birthdays.
func (g *Game) events(d int) []day {
	se, n := d/sim.DaysInSeason%4, d%sim.DaysInSeason+1
	var o []day
	if f := g.S.FeastOn(d); f != nil {
		o = append(o, day{feastName(f), f.Icon, nil})
	}
	for _, p := range g.DB.Folk {
		if p.Birth[0] == se && p.Birth[1] == n && g.S.Rel(p.ID).Met {
			o = append(o, day{"Sinh nhật " + p.Name, "u/qua", p})
		}
	}
	for i := range g.S.Kids {
		if p := g.S.KidPerson(i); p.Birth[0] == se && p.Birth[1] == n {
			o = append(o, day{"Sinh nhật " + p.Name, "u/qua", nil})
		}
	}
	for _, c := range g.DB.Couples {
		if g.S.Count["hen:"+c.Girl] == d && d > 0 {
			o = append(o, day{"Đám cưới " + g.DB.People[c.Man].Name + " và " + g.DB.People[c.Girl].Name, "u/tim", nil})
		}
	}
	if g.S.Fiancee != "" && g.S.WedDay == d {
		o = append(o, day{"Ngày cưới của mình", "u/tim", nil})
	}
	if w := g.S.Wife; w != nil && d > w.Day && (d-w.Day)%sim.YearDays == 0 {
		o = append(o, day{fmt.Sprintf("Kỷ niệm %d năm cưới", (d-w.Day)/sim.YearDays), "u/tim", nil})
	}
	return o
}

var _ = gfx.Left
