package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// Later is something that will come of what has been done.
type Later struct {
	Day   int
	ID    string
	Tries int `json:",omitempty"` // days it has waited somewhere without being seen
}

// Entry is a line of the player's diary: what has happened and what he made of it.
type Entry struct {
	Day  int
	ID   string
	Text string
}

// Bulk is a large order: so many of a thing through the shipping bin before a certain day, at a better price.
type Bulk struct {
	Item string
	Left int
	Till int
	Pct  int
}

// Trend is a price that has gone up or down for a while.
type Trend struct {
	Item string
	Pct  int
	Till int
}

// Treasure is where somebody has buried something: a tile of a map.
type Treasure struct {
	Map  string
	X, Y int
}

const (
	quiet    = 4   // days that are left in peace after an event
	often    = 24  // of a hundred days that could have one
	certain  = 100 // a weight that means: whenever it fits
	sure     = 90  // or, from here on, as soon as the last event has had its days of peace
	patience = 10  // days a consequence waits for the player to walk by
)

// omens decides in the night what tomorrow has in store: first what was bound to come, then perhaps something new.
// At most one thing is told at home in the morning, and one waits somewhere.
func (s *State) omens(r *rand.Rand) {
	if o := s.db.Omen[s.Omen]; o != nil && o.Weight == 0 && s.Tries < patience { // a consequence he has not seen yet
		s.Later = append(s.Later, Later{s.Day, s.Omen, s.Tries + 1})
	}
	s.Omen, s.Tries = "", 0
	if b := s.Bulk; b != nil && s.Day > b.Till {
		s.Bulk = nil
		s.After(0, "don_hang.tre")
	}
	s.Trends = slices.DeleteFunc(s.Trends, func(t Trend) bool { return s.Day > t.Till })
	if s.Feast() != nil || s.Storm() || s.Fiancee != "" && s.WedDay <= s.Day {
		return
	}
	told := false
	s.Later = slices.DeleteFunc(s.Later, func(l Later) bool {
		o := s.db.Omen[l.ID]
		switch {
		case o == nil:
			return true
		case l.Day > s.Day || o.Map == "" && told || o.Map != "" && s.Omen != "":
			return false
		}
		if s.call(o); o.Map == "" {
			told = true
		} else {
			s.Tries = l.Tries
		}
		return true
	})
	if told || s.Omen != "" || s.Day < 8 {
		return
	}
	var l, first []*data.Omen
	var ws []int
	sum := 0
	for _, o := range s.db.OmenL {
		last := s.Count["chuyen_ngay:"+o.ID]
		if o.Weight == 0 || last > 0 && s.Day-last < o.Gap || !s.Fits(o.When...) {
			continue
		}
		if o.Weight >= certain {
			s.call(o)
			return
		}
		if o.Weight >= sure {
			first = append(first, o)
			continue
		}
		w := o.Weight
		if last == 0 { // what has never happened comes sooner
			w *= 2
		}
		l, ws, sum = append(l, o), append(ws, w), sum+w
	}
	if s.Day-s.Count["su_kien"] < quiet {
		return
	}
	if len(first) > 0 { // the heaviest of those that are bound to come; one of them when there are several
		slices.SortStableFunc(first, func(a, b *data.Omen) int { return b.Weight - a.Weight })
		n := slices.IndexFunc(append(first, &data.Omen{}), func(o *data.Omen) bool { return o.Weight < first[0].Weight })
		s.call(first[r.IntN(n)])
		return
	}
	if sum == 0 || r.IntN(100) >= often*s.Pct("chuyen")/100 {
		return
	}
	k := r.IntN(sum)
	for i, o := range l {
		if k -= ws[i]; k < 0 {
			s.call(o)
			return
		}
	}
}

// call brings an event on: told in the morning, or waiting in its place.
func (s *State) call(o *data.Omen) {
	s.Count["su_kien"] = s.Day
	if o.Map == "" {
		s.Morn = append(s.Morn, "chuyen:"+o.ID)
		return
	}
	s.Omen = o.ID
}

// Waiting is the event that waits somewhere at this hour, nil for none.
func (s *State) Waiting() *data.Omen {
	if o := s.db.Omen[s.Omen]; o != nil && s.Clock() >= o.From && s.Clock() <= o.To {
		return o
	}
	return nil
}

// Begin marks an event as met.
func (s *State) Begin(o *data.Omen) {
	if s.Omen == o.ID {
		s.Omen, s.Tries = "", 0
	}
	s.Count["chuyen_ngay:"+o.ID] = s.Day
	if o.Weight > 0 {
		s.Count["chuyen_lan:"+o.ID]++
	}
}

