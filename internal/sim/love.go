package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
)

// Wife is the player's own marriage.
type Wife struct {
	ID    string
	Day   int    // of the wedding
	Mood  int    // 0..100
	Due   int    `json:",omitempty"` // the day their child comes, 0 = none on the way
	Gone  int    `json:",omitempty"` // the day she went home to her people, 0 = she is here
	Dish  string `json:",omitempty"` // what she has cooked this morning, until she hands it over
	Low   int    `json:",omitempty"` // nights in a row with nothing left of her good mood
	Kept  int    `json:",omitempty"` // the last anniversary he remembered
	Help  string `json:",omitempty"` // what she did before he got up, for the morning
	Bring string `json:",omitempty"` // a thing she has for him
}

// Kid is a child of the player.
type Kid struct {
	Name string
	Girl bool
	Mum  string
	Born int
	Seen int `json:",omitempty"` // how many of its first times have been told
}

// Kids grow: in the cradle, crawling, tottering about the house, running round the farm.
const (
	Cradle = iota
	Crawls
	Totters
	Runs
)

const (
	KidDays      = 60  // in the cradle, and again on all fours
	MaxKids      = 2   // as in the house: one bed each
	Waiting      = 60  // days from the news to the birth
	Honeymoon    = 40  // days before there is any news
	WeddingAfter = 7   // days from the betel tray to the wedding
	YearDays     = 120 // four seasons
	Won          = 1000
)

// Age of a child in days, and what it can do by now.
func (s *State) Age(k *Kid) int { return s.Day - k.Born }

func (s *State) Growth(k *Kid) int {
	switch a := s.Age(k); {
	case a < KidDays:
		return Cradle
	case a < 2*KidDays:
		return Crawls
	case a < 4*KidDays:
		return Totters
	}
	return Runs
}

// Baby is the child for whom the cradle stands ready, nil when they have all outgrown it.
func (s *State) Baby() *Kid {
	if n := len(s.Kids); n > 0 && s.Growth(s.Kids[n-1]) <= Crawls {
		return s.Kids[n-1]
	}
	return nil
}

// Suitor is the other man who courts a girl, "" for none.
func (s *State) Suitor(girl string) string {
	for _, c := range s.db.Couples {
		if c.Girl == girl {
			return c.Man
		}
	}
	return ""
}

// Spouse of a villager, once they are married to each other.
func (s *State) Spouse(id string) string {
	for _, c := range s.db.Couples {
		if s.Count["cuoi:"+c.Girl] > 0 {
			if c.Girl == id {
				return c.Man
			}
			if c.Man == id {
				return c.Girl
			}
		}
	}
	return ""
}

// Mine tells whether somebody is the player's wife or going to be.
func (s *State) Mine(id string) bool { return s.Fiancee == id || s.Wife != nil && s.Wife.ID == id }

// AtHome tells whether he is married and she has not gone back to her people.
func (s *State) AtHome() bool { return s.Wife != nil && s.Wife.Gone == 0 }

// Seen tells whether a scene has been played.
func (s *State) Seen(cut string) bool { return s.Count["canh:"+cut] > 0 }

// steps are the scenes of a girl's story by hearts: without the scene the heart goes no further than one more.
var steps = []int{2, 4, 6, 8}

// Ceiling is how far a girl's heart can go before her next scene has happened.
func (s *State) Ceiling(p *data.Person) int {
	if !p.Love || p.Kind == "than" {
		return Won
	}
	for _, h := range steps {
		if !s.Seen(p.Scene(h)) {
			return (h+2)*100 - 1
		}
	}
	return Won
}

// Next is the scene that waits for a girl, nil when none does.
func (s *State) Next(p *data.Person) *data.Tale {
	for _, t := range s.db.Tales {
		if t.Who == p.ID && t.Suitor == "" && t.ID == p.Scene(t.Need) && !s.Seen(t.ID) {
			if s.Rel(p.ID).Hearts() >= t.Need {
				return t
			}
			return nil
		}
	}
	return nil
}

// Pace of a couple a day: it slows as the player wins the girl, and stops when she has chosen.
func (s *State) pace(girl string) int {
	switch h := s.Rel(girl).Hearts(); {
	case s.Day < 20 || h >= 8 || s.Mine(girl):
		return 0
	case h >= 6:
		return 1
	case h >= 4:
		return 2
	}
	return 4
}

