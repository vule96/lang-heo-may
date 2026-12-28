package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Traders come from places nobody in the village has seen, each with a way of doing business of its own. Whatever is given to
// them to take along brings an answer some weeks later. data/ghe/*.txt; the format stands on top of each file.

// Land is a place far away, and whoever comes from there.
type Land struct {
	ID, Who string
	Way     string // song = on the river, nui = over the pass
	When    []string
	Kind    string // how he does business: beo, chuyen, hom, ke, tieng (internal/scene/voyage.go)
	Pic     string // what stands at the landing
	Name    string
	Goods   []string
	Dear    []string        // kinds of goods they are fond of there
	Talk    []Line          // tag 0 = who tells of it before the first visit
	News    string          // on the notice board
	Acts    []Line          // scenes of the story over there, one a voyage: tags = conditions, text = the scene
	First   []Line          // the first meeting
	Hello   []Line          // tags = conditions, as for all that follow
	Lines   []Line          //
	Take    []Line          // he takes {mon} along
	Full    string          // he has something with him already
	Odd     map[string]Line // about a trip that has gone otherwise: tre, ket, nham, hai, nuoc
}

// Answer is what comes back for a thing that was sent away.
type Answer struct {
	ID, Land    string
	Want        []string
	When        []string
	Gift        []Give
	Worth       float64 // besides: things from there for so many times what was sent
	Step        int     // the story over there goes on to this point
	Text, Diary string
}

// Chest is what a house in the street of lamps has left behind: nobody may look inside before it is sold.
type Chest struct {
	ID     string
	Whose  string
	Hints  []string // weight, noise, smell
	Gift   []Give
	Inside string // told when it is opened
	Keep   string // and what else lies in it, a keepsake of theirs
}

// Hearsay is a story of the farm after it has been far away: every time it comes back it has grown.
type Hearsay struct {
	Of   []string // entries of the diary
	Text []string
}

// Tongue is the language nobody understands: words and the sentences made of them.
type Tongue struct {
	Words   map[string]string
	Lessons []*Lesson
	Say     map[string][]string // sentences by occasion, words of the language with their marks
}

// Lesson is a guess: what a word of that language means, or what a bamboo pole over a boat wants to say.
type Lesson struct {
	ID    string   // the word, or the mark of the riddle
	Hang  []string // what hangs on the pole
	When  []string
	Step  int      // the story of the land goes on to this point
	Scene string   // what one sees
	Say   string   // what he says
	Picks []string // the first is right
	Right Line
	Wrong []Line
	After string
	Gift  []Give
}

func (d *DB) voyages() error {
	for _, f := range []struct {
		name string
		read func(*block) error
	}{{"mien", d.readLand}, {"beo", d.readPole}, {"hoi_am", d.readAnswer}, {"hom", d.readChest}, {"don_xa", d.readHearsay}, {"tieng_la", d.readTongue}} {
		if err := d.blocks("data/ghe/"+f.name+".txt", f.read); err != nil {
			return err
		}
	}
	return nil
}

// Land finds a place by its mark, or by whoever comes from there.
func (d *DB) Land(id string) *Land {
	for _, l := range d.Lands {
		if l.ID == id || l.Who == id {
			return l
		}
	}
	return nil
}

func (d *DB) readLand(q *block) error {
	if len(q.head) < 6 {
		return fmt.Errorf("a land needs mã | người | đường | khi | kiểu | hình")
	}
	l := &Land{ID: q.head[0], Who: q.head[1], Way: q.head[2], When: strings.Fields(q.head[3]), Kind: q.head[4], Pic: q.head[5], Odd: map[string]Line{}}
	for _, t := range q.l {
		k, arg, s, err := cutLine(t)
		if err != nil {
			return err
		}
		s.Tags = strings.Fields(arg)
		switch k {
		case "ten":
			l.Name = s.Text
		case "hang":
			l.Goods = strings.Fields(s.Text)
		case "ua":
			l.Dear = strings.Fields(s.Text)
		case "ban":
			l.Talk = append(l.Talk, s)
		case "tin":
			l.News = s.Text
		case "chuong":
			l.Acts = append(l.Acts, s)
		case "dau":
			l.First = append(l.First, s)
		case "chao":
			l.Hello = append(l.Hello, s)
		case "loi":
			l.Lines = append(l.Lines, s)
		case "nhan":
			l.Take = append(l.Take, s)
		case "roi":
			l.Full = s.Text
		case "chuyen":
			l.Odd[arg] = s
		default:
			return fmt.Errorf("what is this? %s", t)
		}
	}
	d.Lands = append(d.Lands, l)
	return nil
}

