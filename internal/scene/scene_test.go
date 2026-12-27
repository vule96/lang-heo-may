package scene

import (
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/data"
	"heomay/internal/sim"
	"io/fs"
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

// Every scene must come to its end, played through as well as skipped, and leave nobody on the stack.
func TestCutsEnd(t *testing.T) {
	g := load(t)
	who := map[string]map[string]string{}
	for _, q := range g.DB.Tales {
		who[q.ID] = map[string]string{"em": q.Who, "re": q.Suitor}
	}
	for name := range g.DB.Cuts {
		for _, skip := range []bool{false, true} {
			s := sim.New(g.DB, "Vũ", "Heo May", 3)
			s.Day = 130
			s.Count["nha"], s.Count["mo_dau"] = 3, 1
			s.Wife = &sim.Wife{ID: "man", Day: 20, Mood: 80}
			s.Kids = []*sim.Kid{{Name: "Na", Girl: true, Mum: "man", Born: 40}}
			g.Farm(s)
			g.Reset(newPlay())
			v := who[name]
			if v == nil {
				v = map[string]string{"em": "suong", "re": "kien"}
			}
			done := false
			g.CutWith(name, v, func() { done = true })
			for n := 0; !done && n < 30000; n++ {
				in := Input{}
				if n%2 == 0 {
					in.Held = BOk
				}
				if skip && n%2 == 0 && !g.Typing() {
					in.Held = BMenu
				}
				g.Update(in)
			}
			if !done || len(g.stack) != 1 {
				t.Errorf("%s (skipped: %v): ended %v, %d screens open", name, skip, done, len(g.stack))
			}
		}
	}
}