// court moves the other couples on by a day, and marries those whose day has come.
func (s *State) court() {
	if s.Duyen == nil {
		s.Duyen = map[string]int{}
	}
	for i, c := range s.db.Couples {
		if s.Count["cuoi:"+c.Girl] > 0 || s.Mine(c.Girl) {
			continue
		}
		if s.Duyen[c.Girl] == 0 { // they do not all start from the same place
			s.Duyen[c.Girl] = 1 + i*60
		}
		day := s.Count["hen:"+c.Girl]
		if day == 0 {
			s.Duyen[c.Girl] = min(Won, s.Duyen[c.Girl]+s.pace(c.Girl))
			if s.Duyen[c.Girl] >= Won && !s.booked(s.Day+6) {
				s.Count["hen:"+c.Girl] = s.Day + 6
				s.Morn = append(s.Morn, "thiep:"+c.Girl)
			}
		} else if s.Day > day {
			s.marry(c.Girl)
		}
	}
}

// booked: one wedding a day is enough for one village hall.
func (s *State) booked(day int) bool {
	if s.Fiancee != "" && s.WedDay == day {
		return true
	}
	for _, c := range s.db.Couples {
		if s.Count["hen:"+c.Girl] == day {
			return true
		}
	}
	return false
}

func (s *State) marry(girl string) {
	s.Count["cuoi:"+girl] = s.Day + 1
}

// Wedding is the couple that marries today, "" for none.
func (s *State) Wedding() (girl string) {
	for _, c := range s.db.Couples {
		if s.Count["hen:"+c.Girl] == s.Day && s.Count["cuoi:"+c.Girl] == 0 {
			return c.Girl
		}
	}
	return ""
}

// Attend records that the player was there.
func (s *State) Attend(girl string) {
	s.marry(girl)
	s.Warm(girl, 40)
	s.Warm(s.Suitor(girl), 60)
}

// Propose holds out the betel tray. "" = she says yes; otherwise the reason: khac she is another's, vo he is married,
// hua somebody has said yes already, tim she is not sure yet, nha there is no room for two, viec the lady's tasks.
func (s *State) Propose(p *data.Person) string {
	switch {
	case !p.Love:
		return "khong"
	case s.Wife != nil:
		return "vo"
	case s.Fiancee != "":
		return "hua"
	case s.Spouse(p.ID) != "" || s.Count["hen:"+p.ID] > 0:
		return "khac"
	case p.Kind == "than" && !s.TasksDone():
		return "viec"
	case s.Rel(p.ID).Hearts() < 10 || p.Kind != "than" && !s.Seen(p.Scene(10)):
		return "tim"
	case s.Count["nha"] < 2:
		return "nha"
	}
	s.Take("coi_trau", 1)
	s.Fiancee, s.WedDay = p.ID, s.Day+WeddingAfter
	for s.booked2() {
		s.WedDay++
	}
	return ""
}

// booked2 looks whether another couple has the player's day.
func (s *State) booked2() bool {
	for _, c := range s.db.Couples {
		if s.Count["hen:"+c.Girl] == s.WedDay {
			return true
		}
	}
	return false
}

// Wed makes the promise good.
func (s *State) Wed() {
	s.Wife = &Wife{ID: s.Fiancee, Day: s.Day, Mood: 90}
	s.Fiancee = ""
	s.Warm(s.Wife.ID, Won)
	s.Count["cuoi_vo"]++
}

// Please changes her mood.
func (s *State) Please(n int) {
	if s.Wife != nil {
		s.Wife.Mood = min(100, max(0, s.Wife.Mood+n))
	}
}

// Anniversary tells whether today is one, and which.
func (s *State) Anniversary() int {
	if s.Wife == nil || s.Day == s.Wife.Day || (s.Day-s.Wife.Day)%YearDays != 0 {
		return 0
	}
	return (s.Day - s.Wife.Day) / YearDays
}

// Reconcile brings her back with some of her good mood.
func (s *State) Reconcile(mood int) {
	if s.Wife != nil {
		s.Wife.Gone, s.Wife.Low, s.Wife.Mood = 0, 0, mood
	}
}

// chore of the wife.
func (s *State) chore() *data.Chore {
	for _, c := range s.db.Chores {
		if s.Wife != nil && c.ID == s.Wife.ID {
			return c
		}
	}
	return nil
}

