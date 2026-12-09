package tuib

import (
	"slices"
	"unicode/utf8"

	"github.com/crolbar/tuib/ansi"
)

func (ts *TuibState) Render() {

	var b []byte = make([]byte, 0)

	if ts.cursorShown {
		b = append(b, ansi.CURSOR_HIDE...)
	}

	rf := ts.rootFrame
	for i := range rf.Height {
		/*
			currently we update cursor on:
				- line change
				- cell had no char

			set initialy on true, we are on the next line
		*/
		should_update_cursor := true
		should_reset_attrs := false

		// line := cont..

		for j := range rf.Width {
			cell := rf.contents[i][j]

			if cell.Ch == 0 {
				if len(ts.lastFrameConts) > 0 &&
					ts.lastFrameConts[i][j].Ch != 0 {
					b = append(b, ansi.CUP(
						rf.Row+1+i,
						rf.Column+1+j,
					)...)
					b = append(b, ' ')
					continue
				}

				should_update_cursor = true
				continue
			}

			if should_update_cursor {
				b = append(b, ansi.CUP(
					rf.Row+1+i,
					rf.Column+1+j,
				)...)
				should_update_cursor = false
			}

			if cell.Fg != ColorTransparent {
				b = append(b, ansi.FG_RGB(cell.Fg.R, cell.Fg.G, cell.Fg.B)...)
				should_reset_attrs = true
			}
			if cell.Bg != ColorTransparent {
				b = append(b, ansi.BG_RGB(cell.Bg.R, cell.Bg.G, cell.Bg.B)...)
				should_reset_attrs = true
			}

			b = utf8.AppendRune(b, cell.Ch)

			if should_reset_attrs {
				b = append(b, ansi.SGR_RESET...)
				should_reset_attrs = false
			}
		}
	}
	ts.lastFrameConts = make([]Line, len(rf.contents))
	for i := range len(rf.contents) {
		ts.lastFrameConts[i] = slices.Clone(rf.contents[i])
	}

	if ts.cursorShown {
		b = append(b, ansi.CUP(ts.cursorPoint.y, ts.cursorPoint.x)...)
		b = append(b, ansi.CURSOR_SHOW...)
	}

	if ts.doDBG {
		ts.dbgData.WBuf = b
	}

	ts.renderUnlockFrames()
	ts.Out.Write(b)
}
