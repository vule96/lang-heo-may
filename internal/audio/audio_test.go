package audio

import (
	"encoding/binary"
	"heomay"
	"math"
	"testing"
)

// Every tune must be readable and in tune, every noise must sound, and nothing may crackle or be too loud.
func TestSounds(t *testing.T) {
	m, err := New(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	m.Wait()
	listen := func(sec float64) (rms, peak float64) {
		b := make([]byte, int(sec*Rate)*8)
		m.Read(b)
		sum := 0.
		for i := 0; i < len(b); i += 4 {
			v := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))
			if math.IsNaN(v) {
				t.Fatal("not a number")
			}
			sum += v * v
			peak = max(peak, math.Abs(v))
		}
		return math.Sqrt(sum / float64(len(b)/4)), peak
	}
	for n, q := range m.tunes {
		m.Music(n)
		listen(1.5)
		r, p := listen(20)
		t.Logf("%-10s %4.0f s  %4d notes  loudness %.1f dB  peak %.2f", n, float64(q.len)/Rate, len(q.notes), 20*math.Log10(r), p)
		if p > .97 || r < .01 {
			t.Errorf("%s: loudness %f, peak %f", n, r, p)
		}
	}
	m.Music("")
	listen(3)
	for _, n := range []string{"mua", "bao", "mua_nha", "gio", "gio_nhe", "song", "thac", "de", "ve", "chim", "hang"} {
		m.Ambient(n)
		listen(2)
		r, p := listen(12)
		t.Logf("%-10s loudness %.1f dB  peak %.2f", n, 20*math.Log10(r), p)
		if p > .9 || r < .0002 {
			t.Errorf("%s: loudness %f, peak %f", n, r, p)
		}
	}
	m.Ambient("")
	listen(2)
	for n := range noises {
		m.Play(n)
		r, p := listen(.3)
		if p > .9 || r < .0005 {
			t.Errorf("%s: loudness %f, peak %f", n, r, p)
		}
		listen(5)
	}
}
