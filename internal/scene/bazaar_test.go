package scene

import (
	"heomay/internal/data"
	"heomay/internal/sim"
	"slices"
	"strings"
	"testing"
)

// fair ground for a market: a farm of the second year on a Saturday morning, with a bit of everything in the bag.
func marketplace(g *Game, wide bool, air string, stands, needs, tales []string) {
	s := sim.New(g.DB, "Vũ", "Heo May", 5)
	s.Day, s.Money = 150, 20000
	s.Count["mo_dau"], s.Count["nha"] = 1, 3
	for _, id := range []string{"cau", "dinh", "ben"} {
		s.Count["lang:"+id] = 1
	}
	s.Count["mien:ban_may"] = 5
	if wide {
		s.Count["lang:cho"], s.Count["canh:cho_chat"] = 1, 1
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = p.ID != "chi_thoang"
	}
	for i := range s.Bag {
		s.Bag[i] = sim.Stack{}
	}
	for _, id := range []string{"cu_cai", "trung", "dau_phong", "tra_kho", "hanh_tim", "gung", "cuc_hoa_mi", "chao_hanh", "banh_ran", "com_nam", "nam_huong", "quang_vang", "giay_cu", "len_cuu"} {
		s.Add(id, 6, 0)
	}
	s.SetMarket(air, stands, needs, tales)
	from, _ := s.MarketHours()
	if air == "cho_khuya" {
		from = sim.NightFrom
	}
	s.Min = float64(from + 30)
	g.Farm(s)
	g.Reset(newPlay())
	q := g.W.Maps["lang_giua"].Places["sap_minh"]
	g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "lang_giua", q.X, q.Y+30
}

// sellAll plays a whole day at his stand, always taking the answer that pick chooses.
func sellAll(t *testing.T, g *Game, pick func([]string) int) {
	t.Helper()
	g.market()
	for n := 0; n < 60000; n++ {
		q := g.Look()
		if q.Screen == "play" && !g.Busy() && n > 100 {
			return
		}
		in := Input{}
		if len(q.Picks) > 0 && q.Ready {
			want := pick(q.Picks)
			switch {
			case q.Cur < want:
				in.Held = BDown
			case q.Cur > want:
				in.Held = BUp
			default:
				in.Held = BOk
			}
		} else {
			in.Held = BOk
		}
		if n%2 == 0 {
			in.Held = 0
		}
		if tk, ok := g.Top().(*talk); ok && tk.shown > 0 {
			for _, page := range tk.pages {
				for _, l := range page {
					if strings.ContainsAny(l, "{}") {
						t.Fatalf("a gap in the words: %s", l)
					}
				}
			}
		}
		g.Update(in)
		if n%200 == 0 {
			g.Draw()
		}
	}
	t.Fatalf("the market does not end: %+v", g.Look())
}

// Every sort of market day opens, sells and ends, in the square and on the new ground.
func TestMarketDays(t *testing.T) {
	g := load(t)
	for i := range len(g.DB.Airs) + 1 {
		id := ""
		if i < len(g.DB.Airs) {
			id = g.DB.Airs[i].ID
		}
		for _, wide := range []bool{false, true} {
			for level := range 4 { // he takes the first answer every time, then the second, and so on
				marketplace(g, wide, id, nil, nil, nil)
				g.Update(Input{})
				if id != "cho_khuya" && !through(g) {
					t.Fatalf("%s does not open", id)
				}
				before := g.S.Money
				sellAll(t, g, func(p []string) int {
					if id == "cho_khuya" || p[0] == "Bày ra bán" || p[0] == "Đổi" {
						return 0
					}
					return min(level, len(p)-1)
				})
				if g.S.Count["ban_cho"] != 1 && level == 0 {
					t.Errorf("%q wide %v: nothing sold", id, wide)
				}
				if money := g.S.Money > before; money == slices.Contains([]string{"doi_hang", "cho_khuya"}, id) && level == 0 {
					t.Errorf("%q: money %d -> %d", id, before, g.S.Money)
				}
				if id == "cho_khuya" && (g.S.Count["quen_xong:ong_khuya"] == 0 || !slices.Contains(g.S.Morn, "la_kho")) {
					t.Errorf("the late customer: %v", g.S.Morn)
				}
			}
		}
	}
}

