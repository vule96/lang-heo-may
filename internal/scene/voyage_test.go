package scene

import (
	"heomay/internal/data"
	"heomay/internal/sim"
	"slices"
	"strings"
	"testing"
)

// quay is a farm of the second year with its landing built, and somebody's boat lying there.
func quay(g *Game, day int, lands ...string) *sim.State {
	s := sim.New(g.DB, "Vũ", "Heo May", 5)
	s.Day, s.Money = day, 20000
	s.Count["mo_dau"], s.Count["nha"] = 1, 3
	for _, id := range []string{"cau", "dinh", "ben"} {
		s.Count["lang:"+id] = 1
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = g.DB.Land(p.ID) == nil
	}
	for i := range s.Bag {
		s.Bag[i] = sim.Stack{}
	}
	for _, id := range []string{"cu_cai", "banh_ran", "gung", "cuc_hoa_mi", "nam_huong", "quang_vang"} {
		s.Add(id, 6, 0)
	}
	s.Weather, s.Min = "nang", 600
	for _, l := range lands {
		s.SetBoat(l, "", "")
	}
	g.Farm(s)
	g.Reset(newPlay())
	g.W.Place("ben_thuyen", "cau_tau")
	return s
}

// chat plays on until one can walk about again. pick chooses an answer by its text; a chooser is answered with its first
// thing, a shop is left. The words that have been said come back.
func chat(t *testing.T, g *Game, pick func([]string) int) (said []string) {
	t.Helper()
	var last, asked Scene
	want := 0
	for n := 0; n < 90000; n++ {
		q := g.Look()
		if q.Screen == "play" && !g.Busy() && n > 3 {
			return said
		}
		if tk, ok := g.Top().(*talk); ok && last != Scene(tk) {
			last = tk
			for _, page := range tk.pages {
				said = append(said, strings.Join(page, " "))
				if strings.ContainsAny(strings.Join(page, ""), "{}%") {
					t.Fatalf("a gap in the words: %s", page)
				}
			}
			for _, l := range tk.picks {
				if w := g.A.F.Width(g.Fill(tk.who, l)); w > 560 {
					t.Errorf("an answer %d wide: %s", w, l)
				}
			}
		}
		in := Input{}
		switch {
		case n%2 == 0:
		case q.Screen == "shop":
			in.Held = BBack
		case len(q.Picks) > 0 && q.Ready && q.Screen == "talk":
			if g.Top() != asked { // every question is answered once
				asked, want = g.Top(), pick(q.Picks)
			}
			switch {
			case want < 0 || want >= len(q.Picks):
				t.Fatalf("nobody can choose that: %v", q.Picks)
			case q.Cur < want:
				in.Held = BDown
			case q.Cur > want:
				in.Held = BUp
			default:
				in.Held = BOk
			}
		default:
			in.Held = BOk
		}
		g.Update(in)
		if n%150 == 0 {
			g.Draw()
		}
	}
	t.Fatalf("this does not end: %+v", g.Look())
	return nil
}

// wants builds a pick: the first of these answers that is offered, else the last answer.
func wants(l ...string) func([]string) int {
	return func(p []string) int {
		for _, w := range l {
			if i := slices.IndexFunc(p, func(s string) bool { return strings.HasPrefix(s, w) }); i >= 0 {
				return i
			}
		}
		return len(p) - 1
	}
}

// speak begins the talk with somebody who has come.
func speak(t *testing.T, g *Game, id string, pick func([]string) int) []string {
	t.Helper()
	a := g.W.ByID[id]
	if !strings.HasPrefix(a.Goal.Spot, "ghe_la") {
		t.Fatalf("%s is not at the landing but at %+v", id, a.Goal)
	}
	if pl := g.W.Maps["ben_thuyen"].Places[a.Goal.Spot]; a.X != pl.X || a.Y != pl.Y {
		t.Fatalf("%s stands at %v,%v", id, a.X, a.Y)
	}
	g.W.Me.X, g.W.Me.Y = a.X+26, a.Y
	g.meet(a)
	g.Update(Input{})
	return chat(t, g, pick)
}

