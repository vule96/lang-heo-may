// Package data reads the files anyone may edit to add crops, things, people, words and maps.
package data

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Item is anything that fits in the bag. Prices are in xu; Heal and Tire act when eaten.
type Item struct {
	ID    string `json:"id"`
	Name  string `json:"ten"`
	Kind  string `json:"loai"`
	Price int    `json:"gia"`
	Buy   int    `json:"mua"`
	Heal  int    `json:"hoi"`
	Tire  int    `json:"met"`
	Icon  string `json:"hinh"`
	Desc  string `json:"mo_ta"`
	Of    string `json:"cua"` // the crop of a seed bag, the tree of a sapling
}

// Mineral tells whether it belongs on the page of ores, gems and old things.
func (i *Item) Mineral() bool { return i.Kind == "quang" || i.Kind == "da_quy" || i.Kind == "do_co" }

// Gear is what one keeps and works with: it does not stack and nobody buys it.
func (i *Item) Gear() bool { return i.Kind == "dung_cu" || i.Kind == "do_nghe" }

// Eat reports whether the thing can be eaten.
func (i *Item) Eat() bool { return i.Heal != 0 || i.Tire != 0 }

type Crop struct {
	ID       string `json:"id"`
	Name     string `json:"ten"`
	Seasons  []int  `json:"mua"`
	Days     int    `json:"ngay"`
	Again    int    `json:"lai"` // days between later harvests, 0 = one harvest
	SeedCost int    `json:"gia_hat"`
	Price    int    `json:"gia"`
	Heal     int    `json:"hoi"`
	Flower   bool   `json:"hoa"`
	Grass    bool   `json:"co"`
	Rare     bool   `json:"hiem"`
}

func (c *Crop) Grows(season int) bool {
	for _, s := range c.Seasons {
		if s == season {
			return true
		}
	}
	return false
}

type Fruit struct {
	ID     string `json:"id"`
	Name   string `json:"ten"`
	Season int    `json:"mua"`
	Cost   int    `json:"gia_cay"`
	Price  int    `json:"gia"`
	Heal   int    `json:"hoi"`
}

type Person struct {
	ID    string         `json:"id"`
	Name  string         `json:"ten"`
	Sex   string         `json:"gioi"`
	Age   int            `json:"tuoi"`
	Job   string         `json:"nghe"`
	Home  string         `json:"nha"`
	Birth [2]int         `json:"sinh"`
	I     string         `json:"toi"`
	You   string         `json:"ban"`
	Likes []string       `json:"thich"`
	Hates []string       `json:"ghet"`
	Love  bool           `json:"tan_tinh"`
	Rival string         `json:"doi_thu"`
	Guest bool           `json:"khach"`
	Kind  string         `json:"loai"` // ti_hon the little folk, than the lady of the spring, con a child of the player
	After string         `json:"khi"`  // lives here only when the village has built this
	Look  map[string]any `json:"hinh"`
	Plans []Plan         `json:"-"`
	Lines []Line         `json:"-"`
	Index int            `json:"-"` // row in the sprite sheet
	Pic   string         `json:"-"` // picture to use instead of the one under ID
}

// Tiny tells whether this is one of the little folk.
func (p *Person) Tiny() bool { return p.Kind == "ti_hon" }

// Face is the name of the portrait.
func (p *Person) Face() string {
	if p.Pic != "" {
		return p.Pic
	}
	return p.ID
}

// Title is the name with a capital, for the start of a line or a label.
func (p *Person) Title() string { return Upper(p.Name) }

// Scene is the name of a girl's scene at so many hearts: thu_, whose id must not be that of the autumn, has thu_2.
func (p *Person) Scene(hearts int) string {
	return strings.TrimSuffix(p.ID, "_") + "_" + strconv.Itoa(hearts)
}

// Upper capitalises the first letter.
func Upper(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}

// Lower makes the first letter small, for a name in the middle of a sentence.
func Lower(s string) string {
	for i, r := range s {
		return strings.ToLower(string(r)) + s[i+len(string(r)):]
	}
	return s
}

// Plan is one day's walk, used when all its conditions hold; the most particular plan wins.
type Plan struct {
	When  []string
	Stops []Stop
	More  bool // an outing laid over the ordinary plan of the day
}

