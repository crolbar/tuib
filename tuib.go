package tuib

import (
	"io"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"unicode/utf8"
	"unsafe"

	"github.com/crolbar/tuib/ansi"
	"github.com/crolbar/tuib/in"

	"golang.org/x/sys/unix"
)

var (
	DefaultInput = os.Stdin

	cursorShown   bool
	cursorLoc     Point
	DefaultOutput = os.Stdout

	DefaultSignals    = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH}
	DefaultSigHandler = func(sigChan chan os.Signal, ts *TuibState) {

		type Point struct {
			x, y uint16
		}
		for {
			switch <-sigChan {
			case syscall.SIGWINCH:
				ts.onResize()

			case syscall.SIGTERM, syscall.SIGINT:
				ts.MsgCh <- MSG_QUIT{}
				return
			}
		}
	}
)

type Tuib interface {
	GetMsgCh() chan Msg
	// recives a msg from the msgCh
	RecvMsg() Msg
	// sends a msg to the msgCh
	SendMsg(Msg)

	ShowCursor()

	HideCursor()
	MoveCursor(x, y uint16)

	// enables mouse button clicks to be send as MSG_MOUSE events
	SetMouseTrackingNormal()
	ResetMouseTrackingNormal()

	// MouseTrackingNormal + mouse drag (mouse motion after button press)
	SetMouseTrackingButton()
	ResetMouseTrackingButton()

	// MouseTrackingNormal + all mouse motion
	SetMouseTrackingAny()
	ResetMouseTrackingAny()

	// call when exiting the tui to stop alt screen & raw mode
	Destroy()

	// start tracking debug data, fetch it with `GetDebugData()`
	TrackDebugData()
	GetDebugData() *DebugData

	// returns the root frame
	GetRootFrame() *Frame
	// call after you are done with the root frame you got from `GetFrame()`
	// ONLY call this when not calling Render afterwards, as Render also frees
	FreeRootFrameNoRender()

	// get a frame from the frameMap using an id given to the split,
	// or set from the above method
	GetFrame(k FrameKey) *Frame
	// same as GetFrame() but could return nil if resize event hit
	GetFrameNoLock(k FrameKey) *Frame
	// set a key `k` for the frame `f`, to be used in GetFrame()
	SetFrameKey(k FrameKey, f *Frame)

	/*
		Sets a function that would run on terminal resize (`SIGWINCH`).

		Used to build the tree of frames growing from the root frame.

		TODO: example
	*/
	SetGenLayoutF(func(rootFrame *Frame, data ...any), ...any)

	// Manually trigger, regenereration of all frames. This has the
	// functionallity of resizing the terminal as it runs the given GenLayout function.
	RegenLayout() error

	// write bytes to `Out`
	Write(buf []byte)
	WriteS(str string)

	// write the root frame to out
	Render()
}

type DebugData struct {
	RBuf []byte // input read buffer
	WBuf []byte // output write buffer (what we Render() on screen)
}

type TuibState struct {
	MsgCh          chan Msg
	rootFrame      *Frame
	lastFrameConts []Line

	frameLock             *sync.Mutex
	frameRenderLocked     bool // lock is locked for rendering
	frameRenderLockIgnore bool // ignore the render locking at all

	genLayoutF     func(rootFrame *Frame, data ...any)
	genLayoutFData any

	nextFrameKey FrameKey

	frameMap map[FrameKey]*Frame

	Out           io.Writer
	OutFd         uintptr
	In            io.Reader
	InFd          uintptr
	initTermState *unix.Termios

	cursorShown bool
	cursorPoint Point

	doDBG   bool
	dbgData *DebugData
}

type Point struct {
	x, y uint16
}

type FrameKey int

type Msg any

type (
	MSG_ERR    struct{ err error }
	MSG_QUIT   struct{}
	MSG_REDRAW struct{}
	MSG_DBG    struct{} // dbgData was updated
	MSG_RESIZE struct {
		Col uint16
		Row uint16
	}
	MSG_KEY struct {
		Key rune
		Mod Mod // bitmask of `Mod`
	}
	MSG_CPR struct { // cursor position report
		Col uint16
		Row uint16
	}
	MSG_MOUSE struct {
		X, Y uint16
		Key  in.MouseKey
		Mod  Mod
	}
)

type winsize struct {
	ws_row    uint16
	ws_col    uint16
	ws_xpixel uint16
	ws_ypixel uint16
}

func getDimentions(fd int) (uint16, uint16, error) {
	ws := winsize{}
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)))
	if err != 0 {
		return 0, 0, err
	}
	return ws.ws_col, ws.ws_row, nil
}

func InitTuib(genLayout func(rootFrame *Frame, data ...any)) (Tuib, error) {
	ts := &TuibState{}
	ts.MsgCh = make(chan Msg, 1) // the initial onResize sends a msg
	ts.frameMap = make(map[FrameKey]*Frame)
	ts.nextFrameKey = -1
	ts.genLayoutF = genLayout
	ts.frameLock = &sync.Mutex{}
	ts.frameRenderLocked = false
	ts.frameRenderLockIgnore = false

	ts.cursorShown = false

	ts.doDBG = false
	ts.dbgData = &DebugData{}

	ts.Out = DefaultOutput
	ts.OutFd = DefaultOutput.Fd()
	ts.In = DefaultInput
	ts.InFd = DefaultInput.Fd()

	ts.Out.Write(ansi.CURSOR_HIDE)
	ts.Out.Write(ansi.ALT_SCREEN_SET)
	ts.Out.Write(ansi.ERASE_DISPLAY)

	err := ts.onResize()
	if err != nil {
		return nil, err
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, DefaultSignals...)
	go DefaultSigHandler(sigChan, ts)

	err = ts.initInput()
	if err != nil {
		return nil, err
	}

	return ts, nil
}

