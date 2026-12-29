package scene

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/data"
	"heomay/internal/sim"
	"heomay/internal/world"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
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
		known["co_"+k.ID], known["sap_"+k.ID], known["lua_"+k.ID] = true, true, true
	}
	for _, cmds := range g.DB.Cuts { // what the diary can say the neighbours may repeat
		for _, l := range cmds {
			if n, ok := strings.CutPrefix(l, "so "); ok {
				known[strings.Fields(n)[0]] = true
			}
		}
	}
	for _, r := range g.DB.Regulars {
		known["khach_quen."+r.ID] = true
	}
	for _, q := range g.DB.TraitL {
		known["nam_"+q.ID], known["nam_ngoai_"+q.ID], known["trat_"+q.ID] = true, true, true
	}
	for _, q := range g.DB.CustomL {
		known["le_"+q.ID], known["bo_"+q.ID], known["mom_"+q.ID] = true, true, true
	}
	for _, l := range g.DB.Strays {
		known["thu_cu."+l.No] = true
	}
	for _, a := range g.DB.Answers {
		known["hoi_am."+a.ID] = a.Diary != ""
	}
	text := func(who, s string) {
		q := g.Fill(nil, strings.NewReplacer("{toi}", "", "{ban}", "", "{Toi}", "", "{Ban}", "", "{mon}", "", "{gia}", "", "{thu}", "", "{me}", "", "{chu}", "", "{Ai}", "", "{ai}", "", "{o_dau}", "", "{cho}", "", "{Mon}", "", "{that}", "", "{That}", "", "{hen}", "", "{n1}", "", "{n2}", "", "{n}", "", "{le}", "", "{le_cu}", "", "{nguoi}", "").Replace(s))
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
		passing := p.Guest && len(p.Plans) == 0 && has["gap"] == 0 // comes for a feast only: the rest of what he says is in data/hoi
		if !passing && (has["gap"] != 1 && p.Kind != "than" || len(p.Lines) < 7) || has["thich"] == 0 || has["ghet"] == 0 {
			t.Errorf("%s has too little to say: %v", p.ID, has)
		}
	}
	for _, q := range g.DB.TraitL {
		text(q.ID, q.Name+q.Sign+q.Guess.Text)
	}
	for k, n := range g.DB.YearNames {
		if text(k, n); g.A.F.Width(n) > 200 {
			t.Errorf("%s: the page is too narrow for: %s", k, n)
		}
	}
	for _, q := range g.DB.CustomL {
		text(q.ID, q.Name+q.Word)
		for _, l := range append(append(append([]data.Line{}, q.Plea...), q.Good...), q.Bad...) {
			if text(q.ID, l.Text); len(g.A.F.Wrap(g.Fill(nil, l.Text), 580)) > 3 {
				t.Errorf("%s: too long: %s", q.ID, l.Text)
			}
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

// unseen says where the speaker of a scene stands if he cannot be seen: beside the picture, behind the board or his portrait.
func unseen(g *Game) string {
	q, talks := g.Top().(*talk)
	if !talks || q.who == nil || len(g.stack) < 2 {
		return ""
	}
	c, ok := g.stack[len(g.stack)-2].(*cut)
	if !ok || c.still != nil || c.actor(q.who.ID) == nil {
		return ""
	}
	c.cam, c.trip, c.zoom, c.up = c.want, nil, c.reach(g)/float64(g.Scale), 1 // when the camera has arrived
	g.Draw()
	a := c.actor(q.who.ID)
	if x, y := g.board(a.X, a.Y-14); x < 8 || x < 150 && y > 76 || x > 632 || y < 20 || y > 262 {
		return fmt.Sprintf("%s speaks unseen at %d, %d: %s", a.P.ID, x, y, q.pages[0][0])
	}
	return ""
}

// Every scene must come to its end with every answer, played through as well as skipped, show whoever speaks, and leave
// nobody on the stack.
func TestCutsEnd(t *testing.T) {
	g := load(t)
	g.Scale = 3 // a screen of 1920x1080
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
		times := 1
		if name == "bia_ghep" {
			times = 8
		}
		for i := range 2 * answers * times {
			skip, answer := i%2 == 1, i/2%answers
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day, s.Money, s.Stam, s.Fodder = 130, 90000, s.StamMax, 200
			for _, id := range []string{"go", "da", "gung", "quang_dong", "ruou_nep", "com_nam", "thit_heo", "trong_dong", "gao"} {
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
			for n := range i / (2 * answers) { // the old stone: as many pieces as there are stories about putting them up
				s.Do("manh", fmt.Sprint(8-n))
			}
			for _, m := range g.DB.Mishaps {
				if m.ID == name {
					s.Hold(m.Feasts[i%len(m.Feasts)], "", name, false)
				}
			}
			g.Farm(s)
			g.Reset(newPlay())
			v := who[name]
			if v == nil {
				v = map[string]string{"em": "suong", "re": "kien", "ket": "them_nam"}
			}
			done := false
			g.CutWith(name, v, func() { done = true })
			var top Scene
			for n := 0; !done && n < 30000; n++ {
				if top != g.Top() && !skip {
					if top = g.Top(); unseen(g) != "" {
						t.Errorf("%s: %s", name, unseen(g))
					}
				}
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

// Whatever can be used with the button can be used by clicking on it: on its foot, on its middle and near its top, on the
// water of the pond, on the sign of a building site, on the boat. First in a young village, then with everything built.
func TestThingsByMouse(t *testing.T) {
	g := load(t)
	old := spots
	defer func() { spots = old }()
	more := map[string][][3]float64{ // where else: from the place, 0 = in the young village only, 1 = in the other, 2 = in both
		"ao": {{0, -40, 2}, {30, -50, 2}}, "suoi": {{0, -40, 2}, {40, -30, 2}}, "xuong": {{0, -40, 2}}, "chuong1": {{18, -18, 2}}, "chuong2": {{18, -18, 2}}, "chuong3": {{18, -18, 2}},
		"nha_khach": {{0, -10, 0}, {33, 0, 0}}, "cau_gay": {{-15, 50, 0}}, "ra_dao": {{-8, 0, 0}, {55, 10, 1}}, "ben": {{57, 13, 1}},
	}
	for built := range 2 {
		for id, l := range old {
			for i, sp := range l {
				s := sim.New(g.DB, "Vũ", "Heo May", 3)
				s.Day, s.Min, s.Count["mo_dau"], s.Count["ghep_bia"] = 12, 600, 1, 1<<6
				for _, w := range g.DB.Publics {
					s.Count["lang:"+w.ID] = built
				}
				spots = old
				g.Farm(s)
				g.Peek("play")
				m := g.W.Maps[id]
				if m == nil {
					continue
				}
				q, ok := m.Places[sp.at]
				if twice := slices.ContainsFunc(l, func(a act) bool { return a.at == sp.at && a.text(g) != "" }); !ok || twice && sp.text(g) == "" {
					continue
				}
				at := []world.Pt{{X: q.X + world.DX[q.Dir]*12, Y: q.Y + world.DY[q.Dir]*14}}
				if o, ok := g.thing(m, q); ok {
					x, y, w, h := g.box(m, o)
					at = append(at, world.Pt{X: x + w/2, Y: y + h/2}, world.Pt{X: x + w/2, Y: y + h/5})
				}
				for _, o := range more[sp.at] {
					if o[2] == 2 || int(o[2]) == built {
						at = append(at, world.Pt{X: q.X + o[0], Y: q.Y + o[1]})
					}
				}
				hit := false
				mine := slices.Clone(l)
				mine[i].do = func(*Game, *play) { hit = true }
				if sp.text(g) == "" {
					mine[i].text = say("x")
				}
				spots = map[string][]act{id: mine}
				for _, c := range at {
					hit = false
					g.W.Place(id, sp.at)
					b := &g.W.Me
					for _, o := range [][2]float64{{0, 40}, {30, 30}, {-30, 30}, {40, 0}, {-40, 0}, {0, 20}, {20, 8}, {-20, 8}, {0, 0}} {
						if b.X, b.Y = q.X+o[0], q.Y+o[1]; m.Free(b.X, b.Y) && g.W.Way(q.X, q.Y) != nil {
							break
						}
					}
					for _, a := range g.W.Folk {
						a.Away = true
					}
					g.W.Herd = nil
					for range 60 {
						g.Update(Input{})
					}
					if g.Top() != g.stack[0] {
						t.Fatalf("%s: %+v is in the way", id, g.Look())
					}
					g.Draw()
					k := float64(g.Scale) / float64(g.ViewZ)
					mx, my := int((c.X-g.cam[0])/k), int((c.Y-g.cam[1])/k)
					if g.walker().hits.at(mx, my) >= 0 { // under the clock or the tools
						continue
					}
					g.Update(Input{Click: true, Held: BOk, MX: mx, MY: my})
					for n := 0; n < 240 && !hit; n++ {
						g.Update(Input{})
					}
					if !hit {
						t.Errorf("built %d, %s: a click at %.0f %.0f from %s ends at %.0f %.0f", built, id, c.X-q.X, c.Y-q.Y, sp.at, b.X-q.X, b.Y-q.Y)
					}
				}
			}
		}
	}
	// the new bridge is there to be crossed, not to be read about
	spots = old
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Min, s.Count["mo_dau"], s.Count["lang:cau"] = 12, 600, 1, 1
	g.Farm(s)
	g.Peek("play")
	g.W.Place("xom_nghe", "cau_gay")
	b, x := &g.W.Me, g.W.Me.X
	for range 60 {
		g.Update(Input{})
	}
	g.Draw()
	k := float64(g.Scale) / float64(g.ViewZ)
	g.Update(Input{Click: true, Held: BOk, MX: int((x + 90 - g.cam[0]) / k), MY: int((b.Y - g.cam[1]) / k)})
	for range 240 {
		g.Update(Input{})
	}
	if math.Abs(b.X-x-90) > 12 {
		t.Errorf("a click on the bridge ends %.0f steps on it instead of 90", b.X-x)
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

// Two daughters are not the image of one another, nor are two sons, and all of them have been painted.
func TestSiblings(t *testing.T) {
	g := load(t)
	for _, mum := range g.DB.Folk {
		if !mum.Love {
			continue
		}
		for girl := range 2 {
			for _, age := range []int{150, 300} { // on unsteady legs, and all over the village
				s := sim.New(g.DB, "Vũ", "Heo May", 3)
				s.Day = 400
				for range 2 {
					s.Kids = append(s.Kids, &sim.Kid{Name: "Na", Girl: girl == 1, Mum: mum.ID, Born: s.Day - age})
				}
				a, b := s.KidPerson(0), s.KidPerson(1)
				_, one := g.A.rows[a.Face()]
				_, two := g.A.rows[b.Face()]
				if a.Face() == b.Face() || !one || !two {
					t.Errorf("%s: %q %v and %q %v", mum.ID, a.Face(), one, b.Face(), two)
				}
			}
		}
	}
}

// Every letter in the code and in the data has its picture in the font.
func TestLetters(t *testing.T) {
	g := load(t)
	look := func(where string, n int, s string) {
		for _, r := range s {
			if r > ' ' && !g.A.F.Has(string(r)) {
				t.Errorf("%s:%d: the font has no %q", where, n, r)
			}
		}
	}
	files, _ := filepath.Glob("*.go")
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				s, _ := strconv.Unquote(l.Value)
				look(p, set.Position(l.Pos()).Line, s)
			}
			return true
		})
	}
	filepath.WalkDir("../../data", func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			for i, l := range strings.Split(string(b), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(l), "#") {
					look(p, i+1, l)
				}
			}
		}
		return nil
	})
}

// Every sheet can be put away with the mouse alone, by its mark and by a click beside it, and not by a click on its frame. His
// own face opens the pause, his money the book.
func TestSheetsByMouse(t *testing.T) {
	g := load(t)
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Min, s.Count["mo_dau"], s.Count["sau:mo_thac"] = 130, 600, 1, 40
	for _, k := range []string{"ga", "bo"} {
		s.Join(k, g.DB.Kinds[k].CoatL[0], "Mơ", 99)
	}
	click := func(x, y int) {
		g.Update(Input{Click: true, Moved: true, Held: BOk, MX: x, MY: y})
		for range 30 { // the village fades in again
			g.Update(Input{MX: x, MY: y})
		}
	}
	beside := 0
	for _, what := range []string{"bag", "ship", "chest", "rack", "fridge", "calendar", "folk", "pause", "keys", "shop:tap_hoa", "stock", "notices", "giving:cau", "family",
		"promises", "album:0", "album:1", "album:3", "album:6", "years", "bets", "exchange", "smith:0", "carpenter:1", "try", "jars", "attic", "pond", "records", "lift:mo_thac", "trai_ga:0", "nha_det:0"} {
		g.Farm(s)
		g.Peek(what)
		g.Update(Input{Moved: true, MX: 320, MY: 180})
		g.Draw()
		x, y, ok := g.shutter()
		if !ok {
			t.Errorf("%s (%T) has no mark to close it", what, g.Top())
			continue
		}
		// what can be chosen lies on the boards, however long the list has grown
		if l := reflect.ValueOf(g.Top()).Elem().FieldByName("hits"); l.IsValid() {
			for i := range l.Len() {
				at := func(n int) int { return int(l.Index(i).Field(n).Int()) }
				g.In.MX, g.In.MY = at(0)+at(2)/2, at(1)+at(3)-3
				if !slices.ContainsFunc(g.P.boards, func(b [4]int) bool {
					return g.In.MX > b[0] && g.In.MX < b[0]+b[2] && g.In.MY > b[1]-24 && g.In.MY < b[1]+b[3]
				}) {
					t.Errorf("%s: place %d at %d %d is not on its board", what, at(4), g.In.MX, g.In.MY)
				}
			}
		}
		if n := g.P.boards[0]; !slices.Contains([]string{"keys", "records", "attic", "lift:mo_thac"}, what) { // these go with any click
			top := g.Top()
			g.Update(Input{Click: true, Moved: true, Held: BOk, MX: n[0] + 1, MY: n[1] + n[3]/2})
			if g.Top() != top {
				t.Errorf("%s closes with a click on its frame", what)
				continue
			}
			g.Update(Input{})
		}
		if click(x, y); g.Top() != g.stack[0] {
			t.Errorf("%s stays open after a click on its mark at %d %d: %T", what, x, y, g.Top())
		}
		g.Peek(what)
		g.Draw()
		g.In.MX, g.In.MY = 2, 180
		if g.beside() {
			beside++
			if click(2, 180); g.Top() != g.stack[0] {
				t.Errorf("%s stays open after a click beside it: %T", what, g.Top())
			}
		}
	}
	if beside < 10 {
		t.Errorf("only %d sheets leave room for a click beside them", beside)
	}
	g.Farm(s)
	g.Peek("play")
	g.Update(Input{})
	g.Draw()
	click(30, 345)
	if _, ok := g.Top().(*pause); !ok {
		t.Errorf("a click on his face opens %T", g.Top())
	}
	g.Peek("play")
	g.Update(Input{})
	g.Draw()
	click(600, 20)
	if _, ok := g.Top().(*folk); !ok {
		t.Errorf("a click on his money opens %T", g.Top())
	}
	// a key that is drawn somewhere can be clicked on, and so can the word after it
	key := func(what string, b Btn) {
		g.Peek(what)
		g.Update(Input{Moved: true, MX: 320, MY: 180})
		g.Draw()
		for _, k := range g.P.caps {
			if k.name == g.keyName(b) {
				click(k.x+k.w-4, k.y+6)
				return
			}
		}
		t.Errorf("%s names no key for %d", what, b)
	}
	if key("chest", BPrev); g.Top().(*bag).mode != bagRack {
		t.Error("the tools are not to be had with the mouse")
	}
	key("chest", BNext)
	if _, ok := g.Top().(*attic); !ok {
		t.Errorf("the furniture in store is not to be had with the mouse: %T", g.Top())
	}
	if key("bag", BBack); g.Top() != g.stack[0] {
		t.Error("the bag stays open")
	}
	// a scene is skipped by clicking on the words that say so, also while somebody speaks
	for _, wait := range []int{5, 400} {
		g.Farm(s)
		g.Peek("cut:doan_nam::")
		for range wait {
			g.Update(Input{})
		}
		g.Draw()
		g.Update(Input{Click: true, Moved: true, Held: BOk, MX: 620, MY: 9})
		for n := 0; n < 60 && !g.Look().Ready && g.Top() != g.stack[0]; n++ {
			g.Update(Input{})
		}
		if q := g.Look(); g.Top() != g.stack[0] && len(q.Picks) == 0 {
			t.Errorf("after %d frames a click on the words does not skip the scene: %+v", wait, q)
		}
		g.Draw()
		g.Update(Input{Click: true, Moved: true, Held: BOk, MX: 620, MY: 9}) // once more, out of impatience
		g.Update(Input{})
		if q := g.Look(); len(q.Picks) == 0 {
			t.Errorf("after %d frames a second click there has given an answer: %+v", wait, q)
		}
	}
}

// On a market day a click on the goods of a stand is a word with whoever sells them, before and after the village makes room.
func TestStandsByMouse(t *testing.T) {
	g := load(t)
	n := 0
	for wide := range 2 {
		s := sim.New(g.DB, "Vũ", "Heo May", 3)
		s.Day, s.Min, s.Count["mo_dau"], s.Count["lang:cho"], s.Count["cho_chat"] = 46, 480, 1, wide, 1
		for !s.Market() {
			s.Day++
		}
		g.Farm(s)
		for i := range len(g.W.Booths) {
			g.Farm(s)
			g.Peek("play")
			b := g.W.Booths[i]
			a := g.W.ByID[b.Who]
			if a == nil || g.W.AtStand(a) == nil {
				continue
			}
			n++
			g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "lang_giua", float64(b.X), float64(b.Y+26)
			for _, q := range g.W.Folk {
				q.Away = q != a
			}
			for range 60 {
				g.Update(Input{})
			}
			g.Draw()
			k := float64(g.Scale) / float64(g.ViewZ)
			g.Update(Input{Click: true, Held: BOk, MX: int((float64(b.X) + 14 - g.cam[0]) / k), MY: int((float64(b.Y) - 14 - g.cam[1]) / k)})
			for n := 0; n < 200 && g.Top() == g.stack[0]; n++ {
				g.Update(Input{})
			}
			if g.Top() == g.stack[0] {
				t.Errorf("%d %s: a click on the goods of %s says nothing, he is at %.0f %.0f from the stand", wide, b.Spot, b.Who, g.W.Me.X-float64(b.X), g.W.Me.Y-float64(b.Y))
			}
		}
	}
	if n < 6 {
		t.Errorf("only %d stands to click on", n)
	}
}

// What is larger than its tile is meant wherever one clicks on it: the crown of a fruit tree, a boulder, a felled giant.
func TestFieldByMouse(t *testing.T) {
	g := load(t)
	for _, c := range []struct {
		k      uint8
		tool   string
		dx, dy float64 // from the middle of its tile
	}{{sim.Sapling, "cuoc", 0, 0}, {sim.Sapling, "cuoc", 0, -34}, {sim.Sapling, "cuoc", 16, -26}, {sim.Sapling, "cuoc", -16, -20},
		{sim.Boulder, "bua", 0, 0}, {sim.Boulder, "bua", 18, 2}, {sim.Boulder, "bua", -18, -2}, {sim.Boulder, "bua", 0, -18},
		{sim.BigStump, "riu", 0, -20}, {sim.Rock, "bua", 15, 0}, {sim.Bare, "cuoc", 0, 0}, {sim.Tilled, "", 0, 0}} {
		s := sim.New(g.DB, "Vũ", "Heo May", 3)
		s.Day, s.Min, s.Count["mo_dau"] = 12, 600, 1
		for i := range s.Tiles {
			s.Tiles[i] = sim.Tile{}
		}
		pl := s.Plot("nong_trai")
		tx, ty := pl.X+pl.W/2, pl.Y+pl.H/2
		q := pl.At(tx, ty)
		if q.K = c.k; c.k == sim.Sapling {
			q.Crop, q.Age, q.Ripe = "trai_dao", 99, true
		}
		if c.k == sim.Tilled { // caterpillars, and nothing in his hand
			q.Crop, q.Wet, q.Bug = "cu_cai", true, true
		}
		if c.k == sim.Bare { // the ground beside a boulder
			pl.At(tx+1, ty).K = sim.Boulder
		}
		g.Farm(s)
		g.Peek("play")
		p := g.stack[0].(*play)
		p.slot = slices.IndexFunc(s.Bag, func(b sim.Stack) bool { return b.ID == c.tool })
		g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "nong_trai", float64(tx*16+8), float64(ty*16+60)
		g.W.Herd = nil
		for range 60 {
			g.Update(Input{})
		}
		g.Draw()
		k := float64(g.Scale) / float64(g.ViewZ)
		g.Update(Input{Click: true, Held: BOk, MX: int((float64(tx*16+8) + c.dx - g.cam[0]) / k), MY: int((float64(ty*16+8) + c.dy - g.cam[1]) / k)})
		hit := false
		for n := 0; n < 200 && !hit; n++ {
			g.Update(Input{})
			_, _, fx, fy := g.front()
			hit = c.k == sim.Sapling && !q.Ripe || c.k == sim.Tilled && !q.Bug || p.act > 0 && p.tool == c.tool && fx == tx && fy == ty
		}
		if !hit {
			t.Errorf("%d: a click %v %v from the middle of the tile does nothing with %q: he is at %.0f %.0f", c.k, c.dx, c.dy, c.tool, g.W.Me.X-float64(tx*16+8), g.W.Me.Y-float64(ty*16+8))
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

// An egg is laid under the bird that has been chosen, by button and by mouse; the last choice is the straw. She stays on it,
// and the bell still sends the others out and calls them home: hens and ducks, in both barns, in every basket.
func TestNest(t *testing.T) {
	g := load(t)
	for _, big := range []int{0, 1} {
		for o := range sim.Brood {
			for i, pick := range []int{1, 0, 2} { // the second bird, the first one, the straw
				kind, egg := "ga", "trung"
				if (o+i)%2 == 1 {
					kind, egg = "vit", "trung_vit"
				}
				s := sim.New(g.DB, "Vũ", "Heo May", 3)
				s.Day, s.Min, s.Weather, s.Count["mo_dau"], s.Count["xay:chuong_ga_lon"] = 12, 600, "nang", 1, big
				for _, n := range []string{"Mơ", "Tép"} {
					s.Join(kind, g.DB.Kinds[kind].CoatL[0], n, 20)
				}
				s.Add(egg, 3, 0)
				g.Farm(s)
				g.Peek("play")
				g.W.Place(s.Barn("chuong_ga"), fmt.Sprint("o", o+1))
				g.nest(g.walker(), o)
				q, ok := g.Top().(*chooser)
				if !ok || len(q.l) != 3 {
					t.Fatal("nobody is asked who shall sit")
				}
				g.Draw()
				if i == 1 { // by mouse
					h := q.hits[pick]
					g.Update(Input{Click: true, Moved: true, Held: BOk, MX: h.x + h.w/2, MY: h.y + h.h/2})
				} else {
					for range pick {
						g.Update(Input{Held: BRight})
						g.Update(Input{})
					}
					g.Update(Input{Held: BOk})
				}
				g.Update(Input{})
				n := s.Nests[o]
				if n.Days != g.DB.Kinds[kind].Hatch || pick < 2 && (n.Mom != s.Beasts[pick].Name || s.Beasts[pick].Nest != o+1) || pick == 2 && n.Mom != "" {
					t.Errorf("%s, barn %d, basket %d, choice %d: %+v, sitting %d %d", kind, big, o, pick, n, s.Beasts[0].Nest, s.Beasts[1].Nest)
				}
				if pick == 2 {
					continue
				}
				a, other := g.W.Of(s.Beasts[pick]), s.Beasts[1-pick]
				x, y := a.X, a.Y
				if h := g.Look(); h.Who != a || h.Hint != "Vuốt" {
					t.Errorf("%s, barn %d, basket %d: she sits before him and he is offered %q", kind, big, o, h.Hint)
				}
				g.Update(Input{Held: BOk})
				for range 30 {
					g.Update(Input{})
				}
				if h := g.Look(); !a.B.Petted || h.Who != a || h.Hint != "Xem" {
					t.Errorf("stroked: %v, then %q", a.B.Petted, h.Hint)
				}
				a.Rest(world.Standing, 60)
				for range 600 {
					g.Update(Input{})
				}
				if a.X != x || a.Y != y || a.Pose != world.Lying {
					t.Errorf("she has left her eggs: %v %v -> %v %v", x, y, a.X, a.Y)
				}
				for _, out := range []bool{true, false} {
					if g.W.Ring("chuong_ga"); other.Out != out || a.B.Out {
						t.Errorf("%s: the bell, out = %v: the other one %v, she %v", kind, out, other.Out, a.B.Out)
					}
				}
				g.W.Ring("chuong_ga")
				s.Beasts = append(s.Beasts, &sim.Beast{ID: 99, Kind: "cho", Coat: "vang", Name: "Ki", Age: 99, Tricks: map[string]int{"dan": 100}})
				if s.Min = sim.Gather; !other.Out {
					t.Error("not let out again")
				}
				if g.dusk(); other.Out {
					t.Error("the dog leaves them out because one sits on her eggs")
				}
			}
		}
	}
}

// A friend's herd is offered for a father; to give it up costs nothing.
func TestMate(t *testing.T) {
	g := load(t)
	for _, key := range []Btn{BOk, BBack} {
		s := sim.New(g.DB, "Vũ", "Heo May", 3)
		s.Day, s.Min, s.Count["mo_dau"] = 40, 600, 1
		s.Rel("ong_nghe").Pts = 500
		s.Flocks["ong_nghe:bo"] = []*sim.Beast{{Kind: "bo", Coat: "dom", Age: 200}, {Kind: "bo", Coat: "nau", Age: 200, Name: "Khoai"}}
		b := s.Join("bo", "vang", "Nâu", 90)
		b.Line = "" // hands down nothing but its own coat
		s.Add("thuoc_giong", 1, 0)
		g.Farm(s)
		g.Peek("play")
		g.W.Place("chuong_bo", "cua")
		g.mate(g.W.Of(b))
		q, ok := g.Top().(*chooser)
		if !ok || len(q.l) != 2 {
			t.Fatal("nothing to choose")
		}
		g.Draw()
		g.Update(Input{Held: BRight})
		g.Update(Input{})
		g.Update(Input{Held: key})
		if key == BOk && (b.Due == 0 || b.Calf.Coat != "nau" && b.Calf.Line != "nau" || s.Has("thuoc_giong") > 0) || key == BBack && (b.Due > 0 || s.Has("thuoc_giong") == 0) {
			t.Errorf("after key %d: calf %+v, due %d, %d doses", key, b.Calf, b.Due, s.Has("thuoc_giong"))
		}
	}
}

// Of two eggs on one spot the bag may have room for only one kind: that one is picked up, whichever lies nearer.
func TestEggThatFits(t *testing.T) {
	g := load(t)
	s := sim.New(g.DB, "Vũ", "Heo May", 3)
	s.Day, s.Count["mo_dau"] = 12, 1
	for i := range s.Bag {
		s.Bag[i] = sim.Stack{ID: "da", N: 99}
	}
	s.Bag[3] = sim.Stack{ID: "trung", N: 2}
	s.Eggs = []sim.Egg{{House: "chuong_ga", X: 100, Y: 150, ID: "trung_vit"}, {House: "chuong_ga", X: 103, Y: 153, ID: "trung"}}
	g.Farm(s)
	g.Peek("play")
	g.W.Place("chuong_ga", "cua")
	if e := g.egg(100, 147); e == nil || e.ID != "trung" {
		t.Errorf("offers %+v", e)
	}
	if e := g.egg(140, 147); e != nil {
		t.Errorf("reaches %+v from afar", e)
	}
	s.Bag[3] = sim.Stack{ID: "da", N: 99} // no room for either: the nearest is offered, and says so
	if e := g.egg(100, 147); e == nil || e.ID != "trung_vit" {
		t.Errorf("offers %+v", e)
	}
}

// Every dog and cat of the village: the player's own plays with it on three days, by button and by mouse; the young ones are born
// and can be seen; their owner speaks of them before and after, and one is chosen, or none.
func TestLitters(t *testing.T) {
	g := load(t)
	for i := range g.DB.Residents {
		r := &g.DB.Residents[i]
		if r.Name == "" {
			continue
		}
		s := sim.New(g.DB, "Vũ", "Heo May", uint64(i))
		s.Day, s.Count["mo_dau"], s.Rel(r.Owner).Met = 12, 1, true
		k := g.DB.Kinds[r.Kind]
		b := s.Join(r.Kind, k.CoatL[i%len(k.CoatL)], "Ki", 90)
		b.Pts, b.Out, b.Petted = 700, true, true
		find := func(ok func(*world.Animal) bool) *world.Animal {
			for _, a := range g.W.Herd {
				if ok(a) {
					return a
				}
			}
			t.Fatalf("%s is not to be seen on day %d", r.Name, s.Day)
			return nil
		}
		morning := func() {
			s.Min, s.Weather, s.Tomorrow = 600, "nang", "nang"
			g.Farm(s)
			g.Peek("play")
		}
		var notes []string
		for day := range 3 {
			morning()
			a := find(func(a *world.Animal) bool { return a.Of == r })
			for _, q := range g.W.Folk { // nobody stands in between
				q.Away = true
			}
			g.W.Place(r.Map, r.Spot) // with his own at his heels
			g.W.Me.Dir = world.Up
			g.Update(Input{})
			for i := 0; i < 900 && g.Look().Screen != "play"; i++ { // whoever wants to tell him something first
				g.Update(Input{Held: []Btn{0, BOk}[i%2]})
			}
			a.X, a.Y = g.W.Me.X, g.W.Me.Y-12
			a.Rest(world.Standing, 999)
			g.Update(Input{})
			if h := g.Look(); h.Who != a || h.Hint != "Vuốt" {
				t.Fatalf("%s: %q for %v", r.Name, h.Hint, h.Who)
			}
			if day == 1 { // by mouse
				g.Draw()
				z := float64(g.Scale) / float64(g.ViewZ)
				g.Update(Input{Click: true, Moved: true, Held: BOk, MX: int((a.X - g.cam[0]) / z), MY: int((a.Y - 6 - g.cam[1]) / z)})
			} else {
				g.Update(Input{Held: BOk})
			}
			for range 30 {
				g.Update(Input{})
			}
			if n := s.Count["choi:"+r.Name]; n != day+1 {
				t.Fatalf("%s: they have met %d times by day %d", r.Name, n, day+1)
			}
			if !slices.Contains(s.Noticed(k), r.Coat) || !slices.Contains(s.Noticed(k), b.Coat) {
				t.Errorf("the book has not noticed %s: %v", r.Name, s.Noticed(k))
			}
			notes = append(notes, g.msg[len(g.msg)-1].text)
			s.Day++
		}
		if notes[0] == notes[1] || notes[1] == notes[2] || !strings.Contains(notes[2], r.Name) || !strings.Contains(notes[0], "Ki") {
			t.Errorf("%s: %q", r.Name, notes)
		}
		l := s.Expecting(r.Kind)
		if l == nil {
			t.Fatalf("%s has no young", r.Name)
		}
		p := g.DB.People[r.Owner]
		said := false
		for range 60 {
			q := g.Words(p)
			said = said || strings.HasPrefix(q.Tags[0], "sap_") && strings.Contains(q.Text, r.Name) && !strings.Contains(q.Text, "{")
		}
		if !said || g.nursery(p, nil) {
			t.Errorf("%s does not tell of %s, or gives away what is not there yet", r.Owner, r.Name)
		}
		s.Day = l.Born
		morning()
		n := 0
		for _, a := range g.W.Herd {
			if a.Pup && a.Map == r.Map && a.Young && a.Words != "" && !strings.Contains(a.Words, "{") {
				n++
			}
		}
		if n != len(l.Pups) {
			t.Errorf("%d of %d young ones play by %s", n, len(l.Pups), r.Name)
		}
		ended := 0
		answer := func(pick int, then func()) { // the owner speaks, and the player takes the answer
			if !g.nursery(p, func() { ended++ }) || g.nursery(p, nil) {
				t.Fatalf("%s asks not once a day", r.Owner)
			}
			for g.Look().Screen == "talk" && !g.Look().Ready {
				g.Update(Input{})
			}
			for range pick {
				g.Update(Input{Held: BDown})
				g.Update(Input{})
			}
			g.Update(Input{Held: BOk})
			g.Update(Input{})
			then()
		}
		answer(1, func() {})
		if ended != 1 || s.Own(r.Kind) != 1 {
			t.Errorf("%s: refused, %d times over, %d of mine", r.Name, ended, s.Own(r.Kind))
		}
		s.Day++
		morning()
		answer(0, func() {
			g.Draw()
			g.Update(Input{Held: BBack}) // looks, and goes without one
			g.Update(Input{})
		})
		if ended != 2 || s.Own(r.Kind) != 1 {
			t.Errorf("%s: looked, %d times over, %d of mine", r.Name, ended, s.Own(r.Kind))
		}
		s.Day++
		morning()
		coat := l.Pups[1].Coat
		answer(0, func() {
			q, ok := g.Top().(*litter)
			if !ok || len(q.l) != n {
				t.Fatalf("no board for the young of %s", r.Name)
			}
			g.Draw()
			if i%2 == 0 {
				h := q.hits[1]
				g.Update(Input{Click: true, Moved: true, Held: BOk, MX: h.x + h.w/2, MY: h.y + h.h/2})
			} else {
				g.Update(Input{Held: BRight})
				g.Update(Input{})
				g.Update(Input{Held: BOk})
			}
			for range 30 {
				g.Update(Input{})
			}
			g.Update(Input{Held: BOk}) // the name that is offered
			g.Update(Input{})
			for i := 0; i < 400 && g.Look().Screen == "talk"; i++ {
				g.Update(Input{Held: []Btn{0, BOk}[i%2]})
			}
		})
		c := s.Beasts[len(s.Beasts)-1]
		if ended != 3 || s.Own(r.Kind) != 2 || c.Coat != coat || c.Mom != r.Name || c.Dad != "Ki" || c.Age != 2 || g.W.Of(c) == nil || len(l.Pups) != n-1 {
			t.Errorf("%s: %+v, %d times over", r.Name, c, ended)
		}
		s.Day++
		if g.nursery(p, nil) {
			t.Errorf("%s offers a third one", r.Owner)
		}
	}
}

// After a race his horse has a foal at ông Nghé's. It stays there, grows up, and then the two change places, by button and by
// mouse: the one he leads home is ridden at once, answers the whistle and runs the races.
func TestTwoHorses(t *testing.T) {
	g := load(t)
	for _, mouse := range []bool{false, true} {
		s := sim.New(g.DB, "Vũ", "Heo May", 5)
		s.Day, s.Count["mo_dau"], s.Count["xay:chuong_ngua"], s.Rel("ong_nghe").Met = 140, 1, 1, true
		a := s.Join("ngua", "nau", "Gió", 200)
		a.Pts = 600
		morning := func(w string) {
			s.Min, s.Weather, s.Tomorrow = 600, w, "nang"
			g.Farm(s)
			g.Peek("play")
			for _, q := range g.W.Folk {
				q.Away = true
			}
		}
		through := func() { // whatever is said, to its end
			for i := 0; i < 900 && g.Look().Screen != "play"; i++ {
				g.Update(Input{Held: []Btn{0, BOk}[i%2]})
			}
		}
		morning("nang")
		g.placed(a, stable[1], 4, func() {})
		through()
		l := s.Expecting("ngua")
		if l == nil || l.Mom != "Mây" || len(l.Pups) != 1 {
			t.Fatalf("no foal: %+v", l)
		}
		for l.Born > s.Day {
			morning("nang")
			if g.nursery(g.DB.People["ong_nghe"], nil) || g.W.Pup("ngua", l.Pups[0].Coat) != nil {
				t.Fatal("the foal is there too early")
			}
			mare := false
			for _, q := range g.W.Herd {
				mare = mare || q.B == nil && q.K.ID == "ngua" && q.Map == "xom_nghe"
			}
			if !mare {
				t.Fatal("the mare is not with ông Nghé")
			}
			s.Day++
		}
		morning("nang")
		if g.W.Pup("ngua", l.Pups[0].Coat) == nil || !g.nursery(g.DB.People["ong_nghe"], nil) {
			t.Fatal("no foal to be seen or to be had")
		}
		through()
		b := s.Beasts[len(s.Beasts)-1]
		if b.Kind != "ngua" || !b.Away || b.Mom != "Mây" || b.Dad != "Gió" || b.Name == "" || len(s.Litters) > 0 {
			t.Fatalf("%+v", b)
		}
		s.Day++
		g.Farm(s)
		g.Peek("play")
		if q := g.W.Of(b); q.Map != "xom_nghe" || !q.Young {
			t.Fatalf("the foal is on %s", q.Map)
		}
		b.Age = 121
		morning("mua")
		if !g.W.Of(b).Hid {
			t.Error("out in the rain")
		}
		morning("nang")
		b.Petted, b.Brushed = true, true
		q := g.W.Of(b)
		g.W.Place("xom_nghe", "san_bo")
		g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = 500, 712, world.Up
		q.X, q.Y = 500, 700
		q.Rest(world.Standing, 999)
		g.Update(Input{})
		if h := g.Look(); h.Who != q || h.Hint != "Dắt về" {
			t.Fatalf("%q for %v", h.Hint, h.Who)
		}
		if mouse {
			g.Draw()
			z := float64(g.Scale) / float64(g.ViewZ)
			g.Update(Input{Click: true, Moved: true, Held: BOk, MX: int((q.X - g.cam[0]) / z), MY: int((q.Y - 10 - g.cam[1]) / z)})
		} else {
			g.Update(Input{Held: BOk})
		}
		if g.Look().Screen != "talk" {
			t.Fatal("not asked")
		}
		through()
		for range 60 {
			g.Update(Input{})
		}
		if b.Away || !a.Away || g.W.Ride != q || g.W.Of(a).Map != "xom_nghe" {
			t.Fatalf("mouse %v: led home %v, the other away %v, he rides %v", mouse, !b.Away, a.Away, g.W.Ride)
		}
		s.Sleep(false)
		morning("nang")
		if g.W.Of(b).Map != "chuong_ngua" || g.W.Of(a).Map != "xom_nghe" || s.Pet("ngua") != b {
			t.Errorf("in the morning %s and %s", g.W.Of(b).Map, g.W.Of(a).Map)
		}
		g.W.Place("nong_trai", "cua")
		if why := g.W.Whistle(); why != "" || g.W.Of(b).Map != "nong_trai" {
			t.Errorf("the whistle: %q", why)
		}
	}
}