// Hearth stands in a timetable for the player's house, whichever he lives in by now.
const Hearth = "nha"

type Stop struct {
	Min  int // minutes after midnight
	Map  string
	Spot string
}

// Line is something a person can say. Tags: hearts "0".."10", season, weather, weekday, "sinh_nhat", "thich", "ghet", "qua"...
type Line struct {
	Tags []string
	Text string
	Mood string // face while saying it, from a tag like ~cuoi
}

// Says finds the line of a person that begins with a tag.
func (p *Person) Says(tag string) Line {
	for _, l := range p.Lines {
		if l.Tags[0] == tag {
			return l
		}
	}
	return Line{Text: "..."}
}

type Shop struct {
	ID     string   `json:"id"`
	Name   string   `json:"ten"`
	Staff  []string `json:"nguoi"`
	Open   [2]int   `json:"mo"` // clock figures, 800 = 8:00
	Rest   []int    `json:"nghi"`
	Hello  []string `json:"chao"`
	Season []string `json:"chao_mua"` // from summer on
	Groups []struct {
		Name  string   `json:"ten"`
		Goods []string `json:"do"`
	} `json:"nhom"`
}

// Keeps tells whether somebody stands behind a counter.
func (d *DB) Keeps(id string) bool {
	for _, s := range d.Shops {
		if slices.Contains(s.Staff, id) {
			return true
		}
	}
	return false
}

// Map is the plan of one place, made by art/ban_do.py and art/phong.py.
type Map struct {
	ID      string                `json:"id"`
	Name    string                `json:"ten"`
	Outdoor bool                  `json:"ngoai"`
	W       int                   `json:"w"`
	H       int                   `json:"h"`
	Ground  []string              `json:"dat"`
	Block   []string              `json:"chan"`
	Things  [][]any               `json:"vat"`
	Doors   [][]any               `json:"cua"`
	Spots   map[string][3]any     `json:"cho"`
	Areas   map[string][4]float64 `json:"vung"`
	Falls   [][4]int              `json:"thac"`
	Lamps   [][3]int              `json:"den"` // halls under the ground: where it is light, and how far

	tall [][4]int // x, y, width and height of what one cannot look over
	walk []bool   // eight-pixel cells of the largest piece of ground that hangs together
}

// Reached tells whether a tile belongs to the ground one walks on: ledges and islands do not.
func (m *Map) Reached(x, y int) bool {
	i := (y*2+1)*m.W*2 + x*2
	return i >= 0 && i < len(m.walk) && m.walk[i]
}

// flood finds that ground; a body is two cells wide.
func (m *Map) flood() {
	w, h := m.W*2, m.H*2
	free := func(i int) bool {
		return i >= 0 && i < w*h && i%w < w-1 && m.Block[i/w][i%w] != '#' && m.Block[i/w][i%w+1] != '#'
	}
	seen, best := make([]bool, w*h), []int{}
	for start := range seen {
		if seen[start] || !free(start) {
			continue
		}
		seen[start] = true
		q := []int{start}
		for k := 0; k < len(q); k++ {
			for _, d := range [4]int{1, -1, w, -w} {
				if t := q[k] + d; free(t) && !seen[t] {
					seen[t] = true
					q = append(q, t)
				}
			}
		}
		if len(q) > len(best) {
			best = q
		}
	}
	m.walk = make([]bool, w*h)
	for _, i := range best {
		m.walk[i] = true
	}
}

// Behind tells whether something small on the ground, its foot at x, y, would be hidden by a tree or a house that stands before it.
func (m *Map) Behind(x, y int) bool {
	return slices.ContainsFunc(m.tall, func(b [4]int) bool { return x+7 > b[0] && x-7 < b[0]+b[2] && y > b[1]+4 && y < b[1]+b[3] })
}

// measure notes where the pictures lie that are high enough to hide something.
func (m *Map) measure(pics map[string][4]int) {
	for _, t := range m.Things {
		n, _ := t[0].(string)
		x, _ := t[1].(float64)
		y, _ := t[2].(float64)
		var pic [4]int
		for _, k := range []string{"v/" + n, "v/" + n + ".0", "n/" + strings.TrimPrefix(n, "@"), "n/" + strings.TrimPrefix(n, "@") + ".0"} {
			if pic = pics[k]; pic[2] > 0 {
				break
			}
		}
		if pic[3] > 24 && len(t) < 4 {
			m.tall = append(m.tall, [4]int{int(x), int(y), pic[2], pic[3]})
		}
	}
}

