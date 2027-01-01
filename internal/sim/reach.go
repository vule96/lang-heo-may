package sim

import (
	"heomay/internal/data"
	"slices"
)

// The board asks only for what can be brought in time. Chance finds and gifts do not count.

// counters are the things sold over a counter that has no shelves in cua_hang.json: shop, thing, the goods it comes in, how many of it those hold.
var counters = []struct {
	shop, id, pack string
	n              int
}{{"nha_ong", "mat_ong", "mat_ong", 1}, {"trai_bo", "co_kho", "bo_co", 10}}

// InReach tells whether the player can have n of a thing within so many days: he has it, can buy it,
// it lies or swims about in this season, his animals, hives and jars give it, or it ripens in time on his land.
func (s *State) InReach(id string, n, days int) bool {
	if n -= s.Stock(id) + s.Larder(id) - s.Has(id); id == "co_kho" {
		n -= s.Fodder
	}
	if n -= s.comes(id, days); n <= 0 {
		return true
	}
	return s.sold(id, n, days) || s.swims(id, days) || s.flies(id, days) || s.mined(id, days) || s.made(id, n, days)
}

// seasonIn is which one it will be in so many days.
func (s *State) seasonIn(days int) int { return (s.Day + days) / DaysInSeason % 4 }

// oneOf tells whether some day until then belongs to one of the seasons.
func (s *State) oneOf(seasons []int, days int) bool {
	for d := range days + 1 {
		if slices.Contains(seasons, s.seasonIn(d)) {
			return true
		}
	}
	return false
}

// comes counts what his own land, animals, hives and jars bring until then, and two thirds of what lies about: nobody finds all of it.
func (s *State) comes(id string, days int) (n int) {
	for _, p := range []*Plot{s.Plot("nong_trai"), s.Plot("nha_kinh")} {
		if p == nil {
			continue
		}
		for i := range p.T {
			n += s.bears(p, &p.T[i], id, days)
		}
	}
	for _, e := range s.Eggs {
		n += b2i(e.ID == id)
	}
	for _, b := range s.Beasts {
		if k := s.Of(b); k.Give == id && s.Grown(b) && b.Sick == 0 && b.Nest == 0 && !b.Away && (k.How == "nhat" || s.Owns(k.How)) && b.Wait <= days {
			n += (days-b.Wait)/k.Every + 1
		}
	}
	for _, h := range s.Hives {
		if h.Ready > 0 && h.Kind == id {
			n += h.Ready
		}
		if s.seasonIn(days) != 3 && s.Season() != 3 && s.blossom() == id {
			n += min(3-h.Ready, (h.Days+days)/jarDays)
		}
	}
	for _, t := range s.Trays {
		if id == "ken_tam" && (t.Stage() == 3 || t.Stage() == 2 && t.Left() <= days) {
			n += max(4, 14-2*t.Missed)
		}
	}
	for _, j := range s.Jars {
		if j.N > 0 && j.To == id && s.Day+days-j.Day >= 3 {
			n += j.N
		}
	}
	for _, l := range s.Logs {
		n += s.yields(l.K, id)
	}
	return n + s.lies(id, days)*2/3
}

// yields is what clearing a tile gives with the tools he has now.
func (s *State) yields(k uint8, id string) int {
	switch {
	case id == "go" && k == Branch, id == "da" && k == Stone:
		return 1
	case id == "go" && k == Stump:
		return 6
	case id == "go" && k == BigStump && s.Tools["riu"] >= data.Silver:
		return 14
	case id == "da" && k == Rock && s.Tools["bua"] >= data.Silver:
		return 10
	case id == "da" && k == Boulder && s.Tools["bua"] >= data.Gold:
		return 24
	}
	return 0
}

// bears is how many of a thing one tile will have given by then, if it is watered every day.
func (s *State) bears(p *Plot, t *Tile, id string, days int) (n int) {
	if t.K == Sapling && t.Crop == id {
		n = 3 * b2i(t.Ripe)
		for d := 1; d <= days; d++ {
			if age := t.Age + d; age >= fruitDays && age%fruitRest == 0 && (p.Glass || s.db.Fruits[id].Season == s.seasonIn(d)) {
				n += 3
			}
		}
		return n
	}
	c := s.db.Crops[id]
	if t.K != Tilled || c == nil || t.Crop != id || t.Dead {
		return s.yields(t.K, id)
	}
	if t.Ripe {
		return 1
	}
	pace := s.Pct("lon") * s.Pct("lon_"+s.db.Sort(id)) / 100
	if p.Glass {
		if pace = 100; s.Count["kinh_vo"] > 0 && !c.Grows(s.Season()) {
			return 0
		}
	}
	wait := ((c.Days-t.Age)*100 + min(pace, 100) - 1) / max(1, min(pace, 100))
	return b2i(wait <= days && (p.Glass || c.Grows(s.seasonIn(wait))))
}

