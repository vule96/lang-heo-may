package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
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
	board := act{"bang_tin", 12, say("Đọc bảng tin"), func(g *Game, _ *play) { g.Tell(g.bulletin(), nil) }}
	spots = map[string][]act{
		"nong_trai": {well,
			{"thung", 14, say("Thùng gửi bán"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagShip)) }},
			{"homthu", 10, say("Xem hộp thư"), func(g *Game, _ *play) { g.letters() }}},
		"xom_tren": {well}, "lang_giua": {well, board}, "xom_nghe": {board},
		"nui":      {{"suoi_nong", 20, say("Ngâm suối nóng"), func(g *Game, _ *play) { g.bathe() }}},
		"den_lang": {{"le", 12, say("Thắp hương"), func(g *Game, _ *play) { g.pray() }}},
		"thu_vien": {{"ke", 12, say("Đọc sách"), func(g *Game, _ *play) { g.readBook() }}},
	}
	home := []act{
		{"giuong", 22, say("Đi ngủ"), func(g *Game, _ *play) {
			g.Ask(nil, "", "Ngủ tới sáng mai chứ?", []string{"Ngủ thôi", "Chưa buồn ngủ"}, func(i int) {
				if i == 0 {
					g.Push(newSleep(g))
				}
			})
		}},
		{"tivi", 10, say("Xem tivi"), func(g *Game, _ *play) { g.telly() }},
		{"ruong", 10, say("Mở rương"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newBag(g, bagChest)) }},
		{"lich", 8, say("Xem lịch"), func(g *Game, _ *play) { g.Snd.Play("mo"); g.Push(newCalendar(g)) }},
	}
	for _, n := range []string{"nha_minh", "nha_minh2", "nha_minh3", "nha_minh4"} {
		spots[n] = home
	}
}

// meet starts a conversation: at a counter in opening hours it offers the goods first.
func (g *Game) meet(a *world.Actor) {
	p := a.P
	a.Face = 100000
	a.Dir = [4]world.Dir{world.Up, world.Down, world.Right, world.Left}[g.W.Me.Dir]
	end := func() { a.Face = 0; a.Dir = g.W.Maps[a.Map].Places[a.Goal.Spot].Dir }
	chat := func() {
		l := g.Words(p)
		if g.S.Greet(p) {
			g.Snd.Play("quen")
		} else if g.S.Birthday(p) && !g.S.Rel(p.ID).Gifted {
			l = data.Line{Text: "Hôm nay sinh nhật {toi} đó! {Ban} có nhớ không?", Mood: "cuoi"}
		}
		g.Say(p, l.Mood, l.Text, end)
	}
	sh := g.DB.Shops[a.Map]
	counter := strings.HasPrefix(a.Goal.Spot, "quay") || a.Goal.Spot == "bep" || a.Goal.Spot == "chay_ban"
	if q := g.DB.Shops[p.ID]; q != nil { // a pedlar carries his shop with him
		sh, counter = q, true
	}
	if sh == nil || len(sh.Groups) == 0 || !g.S.Open(sh) || !counter {
		chat()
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

// gift hands over one thing and shows how it was taken.
func (g *Game) gift(a *world.Actor, slot int) {
	p := a.P
	a.Dir = [4]world.Dir{world.Up, world.Down, world.Right, world.Left}[g.W.Me.Dir]
	a.Face = 100000
	end := func() { a.Face = 0 }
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
	a.Bubble, a.BubT = map[string]string{"thich": "tim", "sinh_nhat": "tim", "ghet": "gian", "qua": "y"}[res], 120
	g.Snd.Play(map[string]string{"thich": "thich", "sinh_nhat": "thich", "ghet": "sai", "qua": "dong_y"}[res])
	say := data.Line{}
	for _, l := range p.Lines {
		if l.Tags[0] == res {
			say = l
		}
	}
	if say.Text == "" {
		key := "*" + res + "_lon"
		if p.Age < 14 {
			key = "*" + res + "_tre"
		} else if p.Age >= 60 {
			key = "*" + res + "_gia"
		}
		say = data.Line{Text: g.pickText(key), Mood: map[string]string{"thich": "cuoi", "sinh_nhat": "cuoi", "ghet": "buon"}[res]}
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
}

func (g *Game) faint() {
	g.Snd.Play("ngat")
	g.Fade(func() {
		had := g.S.Money
		g.S.Sleep(true)
		g.W.Morning()
		t := "Tỉnh rồi à? Người ta khiêng cậu tới lúc nửa đêm đấy. Làm gì thì làm, thấy mệt là phải về."
		if g.S.Storm() { // nobody can walk home today
			g.W.Place(g.home(), "giuong")
			t = "Tỉnh rồi à? Tôi đưa cậu về nhà trước khi bão tới. Hôm nay nằm yên đấy, tôi chạy về phòng khám đây."
		} else {
			g.W.Place("phong_kham", "giuong")
		}
		g.save()
		if n := had - g.S.Money; n > 0 {
			t += fmt.Sprintf(" Tiền thuốc hết %s xu.", Xu(n))
		}
		g.Say(g.DB.People["thien"], "buon", t, nil)
	})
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
	return ""
}

func (g *Game) bulletin() string {
	s := g.S
	var o []string
	for d := 0; d < 4 && len(o) < 3; d++ {
		for _, e := range g.events(s.Day + d) {
			when := [4]string{"Hôm nay", "Ngày mai", "Ngày kia", "Ba hôm nữa"}[d]
			o = append(o, when+": "+e.Name+".")
		}
	}
	if len(o) == 0 {
		return "Bảng tin làng: mấy hôm tới không có gì đặc biệt. Ai nhặt được chìa khóa kho thóc xin gửi lại ông Thuận."
	}
	return "Bảng tin làng.\n" + strings.Join(o, "\n")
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
			g.W.Morning()
			g.Note("Khỏe hẳn: thể lực +50, bớt mệt.", g.A.S("u/n_nong"))
		})
	})
}

func (g *Game) pray() {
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
			l := g.DB.Texts["*bep"]
			g.Tell("Vào bếp cùng cô Tám: "+l[s.Day/7%len(l)].Text, again)
		case 3:
			l := g.DB.Texts["*tin"]
			g.Tell("Tin trong làng: "+l[(s.Day*5+3)%len(l)].Text, again)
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

// day is something written in the calendar.
type day struct {
	Name, Icon string
	Who        *data.Person
}

// events of an absolute day: festivals and birthdays.
func (g *Game) events(d int) []day {
	se, n := d/sim.DaysInSeason%4, d%sim.DaysInSeason+1
	var o []day
	for _, f := range g.DB.Texts["*le_hoi"] { // tags: season day icon
		if heartTag(f.Tags[0]) == se && heartTag(f.Tags[1]) == n {
			o = append(o, day{f.Text, f.Tags[2], nil})
		}
	}
	for _, p := range g.DB.Folk {
		if p.Birth[0] == se && p.Birth[1] == n && g.S.Rel(p.ID).Met {
			o = append(o, day{"Sinh nhật " + p.Name, "u/qua", p})
		}
	}
	return o
}

var _ = gfx.Left