// again brings the same boat back some days later.
func again(g *Game, days int, lands ...string) {
	s := g.S
	var morn []string
	for n := 0; n < days || s.Wet() || s.Feast() != nil && s.Feast().Map == "ben_thuyen" || s.Weekday() == 5; n++ {
		s.Stam, s.Tired = s.StamMax, 0
		s.Boats = nil
		s.Morn = nil
		s.Sleep(false)
		s.Boats = nil
		morn = append(morn, s.Morn...)
	}
	s.Morn = morn
	s.Weather, s.Min = "nang", 600
	for _, l := range lands {
		s.SetBoat(l, "", "")
	}
	g.W.Shift()
	g.W.Morning()
	g.W.Place("ben_thuyen", "cau_tau")
}

// letters opens what the morning has brought.
func post(t *testing.T, g *Game, pick func([]string) int) []string {
	t.Helper()
	l := slices.DeleteFunc(slices.Clone(g.S.Morn), func(w string) bool { return !strings.HasPrefix(w, "hoi_am:") })
	g.S.Morn = nil
	if len(l) == 0 {
		return nil
	}
	g.daybreak(l)
	return chat(t, g, pick)
}

// Whoever comes for the first time is met with a scene, does business in his own way the next time, and takes something along.
func TestTraders(t *testing.T) {
	g := load(t)
	for _, l := range g.DB.Lands {
		if l.Way != "song" {
			continue
		}
		s := quay(g, 40)
		if l.ID == "xeo_dua" {
			s.SetBoat(l.ID, "nuoc", "")
			g.W.Morning()
		} else {
			s.SetBoat(l.ID, "", "")
			g.W.Morning()
		}
		if said := speak(t, g, l.Who, wants()); len(said) < 4 || !s.Seen(l.Acts[0].Text) || !s.Rel(l.Who).Met {
			t.Fatalf("%s: the first meeting: %q", l.ID, said)
		}
		for i, odd := range []string{"", "tre", "ket", "nham", "hai"} {
			again(g, 20)
			load := ""
			if odd == "nham" {
				load = map[bool]string{true: "pho_den", false: "cu_lao"}[l.ID == "cu_lao"]
			}
			v := s.SetBoat(l.ID, odd, load)
			v.Tale = true // his story is told in another test
			g.W.Morning()
			money, bag := s.Money, s.Has("cu_cai")
			offer := []string{"Cho xem hàng", "Đổi hàng", "Nói chuyện"}[i%3]
			var menus [][]string
			said := speak(t, g, l.Who, func(p []string) int {
				if menus = append(menus, p); len(menus) > 1 {
					return len(p) - 1
				}
				return wants(offer)(p)
			})
			if len(said) == 0 || len(menus) == 0 || !slices.Contains(menus[0], "Gửi một món theo ghe") {
				t.Fatalf("%s %s: said %q, asked %q", l.ID, odd, said, menus)
			}
			if odd != "" && l.Kind != "tieng" && !strings.Contains(strings.Join(said, " "), g.Fill(g.DB.People[l.Who], strings.Fields(l.Odd[odd].Text)[0])) {
				t.Errorf("%s does not say why he is %s: %q", l.ID, odd, said)
			}
			tries := 0
			speak(t, g, l.Who, func(p []string) int { // send a thing, and then try to send another
				if tries++; tries > 2 {
					return len(p) - 1
				}
				return wants("Gửi một món theo ghe")(p)
			})
			if !v.Sent || len(s.Parcels) == 0 || s.Money != money || s.Has("cu_cai") != bag-1 {
				t.Errorf("%s: nothing was sent: %d parcels, %d of %d", l.ID, len(s.Parcels), s.Has("cu_cai"), bag)
			}
			again(g, 20)
			if said := post(t, g, wants()); len(said) == 0 || len(s.Parcels) != 0 {
				t.Errorf("%s: no answer: %q, %d parcels", l.ID, said, len(s.Parcels))
			}
			s.Add("cu_cai", 1, 0)
		}
	}
}