// After calls an event in so many days.
func (s *State) After(days int, id string) {
	s.Later = append(s.Later, Later{Day: s.Day + days, ID: id})
}

// Write puts a line into the diary. key = event.how: the neighbours talk about it for a while.
func (s *State) Write(key, text string) {
	s.Diary = append(s.Diary, Entry{s.Day, key, text})
	s.Count["su:"+key] = s.Day + 1
	if q := s.Fair(); q != nil && q.Mishap != "" {
		if how, ok := strings.CutPrefix(key, q.Mishap+"."); ok {
			q.How = how
		}
	}
}

// Fits checks conditions; a dash in front turns one round. The words are listed in data/bat_ngo/troi_dat.txt.
func (s *State) Fits(words ...string) bool {
	for _, w := range words {
		q, no := strings.CutPrefix(w, "-")
		k, arg, _ := strings.Cut(q, ":")
		n, _ := strconv.Atoi(arg)
		pair := func() (string, int) {
			id, m, _ := strings.Cut(arg, ":")
			n, _ := strconv.Atoi(m)
			return id, max(1, n)
		}
		yes := false
		switch k {
		case "ngay":
			yes = s.Day >= n
		case "tien":
			yes = s.Money >= n
		case "sau_bao":
			yes = s.Day > 0 && s.Count["wreck_day"] == s.Day && !s.Storm()
		case "tanh_mua":
			yes = s.Day > 0 && s.Count["uot"] == s.Day && !s.Wet()
		case "cay":
			for i := range s.Tiles {
				if t := &s.Tiles[i]; t.K == Tilled && t.Crop != "" && !t.Dead {
					n--
				}
			}
			yes = n <= 0
		case "vat":
			yes = len(s.strays()) >= n
		case "nuoi":
			yes = slices.ContainsFunc(s.Beasts, func(b *Beast) bool { return b.Kind == arg && s.Grown(b) && b.Sick == 0 })
		case "chuong_trong":
			yes = s.Stalls("chuong_bo") >= n
		case "co_cho", "co_meo":
			b := s.Pet(k[3:])
			yes = b != nil && s.Grown(b)
		case "co_kho":
			yes = s.Fodder >= n
		case "xay":
			yes = s.Count["xay:"+arg] > 0
		case "lang":
			yes = s.Stands(arg)
		case "quen":
			yes = s.Rel(arg).Met
		case "tim":
			id, m := pair()
			yes = s.Rel(id).Hearts() >= m
		case "do":
			id, m := pair()
			yes = s.Has(id) >= m
		case "dem":
			yes = s.Count[arg] > 0
		case "vua": // it stands in the diary, and not longer than a year
			yes = slices.ContainsFunc(s.Diary, func(e Entry) bool {
				what, _, _ := strings.Cut(e.ID, ".")
				return (e.ID == arg || what == arg) && s.Day-e.Day <= YearDays
			})
		case "cach": // it was written so many days ago, or a week more
			id, m := pair()
			yes = slices.ContainsFunc(s.Diary, func(e Entry) bool {
				what, _, _ := strings.Cut(e.ID, ".")
				return (e.ID == id || what == id) && s.Day-e.Day >= m && s.Day-e.Day <= m+7
			})
		case "moi_xong": // a public work of the last weeks: the feast may have to wait for another one to be over
			yes = s.Recent("lang:"+arg, apart+6)
		case "buoc": // buoc:cu_lao:2 = the story of that land has come to its second step
			id, m := pair()
			yes = s.Reached(id) >= m
		case "ghe": // somebody from there is here, or has been here so many times: ghe:cu_lao, ghe:cu_lao:2
			if id, m := pair(); strings.Contains(arg, ":") {
				yes = s.Count["ghe:"+id] >= m
			} else {
				yes = slices.ContainsFunc(s.Boats, func(v *Voyage) bool { return v.Land == arg && v.Day <= s.Day && s.Day <= v.Till })
			}
		case "lau": // lau:sau_2_ve:20 = that scene was played so many days ago at the least
			id, m := pair()
			yes = s.Seen(id) && s.Day+1-s.Count["canh:"+id] >= m
		case "o_lai": // somebody who has come by boat stays for a while
			yes = s.Count["o_lai:"+arg] > s.Day
		case "suong":
			yes = s.Mist()
		case "mua_dem": // it has rained in the night, and the morning is fine
			yes = s.Day > 0 && s.Count["mua_dem"] == s.Day
		case "nam": // nam:han = this year is one of drought
			yes = s.Vintage().Has(arg)
		case "nam_ngoai":
			yes = s.vintage(s.Year() - 1).Has(arg)
		case "nam_thu":
			yes = s.Year() >= n
		case "mung": // mung:2:6 = from the second to the sixth of a season
			a, z, _ := strings.Cut(arg, ":")
			from, _ := strconv.Atoi(a)
			to, _ := strconv.Atoi(z)
			yes = s.Date() >= from && s.Date() <= max(from, to)
		case "le": // a custom in force
			yes = s.Law(arg) != nil
		case "xet_le": // there is one to look back on tonight
			l, _ := s.Review()
			yes = l != nil
		case "xin_le": // and two that somebody asks for
			yes = len(s.Motions) == 2
		case "tung_le": // or it has once been
			yes = s.Count["co_le:"+arg] > 0 && s.Count["co_le:"+arg] <= s.Year()
		case "bia": // so many pieces of the old stone have been found
			yes = s.Pieces() >= n
		case "manh": // this one has
			yes = s.Count["manh:"+arg] > 0
		case "bia_yen": // and none for so many days
			yes = s.Count["bia_ngay"] == 0 || s.Day+1-s.Count["bia_ngay"] >= n
		case "co_vo":
			yes = s.Wife != nil
		case "vo_la":
			yes = s.Wife != nil && s.Wife.ID == arg
		case "con_tuoi": // there is a child of so many days
			yes = slices.ContainsFunc(s.Kids, func(k *Kid) bool { return s.Age(k) >= n })
		default:
			yes = s.holds([]string{q})
		}
		if yes == no {
			return false
		}
	}
	return true
}

