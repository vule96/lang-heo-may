package data

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Omen is something that happens out of the blue: a head line and a scene. data/bat_ngo/*.txt; the format stands on top of
// troi_dat.txt there.
type Omen struct {
	ID, Name string
	Map      string // "" = told at home in the morning
	From, To int    // minutes after midnight
	When     []string
	Weight   int
	Gap      int // days before it may come again
	Rare     bool
	Hint     string // tells the player where to look
}

// Cache is a place where something could be buried, with what the old map says about it. data/kho_bau.txt
type Cache struct {
	Map  string
	X, Y int
	Hint string
}

func (d *DB) omens() error {
	files, err := fs.Glob(d.FS, "data/bat_ngo/*.txt")
	if err != nil {
		return err
	}
	d.Omen, d.Stills = map[string]*Omen{}, map[string][]string{}
	for _, file := range files {
		b, err := fs.ReadFile(d.FS, file)
		if err != nil {
			return err
		}
		var o *Omen
		for n, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
				continue
			}
			bad := func(e any) error { return fmt.Errorf("%s:%d: %v: %s", path.Base(file), n+1, e, l) }
			hint, isHint := strings.CutPrefix(l, "tin ")
			switch {
			case l[0] == '@':
				if o, err = readOmen(l[1:]); err != nil {
					return bad(err)
				}
				if d.Cuts[o.ID] != nil {
					return bad("twice")
				}
				d.Cuts[o.ID] = []string{}
				d.Omen[o.ID] = o
				d.OmenL = append(d.OmenL, o)
			case o == nil:
				return bad("nothing has begun yet")
			case isHint:
				o.Hint = hint
			default:
				d.Cuts[o.ID] = append(d.Cuts[o.ID], l)
				if w := strings.Fields(l); w[0] == "anh" && w[1] != "het" {
					id, _, _ := strings.Cut(o.ID, ".")
					if !slices.Contains(d.Stills[id], w[1]) {
						d.Stills[id] = append(d.Stills[id], w[1])
					}
				}
			}
		}
	}
	b, err := fs.ReadFile(d.FS, "data/kho_bau.txt")
	if err != nil {
		return err
	}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		var c Cache
		q := strings.SplitN(l, "|", 3)
		if len(q) < 3 {
			return fmt.Errorf("kho_bau.txt:%d: %s", n+1, l)
		}
		c.Map, c.Hint = strings.TrimSpace(q[0]), strings.TrimSpace(q[2])
		if _, err := fmt.Sscan(q[1], &c.X, &c.Y); err != nil {
			return fmt.Errorf("kho_bau.txt:%d: %w", n+1, err)
		}
		d.Caches = append(d.Caches, c)
	}
	return nil
}

// readOmen reads "id | name | sang, or a map and hours | words that must hold | weight, days | hiem".
func readOmen(l string) (*Omen, error) {
	q := strings.Split(l, "|")
	for i := range q {
		q[i] = strings.TrimSpace(q[i])
	}
	for len(q) < 6 {
		q = append(q, "")
	}
	o := &Omen{ID: q[0], Name: q[1], When: strings.Fields(q[3]), Rare: q[5] == "hiem"}
	var err error
	if w := strings.Fields(q[2]); len(w) == 2 {
		o.Map = w[0]
		a, z, _ := strings.Cut(w[1], "-")
		if o.From, err = clock(a); err == nil {
			o.To, err = clock(z)
		}
	} else if q[2] != "sang" {
		err = fmt.Errorf("where?")
	}
	if w := strings.Fields(q[4]); err == nil && len(w) == 2 {
		if o.Weight, err = strconv.Atoi(w[0]); err == nil {
			o.Gap, err = strconv.Atoi(w[1])
		}
	}
	return o, err
}

func (d *DB) checkOmens(add func(string, ...any)) {
	for _, o := range d.OmenL {
		if o.Map != "" && d.Maps[o.Map] == nil {
			add("%s: no map %q", o.ID, o.Map)
		}
		if (o.Weight > 0) != (o.Name != "") {
			add("%s: what comes by itself needs a name for the book, and nothing else has one", o.ID)
		}
		if o.Weight > 0 && o.Map != "" && o.Hint == "" && o.Map != "nong_trai" && o.ID != "chai_thu" {
			add("%s: nobody will know where to go", o.ID)
		}
		for i, l := range d.Cuts[o.ID] {
			if w := strings.Fields(l); w[0] == "sau" && len(w) == 3 && d.Omen[w[2]] == nil {
				add("%s line %d: no %q", o.ID, i+1, w[2])
			}
		}
	}
	for _, c := range d.Caches {
		if d.Maps[c.Map] == nil {
			add("kho_bau: no map %q", c.Map)
		}
	}
}
