package tuib

import (
	"fmt"
	"math"
	"slices"
)

var (
	DefaultTextValign  = Top
	DefaultTextHalign  = Left
	DefaultTextFgColor = ColorTransparent
	DefaultTextBgColor = ColorTransparent

	DefaultBorderVert rune = '│'
	DefaultBorderHori rune = '─'
)

type Alignment int

const (
	Top Alignment = iota
	Left
	Bottom
	Right
	HCenter
	VCenter
)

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

type Frame struct {
	Column, Row   uint16 // where the frame starts, the root frame start at 0,0
	Height, Width uint16
	Parent        *Frame
	Children      []*Frame
	contents      []Line

	ts *TuibState
}

func initFrame(c, r, w, h uint16, ts *TuibState) *Frame {
	f := Frame{
		Column: c,
		Row:    r,
		Width:  w,
		Height: h,
		ts:     ts,
	}
	f.Clear()

	return &f
}

func (f Frame) String() string {
	return fmt.Sprintf("{x: %d, y: %d, w: %d, h: %d}",
		f.Column,
		f.Row,
		f.Width,
		f.Height)
}

// get a frame from the frameMap using an id given to the split,
// or set from the above method
func (f Frame) GetFrame(k FrameKey) *Frame {
	return f.ts.frameMap[k]
}

// set a key `k` for the frame `f`, to be used in GetFrame()
func (f *Frame) SetFrameKey(k FrameKey) {
	f.ts.frameMap[k] = f
}

// TODO: support for special chars like \n, \r, \t, etc..
// TODO: optional color, align, padding
func (f *Frame) Text(txt string, aligns ...Alignment) error {
	if f.Height == 0 || f.Width == 0 {
		return nil
	}

	var (
		Halign Alignment = -1
		Valign Alignment = -1
	)

	{
		// ensure given alignments are valid
		for _, a := range aligns {
			switch a {
			case Left, Right, HCenter:
				if Halign != -1 {
					return fmt.Errorf("Multiple horizontal alignments were given to Text()")
				}
				Halign = a
			case Top, Bottom, VCenter:
				if Valign != -1 {
					return fmt.Errorf("Multiple vertical alignments were given to Text()")
				}
				Valign = a
			}
		}
		// if no align was given set to default
		if Valign == -1 {
			Valign = DefaultTextValign
		}
		if Halign == -1 {
			Halign = DefaultTextHalign
		}
	}

	var (
		sx, lastLineSx, sy uint16 = 0, 0, 0

		runes    = []rune(txt)
		runesLen = len(runes)

		charsF      = float64(runesLen)
		widthF      = float64(f.Width)
		numLinesF   = math.Ceil(charsF / widthF)
		numLines    = uint16(numLinesF)
		lastLineLen = uint16(math.Mod(charsF, widthF))
	)

	if numLines >= f.Height {
		// TODO: viewport
		// panic("text has more lines than frames has to offer")
		return nil
	}

	{
		switch Valign {
		case Top:
			sy = 0
		case Bottom:
			sy = f.Height - numLines
		case VCenter:
			cy := (f.Height - 1) / 2
			halfLines := uint16(math.Floor(numLinesF / 2.0))
			sy = cy - halfLines

		default:
			panic("unreachable")
		}

		switch Halign {
		case Left:
			sx = 0
		case Right:
			if numLines > 1 {
				sx = 0
				lastLineSx = f.Width - lastLineLen
			} else {
				sx = f.Width - uint16(runesLen)
			}
		case HCenter:
			cx := (f.Width - 1) / 2

			if numLines > 1 {
				sx = 0
				lastLineSx = cx - (lastLineLen / 2)
			} else {
				sx = cx - (lastLineLen / 2)
			}

		default:
			panic("unreachable")
		}
	}

	var (
		x = sx
		y = sy
		i = 0
	)

	for ; i < runesLen; i++ {
		f.contents[y][x].Ch = runes[i]
		f.contents[y][x].Fg = DefaultTextFgColor
		f.contents[y][x].Bg = DefaultTextBgColor
		x += 1

		if x >= f.Width {
			y += 1

			// TODO: viewport
			if y >= f.Height {
				return nil
			}
			x = 0

			// if we are at the last line
			if y-sy == numLines-1 {
				x = lastLineSx
			}
		}
	}

	return nil
}