// strays are the animals of the barns that could get lost: grown, at home, not near their time, not on eggs.
func (s *State) strays() []*Beast {
	var l []*Beast
	for _, b := range s.Beasts {
		if s.Of(b).House != "" && s.Grown(b) && b.Due == 0 && b.Nest == 0 && !b.Away {
			l = append(l, b)
		}
	}
	return l
}

// deeds are what an event can do to the farm or the village: "lam <name> <numbers>" in a scene. The answer is a short note
// for the player, "" for none.
var deeds = map[string]func(s *State, r *rand.Rand, a args) string{
	// the field
	"hai_cay": func(s *State, r *rand.Rand, a args) string { // so many of a hundred plants die
		n := 0
		for _, t := range s.plants(false) {
			if r.IntN(100) < a.n(0) {
				t.Dead, t.Ripe = true, false
				n++
			}
		}
		if n == 0 {
			return ""
		}
		return "Mất " + number(n) + " gốc cây trồng."
	},
	"cuu_cay": func(s *State, r *rand.Rand, a args) string { // and so many of a hundred stand up again
		n := 0
		for _, t := range s.plants(true) {
			if c := s.db.Crops[t.Crop]; c != nil && c.Grows(s.Season()) && r.IntN(100) < a.n(0) {
				t.Dead = false
				n++
			}
		}
		if n == 0 {
			return ""
		}
		return "Cứu được " + number(n) + " gốc cây trồng."
	},
	"dung_rao": func(s *State, r *rand.Rand, a args) string {
		for i := range s.Tiles {
			if t := &s.Tiles[i]; t.K == Branch && t.Age > 0 {
				t.K, t.Age = uint8(t.Age), 0
			}
		}
		return ""
	},
	"lon_cay": func(s *State, r *rand.Rand, a args) string { // everything gains so many days
		for range a.n(0) {
			s.quicken(len(s.Tiles))
		}
		return ""
	},
	"ngot": func(s *State, r *rand.Rand, a args) string { // and gets better
		for _, t := range s.plants(false) {
			t.Care += a.n(0)
		}
		return ""
	},
	"tuoi": func(s *State, r *rand.Rand, a args) string { s.soak(false); return "" },
	"ho": func(s *State, r *rand.Rand, a args) string { // the pit in the middle, so many tiles wide on each side
		for dy := -a.n(0); dy <= a.n(0); dy++ {
			for dx := -a.n(0) - 1; dx <= a.n(0); dx++ {
				if t := s.At(24+dx, 34+dy); t != nil {
					*t = Tile{}
				}
			}
		}
		return ""
	},
	"bat_sau": func(s *State, r *rand.Rand, a args) string { // the village picks the caterpillars, so many of a hundred
		n := 0
		for i := range s.Tiles {
			if t := &s.Tiles[i]; t.Bug && r.IntN(100) < a.n(0) {
				t.Bug = false
				n++
			}
		}
		if n == 0 {
			return ""
		}
		return "Bắt sâu trên " + number(n) + " gốc cây."
	},
	"cham_vuon": func(s *State, r *rand.Rand, a args) string { // the judges walk round: what grows, what lies about
		wild, crops := 0, 0
		for i := range s.Tiles {
			switch t := &s.Tiles[i]; {
			case t.K == Weed || t.K == Stone || t.K == Branch || t.Dead:
				wild++
			case t.K == Sapling || t.K == Tilled && t.Crop != "":
				crops++
			}
		}
		s.Count["vuon_1"], s.Count["vuon_2"] = b2i(wild <= 25 && crops >= 24), b2i(wild <= 90 && crops >= 9)
		return ""
	},
	// the barns
	"lac": func(s *State, r *rand.Rand, a args) string {
		if l := s.strays(); len(l) > 0 {
			s.Lost = l[r.IntN(len(l))]
			s.Beasts = slices.DeleteFunc(s.Beasts, func(b *Beast) bool { return b == s.Lost })
		}
		return ""
	},
	"tim_thay": func(s *State, r *rand.Rand, a args) string {
		if s.Lost != nil {
			s.Lost.Out = false
			s.Lost.Warm(a.n(0))
			s.Beasts = append(s.Beasts, s.Lost)
			s.Lost = nil
		}
		return ""
	},
	"so_dan":  func(s *State, r *rand.Rand, a args) string { s.stir(-a.n(0)); return "" },
	"vui_dan": func(s *State, r *rand.Rand, a args) string { s.stir(a.n(0)); return "" },
	"sinh_doi": func(s *State, r *rand.Rand, a args) string { // a calf that nobody has counted on
		if s.Stalls("chuong_bo") > 0 {
			s.Join("bo", AnyCoat(s.db.Kinds["bo"], r), "", 0).Warm(200)
		}
		return ""
	},
	"them_co": func(s *State, r *rand.Rand, a args) string { s.Fodder += a.n(0); return "" },
	"chuot": func(s *State, r *rand.Rand, a args) string {
		n := s.Fodder * a.n(0) / 100
		s.Fodder -= n
		s.Grain -= s.Grain * a.n(0) / 100
		if n == 0 {
			return ""
		}
		return "Mất " + number(n) + " bó cỏ khô."
	},
	// money and trade
	"trom": func(s *State, r *rand.Rand, a args) string {
		n := min(6000, s.Money*a.n(0)/100)
		s.Money -= n
		s.Count["trom_tien"] = n
		return "Mất " + number(n) + " xu."
	},
	"tra_trom": func(s *State, r *rand.Rand, a args) string {
		n := s.Count["trom_tien"] * a.n(0) / 100
		s.Count["trom_tien"] = 0
		if n == 0 {
			return ""
		}
		s.Money += n
		return "Nhận lại " + number(n) + " xu."
	},
	"mat_tien": func(s *State, r *rand.Rand, a args) string { s.Money -= min(s.Money, a.n(0)); return "" },
	"gia": func(s *State, r *rand.Rand, a args) string { // gia item percent days; ? = anything people buy, "=" = the last one again
		it := a.s(0)
		switch n := len(s.Trends); {
		case it == "?":
			it = s.fashion(r)
		case it == "=" && n > 0:
			it, s.Trends = s.Trends[n-1].Item, s.Trends[:n-1]
		}
		s.Trends = append(slices.DeleteFunc(s.Trends, func(t Trend) bool { return t.Item == it }), Trend{it, a.n(1), s.Day + a.n(2)})
		return ""
	},
	"manh":     func(s *State, r *rand.Rand, a args) string { s.find(a.n(0)); return "" },
	"ghep_bia": func(s *State, r *rand.Rand, a args) string { s.mount(); return "" },
	"dat_hang": func(s *State, r *rand.Rand, a args) string {
		s.Bulk = &Bulk{s.fashion(r), 12 + 4*r.IntN(5), s.Day + a.n(0), 220}
		return ""
	},
	"chia_dat": func(s *State, r *rand.Rand, a args) string {
		if s.Bulk != nil {
			s.Bulk.Left = (s.Bulk.Left + 1) / 2
		}
		return ""
	},
	"bo_dat": func(s *State, r *rand.Rand, a args) string { s.Bulk = nil; return "" },
	// things that last for some days
	"han":      lasts("han"),      // drought: half a can
	"cau_troi": lasts("cau_troi"), // the bridge is gone
	"cum":      lasts("cum"),      // the flu keeps half the village in bed
	"mo_dong":  lasts("mo_dong"),  // the lower mine is shut
	"cong_mot": lasts("cong_mot"), // somebody waters the field
	"khoe":     func(s *State, r *rand.Rand, a args) string { s.Count["cum"] = 0; return "" },
	"dong_quan": func(s *State, r *rand.Rand, a args) string {
		s.Count["dong:"+a.s(0)] = s.Day + a.n(1)
		return ""
	},
	// the rest
	"met": func(s *State, r *rand.Rand, a args) string { s.Tired = min(99, max(0, s.Tired+a.n(0))); return "" },
	"than": func(s *State, r *rand.Rand, a args) string { // everybody he knows
		for _, p := range s.db.Folk {
			if s.Rel(p.ID).Met && p.Kind == "" {
				s.Warm(p.ID, a.n(0))
			}
		}
		return ""
	},
	"cong_thuc": func(s *State, r *rand.Rand, a args) string {
		if d := s.Secret(); d != nil {
			return "Chép được món mới: " + d.Name + "."
		}
		return ""
	},
	"kho_bau": func(s *State, r *rand.Rand, a args) string {
		c := s.db.Caches[r.IntN(len(s.db.Caches))]
		s.Dig = &Treasure{c.Map, c.X, c.Y}
		return ""
	},
	"gop": func(s *State, r *rand.Rand, a args) string { // somebody pays towards what the village is building
		for _, p := range s.Works() {
			s.Money += a.n(0)
			if n := s.Donate(p, "tien", a.n(0)); n > 0 {
				s.Money -= a.n(0) - n
				return "Làng góp " + number(n) + " xu cho " + p.Name + "."
			}
			s.Money -= a.n(0)
		}
		return ""
	},
}

