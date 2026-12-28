package scene

import (
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/data"
	"heomay/internal/sim"
	"heomay/internal/world"
	"io/fs"
	"math"
	"strings"
	"testing"
)

func load(t *testing.T) *Game {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	a, err := LoadArt(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	return NewGame(db, a, Mute{}, t.TempDir())
}

// Every word must be drawable, every tag known, every scene file playable, and everybody must have enough to say.
func TestWords(t *testing.T) {
	g := load(t)
	known := map[string]bool{"gap": true, "thich": true, "ghet": true, "qua": true, "sinh_nhat": true, "xuan": true, "ha": true, "thu": true, "dong": true, "t2": true, "t3": true, "t4": true, "t5": true, "t6": true, "t7": true, "cn": true, "c2": true, "c3": true, "c4": true, "c5": true}
	for k := range g.tags() {
		known[k] = true
	}
	for _, k := range g.DB.KindL {
		known["co_"+k.ID] = true
	}
	for _, cmds := range g.DB.Cuts { // what the diary can say the neighbours may repeat
		for _, l := range cmds {
			if n, ok := strings.CutPrefix(l, "so "); ok {
				known[strings.Fields(n)[0]] = true
			}
		}
	}
	text := func(who, s string) {
		q := g.Fill(nil, strings.NewReplacer("{toi}", "", "{ban}", "", "{Toi}", "", "{Ban}", "", "{mon}", "", "{gia}", "").Replace(s))
		if strings.ContainsAny(q, "{}") {
			t.Errorf("%s: unknown name in braces: %s", who, s)
		}
		for _, r := range q {
			if !g.A.F.Has(string(r)) {
				t.Errorf("%s: no letter %q in: %s", who, r, s)
			}
		}
	}
	lines := 0
	for _, p := range g.DB.Folk {
		has := map[string]int{}
		for _, l := range p.Lines {
			lines++
			text(p.ID, l.Text)
			if _, ok := moods[l.Mood]; !ok {
				t.Errorf("%s: no face %q", p.ID, l.Mood)
			}
			has[l.Tags[0]]++
			for _, k := range l.Tags {
				if heartTag(k) < 0 && !known[strings.TrimPrefix(k, "-")] {
					t.Errorf("%s: unknown tag %q", p.ID, k)
				}
			}
			if n := len(g.A.F.Wrap(g.Fill(p, l.Text), 580)); n > 3 {
				t.Errorf("%s: %d lines long: %s", p.ID, n, l.Text)
			}
		}
		if has["gap"] != 1 && p.Kind != "than" || has["thich"] == 0 || has["ghet"] == 0 || len(p.Lines) < 7 {
			t.Errorf("%s has too little to say: %v", p.ID, has)
		}
	}
	for k, ls := range g.DB.Texts {
		for _, l := range ls {
			text(k, l.Text)
			if tag := l.Tags[0]; strings.Contains(tag, ".") && !known[tag] {
				t.Errorf("%s: unknown tag %q", k, tag)
			}
		}
	}
	for _, i := range g.DB.Items {
		text(i.ID, i.Name+i.Desc)
		if g.A.Item(i).Img == nil || i.Icon == "" && !g.A.Has("i/"+i.ID) {
			t.Errorf("no picture of %s", i.ID)
		}
	}
	for _, k := range g.DB.KindL { // every animal in every coat, in every pose it can take
		text(k.ID, k.Name+k.Young+k.Desc+strings.Join(k.Names, ""))
		for _, c := range k.CoatL {
			for _, n := range []string{k.ID, k.ID + "_con"} {
				for _, d := range []string{"xuong", "len", "trai"} {
					for f := range 5 + map[bool]int{true: 1}[k.House == ""] {
						if s := fmt.Sprintf("a/%s.%s.%s%d", n, c, d, f); !g.A.Has(s) {
							t.Errorf("no picture %s", s)
						}
					}
				}
			}
			if len(k.Colour) > 0 && k.Colour[c] == "" {
				t.Errorf("%s: no word for the coat %s", k.ID, c)
			}
		}
	}
	for _, r := range g.DB.Residents {
		text(r.Kind, r.Words)
	}
	for _, s := range g.CheckCuts() {
		t.Error(s)
	}
	for name, cmds := range g.DB.Cuts {
		for _, l := range cmds {
			if n, ok := strings.CutPrefix(l, "tieng "); ok && !audio.Has(n) {
				t.Errorf("%s: no noise %q", name, n)
			}
			if n, ok := strings.CutPrefix(l, "nhac "); ok {
				if _, err := fs.Stat(g.DB.FS, "data/nhac/"+n+".txt"); err != nil {
					t.Errorf("%s: no tune %q", name, n)
				}
			}
		}
	}
	fmt.Println(lines, "lines of talk")
}

// Every scene must come to its end with every answer, played through as well as skipped, and leave nobody on the stack.
func TestCutsEnd(t *testing.T) {
	g := load(t)
	who := map[string]map[string]string{}
	for _, q := range g.DB.Tales {
		who[q.ID] = map[string]string{"em": q.Who, "re": q.Suitor}
	}
	for name, cmds := range g.DB.Cuts {
		answers := 1
		for _, l := range cmds {
			if rest, ok := strings.CutPrefix(l, "chon "); ok {
				o, _ := choices(rest)
				answers = max(answers, len(o))
			}
		}
		for i := range 2 * answers {
			skip, answer := i%2 == 1, i/2
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Money, s.Stam = 130, 90000, s.StamMax
			for _, id := range []string{"go", "da", "gung", "quang_dong", "ruou_nep", "com_nam", "thit_heo", "trong_dong"} {
				s.Add(id, 60, 0)
			}
			for _, k := range []string{"ga", "bo", "cuu"} {
				s.Join(k, "", k, 0).Age = 200
			}
			s.Do("dat_hang", "12")
			s.Do("gia", "?", "200", "5")
			s.Count["nha"], s.Count["mo_dau"] = 3, 1
			s.Wife = &sim.Wife{ID: "man", Day: 20, Mood: 80}
			s.Kids = []*sim.Kid{{Name: "Na", Girl: true, Mum: "man", Born: 40}}
			g.Farm(s)
			g.Reset(newPlay())
			v := who[name]
			if v == nil {
				v = map[string]string{"em": "suong", "re": "kien", "ket": "them_nam"}
			}
			done := false
			g.CutWith(name, v, func() { done = true })
			for n := 0; !done && n < 30000; n++ {
				in := Input{}
				q := g.Look()
				switch {
				case n%2 == 1:
				case len(q.Picks) > 0 && q.Ready && q.Cur != min(answer, len(q.Picks)-1):
					in.Held = BDown
				case len(q.Picks) == 0 && skip && !g.Typing():
					in.Held = BMenu
				default:
					in.Held = BOk
				}
				g.Update(in)
			}
			if !done || len(g.stack) != 1 {
				t.Errorf("%s (skipped: %v, answer %d): ended %v, %d screens open", name, skip, answer+1, done, len(g.stack))
			}
		}
	}
}

// Every board of the game can be drawn on a farm that has a bit of everything, and no letter on it is missing.
func TestScreens(t *testing.T) {
	g := load(t)
	names := strings.Fields(`play title wake bag ship chest rack fridge calendar folk pause keys sleep morning tv stock:0 stock:8 litter:cho litter:meo litter:ngua naming:bo
		trai_ga:0 trai_ga:1 trai_ga:2 trai_bo:0 trai_bo:1 trai_bo:2 nha_ong nha_det notices giving:cau giving:dinh giving:ben family promises market catch:0 catch:1 catch:2 catch:3
		race:2 race:-1 bets exchange smith:0 smith:1 carpenter:0 carpenter:1 carpenter:2 cook try served:pho_nam jars attic placing:0 pond records lift:mo_ho years parade`)
	for id, sh := range g.DB.Shops {
		if len(sh.Groups) > 0 { // the others sell what they do, not things
			names = append(names, "shop:"+id)
		}
	}
	for _, f := range g.DB.Feasts {
		if f.Game != "" && f.Game != "dua" {
			names = append(names, "contest:"+f.ID)
		}
	}
	for i, f := range g.DB.Leaves {
		names = append(names, fmt.Sprint("album:", i), fmt.Sprintf("album:%d:0", i), fmt.Sprintf("album:%d:%d", i, len(f.IDs)-1))
	}
	for _, e := range g.DB.Ends {
		names = append(names, "finale:"+e.ID)
	}
	for _, n := range names {
		for _, day := range []int{20, 299} {
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Money, s.Min = day, 90000, 600
			s.Count["mo_dau"], s.Count["nha"], s.Count["sau:mo_ho"] = 1, 3, 40
			for _, k := range g.DB.KindL {
				b := s.Join(k.ID, k.CoatL[0], k.Names[0], k.Grow+5)
				b.Pts = 700
			}
			for _, id := range []string{"go", "da", "trung", "pho_nam", "bi_do", "ca_kho", "quang_bac", "can_cau"} {
				s.Add(id, 20, 0)
			}
			for _, p := range g.DB.Folk {
				s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 640
			}
			for _, f := range g.DB.Leaves {
				for i, id := range f.IDs {
					if i%2 == 0 {
						s.Count[map[string]string{"cay": "gat:", "ca": "bat:", "khoang": "dao:", "mon": "nau:", "con_trung": "bat:", "hai_luom": "gap:", "chuyen": "chuyen_lan:"}[f.ID]+id] = 3
					}
				}
			}
			s.Rooms = append(s.Rooms, sim.Placed{ID: g.DB.FurnL[0].ID, X: 90, Y: 120})
			if day > 100 {
				s.Wife = &sim.Wife{ID: "man", Day: 90, Mood: 80}
				s.Kids = []*sim.Kid{{Name: "Na", Girl: true, Mum: "man", Born: 40}}
			}
			g.Farm(s)
			clear(g.A.F.Lost)
			g.Peek(n)
			for range 90 {
				k, _ := g.Help()
				g.Update(Input{Held: k})
				g.Draw()
			}
			for c := range g.A.F.Lost {
				t.Errorf("%s: no letter %q", n, c)
			}
		}
	}
}

// Who plays with the mouse alone clicks on the picture of a door, not on the step before it: every door of every map must answer.
func TestDoorsByMouse(t *testing.T) {
	g := load(t)
	for id, m := range world.New(g.DB, sim.New(g.DB, "Vũ", "Heo May", 3)).Maps {
		for i, d := range m.Doors {
			for _, at := range [][2]int{{d.W / 2, d.H / 2}, {d.W / 2, -10}, {2, -18}} {
				if d.Edge && at[1] < 0 {
					continue
				}
				s := sim.New(g.DB, "Vũ", "Heo May", 3)
				s.Day, s.Min, s.Count["mo_dau"] = 12, 600, 1
				g.Farm(s)
				g.Peek("play")
				b := &g.W.Me
				x, y := float64(d.X+at[0]), float64(d.Y+at[1])
				cx, cy := float64(d.X+d.W/2), float64(d.Y+d.H/2)
				b.Map = id
				for away := 60.0; away > 12 && (away == 60 || !m.Free(b.X, b.Y)); away -= 4 { // some steps inside, where nothing stands
					switch {
					case !d.Edge:
						b.X, b.Y = cx, cy+away
					case d.H > d.W:
						b.X, b.Y = cx+math.Copysign(away, float64(m.W*8)-cx), cy
					default:
						b.X, b.Y = cx, cy+math.Copysign(away, float64(m.H*8)-cy)
					}
				}
				if d.To == "mo_ho" { // out on the ice
					s.Day = 300
				}
				if g.W.Real(d.To) == "" { // not built yet
					continue
				}
				for _, a := range g.W.Folk {
					a.Away = true
				}
				for range 90 {
					g.Update(Input{})
				}
				g.Draw()
				k := float64(g.Scale) / float64(g.ViewZ)
				g.Update(Input{Click: true, Held: BOk, MX: int((x - g.cam[0]) / k), MY: int((y - g.cam[1]) / k)})
				n := 0
				for ; n < 240 && b.Map == id && g.Top() == g.stack[0]; n++ {
					g.Update(Input{})
				}
				if n == 240 {
					t.Errorf("%s: door %d to %s stays unopened when clicked at %v: %v %v way %v cam %v k %v", id, i, d.To, at, b.X, b.Y, g.Top().(*play).way, g.cam, k)
				}
			}
		}
	}
}

// A click on anybody in a shop, also behind the counter, must end in a talk or in the shop's list.
func TestShopsByMouse(t *testing.T) {
	g := load(t)
	for id, sh := range g.DB.Shops {
		for _, day := range []int{12, 15} { // each rests on another day
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Min, s.Count["mo_dau"] = day, 600, 1
			g.Farm(s)
			if g.W.Maps[id] == nil || !s.Open(sh) {
				continue
			}
			enter := func() {
				g.Farm(s)
				g.Peek("play")
				g.W.Place(id, "cua")
				for range 60 {
					g.Update(Input{})
				}
				g.Draw()
			}
			enter()
			for i := range g.W.Here(id) {
				enter()
				a, k := g.W.Here(id)[i], float64(g.Scale)/float64(g.ViewZ)
				g.Update(Input{Click: true, Held: BOk, MX: int((a.X - g.cam[0]) / k), MY: int((a.Y - 14 - g.cam[1]) / k)})
				n := 0
				for ; n < 400 && g.Top() == g.stack[0]; n++ {
					g.Update(Input{})
				}
				if n == 400 {
					t.Errorf("%s: a click on %s at %v %v ends at %v %v without a word", id, a.P.ID, a.X, a.Y, g.W.Me.X, g.W.Me.Y)
				}
			}
		}
	}
}

// The rod and the net work with the mouse alone: a click on water casts, a click on an insect strikes at it.
func TestRodAndNetByMouse(t *testing.T) {
	g := load(t)
	start := func(id, tool string, x, y float64) *play {
		s := sim.New(g.DB, "Vũ", "Heo May", 3)
		s.Day, s.Min, s.Count["mo_dau"] = 12, 600, 1
		s.Add(tool, 1, 0)
		g.Farm(s)
		g.Peek("play")
		p := g.stack[0].(*play)
		p.slot = 6
		if p.hand(g).ID != tool {
			t.Fatalf("%s is not in the seventh place of the bag", tool)
		}
		g.W.Me.Map, g.W.Me.X, g.W.Me.Y = id, x, y
		for _, a := range g.W.Folk {
			a.Away = true
		}
		for range 60 {
			g.Update(Input{})
		}
		g.Draw()
		return p
	}
	click := func(x, y float64) {
		k := float64(g.Scale) / float64(g.ViewZ)
		g.Update(Input{Click: true, Held: BOk, MX: int((x - g.cam[0]) / k), MY: int((y - g.cam[1]) / k)})
	}
	waters := map[string]string{"ben_thuyen": "tu_lang_giua", "nui": "tu_lang_giua", "rung": "tu_xom_tren", "nong_trai": "nha_minh"} // where one comes in
	maps := world.New(g.DB, sim.New(g.DB, "Vũ", "Heo May", 3)).Maps
	for id, gate := range waters {
		m, n, ok := maps[id], 0, 0
		in := m.Places[gate]
		for y := 100; y < m.H*16-100 && n < 10; y += 24 {
			for x := 200; x < m.W*16-200 && n < 10; x += 40 {
				if m.Water(x, y) == "" || !m.Free(float64(x), float64(y-60)) || m.Path(world.Pt{X: in.X, Y: in.Y}, world.Pt{X: float64(x), Y: float64(y - 60)}) == nil {
					continue
				}
				n++
				p := start(id, "can_cau", float64(x), float64(y-60))
				click(float64(x), float64(y))
				for i := 0; i < 200 && p.rod == nil; i++ {
					g.Update(Input{})
				}
				if p.rod != nil {
					ok++
				}
			}
		}
		if n == 0 || ok < n {
			t.Errorf("%s: %d of %d clicks on water cast a line", id, ok, n)
		}
	}
	for _, off := range [][2]float64{{20, 0}, {-90, 30}, {0, 80}} {
		p := start("nui", "vot", maps["nui"].Places["mo"].X, maps["nui"].Places["mo"].Y)
		x, y := g.W.Me.X+off[0], g.W.Me.Y+off[1]
		g.bugs.l = []*bug{{b: g.DB.BugL[0], x: x, y: y}}
		click(x, y)
		struck := false
		for range 200 {
			g.Update(Input{})
			struck = struck || p.act > 0 && p.tool == "vot"
		}
		if !struck {
			t.Errorf("a click on an insect %v away does not swing the net", off)
		}
	}
}