// Every riddle of the pole can be answered in every way; whoever is right pays less.
func TestPole(t *testing.T) {
	g := load(t)
	for _, q := range g.DB.Poles {
		for want := range q.Picks {
			s := quay(g, 60)
			s.Count["canh:ghe_xeo_dua"], s.Count["dau:xeo_dua"], s.Count["ghe:xeo_dua"] = 1, 1, 2
			s.Rel("bay_beo").Met = true
			if len(q.When) > 0 {
				s.Further("xeo_dua", 4)
			}
			v := s.SetBoat("xeo_dua", "", "")
			v.Ask = q.ID
			g.W.Morning()
			g.Draw()
			before := g.S.Goods(g.S.Cargo(v))[0].Cost
			speak(t, g, "bay_beo", func(p []string) int {
				if i := slices.Index(p, q.Picks[want]); i >= 0 {
					return i
				}
				return wants("Ngó cây bẹo", "Để sau")(p)
			})
			if s.Count["beo:"+q.ID] == 0 || !v.Done || (v.Off > 0) != (want == 0) || s.Reached("xeo_dua") < q.Step {
				t.Errorf("%s, answer %d: %+v, the story at %d", q.ID, want, v, s.Reached("xeo_dua"))
			}
			g.hold(g.DB.People["bay_beo"], v, s.From(v), nil)
			sh := g.Top().(*shop)
			i := slices.IndexFunc(sh.goods, func(o sim.Good) bool { return o.Item.ID == g.S.Goods(g.S.Cargo(v))[0].Item.ID })
			if now := sh.goods[i].Cost; (now < before) != (want == 0) {
				t.Errorf("%s, answer %d: %d xu instead of %d", q.ID, want, now, before)
			}
			g.Pop()
		}
	}
}

// Every locked chest can be bought, or left to the others; a purse too light ends it too.
func TestAuction(t *testing.T) {
	g := load(t)
	spent, worth := 0, 0
	for _, c := range g.DB.Chests {
		for how, money := range []int{20000, 20000, 120} {
			s := quay(g, 90)
			s.Count["canh:ghe_pho_den"], s.Count["dau:pho_den"], s.Count["ghe:pho_den"], s.Count["ghe:xeo_dua"] = 1, 1, 1, 1
			s.Rel("ba_bac").Met = true
			v := s.SetBoat("pho_den", "", "")
			v.Ask = c.ID
			g.W.Morning()
			s.Money = money
			said := speak(t, g, "ba_bac", func(p []string) int {
				if how == 1 {
					return wants("Đấu giá", "Nhấc", "Lắc", "Ngửi", "Đứng xem", "Để sau")(p)
				}
				return wants("Đấu giá", "Nhấc", "Lắc", "Ngửi", "Bắt đầu", "Trả ", "Để sau")(p)
			})
			if !v.Done || s.Count["hom:"+c.ID] == 0 {
				t.Errorf("%s: the auction goes on: %q", c.ID, said)
			}
			if got := s.Count["mua_hom"] > 0; got == (how == 1) && how < 2 {
				t.Errorf("%s: bought %v: %q", c.ID, got, said)
			}
			if how == 0 {
				spent += money - s.Money
				for _, q := range c.Gift {
					if q.ID == "tien" {
						spent -= 0
					} else if i := g.DB.Items[q.ID]; i.Price > 0 {
						worth += i.Price * q.N
					} else {
						worth += i.Buy / 3 * q.N
					}
				}
			}
		}
	}
	t.Logf("all chests: %d xu paid beyond the coins in them, goods for %d", spent, worth)
}

