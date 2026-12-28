package data

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

// No feast is held twice in the same way. data/hoi/*.txt has what one year can make of it: a theme, a visitor, something that
// goes wrong, and what is remembered a year later. The format stands on top of data/hoi/de.txt.

// Theme is what one year makes of a feast: other rules and other words. What is left empty stays as it always is.
type Theme struct {
	ID, Feast, Name string
	When            []string
	Knobs           map[string]string // what the game of the feast does differently
	News, Ask, Rule string
	Open            []Line
	First, Next     Line
	Last, After     Line
	Lines, Talk     []Line   // at the feast; and in the days before it. Tag 0 = who
	Verses          []string // of the play or the song of the year
	Notes, Pic      string   // its melody; who swims by in the play
	Prize           [3][]Give
}

// Visitor is somebody who only comes for the feasts.
type Visitor struct {
	ID     string
	Feasts []string
	When   []string
	Knobs  map[string]string
	Lines  []Line            // tag 0 = the feast or *, tag 1 = "lai" for whoever has met him before
	Talk   []Line            // what the village says before he comes
	Rule   map[string]string // what he adds to the rules of a feast
}

// Mishap is something that goes wrong in the middle of a feast: a scene of its name.
type Mishap struct {
	ID     string
	Feasts []string
	When   []string
	From   int // not before this minute: some things need the dark
}

// Echo is what the host remembers of last year. Key: nhat nhi thua xem vang, or mishap.how
type Echo struct {
	Feast, Key string
	Line
}

// Knob is a number that a year's rules change, def where they do not.
func (f *Feast) Knob(k string, def float64) float64 {
	if v, err := strconv.ParseFloat(f.Knobs[k], 64); err == nil {
		return v
	}
	return def
}

// knobs reads "che gio=1.2"; a word alone stands for 1.
func knobs(s string) map[string]string {
	m := map[string]string{}
	for _, w := range strings.Fields(s) {
		k, v, ok := strings.Cut(w, "=")
		if !ok {
			v = "1"
		}
		m[k] = v
	}
	return m
}

func (d *DB) fairs() error {
	d.Theme = map[string]*Theme{}
	files, err := fs.Glob(d.FS, "data/hoi/*.txt")
	if err != nil {
		return err
	}
	for _, file := range files {
		read := map[string]func(*block) error{"khach": d.readVisitor, "truc_trac": d.readMishap, "du_am": d.readEcho}[strings.TrimSuffix(path.Base(file), ".txt")]
		if read == nil {
			read = d.readTheme // de.txt, roi.txt, hat.txt
		}
		if err := d.blocks(file, read); err != nil {
			return err
		}
	}
	if err := d.bazaar(); err != nil {
		return err
	}
	return d.voyages()
}

// blocks reads a file of head lines, "@one | two | three", each with lines under it.
func (d *DB) blocks(file string, read func(*block) error) error {
	b, err := fs.ReadFile(d.FS, file)
	if err != nil {
		return err
	}
	var q *block
	finish := func() error {
		if q == nil {
			return nil
		}
		if err := read(q); err != nil {
			return fmt.Errorf("%s:%d: %w", file, q.at, err)
		}
		return nil
	}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		if l[0] == '@' {
			if err := finish(); err != nil {
				return err
			}
			h := strings.Split(l[1:], "|")
			for i := range h {
				h[i] = strings.TrimSpace(h[i])
			}
			for len(h) < 4 {
				h = append(h, "")
			}
			q = &block{at: n + 1, head: h}
			continue
		}
		if q == nil {
			return fmt.Errorf("%s:%d: nothing has begun yet", file, n+1)
		}
		q.l = append(q.l, l)
	}
	return finish()
}

// block is a head line and what stands under it.
type block struct {
	at   int
	head []string
	l    []string
}