// Fee of the smith for a tool of this tier: with a master smith in the house a fifth less.
func (s *State) Fee(tier int) int {
	n := s.db.Tiers[tier].Cost
	if s.Wife != nil && s.Wife.ID == "nhien" {
		n = n * 4 / 5
	}
	return n
}

// Courts tells whether there is somebody who would take a betel tray from him.
func (s *State) Courts() bool {
	if s.Wife != nil || s.Fiancee != "" {
		return false
	}
	for _, p := range s.db.Folk {
		if p.Love && s.Rel(p.ID).Hearts() >= 10 && s.Spouse(p.ID) == "" && (s.Seen(p.Scene(10)) || p.Kind == "than" && s.TasksDone()) {
			return true
		}
	}
	return false
}

// evening settles how the day was for the family. late = he came home after midnight or was carried.
func (s *State) evening(faint bool) {
	for i, k := range s.Kids {
		if id := "con" + number(i); !s.Rel(id).Talked && s.Growth(k) >= Totters {
			s.Warm(id, -3)
		}
	}
	w := s.Wife
	if w == nil || w.Day == s.Day {
		return
	}
	if w.Gone > 0 {
		if s.Day-w.Gone >= 10 { // nobody came for her: she comes by herself, and has not forgotten
			s.Reconcile(35)
			s.Morn = append(s.Morn, "tu_ve")
		}
		return
	}
	r, d := s.Rel(w.ID), 0
	if r.Talked {
		d += 5
	} else {
		d -= 9
	}
	if s.Min >= 24*60 {
		d -= 5
	}
	if s.Count["ngu_ngoai"] == s.Day+1 {
		d -= 7
	}
	if faint {
		d -= 10
	}
	if p := s.db.People[w.ID]; s.Birthday(p) && !r.Gifted {
		d -= 25
	}
	if n := s.Anniversary(); n > 0 && w.Kept < n {
		d -= 18
	}
	s.Please(d)
	if w.Mood > 0 {
		w.Low = 0
	} else if w.Low++; w.Low >= 2 && w.Due == 0 {
		w.Gone, w.Low = s.Day+1, 0
		s.Morn = append(s.Morn, "bo_ve")
	}
}

// dawn is what the family does before he wakes: called when the new day has begun.
func (s *State) dawn(r *rand.Rand) {
	for i, k := range s.Kids {
		n := 0
		switch a := s.Age(k); {
		case a >= 5*KidDays/2:
			n = 3
		case a >= 2*KidDays:
			n = 2
		case a >= KidDays:
			n = 1
		}
		if n > k.Seen {
			k.Seen = n
			s.Morn = append(s.Morn, [4]string{"", "biet_bo", "biet_di", "biet_noi"}[n]+":"+number(i))
		}
	}
	w := s.Wife
	if w == nil {
		return
	}
	w.Dish, w.Help, w.Bring = "", "", ""
	if w.Gone > 0 {
		return
	}
	switch last := len(s.Kids) - 1; {
	case w.Due > 0 && s.Day >= w.Due:
		w.Due = 0
		s.Kids = append(s.Kids, &Kid{Girl: r.IntN(2) == 0, Mum: w.ID, Born: s.Day})
		s.Morn = append(s.Morn, "sinh_con")
	case w.Due == 0 && s.Day-w.Day >= Honeymoon && w.Mood >= 60 && s.Count["nha"] >= 3 && len(s.Kids) < MaxKids && (last < 0 || s.Baby() == nil) && r.IntN(8) == 0:
		w.Due = s.Day + Waiting
		s.Morn = append(s.Morn, "bao_tin")
	}
	c := s.chore()
	if c == nil || w.Mood < 30 {
		return
	}
	if w.Mood >= 45 {
		w.Dish = c.Cook[r.IntN(len(c.Cook))]
	}
	if r.IntN(100) >= w.Mood || w.Due > 0 && w.Due-s.Day < 20 { // not every day, and not near her time
		return
	}
	if n := s.sprinkle(c.Water); n > 0 {
		w.Help = "tuoi"
	}
	if c.Feed {
		n := 0
		for _, house := range []string{"chuong_ga", "chuong_bo", "chuong_ngua"} {
			if len(s.Herd(house)) > 0 {
				n += s.FillTrough(house)
			}
		}
		if n > 0 {
			w.Help = "cho_an"
		}
	}
	if r.IntN(7) == 0 {
		w.Bring = c.Bring[r.IntN(len(c.Bring))]
	}
}

