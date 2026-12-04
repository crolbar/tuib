package tuib

import "strings"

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

// accepting `Line` or `string`
func NewLines(lines ...any) []Line {
	var newLines []Line
	for _, l := range lines {
		switch v := any(l).(type) {
		case string:
			newLines = append(newLines, NewLine(v))
		case Line:
			newLines = append(newLines, v)
		}
	}
	return newLines
}

func (l Line) String() string {
	var s strings.Builder
	s.WriteRune('[')
	for _, ch := range l {
		s.WriteRune(ch.Ch)
	}
	s.WriteRune(']')
	return s.String()
}
