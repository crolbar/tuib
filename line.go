package tuib

type Color struct {
	R, G, B, A uint8
}

var (
	ColorWhite       = Color{255, 255, 255, 255}
	ColorRed         = Color{255, 0, 0, 255}
	ColorGreen       = Color{0, 255, 0, 255}
	ColorBlue        = Color{0, 0, 255, 255}
	ColorBlack       = Color{0, 0, 0, 255}
	ColorTransparent = Color{0, 0, 0, 0}
)

type Cell struct {
	Ch rune
	Fg Color
	Bg Color

	Bold bool
	//... other attrs
}
type Line []Cell

func NewLine(txt string) Line {
	runes := []rune(txt)
	line := make(Line, len(runes))
	for i, ch := range runes {
		line[i].Ch = ch
	}
	return line
}
