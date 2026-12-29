package data

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// No two years are alike. data/nam/tinh_net.txt has what a year can be like, ten_nam.txt how the village calls it afterwards,
// le.txt what it can agree on for one. The format stands on top of each.

// Tempers are the three things a year is made of, in the order in which the elders speak of them.
var Tempers = [3]string{"troi", "dat", "nguoi"}

// Trait is one of the three.
type Trait struct {
	ID, Name string
	Kind     int
	When     []string
	Follows  []string // comes sooner in a year after one of these
	Knobs    map[string]int
	Sign     string // what it means for whoever farms, for the village's book
	Guess    Line   // of the elder who looks out for it at New Year
	Miss     []Line // for the rest of the year when he has been wrong; tag 0 = who
}

// Custom is what the village has agreed on for a year.
type Custom struct {
	ID, Name  string
	When      []string // what has to have happened for somebody to ask for it
	Knobs     map[string]int
	Word      string         // as it is written into the book
	Plea      []Line         // tag 0 = who asks for it, then conditions of his own
	Lean      map[string]int // a person or a group -> how much for it or against it
	Put, Stay []Deco         // what stands in the village while it holds, and what stays for ever
	Bans      []Ban
	Good, Bad []Line // what is said of it a year later; tag 0 = who
}

// Deco is a thing a custom puts into the village: at a place of a map, or beside every door (Map = "").
type Deco struct {
	Pics []string // one for every house in turn
	Map  string
	X, Y float64
	Date int // of a season: it is out on that day only, 0 = always
}

// Ban is what may not be done for a while: chat (fell trees) or cau (fish) on a map, between two days of the year.
type Ban struct {
	What, Map string
	From, To  int
}

// knobNames are the numbers of the game that a year or a custom may change: percent, or points to add where there is a plus.
var knobNames = map[string]bool{
	"mua": true, "bao": true, "tuyet": true, // how often it rains, storms, snows
	"+bao": true, "+mua_dem": true, // of a hundred days: storms where there are none; a wet night before a fine morning
	"+suong": true, "+gio": true, // of a hundred mornings: mist; of a hundred days: wind
	"lon": true, "lon_cu": true, "lon_hat": true, "lon_qua": true, "lon_hoa": true, "lon_co": true, // how fast the field grows
	"gia_cu": true, "gia_hat": true, "gia_qua": true, "gia_hoa": true, "gia_ca": true, "gia_vat": true, "gia_hai": true, "gia_mon": true, "gia_co": true, // what goods bring
	"+ngot": true, "+ngot_qua": true, // points of quality
	"co": true, "+sau": true, // weeds; pests, of a thousand plants a night
	"hai": true, "go": true, "mat": true, "quang": true, "con_trung": true, // things to pick, stumps, honey, ore, insects
	"can": true, "ca_to": true, "+ca_xa": true, // the wait for a bite, how long fish are, as if the float lay farther out
	"than": true, "nguoi": true, // how fast people grow fond, and cool again
	"khach_cho": true, "tra_gia": true, "gia_mua": true, // customers at his stand, what they pay, what shops ask
	"ghe": true, "khach_hoi": true, "giai": true, "+doi_thu": true, "hoi_them": true, // days between boats; guests, prizes, rivals, feasts out of the calendar
	"dan": true, "viec": true, "+viec": true, "suc": true, "chuyen": true, // animals, pay and number of favours, strength, events
	"+trang": true, "+hoa_dai": true, "+kho": true, "+vung": true, // how it looks: bright nights, wild flowers, dry ground, puddles
	"+dong_am": true, "+ret_som": true, // days of winter that autumn plants live through; last days of autumn with frost
}

func (d *DB) years() error {
	d.Trait, d.Custom, d.Sets, d.YearNames = map[string]*Trait{}, map[string]*Custom{}, map[string][]string{}, map[string]string{}
	if err := d.blocks("data/nam/tinh_net.txt", d.readTrait); err != nil {
		return err
	}
	if err := d.blocks("data/nam/ten_nam.txt", func(q *block) error {
		if d.YearNames[q.head[0]] != "" || q.head[1] == "" {
			return fmt.Errorf("a pair once, and its name: %s", q.head[0])
		}
		d.YearNames[q.head[0]] = q.head[1]
		return nil
	}); err != nil {
		return err
	}
	b, err := fs.ReadFile(d.FS, "data/bia.txt")
	if err == nil {
		err = d.readStone(string(b))
	}
	if err != nil {
		return err
	}
	return d.blocks("data/nam/le.txt", d.readCustom)
}