func (d *DB) readTheme(q *block) error {
	feast, _, ok := strings.Cut(q.head[0], ".")
	t := &Theme{ID: q.head[0], Feast: feast, When: strings.Fields(q.head[1]), Knobs: knobs(q.head[2])}
	if !ok || d.Theme[t.ID] != nil {
		return fmt.Errorf("feast.theme, once: %s", t.ID)
	}
	for _, l := range q.l {
		k, text, ok := strings.Cut(l, ": ")
		if !ok {
			return fmt.Errorf("key: words, not %s", l)
		}
		v := said(text)
		switch who, tag, _ := strings.Cut(k, " "); who {
		case "ten":
			t.Name = text
		case "tin":
			t.News = text
		case "mo":
			t.Open = append(t.Open, v)
		case "moi":
			t.Ask = text
		case "luat":
			t.Rule = text
		case "nhat":
			t.First = v
		case "nhi":
			t.Next = v
		case "thua":
			t.Last = v
		case "roi":
			t.After = v
		case "giai":
			if len(tag) != 1 || tag < "1" || tag > "3" {
				return fmt.Errorf("giai 1, 2 or 3: %s", l)
			}
			g, err := Gives(text)
			if err != nil {
				return err
			}
			t.Prize[tag[0]-'1'] = g
		case "nhac":
			t.Notes = strings.ReplaceAll(text, " ", "")
		case "hinh":
			t.Pic = text
		case "ban", "loi":
			if d.People[tag] == nil && (who == "ban" || tag != "tre" && tag != "lon" && tag != "gia") {
				return fmt.Errorf("who says that? %s", l)
			}
			v.Tags = []string{tag}
			if who == "ban" {
				t.Talk = append(t.Talk, v)
			} else {
				t.Lines = append(t.Lines, v)
			}
		default:
			if n, err := strconv.Atoi(who); err != nil || n != len(t.Verses)+1 {
				return fmt.Errorf("what is this? %s", l)
			}
			t.Verses = append(t.Verses, text)
		}
	}
	d.Theme[t.ID] = t
	d.ThemeL = append(d.ThemeL, t)
	return nil
}