type DB struct {
	FS     fs.FS
	Items  map[string]*Item
	Crops  map[string]*Crop
	Fruits map[string]*Fruit
	People map[string]*Person
	Shops  map[string]*Shop
	Maps   map[string]*Map
	CropL  []*Crop // file order
	FruitL []*Fruit
	Folk   []*Person
	ShopL  []*Shop
	Texts  map[string][]Line // television, tips, letters: anything that is only words

	Tiers      []Tier
	Tools      map[string][]*Item // a tool by tier
	Fish       map[string]*Fish
	FishL      []*Fish
	Bugs       map[string]*Bug
	BugL       []*Bug
	Forage     []*Forage
	Dish       map[string]*Dish
	Dishes     []*Dish
	Groups     map[string][]string // "@ca" -> every fish
	GroupNames map[string]string
	Brews      []*Brew
	JewelL     []*Jewel
	Projects   []*Project
	Furn       map[string]*Furniture
	FurnL      []*Furniture
	Mines      map[string]*Mine
	Coats      map[string][]Coat // tuong, san, mai

	Kinds     map[string]*Kind
	KindL     []*Kind
	Machines  []*Machine
	Tricks    []Trick
	Residents []Resident

	Cuts     map[string][]string // little scenes by name
	Stills   map[string][]string // the painted stills of an event, with all that comes of it
	Tales    []*Tale
	Couples  []Couple
	FavourL  []*Favour
	Favour   map[string]*Favour
	Publics  []*Public
	Chips    []Chip
	Chores   []*Chore
	Feasts   []*Feast
	Specials []*Feast // that the village holds once, when it has a reason
	Theme    map[string]*Theme
	ThemeL   []*Theme
	Trades   []*Trade // the Saturday market
	Stands   []*Stand
	Airs     []*Air
	Needs    []*Need
	Regulars []*Regular
	Strays   []*Stray
	Nom      []*Person // of the village over the fields
	Swaps    []string  // what people offer when nobody has money
	Lands    []*Land   // where the traders come from

	Trait     map[string]*Trait // what years are made of (year.go)
	TraitL    []*Trait
	YearNames map[string]string // sky.people -> name
	Custom    map[string]*Custom
	CustomL   []*Custom
	Sets      map[string][]string // of people, of crops
	Stone     [9]Shard            // the old one (data/bia.txt)
	Answers   []*Answer
	Poles     []*Lesson // what hangs over the boat from Xẻo Dừa
	Chests    []*Chest
	Hearsay   []*Hearsay
	Tongue    Tongue
	Visitors  []*Visitor
	Mishaps   []*Mishap
	Echoes    []Echo
	Riddles   []Riddle
	OmenL     []*Omen
	Omen      map[string]*Omen
	Caches    []Cache
	Sides     []*Side
	Ends      []*End
	Leaves    []*Leaf

	Pics map[string][4]int // where every picture lies in the atlas: x, y, width, height
	Sill map[string]int    // how far from its left edge the door of a building is
}