// Whoever needs something gets it, or goes without; and every story of a customer can be heard to its end, whatever one answers.
func TestCustomers(t *testing.T) {
	g := load(t)
	for _, n := range g.DB.Needs {
		for _, have := range []bool{true, false} {
			marketplace(g, true, "", nil, []string{n.ID}, nil)
			if have {
				for i := range g.S.Bag {
					if id := g.S.Bag[i].ID; g.DB.Wanted(n.Want, id) {
						g.S.Bag[i] = sim.Stack{}
					}
				}
				g.S.Add(n.Want[0], 3, 1)
			} else {
				for i := range g.S.Bag {
					if g.DB.Wanted(n.Want, g.S.Bag[i].ID) {
						g.S.Bag[i] = sim.Stack{}
					}
				}
			}
			sellAll(t, g, func(p []string) int { return 0 })
			if !slices.Contains(g.S.Bazaar.Done, n.ID) || (g.S.Count["dung_y"] > 0) != have {
				t.Errorf("%s, have %v: %v", n.ID, have, g.S.Bazaar.Done)
			}
		}
	}
	for _, r := range g.DB.Regulars {
		for answer := range 3 {
			marketplace(g, true, "", nil, nil, nil)
			s := g.S
			for week := 0; s.Count["quen_xong:"+r.ID] == 0; week++ {
				if week > 40 {
					t.Fatalf("the story of %s does not end: step %d", r.ID, s.Count["khach_quen:"+r.ID])
				}
				v := s.Step(r)
				for i := range s.Bag {
					s.Bag[i] = sim.Stack{}
				}
				for _, w := range v.Want { // what he asks for, and something else beside it
					switch {
					case g.DB.Items[w] != nil:
						s.Add(w, 1, 0)
					case w == "#mon":
						s.Learn("ca_kho")
						s.Add(g.DB.Dishes[week*7%len(g.DB.Dishes)].ID, 1, 0)
						if week > 8 {
							s.Add(g.childhood().ID, 1, 0)
						}
					case w == "#hoa":
						s.Add("van_tho", 1, 0)
					}
				}
				s.Add("cu_cai", 9, 0)
				s.Count["cho_ngay"] = 0
				s.SetMarket("", nil, nil, []string{r.ID})
				s.Min = 7*60 + 30
				g.Reset(newPlay())
				step := s.Count["khach_quen:"+r.ID]
				sellAll(t, g, func(p []string) int {
					if strings.HasPrefix(p[0], "Bán: ") || p[0] == "Đổi" {
						return 0
					}
					if len(p) == 3 {
						return answer
					}
					return week % max(1, len(p)-1)
				})
				if len(s.Morn) > 0 && r.Game != "nho_mon" && s.Count["khach_quen:"+r.ID] == step {
					t.Logf("%s waits at step %d", r.ID, step+1)
				}
				s.Day += 7
			}
			if !slices.ContainsFunc(s.Diary, func(e sim.Entry) bool { return e.ID == "khach_quen."+r.ID }) {
				t.Errorf("%s is not in the diary", r.ID)
			}
		}
	}
}

// Everybody who sells tells why, shows his goods or does his work; and people talk about it in the days before.
func TestStands(t *testing.T) {
	g := load(t)
	for _, d := range g.DB.Stands {
		for _, wide := range []bool{false, true} {
			marketplace(g, wide, "", []string{d.Who}, nil, nil)
			a := g.W.ByID[d.Who]
			if g.W.AtStand(a) == nil {
				t.Errorf("%s is not at his stand but at %+v", d.Who, a.Goal)
				continue
			}
			g.Draw()
			for range map[string]int{"": 3, "thu": 18}[d.Job] + 2 { // more often than there are letters
				g.meet(a)
				g.Update(Input{})
				for n := 0; g.Look().Screen != "play" || g.Busy(); n++ {
					if n > 4000 {
						t.Fatalf("%s does not let one go: %+v", d.Who, g.Look())
					}
					in := Input{}
					switch g.Look().Screen {
					case "shop": // looked at, nothing bought
						in.Held = BBack
					default:
						in.Held = BOk
					}
					if n%2 == 0 {
						in.Held = 0
					}
					g.Update(in)
				}
				g.Draw()
			}
			if g.S.Count["sap:"+d.Who] == 0 {
				t.Errorf("%s has not said why he sells", d.Who)
			}
		}
		marketplace(g, false, "", []string{d.Who}, nil, nil)
		g.S.Day -= 2
		g.S.Min = 9 * 60
		g.said = nil
		for _, l := range d.Talk {
			if q, ok := g.hearsay(g.DB.People[l.Tags[0]]); !ok || q.Text != l.Text {
				t.Errorf("%s says nothing about the stand of %s", l.Tags[0], d.Who)
			}
		}
	}
}

