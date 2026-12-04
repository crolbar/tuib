package main

import (
	"fmt"
	"os"

	t "github.com/crolbar/tuib"
	"github.com/crolbar/tuib/ansi"
	"github.com/crolbar/tuib/demos/bench"
	"github.com/crolbar/tuib/in"
	"time"
)

var _ = ansi.ALT_SCREEN_RESET

var (
	quit              = false
	shouldWait        = false
	renderTime        = bench.Bench{}
	writeTime         = bench.Bench{}
	lastRender        = time.Now()
	x, y       uint16 = 1, 1
)

const (
	FrameT1 t.FrameKey = iota
	FrameT2
	FrameT3
	FrameT4
	FrameBIG
	FrameTXT
	FrameDBG
)

var Log, _ = os.Create("log.txt")
var Dump, _ = os.Create("dump.txt")

func view(ts t.Tuib) {
	frameLac := time.Since(lastRender)
	if frameLac.Milliseconds() < 8 {
		return
	}

	renderTime.Start()

	// writing to the frames
	{
		for i := FrameT1; i <= FrameTXT; i++ {
			f := ts.GetFrame(i)
			f.Border()
			f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
		}

		ts.GetFrame(FrameBIG).Border(t.ColorRed)

		ts.GetFrame(FrameTXT).Text("A TUI (Terminal User Interface) is a text-based graphical interface that allows users to interact with applications directly through a terminal. TUIs are commonly used in command-line tools, system monitoring applications, and development environments.",
			t.VCenter, t.HCenter)

		root := ts.GetRootFrame()
		dbg := ts.GetDebugData()
		// 50 being the median, 99 being near the biggest lac we have seen
		render50, render99 := renderTime.GetLac()
		write50, write99 := writeTime.GetLac()
		ts.GetFrame(FrameDBG).Text(fmt.Sprintf(
			"lac: %dus (%d fps), rt: %dus(%dus) wt: %dus(%dus), cols: %d, rows: %d, bytes writen: %d, tree: [%q]",
			frameLac.Microseconds(), time.Second/frameLac,
			render50.Microseconds(), render99.Microseconds(),
			write50.Microseconds(), write99.Microseconds(),
			root.Width, root.Height,
			len(dbg.WBuf),
			dbg.FrameTree[:],
		))
	}

	writeTime.Start()

	ts.Render()

	writeTime.End()
	lastRender = time.Now()

	// using cpr for the render time
	t.DefaultOutput.Write(ansi.CPR)
	shouldWait = true

	// Dump.WriteAt(append(ansi.ERASE_DISPLAY, dbg.WBuf...), 0)
}

func update(ts t.Tuib) {
	rf := ts.GetRootFrame()

	switch v := ts.RecvMsg().(type) {
	case t.MSG_QUIT:
		quit = true
	case t.MSG_KEY:
		fmt.Fprintf(Log, "key: %s\n", v.String())

		switch v.Key {

		case in.Key_up:
			y = uint16(max(int(y)-1, 0))
			ts.MoveCursor(x, y)
		case in.Key_down:
			y = uint16(min(int(y+1), int(rf.Height)))
			ts.MoveCursor(x, y)
		case in.Key_left:
			x = uint16(max(int(x)-2, 0))
			ts.MoveCursor(x, y)
		case in.Key_right:
			x = uint16(min(int(x)+2, int(rf.Width)))
			ts.MoveCursor(x, y)

		case 'q', in.Key_ETX:
			quit = true
		case 'h':
			if v.Mod&t.ModAlt > 0 {
				ts.HideCursor()
				break
			}
			fallthrough
		default:
			ts.Write([]byte{byte(v.Key)})
			x = uint16(min(int(x)+1, int(rf.Width)))
			ts.MoveCursor(x, y)
		}
	case t.MSG_MOUSE:
		fmt.Fprintf(Log, "mouse: %s\n", v.String())
	case t.MSG_RESIZE:
		fmt.Fprintf(Log, "resize: %d, %d\n", v.Col, v.Row)
	case t.MSG_CPR:
		renderTime.End()
		shouldWait = false
	case t.MSG_DBG:
		dbg := ts.GetDebugData()

		if len(dbg.RBuf) > 0 && dbg.RBuf[len(dbg.RBuf)-1] != 'R' {
			fmt.Fprintf(Log, "\nred: %q %v(%d)\n", string(dbg.RBuf), dbg.RBuf, len(dbg.RBuf))
			clear(dbg.RBuf)
		}

	case t.MSG_REDRAW:
		time.AfterFunc(time.Second/30, func() {
			ts.SendMsg(t.MSG_REDRAW{})
		})
	}
}

func main() {
	ts, err := t.InitTuib(
		func(rt *t.Frame, data ...any) {
			fr := rt.Split(
				t.Vertical,
				t.NewSplit(20, t.Percantage),
				t.NewSplit(60, t.Percantage),
				t.NewSplit(20, t.Percantage, FrameDBG),
			)

			fr[0].Split(
				t.Horizontal,
				t.NewSplit(20, t.Percantage, FrameT1),
				t.NewSplit(30, t.Percantage, FrameT2),
				t.NewSplit(30, t.Percantage, FrameT3),
				t.NewSplit(20, t.Percantage, FrameT4),
			)

			fr[1].Split(
				t.Horizontal,
				t.NewSplit(70, t.Percantage, FrameBIG),
				t.NewSplit(30, t.Percantage, FrameTXT),
			)

			fr[0].SetFrameKey(28)
			fr[1].SetFrameKey(29)
		},
	)
	if err != nil {
		panic(err)
	}

	ts.TrackDebugData()
	ts.SetMouseTrackingNormal()
	go ts.SendMsg(t.MSG_REDRAW{})

	for !quit || shouldWait {
		view(ts)
		update(ts)
	}

	// NOTE: make these not needed?
	ts.ResetMouseTrackingNormal()
	ts.Destroy()
}