// The whole language can be guessed, wrong answers cost only time, and then he finds what he looks for.
func TestTongueToTheEnd(t *testing.T) {
	g := load(t)
	s := quay(g, 45, "tau_la")
	speak(t, g, "tavi_", wants())
	if s.Reached("tau_la") != 1 {
		t.Fatalf("he has not come: %d", s.Reached("tau_la"))
	}
	wrong := 0
	for trip := 0; s.NextWord() != nil; trip++ {
		if trip > 20 {
			t.Fatal("it takes him more than twenty voyages")
		}
		again(g, 12)
		s.Boats = nil
		v := s.SetBoat("tau_la", "", "")
		g.W.Morning()
		for range 5 {
			n := s.NextWord()
			if n == nil || v.Told >= wordy {
				break
			}
			known := s.Count["chu:"+n.ID] > 0
			right := wrong%4 != 1
			wrong++
			told := v.Told
			speak(t, g, "tavi_", func(p []string) int {
				if i := slices.Index(p, n.Picks[0]); i >= 0 {
					if right {
						return i
					}
					return (i + 1) % len(p)
				}
				if v.Told > told {
					return len(p) - 1
				}
				return wants("Đoán coi")(p)
			})
			if known || right != s.Speaks(n.ID) {
				t.Errorf("%s: answered right %v, known %v", n.ID, right, s.Speaks(n.ID))
			}
		}
	}
	for _, who := range g.DB.Texts["*dat_di"] {
		again(g, 6, "tau_la")
		s.Ashore("tavi_").Tale = true
		said := speak(t, g, "tavi_", func(p []string) int {
			if i := slices.Index(p, who.Text); i >= 0 {
				return i
			}
			return wants("Dắt ông ấy", "Để sau", "Để nghĩ")(p)
		})
		if found := s.Reached("tau_la") >= 5; found != (who.Tags[0] == "chu_luoi") && !found {
			t.Errorf("with %s: %q", who.Tags[0], said)
		}
		if s.Reached("tau_la") >= 5 {
			break
		}
	}
	if s.Reached("tau_la") != 5 || !s.Fits("o_lai:tavi_") {
		t.Fatalf("he has not found him: %d", s.Reached("tau_la"))
	}
	s.Boats = nil
	g.W.Morning()
	if a := g.W.ByID["tavi_"]; a.Map == "" {
		t.Errorf("he does not stay: %+v", a.Goal)
	}
	for range 45 {
		s.Stam = s.StamMax
		s.Sleep(false)
		s.Boats = nil
		post(t, g, wants())
	}
	if s.Reached("tau_la") != 6 || s.Fits("o_lai:tavi_") {
		t.Errorf("he does not go home: %d", s.Reached("tau_la"))
	}
}

// The letters to somebody who is no longer there, answered in every way.
func TestLettersFromTheSands(t *testing.T) {
	g := load(t)
	for answer := range 3 {
		s := quay(g, 45, "cu_lao")
		s.Count["thu_cu_lao"] = answer % 2 // with the letter that has lain in the post office for ten years, and without
		for trip := 0; s.Reached("cu_lao") < 6; trip++ {
			if trip > 14 {
				t.Fatalf("answer %d: the story stands still at %d", answer, s.Reached("cu_lao"))
			}
			was := s.Reached("cu_lao")
			speak(t, g, "khoi_", func(p []string) int {
				if slices.Contains(p, "Để sau") {
					return len(p) - 1
				}
				return min(answer, len(p)-1)
			})
			if s.Reached("cu_lao") > was+1 {
				t.Errorf("two steps at once: %d -> %d", was, s.Reached("cu_lao"))
			}
			if s.Fits("o_lai:sau_cat") {
				g.W.Morning()
				if a := g.W.ByID["sau_cat"]; a.Map == "" {
					t.Errorf("he does not stay: %+v", a.Goal)
				}
			}
			for range 14 {
				s.Stam = s.StamMax
				s.Boats = nil
				s.Sleep(false)
				post(t, g, wants())
			}
			again(g, 1, "cu_lao")
		}
		if s.Fits("o_lai:sau_cat") || s.Has("hat_dua_cat") == 0 || s.Count["giu:thu_ong_sau"] == 0 && s.Has("thu_ong_sau") == 0 {
			t.Errorf("answer %d: at the end he has %d seeds", answer, s.Has("hat_dua_cat"))
		}
	}
}