// All that is said at the market can be drawn, fits on the board, and has a face to it.
func TestMarketWords(t *testing.T) {
	g := load(t)
	check := func(where string, p *data.Person, l data.Line) {
		if l.Text == "" {
			return
		}
		if _, ok := moods[l.Mood]; !ok {
			t.Errorf("%s: no face %q", where, l.Mood)
		}
		s := strings.NewReplacer("{mon}", "bánh khoai môn", "{Mon}", "Bánh khoai môn", "{gia}", "1.200", "{do}", "3 hướng dương", "{xu}", "60", "{dau}", "trong bát có con gì sống dưới nước; má ngồi canh cái nồi cả buổi", "{ai}", "chị Thoảng", "{that}", "khoai lang hay khoai nướng").Replace(l.Text)
		s = g.Fill(p, s)
		if p == nil {
			s = strings.NewReplacer("{toi}", "tôi", "{ban}", "cậu", "{Toi}", "Tôi", "{Ban}", "Cậu").Replace(s)
		}
		if strings.ContainsAny(s, "{}") {
			t.Errorf("%s: a gap: %s", where, s)
		}
		for _, r := range s {
			if !g.A.F.Has(string(r)) {
				t.Errorf("%s: no letter %q in: %s", where, r, s)
			}
		}
		if n := len(g.A.F.Wrap(s, 580)); n > 3 {
			t.Errorf("%s: %d lines: %s", where, n, s)
		}
	}
	who := func(l data.Line) *data.Person { return g.DB.People[l.Tags[0]] }
	for _, q := range g.DB.Trades {
		check(q.ID, g.DB.People["ong_thuan"], q.Why)
		check(q.ID, g.DB.People["co_lim"], q.Turn)
		for _, l := range q.Talk {
			check(q.ID, who(l), l)
		}
		if g.A.F.Width(q.Market) > 72 {
			t.Errorf("the board over the gate is too small for %s", q.Market)
		}
	}
	for _, q := range g.DB.Stands {
		for _, l := range q.Talk {
			check(q.Who, who(l), l)
		}
		for _, l := range append(q.Lines, q.First) {
			check(q.Who, g.DB.People[q.Who], l)
		}
		for _, s := range q.Shop.Hello {
			check(q.Who, g.DB.People[q.Who], data.Line{Text: s})
		}
	}
	for _, q := range g.DB.Airs {
		for _, l := range append(q.Talk, q.Open...) {
			check(q.ID, who(l), l)
		}
		for _, s := range slices.Concat(q.Ask, q.Yes, q.Nope, []string{q.News, q.End}) {
			check(q.ID, nil, data.Line{Text: s})
		}
	}
	for _, q := range g.DB.Needs {
		for _, l := range q.Talk {
			check(q.ID, who(l), l)
		}
		for _, l := range []data.Line{q.Ask, q.Got, q.Sorry} {
			check(q.ID, g.DB.People[q.Who], l)
		}
	}
	for _, r := range g.DB.Regulars {
		for _, v := range r.Steps {
			p := g.DB.People[v.Who]
			for _, l := range []data.Line{v.Ask, v.Got, v.Sorry} {
				check(r.ID, p, l)
			}
			for _, a := range v.Picks {
				check(r.ID, p, a.Line)
				if g.A.F.Width(a.Text) > 330 {
					t.Errorf("%s: too long an answer: %s", r.ID, a.Text)
				}
			}
			check(r.ID, nil, data.Line{Text: v.After})
			check(r.ID, nil, data.Line{Text: v.Diary})
		}
	}
	for _, q := range g.DB.Strays {
		check("thu "+q.No, nil, data.Line{Text: q.Text})
		check("thu "+q.No, g.DB.People["chu_tram"], data.Line{Text: q.Word})
	}
}

// The market nobody has announced can be heard of, is there for whoever stays up, and comes back when he has slept through it.
func TestLateMarket(t *testing.T) {
	g := load(t)
	for _, wide := range []bool{false, true} {
		marketplace(g, wide, "cho_khuya", nil, nil, nil)
		s := g.S
		s.Min = 21 * 60
		if s.Late() || !s.Tonight() || s.Air() != nil {
			t.Fatal("it is there too early")
		}
		g.W.Me.Map = "nong_trai"
		g.W.Me.X, g.W.Me.Y = 400, 300
		s.Min = 22*60 + 10
		g.Update(Input{})
		if g.Look().Screen != "play" {
			t.Fatal("heard too early", g.Look())
		}
		s.Min = 22*60 + 30
		g.Update(Input{})
		if g.Look().Screen != "talk" || !through(g) {
			t.Fatal("nothing heard")
		}
		for _, at := range []int{23*60 + 1, 24*60 + 40, 25*60 + 10} { // early, late, nearly too late: the last customer always comes
			q := g.W.Maps["lang_giua"].Places["sap_minh"]
			g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "lang_giua", q.X, q.Y+14
			s.Min, s.Count["cho_dem_ngay"], s.Count["quen_xong:ong_khuya"], s.Count["khach_quen:ong_khuya"], s.Bazaar.Done = float64(at), 0, 0, 0, nil
			s.Add("cu_cai", 6, 0)
			if !s.Late() || len(g.shades()) < 3 {
				t.Fatal("nobody there")
			}
			g.Draw()
			sellAll(t, g, func([]string) int { return 0 })
			if s.Count["quen_xong:ong_khuya"] == 0 || s.Late() || s.Clock() > sim.NightTo+15 {
				t.Errorf("wide %v, from %d: over at %d, %v", wide, at, s.Clock(), s.Late())
			}
		}
	}
}
