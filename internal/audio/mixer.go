// Package audio makes every sound of the game by itself. Tunes are written as text in data/nhac; instruments and noises
// are small formulas, so there is not one recording in the program.
package audio

import (
	"encoding/binary"
	"fmt"
	"io/fs"
	"math"
	"path"
	"strings"
	"sync"
)

const (
	Rate  = 48000
	block = 128
)

// Mixer is the loudspeaker of the game. It is an endless stream of stereo float32 samples (little endian), read by the
// sound card while playing and by the film maker when a film is made.
type Mixer struct {
	mu     sync.Mutex
	tunes  map[string]*Tune
	name   string // the tune now
	want   string // the tune asked for
	gain   float64
	pos    int
	next   int
	voices []*voice
	hall   *hall
	air    *air
	bank   map[string]*clip
	ready  sync.WaitGroup
	shots  []shot
	vm, ve float64
	em, ee float64 // volumes as heard, easing towards vm and ve
	left   []byte  // samples made but not yet read
	seed   rng
}

type shot struct {
	c        *clip
	pos, inc float64
	l, r     float64
}

// New reads the tunes. The noises are made in the background: they are ready a moment after the title appears.
func New(f fs.FS) (*Mixer, error) {
	m := &Mixer{tunes: map[string]*Tune{}, hall: newHall(1.7), air: newAir(), bank: map[string]*clip{}, vm: .7, ve: .8, seed: 9}
	files, err := fs.Glob(f, "data/nhac/*.txt")
	if err != nil {
		return nil, err
	}
	for _, p := range files {
		b, err := fs.ReadFile(f, p)
		if err != nil {
			return nil, err
		}
		t, err := ParseTune(string(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		m.tunes[strings.TrimSuffix(path.Base(p), ".txt")] = t
	}
	m.ready.Add(1)
	go func() {
		defer m.ready.Done()
		for n, make_ := range noises {
			c := make_()
			m.mu.Lock()
			m.bank[n] = c
			m.mu.Unlock()
		}
	}()
	return m, nil
}

// Learn adds a tune that does not belong to the game: for films.
func (m *Mixer) Learn(name, src string) error {
	t, err := ParseTune(src)
	if err == nil {
		m.mu.Lock()
		m.tunes[name] = t
		m.mu.Unlock()
	}
	return err
}

// Has tells whether there is a noise of that name: for tests.
func Has(name string) bool { return noises[name] != nil }

// Wait returns when every noise is ready: for films and tests.
func (m *Mixer) Wait() { m.ready.Wait() }

// Play starts a noise. A name with _xa at its end is the same noise farther off, one with _con comes from a smaller throat.
func (m *Mixer) Play(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, vol, pitch := m.bank[name], 1., 1.
	if c == nil {
		near, far := strings.CutSuffix(name, "_xa")
		if far {
			vol = .3
		}
		if c = m.bank[near]; c == nil {
			old, young := strings.CutSuffix(near, "_con")
			if c = m.bank[old]; young {
				vol, pitch = vol*.8, 1.5
			}
		}
	}
	if c == nil || len(m.shots) > 24 {
		return
	}
	vol *= c.vol
	pitch *= 1 + c.wander*m.seed.next()
	pan := m.seed.next() * .15
	m.shots = append(m.shots, shot{c, 0, pitch, vol * (1 - max(0, pan)), vol * (1 + min(0, pan))})
}

func (m *Mixer) Music(name string) {
	m.mu.Lock()
	m.want = name
	m.mu.Unlock()
}

func (m *Mixer) Ambient(name string) {
	m.mu.Lock()
	m.air.want = name
	m.mu.Unlock()
}

func (m *Mixer) Volume(music, effects float64) {
	m.mu.Lock()
	m.vm, m.ve = music*music, effects*effects // ears count in powers
	m.mu.Unlock()
}

// Read makes sound as fast as it is asked for.
func (m *Mixer) Read(b []byte) (int, error) {
	n := 0
	for n < len(b) {
		if len(m.left) == 0 {
			m.make()
		}
		k := copy(b[n:], m.left)
		m.left, n = m.left[k:], n+k
	}
	return n, nil
}

func (m *Mixer) make() {
	var L, R, wet, one [block]float64
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tune()
	music := 1.7 * m.gain
	for i := 0; i < len(m.voices); i++ {
		v := m.voices[i]
		one = [block]float64{}
		alive := v.kind.fill(v, one[:])
		for j, s := range one {
			L[j] += s * v.l
			R[j] += s * v.r
			wet[j] += s * (v.l + v.r) * .5 * v.kind.hall
		}
		if v.age += block; !alive {
			m.voices = append(m.voices[:i], m.voices[i+1:]...)
			i--
		}
	}
	for j := range L {
		a, b := m.hall.run(wet[j])
		m.em += (m.vm - m.em) * .0004
		L[j], R[j] = (L[j]+a*.5)*music*m.em, (R[j]+b*.5)*music*m.em
	}
	m.air.fill(L[:], R[:], m.ee)
	for i := 0; i < len(m.shots); i++ {
		s := &m.shots[i]
		for j := range L {
			k := int(s.pos)
			if k+1 >= len(s.c.s) {
				break
			}
			f := s.pos - float64(k)
			x := (float64(s.c.s[k])*(1-f) + float64(s.c.s[k+1])*f) * m.ee
			L[j] += x * s.l
			R[j] += x * s.r
			s.pos += s.inc
		}
		if int(s.pos)+1 >= len(s.c.s) {
			m.shots = append(m.shots[:i], m.shots[i+1:]...)
			i--
		}
	}
	m.ee += (m.ve - m.ee) * .05
	if cap(m.left) < block*8 {
		m.left = make([]byte, block*8)
	}
	m.left = m.left[:0]
	for j := range L {
		for _, x := range [2]float64{L[j], R[j]} {
			m.left = binary.LittleEndian.AppendUint32(m.left, math.Float32bits(float32(math.Tanh(x*1.05))))
		}
	}
}

// tune starts the notes of this block and changes to another tune by way of a short silence.
func (m *Mixer) tune() {
	if m.want != m.name {
		m.gain -= block / (.9 * Rate)
		if m.gain <= 0 || m.name == "" {
			m.name, m.gain, m.pos, m.next = m.want, 0, 0, 0
			m.voices = m.voices[:0]
		}
	} else {
		m.gain = min(1, m.gain+block/(.35*Rate))
	}
	t := m.tunes[m.name]
	if t == nil {
		return
	}
	for m.next < len(t.notes) && t.notes[m.next].at < m.pos+block {
		n := t.notes[m.next]
		m.next++
		if len(m.voices) > 48 {
			continue
		}
		v := &voice{kind: n.ins, hz: n.hz, to: n.to, dur: n.dur, vel: n.vel * n.ins.gain, l: math.Cos((n.pan + 1) * math.Pi / 4), r: math.Sin((n.pan + 1) * math.Pi / 4), noise: rng(m.next*7919 + 13)}
		n.ins.play(v)
		m.voices = append(m.voices, v)
	}
	if m.pos += block; m.pos >= t.len {
		m.pos, m.next = m.pos-t.len, 0
	}
}
