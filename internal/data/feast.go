package data

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// Feast is a day on which the whole village meets in one place. data/le_hoi.txt
type Feast struct {
	ID           string
	Season, Date int
	Name, Icon   string
	Map          string
	X, Y         float64 // the middle, in pixels
	From, To     int     // minutes
	Host         string
	Game         string // what one can join in, "" = nothing to win
	Pair         bool   // one goes there with somebody
	Shape        string // vong a ring, bo rows looking down at the water
	R            [2]float64
	Seats        []Seat
	Props        []Prop
	Prize        [3][]Give // for the first, for the second and third, for everybody else
	Takes        int       // minutes the contest lasts
	News         string
	Open         []Line // the host's first words
	Ask, Rule    string
	First        Line
	Next         Line
	Last         Line
	After        Line
	Lines        []Line   // tag 0 = who says it: a person, or tre, lon, gia
	When         []string // of one that is not in the calendar: what must have happened

	// of this year, see fair.go
	Theme   *Theme
	Visitor *Visitor
	Knobs   map[string]string
	Talk    []Line // before the day. Tag 0 = who
}

// Tune is the music of the feast.
func (f *Feast) Tune() string {
	switch {
	case f.ID == "nam_moi" || f.ID == "giao_thua":
		return "tet"
	case f.From >= 16*60:
		return "hoi_dem"
	}
	return "hoi"
}

// Seat is where somebody has to stand, in tiles from the middle of the feast.
type Seat struct {
	Who  string
	X, Y float64
	Dir  string
}

// Prop decorates the place: foot and middle in tiles from the middle of the feast.
type Prop struct {
	Name string
	X, Y float64
	Flat bool
	W, H int // of the picture
}

// Give is a part of a prize: money ("tien") or things.
type Give struct {
	ID string
	N  int
}

// Riddle is asked at the full moon of autumn; the first answer is the right one. data/do_vui.txt
type Riddle struct {
	Text    string
	Answers []string
}

func (d *DB) riddles() error {
	b, err := fs.ReadFile(d.FS, "data/do_vui.txt")
	if err != nil {
		return err
	}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		if len(q) < 3 {
			return fmt.Errorf("do_vui.txt:%d: a riddle and at least two answers", n+1)
		}
		for i := range q {
			q[i] = strings.TrimSpace(q[i])
		}
		d.Riddles = append(d.Riddles, Riddle{q[0], q[1:]})
	}
	return nil
}

// Gives reads "tien:300 trung:2".
func Gives(s string) (o []Give, err error) {
	for _, w := range strings.Fields(s) {
		id, n, ok := strings.Cut(w, ":")
		g := Give{id, 1}
		if ok {
			if g.N, err = strconv.Atoi(n); err != nil {
				return nil, err
			}
		}
		o = append(o, g)
	}
	return o, nil
}

func pair(s string) (x, y float64, err error) {
	a, b, _ := strings.Cut(s, ",")
	if x, err = strconv.ParseFloat(a, 64); err == nil {
		y, err = strconv.ParseFloat(b, 64)
	}
	return
}

// said splits a face off the front of a sentence: "~cuoi Vui quá!"
func said(s string) Line {
	if m, t, ok := strings.Cut(s, " "); ok && m[0] == '~' {
		return Line{Mood: m[1:], Text: t}
	}
	return Line{Text: s}
}

func clock(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n/100*60 + n%100, err
}

func (d *DB) feasts() error {
	if err := d.chips(); err != nil {
		return err
	}
	if err := d.riddles(); err != nil {
		return err
	}
	if err := d.readFeasts("le_hoi.txt", &d.Feasts); err != nil {
		return err
	}
	if err := d.readFeasts("hoi_them.txt", &d.Specials); err != nil {
		return err
	}
	if err := d.years(); err != nil {
		return err
	}
	return d.fairs()
}

