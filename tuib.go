package tuib

import (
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
	ts.fb = initFrame(ws.ws_col, ws.ws_row)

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

func (ts TuibState) Render() {
	var b []byte = make([]byte, 0)

	for i := range ts.fb.Height {
		for j := range ts.fb.Width {
			b = utf8.AppendRune(b, ts.fb.contents[i][j].Ch)
		}

		if i == ts.fb.Height-1 {
			break
		}
		b = append(b, '\n')
	}

	// fmt.Printf("%q\n", b)
	Out.Write([]byte(ANSI_ERASE_DISPLAY))
	Out.Write([]byte(ANSI_CUP(1, 1)))
	Out.Write(b)
}

type Split struct {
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
	Height, Width uint16
	contents      []Line
}

func initFrame(w, h uint16) *Frame {
	f := Frame{
		Width:  w,
		Height: h,
	}
	f.Clear()

	return &f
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

func (f *Frame) Clear() {
	// TODO better memory here?
	f.contents = make([]Line, f.Height)
	var emptyLine Line = slices.Repeat([]Cell{{Ch: ' '}}, int(f.Width))
	for i := range f.Height {
		f.contents[i] = slices.Clone(emptyLine)
	}
}

func (f Frame) Split(s []Split) []Frame {
	return []Frame{}
}