// numbers reads "mua=35 +bao.thu=7": a name may be bound to a season.
func numbers(s string) (map[string]int, error) {
	m := map[string]int{}
	for _, w := range strings.Fields(s) {
		k, v, _ := strings.Cut(w, "=")
		n, err := strconv.Atoi(v)
		name, se, bound := strings.Cut(k, ".")
		if err != nil || !knobNames[name] || bound && !slices.Contains(SeasonID[:], se) {
			return nil, fmt.Errorf("no such number: %s", w)
		}
		m[k] = n
	}
	return m, nil
}

// group reads the block "@nhom": names for several people or crops at once.
func (d *DB) group(q *block) error {
	for _, l := range q.l {
		k, v, ok := strings.Cut(l, ": ")
		if !ok || d.Sets[k] != nil {
			return fmt.Errorf("a group once: %s", l)
		}
		d.Sets[k] = strings.Fields(v)
	}
	return nil
}

// sayLater gives somebody a line for as long as a tag holds.
func (d *DB) sayLater(tag, who string, more []string, l Line) error {
	p := d.People[who]
	if p == nil {
		return fmt.Errorf("who says that? %s", who)
	}
	l.Tags = append([]string{tag}, more...)
	p.Lines = append(p.Lines, l)
	return nil
}

func (d *DB) readTrait(q *block) error {
	if q.head[0] == "nhom" {
		return d.group(q)
	}
	kind, id, ok := strings.Cut(q.head[0], ".")
	t := &Trait{ID: id, Name: q.head[1], Kind: slices.Index(Tempers[:], kind)}
	if !ok || t.Kind < 0 || t.Name == "" || d.Trait[id] != nil {
		return fmt.Errorf("troi|dat|nguoi.name | its name, once: %s", q.head[0])
	}
	for _, w := range strings.Fields(q.head[2]) {
		if a, ok := strings.CutPrefix(w, "sau:"); ok {
			t.Follows = append(t.Follows, a)
		} else {
			t.When = append(t.When, w)
		}
	}
	var err error
	if t.Knobs, err = numbers(q.head[3]); err != nil {
		return err
	}
	for _, l := range q.l {
		k, text, ok := strings.Cut(l, ": ")
		w := strings.Fields(k)
		if !ok || len(w) == 0 {
			return fmt.Errorf("key: words, not %s", l)
		}
		v := said(text)
		switch {
		case k == "dau":
			t.Sign = text
		case k == "doan":
			t.Guess = v
		case w[0] == "trat" && len(w) == 2:
			err = d.sayLater("trat_"+id, w[1], nil, v)
			t.Miss = append(t.Miss, v)
		case w[0] == "ban" && len(w) > 1:
			err = d.sayLater("nam_"+id, w[1], w[2:], v)
		case w[0] == "nho" && len(w) > 1:
			err = d.sayLater("nam_ngoai_"+id, w[1], w[2:], v)
		default:
			err = fmt.Errorf("what is this? %s", l)
		}
		if err != nil {
			return err
		}
	}
	d.Trait[id] = t
	d.TraitL = append(d.TraitL, t)
	return nil
}

func (d *DB) readCustom(q *block) error {
	if q.head[0] == "nhom" {
		return d.group(q)
	}
	c := &Custom{ID: q.head[0], Name: q.head[1], When: strings.Fields(q.head[2]), Lean: map[string]int{}}
	if c.Name == "" || d.Custom[c.ID] != nil {
		return fmt.Errorf("a name, once: %s", c.ID)
	}
	var err error
	if c.Knobs, err = numbers(q.head[3]); err != nil {
		return err
	}
	for _, l := range q.l {
		k, text, ok := strings.Cut(l, ": ")
		w := strings.Fields(k)
		if !ok || len(w) == 0 {
			return fmt.Errorf("key: words, not %s", l)
		}
		v := said(text)
		if len(w) > 1 {
			if d.People[w[1]] == nil {
				return fmt.Errorf("who says that? %s", l)
			}
			v.Tags = w[1:]
		}
		switch w[0] {
		case "ghi":
			c.Word = text
		case "theo":
			for _, a := range strings.Fields(text) {
				i := strings.LastIndexAny(a, "+-")
				if i < 1 {
					return fmt.Errorf("who+2 or who-1: %s", a)
				}
				n, err := strconv.Atoi(a[i:])
				if err != nil || d.People[a[:i]] == nil && d.Sets[a[:i]] == nil && !slices.Contains(ageGroups[:], a[:i]) {
					return fmt.Errorf("who is that? %s", a)
				}
				c.Lean[a[:i]] = n
			}
		case "xin":
			c.Plea = append(c.Plea, v)
		case "hay":
			c.Good = append(c.Good, v)
		case "do":
			c.Bad = append(c.Bad, v)
		case "mom":
			err = d.sayLater("mom_"+c.ID, w[1], w[2:], v)
		case "ban":
			err = d.sayLater("le_"+c.ID, w[1], w[2:], v)
		case "bo":
			err = d.sayLater("bo_"+c.ID, w[1], w[2:], v)
		case "dat", "de_lai":
			o, e := deco(text)
			if err = e; w[0] == "dat" {
				c.Put = append(c.Put, o)
			} else {
				c.Stay = append(c.Stay, o)
			}
		case "cam":
			var b Ban
			if _, err = fmt.Sscanf(text, "%s %s %d-%d", &b.What, &b.Map, &b.From, &b.To); b.What != "chat" && b.What != "cau" {
				err = fmt.Errorf("chat or cau, a map, two days of the year: %s", l)
			}
			c.Bans = append(c.Bans, b)
		default:
			err = fmt.Errorf("what is this? %s", l)
		}
		if err != nil {
			return err
		}
	}
	d.Custom[c.ID] = c
	d.CustomL = append(d.CustomL, c)
	return nil
}

