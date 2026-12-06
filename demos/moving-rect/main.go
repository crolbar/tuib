package main

import (
	"math"
	"time"

	t "github.com/crolbar/tuib"
	"github.com/crolbar/tuib/ansi"
	dbg "github.com/crolbar/tuib/demos/dbg-info"
	"github.com/crolbar/tuib/in"
)

func main() {
	var (
		quit = false
	)

	ts, err := t.InitTuib(
		func(rt *t.Frame, data ...any) {},
	)
	if err != nil {
		panic(err)
	}

	go ts.SendMsg(t.MSG_REDRAW{})
	var (
		deg = 0.0
	)

	for !quit || dbg.ShouldWait {
		// view
		if dbg.BeforeView(ts) {
			step := 360 / float64((time.Second*2)/dbg.FrameLac)

			var (
				rf = ts.GetRootFrame()

				rectW = uint16(float32(rf.Width) * 0.2)
				rectH = uint16(float32(rf.Height) * 0.2)

				rad = float64(rf.Width) * 0.1

				cx = (rf.Width / 2)
				cy = (rf.Height / 2)

				set = func(c *t.Cell) {
					c.Ch = ' '
					c.Bg = t.ColorRed
				}
			)

			cx += uint16(rad * math.Cos(deg*(math.Pi/180)) * 2)
			cy += uint16(rad * math.Sin(deg*(math.Pi/180)))
			deg += step

			ts.Write(ansi.ERASE_DISPLAY)
			rf.Clear()

			cont := rf.GetContents()

			for i := range rectW / 2 {
				set(&cont[cy+rectH/2][cx+i])
				set(&cont[cy+rectH/2][cx-i])
				set(&cont[cy-rectH/2][cx+i])
				set(&cont[cy-rectH/2][cx-i])
			}
			for i := range rectH / 2 {
				set(&cont[cy+i][cx+(rectW-2)/2])
				set(&cont[cy+i][cx+(rectW-2)/2])

				set(&cont[cy+i][cx-(rectW-2)/2])
				set(&cont[cy+i][cx-(rectW-2)/2])

				set(&cont[cy-i][cx+(rectW-2)/2])
				set(&cont[cy-i][cx+(rectW-2)/2])

				set(&cont[cy-i][cx-(rectW-2)/2])
				set(&cont[cy-i][cx-(rectW-2)/2])
			}

			dbg.BeforeRender(ts)
			ts.Render()
			dbg.AfterRender(ts)
		}

		// update
		{
			switch v := ts.RecvMsg().(type) {
			case t.MSG_QUIT:
				quit = true
			case t.MSG_KEY:
				switch v.Key {
				case 'q', in.Key_ETX:
					quit = true
				}
			case t.MSG_CPR:
				dbg.OnCPR()
			case t.MSG_REDRAW:
				time.AfterFunc(time.Second/30, func() {
					ts.SendMsg(t.MSG_REDRAW{})
				})
			}
		}
	}

	ts.Destroy()
}