func (d *DB) readAnswer(q *block) error {
	if len(q.head) < 6 {
		q.head = append(q.head, "", "")
	}
	a := &Answer{ID: q.head[0], Land: q.head[1], Want: strings.Fields(q.head[2]), When: strings.Fields(q.head[3])}
	var gifts []string
	for _, w := range strings.Fields(q.head[4]) {
		if x, ok := strings.CutPrefix(w, "x"); ok {
			if v, err := strconv.ParseFloat(x, 64); err == nil {
				a.Worth = v
				continue
			}
		}
		gifts = append(gifts, w)
	}
	var err error
	if a.Gift, err = Gives(strings.Join(gifts, " ")); err != nil {
		return err
	}
	if q.head[5] != "" {
		if a.Step, err = strconv.Atoi(q.head[5]); err != nil {
			return err
		}
	}
	for _, t := range q.l {
		k, _, s, err := cutLine(t)
		if err != nil {
			return err
		}
		switch k {
		case "thu":
			a.Text = s.Text
		case "so":
			a.Diary = s.Text
		default:
			return fmt.Errorf("what is this? %s", t)
		}
	}
	d.Answers = append(d.Answers, a)
	return nil
}

func (d *DB) readChest(q *block) error {
	c := &Chest{ID: q.head[0]}
	var err error
	if c.Gift, err = Gives(q.head[1]); err != nil {
		return err
	}
	for _, t := range q.l {
		k, _, s, err := cutLine(t)
		if err != nil {
			return err
		}
		switch k {
		case "nha":
			c.Whose = s.Text
		case "dau":
			c.Hints = append(c.Hints, s.Text)
		case "trong":
			c.Inside = s.Text
		case "con":
			c.Keep = s.Text
		default:
			return fmt.Errorf("what is this? %s", t)
		}
	}
	d.Chests = append(d.Chests, c)
	return nil
}

func (d *DB) readHearsay(q *block) error {
	h := &Hearsay{Of: strings.Fields(q.head[0])}
	for _, t := range q.l {
		_, _, s, err := cutLine(t)
		if err != nil {
			return err
		}
		h.Text = append(h.Text, s.Text)
	}
	d.Hearsay = append(d.Hearsay, h)
	return nil
}

func (d *DB) readTongue(q *block) error {
	t := &d.Tongue
	if t.Words == nil {
		t.Words, t.Say = map[string]string{}, map[string][]string{}
	}
	switch q.head[0] {
	case "tu":
		for _, l := range q.l {
			w, m, ok := strings.Cut(l, "=")
			if !ok {
				return fmt.Errorf("word = meaning, not %s", l)
			}
			t.Words[strings.TrimSpace(w)] = strings.TrimSpace(m)
		}
	case "cau":
		for _, l := range q.l {
			k, _, s, err := cutLine(l)
			if err != nil {
				return err
			}
			t.Say[k] = append(t.Say[k], s.Text)
		}
	case "bai":
		n := &Lesson{ID: q.head[1]}
		if err := n.read(q.l); err != nil {
			return err
		}
		t.Lessons = append(t.Lessons, n)
	default:
		return fmt.Errorf("tu, cau or bai, not %s", q.head[0])
	}
	return nil
}

func (d *DB) readPole(q *block) error {
	n := &Lesson{ID: q.head[0], Hang: strings.Fields(q.head[1]), When: strings.Fields(q.head[2])}
	if q.head[3] != "" {
		var err error
		if n.Step, err = strconv.Atoi(q.head[3]); err != nil {
			return err
		}
	}
	d.Poles = append(d.Poles, n)
	return n.read(q.l)
}

