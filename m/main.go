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

func view(ts *t.TuibState) {
	f := ts.GetFrame()
	f.Children = make([]*t.Frame, 0)

	frameLac := time.Since(lastRender)

	fr := f.Split(
		t.Vertical,
		t.NewSplit(20, t.Percantage),
		t.NewSplit(60, t.Percantage),
		t.NewSplit(20, t.Percantage),
	)

	fr2 := fr[0].Split(
		t.Horizontal,
		t.NewSplit(20, t.Percantage),
		t.NewSplit(30, t.Percantage),
		t.NewSplit(30, t.Percantage),
		t.NewSplit(20, t.Percantage),
	)

	fr3 := fr[1].Split(
		t.Horizontal,
		t.NewSplit(70, t.Percantage),
		t.NewSplit(30, t.Percantage),
	)

	f.Clear()

	// err := f.Text(fmt.Sprintf("frame: %d", 0), t.VCenter, t.HCenter)
	// if err != nil {
	// 	panic(err)
	// }

	// for i, f := range fr {
	// 	f.Border()
	// 	_ = i
	// 	// f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	// }

	for i, f := range fr2 {
		f.Border()
		f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	}
	for i, f := range fr3 {
		f.Border()
		f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	}
	fr3[0].Border(t.ColorRed)

	fr3[1].Text("A TUI (Terminal User Interface) is a text-based graphical interface that allows users to interact with applications directly through a terminal. TUIs are commonly used in command-line tools, system monitoring applications, and development environments.",
		t.VCenter, t.HCenter)

	fr[2].Text(fmt.Sprintf(
		"frame lac: %dus (%d fps), render time: %dus, cols: %d, rows: %d, dbg: %q %q",
		frameLac.Microseconds(),
		time.Second/frameLac,
		renderTime.Microseconds(),
		f.Width, f.Height,
		fr,
		fr2,
	))

	n = time.Now()

	ts.Render()

	renderTime = time.Since(n)
	lastRender = time.Now()

}

func update(ts *t.TuibState) {
	switch v := (<-ts.MsgCh).(type) {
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

	case t.MSG_REDRAW:
		time.AfterFunc(time.Millisecond*8*8, func() {
			ts.MsgCh <- t.MSG_REDRAW{}
		})
	}
}

func main() {
	ts, err := t.InitTuib()
	if err != nil {
		panic(err)
	}

	ts.SetMouseTrackingNormal()
	go func() { ts.MsgCh <- t.MSG_REDRAW{} }()

	for !quit {
		view(ts)
		update(ts)
	}

	// NOTE: make these not needed?
	ts.ResetMouseTrackingNormal()
	ts.Destroy()
}
