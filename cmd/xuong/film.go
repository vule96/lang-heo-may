package main

import (
	"encoding/binary"
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/bot"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/scene"
	"io"
	"log"
	"os"
	"os/exec"
)

// film records the bot at work: the picture goes to ffmpeg, the sound to a wave file, then both into one video.
type film struct {
	*bot.Bot
	mix    *audio.Mixer
	pipe   io.WriteCloser
	cmd    *exec.Cmd
	sound  []byte
	rgb    []byte
	out    string
	sheet  int // > 0: no video, only every nth frame on a contact sheet
	shots  []*gfx.Image
	n      int
	skip   int    // frames still to be left out
	label  string // small title over the picture
	labelT int
	place  [2]int     // where the title hangs when it is not over the middle
	last   *gfx.Image // the picture before a cut, which goes dark first
	dim    int        // frames until a new shot is fully bright
}

func newFilm(db *data.DB, art *scene.Art, out string, sheet int) *film {
	m, err := audio.New(heomay.FS)
	if err != nil {
		log.Fatal(err)
	}
	m.Wait()
	dir, _ := os.MkdirTemp("", "xuong")
	g := scene.NewGame(db, art, m, dir)
	f := &film{Bot: bot.New(g), mix: m, out: out, sheet: sheet}
	if sheet == 0 {
		f.cmd = exec.Command("ffmpeg", "-y", "-v", "error", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", "1920x1080", "-r", "60", "-i", "-", "-c:v", "libx264", "-preset", "fast", "-crf", "17", "-pix_fmt", "yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-vf", "scale=out_color_matrix=bt709", out+".v.mp4")
		f.cmd.Stderr = os.Stderr
		if f.pipe, err = f.cmd.StdinPipe(); err != nil {
			log.Fatal(err)
		}
		if err = f.cmd.Start(); err != nil {
			log.Fatal(err)
		}
	}
	f.Frame = f.take
	return f
}

// Cut leaves out what the bot does until Roll: travelling, waiting. The old shot goes dark and the new one comes up.
func (f *film) Cut() {
	if f.skip == 0 && f.last != nil {
		for i := dip - 1; i >= 0; i-- {
			f.put(f.last, i)
		}
	}
	f.skip = 1 << 30
}

func (f *film) Roll() { f.skip, f.dim = 0, dip }

const dip = 9 // frames to go dark, and as many to come back

// Label shows a small leaf with words for some seconds.
func (f *film) Label(s string) { f.label, f.labelT, f.place = s, 170, [2]int{} }

// Low is a label for a shot of two boards: it hangs on the left one, under the list.
func (f *film) Low(s string) { f.Hang(207, 286, s) }

// Hang puts a label where the boards on the screen leave room for it.
func (f *film) Hang(x, y int, s string) { f.Label(s); f.place = [2]int{x, y} }

func (f *film) take() {
	if f.skip > 0 {
		f.skip--
		return
	}
	g := f.G
	g.Draw()
	if f.labelT > 0 {
		f.labelT--
		x, y := 320, 34
		if f.place[0] > 0 {
			x, y = f.place[0], f.place[1]
		} else if f.labelT > 160 {
			y -= (f.labelT - 160) * 6
		} else if f.labelT < 10 {
			y -= (10 - f.labelT) * 6
		}
		g.P.BigLeaf(x, y, f.label)
	}
	k := 3
	if f.sheet > 0 {
		k = 1
	}
	f.last = g.Shot(k)
	f.put(f.last, dip-f.dim)
	f.dim = max(0, f.dim-1)
}

// put writes one picture, light parts of dip bright, with its sound.
func (f *film) put(s *gfx.Image, light int) {
	f.n++
	b := make([]byte, audio.Rate/60*8)
	f.mix.Read(b)
	f.sound = append(f.sound, b...)
	if f.sheet > 0 {
		if f.n%f.sheet == 1 {
			f.shots = append(f.shots, s)
		}
		return
	}
	if f.rgb == nil {
		f.rgb = make([]byte, len(s.Pix)*3)
	}
	var lut [256]byte
	for i := range lut {
		lut[i] = byte(i * light / dip)
	}
	for i, c := range s.Pix {
		f.rgb[i*3], f.rgb[i*3+1], f.rgb[i*3+2] = lut[byte(c)], lut[byte(c>>8)], lut[byte(c>>16)]
	}
	if _, err := f.pipe.Write(f.rgb); err != nil {
		log.Fatal(err)
	}
}

func (f *film) finish() {
	fmt.Printf("%d frames, %.1f s, %d kinds of trouble %v\n", f.n, float64(f.n)/60, len(f.Bad), f.Bad)
	if f.sheet > 0 {
		save(f.out, grid(f.shots, 4))
		return
	}
	f.pipe.Close()
	if err := f.cmd.Wait(); err != nil {
		log.Fatal(err)
	}
	n := len(f.sound) // fade the sound out at the end
	for i := 0; i < audio.Rate*2 && i*8 < n; i++ {
		for c := range 2 {
			p := f.sound[n-8-i*8+c*4:]
			v := frombits(binary.LittleEndian.Uint32(p)) * float32(i) / float32(audio.Rate*2)
			binary.LittleEndian.PutUint32(p, bits(v))
		}
	}
	if err := os.WriteFile(f.out+".wav", wave(f.sound), 0o644); err != nil {
		log.Fatal(err)
	}
	c := exec.Command("ffmpeg", "-y", "-v", "error", "-i", f.out+".v.mp4", "-i", f.out+".wav", "-c:v", "copy", "-af", "loudnorm=I=-16:TP=-1.5:LRA=11,aresample=48000", "-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart", "-shortest", f.out)
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		log.Fatal(err)
	}
	os.Remove(f.out + ".v.mp4")
	os.Remove(f.out + ".wav")
}
