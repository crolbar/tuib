package dbginfo

import (
	"fmt"
	"os"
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
	DumpFrames = false
)

const (
	DBGFrame t.FrameKey = 230
)

var Dump, _ = os.Create("dump.txt")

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
			t.Min(1, DBGFrame),
		)
		dbgFrame = frms[0]
	}

	dbgFrame.Clear()

	root := ts.GetRootFrame()
	dbg := ts.GetDebugData()
	render50, render99 := RenderTime.GetLac()
	write50, write99 := WriteTime.GetLac()
	dbgFrame.Text(fmt.Sprintf(
		"lac: %dus (%d fps), rt: %dus(%dus) wt: %dus(%dus), cols: %d, rows: %d, bytes writen: %d, frames: %d",
		FrameLac.Microseconds(), time.Second/FrameLac,
		render50.Microseconds(), render99.Microseconds(),
		write50.Microseconds(), write99.Microseconds(),
		root.Width, root.Height,
		len(dbg.WBuf),
		len(dbg.FrameTree),
	))
	ts.RebuildLayout()

	WriteTime.Start()
}

func AfterRender(ts t.Tuib) {
	WriteTime.End()
	LastRender = time.Now()
	ts.Write(ansi.CPR)
	ShouldWait = true

	if DumpFrames {
		dbg := ts.GetDebugData()
		Dump.WriteAt(append(ansi.ERASE_DISPLAY, dbg.WBuf...), 0)
	}
}

func OnCPR() {
	RenderTime.End()
	ShouldWait = false
}

func Update(ts t.Tuib, k t.Msg) {
	switch k.(type) {
	case t.MSG_REDRAW:
		time.AfterFunc(time.Second/30, func() {
			ts.SendMsg(t.MSG_REDRAW{})
		})
	case t.MSG_CPR:
		OnCPR()
	}
}
