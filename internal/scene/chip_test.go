package scene

import (
	"strings"
	"testing"
)

// Every household speaks once of its gift and once of the finished thing, for each of the works, and no sentence has holes.
func TestChippedWords(t *testing.T) {
	g := load(t)
	g.Begin("Vũ", "Heo May", 1, 1)
	s := g.S
	s.Day = 40
	for _, w := range g.DB.Publics {
		for _, c := range g.DB.Chips {
			s.Count["nha_gop:"+w.ID+":"+c.Who.ID] = s.Day + 1
		}
		if n := g.chipNews(w); n != "" {
			t.Errorf("%s: news before anything lies there", w.ID)
		}
		s.Count["gop:"+w.ID+":go"] = 1
		if g.chipNews(w) == "" || g.givers(w) == "" {
			t.Errorf("%s: nobody is named", w.ID)
		}
		t.Log(g.chipNews(w), g.givers(w))
		for _, done := range []bool{false, true} {
			if done {
				s.Count["lang:"+w.ID] = s.Day
			}
			for _, c := range g.DB.Chips {
				l, ok := g.chipped(c.Who)
				full := g.Fill(c.Who, l.Text)
				if !ok || strings.ContainsAny(full, "{}") || strings.ContainsRune(full, '?') && !strings.ContainsRune(c.Now+c.Then, '?') {
					t.Errorf("%s, %s: %q", w.ID, c.Who.ID, full)
				}
				if _, again := g.chipped(c.Who); again {
					t.Errorf("%s, %s: says it twice", w.ID, c.Who.ID)
				}
				if w.ID == "dinh" {
					t.Log(c.Who.Name, full)
				}
			}
		}
	}
}
