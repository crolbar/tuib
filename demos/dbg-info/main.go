package dbginfo

import (
	"fmt"
	"time"

	t "github.com/crolbar/tuib"
	"github.com/crolbar/tuib/ansi"
	"github.com/crolbar/tuib/demos/bench"
)

var (
	ShouldWait = false
	RenderTime = bench.Bench{}
	WriteTime  = bench.Bench{}
	LastRender = time.Now()
	FrameLac   = time.Millisecond
)

const (
	DBGFrame t.FrameKey = 230
)

// before starting to render things into frames
func BeforeView(ts t.Tuib) bool {
	FrameLac = time.Since(LastRender)
	if FrameLac.Milliseconds() < 8 {
		return false
	}
	RenderTime.Start()

	ts.TrackDebugData()
	return true
}

// before calling of the Render() func
func BeforeRender(ts t.Tuib) {
	var dbgFrame *t.Frame

	if dbgFrame = ts.GetFrame(DBGFrame); dbgFrame == nil {
		rf := ts.GetRootFrame()
		frms := rf.Split(t.Vertical,
			t.NewSplit(20, t.Percantage, DBGFrame),
			t.NewSplit(80, t.Percantage),
		)
		dbgFrame = frms[0]
	}

	dbgFrame.Clear()

	root := ts.GetRootFrame()
	dbg := ts.GetDebugData()
	render50, render99 := RenderTime.GetLac()
	write50, write99 := WriteTime.GetLac()
	dbgFrame.Text(fmt.Sprintf(
		"lac: %dus (%d fps), rt: %dus(%dus) wt: %dus(%dus), cols: %d, rows: %d, bytes writen: %d",
		FrameLac.Microseconds(), time.Second/FrameLac,
		render50.Microseconds(), render99.Microseconds(),
		write50.Microseconds(), write99.Microseconds(),
		root.Width, root.Height,
		len(dbg.WBuf),
	))
	ts.RebuildLayout()

	WriteTime.Start()
}

func AfterRender(ts t.Tuib) {
	WriteTime.End()
	LastRender = time.Now()
	ts.Write(ansi.CPR)
	ShouldWait = true
}

func OnCPR() {
	RenderTime.End()
	ShouldWait = false
}
