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
	DefaultTextWrap    = true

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

func (f *Frame) SetFrameKey(k FrameKey) {
	f.ts.frameMap[k] = f
}

func (f *Frame) GetContents() []Line {
	return f.contents
}

// NOTE: support for special chars like \n, \r, \t, etc.. ?
// TODO: optional align + padding
func (f *Frame) Text[T []Line | Line | string](text T, aligns ...Alignment) error {
	f.ts.renderLockFrames()

	if f.Height == 0 || f.Width == 0 {
		return nil
	}

	var lines []Line
	switch txt := any(text).(type) {
	case []Line:
		lines = txt
	case Line:
		lines = []Line{txt}
	case string:
		lines = []Line{NewLine(txt)}
	default:
		panic("unreach")
	}

	// wrap long lines
	if DefaultTextWrap {
		var newIdx = -1
		for _, line := range slices.Clone(lines) {
			newIdx += 1
			lineLen := uint16(len(line))
			if lineLen <= f.Width {
				continue
			}

			var (
				getLastWitespaceAt = func(p uint16, max uint16) uint16 {
					if p >= lineLen {
						return lineLen
					}
					if line[p].Ch == ' ' {
						return p+1
					}

					for i := p; i > max; i-- {
						if line[i].Ch == ' ' {
							return i+1
						}
					}
					return p
				}
				cutIdx         = getLastWitespaceAt(f.Width, 0)
				fromIdx uint16 = 0

				linesToInsert = make([]Line, 0)
				insertedLines = 0
			)

			for {
				linesToInsert = append(linesToInsert, line[fromIdx:cutIdx])
				if cutIdx >= lineLen {
					break
				}
				fromIdx = cutIdx
				cutIdx = getLastWitespaceAt(cutIdx+f.Width, fromIdx)
			}

			lines = append(lines[:newIdx], append(linesToInsert, lines[newIdx+1:]...)...)
			newIdx += int(insertedLines) - 1
		}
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
		numLines         = uint16(len(lines))
		numLinesF        = float64(numLines)
		sy        uint16 = 0
	)

	if numLines >= f.Height {
		// TODO: viewport
		// panic("text has more lines than frames has to offer")
		return nil
	}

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

	var (
		y = sy
	)

	for _, line := range lines {
		var (
			x uint16 = 0
			i uint16 = 0
		)

		lineLen := uint16(len(line))

		if lineLen > f.Width {
			x = 0
		} else {
			switch Halign {
			case Left:
				x = 0
			case Right:
				x = f.Width - lineLen
			case HCenter:
				cx := (f.Width - 1) / 2
				halfLineLen := (lineLen) / 2

				if halfLineLen < cx {
					x = cx - halfLineLen
				} else {
					x = 0
				}
			default:
				panic("unreachable")
			}
		}

		for ; i < lineLen; i++ {
			f.contents[y][x] = line[i]
			x += 1

			if x >= f.Width {
				break
			}
		}

		y += 1
	}

	return nil
}

func (f *Frame) Border(color ...Color) {
	f.ts.renderLockFrames()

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
	f.ts.renderLockFrames()

	// TODO better memory here?
	f.contents = make([]Line, f.Height)
	var emptyLine Line = slices.Repeat([]Cell{{}}, int(f.Width))
	for i := range f.Height {
		f.contents[i] = slices.Clone(emptyLine)
	}
}

func (f *Frame) Split(orientation SplitOrientation, splits ...Split) []*Frame {
	f.ts.renderLockFrames()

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