func read(f fs.FS, name string, v any) error {
	b, err := fs.ReadFile(f, name)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Load reads and cross-checks everything; the error lists every broken reference at once.
func Load(f fs.FS) (*DB, error) {
	d := &DB{FS: f, Items: map[string]*Item{}, Crops: map[string]*Crop{}, Fruits: map[string]*Fruit{}, People: map[string]*Person{}, Shops: map[string]*Shop{}, Maps: map[string]*Map{}, Texts: map[string][]Line{},
		Tools: map[string][]*Item{}, Fish: map[string]*Fish{}, Bugs: map[string]*Bug{}, Dish: map[string]*Dish{}, Furn: map[string]*Furniture{}, Kinds: map[string]*Kind{}}
	var items []*Item
	for name, v := range map[string]any{"do_vat": &items, "cay_trong": &d.CropL, "cay_an_qua": &d.FruitL, "dan_lang": &d.Folk, "cua_hang": &d.ShopL} {
		if err := read(f, "data/"+name+".json", v); err != nil {
			return nil, err
		}
	}
	for _, i := range items {
		d.Items[i.ID] = i
	}
	for _, c := range d.CropL {
		d.Crops[c.ID] = c
		when := "Trồng mùa " + SeasonNames(c.Seasons) + "."
		grow := fmt.Sprintf(" Chín sau %d ngày", c.Days)
		if c.Again > 0 {
			grow += fmt.Sprintf(", rồi cứ %d ngày hái một đợt", c.Again)
		}
		kind := "nong_san"
		if c.Flower {
			kind = "hoa"
		}
		if !c.Grass {
			d.Items[c.ID] = &Item{ID: c.ID, Name: c.Name, Kind: kind, Price: c.Price, Heal: c.Heal, Desc: when + grow + "."}
		}
		d.Items["hat_"+c.ID] = &Item{ID: "hat_" + c.ID, Name: "Hạt " + Lower(c.Name), Kind: "hat", Price: c.SeedCost / 10, Buy: c.SeedCost, Of: c.ID, Desc: when + grow + "."}
	}
	for _, c := range d.FruitL {
		d.Fruits[c.ID] = c
		s := SeasonNames([]int{c.Season})
		d.Items[c.ID] = &Item{ID: c.ID, Name: c.Name, Kind: "qua", Price: c.Price, Heal: c.Heal, Desc: "Quả mùa " + s + ", hái trên cây."}
		d.Items["cay_"+c.ID] = &Item{ID: "cay_" + c.ID, Name: "Cây " + Lower(c.Name), Kind: "cay_giong", Price: c.Cost / 10, Buy: c.Cost, Icon: "v/mam_cay", Of: c.ID, Desc: "Lớn trong 25 ngày, mùa " + s + " cứ ba ngày một đợt quả."}
	}
	if err := d.work(); err != nil {
		return nil, err
	}
	if err := d.herd(); err != nil {
		return nil, err
	}
	for i, p := range d.Folk {
		p.Index = i
		d.People[p.ID] = p
	}
	var strangers []*Person // they come by in a story and are not of the village
	if err := read(f, "data/nguoi_la.json", &strangers); err != nil {
		return nil, err
	}
	for _, p := range strangers {
		d.People[p.ID] = p
		if strings.HasPrefix(p.ID, "nom_") {
			d.Nom = append(d.Nom, p)
		}
	}
	for _, s := range d.ShopL {
		d.Shops[s.ID] = s
	}
	ms, err := fs.Glob(f, "assets/ban_do/*.json")
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		q := new(Map)
		if err := read(f, m, q); err != nil {
			return nil, err
		}
		q.flood()
		d.Maps[strings.TrimSuffix(path.Base(m), ".json")] = q
	}
	if err := d.words(); err != nil {
		return nil, err
	}
	if err := d.story(); err != nil {
		return nil, err
	}
	return d, d.check()
}

// SeasonNames joins season names: "xuân, thu".
func SeasonNames(s []int) string {
	var o []string
	for _, i := range s {
		o = append(o, Seasons[i])
	}
	return strings.Join(o, ", ")
}

var (
	Seasons  = [4]string{"xuân", "hạ", "thu", "đông"}
	Weekdays = [7]string{"Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy", "Chủ nhật"}
	DayKeys  = [7]string{"t2", "t3", "t4", "t5", "t6", "t7", "cn"}
	SeasonID = [4]string{"xuan", "ha", "thu", "dong"}
)

