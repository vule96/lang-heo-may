package data

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// Side is one of the eight things the village looks at after three years. data/hop_lang.txt
type Side struct {
	ID, Name, Icon, Who string
	Praise, Advice      string
	Says                []Line // the first tag is the mark from which it is said; rising
}

// End is one of the ways the three years can turn out.
type End struct{ ID, Name, Icon, When, Hint string }

// Leaf is a page of the collection book. data/suu_tam.txt
type Leaf struct {
	ID, Name, Icon string
	Half, Full     []Give
	Boon           string // what one can do for ever once the page is full

	IDs  []string // everything that belongs on it
	Goal int      // how much of it makes it full
}

// End finds a way the years can turn out.
func (d *DB) End(id string) *End {
	for _, e := range d.Ends {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// bind lists what belongs on every page.
func (d *DB) bind() {
	of := map[string][]string{}
	put := func(leaf, id string) {
		if !slices.Contains(of[leaf], id) {
			of[leaf] = append(of[leaf], id)
		}
	}
	for _, c := range d.CropL {
		if !c.Grass {
			put("cay", c.ID)
		}
	}
	for _, f := range d.FruitL {
		put("cay", f.ID)
	}
	for _, f := range d.FishL {
		put("ca", f.ID)
	}
	for _, i := range d.Items {
		if i.Mineral() {
			put("khoang", i.ID)
		}
	}
	slices.SortFunc(of["khoang"], func(a, b string) int { // the plain ones first
		return cmp.Or(cmp.Compare(d.Items[a].Price, d.Items[b].Price), cmp.Compare(a, b))
	})
	for _, q := range d.Dishes {
		put("mon", q.ID)
	}
	for _, b := range d.BugL {
		put("con_trung", b.ID)
	}
	for _, f := range d.Forage {
		put("hai_luom", f.ID)
	}
	for _, o := range d.OmenL {
		if o.Name != "" {
			put("chuyen", o.ID)
		}
	}
	for _, f := range d.Leaves {
		f.IDs, f.Goal = of[f.ID], len(of[f.ID])
		if f.ID == "chuyen" { // some of them hardly ever happen
			f.Goal = f.Goal * 3 / 4
		}
	}
}

func (d *DB) meet() error {
	b, err := fs.ReadFile(d.FS, "data/hop_lang.txt")
	if err != nil {
		return err
	}
	var s *Side
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l[1:], "|")
		for i := range q {
			q[i] = strings.TrimSpace(q[i])
		}
		key, text, ok := strings.Cut(l, ":")
		text = strings.TrimSpace(text)
		switch {
		case l[0] == '@' && len(q) == 4:
			s = &Side{ID: q[0], Name: q[1], Icon: q[2], Who: q[3]}
			d.Sides = append(d.Sides, s)
		case l[0] == '!' && len(q) == 5:
			d.Ends = append(d.Ends, &End{q[0], q[1], q[2], q[3], q[4]})
		case s == nil || !ok:
			return fmt.Errorf("hop_lang.txt:%d: %s", n+1, l)
		case key == "khen":
			s.Praise = text
		case key == "khuyen":
			s.Advice = text
		default:
			if _, err := strconv.Atoi(key); err != nil {
				return fmt.Errorf("hop_lang.txt:%d: %w", n+1, err)
			}
			q := Line{Tags: []string{key}, Text: text}
			if m, rest, ok := strings.Cut(text, " "); ok && m[0] == '~' {
				q.Mood, q.Text = m[1:], rest
			}
			s.Says = append(s.Says, q)
		}
	}
	if b, err = fs.ReadFile(d.FS, "data/suu_tam.txt"); err != nil {
		return err
	}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		if len(q) != 6 {
			return fmt.Errorf("suu_tam.txt:%d: %s", n+1, l)
		}
		for i := range q {
			q[i] = strings.TrimSpace(q[i])
		}
		f := &Leaf{ID: q[0], Name: q[1], Icon: q[2], Boon: q[5]}
		if f.Half, err = Gives(q[3]); err == nil {
			f.Full, err = Gives(q[4])
		}
		if err != nil {
			return fmt.Errorf("suu_tam.txt:%d: %w", n+1, err)
		}
		d.Leaves = append(d.Leaves, f)
	}
	d.bind()
	return nil
}

func (d *DB) checkMeet(add func(string, ...any)) {
	if len(d.Sides) != 8 || len(d.Ends) != 9 || len(d.Leaves) != 7 {
		add("hop_lang, suu_tam: %d sides, %d ends, %d pages", len(d.Sides), len(d.Ends), len(d.Leaves))
	}
	for _, s := range d.Sides {
		if d.People[s.Who] == nil || len(s.Says) != 3 || s.Praise == "" || s.Advice == "" {
			add("hop_lang: %s is not complete", s.ID)
		}
	}
	for _, e := range d.Ends {
		if d.Cuts["ket_"+e.ID] == nil {
			add("hop_lang: no scene ket_%s", e.ID)
		}
	}
	for _, f := range d.Leaves {
		if f.Goal == 0 {
			add("suu_tam: nothing belongs on %q", f.ID)
		}
		for _, g := range append(append([]Give{}, f.Half...), f.Full...) {
			if g.ID != "tien" && d.Items[g.ID] == nil {
				add("suu_tam: no item %q", g.ID)
			}
		}
	}
}
