package tuib

import "strings"

var (
	ColorWhite       = Color{255, 255, 255}
	ColorRed         = Color{255, 0, 0}
	ColorGreen       = Color{0, 255, 0}
	ColorBlue        = Color{0, 0, 255}
	ColorBlack       = Color{0, 0, 0}
	ColorDarkGray    = Color{28, 28, 28}
	ColorGray        = Color{128, 128, 128}
	ColorTransparent = Color{0, 0, 0}

	// gruvbox
	ColorGBbg0          = Color{40, 40, 40}
	ColorGBbg1          = Color{60, 56, 54}
	ColorGBbg2          = Color{80, 73, 69}
	ColorGBbg3          = Color{102, 92, 84}
	ColorGBbg4          = Color{124, 111, 100}
	ColorGBfg0          = Color{251, 241, 199}
	ColorGBfg1          = Color{235, 219, 178}
	ColorGBfg2          = Color{213, 196, 161}
	ColorGBfg3          = Color{189, 174, 147}
	ColorGBfg4          = Color{168, 153, 132}
	ColorGBgray         = Color{146, 131, 116}
	ColorGBred          = Color{204, 36, 29}
	ColorGBbrightRed    = Color{251, 73, 52}
	ColorGBgreen        = Color{152, 151, 26}
	ColorGBbrightGreen  = Color{184, 187, 38}
	ColorGByellow       = Color{215, 153, 33}
	ColorGBbrightYellow = Color{250, 189, 47}
	ColorGBblue         = Color{69, 133, 136}
	ColorGBbrightBlue   = Color{131, 165, 152}
	ColorGBpurple       = Color{177, 98, 134}
	ColorGBbrightPurple = Color{211, 134, 155}
	ColorGBaqua         = Color{104, 157, 106}
	ColorGBbrightAqua   = Color{142, 192, 124}
	ColorGBorange       = Color{214, 93, 14}
	ColorGBbrightOrange = Color{254, 128, 25}
)

type Color struct {
	R, G, B uint8
}

type Cell struct {
	Ch rune
	Fg Color
	Bg Color

	Bold bool
	//... TODO other attrs
}
type Line []Cell

// alias to NewLine
func L(txt string) Line {
	return NewLine(txt)
}

func NewLine(txt string) Line {
	runes := []rune(txt)
	line := make(Line, len(runes))
	for i, ch := range runes {
		line[i].Ch = ch
		line[i].Fg = DefaultTextFgColor
		line[i].Bg = DefaultTextBgColor
	}
	return line
}

// concats the given lines
func JoinLines(lines ...any) Line {
	line := make(Line, 0)
	for _, l := range lines {
		switch v := any(l).(type) {
		case string:
			line = line.Concat(NewLine(v))
		case Line:
			line = line.Concat(v)
		}
	}
	return line
}

// alias to NewLines
func LS(lines ...any) []Line {
	return NewLines(lines)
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

func (l Line) Concat[T Line | string](l2 T) Line {
	var line2 Line
	switch v := any(l2).(type) {
	case Line:
		line2 = v
	case string:
		line2 = NewLine(v)
	}

	return append(l, line2...)
}

func (l Line) ColorFg(c Color) Line {
	for i := range l {
		l[i].Fg = c
	}
	return l
}
func (l Line) ColorBg(c Color) Line {
	for i := range l {
		l[i].Bg = c
	}
	return l
}

func (l Line) Red() Line {
	for i := range l {
		l[i].Fg = ColorRed
	}
	return l
}

func (l Line) Green() Line {
	for i := range l {
		l[i].Fg = ColorGreen
	}
	return l
}

func (l Line) Blue() Line {
	for i := range l {
		l[i].Fg = ColorBlue
	}
	return l
}
