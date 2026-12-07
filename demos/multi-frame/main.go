package main

import (
	"fmt"
	"os"

	t "github.com/crolbar/tuib"
	dbginfo "github.com/crolbar/tuib/demos/dbg-info"
	"github.com/crolbar/tuib/in"
)

var Log, _ = os.Create("log.txt")

func main() {
	var (
		quit = false
	)

	const (
		KEYNONE = 234
	)

	ts, err := t.InitTuib(
		func(rt *t.Frame, data ...any) {
			fi := rt.Split(t.Vertical,
				t.Length(1),
				t.Percentage(20, KEYNONE),
				t.Percentage(50, KEYNONE),
				t.Percentage(30, KEYNONE),
			)

			fi[1].Split(t.Horizontal,
				t.Max(10),
				t.Absorber(0),
				t.Min(20),
				t.Absorber(0),
			)

			se := fi[2].Split(t.Vertical,
				t.Max(2, KEYNONE),
				t.Min(10, KEYNONE),
				t.Absorber(0, KEYNONE),
				t.Length(5, KEYNONE),
				t.Length(5, KEYNONE),
				t.Max(2, KEYNONE),
			)

			se[1].Split(t.Horizontal,
				t.Percentage(150),
				t.Percentage(50),
				t.Min(10),
			)

			se[3].Split(t.Horizontal,
				t.Length(60),
				t.Length(50),
				t.Length(50),
				t.Length(30),
				t.Length(30),
				t.Length(20),
				t.Length(20),
				t.Length(10),
			)
			se[4].Split(t.Horizontal,
				t.Percentage(40),
				t.Absorber(1),
				t.Max(20),
				t.Length(20),
				t.Absorber(1),
				t.Min(20),
			)

			fi[3].Split(t.Vertical,
				t.Absorber(0),
				t.Percentage(50, KEYNONE),
				t.Absorber(0),
			)[1].Split(t.Horizontal,
				t.Absorber(0),
				t.Min(30),
				t.Absorber(0),
				t.Length(30),
				t.Absorber(0),
				t.Percentage(15),
				t.Absorber(0),
			)

			_ = fi
		},
	)
	if err != nil {
		panic(err)
	}

	ts.TrackDebugData()
	t.DefaultBorder = t.FillBorder

	go ts.SendMsg(t.MSG_REDRAW{})

	for !quit || dbginfo.ShouldWait {
		// view
		if dbginfo.BeforeView(ts) {

			for i := t.FrameKey(-2); i >= -255; i-- {
				f := ts.GetFrame(i)
				if f == nil {
					break
				}
				f.Text(fmt.Sprintf("%s", f.SplitData.String()), t.HCenter, t.VCenter)
				f.SetBackgroundColor(t.ColorGBbg0)
				f.Border(t.ColorGBbg0)
			}

			dbginfo.BeforeRender(ts)
			ts.Render()
			dbginfo.AfterRender(ts)
		}

		// update
		{
			switch v := ts.RecvMsg().(type) {
			case t.MSG_QUIT:
				quit = true
			case t.MSG_KEY:
				switch v.Key {
				case in.Key_space:
					dbg := ts.GetDebugData()
					fmt.Fprintf(Log, "\nl: %v\n", dbg.FrameTree)
				case 'q', in.Key_ETX:
					quit = true
				}
			default:
				dbginfo.Update(ts, v)
			}
		}
	}

	ts.Destroy()
}
