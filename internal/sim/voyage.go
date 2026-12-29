package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Voyage is a trader on his way here, or at the landing already.
type Voyage struct {
	Land string
	Day  int    // he is here from
	Till int    // to, that day included
	Said int    // the day people have been told
	Odd  string `json:",omitempty"` // tre = later than told, ket = kept by the wind, nham = with somebody else's load, hai = two at once, nuoc = only for water
	Load string `json:",omitempty"` // whose goods he has on board by mistake
	Ask  string `json:",omitempty"` // the riddle on his pole, or the locked chest he has brought
	Met  bool   `json:",omitempty"` // the player has spoken to him
	Sent bool   `json:",omitempty"` // he takes something along
	Done bool   `json:",omitempty"` // his own way of doing business has had its turn
	Off  int    `json:",omitempty"` // so many percent less for the player this time
	Told int    `json:",omitempty"` // stories he has been told for his goods, or words he has taught
	Tale bool   `json:",omitempty"` // a scene of his has been played
	At   int    `json:",omitempty"` // which of the two berths he lies at
}

// Parcel is a thing that has gone away on a boat; ID @name = a letter with a scene of its own.
type Parcel struct {
	Land, ID string
	Q        int
	Day      int // the morning on which an answer comes
}

const (
	between = 24 // days before another land finds its way here
	spare   = 4  // days of rest at the landing, at the least
	// Ears is how many stories somebody wants to hear for his goods on one voyage.
	Ears = 3
)

// From is where a voyage comes from.
func (s *State) From(v *Voyage) *data.Land { return s.db.Land(v.Land) }

func (v *Voyage) here(day int) bool { return v.Day <= day && day <= v.Till }

// Moored are the traders who are here today by one of the ways: song or nui.
func (s *State) Moored(way string) (l []*Voyage) {
	for _, v := range s.Boats {
		if s.From(v).Way == way && v.here(s.Day) {
			l = append(l, v)
		}
	}
	slices.SortStableFunc(l, func(a, b *Voyage) int { return a.At - b.At })
	return l
}

// Ashore finds the voyage of somebody who is here today, nil = he is not.
func (s *State) Ashore(who string) *Voyage {
	for _, v := range s.Boats {
		if s.From(v).Who == who && v.here(s.Day) {
			return v
		}
	}
	return nil
}

// Expected is the next one people know of: from two days before he had said he would come.
func (s *State) Expected() *Voyage {
	for _, v := range s.Boats {
		if s.From(v).Way == "song" && s.Day >= v.Said-2 && s.Day <= v.Till {
			return v
		}
	}
	return nil
}

// Reached is how far the story of a land has come.
func (s *State) Reached(land string) int { return s.Count["mien:"+land] }

// Further takes it on, never back.
func (s *State) Further(land string, n int) { s.Count["mien:"+land] = max(n, s.Reached(land)) }

// known tells whether the player has done business with somebody from there.
func (s *State) known(l *data.Land) bool { return s.Count["ghe:"+l.ID] > 0 }

// voyages settles who is on the way here, and what has come back.
func (s *State) voyages() {
	left := s.Parcels[:0]
	for _, p := range s.Parcels {
		if s.Day >= p.Day {
			s.Morn = append(s.Morn, "hoi_am:"+p.Land+":"+p.ID+":"+strconv.Itoa(p.Q))
		} else {
			left = append(left, p)
		}
	}
	s.Parcels = left
	s.Boats = slices.DeleteFunc(s.Boats, func(v *Voyage) bool {
		if s.Day <= v.Till {
			return false
		}
		s.Count["ghe_di:"+s.From(v).Way] = s.Day
		return true
	})
	if !s.Stands("ben") {
		return
	}
	for _, way := range [2]string{"song", "nui"} {
		if !slices.ContainsFunc(s.Boats, func(v *Voyage) bool { return s.From(v).Way == way }) {
			s.setOut(way)
		}
	}
	for _, v := range s.Boats {
		if v.Day == s.Day {
			s.unload(v)
		}
	}
	s.moor()
	s.ashore()
}