func (d *DB) readVisitor(q *block) error {
	v := &Visitor{ID: q.head[0], Feasts: strings.Fields(q.head[1]), When: strings.Fields(q.head[2]), Knobs: knobs(q.head[3]), Rule: map[string]string{}}
	for _, l := range q.l {
		k, text, ok := strings.Cut(l, ": ")
		w := strings.Fields(k)
		if !ok || len(w) != 2 {
			return fmt.Errorf("loi|lai|luat feast, or ban who: %s", l)
		}
		s := said(text)
		switch s.Tags = []string{w[1]}; w[0] {
		case "lai":
			s.Tags = append(s.Tags, "lai")
			v.Lines = append(v.Lines, s)
		case "loi":
			v.Lines = append(v.Lines, s)
		case "ban":
			if d.People[w[1]] == nil {
				return fmt.Errorf("who says that? %s", l)
			}
			v.Talk = append(v.Talk, s)
		case "luat":
			v.Rule[w[1]] = text
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	d.Visitors = append(d.Visitors, v)
	return nil
}

func (d *DB) readMishap(q *block) error {
	m := &Mishap{ID: q.head[0], Feasts: strings.Fields(q.head[1]), When: strings.Fields(q.head[2])}
	if !strings.HasPrefix(m.ID, "hong_") || d.Cuts[m.ID] != nil {
		return fmt.Errorf("a new name that begins with hong_, not %s", m.ID)
	}
	d.Cuts[m.ID] = q.l
	d.Mishaps = append(d.Mishaps, m)
	if q.head[3] == "" {
		return nil
	}
	var err error
	m.From, err = clock(q.head[3])
	return err
}

func (d *DB) readEcho(q *block) error {
	for _, l := range q.l {
		k, text, ok := strings.Cut(l, ": ")
		if !ok {
			return fmt.Errorf("key: words, not %s", l)
		}
		d.Echoes = append(d.Echoes, Echo{q.head[0], k, said(text)})
	}
	return nil
}

// Edition is the feast of one year. Pictures and prizes stay; words and rules are those of the theme.
func (f *Feast) Edition(t *Theme, v *Visitor, again bool, echo *Line) *Feast {
	o := *f
	o.Lines = slices.Clone(f.Lines)
	o.Knobs = map[string]string{}
	if t != nil {
		o.Theme = t
		maps.Copy(o.Knobs, t.Knobs)
		for to, from := range map[*string]string{&o.News: t.News, &o.Ask: t.Ask, &o.Rule: t.Rule} {
			if from != "" {
				*to = from
			}
		}
		for to, from := range map[*Line]Line{&o.First: t.First, &o.Next: t.Next, &o.Last: t.Last, &o.After: t.After} {
			if from.Text != "" {
				*to = from
			}
		}
		if len(t.Open) > 0 {
			o.Open = t.Open
		}
		if g := t.Knobs["tro"]; g != "" {
			o.Game = g
		}
		for i, l := range t.Prize {
			if len(l) > 0 {
				o.Prize[i] = l
			}
		}
		o.Lines = append(t.Lines[:len(t.Lines):len(t.Lines)], o.Lines...)
		o.Talk = t.Talk
	}
	if v != nil {
		o.Visitor = v
		maps.Copy(o.Knobs, v.Knobs)
		if r := v.Rule[f.ID]; r != "" {
			o.Rule += " " + r
		}
		o.Talk = append(v.Talk[:len(v.Talk):len(v.Talk)], o.Talk...)
		var l []Line
		for _, own := range [2]bool{true, false} { // what he has to say at this very feast comes first
			for _, q := range v.Lines {
				if (q.Tags[0] == f.ID) == own && (own || q.Tags[0] == "*") && (len(q.Tags) > 1) == again {
					l = append(l, Line{Tags: []string{v.ID}, Text: q.Text, Mood: q.Mood})
				}
			}
		}
		o.Lines = append(l, o.Lines...)
	}
	if echo != nil {
		o.Open = append([]Line{*echo}, o.Open...)
	}
	return &o
}

func (d *DB) checkFairs(add func(string, ...any)) {
	feast := func(where, id string) {
		if !slices.ContainsFunc(slices.Concat(d.Feasts, d.Specials), func(f *Feast) bool { return f.ID == id }) {
			add("hoi %s: no feast %q", where, id)
		}
	}
	n := map[string]int{}
	for _, t := range d.ThemeL {
		feast(t.ID, t.Feast)
		if n[t.Feast]++; t.Name == "" || t.News == "" || len(t.Open) == 0 || len(t.Talk) == 0 {
			add("hoi %s needs ten, tin, mo and ban", t.ID)
		}
		if _, ok := d.Pics[t.Pic]; t.Pic != "" && !ok {
			add("hoi %s: no picture %q", t.ID, t.Pic)
		}
	}
	for _, f := range d.Feasts {
		if n[f.ID] < 2 {
			add("feast %s has only %d themes", f.ID, n[f.ID])
		}
	}
	for _, v := range d.Visitors {
		if p := d.People[v.ID]; p == nil || !p.Guest {
			add("hoi khach: nobody called %q comes from outside", v.ID)
		}
		for _, id := range v.Feasts {
			feast(v.ID, id)
			for _, again := range [2]bool{false, true} {
				if !slices.ContainsFunc(v.Lines, func(l Line) bool { return (l.Tags[0] == id || l.Tags[0] == "*") && (len(l.Tags) > 1) == again }) {
					add("hoi khach: %s has nothing to say at %s, again = %v", v.ID, id, again)
				}
			}
		}
	}
	for _, m := range d.Mishaps {
		for _, id := range m.Feasts {
			feast(m.ID, id)
		}
	}
	for _, e := range d.Echoes {
		if e.Feast != "*" {
			feast("du_am", e.Feast)
		}
	}
	for _, m := range d.Mishaps { // whatever has been done about it, the host remembers it a year later
		for _, l := range d.Cuts[m.ID] {
			w := strings.Fields(l)
			if w[0] != "so" {
				continue
			}
			for _, id := range m.Feasts {
				if !slices.ContainsFunc(d.Echoes, func(e Echo) bool { return e.Feast == id && e.Key == w[1] }) {
					add("hoi du_am: nothing about %s at %s", w[1], id)
				}
			}
		}
	}
}
