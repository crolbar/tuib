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
				t.Min(10),
				t.Percentage(20),
				t.Absorber(0),
				t.Length(40, Frame2),
				t.Absorber(0),
			)[1].Split(t.Vertical,
				t.Absorber(0),
				t.Length(20, Frame1),
				t.Absorber(0),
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

			f2.Border(t.ColorGreen)
			f2.Text(
				[]t.Line{
					t.NewLine("A TUI (Terminal User Interface) is a text-based graphical interface that allows users to interact with applications directly through a terminal. TUIs are commonly used in command-line tools, system monitoring applications, and development environments."),
					t.JoinLines("This is ", t.L("the").Red().Concat(" new ").Concat(t.L("Line").Green()), " Right?"),
					t.NewLine("It should be centered in the middle of the tui split pane.").ColorBg(t.ColorWhite).ColorFg(t.ColorBlack),
				}, t.HCenter, t.VCenter)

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
