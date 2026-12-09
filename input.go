package tuib

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/crolbar/tuib/ansi"
	"github.com/crolbar/tuib/in"

	"golang.org/x/sys/unix"
)

const _InputReaderBufferSize = 256

type Mod uint8

const (
	ModShift Mod = 0x01
	ModCtrl  Mod = 0x02
	ModAlt   Mod = 0x04
)

var esc_keys_table = map[string]MSG_KEY{
	"\x1bOP": {Key: in.Key_F1},
	"\x1bOQ": {Key: in.Key_F2},
	"\x1bOR": {Key: in.Key_F3},
	"\x1bOS": {Key: in.Key_F4},
}

func GetKeyName(key rune) string {
	return in.Keys_rev_table[key]
}

func GetModName(mods Mod) string {
	var s string
	if mods&ModAlt > 0 {
		s += "alt"
	}
	if mods&ModShift > 0 {
		if len(s) > 0 {
			s += "+"
		}
		s += "shift"
	}
	if mods&ModCtrl > 0 {
		if len(s) > 0 {
			s += "+"
		}
		s += "ctrl"
	}
	return s
}

func GetKeyPretty(key MSG_KEY) string {
	name := GetKeyName(key.Key)
	mods := GetModName(key.Mod)
	if len(mods) > 0 {
		mods += "+"
	}
	return fmt.Sprintf("%s%q 0x%x(%s)", mods, key.Key, key.Key, name)
}

func (k MSG_KEY) String() string {
	return GetKeyPretty(k)
}

func (m MSG_MOUSE) String() string {
	mods := GetModName(m.Mod)
	if len(mods) > 0 {
		mods += "+"
	}
	name := ""
	switch m.Key {
	case in.MouseLeft:
		name = "MouseLeft"
	case in.MouseMiddle:
		name = "MouseMiddle"
	case in.MouseRight:
		name = "MouseRight"
	case in.MouseRelease:
		name = "MouseRelease"
	case in.MouseWheelUp:
		name = "MouseWheelUp"
	case in.MouseWheelDown:
		name = "MouseWheelDown"
	case in.MouseBackward:
		name = "MouseBackward"
	case in.MouseForward:
		name = "MouseForward"
	case in.MouseNone:
		name = "MouseNone"
	}

	return fmt.Sprintf("%s%s - %d,%d", mods, name, m.X, m.Y)
}

func makeRaw(fd int) (*unix.Termios, error) {
	termios, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return nil, err
	}

	oldState := *termios

	termios.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	termios.Oflag &^= unix.OPOST
	termios.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	termios.Cflag &^= unix.CSIZE | unix.PARENB
	termios.Cflag |= unix.CS8
	termios.Cc[unix.VMIN] = 1
	termios.Cc[unix.VTIME] = 0

	if err := unix.IoctlSetTermios(fd, unix.TCSETS, termios); err != nil {
		return nil, err
	}

	return &oldState, nil
}