func (f *Frame) Border(color ...Color) {
	if f.Height == 0 || f.Width == 0 {
		return
	}
	var (
		fg       = ColorTransparent
		bg       = ColorTransparent
		colorLen = len(color)
	)
	if colorLen == 1 {
		fg = color[0]
	}
	if colorLen == 2 {
		fg = color[1]
	}
	for i := range f.Height {
		f.contents[i][0].Ch = DefaultBorderVert
		f.contents[i][0].Fg = fg
		f.contents[i][0].Bg = bg

		f.contents[i][f.Width-1].Ch = DefaultBorderVert
		f.contents[i][f.Width-1].Fg = fg
		f.contents[i][f.Width-1].Bg = bg
	}
	for i := range f.Width {
		f.contents[0][i].Ch = DefaultBorderHori
		f.contents[0][i].Fg = fg
		f.contents[0][i].Bg = bg

		f.contents[f.Height-1][i].Ch = DefaultBorderHori
		f.contents[f.Height-1][i].Fg = fg
		f.contents[f.Height-1][i].Bg = bg
	}
}

func (f *Frame) Clear() {
	// TODO better memory here?
	f.contents = make([]Line, f.Height)
	var emptyLine Line = slices.Repeat([]Cell{{}}, int(f.Width))
	for i := range f.Height {
		f.contents[i] = slices.Clone(emptyLine)
	}
}

func (f *Frame) Split(orientation SplitOrientation, splits ...Split) []*Frame {
	var (
		frames    = make([]*Frame, 0)
		splitsLen = len(splits)
	)

	if splitsLen <= 1 {
		return frames
	}
	if orientation != Vertical && orientation != Horizontal {
		return frames
	}

	var prevEndX, prevEndY uint16 = f.Column, f.Row
	for i, split := range splits {
		var (
			c, r, w, h uint16
		)

		// x, y coords
		{
			switch orientation {
			case Vertical:
				c = f.Column
				r = prevEndY
			case Horizontal:
				c = prevEndX
				r = f.Row
			}
		}

		// width, height
		{
			var v uint16
			switch orientation {
			case Horizontal:
				v = f.Width
			case Vertical:
				v = f.Height
			}

			switch split.ValType {
			case Min:
			case Percantage:
				n := math.Round(float64(v) * (float64(split.Val) / float64(100)))
				v = uint16(n)
			case Length:
			case Max:
			}

			switch orientation {
			case Horizontal:
				w = v
				h = f.Height
			case Vertical:
				w = f.Width
				h = v
			}
		}

		// clamp to f.Width & f.Height
		{
			fullW := prevEndX + w
			fullH := prevEndY + h
			if orientation == Horizontal {
				if fullW > f.Width {
					w -= fullW - f.Width
				}
			}
			if orientation == Vertical {
				if fullH > f.Height {
					h -= fullH - f.Height
				}
			}

			if i == splitsLen-1 {
				wDiff := int(f.Width) - int(fullW)
				if wDiff > 0 {
					w += uint16(wDiff)
				}
				hDiff := int(f.Height) - int(fullH)
				if hDiff > 0 {
					h += uint16(hDiff)
				}
			}
		}

		prevEndX = c + w
		prevEndY = r + h

		frame := initFrame(c, r, w, h, f.ts)
		frame.Parent = f
		f.Children = append(f.Children, frame)

		{
			var id = split.Id
			if id == -1 {
				id = f.ts.lastFrameKey
				f.ts.lastFrameKey -= 1
			}
			f.ts.frameMap[id] = frame
		}

		frames = append(frames, frame)
	}

	return frames
}
