package main

import (
	"math"
	"time"

	t "github.com/crolbar/tuib"
	"github.com/crolbar/tuib/ansi"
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

	for !quit {
		// view
		{
			var (
				rf = ts.GetRootFrame()

				rectW = uint16(float32(rf.Width) * 0.3)
				rectH = uint16(float32(rf.Height) * 0.2)

				rad = float64(rf.Width) * 0.1

				cx = (rf.Width / 2)
				cy = (rf.Height / 2)

				set = func(c *t.Cell) {
					c.Ch = ' '
					c.Bg = t.ColorRed
				}
			)

			cx += uint16(rad * math.Cos(deg) * 2)
			cy += uint16(rad * math.Sin(deg))
			deg += 0.07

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

			ts.Render()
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
			case t.MSG_REDRAW:
				time.AfterFunc(time.Second/30, func() {
					ts.SendMsg(t.MSG_REDRAW{})
				})
			}
		}
	}

	ts.Destroy()
}
