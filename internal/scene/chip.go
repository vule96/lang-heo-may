package scene

import (
	"heomay/internal/data"
	"strconv"
	"strings"
)

// chipped: whoever has given something for what the village builds says so once, and once more when it stands.
func (g *Game) chipped(p *data.Person) (o data.Line, ok bool) {
	s := g.S
	for _, c := range g.DB.Chips {
		if c.Who != p {
			continue
		}
		for _, w := range g.DB.Publics {
			k := "nha_gop:" + w.ID + ":" + p.ID
			text, said := c.Now, "khoe:"+w.ID+":"+p.ID
			if s.Stands(w.ID) {
				text, said = c.Then, "khoe_xong:"+w.ID+":"+p.ID
			} else if !s.Recent(k, 6) {
				continue
			}
			if s.Count[k] == 0 || s.Count[said] > 0 {
				continue
			}
			s.Count[said] = 1
			for _, end := range []string{". ", "! ", "? "} {
				text = strings.ReplaceAll(text, end+"{viec}", end+data.Upper(w.Call))
			}
			return data.Line{Text: data.Upper(strings.ReplaceAll(text, "{viec}", w.Call))}, true
		}
	}
	return o, false
}

// chipNames reads out some of the givers.
func chipNames(l []data.Chip, most int) string {
	var t []string
	for _, c := range l {
		if c.What != "loi" {
			t = append(t, c.Who.Name)
		}
	}
	if len(t) > most {
		return strings.Join(t[:most], ", ") + " và " + strconv.Itoa(len(t)-most) + " nhà nữa"
	}
	return strings.Join(t, ", ")
}

// chipNews is the line on the board about a work in hand, "" for none.
func (g *Game) chipNews(w *data.Public) string {
	if !g.S.Begun(w) {
		return ""
	}
	if l := g.S.Gave(w, 6); len(l) > 0 {
		t := "Tuần này góp cho " + w.Call + ": " + chipNames(l, 5) + "."
		if l[len(l)-1].What == "loi" {
			t += " Ông Hào góp lời khuyên."
		}
		return t
	}
	if len(g.S.Gave(w, 0)) == 0 && g.S.Public == nil {
		return "Đã có người góp trước cho " + w.Call + ". Từ Chủ nhật này, nhà nào có gì góp nấy. Ông Thuận."
	}
	return ""
}

// givers is what ông Thuận reads when a work is finished.
func (g *Game) givers(w *data.Public) string {
	t := chipNames(g.S.Gave(w, 0), 8)
	if t == "" {
		return ""
	}
	return g.Fill(nil, "Ông Thuận mở sổ, đọc tên từng nhà đã góp cho "+w.Call+". Tên {ten} đọc đầu tiên. Rồi tới "+t+". Ông Hào thì hỏi lời khuyên có được tính không.")
}