// A shirt on a pole and a painter of palm leaves: whoever has seen both can say so.
func TestShirt(t *testing.T) {
	g := load(t)
	s := quay(g, 60)
	for _, k := range []string{"canh:ghe_xeo_dua", "canh:ghe_pho_den", "dau:xeo_dua", "dau:pho_den", "ghe:xeo_dua", "ghe:pho_den", "mien_moi"} {
		s.Count[k] = 1
	}
	s.Further("xeo_dua", 2)
	s.Further("pho_den", 3)
	s.SetBoat("pho_den", "", "")
	g.W.Morning()
	speak(t, g, "ba_bac", wants("Hỏi về cậu thợ"))
	if s.Count["tim_ut"] != 1 {
		t.Fatal("nothing has been said")
	}
	s.Boats = nil
	for n := 0; len(s.Moored("song")) == 0; n++ {
		if n > 20 {
			t.Fatal("they do not come")
		}
		s.Stam = s.StamMax
		s.Sleep(false)
	}
	if len(s.Moored("song")) != 2 {
		t.Fatalf("they do not come together: %d", len(s.Moored("song")))
	}
	s.Weather, s.Min = "nang", 600
	g.W.Morning()
	who := "bay_beo"
	if s.Weekday() == 5 {
		s.Bazaar = nil
		g.W.Morning()
	}
	said := speak(t, g, who, wants())
	if s.Reached("xeo_dua") != 4 || s.Count["tim_ut"] != 2 || len(said) < 8 {
		t.Fatalf("they do not meet: %q", said)
	}
	// and one day there is a small boat to be had, that asks neither the hour nor the weather
	again(g, 20)
	for _, q := range g.DB.Poles[:len(g.DB.Poles)-1] {
		s.Count["beo:"+q.ID] = 100
	}
	v := s.SetBoat("xeo_dua", "", "")
	if v.Ask != "tau_la" {
		t.Fatalf("the last riddle does not come: %q", v.Ask)
	}
	g.W.Morning()
	speak(t, g, "bay_beo", wants("Ngó cây bẹo", "Bán chính chiếc ghe"))
	if s.Reached("xeo_dua") != 6 {
		t.Fatalf("no boat: %d", s.Reached("xeo_dua"))
	}
	g.W.Morning()
	s.Min = 23 * 60
	s.Weather = "mua"
	g.ferry("dao_dua", "ben")
	for range 200 {
		g.Update(Input{})
	}
	if g.W.Me.Map != "dao_dua" {
		t.Errorf("he is still at %s", g.W.Me.Map)
	}
}

