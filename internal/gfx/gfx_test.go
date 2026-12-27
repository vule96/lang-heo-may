package gfx

import "testing"

func TestBlend(t *testing.T) {
	m := New(4, 1)
	m.Clear(RGB(0x000000))
	m.Shade(0, 0, 2, 1, RGB(0xffffff), 128)
	if v := m.Pix[0] & 255; v < 120 || v > 135 {
		t.Fatalf("half white over black = %d", v)
	}
	if m.Pix[3] != RGB(0) {
		t.Fatal("painted outside the rectangle")
	}
	m.Draw(New(9, 9).Whole(), -5, -5) // clipped, must not panic
}

func TestWrap(t *testing.T) {
	f, err := ParseFont([]byte("20 3 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0\n3f 5 0 0 0 0 0 0 1 1 1 1 1 1 1 0 0 0 0\n61 5 0 0 0 0 0 0 1 1 1 1 1 1 1 0 0 0 0"))
	if err != nil {
		t.Fatal(err)
	}
	if l := f.Wrap("aa aa aa\na", 22); len(l) != 3 || l[0] != "aa aa" || l[2] != "a" {
		t.Fatalf("%q", l)
	}
}
