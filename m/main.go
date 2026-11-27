package main

import (
	"fmt"
	"time"
	t "tuib"
)

var (
	n          time.Time
	quit       = false
	renderTime = time.Second
	lastRender = time.Now()
)

func view(ts t.TuibState) {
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
	// 	f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	// }

	for i, f := range fr2 {
		f.Border()
		f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	}
	for i, f := range fr3 {
		f.Border()
		f.Text(fmt.Sprintf("frame: %d", i), t.VCenter, t.HCenter)
	}

	// fr[2].Text(fmt.Sprintf(
	// 	"frame lac: %dus (%d fps), render time: %dus, cols: %d, rows: %d, dbg: %q %q",
	// 	frameLac.Microseconds(),
	// 	time.Second/frameLac,
	// 	renderTime.Microseconds(),
	// 	f.Width, f.Height,
	// 	fr,
	// 	fr2,
	// ))

	fr[2].Text(fmt.Sprintf(
		"frame lac: %dus (%d fps)",
		frameLac.Microseconds(),
		time.Second/frameLac,
	), t.HCenter, t.VCenter)

	n = time.Now()

	ts.Render()

	renderTime = time.Since(n)
	lastRender = time.Now()

}

func update(ts t.TuibState) {
	switch <-ts.MsgCh {
	case t.MSG_QUIT:
		quit = true
	case t.MSG_REDRAW:
		time.AfterFunc(time.Millisecond*8*8, func() {
			ts.MsgCh <- t.MSG_REDRAW
		})
	}
}

func main() {
	ts := t.InitTuib()
	ts.MsgCh <- t.MSG_REDRAW

	for !quit {
		view(ts)
		update(ts)
	}

	ts.Destroy()
}