// args are the words behind the name of a deed.
type args []string

func (a args) s(i int) string {
	if i < len(a) {
		return a[i]
	}
	return ""
}

func (a args) n(i int) int { n, _ := strconv.Atoi(a.s(i)); return n }

func lasts(key string) func(*State, *rand.Rand, args) string {
	return func(s *State, _ *rand.Rand, a args) string { s.Count[key] = s.Day + a.n(0); return "" }
}

// Can tells whether there is such a deed.
func Can(what string) bool { return deeds[what] != nil }

// Do lets something happen.
func (s *State) Do(what string, a ...string) string { return deeds[what](s, s.Rand2(len(what)), a) }

// plants are the crops in the field, dead ones or living ones.
func (s *State) plants(dead bool) []*Tile {
	var l []*Tile
	for i := range s.Tiles {
		if t := &s.Tiles[i]; t.K == Tilled && t.Crop != "" && t.Dead == dead {
			l = append(l, t)
		}
	}
	return l
}

// stir pleases or frightens everybody in the barns.
func (s *State) stir(n int) {
	for _, b := range s.Beasts {
		if s.Of(b).House != "" {
			b.Warm(n)
		}
	}
}

// fashion is a thing people buy: a crop of the season, or something the farm sells often.
func (s *State) fashion(r *rand.Rand) string {
	var l []string
	for _, c := range s.db.CropL {
		if c.Grows(s.Season()) && !c.Grass && !c.Flower && s.db.Items["hat_"+c.ID] != nil && s.db.Items["hat_"+c.ID].Buy > 0 {
			l = append(l, c.ID)
		}
	}
	for _, id := range []string{"trung", "sua_bo", "trung_vit", "ca_chep", "mat_ong"} {
		if s.Count["ship:"+id] > 5 || len(l) == 0 {
			l = append(l, id)
		}
	}
	return l[r.IntN(len(l))]
}

