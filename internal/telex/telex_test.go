package telex

import (
	"slices"
	"testing"
)

func TestKeysBehindATypingProgram(t *testing.T) {
	for _, c := range []struct {
		name string
		play func(x *Keys)
		want []rune
	}{
		{"walking left, F gives a present", func(x *Keys) { x.Press('A'); x.Press(vkBack); send(x, "à") }, []rune{'F'}},
		{"walking up", func(x *Keys) { send(x, "ư") }, []rune{'W'}},
		{"E twice", func(x *Keys) { x.Press('E'); x.Release('E'); x.Press(vkBack); send(x, "ê") }, []rune{'E'}},
		{"E three times", func(x *Keys) {
			x.Press('E')
			x.Press(vkBack)
			send(x, "ê")
			x.Held()
			x.Held()
			x.Release('E')
			x.Press(vkBack)
			send(x, "ee")
		}, []rune{'E'}},
		{"D twice", func(x *Keys) { x.Press('D'); x.Press(vkBack); send(x, "đ") }, []rune{'D'}},
		{"two letters remade", func(x *Keys) {
			x.Press('A')
			x.Press('E')
			x.Press('A')
			x.Press(vkBack)
			x.Press(vkBack)
			x.Press(vkBack)
			send(x, "aeà")
		}, []rune{'F'}},
		{"after an arrow key nothing is remembered", func(x *Keys) { x.Press('A'); x.Press(0x25); send(x, "ư") }, []rune{'W'}},
		{"seen again by everybody", func(x *Keys) { send(x, "ư"); x.Held(); x.Held(); x.Press('W') }, nil},
		{"let go", func(x *Keys) { send(x, "ư"); x.Held(); x.Held(); x.Release('W') }, nil},
		{"let go before anybody looked: down for one frame", func(x *Keys) { send(x, "ư"); x.Release('W') }, []rune{'W'}},
		{"a real Backspace", func(x *Keys) { x.Press('A'); x.Press('E'); x.Press(vkBack) }, nil},
		{"plain keys", func(x *Keys) { x.Press('W'); x.Char('w'); x.Press('D'); x.Char('d') }, nil},
		{"a digit of VNI holds nothing down", func(x *Keys) {
			x.Press('A')
			x.Press(vkBack)
			send(x, "á")
			x.Held()
			x.Held()
			x.Release('1')
		}, nil},
		{"another window", func(x *Keys) { send(x, "ư"); x.Held(); x.Held(); x.Forget() }, nil},
	} {
		var x Keys
		c.play(&x)
		x.Held()
		if got := x.Held(); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// send is what a typing program does.
func send(x *Keys, s string) {
	for _, r := range s {
		x.Press(vkPacket)
		x.Char(r)
	}
}
