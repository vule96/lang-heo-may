package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
)

// The animals of the neighbours are the same ones every morning. They have young of their own, and whatever the player sells
// goes to live among them. A herd is kept under "owner:kind".

const (
	trust    = 4   // hearts from which a neighbour lets the player choose the father
	guests   = 4   // sold animals a herd takes in beyond its own number
	farewell = 240 // days a sold one is sure to stay
)

// Kin is what an animal has from its forebears. Empty = nobody knows where it comes from.
type Kin struct {
	Mom  string `json:",omitempty"` // the mother's name
	Gran string `json:",omitempty"` // and her mother's
	Dad  string `json:",omitempty"` // the father's, where he has one
	Dam  string `json:",omitempty"` // the coat the mother wore
	Line string `json:",omitempty"` // a coat it carries unseen and may hand down
	Like string `json:",omitempty"` // the grandmother whose coat it has, where it is not its mother's
}

// Unborn is a young one on its way.
type Unborn struct {
	Coat string
	Kin
}

// hands is the coat a parent hands down: mostly its own, one time in four the one in its line.
func (b *Beast) hands(r *rand.Rand) string {
	if b.Line != "" && r.IntN(4) == 0 {
		return b.Line
	}
	return b.Coat
}

// expect works out the young one of a mother and a father, nil = one of the neighbours' that nobody has chosen. Of the two
// coats it is given one shows, the other goes on in its line.
func (s *State) expect(m, f *Beast, r *rand.Rand) Unborn {
	if f == nil {
		f = s.sire(m.Kind, r)
	}
	if f == nil { // nobody else has such animals
		f = m
	}
	a, b := m.hands(r), f.hands(r)
	if r.IntN(2) == 0 {
		a, b = b, a
	}
	u := Unborn{a, Kin{Mom: m.Name, Gran: m.Mom, Dad: f.Name, Dam: m.Coat, Line: b}}
	if a != m.Coat && a == m.Dam {
		u.Like = m.Mom
	}
	return u
}

// born adds a young one to the farm and tells the news.
func (s *State) born(kind string, u Unborn, word string) {
	b := s.Join(kind, u.Coat, "", 0)
	if b.Kin = u.Kin; b.Like != "" {
		word += " Lông nó giống hệt bà nó, con " + b.Like + "."
	}
	s.tell(true, b.ID, "%s", word)
}

func flock(r *data.Resident) string { return r.Herd + ":" + r.Kind }

// wants tells how many grown ones and how many young a herd has by the data.
func (s *State) wants(key string) (kind *data.Kind, grown, young int) {
	for i := range s.db.Residents {
		r := &s.db.Residents[i]
		if r.Herd == "" || flock(r) != key {
			continue
		}
		kind = s.db.Kinds[r.Kind]
		if n := max(1, r.N); r.Young {
			young += n
		} else {
			grown += n
		}
	}
	return kind, grown, young
}

// settleHerds gives every neighbour his animals: on a new farm, and on one saved before they were counted.
func (s *State) settleHerds() {
	if s.Flocks == nil {
		s.Flocks = map[string][]*Beast{}
	}
	r := rand.New(rand.NewPCG(s.Seed, 4111))
	for i := range s.db.Residents {
		q := &s.db.Residents[i]
		key := flock(q)
		if q.Herd == "" || s.Flocks[key] != nil {
			continue
		}
		k, grown, young := s.wants(key)
		for n := range grown + young {
			b := &Beast{Kind: k.ID, Coat: q.Coat, Age: k.Grow + r.IntN(200)}
			b.Line = AnyCoat(k, r)
			if n >= grown {
				b.Age = r.IntN(k.Grow)
			}
			if b.Coat == "" {
				b.Coat = AnyCoat(k, r)
			}
			s.Flocks[key] = append(s.Flocks[key], b)
		}
	}
}

// Kept lists the animals that a line of the village stands for: the grown ones or the young.
func (s *State) Kept(r *data.Resident) (l []*Beast) {
	for _, b := range s.Flocks[flock(r)] {
		if s.Grown(b) != r.Young {
			l = append(l, b)
		}
	}
	return l
}

// Keeper is the neighbour who has animals of a kind, "" when nobody does.
func (s *State) Keeper(kind string) (who, key string) {
	for i := range s.db.Residents {
		if r := &s.db.Residents[i]; r.Kind == kind && r.Herd != "" {
			return r.Herd, flock(r)
		}
	}
	return "", ""
}

// sire picks a father from the neighbours' herd, nil where nobody has such animals.
func (s *State) sire(kind string, r *rand.Rand) *Beast {
	_, key := s.Keeper(kind)
	var l []*Beast
	for _, b := range s.Flocks[key] {
		if s.Grown(b) {
			l = append(l, b)
		}
	}
	if len(l) == 0 {
		return nil
	}
	return l[r.IntN(len(l))]
}

// years is a night among the neighbours' animals: they grow, have young, and old ones go to other villages.
func (s *State) years() {
	r := rand.New(rand.NewPCG(s.Seed+4111, uint64(s.Day)))
	keys := make([]string, 0, len(s.Flocks))
	for k := range s.Flocks {
		keys = append(keys, k)
	}
	slices.Sort(keys) // chance must not hang on the order of a map
	for _, key := range keys {
		k, grown, young := s.wants(key)
		if k == nil {
			continue
		}
		var old, small []*Beast
		for _, b := range s.Flocks[key] {
			if b.Age++; s.Grown(b) {
				old = append(old, b)
			} else {
				small = append(small, b)
			}
		}
		if len(old) > grown+guests || len(old) > grown && r.IntN(12) == 0 { // the oldest goes; one from the player stays a good while
			i := -1
			for n, b := range old {
				if (b.Sold == 0 || s.Day-b.Sold > farewell || len(old) > grown+guests) && (i < 0 || b.Age > old[i].Age) {
					i = n
				}
			}
			if i >= 0 {
				gone := old[i]
				s.Flocks[key] = slices.DeleteFunc(s.Flocks[key], func(b *Beast) bool { return b == gone })
				old = slices.Delete(old, i, i+1)
			}
		}
		if len(small) < max(1, young) && len(old) > 0 && r.IntN(map[bool]int{true: 10, false: 60}[young > 0 || len(old) < grown]) == 0 {
			var f *Beast
			if r.IntN(2) == 0 { // one of another village: such small herds would soon be all of one coat
				f = &Beast{Coat: AnyCoat(k, r), Kin: Kin{Line: AnyCoat(k, r)}}
			}
			u := s.expect(old[r.IntN(len(old))], f, r)
			s.Flocks[key] = append(s.Flocks[key], &Beast{Kind: k.ID, Coat: u.Coat, Kin: u.Kin})
		}
	}
}

// Sitters are the birds that could sit on an egg of their kind.
func (s *State) Sitters(kind string) (l []*Beast) {
	for _, b := range s.Beasts {
		if b.Kind == kind && s.Grown(b) && b.Sick == 0 && b.Nest == 0 {
			l = append(l, b)
		}
	}
	return l
}

// Fathers are the neighbours' animals the player may choose from for one of his; none as long as their owner hardly knows him.
func (s *State) Fathers(kind string) (who string, l []*Beast) {
	who, key := s.Keeper(kind)
	if who == "" || s.Rel(who).Hearts() < trust {
		return who, nil
	}
	seen := map[string]bool{}
	for _, b := range s.Flocks[key] {
		if s.Grown(b) && !seen[b.Coat] { // two of one coat are the same choice
			seen[b.Coat] = true
			l = append(l, b)
		}
	}
	return who, l
}