// ageGroups need no list.
var ageGroups = [4]string{"gia", "tre", "ba_con", "dan_ong"}

// deco reads "den_ngo cua 1.4,0.3" (beside every door) or "chieu_com lang_giua 36,28.4 15".
func deco(s string) (o Deco, err error) {
	w := strings.Fields(s)
	if len(w) != 3 && len(w) != 4 {
		return o, fmt.Errorf("a picture, a map or cua, a place, perhaps a date: %s", s)
	}
	if o.Pics, o.Map = strings.Split(w[0], "|"), w[1]; o.Map == "cua" {
		o.Map = ""
	}
	if _, err = fmt.Sscanf(w[2], "%g,%g", &o.X, &o.Y); err == nil && len(w) == 4 {
		o.Date, err = strconv.Atoi(w[3])
	}
	return o, err
}

// Groups that somebody belongs to: those of his trade as the file has them, those of his age and sex.
func (d *DB) In(p *Person, group string) bool {
	switch group {
	case p.ID:
		return true
	case "gia":
		return p.Age >= 60
	case "tre":
		return p.Age < 30
	case "ba_con":
		return p.Sex == "nu"
	case "dan_ong":
		return p.Sex != "nu"
	}
	return slices.Contains(d.Sets[group], p.ID)
}

// Sort of a crop: cu, hat, qua, hoa, "" for grass.
func (d *DB) Sort(crop string) string {
	for _, g := range [4]string{"cu", "hat", "qua", "hoa"} {
		if slices.Contains(d.Sets[g], crop) {
			return g
		}
	}
	return ""
}

func (d *DB) checkYears(add func(string, ...any)) {
	for _, c := range d.CropL {
		if !c.Grass && d.Sort(c.ID) == "" {
			add("tinh_net.txt: %s belongs to no group", c.ID)
		}
	}
	n := [3]int{}
	for _, t := range d.TraitL {
		n[t.Kind]++
		if t.Sign == "" || t.Guess.Text == "" || len(t.Miss) == 0 || len(t.Knobs) == 0 {
			add("%s: a trait needs dau, doan, trat and a number that it changes", t.ID)
		}
		for _, w := range t.Follows {
			if d.Trait[w] == nil {
				add("%s: comes after what? %s", t.ID, w)
			}
		}
		if t.Kind == 0 {
			for _, o := range d.TraitL {
				if o.Kind == 2 && d.YearNames[t.ID+"."+o.ID] == "" {
					add("ten_nam.txt: no name for %s.%s", t.ID, o.ID)
				}
			}
		}
	}
	for k, v := range n {
		if v < 4 {
			add("only %d traits of %s", v, Tempers[k])
		}
	}
	for _, id := range slices.Sorted(maps.Keys(d.YearNames)) {
		a, b, _ := strings.Cut(id, ".")
		if d.Trait[a] == nil || d.Trait[b] == nil {
			add("ten_nam.txt: what is %s?", id)
		}
	}
	for g, l := range d.Sets {
		for _, id := range l {
			if d.People[id] == nil && d.Crops[id] == nil && d.Fruits[id] == nil {
				add("group %s: what is %q?", g, id)
			}
		}
	}
	for _, c := range d.CustomL {
		if c.Word == "" || len(c.Plea) == 0 || len(c.Lean) == 0 || len(c.Good) == 0 || len(c.Bad) == 0 {
			add("%s: a custom needs ghi, xin, theo, hay and do", c.ID)
		}
		for _, o := range append(append([]Deco{}, c.Put...), c.Stay...) {
			if o.Map != "" && d.Maps[o.Map] == nil {
				add("%s: no map %q", c.ID, o.Map)
			}
			for _, n := range o.Pics {
				if n != "meo" && d.Pics["v/"+n+".0"] == [4]int{} && d.Pics["v/"+n] == [4]int{} && d.Pics["v/"+n+"0.0"] == [4]int{} {
					add("%s: no picture %q", c.ID, n)
				}
			}
		}
	}
}
