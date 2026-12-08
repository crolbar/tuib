package main

import (
	"math"
	"time"

	t "github.com/crolbar/tuib"
	dbginfo "github.com/crolbar/tuib/demos/dbg-info"
	"github.com/crolbar/tuib/in"
)

func HSVtoRGB(h, s, v float64) (uint8, uint8, uint8) {
	var (
		C = v * s // chroma / range
		M = v     // max rgb value
		m = M - C // min rgb value

		hueAngle = math.Floor(h * 360)
		Hprime   = hueAngle / 60 // split into regions

		u = Hprime - math.Floor(Hprime) // unbound pos in uprising slope

		t = v * s * u       // bound / in range, pos in uprising slope
		q = v * s * (1 - u) // pos in descending slope
	)

	var r, g, b float64

	switch math.Floor(Hprime) {
	case 0:
		r, g, b = M, t, m
	case 1:
		r, g, b = q, M, m
	case 2:
		r, g, b = m, M, t
	case 3:
		r, g, b = m, q, M
	case 4:
		r, g, b = t, m, M
	case 5:
		r, g, b = M, m, q
	}

	return uint8(r * 255), uint8(g * 255), uint8(b * 255)
}

func main() {
	var (
		quit = false
	)

	const (
		FrameVERT t.FrameKey = iota
		FrameHORI
	)

	ts, err := t.InitTuib(
		func(rt *t.Frame, data ...any) {
			rt.Split(
				t.Horizontal,
				t.Percentage(50, FrameVERT),
				t.Percentage(50, FrameHORI),
			)
		},
	)
	if err != nil {
		panic(err)
	}

	go ts.SendMsg(t.MSG_REDRAW{})

	hueSeed := 0

	for !quit || dbginfo.ShouldWait {
		if time.Now().UnixMilli()%2 == 0 {
			hueSeed += 1
		}
		// view
		if dbginfo.BeforeView(ts) {
			var (
				f1 = ts.GetFrame(FrameVERT)
				f2 = ts.GetFrame(FrameHORI)
			)

			f1Cont := f1.GetContents()
			hue := float64(hueSeed % 360)
			for j := range f1.Width {
				hue += 1
				hue = math.Mod(hue, 360)

				for i := range f1.Height {
					if i == 0 {
						continue
					}
					f1Cont[i][j].Ch = ' '
					r, g, b := HSVtoRGB(hue/360, 1, 1)
					f1Cont[i][j].Bg = t.Color{R: r, G: g, B: b}
				}
			}

			f2Cont := f2.GetContents()
			hue = math.Mod(hue*2, 360)
			for i := range f2.Height {
				if i == 0 {
					continue
				}
				hue += 1
				hue = math.Mod(hue, 360)
				for j := range f2.Width {
					f2Cont[i][j].Ch = ' '
					r, g, b := HSVtoRGB(hue/360, 1, 1)
					f2Cont[i][j].Bg = t.Color{R: r, G: g, B: b}
				}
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
