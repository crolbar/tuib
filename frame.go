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

	DefaultBorder Border = NormalBorder

	NormalBorder = Border{
		Left:        '│',
		Right:       '│',
		Top:         '─',
		Bottom:      '─',
		TopLeft:     '┌',
		TopRight:    '┐',
		BottomLeft:  '└',
		BottomRight: '┘',
	}
	RoundBorder = Border{
		Left:        '│',
		Right:       '│',
		Top:         '─',
		Bottom:      '─',
		TopLeft:     '╭',
		TopRight:    '╮',
		BottomLeft:  '╰',
		BottomRight: '╯',
	}

	FillBorderRev = Border{
		Left:        '▌',
		Right:       '▐',
		Top:         '▀',
		Bottom:      '▄',
		TopLeft:     '▛',
		TopRight:    '▜',
		BottomLeft:  '▙',
		BottomRight: '▟',
	}

	FillBorder = Border{
		Left:        '▐',
		Right:       '▌',
		Top:         '▄',
		Bottom:      '▀',
		TopLeft:     '▗',
		TopRight:    '▖',
		BottomLeft:  '▝',
		BottomRight: '▘',
	}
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

type Border struct {
	Left        rune
	Right       rune
	Top         rune
	Bottom      rune
	TopLeft     rune
	TopRight    rune
	BottomLeft  rune
	BottomRight rune
}

type Frame struct {
	Id            FrameKey
	Column, Row   uint16 // where the frame starts, the root frame start at 0,0
	Height, Width uint16
	Parent        *Frame
	Children      []*Frame
	SplitData     *Split
	contents      []Line

	ts *TuibState
}

func initRootFrame(w, h uint16, ts *TuibState) *Frame {
	f := Frame{
		Id:     0,
		Column: 0,
		Row:    0,
		Width:  w,
		Height: h,
		ts:     ts,
	}

	conts := make([]Line, h)
	for i := range h {
		conts[i] = make(Line, w)
	}
	f.contents = conts

	return &f
}

func initFrame(c, r, w, h uint16, ts *TuibState, id FrameKey) *Frame {
	f := Frame{
		Id:     id,
		Column: c,
		Row:    r,
		Width:  w,
		Height: h,
		ts:     ts,
	}

	rfConts := ts.rootFrame.contents
	conts := make([]Line, h)
	for i := range h {
		conts[i] = rfConts[r+i][c : c+w][:]
	}
	f.contents = conts

	return &f
}

func (f Frame) String() string {
	return fmt.Sprintf("[ID: %d]{x: %d, y: %d, w: %d, h: %d}",
		f.Id,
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

// NOTE: gap between splits?
func (f *Frame) Split(orientation SplitOrientation, _splits ...Split) []*Frame {
	f.ts.renderLockFrames()

	var (
		splits    = Splits(_splits)
		splitsLen = len(splits)
		frames    = make([]*Frame, 0, 5)
	)

	if splitsLen < 1 {
		return frames
	}

	if orientation != Vertical && orientation != Horizontal {
		return frames
	}

	var space uint16
	switch orientation {
	case Vertical:
		space = f.Height
	case Horizontal:
		space = f.Width
	}

	splits.distributeSpace(space)
	var prevEndX, prevEndY uint16 = f.Column, f.Row
	for _, split := range splits {
		var (
			c, r, w, h uint16
		)

		switch orientation {
		case Vertical:
			c = f.Column
			r = prevEndY
			h = split.SpaceTaken
			w = f.Width
		case Horizontal:
			c = prevEndX
			r = f.Row
			h = f.Height
			w = split.SpaceTaken
		}

		prevEndX = c + w
		prevEndY = r + h

		var id = split.Id
		{
			if id == -1 {
				id = f.ts.nextFrameKey
				f.ts.nextFrameKey -= 1
			}
		}

		frame := initFrame(c, r, w, h, f.ts, id)
		frame.Parent = f
		frame.SplitData = &split
		f.Children = append(f.Children, frame)
		f.ts.frameMap[id] = frame

		frames = append(frames, frame)
	}

	return frames
}

// NOTE: support for special chars like \n, \r, \t, etc.. ?
// TODO: optional align + padding
// TODO: set errors
func (f *Frame) Text[T []Line | Line | string](text T, aligns ...Alignment) *Frame {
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
						return p + 1
					}

					for i := p; i > max; i-- {
						if line[i].Ch == ' ' {
							return i + 1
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
					// return fmt.Errorf("Multiple horizontal alignments were given to Text()")
					return nil
				}
				Halign = a
			case Top, Bottom, VCenter:
				if Valign != -1 {
					// return fmt.Errorf("Multiple vertical alignments were given to Text()")
					return nil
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

	return f
}

// TODO: disable sides of border, left, bottom...
func (f *Frame) Border(color ...Color) *Frame {
	f.ts.renderLockFrames()

	if f.Height == 0 || f.Width == 0 {
		return nil
	}
	var (
		fg       = ColorTransparent
		bg       = ColorTransparent
		colorLen = len(color)
	)
	if colorLen >= 1 {
		fg = color[0]
	}
	if colorLen >= 2 {
		bg = color[1]
	}

	f.contents[0][0] = Cell{Ch: DefaultBorder.TopLeft, Fg: fg, Bg: bg}
	f.contents[0][0] = Cell{Ch: DefaultBorder.TopLeft, Fg: fg, Bg: bg}
	f.contents[0][f.Width-1] = Cell{Ch: DefaultBorder.TopRight, Fg: fg, Bg: bg}
	f.contents[f.Height-1][0] = Cell{Ch: DefaultBorder.BottomLeft, Fg: fg, Bg: bg}
	f.contents[f.Height-1][f.Width-1] = Cell{Ch: DefaultBorder.BottomRight, Fg: fg, Bg: bg}

	for i := uint16(1); i < f.Height-1; i++ {
		f.contents[i][0] = Cell{Ch: DefaultBorder.Left, Fg: fg, Bg: bg}
		f.contents[i][f.Width-1] = Cell{Ch: DefaultBorder.Right, Fg: fg, Bg: bg}
	}
	for i := uint16(1); i < f.Width-1; i++ {
		f.contents[0][i] = Cell{Ch: DefaultBorder.Top, Fg: fg, Bg: bg}
		f.contents[f.Height-1][i] = Cell{Ch: DefaultBorder.Bottom, Fg: fg, Bg: bg}
	}

	return f
}

func (f *Frame) SetBackgroundColor(c Color) {
	for i := range f.Height {
		for j := range f.Width {
			cell := &f.contents[i][j]
			if cell.Ch == 0 {
				cell.Ch = ' '
			}
			cell.Bg = c
		}
	}
}

func (f *Frame) Clear() {
	f.ts.renderLockFrames()

	for i := range f.Height {
		for j := range f.Width {
			f.contents[i][j].Ch = 0
			f.contents[i][j].Fg = ColorTransparent
			f.contents[i][j].Bg = ColorTransparent
		}
	}
}