// trend is the price of a thing today, of a hundred.
func (s *State) trend(id string) int {
	for _, t := range s.Trends {
		if t.Item == id {
			return t.Pct
		}
	}
	return 100
}

// Shut tells whether a place is closed because something has happened there.
func (s *State) Shut(id string) bool { return s.Count["dong:"+id] > s.Day }

// Flood tells whether the bridge between the two villages is gone.
func (s *State) Flood() bool { return s.Count["cau_troi"] > s.Day }

// thanks is what the grateful do in the night: somebody waters, and near the stone from the sky everything grows faster.
func (s *State) thanks() {
	if s.Count["cong_mot"] >= s.Day {
		s.soak(false)
	}
	if s.Count["da_troi"] > 0 && s.Day%3 == 0 {
		for y := FieldY + FieldH - 10; y < FieldY+FieldH; y++ {
			for x := FieldX + FieldW - 10; x < FieldX+FieldW; x++ {
				s.ripen(s.At(x, y))
			}
		}
	}
}

// Unearth digs at a tile; true = the treasure was there.
func (s *State) Unearth(m string, x, y int) bool {
	if d := s.Dig; d == nil || d.Map != m || x < d.X-1 || x > d.X+1 || y < d.Y-1 || y > d.Y+1 {
		return false
	}
	s.Dig = nil
	s.Draw("ban_do_cu", 1)
	return true
}
