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

	frameLac := time.Since(lastRender)

	f.Clear()

	f.Write(fmt.Sprintf(
		"frame lac: %dus (%d fps), render time: %dus",
		frameLac.Microseconds(),
		time.Second/frameLac,
		renderTime.Microseconds(),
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
