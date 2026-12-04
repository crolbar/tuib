package main

import (
	t "github.com/crolbar/tuib"
	"github.com/crolbar/tuib/in"
)

func main() {
	var (
		quit = false
	)

	const (
		Frame1 t.FrameKey = iota
		Frame2
	)

	ts, err := t.InitTuib(
		func(rt *t.Frame, data ...any) {
			rt.Split(
				t.Horizontal,
				t.NewSplit(50, t.Percantage, Frame1),
				t.NewSplit(50, t.Percantage, Frame2),
			)
		},
	)
	if err != nil {
		panic(err)
	}

	for !quit {
		// view
		{
			var (
				f1 = ts.GetFrame(Frame1)
				f2 = ts.GetFrame(Frame2)
			)

			f1.Text("frame one", t.HCenter, t.VCenter)
			f1.Border()

			conts := f1.GetContents()
			for i := range f1.Width {
				conts[f1.Height/2][i].Ch = '#'
			}

			f2.Text("frame two", t.HCenter, t.VCenter)
			f2.Border(t.ColorGreen)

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
			}
		}
	}

	ts.Destroy()
}