// The shelf by the pass: by key and by mouse, paid in every way; then the one who counts comes out of the bushes.
func TestPass(t *testing.T) {
	g := load(t)
	s := quay(g, 50, "ban_may")
	at := g.W.Maps["nui"].Places["ke_deo"]
	stand := func() {
		g.W.Me.Map, g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = "nui", at.X, at.Y, at.Dir
		for range 3 {
			g.Update(Input{})
		}
	}
	stand()
	if h := g.Look().Hint; !strings.Contains(h, "kệ") {
		t.Fatalf("nothing to be done there: %q", h)
	}
	g.Update(Input{Held: BOk})
	g.Update(Input{})
	if g.Look().Screen != "talk" {
		t.Fatalf("the shelf does not answer: %+v", g.Look())
	}
	chat(t, g, wants())
	stand()
	g.Draw()
	cx, cy := g.cam[0], g.cam[1]
	k := float64(g.ViewZ) / float64(g.Scale)
	for i := range 90 { // and with the mouse, on the goods
		in := Input{MX: int((at.X - cx) * k), MY: int((at.Y - 24 - cy) * k), Moved: true, Click: i == 1}
		g.Update(in)
		if g.Look().Screen == "talk" {
			break
		}
	}
	if g.Look().Screen != "talk" {
		t.Errorf("the mouse finds no shelf: %+v", g.Look())
	}
	chat(t, g, wants())
	for i, way := range []string{"Bỏ đủ", "Bỏ dư", "Lấy luôn", "Bỏ đủ", "Bỏ đủ", "Bỏ đủ"} {
		if i == 3 {
			again(g, 20, "ban_may")
			if s.Season() == 3 {
				t.Fatal("this is winter")
			}
		} else if i > 0 {
			s.Day++
		}
		s.Moored("nui")[0].Till = s.Day + 9
		stand()
		money, white, owed := s.Money, s.Count["cuoi_trang"], s.Count["ke_no"]
		bag := len(s.Rooms)
		for _, b := range s.Bag {
			bag += b.N
		}
		g.shelf()
		said := chat(t, g, func(p []string) int {
			if owed > 0 && slices.ContainsFunc(p, func(s string) bool { return strings.HasPrefix(s, "Bỏ tiền còn thiếu") }) {
				return wants("Bỏ tiền còn thiếu")(p)
			}
			if s.Count["da_lay"] == i+1 {
				return wants(way, "Đi tiếp")(p)
			}
			if j := wants("Xem hàng trên kệ")(p); strings.HasPrefix(p[j], "Xem hàng") {
				s.Count["da_lay"] = i + 1
				return j
			}
			return wants(way, "Đi tiếp")(p)
		})
		n := len(s.Rooms)
		for _, b := range s.Bag {
			n += b.N
		}
		if s.Reached("ban_may") >= 3 {
			break
		}
		if n != bag+1 {
			t.Errorf("%s: %d things more: %q", way, n-bag, said)
		}
		if way == "Lấy luôn" && (s.Count["ke_no"] == 0 || s.Count["cuoi_trang"] != white) || way != "Lấy luôn" && (s.Money >= money || s.Count["cuoi_trang"] != white+1) {
			t.Errorf("%s: money %d -> %d, owes %d, pebbles %d -> %d", way, money, s.Money, s.Count["ke_no"], white, s.Count["cuoi_trang"])
		}
	}
	if s.Reached("ban_may") < 3 {
		s.Day++
		stand()
		g.shelf()
		chat(t, g, wants())
	}
	if s.Reached("ban_may") != 3 {
		t.Fatalf("nobody comes out: %d pebbles, step %d, %d voyages", s.Count["cuoi_trang"], s.Reached("ban_may"), s.Count["ghe:ban_may"])
	}
	g.W.Morning()
	if a := g.W.ByID["cuoi_"]; a.Goal.Map != "nui" && a.Map != "nui" {
		t.Errorf("she hides again: %+v", a.Goal)
	}
	s.Add("gung", 1, 0)
	stand()
	g.shelf()
	chat(t, g, wants("Để lại thứ gì", "Đi tiếp"))
	if s.Count["thuoc_cuoi"] == 0 {
		t.Fatal("nothing was left for her grandmother")
	}
	for range 12 {
		s.Stam = s.StamMax
		s.Boats = nil
		s.Sleep(false)
		post(t, g, wants())
	}
	if s.Reached("ban_may") != 4 {
		t.Fatalf("no word from up there: %d", s.Reached("ban_may"))
	}
	s.SetMarket("", nil, nil, nil)
	s.Min = 8 * 60
	g.Farm(s)
	g.Reset(newPlay())
	p := g.W.Maps["lang_giua"].Places["sap_minh"]
	g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "lang_giua", p.X, p.Y+34
	g.Update(Input{})
	chat(t, g, wants())
	if s.Reached("ban_may") != 5 || !s.Lives(g.DB.People["ba_nui"]) {
		t.Errorf("they do not come down: %d", s.Reached("ban_may"))
	}
}

