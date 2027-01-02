package data

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// Tale is a scene that happens by itself when the player walks in at the right moment. data/canh/*.txt:
//
//	@id | who hearts | map | from-to | words that must hold     (rival>girl 200: how far those two have come)
type Tale struct {
	ID     string
	Who    string
	Suitor string // the other man, for the scenes of a couple
	Need   int    // hearts, or points of the couple
	Map    string
	By     bool // the map's name ends in "!": only the game itself starts it
	From   int  // minutes after midnight
	To     int
	When   []string
}

// Couple is a girl and the man who courts her too.
type Couple struct{ Girl, Man string }

// Favour is something a villager asks for on the board. data/nho_va.txt
type Favour struct {
	ID      string
	Who     string
	Item    string
	N       int
	To      string // a parcel for this person instead of things from the player
	Seasons []int  // empty = all year
	Hearts  int
	Pay     int
	Gift    string
	GiftN   int
	Days    int
	Ask     string
	Thanks  string
}

// Public is something the whole village builds together.
type Public struct {
	ID    string `json:"id"`
	Name  string `json:"ten"`
	Call  string `json:"goi"` // what it is called in the middle of a sentence
	Wood  int    `json:"go"`
	Stone int    `json:"da"`
	Cost  int    `json:"gia"`
	Days  int    `json:"ngay"`
	After string `json:"can"`  // what has to have happened before anybody thinks of it (sim.Fits)
	Extra bool   `json:"them"` // nice to have: the village is whole without it
	Desc  string `json:"mo_ta"`
	Done  string `json:"xong"`
}

// Chore is a wife's own way of helping. data/vo.json
type Chore struct {
	ID    string   `json:"id"`
	Water int      `json:"tuoi"` // fields she waters in the morning
	Feed  bool     `json:"cho_an"`
	Cook  []string `json:"mon"` // what may stand on the table
	Bring []string `json:"mang_ve"`
	Desc  string   `json:"mo_ta"`
}

func (d *DB) story() error {
	d.Cuts = map[string][]string{}
	files, err := fs.Glob(d.FS, "data/canh/*.txt")
	if err != nil {
		return err
	}
	for _, file := range files {
		b, err := fs.ReadFile(d.FS, file)
		if err != nil {
			return err
		}
		id := ""
		for n, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
				continue
			}
			bad := func(s string) error { return fmt.Errorf("%s:%d: %s: %s", path.Base(file), n+1, s, l) }
			if l[0] != '@' {
				if id == "" {
					return bad("no scene yet")
				}
				d.Cuts[id] = append(d.Cuts[id], l)
				continue
			}
			q := strings.Split(l[1:], "|")
			for i := range q {
				q[i] = strings.TrimSpace(q[i])
			}
			if id = q[0]; d.Cuts[id] != nil {
				return bad("twice")
			}
			d.Cuts[id] = []string{}
			if len(q) < 3 || q[1] == "" {
				continue
			}
			t := &Tale{ID: id, To: 26 * 60}
			w := strings.Fields(q[1])
			if len(w) != 2 {
				return bad("who and how much")
			}
			t.Who = w[0]
			if man, girl, ok := strings.Cut(w[0], ">"); ok {
				t.Suitor, t.Who = man, girl
			}
			if t.Need, err = strconv.Atoi(w[1]); err != nil {
				return bad("how much")
			}
			t.Map, t.By = strings.TrimSuffix(q[2], "!"), strings.HasSuffix(q[2], "!")
			if len(q) > 3 && q[3] != "" {
				from, to, _ := strings.Cut(q[3], "-")
				a, e1 := strconv.Atoi(from)
				z, e2 := strconv.Atoi(to)
				if e1 != nil || e2 != nil {
					return bad("hours")
				}
				t.From, t.To = a/100*60+a%100, z/100*60+z%100
			}
			if len(q) > 4 {
				t.When = strings.Fields(q[4])
			}
			d.Tales = append(d.Tales, t)
		}
	}
	for _, p := range d.Folk {
		if p.Rival != "" {
			d.Couples = append(d.Couples, Couple{p.ID, p.Rival})
		}
	}
	for name, v := range map[string]any{"lang": &d.Publics, "vo": &d.Chores} {
		if err := read(d.FS, "data/"+name+".json", v); err != nil {
			return err
		}
	}
	if err := d.favours(); err != nil {
		return err
	}
	if err := d.feasts(); err != nil {
		return err
	}
	if err := d.omens(); err != nil {
		return err
	}
	return d.meet()
}