// readFeasts reads those of the calendar, or those that the village holds for a reason: these have conditions for a date.
func (d *DB) readFeasts(file string, into *[]*Feast) error {
	b, err := fs.ReadFile(d.FS, "data/"+file)
	if err != nil {
		return err
	}
	var f *Feast
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		bad := func(e any) error { return fmt.Errorf("%s:%d: %v: %s", file, n+1, e, l) }
		if l[0] == '@' {
			q := strings.Split(l[1:], "|")
			for i := range q {
				q[i] = strings.TrimSpace(q[i])
			}
			if len(q) != 10 {
				return bad("needs ten columns")
			}
			f = &Feast{ID: q[0], Name: q[2], Icon: q[3], Map: q[4], Host: q[7], Game: q[8], Pair: q[9] == "doi"}
			if into == &d.Specials {
				f.When, f.Season = strings.Fields(q[1]), -1
			} else {
				se, day, _ := strings.Cut(q[1], " ")
				f.Season = index(SeasonID[:], se)
				if f.Date, err = strconv.Atoi(day); err != nil || f.Season < 0 {
					return bad("when?")
				}
			}
			if f.X, f.Y, err = pair(strings.Replace(q[5], " ", ",", 1)); err != nil {
				return bad(err)
			}
			a, z, _ := strings.Cut(q[6], "-")
			if f.From, err = clock(a); err != nil {
				return bad(err)
			}
			if f.To, err = clock(z); err != nil {
				return bad(err)
			}
			*into = append(*into, f)
			continue
		}
		if f == nil {
			return bad("no feast yet")
		}
		if k, text, ok := strings.Cut(l, ": "); ok {
			switch q := said(text); k {
			case "tin":
				f.News = text
			case "mo":
				f.Open = append(f.Open, q)
			case "moi":
				f.Ask = text
			case "luat":
				f.Rule = text
			case "nhat":
				f.First = q
			case "nhi":
				f.Next = q
			case "thua":
				f.Last = q
			case "roi":
				f.After = q
			default:
				who, ok := strings.CutPrefix(k, "loi ")
				if !ok || d.People[who] == nil && who != "tre" && who != "lon" && who != "gia" {
					return bad("who says that?")
				}
				q.Tags = []string{who}
				f.Lines = append(f.Lines, q)
			}
			continue
		}
		w := strings.Fields(l)
		switch {
		case w[0] == "dung" && len(w) == 4:
			f.Shape = w[1]
			if f.R[0], f.R[1], err = pair(w[2] + "," + w[3]); err != nil {
				return bad(err)
			}
		case w[0] == "cho" && len(w) == 4 && d.People[w[1]] != nil:
			s := Seat{Who: w[1], Dir: w[3]}
			if s.X, s.Y, err = pair(w[2]); err != nil {
				return bad(err)
			}
			f.Seats = append(f.Seats, s)
		case w[0] == "bay" && len(w) >= 3:
			p := Prop{Name: w[1], Flat: len(w) > 3}
			if p.X, p.Y, err = pair(w[2]); err != nil {
				return bad(err)
			}
			q, ok := d.Pics["v/"+p.Name]
			if !ok { // some move: name0, name1
				q, ok = d.Pics["v/"+p.Name+"0"]
			}
			if !ok {
				return bad("no such picture")
			}
			p.W, p.H = q[2], q[3]
			f.Props = append(f.Props, p)
		case w[0] == "giai" && len(w) > 2 && w[1] >= "1" && w[1] <= "3":
			if f.Prize[w[1][0]-'1'], err = Gives(strings.Join(w[2:], " ")); err != nil {
				return bad(err)
			}
		case w[0] == "gio" && len(w) == 2:
			if f.Takes, err = strconv.Atoi(w[1]); err != nil {
				return bad(err)
			}
		default:
			return bad("what is this?")
		}
	}
	return nil
}

func index(l []string, s string) int {
	for i := range l {
		if l[i] == s {
			return i
		}
	}
	return -1
}

// checkFeasts finds feasts that name things, places or pictures that do not exist.
func (d *DB) checkFeasts(add func(string, ...any)) {
	for _, f := range slices.Concat(d.Feasts, d.Specials) {
		if d.Maps[f.Map] == nil || d.People[f.Host] == nil || len(f.Open) == 0 || f.After.Text == "" || f.News == "" || f.Shape == "" {
			add("feast %s is not complete", f.ID)
		}
		if f.Game != "" && (f.Rule == "" || f.Ask == "") && f.Game != "dua" {
			add("feast %s: no words for its game", f.ID)
		}
		if _, ok := d.Pics[f.Icon]; !ok {
			add("feast %s: no picture %q", f.ID, f.Icon)
		}
		for _, l := range f.Prize {
			for _, g := range l {
				if g.ID != "tien" && d.Items[g.ID] == nil {
					add("feast %s: no item %q", f.ID, g.ID)
				}
			}
		}
	}
}
