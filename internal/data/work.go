package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Tier is one step of a tool: what the smith wants for it.
type Tier struct {
	Name string `json:"ten"`
	Ore  string `json:"quang"`
	N    int    `json:"so"`
	Cost int    `json:"gia"`
	Desc string `json:"mo_ta"`
}

// Tier numbers that the rules speak of.
const (
	Silver = 2
	Gold   = 3
	Best   = 4 // the last one a smith can make
	Cursed = 5
	Holy   = 6
)

// When says in which seasons, hours and weather something shows itself. Hours are clock figures: 1830, 2600 = two at night.
type When struct {
	Seasons []int    `json:"mua"`
	Hours   [][2]int `json:"gio"`
	Sky     string   `json:"troi"` // "" any, "nang" dry, "mua" only rain
}

// Now tells whether it is the time for it.
func (w *When) Now(season, minutes int, wet bool) bool {
	if !slices.Contains(w.Seasons, season) || w.Sky == "mua" && !wet || w.Sky == "nang" && wet {
		return false
	}
	for _, h := range w.Hours {
		if c := minutes/60*100 + minutes%60; c >= h[0] && c < h[1] {
			return true
		}
	}
	return len(w.Hours) == 0
}

type Fish struct {
	When
	ID     string   `json:"id"`
	Name   string   `json:"ten"`
	Where  []string `json:"o"` // song, ho, ao, thac, bien
	Size   [2]int   `json:"cm"`
	Price  int      `json:"gia"`
	Power  int      `json:"suc"`
	Style  string   `json:"kieu"` // em = lazy, giat = jerky, lao = long runs, lan = dives
	Weight int      `json:"nang"`
	Tier   int      `json:"bac"`
	Group  string   `json:"nhom"`
	King   bool     `json:"cu"`
	Heal   int      `json:"hoi"`
	Desc   string   `json:"mo_ta"`
}

type Bug struct {
	When
	ID     string   `json:"id"`
	Name   string   `json:"ten"`
	Maps   []string `json:"vung"`
	Price  int      `json:"gia"`
	Style  string   `json:"kieu"`
	Weight int      `json:"nang"`
	Desc   string   `json:"mo_ta"`
}

// Forage is one thing that lies about in some places in some seasons.
type Forage struct {
	ID     string   `json:"id"`
	Maps   []string `json:"vung"`
	Season []int    `json:"mua"`
	Weight int      `json:"nang"`
	Ground string   `json:"dat"` // letter of the ground it lies on
	Sky    string   `json:"troi"`
}

type Dish struct {
	ID    string         `json:"id"`
	Name  string         `json:"ten"`
	Tools []string       `json:"do"` // dao, noi, chao, lo, xay
	Needs map[string]int `json:"can"`
	Heal  int            `json:"hoi"`
	Tire  int            `json:"met"`
	Price int            `json:"gia"`
	Buy   int            `json:"mua"`
	From  string         `json:"hoc"` // san = known from the start, tivi, nguoi:who:hearts, hoi, ruong
	Desc  string         `json:"mo_ta"`
	Order []string       `json:"-"` // the needs in a fixed order
}

// Teacher splits "nguoi:man:3".
func (d *Dish) Teacher() (who string, hearts int) {
	if p := strings.Split(d.From, ":"); len(p) == 3 && p[0] == "nguoi" {
		n, _ := strconv.Atoi(p[2])
		return p[1], n
	}
	return "", 0
}

// Brew turns one thing into another by waiting.
type Brew struct {
	How   string `json:"cach"` // muoi, ruou, mut, sao
	From  string `json:"tu"`
	To    string `json:"ra"`
	Name  string `json:"ten"`
	Price int    `json:"gia"`
	Heal  int    `json:"hoi"`
	Tire  int    `json:"met"`
	Desc  string `json:"mo_ta"`
}

type Jewel struct {
	ID    string         `json:"id"`
	Name  string         `json:"ten"`
	Needs map[string]int `json:"can"`
	Fee   int            `json:"cong"`
	Price int            `json:"gia"`
	Ease  int            `json:"do_suc"` // per cent of strength saved while it is in the bag
	Desc  string         `json:"mo_ta"`
	Order []string       `json:"-"`
}

type Project struct {
	ID    string `json:"id"`
	Name  string `json:"ten"`
	Wood  int    `json:"go"`
	Stone int    `json:"da"`
	Cost  int    `json:"gia"`
	Days  int    `json:"ngay"`
	After string `json:"can"`
	Desc  string `json:"mo_ta"`
	Done  string `json:"xong"` // the news on the morning it stands
	Given bool   `json:"san"`  // stands from the first day
	Set   []struct {
		ID   string  `json:"i"`
		X, Y float64 // middle and foot, in tiles
	} `json:"bay"` // furniture that comes with it
}

