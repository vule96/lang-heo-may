package data

import "slices"

// Kind is a sort of animal one can keep.
type Kind struct {
	ID     string            `json:"id"`
	Name   string            `json:"ten"`
	Young  string            `json:"con"`
	House  string            `json:"nha"` // "" = it has the run of the farm
	Cost   int               `json:"gia"`
	Grow   int               `json:"lon"` // days until it is grown
	Feed   string            `json:"an"`  // cam, co or "" = it finds its own
	Give   string            `json:"cho"`
	Every  int               `json:"ky"`  // days from one egg, milking or shearing to the next
	How    string            `json:"lay"` // nhat = lies in the straw, or the tool it takes
	Hatch  int               `json:"ap"`
	Carry  int               `json:"thai"`
	Coats  map[string]int    `json:"mau"` // coat -> how common
	Colour map[string]string `json:"ten_mau"`
	Speed  float64           `json:"toc_do"`
	Size   int               `json:"to"` // half its width
	Voice  string            `json:"tieng"`
	Names  []string          `json:"goi"`
	Desc   string            `json:"mo_ta"`
	CoatL  []string          `json:"-"`
}

// Machine turns what the animals give into something dearer.
type Machine struct {
	ID    string            `json:"id"`
	Name  string            `json:"ten"`
	House string            `json:"nha"`
	Cost  int               `json:"gia"`
	Ore   string            `json:"quang"`
	N     int               `json:"so"`
	Size  [2]int            `json:"co"`
	Makes map[string][2]any `json:"doi"` // thing -> what it becomes, how many go into one
	Desc  string            `json:"mo_ta"`
}

// Turns says what a thing becomes in the machine and how many of it are needed.
func (m *Machine) Turns(id string) (to string, n int) {
	if q, ok := m.Makes[id]; ok {
		f, _ := q[1].(float64)
		to, _ = q[0].(string)
		return to, int(f)
	}
	return "", 0
}

// Trick is something a dog can learn once it is fond enough of its master.
type Trick struct {
	ID     string `json:"id"`
	Name   string `json:"ten"`
	Hearts int    `json:"tim"`
}

// Resident is an animal of the village: only there to be met.
type Resident struct {
	Map   string `json:"o"`
	Area  string `json:"vung"` // an area of the map, or
	Spot  string `json:"cho"`  // a spot and how far it strays from there
	Far   int    `json:"xa"`
	Kind  string `json:"loai"`
	Coat  string `json:"mau"` // "" = any
	Young bool   `json:"non"`
	N     int    `json:"so"`
	Words string `json:"loi"`
	Name  string `json:"ten"` // of a dog or a cat
	Owner string `json:"chu"` // who tells when it has young ones
	Herd  string `json:"dan"` // whose they are: such a herd is kept from day to day, "" = only a picture
}

func (d *DB) herd() error {
	var h struct {
		Kinds    []*Kind    `json:"loai"`
		Machines []*Machine `json:"may"`
		Tricks   []Trick    `json:"tro"`
		Village  []Resident `json:"lang"`
	}
	if err := read(d.FS, "data/vat_nuoi.json", &h); err != nil {
		return err
	}
	d.KindL, d.Machines, d.Tricks, d.Residents = h.Kinds, h.Machines, h.Tricks, h.Village
	for _, k := range d.KindL {
		d.Kinds[k.ID] = k
		for c := range k.Coats {
			k.CoatL = append(k.CoatL, c)
		}
		slices.Sort(k.CoatL)
	}
	return nil
}

func (d *DB) checkHerd(add func(string, ...any)) {
	thing := func(where, id string) {
		if d.Items[id] == nil {
			add("vat_nuoi %s: no item %q", where, id)
		}
	}
	for _, k := range d.KindL {
		if k.Give != "" {
			thing(k.ID, k.Give)
		}
		if k.How != "" && k.How != "nhat" {
			thing(k.ID, k.How)
		}
		if k.House != "" && d.Maps[k.House] == nil {
			add("vat_nuoi %s: no map %q", k.ID, k.House)
		}
		if len(k.Names) == 0 || k.Grow == 0 || k.Speed == 0 {
			add("vat_nuoi %s: needs names, lon and toc_do", k.ID)
		}
	}
	for _, r := range d.Residents {
		m, k := d.Maps[r.Map], d.Kinds[r.Kind]
		if m == nil || k == nil || r.Coat != "" && k.Coats[r.Coat] == 0 {
			add("vat_nuoi lang: %s %s on %s", r.Kind, r.Coat, r.Map)
			continue
		}
		if r.Herd != "" && d.People[r.Herd] == nil {
			add("vat_nuoi lang: nobody called %q", r.Herd)
		}
		if k.House == "" && (r.Name == "" || d.People[r.Owner] == nil) {
			add("vat_nuoi lang: a %s without ten or chu on %s", r.Kind, r.Map)
		} else if p := d.People[r.Owner]; k.House == "" && (p.Says("sap_"+r.Kind).Tags == nil || p.Says("lua_"+r.Kind).Tags == nil) {
			add("loi_thoai: %s has no line for sap_%s or lua_%s", r.Owner, r.Kind, r.Kind)
		}
		if _, area := m.Areas[r.Area]; !area && m.Spots[r.Spot][0] == nil {
			add("vat_nuoi lang: no place %s%s on %s", r.Area, r.Spot, r.Map)
		}
	}
	for _, m := range d.Machines {
		thing(m.ID, m.Ore)
		for from := range m.Makes {
			to, n := m.Turns(from)
			thing(m.ID, from)
			thing(m.ID, to)
			if n < 1 {
				add("vat_nuoi %s: how many %s?", m.ID, from)
			}
		}
	}
}