// Goods for stories: each story once, and what has gone away comes back as another one.
func TestStoriesForGoods(t *testing.T) {
	g := load(t)
	s := quay(g, 60, "cu_lao")
	s.Count["canh:ghe_cu_lao"], s.Count["dau:cu_lao"], s.Count["ghe:cu_lao"] = 1, 1, 1
	s.Ashore("khoi_").Tale = true
	for i, id := range []string{"bao_quat.tho", "mua_da.che_da", "han_han.ganh", "trom_dem.trinh", "chuot_kho.meo_muon"} {
		s.Day = 40 + i
		s.Write(id, "Chuyện thứ "+string(rune('1'+i))+" ở nông trại, dài lê thê, kể mãi chưa hết, mà ai nghe cũng đòi nghe thêm khúc nữa.")
	}
	s.Day = 60
	n := len(s.Untold())
	money := s.Money
	speak(t, g, "khoi_", wants("Đổi hàng", "Chuyện thứ"))
	if v := s.Ashore("khoi_"); v.Told != sim.Ears || len(s.Untold()) != n-sim.Ears || s.Money != money {
		t.Errorf("%d stories told, %d left of %d, money %d", v.Told, len(s.Untold()), n, s.Money)
	}
	got := map[string]bool{}
	for range 30 {
		again(g, 14)
		s.SetBoat("xeo_dua", "", "").Tale = true
		s.Count["dau:xeo_dua"] = 1
		g.W.Morning()
		for _, l := range speak(t, g, "bay_beo", wants("Nói chuyện")) {
			for _, h := range g.DB.Hearsay {
				for i, x := range h.Text {
					if strings.HasPrefix(x, strings.TrimSuffix(l, "…")) && len(l) > 20 {
						got[h.Of[0]+string(rune('1'+i))] = true
					}
				}
			}
		}
	}
	if len(got) < 6 {
		t.Errorf("only %v has come back", got)
	}
}

// They are talked about before they come, the board knows when, and on Saturday they stand at the market.
func TestBoatTalk(t *testing.T) {
	g := load(t)
	for _, l := range g.DB.Lands {
		for _, q := range l.Talk {
			s := quay(g, 40)
			s.Bazaar = nil
			s.Boats = []*sim.Voyage{{Land: l.ID, Day: 42, Said: 42, Till: 43}}
			p := g.DB.People[q.Tags[0]]
			found := false
			for range 6 {
				if o, ok := g.hearsay(p); ok && o.Text == q.Text {
					found = true
				}
			}
			if !found {
				t.Errorf("%s does not say: %s", p.ID, q.Text)
			}
			s.Count["ghe:xeo_dua"] = 1
			if news := g.boatNews(); (news == "") != (l.Way == "nui") || strings.ContainsAny(news, "{}") {
				t.Errorf("%s: the board says %q", l.ID, news)
			}
		}
	}
	for _, l := range g.DB.Lands {
		if l.Way != "song" {
			continue
		}
		marketplace(g, true, "", nil, nil, nil)
		s := g.S
		s.Day--
		s.Count["ghe:"+l.ID], s.Count["dau:"+l.ID], s.Rel(l.Who).Met = 1, 1, true
		s.Boats = []*sim.Voyage{{Land: l.ID, Day: s.Day + 1, Said: s.Day + 1, Till: s.Day + 2}}
		s.Tomorrow = "nang"
		day := s.Day + 1
		s.Sleep(false)
		if s.Day != day || !s.Market() {
			t.Fatalf("no market on day %d", s.Day)
		}
		s.Min = 8 * 60
		g.W.Shift()
		g.W.Morning()
		a := g.W.ByID[l.Who]
		if g.W.AtStand(a) == nil {
			t.Errorf("%s is not at the market but at %+v (%v)", l.Who, a.Goal, s.Bazaar.Stands)
			continue
		}
		g.meet(a)
		g.Update(Input{})
		if said := chat(t, g, wants("Cho xem hàng")); len(said) == 0 {
			t.Errorf("%s has nothing to say", l.Who)
		}
	}
}