type Furniture struct {
	ID   string `json:"id"`
	Name string `json:"ten"`
	Pic  string `json:"hinh"`
	Cost int    `json:"gia"`
	Kind string `json:"kieu"` // "" stands, tuong hangs on the wall, tham lies on the floor
	W, H int    `json:"-"`    // size of the picture
}

// Coat is a colour for the walls, the floor or the roof of the house.
type Coat struct {
	Code string `json:"ma"` // for art/phong.py and art/nha_minh.py
	Name string `json:"ten"`
	Cost int    `json:"gia"`
}

// CoatKinds are the three lists of mau_nha.json in the order the state counts them.
var CoatKinds = [3]string{"tuong", "san", "mai"}

// Lode is a row of a mine's table: thing, first floor, last floor, weight.
type Lode struct {
	ID               string
	From, To, Weight int
}

func (l *Lode) UnmarshalJSON(b []byte) error {
	p := strings.Split(strings.Trim(string(b), "[]"), ",")
	if len(p) != 4 {
		return fmt.Errorf("need [thing, from, to, weight]: %s", b)
	}
	l.ID = strings.Trim(strings.TrimSpace(p[0]), `"`)
	for i, v := range []*int{&l.From, &l.To, &l.Weight} {
		n, err := strconv.Atoi(strings.TrimSpace(p[i+1]))
		if err != nil {
			return err
		}
		*v = n
	}
	return nil
}

type Mine struct {
	Name   string            `json:"ten"`
	Floors int               `json:"tang"`
	Looks  [][2]any          `json:"lop"` // from floor, kind of rock
	Ore    []Lode            `json:"quang"`
	Earth  []Lode            `json:"dat"`
	Chests map[string]string `json:"ruong"` // floor -> xu:500, a thing, mon = a recipe, nguyen:tool
}

// Look is the kind of rock at a depth.
func (m *Mine) Look(floor int) string {
	o := ""
	for _, l := range m.Looks {
		if f, _ := l[0].(float64); int(f) <= floor {
			o, _ = l[1].(string)
		}
	}
	return o
}

// tools of the kitchen by name.
var Kitchen = map[string]string{"dao": "Dao thớt", "noi": "Nồi", "chao": "Chảo", "lo": "Lò nướng", "xay": "Máy xay"}

// work reads what belongs to labour: tools, mines, fish, insects, cooking, building. Things made there become items.
func (d *DB) work() error {
	var food struct {
		Groups map[string][]string `json:"nhom"`
		Names  map[string]string   `json:"ten_nhom"`
		Dishes []*Dish             `json:"mon"`
	}
	for name, v := range map[string]any{"bac_dung_cu": &d.Tiers, "ca": &d.FishL, "con_trung": &d.BugL, "hai_luom": &d.Forage, "mon_an": &food, "do_u": &d.Brews, "trang_suc": &d.JewelL, "cong_trinh": &d.Projects, "noi_that": &d.FurnL, "ham_mo": &d.Mines, "mau_nha": &d.Coats} {
		if err := read(d.FS, "data/"+name+".json", v); err != nil {
			return err
		}
	}
	d.Dishes, d.Groups, d.GroupNames = food.Dishes, food.Groups, food.Names
	add := func(i *Item) { d.Items[i.ID] = i }
	for _, f := range d.FishL {
		d.Fish[f.ID] = f
		if f.Group != "" {
			d.Groups[f.Group] = append(d.Groups[f.Group], f.ID)
		}
		add(&Item{ID: f.ID, Name: f.Name, Kind: "ca", Price: f.Price, Heal: f.Heal, Desc: f.Desc})
	}
	for _, b := range d.BugL {
		d.Bugs[b.ID] = b
		add(&Item{ID: b.ID, Name: b.Name, Kind: "con_trung", Price: b.Price, Desc: b.Desc})
	}
	for _, f := range d.Dishes {
		d.Dish[f.ID] = f
		f.Order = keysOf(f.Needs)
		add(&Item{ID: f.ID, Name: f.Name, Kind: "mon", Price: f.Price, Buy: f.Buy, Heal: f.Heal, Tire: f.Tire, Desc: f.Desc})
	}
	for _, b := range d.Brews {
		i := &Item{ID: b.To, Name: b.Name, Kind: "do_u", Price: b.Price, Heal: b.Heal, Tire: b.Tire, Desc: b.Desc}
		if b.To == "tra_kho" || b.To == "ruou_nep" { // these two are also poured in the village
			i.Buy = b.Price * 2
		}
		add(i)
	}
	for _, j := range d.JewelL {
		j.Order = keysOf(j.Needs)
		add(&Item{ID: j.ID, Name: j.Name, Kind: "trang_suc", Price: j.Price, Desc: j.Desc})
	}
	if err := read(d.FS, "assets/hinh.json", &d.Pics); err != nil {
		return err
	}
	if err := read(d.FS, "assets/cua_nha.json", &d.Sill); err != nil {
		return err
	}
	for _, m := range d.Maps {
		m.measure(d.Pics)
	}
	for _, f := range d.FurnL {
		d.Furn[f.ID] = f
		f.W, f.H = d.Pics[f.Pic][2], d.Pics[f.Pic][3]
	}
	// a tool has a face for every tier
	for _, i := range d.Items {
		if i.Kind != "dung_cu" || i.ID == "vot" {
			continue
		}
		l := make([]*Item, len(d.Tiers))
		for n, t := range d.Tiers {
			c := *i
			if n > 0 {
				c.Name, c.Icon, c.Desc = i.Name+" "+t.Name, fmt.Sprintf("i/%s.%d", i.ID, n), t.Desc
			}
			l[n] = &c
		}
		d.Tools[i.ID] = l
	}
	return nil
}

