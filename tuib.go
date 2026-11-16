package tuib

import (
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

var Out = os.Stdout

const (
	ANSI_ESC              = "\x1b"
	ANSI_CSI              = ANSI_ESC + "["
	ANSI_CURSOR_HIDE      = ANSI_CSI + "?25l"
	ANSI_CURSOR_SHOW      = ANSI_CSI + "?25h"
	ANSI_ERASE_DISPLAY    = ANSI_CSI + "2J"
	ANSI_ALT_SCREEN_ENTER = ANSI_CSI + "?1049h"
	ANSI_ALT_SCREEN_LEAVE = ANSI_CSI + "?1049l"

	BORDER_VERT rune = '│'
	BORDER_HORI rune = '─'
)

var (
	ANSI_CUP = func(y, x int) string {
		ys := strconv.Itoa(y)
		xs := strconv.Itoa(x)
		return ANSI_CSI + ys + ";" + xs + "H"
	}
)

type Msg string

const (
	MSG_QUIT   Msg = "quit"
	MSG_REDRAW Msg = "redraw"
)

type TuibState struct {
	MsgCh chan Msg
	fb    *Frame
}

type winsize struct {
	ws_row    uint16
	ws_col    uint16
	ws_xpixel uint16
	ws_ypixel uint16
}

func InitTuib() TuibState {
	ts := TuibState{}
	ts.MsgCh = make(chan Msg, 10)

	ws := winsize{}
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL,
		Out.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)))

	if err != 0 {
		panic(err.Error())
	}

	Out.Write([]byte(ANSI_CURSOR_HIDE))
	Out.Write([]byte(ANSI_ALT_SCREEN_ENTER))
	ts.fb = initFrame(0, 0, ws.ws_col, ws.ws_row)

	// TODO expose this
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		ts.MsgCh <- MSG_QUIT
	}()

	return ts
}

func (ts TuibState) Destroy() {
	Out.Write([]byte(ANSI_ALT_SCREEN_LEAVE))
	Out.Write([]byte(ANSI_CURSOR_SHOW))
}

func (ts TuibState) WriteString(s string) {
	Out.Write([]byte(s))
}

func (ts TuibState) GetFrame() *Frame {
	return ts.fb
}

func BFSFrames(list []*Frame, queue []*Frame) []*Frame {
	if len(queue) == 0 {
		return list
	}

	frame := queue[0]
	queue = queue[1:]

	for _, f := range frame.Children {
		queue = append(queue, f)
	}

	return append(BFSFrames(list, queue), frame)
}

func (ts TuibState) Render() {
	var b []byte = make([]byte, 0)

	var frameList []*Frame = []*Frame{}
	frameList = BFSFrames(frameList, []*Frame{ts.fb})

	for _, frame := range frameList {

		for i := range frame.Height {
			b = append(b, []byte(ANSI_CUP(
				int(frame.Row+1+i),
				int(frame.Column+1),
			))...)

			had_skip := false
			for j := range frame.Width {
				if frame.contents[i][j].Ch == 0 {
					had_skip = true
					continue
				}
				if had_skip {
					b = append(b, []byte(ANSI_CUP(
						int(frame.Row+1+i),
						int(frame.Column+1+j),
					))...)
				}
				b = utf8.AppendRune(b, frame.contents[i][j].Ch)
			}
		}
	}

	Out.Write([]byte(ANSI_ERASE_DISPLAY))
	Out.Write([]byte(ANSI_CUP(1, 1)))
	Out.Write(b)
}

type SplitValType int

const (
	Percantage SplitValType = iota
	Min
	Max
	Length
)

type SplitOrientation int

const (
	Vertical SplitOrientation = iota
	Horizontal
)

type Split struct {
	val     int
	valType SplitValType
}

func NewSplit(v int, t SplitValType) Split {
	return Split{val: v, valType: t}
}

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

func (f *Frame) WriteAt(x, y uint16, ch rune) {
	f.contents[y][x].Ch = ch
}

func (f *Frame) Write(str string) {
	var (
		ri    = 0
		runes = []rune(str)
	)
	for i := 0; i < int(f.Height) && ri < len(runes); i++ {
		for j := 0; j < int(f.Width) && ri < len(runes); j++ {
			f.contents[i][j].Ch = runes[ri]
			ri++
		}
	}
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

	var prevEndX, prevEndY uint16 = f.Column, f.Row
	for _, split := range splits {
		frame := Frame{Parent: f}

		{
			switch orientation {
			case Vertical:
				frame.Column = f.Column
				frame.Row = prevEndY
			case Horizontal:
				frame.Column = prevEndX
				frame.Row = f.Row
			}
		}

		{
			var v uint16
			switch orientation {
			case Horizontal:
				v = f.Width
			case Vertical:
				v = f.Height
			}

			switch split.valType {
			case Percantage:
				v = uint16(float32(v) * (float32(split.val) / float32(100)))
			case Min:
			case Max:
			case Length:
			}

			switch orientation {
			case Horizontal:
				frame.Width = v
				frame.Height = f.Height
			case Vertical:
				frame.Width = f.Width
				frame.Height = v
			}
		}

		frame.Clear()
		frames = append(frames, &frame)
		f.Children = append(f.Children, &frame)
		prevEndX = frame.Column + frame.Width
		prevEndY = frame.Row + frame.Height
	}

	return frames
}
