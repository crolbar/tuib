package tuib

import (
	"fmt"
	"math"
	"slices"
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
	r, g, b, a uint8
}

type Cell struct {
	Ch rune
	fg Color
	bg Color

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
}

func initFrame(c, r, w, h uint16) *Frame {
	f := Frame{
		Column: c,
		Row:    r,
		Width:  w,
		Height: h,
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

func (f *Frame) Text(txt string, aligns ...Alignment) error {
	var (
		Halign Alignment = -1
		Valign Alignment = -1

		runes    = []rune(txt)
		runesLen = len(runes)
	)

	{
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
		if Valign == -1 {
			Valign = Top
		}
		if Halign == -1 {
			Halign = Left
		}
	}

	var sx, sy uint16 = 0, 0

	{
		switch Valign {
		case Top:
			sy = 0
		case Bottom:
			// TODO ml
			sy = f.Height - 1
		case VCenter:
			// TODO ml
			sy = (f.Height - 1) / 2

		default:
			panic("unreachable")
		}

		switch Halign {
		case Left:
			sx = 0
		case Right:
			// TODO ml
			sx = f.Width - uint16(runesLen)
			if sx < 0 {
				panic("unreach")
			}
		case HCenter:
			// TODO ml
			cx := (f.Width - 1) / 2
			sx = cx - uint16(runesLen/2)
			// panic(sx)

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

		x += 1

		// TODO
		if x >= uint16(len(f.contents[sy])) {
			panic("carsh")
			// x = 0
			// y += 1
		}
	}

	return nil
}

func (f *Frame) Border() {
	for i := range f.Height {
		f.contents[i][0].Ch = BORDER_VERT
		f.contents[i][f.Width-1].Ch = BORDER_VERT
	}
	for i := range f.Width {
		f.contents[0][i].Ch = BORDER_HORI
		f.contents[f.Height-1][i].Ch = BORDER_HORI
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
	if len(splits) <= 1 {
		return []*Frame{}
	}
	if orientation != Vertical && orientation != Horizontal {
		return []*Frame{}
	}

	frames := make([]*Frame, 0)
	splitsLen := len(splits)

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

			switch split.valType {
			case Min:
			case Percantage:
				n := math.Round(float64(v) * (float64(split.val) / float64(100)))
				// Log.Write([]byte(fmt.Sprintf("\nn: %d\n", n)))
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

		frame := initFrame(c, r, w, h)
		frame.Parent = f
		frames = append(frames, frame)
		f.Children = append(f.Children, frame)
	}

	return frames
}
