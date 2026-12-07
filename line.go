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
	ColorDarkGray    = Color{28, 28, 28, 255}
	ColorGray    = Color{84, 84, 84, 255}
	ColorTransparent = Color{0, 0, 0, 0}
)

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