func (d *DB) favours() error {
	b, err := fs.ReadFile(d.FS, "data/nho_va.txt")
	if err != nil {
		return err
	}
	d.Favour = map[string]*Favour{}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		if len(q) != 9 {
			return fmt.Errorf("nho_va.txt:%d: nine parts needed", n+1)
		}
		for i := range q {
			q[i] = strings.TrimSpace(q[i])
		}
		f := &Favour{Who: q[0], N: 1, Ask: q[7], Thanks: q[8]}
		what := strings.Fields(q[1])
		if to, ok := strings.CutPrefix(what[0], "giao:"); ok {
			f.To = to
		} else {
			f.Item = what[0]
			f.N, _ = strconv.Atoi(what[1])
		}
		f.ID = f.Who + "." + f.Item + f.To
		for _, s := range strings.Fields(q[2]) {
			for i, k := range SeasonID {
				if s == k {
					f.Seasons = append(f.Seasons, i)
				}
			}
		}
		f.Hearts, _ = strconv.Atoi(q[3])
		f.Pay, _ = strconv.Atoi(q[4])
		if g := strings.Fields(q[5]); len(g) == 2 {
			f.Gift = g[0]
			f.GiftN, _ = strconv.Atoi(g[1])
		}
		f.Days, _ = strconv.Atoi(q[6])
		d.FavourL = append(d.FavourL, f)
		d.Favour[f.ID] = f
	}
	return nil
}

func (d *DB) checkStory(add func(string, ...any)) {
	for _, t := range d.Tales {
		if d.People[t.Who] == nil || t.Suitor != "" && d.People[t.Suitor] == nil {
			add("scene %s: nobody called %q", t.ID, t.Who+t.Suitor)
		}
		if d.Maps[t.Map] == nil {
			add("scene %s: no map %q", t.ID, t.Map)
		}
		for _, w := range t.When {
			if id, ok := strings.CutPrefix(w, "canh:"); ok && d.Cuts[id] == nil {
				add("scene %s: comes after %q, which does not exist", t.ID, id)
			}
		}
	}
	for _, c := range d.Couples {
		if d.People[c.Man] == nil {
			add("%s: no rival %q", c.Girl, c.Man)
		}
	}
	for _, p := range d.Folk {
		for h := 2; p.Love && p.Kind != "than" && h <= 10; h += 2 { // without one of them her heart stands still for ever
			if d.Cuts[p.Scene(h)] == nil {
				add("%s: no scene %s", p.ID, p.Scene(h))
			}
		}
	}
	for _, f := range d.FavourL {
		if d.People[f.Who] == nil || f.To != "" && d.People[f.To] == nil {
			add("favour %s: nobody of that name", f.ID)
		}
		if f.To == "" && d.Items[f.Item] == nil || f.Gift != "" && d.Items[f.Gift] == nil {
			add("favour %s: no such thing", f.ID)
		}
		if f.N < 1 || f.Days < 1 || f.Pay < 1 {
			add("favour %s: needs numbers", f.ID)
		}
	}
	for _, c := range d.Chores {
		if p := d.People[c.ID]; p == nil || !p.Love {
			add("vo.json: %q cannot be married", c.ID)
		}
		for _, i := range append(append([]string{}, c.Cook...), c.Bring...) {
			if d.Items[i] == nil {
				add("vo.json %s: no %q", c.ID, i)
			}
		}
	}
	sort.SliceStable(d.Tales, func(i, j int) bool { return d.Tales[i].Need < d.Tales[j].Need })
}
