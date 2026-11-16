package main

import (
	"fmt"
	"time"
	"tuib"
)

var (
	n          time.Time
	quit       = false
	renderTime = time.Second
	lastRender = time.Now()
)

func view(ts tuib.TuibState) {
	f := ts.GetFrame()
	f.Children = make([]*tuib.Frame, 0)

	frameLac := time.Since(lastRender)

	fr := f.Split(
		tuib.Vertical,
		tuib.NewSplit(20, tuib.Percantage),
		tuib.NewSplit(60, tuib.Percantage),
		tuib.NewSplit(20, tuib.Percantage),
	)

	fr2 := fr[0].Split(
		tuib.Horizontal,
		tuib.NewSplit(20, tuib.Percantage),
		tuib.NewSplit(30, tuib.Percantage),
		tuib.NewSplit(30, tuib.Percantage),
		tuib.NewSplit(20, tuib.Percantage),
	)

	fr3 := fr[1].Split(
		tuib.Horizontal,
		tuib.NewSplit(70, tuib.Percantage),
		tuib.NewSplit(30, tuib.Percantage),
	)

	f.Clear()

	for i, f := range fr {
		// f.Border()
		f.Write(fmt.Sprintf("frame: %d", i))
	}
	for i, f := range fr2 {
		f.Border()
		f.Write(fmt.Sprintf("frame: %d", i))
	}
	for i, f := range fr3 {
		f.Border()
		f.Write(fmt.Sprintf("frame: %d", i))
	}
	fr[2].Write(fmt.Sprintf(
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

func update(ts tuib.TuibState) {
	switch <-ts.MsgCh {
	case tuib.MSG_QUIT:
		quit = true
	case tuib.MSG_REDRAW:
		time.AfterFunc(time.Millisecond*8, func() {
			ts.MsgCh <- tuib.MSG_REDRAW
		})
	}
}

func main() {
	ts := tuib.InitTuib()
	ts.MsgCh <- tuib.MSG_REDRAW

	for !quit {
		view(ts)
		update(ts)
	}

	ts.Destroy()
}