func (n *Lesson) read(l []string) error {
	for _, t := range l {
		k, _, s, err := cutLine(t)
		if err != nil {
			return err
		}
		switch k {
		case "canh":
			n.Scene = s.Text
		case "noi":
			n.Say = s.Text
		case "chon":
			n.Picks = append(n.Picks, s.Text)
		case "dung":
			n.Right = s
		case "sai":
			n.Wrong = append(n.Wrong, s)
		case "ke":
			n.After = s.Text
		case "cho":
			if n.Gift, err = Gives(s.Text); err != nil {
				return err
			}
		default:
			return fmt.Errorf("what is this? %s", t)
		}
	}
	return nil
}

func (d *DB) checkVoyages(add func(string, ...any)) {
	thing := func(where, id string) {
		if id != "tien" && d.Items[id] == nil {
			add("ghe %s: no such thing: %q", where, id)
		}
	}
	for _, l := range d.Lands {
		if d.People[l.Who] == nil {
			add("ghe %s: nobody called %q", l.ID, l.Who)
		}
		if l.Name == "" || l.News == "" || len(l.First) == 0 || len(l.Hello) == 0 || len(l.Lines) == 0 || len(l.Take) == 0 || l.Full == "" || len(l.Talk) == 0 {
			add("ghe %s needs ten, tin, ban, dau, chao, loi, nhan and roi", l.ID)
		}
		for _, id := range l.Goods {
			thing(l.ID, id)
		}
		for _, s := range l.Acts {
			if d.Cuts[s.Text] == nil {
				add("ghe %s: no scene %q", l.ID, s.Text)
			}
		}
		for _, t := range l.Dear {
			if d.Trade(t) == nil {
				add("ghe %s: no trade %q", l.ID, t)
			}
		}
		for _, s := range l.Talk {
			if len(s.Tags) == 0 || d.People[s.Tags[0]] == nil {
				add("ghe %s: who says: %s", l.ID, s.Text)
			}
		}
		if !slices.ContainsFunc(d.Answers, func(a *Answer) bool { return a.Land == l.ID && slices.Contains(a.Want, "*") && len(a.When) == 0 }) {
			add("ghe %s: not everything gets an answer", l.ID)
		}
	}
	seen := map[string]bool{}
	for _, a := range d.Answers {
		if seen[a.ID] {
			add("ghe hoi_am: %s twice", a.ID)
		}
		if seen[a.ID] = true; d.Land(a.Land) == nil || a.Text == "" || len(a.Want) == 0 {
			add("ghe hoi_am %s needs a land, what for, and thu", a.ID)
		}
		if a.Worth == 0 && len(a.Gift) == 0 {
			add("ghe hoi_am %s brings nothing", a.ID)
		}
		for _, q := range a.Gift {
			thing("hoi_am "+a.ID, q.ID)
		}
		for _, w := range a.Want {
			if t, all := strings.CutPrefix(w, "#"); w != "*" && d.Items[w] == nil && !(all && (t == "mon" || d.Trade(t) != nil)) {
				add("ghe hoi_am %s: no such thing: %q", a.ID, w)
			}
		}
	}
	for _, c := range d.Chests {
		if len(c.Gift) == 0 || len(c.Hints) < 3 || c.Whose == "" || c.Inside == "" {
			add("ghe hom %s needs nha, three dau, trong, and something in it", c.ID)
		}
		for _, q := range c.Gift {
			thing("hom "+c.ID, q.ID)
		}
	}
	for _, h := range d.Hearsay {
		if len(h.Text) < 2 {
			add("ghe don_xa %v: a story grows at least once", h.Of)
		}
	}
	for i, n := range slices.Concat(d.Poles, d.Tongue.Lessons) {
		if len(n.Picks) < 3 || n.Right.Text == "" || len(n.Wrong) != len(n.Picks)-1 || n.Scene == "" || n.Say == "" {
			add("ghe %s: needs canh, noi, three chon, dung, and a sai for every wrong one", n.ID)
		}
		if i >= len(d.Poles) && d.Tongue.Words[n.ID] == "" {
			add("ghe tieng_la %s: what does it mean?", n.ID)
		}
		for _, id := range n.Hang {
			thing("beo "+n.ID, id)
		}
		for _, q := range n.Gift {
			thing("beo "+n.ID, q.ID)
		}
	}
}
