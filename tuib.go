package tuib

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"tuib/ansi"
	"tuib/in"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/unix"
)

var (
	DefaultInput  = os.Stdin
	DefaultOutput = os.Stdout

	DefaultSignals    = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH}
	DefaultSigHandler = func(sigChan chan os.Signal, msgCh chan Msg) {
		for {
			switch <-sigChan {
			case syscall.SIGWINCH:
				fmt.Fprintf(Log, "resize\n")

			case syscall.SIGTERM, syscall.SIGINT:
				msgCh <- MSG_QUIT{}
				return
			}
		}
	}
)

var Log, _ = os.Create("log.txt")
var Dump, _ = os.Create("dump.txt")

type Mod uint8

const (
	ModShift Mod = 0x01
	ModCtrl  Mod = 0x02
	ModAlt   Mod = 0x04
)

type Msg any

type (
	MSG_ERR    struct{ err error }
	MSG_QUIT   struct{}
	MSG_REDRAW struct{}
	MSG_KEY    struct {
		Key rune
		Mod Mod // bitmask of `Mod`
	}
	MSG_MOUSE struct {
		X, Y uint16
		Key  in.MouseKey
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

func getDimentions(fd int) (uint16, uint16, error) {
	ws := winsize{}
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)))
	if err != 0 {
		return 0, 0, err
	}
	return ws.ws_col, ws.ws_row, nil
}

func InitTuib() (*TuibState, error) {
	ts := &TuibState{}
	ts.MsgCh = make(chan Msg)

	ts.out = DefaultOutput
	ts.outFd = DefaultOutput.Fd()
	ts.in = DefaultInput
	ts.inFd = DefaultInput.Fd()

	col, row, err := getDimentions(int(ts.outFd))
	if err != nil {
		return nil, err
	}
	ts.fb = initFrame(0, 0, col, row)

	ts.out.Write(ansi.CURSOR_HIDE)
	ts.out.Write(ansi.ALT_SCREEN_SET)
	ts.out.Write(ansi.ERASE_DISPLAY)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, DefaultSignals...)
	go DefaultSigHandler(sigChan, ts.MsgCh)

	err = ts.initInput()
	if err != nil {
		return nil, err
	}

	return ts, nil
}

func (ts TuibState) SetMouseTrackingNormal() {
	ts.out.Write(ansi.MOUSE_NORMAL_SET)
}
func (ts TuibState) ResetMouseTrackingNormal() {
	ts.out.Write(ansi.MOUSE_NORMAL_RESET)
}
func (ts TuibState) SetMouseTrackingButton() {
	ts.out.Write(ansi.MOUSE_BUTTON_SET)
}
func (ts TuibState) ResetMouseTrackingButton() {
	ts.out.Write(ansi.MOUSE_BUTTON_RESET)
}
func (ts TuibState) SetMouseTrackingAny() {
	ts.out.Write(ansi.MOUSE_ANY_SET)
}
func (ts TuibState) ResetMouseTrackingAny() {
	ts.out.Write(ansi.MOUSE_ANY_RESET)
}

func (ts TuibState) Destroy() {
	ts.out.Write(ansi.ALT_SCREEN_RESET)
	ts.out.Write(ansi.CURSOR_SHOW)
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
					b = append(b, ansi.CUP(
						frame.Row+1+i,
						frame.Column+1+j,
					)...)
					should_update_cursor = false
				}

				if cell.Fg != ColorTransparent {
					b = append(b, ansi.FG_RGB(cell.Fg.R, cell.Fg.G, cell.Fg.B)...)
					should_reset_attrs = true
				}
				if cell.Bg != ColorTransparent {
					b = append(b, ansi.BG_RGB(cell.Bg.R, cell.Bg.G, cell.Bg.B)...)
					should_reset_attrs = true
				}

				b = utf8.AppendRune(b, cell.Ch)

				if should_reset_attrs {
					b = append(b, ansi.SGR_RESET...)
					should_reset_attrs = false
				}
			}
		}
	}

	ts.out.Write(b)

	// fmt.Fprintf(Log, "\nframes: %d (%q)\nbytes: %d\n", len(frameList), frameList, len(b))
	Dump.WriteAt(append(ansi.ERASE_DISPLAY, b...), 0)
}