func (ts *TuibState) onResize() error {
	ts.frameLock.Lock()
	ts.frameRenderLockIgnore = true

	if err := ts.RegenLayout(); err != nil {
		return err
	}

	ts.frameRenderLockIgnore = false
	ts.frameLock.Unlock()

	ts.Out.Write(ansi.ERASE_DISPLAY)
	return nil
}

func (ts *TuibState) RegenLayout() error {
	col, row, err := getDimentions(int(ts.OutFd))
	if err != nil {
		return err
	}
	if col <= 3 || row <= 3 {
		return nil
	}

	ts.MsgCh <- MSG_RESIZE{col, row}
	ts.rootFrame = initRootFrame(col, row, ts)
	ts.lastFrameConts = []Line{}

	ts.nextFrameKey = -1
	clear(ts.frameMap)
	ts.genLayoutF(ts.rootFrame)
	ts.Out.Write(ansi.ERASE_DISPLAY)

	return nil
}

func (ts TuibState) SetGenLayoutF(f func(rootFrame *Frame, data ...any), data ...any) {
	ts.genLayoutF = f
	if len(data) > 0 {
		ts.genLayoutFData = data[0]
	}
}

func (ts TuibState) GetDebugData() *DebugData {
	return ts.dbgData
}
func (ts *TuibState) TrackDebugData() {
	ts.doDBG = true
}

func (ts *TuibState) ShowCursor() {
	ts.cursorShown = true
}
func (ts *TuibState) HideCursor() {
	ts.cursorShown = false
}
func (ts *TuibState) MoveCursor(x, y uint16) {
	ts.cursorShown = true
	ts.cursorPoint.x = max(x, 1)
	ts.cursorPoint.y = max(y, 1)
}

func (ts TuibState) SetMouseTrackingNormal() {
	ts.Out.Write(ansi.MOUSE_NORMAL_SET)
}
func (ts TuibState) ResetMouseTrackingNormal() {
	ts.Out.Write(ansi.MOUSE_NORMAL_RESET)
}
func (ts TuibState) SetMouseTrackingButton() {
	ts.Out.Write(ansi.MOUSE_BUTTON_SET)
}
func (ts TuibState) ResetMouseTrackingButton() {
	ts.Out.Write(ansi.MOUSE_BUTTON_RESET)
}
func (ts TuibState) SetMouseTrackingAny() {
	ts.Out.Write(ansi.MOUSE_ANY_SET)
}
func (ts TuibState) ResetMouseTrackingAny() {
	ts.Out.Write(ansi.MOUSE_ANY_RESET)
}

func (ts TuibState) Write(buf []byte) {
	ts.Out.Write(buf)
}
func (ts TuibState) WriteS(str string) {
	ts.Out.Write([]byte(str))
}

func (ts TuibState) Destroy() {
	ts.Out.Write(ansi.ALT_SCREEN_RESET)
	ts.Out.Write(ansi.CURSOR_SHOW)
	ts.restoreTerm()
}

// TODO: remove this dontIgnore shit
func (ts *TuibState) renderLockFrames(dontIgnore ...bool) {
	if ts.frameRenderLockIgnore && len(dontIgnore) == 0 {
		return
	}

	if ts.frameRenderLocked {
		return
	}

	ts.frameLock.Lock()
	ts.frameRenderLocked = true
}
func (ts *TuibState) renderUnlockFrames() {
	if ts.frameRenderLockIgnore {
		return
	}
	ts.frameLock.Unlock()
	ts.frameRenderLocked = false
}

func (ts *TuibState) GetRootFrame() *Frame {
	ts.renderLockFrames(true)
	return ts.rootFrame
}
func (ts *TuibState) FreeRootFrameNoRender() {
	ts.renderUnlockFrames()
}

func (ts *TuibState) GetFrame(k FrameKey) *Frame {
	ts.renderLockFrames(true)
	return ts.frameMap[k]
}

func (ts TuibState) GetFrameNoLock(k FrameKey) *Frame {
	return ts.frameMap[k]
}

func (ts *TuibState) SetFrameKey(k FrameKey, f *Frame) {
	ts.frameMap[k] = f
}

func (ts TuibState) GetMsgCh() chan Msg {
	return ts.MsgCh
}
func (ts TuibState) RecvMsg() Msg {
	return <-ts.MsgCh
}
func (ts TuibState) SendMsg(m Msg) {
	ts.MsgCh <- m
}

func _BFSFrames(list []*Frame, queue []*Frame) []*Frame {
	if len(queue) == 0 {
		return list
	}

	frame := queue[0]
	queue = queue[1:]

	for _, f := range frame.Children {
		queue = append(queue, f)
	}

	return append(_BFSFrames(list, queue), frame)
}

/*
TODO:

optimizations:
  - vertical border colors
*/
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
