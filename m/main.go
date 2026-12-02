package main

import (
	"fmt"
	"time"
	t "tuib"
	"tuib/in"
)

var (
	n          time.Time
	quit       = false
	renderTime = time.Second
	lastRender = time.Now()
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

func view(ts t.Tuib) {
	f := ts.GetRootFrame()
	defer ts.FreeRootFrame()

	frameLac := time.Since(lastRender)

	for i := FrameT1; i <= FrameTXT; i++ {
		_f := f.GetFrame(i)
		_f.Border()
		_f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	}

	f.GetFrame(FrameBIG).Border(t.ColorRed)

	f.GetFrame(FrameTXT).Text("A TUI (Terminal User Interface) is a text-based graphical interface that allows users to interact with applications directly through a terminal. TUIs are commonly used in command-line tools, system monitoring applications, and development environments.",
		t.VCenter, t.HCenter)

	f.GetFrame(FrameDBG).Text(fmt.Sprintf(
		"frame lac: %dus (%d fps), render time: %dus, cols: %d, rows: %d, dbg: %q %q",
		frameLac.Microseconds(),
		time.Second/frameLac,
		renderTime.Microseconds(),
		f.Width, f.Height,
		f.Children,
		f.Children[1],
	))

	n = time.Now()

	ts.Render()

	renderTime = time.Since(n)
	lastRender = time.Now()
}

func update(ts t.Tuib) {
	switch v := ts.RecvMsg().(type) {
	case t.MSG_QUIT:
		quit = true
	case t.MSG_KEY:
		fmt.Fprintf(t.Log, "key: %s\n", v.String())

		switch v.Key {
		case 'q', in.Key_ETX:
			quit = true
		}
	case t.MSG_MOUSE:
		fmt.Fprintf(t.Log, "mouse: %s\n", v.String())
	case t.MSG_RESIZE:
		fmt.Fprintf(t.Log, "resize: %d, %d\n", v.Col, v.Row)

	case t.MSG_REDRAW:
		time.AfterFunc(time.Millisecond*8*8, func() {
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

	ts.SetMouseTrackingNormal()
	go ts.SendMsg(t.MSG_REDRAW{})

	for !quit {
		view(ts)
		update(ts)
	}

	// NOTE: make these not needed?
	ts.ResetMouseTrackingNormal()
	ts.Destroy()
}