// words reads the plain text files: who goes where when, and what is said.
//
//	lich.txt         id | conditions | 630 map:spot, 800 map:spot ...
//	loi_thoai/*.txt  @id  then  tags: text
//	chu.txt          @*group  then  tags: text
func (d *DB) words() error {
	b, err := fs.ReadFile(d.FS, "data/lich.txt")
	if err != nil {
		return err
	}
	for n, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		if len(q) != 3 {
			return fmt.Errorf("lich.txt:%d: need three parts", n+1)
		}
		pl := Plan{When: strings.Fields(q[1])}
		if len(pl.When) > 0 && pl.When[0] == "+" {
			pl.More, pl.When = true, pl.When[1:]
		}
		for _, s := range strings.Split(q[2], ",") {
			w := strings.Fields(s)
			if len(w) != 2 {
				return fmt.Errorf("lich.txt:%d: %q", n+1, s)
			}
			if t, err := strconv.Atoi(w[0]); err == nil && w[1] == "-" && pl.More {
				pl.Stops = append(pl.Stops, Stop{Min: t/100*60 + t%100})
				continue
			}
			t, err := strconv.Atoi(w[0])
			at := strings.SplitN(w[1], ":", 2)
			if err != nil || len(at) != 2 {
				return fmt.Errorf("lich.txt:%d: %q", n+1, s)
			}
			pl.Stops = append(pl.Stops, Stop{t/100*60 + t%100, at[0], at[1]})
		}
		for _, id := range strings.Fields(q[0]) {
			p := d.People[id]
			if p == nil {
				return fmt.Errorf("lich.txt:%d: nobody called %q", n+1, id)
			}
			p.Plans = append(p.Plans, pl)
		}
	}
	files, err := fs.Glob(d.FS, "data/loi_thoai/*.txt")
	if err != nil {
		return err
	}
	for _, file := range append(files, "data/chu.txt") {
		b, err := fs.ReadFile(d.FS, file)
		if err != nil {
			return err
		}
		who := ""
		for n, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			if l == "" || l[0] == '#' {
				continue
			}
			if l[0] == '@' {
				who = l[1:]
				if d.People[who] == nil && who[0] != '*' {
					return fmt.Errorf("%s:%d: nobody called %q", file, n+1, who)
				}
				continue
			}
			tag, text, ok := strings.Cut(l, ":")
			if !ok || who == "" {
				return fmt.Errorf("%s:%d: no tag", file, n+1)
			}
			q := Line{Text: strings.TrimSpace(text)}
			for _, t := range strings.Fields(tag) {
				if t[0] == '~' {
					q.Mood = t[1:]
				} else {
					q.Tags = append(q.Tags, t)
				}
			}
			if len(q.Tags) == 0 || q.Text == "" {
				return fmt.Errorf("%s:%d: needs a tag and words", file, n+1)
			}
			if p := d.People[who]; p != nil {
				p.Lines = append(p.Lines, q)
			} else {
				d.Texts[who] = append(d.Texts[who], q)
			}
		}
	}
	return nil
}

func (d *DB) check() error {
	var bad []string
	add := func(f string, a ...any) { bad = append(bad, fmt.Sprintf(f, a...)) }
	for _, p := range d.Folk {
		for _, i := range append(append([]string{}, p.Likes...), p.Hates...) {
			if d.Items[i] == nil {
				add("%s: no item %q", p.ID, i)
			}
		}
		for _, pl := range p.Plans {
			for _, s := range pl.Stops {
				if s.Map == "" {
					continue
				}
				id := s.Map
				if id == Hearth {
					id = "nha_minh3" // the smallest house a wife moves into
				}
				if m := d.Maps[id]; m == nil {
					add("%s: no map %q", p.ID, s.Map)
				} else if _, ok := m.Spots[s.Spot]; !ok {
					add("%s: no spot %s:%s", p.ID, s.Map, s.Spot)
				}
			}
		}
		if len(p.Plans) == 0 && !p.Guest && p.Kind != "than" {
			add("%s has no schedule", p.ID)
		}
	}
	for _, s := range d.ShopL {
		for _, g := range s.Groups {
			for _, i := range g.Goods {
				if i[0] != '@' && (d.Items[i] == nil || d.Items[i].Buy+d.Items[i].Price == 0) {
					add("shop %s: %q has no price", s.ID, i)
				}
			}
		}
		for _, p := range s.Staff {
			if d.People[p] == nil {
				add("shop %s: nobody called %q", s.ID, p)
			}
		}
	}
	d.checkWork(add)
	d.checkHerd(add)
	d.checkStory(add)
	d.checkFeasts(add)
	d.checkFairs(add)
	d.checkBazaar(add)
	d.checkVoyages(add)
	d.checkYears(add)
	d.checkOmens(add)
	d.checkMeet(add)
	for id, m := range d.Maps {
		if len(m.Ground) != m.H || len(m.Block) != m.H*2 {
			add("map %s: wrong size", id)
		}
		for _, c := range m.Doors {
			if to, _ := c[4].(string); to != "" && d.Maps[to] == nil {
				add("map %s: door to %q", id, to)
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return fmt.Errorf("data:\n  %s", strings.Join(bad, "\n  "))
	}
	return nil
}