// setOut picks who comes next by one of the ways, and when.
func (s *State) setOut(way string) {
	r := rand.New(rand.NewPCG(s.Seed+uint64(s.Day), uint64(len(way))*977))
	last := s.Count["ghe_di:"+way]
	if last == 0 { // the first one has to hear of the landing before
		last = s.Count["lang:ben"] + 1
		if way == "nui" {
			last += 12
		}
	}
	day := max(s.Day+3, last+spare*s.Pct("ghe")/100+r.IntN(5))
	if day > s.Day+8 {
		return
	}
	stay := 1 + r.IntN(2)
	var l []*Voyage
	come := func(land, odd string) *Voyage {
		v := &Voyage{Land: land, Day: day, Said: day, Till: day + stay, Odd: odd}
		l = append(l, v)
		return v
	}
	if way == "song" && s.Count["tim_ut"] == 1 { // those two have to meet
		come("pho_den", "hai")
		come("xeo_dua", "hai")
	} else {
		w := make([]int, len(s.db.Lands))
		fresh := s.Count["mien_moi"] == 0 || s.Day-s.Count["mien_moi"] >= between
		for i, l := range s.db.Lands {
			n := s.Count["toi:"+l.ID]
			if l.Way != way || !s.fitsOn(day, l.When) || n == 0 && !fresh {
				continue
			}
			switch w[i] = 3; {
			case n == 0:
				w[i] = 40 >> min(3, i) // in the order of the file, more or less
			case !s.known(l): // nobody was at the landing: he tries again
				w[i] = 12
			case s.Count["ghe_cuoi:"+way] == i+1:
				w[i] = 1
			}
		}
		i := lot(r, w)
		if i < 0 {
			return
		}
		q := s.db.Lands[i]
		v := come(q.ID, "")
		switch k := r.IntN(100); {
		case way == "nui": // goods on a shelf are in no hurry
			v.Till += 3
		case !s.known(s.db.Lands[0]): // the very first one sounds the depth of the landing, till he has met somebody
			v.Odd = "nuoc"
		case !s.known(q):
		case k < 14:
			v.Odd, v.Day, v.Till = "tre", v.Day+2, v.Till+2
		case k < 24:
			v.Odd, v.Till = "ket", v.Till+3
		case k < 36:
			if v.Load = s.other(r, q.ID); v.Load != "" {
				v.Odd = "nham"
			}
		case k < 50:
			if o := s.other(r, q.ID); o != "" {
				v.Odd = "hai"
				come(o, "hai")
			}
		}
		s.Count["ghe_cuoi:"+way] = i + 1
		if s.Count["toi:"+q.ID] == 0 {
			s.Count["mien_moi"] = s.Day
		}
	}
	for clash := way == "song"; clash; { // no feast at the landing while they are here
		clash = false
		for d := l[0].Day; d <= l[0].Till && !clash; d++ {
			if f := s.dated(d); f != nil && f.Map == "ben_thuyen" {
				for n := d + 1 - l[0].Day; !clash; clash = true {
					for _, v := range l {
						v.Day, v.Till, v.Said = v.Day+n, v.Till+n, v.Said+n
					}
				}
			}
		}
	}
	for _, v := range l {
		s.Count["toi:"+v.Land]++
	}
	s.Boats = append(l, s.Boats...)
}

// other is another land by the river that has done business here and may come now, "" = none.
func (s *State) other(r *rand.Rand, not string) string {
	var o []string
	for _, l := range s.db.Lands {
		if l.ID != not && l.Way == "song" && s.known(l) && s.fitsOn(s.Day, l.When) {
			o = append(o, l.ID)
		}
	}
	if len(o) == 0 {
		return ""
	}
	return o[r.IntN(len(o))]
}

// unload settles on the day he comes what hangs on his pole, or which chest he has brought: something new in the order of the
// file, or else what has not been seen for the longest time.
func (s *State) unload(v *Voyage) {
	best := 1 << 30
	look := func(key, id string, ok bool) {
		if n := s.Count[key+id]; ok && n < best {
			best, v.Ask = n, id
		}
	}
	switch s.From(v).Kind {
	case "beo":
		for _, q := range s.db.Poles {
			look("beo:", q.ID, s.Fits(q.When...) && (q.Step == 0 || q.Step > s.Reached(v.Land)))
		}
	case "hom":
		for _, c := range s.db.Chests {
			look("hom:", c.ID, true)
		}
	}
}

// moor gives two who have come together a berth each; scenes are played at the first one.
func (s *State) moor() {
	l := s.Moored("song")
	if len(l) < 2 || l[1].At > 0 {
		return
	}
	if s.Chapter(l[0]) == "" && s.Chapter(l[1]) != "" {
		l[0], l[1] = l[1], l[0]
	}
	l[0].At, l[1].At = 0, 1
}

// Chapter is the scene that is due when the player speaks to him now, "" = none.
func (s *State) Chapter(v *Voyage) string {
	if v.Tale {
		return ""
	}
	for i, a := range s.From(v).Acts {
		if !s.Seen(a.Text) && (i == 0 || v.Odd != "nuoc") && s.Fits(a.Tags...) {
			return a.Text
		}
	}
	return ""
}