// sprinkle waters up to n dry fields, those nearest the house first.
func (s *State) sprinkle(n int) (done int) {
	for i := range s.Tiles {
		if t := &s.Tiles[i]; done < n && t.K == Tilled && t.Crop != "" && !t.Wet && !t.Ripe && !t.Dead {
			t.Wet = true
			done++
		}
	}
	return done
}

// Offspring finds a child by the number in its id: "con1".
func (s *State) Offspring(id string) *Kid {
	for i, k := range s.Kids {
		if id == "con"+number(i) {
			return k
		}
	}
	return nil
}

// Recent tells whether a day noted in Count (as day+1) lies no more than n days back.
func (s *State) Recent(key string, n int) bool {
	d := s.Count[key]
	return d > 0 && s.Day-d+1 <= n
}

// holds checks the words of a scene: nang, mua, a season, a weekday, vo = he is married or promised, canh:X = X has been seen.
func (s *State) holds(words []string) bool {
	for _, w := range words {
		w, no := w, false
		if w[0] == '-' {
			w, no = w[1:], true
		}
		yes := false
		switch {
		case w == "nang":
			yes = !s.Wet() && !s.Snow()
		case w == "mua":
			yes = s.Wet() || s.Snow()
		case w == "vo":
			yes = s.Wife != nil || s.Fiancee != ""
		case len(w) > 5 && w[:5] == "canh:":
			yes = s.Seen(w[5:])
		default:
			yes = w == data.SeasonID[s.Season()] || w == data.DayKeys[s.Weekday()]
		}
		if yes == no {
			return false
		}
	}
	return true
}

// Story finds the scene that begins when the player walks into a map now, nil for an ordinary moment.
func (s *State) Story(m string) *data.Tale {
	for _, t := range s.db.Tales {
		if t.By || t.Map != m || s.Seen(t.ID) || s.Clock() < t.From || s.Clock() > t.To || s.Count["chuyen:"+t.Who] == s.Day+1 || !s.holds(t.When) {
			continue
		}
		if s.Spouse(t.Who) != "" || s.Count["hen:"+t.Who] > 0 { // she is another's: their scenes are over, and so are his
			continue
		}
		if t.Suitor != "" {
			if s.Mine(t.Who) || s.Duyen[t.Who] < t.Need || s.Rel(t.Who).Hearts() >= 8 || !s.Rel(t.Suitor).Met || !s.Rel(t.Who).Met {
				continue
			}
		} else if s.Rel(t.Who).Hearts() < t.Need {
			continue
		}
		return t
	}
	return nil
}

// Told marks a scene as played.
func (s *State) Told(t *data.Tale) {
	s.Count["canh:"+t.ID] = s.Day + 1
	s.Count["chuyen:"+t.Who] = s.Day + 1
}

// KidPerson describes the i-th child the way the village's people are described.
func (s *State) KidPerson(i int) *data.Person {
	k := s.Kids[i]
	p := &data.Person{ID: "con" + number(i), Name: k.Name, Sex: "nam", Age: 3, Job: "Con của {ten}", I: "con", You: "bố", Kind: "con",
		Birth: [2]int{k.Born / DaysInSeason % 4, k.Born%DaysInSeason + 1}, Likes: []string{"banh_kem_dau", "banh_quy", "mat_ong", "xoai"}, Hates: []string{"thuoc_dang", "ot"}}
	who := "con_trai."
	if k.Girl {
		p.Sex, who = "nu", "con_gai."
	}
	second := ""
	if slices.ContainsFunc(s.Kids[:i], func(q *Kid) bool { return q.Girl == k.Girl && q.Mum == k.Mum }) { // not the image of the first
		second = "2"
	}
	switch s.Growth(k) {
	case Runs:
		p.Age, p.Pic = 7, who+k.Mum+".lon"+second
	case Totters:
		p.Pic = who + k.Mum + ".nho" + second
	default:
		p.Pic = "be_bo." + p.Sex
	}
	return p
}

// Tended is a day on which the neighbours look after the farm.
func (s *State) Tended() {
	s.soak(false)
	for _, b := range s.Beasts {
		if k := s.Of(b); k.House != "" {
			s.FillTrough(k.House)
		}
		s.Stroke(b)
	}
}
