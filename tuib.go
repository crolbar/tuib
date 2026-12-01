package tuib

import (
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/unix"
)

var (
	DefaultInput  = os.Stdin
	DefaultOutput = os.Stdout
)

var Log, _ = os.Create("log.txt")
var Dump, _ = os.Create("dump.txt")

const (
	ANSI_ESC              = '\x1b'
	ANSI_CSI              = "\x1b["
	ANSI_SGR_RESET        = "\x1b[m"
	ANSI_CURSOR_HIDE      = "\x1b[?25l"
	ANSI_CURSOR_SHOW      = "\x1b[?25h"
	ANSI_ERASE_DISPLAY    = "\x1b[2J"
	ANSI_ALT_SCREEN_SET   = "\x1b[?1049h"
	ANSI_ALT_SCREEN_RESET = "\x1b[?1049l"

	ANSI_MOUSE_NORMAL_SET   = "\x1b[?1000h" // only button clicks
	ANSI_MOUSE_NORMAL_RESET = "\x1b[?1000l"
	ANSI_MOUSE_BUTTON_SET   = "\x1b[?1002h" // `normal` + mouse draging (press + mouse motion)
	ANSI_MOUSE_BUTTON_RESET = "\x1b[?1002l"
	ANSI_MOUSE_ANY_SET      = "\x1b[?1003h" // `normal` + all mouse motion
	ANSI_MOUSE_ANY_RESET    = "\x1b[?1003l"

	BORDER_VERT rune = '│'
	BORDER_HORI rune = '─'
)

var (
	ANSI_CUP = func(y, x int) string {
		ys := strconv.Itoa(y)
		xs := strconv.Itoa(x)
		return ANSI_CSI + ys + ";" + xs + "H"
	}
	ANSI_FG_RGB = func(c Color) string {
		var (
			_r = strconv.Itoa(int(c.R))
			_g = strconv.Itoa(int(c.G))
			_b = strconv.Itoa(int(c.B))
		)
		return ANSI_CSI + "38;2;" + _r + ";" + _g + ";" + _b + "m"
	}
	ANSI_BG_RGB = func(c Color) string {
		var (
			_r = strconv.Itoa(int(c.R))
			_g = strconv.Itoa(int(c.G))
			_b = strconv.Itoa(int(c.B))
		)
		return ANSI_CSI + "48;2;" + _r + ";" + _g + ";" + _b + "m"
	}
)

type Mod uint8

const (
	ModShift Mod = 0x01
	ModCtrl  Mod = 0x02
	ModAlt   Mod = 0x04
)

type Msg any

type (
	MSG_QUIT   struct{}
	MSG_REDRAW struct{}
	MSG_KEY    struct {
		Key rune
		Mod Mod // bitmask of `Mod`
	}
	MSG_MOUSE struct {
		X, Y uint16
		Key  MouseKey
		Mod  Mod
	}
)

type TuibState struct {
	MsgCh chan Msg
	fb    *Frame

	out   io.Writer
	outFd uintptr
	in    io.Reader
	inFd  uintptr

	initTermState *unix.Termios
}

type winsize struct {
	ws_row    uint16
	ws_col    uint16
	ws_xpixel uint16
	ws_ypixel uint16
}

func InitTuib() (*TuibState, error) {
	ts := &TuibState{}
	ts.MsgCh = make(chan Msg)

	ts.out = DefaultOutput
	ts.outFd = DefaultOutput.Fd()
	ts.in = DefaultInput
	ts.inFd = DefaultInput.Fd()

	ws := winsize{}
	{
		_, _, err := syscall.Syscall(syscall.SYS_IOCTL,
			ts.outFd,
			uintptr(syscall.TIOCGWINSZ),
			uintptr(unsafe.Pointer(&ws)))

		if err != 0 {
			return nil, err
		}
	}

	ts.fb = initFrame(0, 0, ws.ws_col, ws.ws_row)

	ts.out.Write([]byte(ANSI_CURSOR_HIDE))
	ts.out.Write([]byte(ANSI_ALT_SCREEN_SET))
	ts.out.Write([]byte(ANSI_ERASE_DISPLAY))

	// TODO expose this
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		ts.MsgCh <- MSG_QUIT{}
	}()

	err := ts.initInput()
	if err != nil {
		return nil, err
	}

	return ts, nil
}

func (ts TuibState) SetMouseTrackingNormal() {
	ts.out.Write([]byte(ANSI_MOUSE_NORMAL_SET))
}
func (ts TuibState) ResetMouseTrackingNormal() {
	ts.out.Write([]byte(ANSI_MOUSE_NORMAL_RESET))
}
func (ts TuibState) SetMouseTrackingButton() {
	ts.out.Write([]byte(ANSI_MOUSE_BUTTON_SET))
}
func (ts TuibState) ResetMouseTrackingButton() {
	ts.out.Write([]byte(ANSI_MOUSE_BUTTON_RESET))
}
func (ts TuibState) SetMouseTrackingAny() {
	ts.out.Write([]byte(ANSI_MOUSE_ANY_SET))
}
func (ts TuibState) ResetMouseTrackingAny() {
	ts.out.Write([]byte(ANSI_MOUSE_ANY_RESET))
}

func (ts TuibState) Destroy() {
	ts.out.Write([]byte(ANSI_ALT_SCREEN_RESET))
	ts.out.Write([]byte(ANSI_CURSOR_SHOW))
	ts.restoreTerm()
}

func (ts TuibState) GetFrame() *Frame {
	return ts.fb
}

func _BFSFrames(list []*Frame, queue []*Frame) []*Frame {
	if len(queue) == 0 {
		return list
	}

	frame := queue[0]
	queue = queue[1:]

	for _, f := range frame.Children {
		queue = append(queue, f)
	}

	return append(_BFSFrames(list, queue), frame)
}

/*
TODO:

optimizations:
  - vertical border colors
  - remove []byte conversions all over here
*/
func (ts TuibState) Render() {
	var b []byte = make([]byte, 0)

	var frameList []*Frame = []*Frame{}
	frameList = _BFSFrames(frameList, []*Frame{ts.fb})

	for _, frame := range frameList {
		for i := range frame.Height {
			/*
				currently we update cursor on:
					- line change
					- cell had no char

				set initialy on true, we are on the next line
			*/
			should_update_cursor := true
			should_reset_attrs := false

			for j := range frame.Width {
				cell := frame.contents[i][j]

				if cell.Ch == 0 {
					should_update_cursor = true
					continue
				}

				if should_update_cursor {
					b = append(b, []byte(ANSI_CUP(
						int(frame.Row+1+i),
						int(frame.Column+1+j),
					))...)
					should_update_cursor = false
				}

				if cell.Fg != Transparent {
					b = append(b, []byte(ANSI_FG_RGB(cell.Fg))...)
					should_reset_attrs = true
				}
				if cell.Bg != Transparent {
					b = append(b, []byte(ANSI_BG_RGB(cell.Bg))...)
					should_reset_attrs = true
				}

				b = utf8.AppendRune(b, cell.Ch)

				if should_reset_attrs {
					b = append(b, []byte(ANSI_SGR_RESET)...)
					should_reset_attrs = false
				}
			}
		}
	}

	ts.out.Write(b)

	// fmt.Fprintf(Log, "\nframes: %d (%q)\nbytes: %d (%q)\n",
	// 	len(frameList), frameList, len(b), b)
	Dump.WriteAt(append([]byte(ANSI_ERASE_DISPLAY), b...), 0)
}
