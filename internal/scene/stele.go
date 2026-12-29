package scene

// legend reads the old stone in the middle of the village: its face, and its back as soon as somebody has looked there.
func (g *Game) legend() {
	g.Snd.Play("bong")
	g.Tell("“"+g.S.Legend(false)+"”", func() {
		if g.S.Count["lung_bia"] > 0 {
			g.Tell("Vòng ra sau. Mỗi mảnh một chữ, đọc từ phải qua: “"+g.S.Legend(true)+"”", nil)
		}
	})
}
