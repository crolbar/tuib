package tuib

import (
	"os"
	"slices"
	"unicode/utf8"

	"github.com/crolbar/tuib/ansi"
)

const WBSIZE = 32768

type writeBuffer struct {
	idx int
	buf *[WBSIZE]byte
	f   *os.File
	ts  *TuibState
}

//go:noinline
func (wb *writeBuffer) flush(src ...[]byte) {
	wb.f.Write(wb.buf[:wb.idx])
	if wb.ts.doDBG {
		wb.ts.dbgData.WBuf = append(wb.ts.dbgData.WBuf, slices.Clone(wb.buf[:wb.idx])...)
	}
	wb.idx = 0
	if len(src) > 0 {
		wb.append(src[0])
	}
}

func (wb *writeBuffer) append(src []byte) {
	if wb.idx+len(src) >= WBSIZE {
		wb.flush(src)
	} else {
		wb.idx += copy(wb.buf[wb.idx:], src)
	}
}

func (ts *TuibState) Render() {
	if ts.cursorShown {
		ts.wb.append(ansi.CURSOR_HIDE)
	}
	if ts.doDBG {
		ts.dbgData.WBuf = []byte{}
	}

	runeBuf := [24]byte{}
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
					ts.wb.append(ansi.CUP(
						rf.Row+1+i,
						rf.Column+1+j,
					))
					ts.wb.append([]byte{' '})
					continue
				}

				should_update_cursor = true
				continue
			}

			if should_update_cursor {
				ts.wb.append(ansi.CUP(
					rf.Row+1+i,
					rf.Column+1+j,
				))
				should_update_cursor = false
			}

			if cell.Fg != ColorTransparent {
				ts.wb.append(ansi.FG_RGB(cell.Fg.R, cell.Fg.G, cell.Fg.B))
				should_reset_attrs = true
			}
			if cell.Bg != ColorTransparent {
				ts.wb.append(ansi.BG_RGB(cell.Bg.R, cell.Bg.G, cell.Bg.B))
				should_reset_attrs = true
			}

			n := utf8.EncodeRune(runeBuf[:], cell.Ch)
			ts.wb.append(runeBuf[:n])

			if should_reset_attrs {
				ts.wb.append(ansi.SGR_RESET)
				should_reset_attrs = false
			}
		}
	}

	ts.lastFrameConts = make([]Line, len(rf.contents))
	for i := range len(rf.contents) {
		ts.lastFrameConts[i] = slices.Clone(rf.contents[i])
	}

	if ts.cursorShown {
		ts.wb.append(ansi.CUP(ts.cursorPoint.y, ts.cursorPoint.x))
		ts.wb.append(ansi.CURSOR_SHOW)
	}

	ts.renderUnlockFrames()
	ts.wb.flush()
}