// lies is how many of a thing the country offers until then, as scatter lays them out.
func (s *State) lies(id string, days int) int {
	sum := 0
	for d := range days + 1 {
		for m, n := range lots {
			all, mine := 0, 0
			for _, f := range s.db.Forage {
				if f.Sky == "" && in(f.Maps, m) && inInts(f.Season, s.seasonIn(d)) {
					if all += f.Weight; f.ID == id {
						mine += f.Weight
					}
				}
			}
			if mine > 0 {
				sum += 100 * n * mine / all
			}
		}
	}
	return sum / 100 * s.Pct("hai") / 100
}

// sold: a shop has it, opens in time, and he can pay. A pedlar may not come.
func (s *State) sold(id string, n, days int) bool {
	opens := func(sh *data.Shop) bool {
		for d := range days + 1 {
			if sh.ID != "lai_xa" && !slices.Contains(sh.Rest, (s.Day+d)%7) && s.Count["dong:"+sh.ID] <= s.Day+d {
				return true
			}
		}
		return false
	}
	for _, sh := range s.db.ShopL {
		for tab := range sh.Groups {
			if in(sh.Groups[tab].Goods, id) && opens(sh) {
				for _, g := range s.Shelf(sh, tab) {
					if g.Item.ID == id && g.Cost*n <= s.Money {
						return true
					}
				}
			}
		}
	}
	for _, q := range counters {
		if q.id == id && opens(s.db.Shops[q.shop]) && s.db.Items[q.pack].Buy*((n+q.n-1)/q.n) <= s.Money {
			return true
		}
	}
	return false
}

// swims: the rod he has brings it up in this season, rain or not.
func (s *State) swims(id string, days int) bool {
	f := s.db.Fish[id]
	rod := s.Stock("can_cau") > 0 || slices.ContainsFunc(s.Rack, func(b Stack) bool { return b.ID == "can_cau" && b.N > 0 })
	return f != nil && rod && !f.King && f.Sky != "mua" && f.Tier <= s.Tools["can_cau"] && s.oneOf(f.Seasons, days)
}

// flies: an insect of the season, for whoever has a net.
func (s *State) flies(id string, days int) bool {
	b := s.db.Bugs[id]
	return b != nil && b.Sky != "mua" && s.oneOf(b.Seasons, days) && (s.Stock("vot") > 0 || s.sold("vot", 1, days))
}

// mined: it lies no deeper than the next halt below where he has been, in a mine that is open.
func (s *State) mined(id string, days int) bool {
	for name, m := range s.db.Mines {
		if name == "mo_ho" && !s.oneOf([]int{3}, days) || name == "mo_thac" && s.Count["mo_dong"] > s.Day+days/2 {
			continue
		}
		deep := s.Count["sau:"+name]
		if id == "da" && deep > 0 {
			return true
		}
		for _, l := range slices.Concat(m.Ore, m.Earth) {
			if l.ID == id && l.From <= deep+Stop {
				return true
			}
		}
	}
	return false
}

// made: a machine, a jar or the stove turns out what is missing, from things within reach themselves.
func (s *State) made(id string, n, days int) bool {
	for _, m := range s.db.Machines {
		for from := range m.Makes {
			if to, k := m.Turns(from); to == id && s.Owns(m.ID) && s.InReach(from, k*n, days) {
				return true
			}
		}
	}
	for _, b := range s.db.Brews {
		if b.To == id && days > 3 && slices.ContainsFunc(s.Jars, func(j Jar) bool { return j.N == 0 }) && s.InReach(b.From, n, days-3) {
			return true
		}
	}
	d := s.db.Dish[id]
	return d != nil && s.Count["nha"] > 0 && s.Knows(id) && !slices.ContainsFunc(d.Tools, func(t string) bool { return !s.Kitchen(t) }) &&
		!slices.ContainsFunc(d.Order, func(need string) bool {
			return !slices.ContainsFunc(s.db.Fits(need), func(q string) bool { return s.InReach(q, n*d.Needs[need], days) })
		})
}