// ashore: whoever is here on a market day takes his goods to the market.
func (s *State) ashore() {
	b := s.Bazaar
	if b == nil || b.Day != s.Day || b.Air == "e" || !s.Market() {
		return
	}
	room := map[bool]int{false: mats, true: huts}[s.Widened()]
	for _, v := range s.Moored("song") {
		who := s.From(v).Who
		if v.Odd == "nuoc" || s.StandOf(who) == nil || !s.known(s.From(v)) || slices.Contains(b.Stands, who) {
			continue
		}
		if len(b.Stands) < room {
			b.Stands = append(b.Stands, who)
		} else if i := slices.IndexFunc(b.Stands, func(id string) bool { return s.Count["sap:"+id] > 0 && !s.db.People[id].Guest }); i >= 0 { // a neighbour who has often been there makes room
			b.Stands[i] = who
		}
	}
}

// Riddle is what his pole asks this time.
func (s *State) Riddle(v *Voyage) *data.Lesson {
	if i := slices.IndexFunc(s.db.Poles, func(q *data.Lesson) bool { return q.ID == v.Ask }); i >= 0 {
		return s.db.Poles[i]
	}
	return nil
}

// Locked is the chest he has brought.
func (s *State) Locked(v *Voyage) *data.Chest {
	if i := slices.IndexFunc(s.db.Chests, func(c *data.Chest) bool { return c.ID == v.Ask }); i >= 0 {
		return s.db.Chests[i]
	}
	return nil
}

// Cargo is what he has to sell this time.
func (s *State) Cargo(v *Voyage) []string {
	l := s.From(v)
	if v.Load != "" {
		l = s.db.Land(v.Load)
	}
	o := slices.DeleteFunc(slices.Clone(l.Goods), func(id string) bool { return !s.canBuy(id) })
	r := rand.New(rand.NewPCG(s.Seed+uint64(v.Day), 57))
	r.Shuffle(len(o), func(i, j int) { o[i], o[j] = o[j], o[i] })
	return o[:min(5, len(o))]
}

// SendOff gives him one thing from a slot of the bag to take along.
func (s *State) SendOff(v *Voyage, slot int) {
	b := s.Bag[slot]
	s.TakeAt(slot, 1)
	s.Parcels = append(s.Parcels, &Parcel{Land: v.Land, ID: b.ID, Q: b.Q, Day: v.Till + 7 + s.Rand().IntN(8)})
	s.Count["gui:"+v.Land]++
	v.Sent = true
}

// Expect lets a letter with a scene of its own come in so many days.
func (s *State) Expect(land, scene string, days int) {
	s.Parcels = append(s.Parcels, &Parcel{Land: land, ID: "@" + scene, Day: s.Day + days})
}

// Answer picks what comes back for a thing, and what lies in the parcel with it.
func (s *State) Answer(land, id string, q int) (*data.Answer, []data.Give) {
	r := rand.New(rand.NewPCG(s.Seed+uint64(s.Day), uint64(len(id))*31+uint64(id[0])))
	w := make([]int, len(s.db.Answers))
	for i, a := range s.db.Answers {
		if a.Land != land || !s.db.Wanted(a.Want, id) || !s.Fits(a.When...) || a.Step > 0 && a.Step <= s.Reached(land) {
			continue
		}
		used := s.Count["hoi_am:"+a.ID]
		switch {
		case a.Step > 0: // what takes a story on comes before the rest
			w[i] = 200
		case used > 0 && !slices.Contains(a.Want, "*"):
		case slices.Contains(a.Want, id):
			w[i] = 60
		case !slices.Contains(a.Want, "*"):
			w[i] = 30
		case used == 0:
			w[i] = 6
		default:
			w[i] = 1
		}
	}
	a := s.db.Answers[lot(r, w)]
	s.Count["hoi_am:"+a.ID] = s.Day + 1
	s.Further(land, a.Step)
	if a.Diary != "" {
		s.Write("hoi_am."+a.ID, a.Diary)
	}
	gifts := slices.Clone(a.Gift)
	if a.Worth > 0 { // things from there, or coins for what is left
		worth := float64(s.Price(id, q)) * a.Worth
		l := s.db.Land(land)
		if slices.Contains(l.Dear, s.db.TradeOf(id)) {
			worth *= 1.25
		}
		worth = max(30, worth)
		best := ""
		for _, g := range l.Goods {
			if i := s.db.Items[g]; i.Price > 0 && !i.Gear() && i.Kind != "hat" && i.Kind != "cay_giong" && float64(i.Price) <= worth && (best == "" || i.Price > s.db.Items[best].Price || r.IntN(3) == 0) {
				best = g
			}
		}
		if best != "" {
			n := min(5, int(worth)/s.db.Items[best].Price)
			gifts = append(gifts, data.Give{ID: best, N: n})
			worth -= float64(n * s.db.Items[best].Price)
		}
		if c := (int(worth) + 9) / 10 * 10; c >= 10 {
			gifts = append(gifts, data.Give{ID: "tien", N: c})
		}
	}
	return a, gifts
}

