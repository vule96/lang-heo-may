package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The Saturday market leans towards what the player sells there. data/cho/*.txt has the kinds of goods, the neighbours who come
// out with a stand of their own, what one morning can be like, who needs what, and the customers with a story. The format
// stands on top of each file.

// Trade is a kind of goods, with what people call a market that lives on it.
type Trade struct {
	ID, Name, Market string
	Why, Turn        Line   // the village head explains the name; the painter has to paint the board anew
	Talk             []Line // tag 0 = who says it at the market
	has              map[string]bool
}

// Mixed is the name of a market that leans to nothing.
const Mixed = "thap_cam"

// Stand is a neighbour who sells at the market for reasons of his own.
type Stand struct {
	Who, Trade string
	When       []string
	Job        string // what he does instead of selling: thu, toc, ve
	Shop       *Shop
	Talk       []Line // tag 0 = who tells of it before the first morning
	First      Line
	Lines      []Line
}

// Air is what makes one market day different from the others.
type Air struct {
	ID             string
	When           []string
	Knobs          map[string]string
	Weight         int
	Name, News     string
	End            string
	Talk, Open     []Line // tag 0 = who
	Ask, Yes, Nope []string
}

// Need is why somebody will come for a certain thing. Said is what the village believes it to be, nil = it is right.
type Need struct {
	ID, Who         string
	Want, Said      []string
	When            []string
	Talk            []Line
	Ask, Got, Sorry Line
}

// Tale of a customer who comes from elsewhere again and again: a step at a time.
type Regular struct {
	ID    string
	When  []string
	Game  string // a rule of his own: xau, mac_ca, nho_mon
	Steps []*Visit
}

// Visit is one step of such a tale.
type Visit struct {
	Who             string
	Want            []string // things, "#trade", "*" = anything, "re" = the cheapest, "-" = he only talks
	Pay             float64
	Ask, Got, Sorry Line
	Picks           []Reply
	Gift            []Give
	After, Diary    string
}

// Reply is what the player can say, and what comes back; Pay changes the price.
type Reply struct {
	Text string
	Pay  float64
	Line
}

// Stray is a letter that has never found its reader: the postmaster sells them.
type Stray struct {
	No         string
	When       []string
	Text, Word string
	Back       bool // he takes it back and returns the money
	Mark       string
	Diary      string
}

// TradeOf tells which kind of goods a thing is, "" = none that a market could live on.
func (d *DB) TradeOf(id string) string {
	i := d.Items[id]
	if i == nil {
		return ""
	}
	for _, t := range d.Trades { // the thing itself comes before its kind
		if v, ok := t.has["="+id]; ok && v {
			return t.ID
		}
	}
	for _, t := range d.Trades {
		if t.has[i.Kind] && !t.has["-"+id] {
			return t.ID
		}
	}
	return ""
}

func (d *DB) Trade(id string) *Trade {
	for _, t := range d.Trades {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Wanted tells whether a thing is among those of a list, where "#rau" stands for a whole trade and "#mon" for every dish.
func (d *DB) Wanted(list []string, id string) bool {
	for _, w := range list {
		if w == id || w == "*" || w == "re" || w == "#mon" && d.Dish[id] != nil || len(w) > 1 && w[0] == '#' && d.TradeOf(id) == w[1:] {
			return true
		}
	}
	return false
}

func (d *DB) bazaar() error {
	for _, f := range []struct {
		name string
		read func(*block) error
	}{{"nhom", d.readTrade}, {"sap", d.readStand}, {"phien", d.readAir}, {"tin_don", d.readNeed}, {"khach_quen", d.readRegular}, {"thu", d.readStray}} {
		if err := d.blocks("data/cho/"+f.name+".txt", f.read); err != nil {
			return err
		}
	}
	for id, i := range d.Items {
		if i.Price >= 12 && i.Price <= 600 && slices.Contains([]string{"nong_san", "qua", "hoa", "hai", "vat_nuoi", "do_u", "mon", "ca", "da_quy", "do_co", "nau"}, i.Kind) {
			d.Swaps = append(d.Swaps, id)
		}
	}
	slices.Sort(d.Swaps)
	return nil
}

// Regular finds a customer with a story.
func (d *DB) Regular(id string) *Regular {
	for _, r := range d.Regulars {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// cutLine splits "key who ~mood: words" into its parts.
func cutLine(l string) (key, arg string, s Line, err error) {
	k, text, ok := strings.Cut(l, ": ")
	if !ok {
		return "", "", s, fmt.Errorf("key: words, not %s", l)
	}
	var rest []string
	for _, w := range strings.Fields(k) {
		if w[0] == '~' {
			s.Mood = w[1:]
		} else {
			rest = append(rest, w)
		}
	}
	if len(rest) == 0 {
		return "", "", s, fmt.Errorf("no key: %s", l)
	}
	mood := s.Mood
	if s = said(text); s.Mood == "" {
		s.Mood = mood
	}
	return rest[0], strings.Join(rest[1:], " "), s, nil
}

func (d *DB) readTrade(q *block) error {
	t := &Trade{ID: q.head[0], has: map[string]bool{}}
	kinds := map[string]bool{}
	for _, i := range d.Items {
		kinds[i.Kind] = true
	}
	for _, w := range strings.Fields(q.head[1]) {
		id, not := strings.CutPrefix(w, "-")
		switch {
		case not && d.Items[id] != nil:
			t.has["-"+id] = true
		case d.Items[w] != nil:
			t.has["="+w] = true
		case kinds[w]:
			t.has[w] = true
		default:
			return fmt.Errorf("no such thing or kind of thing: %s", w)
		}
	}
	for _, l := range q.l {
		k, who, s, err := cutLine(l)
		if err != nil {
			return err
		}
		switch k {
		case "ten":
			t.Name = s.Text
		case "cho":
			t.Market = s.Text
		case "goi":
			t.Why = s
		case "doi":
			t.Turn = s
		case "khach":
			s.Tags = []string{who}
			t.Talk = append(t.Talk, s)
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	d.Trades = append(d.Trades, t)
	return nil
}

func (d *DB) readStand(q *block) error {
	t := &Stand{Who: q.head[0], Trade: q.head[1], When: strings.Fields(q.head[2]), Job: q.head[3]}
	t.Shop = &Shop{ID: "sap_" + t.Who, Staff: []string{t.Who}, Open: [2]int{700, 1200}}
	var goods []string
	for _, l := range q.l {
		k, who, s, err := cutLine(l)
		if err != nil {
			return err
		}
		switch k {
		case "ten":
			t.Shop.Name = s.Text
		case "do":
			goods = strings.Fields(s.Text)
		case "chao":
			t.Shop.Hello = append(t.Shop.Hello, s.Text)
		case "dau":
			t.First = s
		case "loi":
			t.Lines = append(t.Lines, s)
		case "ban":
			s.Tags = []string{who}
			t.Talk = append(t.Talk, s)
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	t.Shop.Groups = append(t.Shop.Groups, struct {
		Name  string   `json:"ten"`
		Goods []string `json:"do"`
	}{t.Shop.Name, goods})
	d.Stands = append(d.Stands, t)
	return nil
}

func (d *DB) readAir(q *block) error {
	a := &Air{ID: q.head[0], When: strings.Fields(q.head[1]), Knobs: knobs(q.head[2])}
	var err error
	if a.Weight, err = strconv.Atoi(q.head[3]); err != nil {
		return err
	}
	for _, l := range q.l {
		k, who, s, err := cutLine(l)
		if err != nil {
			return err
		}
		s.Tags = []string{who}
		switch k {
		case "ten":
			a.Name = s.Text
		case "tin":
			a.News = s.Text
		case "tan":
			a.End = s.Text
		case "ban":
			a.Talk = append(a.Talk, s)
		case "mo":
			a.Open = append(a.Open, s)
		case "hoi":
			a.Ask = append(a.Ask, s.Text)
		case "chiu":
			a.Yes = append(a.Yes, s.Text)
		case "che":
			a.Nope = append(a.Nope, s.Text)
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	d.Airs = append(d.Airs, a)
	return nil
}

// Knob is a number that a market day changes, def where it does not.
func (a *Air) Knob(k string, def float64) float64 {
	if a != nil {
		if v, err := strconv.ParseFloat(a.Knobs[k], 64); err == nil {
			return v
		}
	}
	return def
}

// Likes tells whether a trade is what people look for on that day.
func (a *Air) Likes(trade string) bool {
	return a != nil && slices.Contains(strings.Split(a.Knobs["thich"], ","), trade)
}

func (d *DB) readNeed(q *block) error {
	n := &Need{ID: q.head[0], Who: q.head[1], When: strings.Fields(q.head[3])}
	said, want, wrong := strings.Cut(q.head[2], ">")
	if wrong {
		n.Said, n.Want = strings.Fields(said), strings.Fields(want)
	} else {
		n.Want = strings.Fields(said)
	}
	for _, l := range q.l {
		k, who, s, err := cutLine(l)
		if err != nil {
			return err
		}
		switch k {
		case "ban":
			s.Tags = []string{who}
			n.Talk = append(n.Talk, s)
		case "den":
			n.Ask = s
		case "cam":
			n.Got = s
		case "hut":
			n.Sorry = s
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	d.Needs = append(d.Needs, n)
	return nil
}

func (d *DB) readRegular(q *block) error {
	r := &Regular{ID: q.head[0], When: strings.Fields(q.head[1]), Game: q.head[2]}
	for _, l := range q.l {
		no, rest, _ := strings.Cut(l, " ")
		i, err := strconv.Atoi(no)
		if err != nil || i < 1 || i > len(r.Steps)+1 {
			return fmt.Errorf("the number of the step comes first: %s", l)
		}
		if i > len(r.Steps) {
			r.Steps = append(r.Steps, &Visit{Who: r.ID, Pay: 1.3})
		}
		v := r.Steps[i-1]
		k, arg, s, err := cutLine(rest)
		if err != nil {
			return err
		}
		switch k {
		case "ai":
			v.Who = s.Text
		case "xin":
			v.Want = strings.Fields(s.Text)
		case "gia":
			if v.Pay, err = strconv.ParseFloat(s.Text, 64); err != nil {
				return err
			}
		case "den":
			v.Ask = s
		case "cam":
			v.Got = s
		case "hut":
			v.Sorry = s
		case "ke":
			v.After = s.Text
		case "so":
			v.Diary = s.Text
		case "cho":
			if v.Gift, err = Gives(s.Text); err != nil {
				return err
			}
		case "chon":
			mine, his, ok := strings.Cut(s.Text, " => ")
			if !ok {
				return fmt.Errorf("chon: what I say => what he says: %s", l)
			}
			p := Reply{Text: strings.TrimSpace(mine), Pay: 1, Line: said(strings.TrimSpace(his))}
			if x, ok := strings.CutPrefix(arg, "x"); ok {
				if p.Pay, err = strconv.ParseFloat(x, 64); err != nil {
					return err
				}
			}
			v.Picks = append(v.Picks, p)
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	d.Regulars = append(d.Regulars, r)
	return nil
}

func (d *DB) readStray(q *block) error {
	t := &Stray{No: q.head[0], When: strings.Fields(q.head[1])}
	for _, l := range q.l {
		k, _, s, err := cutLine(l)
		if err != nil {
			return err
		}
		switch k {
		case "thu":
			t.Text = s.Text
		case "tram":
			t.Word = s.Text
		case "giu":
			t.Back = true
		case "nho":
			t.Mark = s.Text
		case "so":
			t.Diary = s.Text
		default:
			return fmt.Errorf("what is this? %s", l)
		}
	}
	if t.Text == "" || t.Word == "" {
		return fmt.Errorf("a letter needs thu and tram: %s", t.No)
	}
	d.Strays = append(d.Strays, t)
	return nil
}

func (d *DB) checkBazaar(add func(string, ...any)) {
	folk := func(where, id string) {
		if d.People[id] == nil {
			add("cho %s: nobody called %q", where, id)
		}
	}
	goods := func(where string, l []string) {
		if len(l) == 0 {
			add("cho %s wants nothing", where)
		}
		for _, w := range l {
			t, all := strings.CutPrefix(w, "#")
			if w != "*" && w != "re" && w != "-" && d.Items[w] == nil && !(all && (t == "mon" || d.Trade(t) != nil)) {
				add("cho %s: no such thing: %q", where, w)
			}
		}
	}
	talk := func(where string, l []Line, some bool) {
		if some && len(l) == 0 {
			add("cho %s: nobody talks about it", where)
		}
		for _, s := range l {
			folk(where, s.Tags[0])
		}
	}
	if d.Trade(Mixed) == nil {
		add("cho nhom: no %s", Mixed)
	}
	for _, t := range d.Trades {
		talk(t.ID, t.Talk, true)
		if t.Name == "" || t.Market == "" || t.Why.Text == "" || t.Turn.Text == "" {
			add("cho %s needs ten, cho, goi and doi", t.ID)
		}
	}
	for _, t := range d.Stands {
		folk("sap", t.Who)
		talk("sap "+t.Who, t.Talk, t.Who != "chi_thoang" && !d.People[t.Who].Guest)
		if d.Trade(t.Trade) == nil {
			add("cho sap %s: no trade %q", t.Who, t.Trade)
		}
		if t.Shop.Name == "" || len(t.Shop.Hello) == 0 || t.First.Text == "" || len(t.Lines) == 0 {
			add("cho sap %s needs ten, chao, dau and loi", t.Who)
		}
		if t.Job == "" {
			goods("sap "+t.Who, t.Shop.Groups[0].Goods)
		}
	}
	for _, a := range d.Airs {
		talk("phien "+a.ID, a.Talk, true)
		talk("phien "+a.ID, a.Open, false)
		if a.Name == "" || len(a.Ask) == 0 || len(a.Yes) == 0 {
			add("cho phien %s needs ten, hoi and chiu", a.ID)
		}
		if l := a.Knobs["thich"]; l != "" {
			for _, t := range strings.Split(l, ",") {
				if d.Trade(t) == nil {
					add("cho phien %s: no trade %q", a.ID, t)
				}
			}
		}
	}
	for _, n := range d.Needs {
		folk("tin_don "+n.ID, n.Who)
		talk("tin_don "+n.ID, n.Talk, true)
		goods("tin_don "+n.ID, n.Want)
		if n.Said != nil {
			goods("tin_don "+n.ID, n.Said)
		}
		if n.Ask.Text == "" || n.Got.Text == "" || n.Sorry.Text == "" {
			add("cho tin_don %s needs den, cam and hut", n.ID)
		}
	}
	for _, r := range d.Regulars {
		for i, v := range r.Steps {
			where := fmt.Sprintf("khach_quen %s %d", r.ID, i+1)
			folk(where, v.Who)
			goods(where, v.Want)
			if v.Ask.Text == "" || v.Got.Text == "" || v.Sorry.Text == "" && !slices.Contains(v.Want, "-") {
				add("cho %s needs den, cam and hut", where)
			}
			for _, g := range v.Gift {
				if g.ID != "tien" && d.Items[g.ID] == nil {
					add("cho %s: no such thing: %q", where, g.ID)
				}
			}
		}
		if n := len(r.Steps); n == 0 || r.Steps[n-1].Diary == "" {
			add("cho khach_quen %s has no end", r.ID)
		}
	}
}