func parseCSI(buf []byte) Msg {
	var (
		key       MSG_KEY
		finalByte byte
		args      []string

		sb     strings.Builder
		addArg = func() {
			args = append(args, sb.String())
			sb.Reset()
		}
	)

	for i, b := range buf[2:] {
		switch b {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			sb.WriteByte(b)
		case ';':
			addArg()
		case '~', 'A', 'B', 'C', 'D', 'E', 'F', 'H', 'P', 'Q', 'R', 'S':
			if sb.Len() > 0 {
				addArg()
			}
			finalByte = b

		case 'M':
			if i != 0 {
				return nil
			}

			// X10 scheme adds 32 to keep these guys printable
			var (
				cb = buf[3] - 32
				cx = buf[4] - 32
				cy = buf[5] - 32

				primary = cb & (1 + 2)
				mods    = cb & (4 + 8 + 16)
				other   = cb & (64 + 128)

				key in.MouseKey = in.MouseNone
				mod Mod         = 0
			)

			switch other {
			// wheel up/down
			case 64:
				switch primary {
				case 1:
					key = in.MouseWheelDown
				case 0:
					key = in.MouseWheelDown
				}
			// back/forward buttons
			case 128:
				switch primary {
				case 1:
					key = in.MouseForward
				case 0:
					key = in.MouseBackward
				}

			default:
				switch primary {
				case 0:
					key = in.MouseLeft
				case 1:
					key = in.MouseMiddle
				case 2:
					key = in.MouseRight
				case 3:
					key = in.MouseRelease
				}
			}

			if mods&4 > 0 {
				mod |= ModShift
			}
			if mods&8 > 0 {
				mod |= ModAlt
			}
			if mods&16 > 0 {
				mod |= ModCtrl
			}

			return &MSG_MOUSE{
				X:   uint16(cx),
				Y:   uint16(cy),
				Key: key,
				Mod: mod,
			}

		default:
			return nil
		}
	}

	if len(args) > 1 {
		switch args[1] {
		case "2":
			key.Mod = ModShift
		case "3":
			key.Mod = ModAlt
		case "4":
			key.Mod = ModAlt | ModShift
		case "5":
			key.Mod = ModCtrl
		case "6":
			key.Mod = ModCtrl | ModShift
		case "7":
			key.Mod = ModCtrl | ModAlt
		case "8":
			key.Mod = ModCtrl | ModAlt | ModShift
		}
	}

	switch finalByte {
	case '~':
		switch args[0] {
		case "1":
			key.Key = in.Key_home
		case "2":
			key.Key = in.Key_insert
		case "3":
			key.Key = in.Key_delete
		case "4":
			key.Key = in.Key_end
		case "5":
			key.Key = in.Key_pgup
		case "6":
			key.Key = in.Key_pgdown

		case "15":
			key.Key = in.Key_F5
		case "17":
			key.Key = in.Key_F6
		case "18":
			key.Key = in.Key_F7
		case "19":
			key.Key = in.Key_F8
		case "20":
			key.Key = in.Key_F9
		case "21":
			key.Key = in.Key_F10
		case "23":
			key.Key = in.Key_F11
		case "24":
			key.Key = in.Key_F12
		}

	case 'A':
		key.Key = in.Key_up
	case 'B':
		key.Key = in.Key_down
	case 'C':
		key.Key = in.Key_right
	case 'D':
		key.Key = in.Key_left
	case 'E':
		key.Key = in.Key_begin
	case 'F':
		key.Key = in.Key_end
	case 'H':
		key.Key = in.Key_home

	case 'P':
		key.Key = in.Key_F1
	case 'Q':
		key.Key = in.Key_F2
	case 'R':
		if len(args) == 2 {
			c, _ := strconv.Atoi(args[0])
			r, _ := strconv.Atoi(args[1])
			return &MSG_CPR{Col: uint16(c), Row: uint16(r)}
		} else if args[0] == "O" {
			key.Key = in.Key_F3
		}
	case 'S':
		key.Key = in.Key_F4

	default:
		return nil
	}

	if key.Key != 0 {
		return &key
	}
	return nil
}

func (ts *TuibState) inputReader(r io.Reader, readCh chan []byte) {
	for {
		var buf [_InputReaderBufferSize]byte
		n, err := r.Read(buf[:])
		if err != nil {
			ts.MsgCh <- MSG_ERR{err}
		}
		readCh <- buf[:n]
	}
}

func (ts *TuibState) inputParser(readCh chan []byte) {
	var (
		esc = false
	)
	for buf := range readCh {
		if ts.doDBG {
			ts.dbgData.RBuf = buf
			ts.MsgCh <- MSG_DBG{}
		}

		// TODO: handle multiple esc sequences in one buf
		esc = buf[0] == ansi.ESC && len(buf) > 1
		if esc {
			if k, ok := esc_keys_table[string(buf)]; ok {
				ts.MsgCh <- k
				continue
			}

			switch buf[1] {
			case 'O': // SS3
			case 'P': // DCS
			case '[': // CSI
				ev := parseCSI(buf)
				switch e := ev.(type) {
				case *MSG_KEY:
					ts.MsgCh <- *e
				case *MSG_CPR:
					ts.MsgCh <- *e
				case *MSG_MOUSE:
					ts.MsgCh <- *e
				}
			case ']': // OSC
			case '_': // APC
			case '^': // PM
			case 'X': // SOS

			// alt + key
			default:
				if len(buf) == 2 {
					ts.MsgCh <- MSG_KEY{Key: rune(buf[1]), Mod: ModAlt}
				}
			}
		} else {
			for _, b := range buf {
				r := rune(b)
				switch {
				// visible chars
				case r >= in.Key_space && r <= in.Key_tilde:
					fallthrough
				// control chars
				case (r >= in.Key_NUL && r <= in.Key_US) || r == in.Key_DEL:
					ts.MsgCh <- MSG_KEY{Key: r}
				}
			}
		}
	}
}

func (ts *TuibState) initInput() error {
	oldState, err := makeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	ts.initTermState = oldState

	var (
		readCh = make(chan []byte)
	)

	go ts.inputReader(ts.In, readCh)
	go ts.inputParser(readCh)

	return nil
}

func (ts TuibState) restoreTerm() {
	unix.IoctlSetTermios(int(ts.In.Fd()), unix.TCSETS, ts.initTermState)
}
