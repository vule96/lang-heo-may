package scene

import "testing"

func TestVietnameseKeyboards(t *testing.T) {
	type key struct {
		wait int // frames since the key before
		rub  bool
		in   string
	}
	for _, c := range []struct {
		name, had, want string
		keys            []key
	}{
		{"typing replaces the offered name", "Vũ", "An", []key{{9, false, "A"}, {9, false, "n"}}},
		{"rubbing out clears the offered name", "Vũ", "", []key{{9, true, ""}}},
		{"one letter remade", "", "Vũ", []key{{9, false, "V"}, {9, false, "u"}, {9, true, "ũ"}}},
		{"three letters remade in one frame", "", "Đồng", []key{{9, false, "Đ"}, {9, false, "ông"}, {9, true, "ồng"}}},
		{"rub-outs and letters in different frames", "", "trường", []key{{9, false, "trương"}, {9, true, ""}, {1, true, ""}, {1, false, "ường"}}},
		{"a mark taken back", "", "Max", []key{{9, false, "Mã"}, {9, true, "ax"}}},
		{"an ordinary correction", "", "Tí", []key{{9, false, "Tê"}, {9, true, ""}, {20, false, "í"}}},
	} {
		e, now := entry{text: []rune(c.had)}, 0
		for _, k := range c.keys {
			now += k.wait
			e.feed(k.rub, []rune(k.in), now)
		}
		if string(e.text) != c.want {
			t.Errorf("%s: got %q, want %q", c.name, string(e.text), c.want)
		}
	}
}