// ---- stories that travel

// Untold are the pages of the diary that nobody who comes by boat has heard, the latest first.
func (s *State) Untold() (l []Entry) {
	for i := len(s.Diary) - 1; i >= 0; i-- {
		if e := s.Diary[i]; s.Count["ke:"+e.ID] == 0 && !slices.ContainsFunc(l, func(o Entry) bool { return o.ID == e.ID }) && !strings.HasPrefix(e.ID, "ghe.") {
			l = append(l, e)
		}
	}
	return l
}

// Twisted is a story of the farm as people tell it far away, "" = none has come back lately. What was told to one of them
// comes back sooner than what they have picked up themselves.
func (s *State) Twisted() string {
	if s.Day-s.Count["don_xa"] < 6 && s.Count["don_xa"] > 0 {
		return ""
	}
	for i, h := range s.db.Hearsay {
		n, k := s.Count["don_xa:"+strconv.Itoa(i)], "don_ngay:"+strconv.Itoa(i)
		if n >= len(h.Text) || n > 0 && s.Day-s.Count[k] < 40 {
			continue
		}
		for _, e := range s.Diary {
			what, _, _ := strings.Cut(e.ID, ".")
			if !slices.Contains(h.Of, e.ID) && !slices.Contains(h.Of, what) {
				continue
			}
			if told := s.Count["ke:"+e.ID]; told > 0 && s.Day-told >= 12 || s.Day-e.Day >= 45 {
				s.Count["don_xa:"+strconv.Itoa(i)]++
				s.Count[k], s.Count["don_xa"] = s.Day, s.Day
				return h.Text[n]
			}
		}
	}
	return ""
}

// ---- the language nobody understands

// Speaks tells whether the player knows a word of it.
func (s *State) Speaks(word string) bool { return s.Count["chu:"+word] > 0 }

// NextWord is what can be guessed next, nil = he knows them all.
func (s *State) NextWord() *data.Lesson {
	for _, n := range s.db.Tongue.Lessons {
		if !s.Speaks(n.ID) {
			return n
		}
	}
	return nil
}

// Understood tells how much of a sentence he makes out: the words he knows stand there in his own language.
func (s *State) Understood(text string) string {
	var o strings.Builder
	word := func(w string) {
		m := s.db.Tongue.Words[strings.ToLower(w)]
		if m == "" || !s.Speaks(strings.ToLower(w)) {
			o.WriteString(w)
			return
		}
		if o.Len() == 0 || unicode.IsUpper([]rune(w)[0]) {
			m = data.Upper(m)
		}
		o.WriteString(m)
	}
	at := -1
	for i, c := range text {
		switch {
		case unicode.IsLetter(c) && at < 0:
			at = i
		case !unicode.IsLetter(c):
			if at >= 0 {
				word(text[at:i])
				at = -1
			}
			o.WriteRune(c)
		}
	}
	if at >= 0 {
		word(text[at:])
	}
	return o.String()
}

// ---- the shelf where nobody stands

// Drop puts money into the tube of bamboo for something that costs so much. White pebbles are for whoever pays what is due.
func (s *State) Drop(price, pay int) {
	s.Money -= pay
	s.Count["ke_no"] = max(0, s.Count["ke_no"]+price-pay)
	if pay > price {
		s.Count["ke_du"] += pay - price
	}
	if pay >= price && s.Count["ke_no"] == 0 && s.Count["cuoi_ngay"] != s.Day+1 {
		s.Count["cuoi_ngay"] = s.Day + 1
		s.Count["cuoi_trang"]++
	}
}

// Settled pays what is owed there.
func (s *State) Settled() {
	s.Money -= s.Count["ke_no"]
	s.Count["ke_no"] = 0
	s.Count["cuoi_ngay"] = s.Day + 1
	s.Count["cuoi_trang"]++
}

// SetBoat makes somebody be here today, for tests and pictures.
func (s *State) SetBoat(land, odd, load string) *Voyage {
	s.Boats = slices.DeleteFunc(s.Boats, func(v *Voyage) bool { return v.Land == land })
	v := &Voyage{Land: land, Day: s.Day, Said: s.Day, Till: s.Day + 1, Odd: odd, Load: load}
	s.Boats = append(s.Boats, v)
	s.Count["lang:ben"] = max(1, s.Count["lang:ben"])
	s.Count["toi:"+land]++
	s.unload(v)
	s.moor()
	return v
}