func keysOf(m map[string]int) []string {
	var o []string
	for k := range m {
		o = append(o, k)
	}
	slices.Sort(o)
	return o
}

// NeedName is what a recipe calls an ingredient: a thing, or any of a group.
func (d *DB) NeedName(id string) string {
	if n := d.GroupNames[id]; n != "" {
		return Upper(n) + " bất kỳ"
	}
	if i := d.Items[id]; i != nil {
		return i.Name
	}
	return id
}

// Fits lists the things that satisfy an ingredient.
func (d *DB) Fits(need string) []string {
	if g, ok := d.Groups[need]; ok {
		return g
	}
	return []string{need}
}

// checkWork finds broken names in the files of work.
func (d *DB) checkWork(add func(string, ...any)) {
	thing := func(where, id string) {
		if d.Items[id] == nil {
			add("%s: no item %q", where, id)
		}
	}
	for _, t := range d.Tiers {
		if t.Ore != "" {
			thing("bac_dung_cu", t.Ore)
		}
	}
	for _, f := range d.Forage {
		thing("hai_luom", f.ID)
		for _, m := range f.Maps {
			if d.Maps[m] == nil {
				add("hai_luom %s: no map %q", f.ID, m)
			}
		}
	}
	for _, b := range d.BugL {
		for _, m := range b.Maps {
			if d.Maps[m] == nil {
				add("con_trung %s: no map %q", b.ID, m)
			}
		}
	}
	sets := map[string]string{}
	for _, f := range d.Dishes {
		key := strings.Join(f.Tools, "+")
		for _, n := range f.Order {
			key += " " + n
			for _, i := range d.Fits(n) {
				thing("mon_an "+f.ID, i)
			}
		}
		if o := sets[key]; o != "" {
			add("mon_an: %s and %s are made of the same things", o, f.ID)
		}
		sets[key] = f.ID
		for _, t := range f.Tools {
			if Kitchen[t] == "" {
				add("mon_an %s: no kitchen tool %q", f.ID, t)
			}
		}
		if who, _ := f.Teacher(); who == "" && !slices.Contains([]string{"san", "tivi", "hoi", "ruong"}, f.From) {
			add("mon_an %s: learnt from %q?", f.ID, f.From)
		} else if who != "" && d.People[who] == nil {
			add("mon_an %s: nobody called %q", f.ID, who)
		}
	}
	for _, b := range d.Brews {
		thing("do_u", b.From)
	}
	for _, j := range d.JewelL {
		for _, n := range j.Order {
			thing("trang_suc "+j.ID, n)
		}
	}
	for _, p := range d.Projects {
		for _, q := range p.Set {
			if d.Furn[q.ID] == nil {
				add("cong_trinh %s: no furniture %q", p.ID, q.ID)
			}
		}
	}
	for _, f := range d.FurnL {
		if f.W == 0 {
			add("noi_that %s: no picture %q", f.ID, f.Pic)
		}
	}
	for k, m := range d.Mines {
		for _, l := range append(slices.Clone(m.Ore), m.Earth...) {
			thing("ham_mo "+k, l.ID)
		}
		for f, c := range m.Chests {
			if a, b, ok := strings.Cut(c, ":"); ok && a == "nguyen" {
				thing("ham_mo "+k+" "+f, b)
			} else if !ok && c != "mon" {
				thing("ham_mo "+k+" "+f, c)
			}
		}
	}
}

// Fishy marks what never goes into a pot by itself: the kings of the water, and what is poisonous.
func (d *DB) Fishy(id string) bool {
	f := d.Fish[id]
	return f != nil && (f.King || f.Heal < 0)
}
