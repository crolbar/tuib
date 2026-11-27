package tuib

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

var Out = os.Stdout
var Log, _ = os.Create("log.txt")
var Dump, _ = os.Create("dump.txt")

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
	Out.Write([]byte(ANSI_ERASE_DISPLAY))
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

			for j := range frame.Width {
				if frame.contents[i][j].Ch == 0 {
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

				b = utf8.AppendRune(b, frame.contents[i][j].Ch)
			}
		}
	}

	Out.Write(b)

	fmt.Fprintf(Log, "\nframes: %d (%q)\nbytes: %d (%q)\n",
		len(frameList), frameList, len(b), b)
	Dump.WriteAt(append([]byte(ANSI_ERASE_DISPLAY), b...), 0)
}