// Everything they can say fits on the board, with letters there are and faces there are.
func TestBoatWords(t *testing.T) {
	g := load(t)
	quay(g, 40)
	check := func(where, who string, l data.Line, most int) {
		p := g.DB.People[who]
		if _, ok := moods[l.Mood]; !ok {
			t.Errorf("%s: no face %q", where, l.Mood)
		}
		s := g.Fill(p, strings.NewReplacer("{mon}", "canh chua cá lóc", "{Mon}", "Canh chua cá lóc", "{hen}", "mùng 10").Replace(l.Text))
		if strings.ContainsAny(s, "{}") {
			t.Errorf("%s: unknown name in braces: %s", where, l.Text)
		}
		for _, r := range s {
			if !g.A.F.Has(string(r)) {
				t.Errorf("%s: no letter %q in: %s", where, r, l.Text)
			}
		}
		if n := len(g.A.F.Wrap(s, 580)); n > most {
			t.Errorf("%s: %d lines: %s", where, n, l.Text)
		}
	}
	for _, l := range g.DB.Lands {
		for _, q := range slices.Concat(l.First, l.Hello, l.Lines, l.Take, []data.Line{{Text: l.Full}}) {
			check(l.ID, l.Who, q, 3)
		}
		for _, q := range l.Odd {
			check(l.ID, l.Who, q, 3)
		}
		for _, q := range l.Talk {
			check(l.ID, q.Tags[0], q, 3)
		}
		check(l.ID, "", data.Line{Text: l.News}, 4)
	}
	for _, n := range g.DB.Poles {
		check(n.ID, "", data.Line{Text: n.Scene}, 4)
		check(n.ID, "bay_beo", data.Line{Text: n.Say}, 3)
		for _, q := range append(slices.Clone(n.Wrong), n.Right) {
			check(n.ID, "bay_beo", q, 6) // two pages
		}
		check(n.ID, "", data.Line{Text: n.After}, 4)
	}
	for _, n := range g.DB.Tongue.Lessons {
		for _, q := range append(slices.Clone(n.Wrong), n.Right, data.Line{Text: n.Scene}) {
			check(n.ID, "", q, 4)
		}
	}
	for _, a := range g.DB.Answers {
		check(a.ID, "", data.Line{Text: a.Text}, 8)
		check(a.ID, "", data.Line{Text: a.Diary}, 3)
	}
	for _, c := range g.DB.Chests {
		check(c.ID, "ba_bac", data.Line{Text: c.Whose + " Ba thứ được biết trước: nặng nhẹ, tiếng kêu, mùi."}, 3)
		for _, h := range append(slices.Clone(c.Hints), c.Inside, c.Keep) {
			check(c.ID, "", data.Line{Text: h}, 4)
		}
	}
	for _, h := range g.DB.Hearsay {
		for _, x := range h.Text {
			check("don_xa", "bay_beo", data.Line{Text: x}, 3)
		}
		for _, of := range h.Of {
			known := false
			for _, cmds := range g.DB.Cuts {
				for _, l := range cmds {
					if n, ok := strings.CutPrefix(l, "so "); ok {
						id := strings.Fields(n)[0]
						what, _, _ := strings.Cut(id, ".")
						known = known || id == of || what == of
					}
				}
			}
			for _, r := range g.DB.Regulars {
				known = known || of == "khach_quen."+r.ID || of == "khach_quen"
			}
			for _, r := range g.DB.Strays {
				known = known || of == "thu_cu."+r.No || of == "thu_cu"
			}
			if !known {
				t.Logf("don_xa: who writes %s?", of)
			}
		}
	}
}
