package tuib

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

var (
	DefaultInput *os.File = os.Stdin
)

const InputReaderBufferSize = 256

// func openTTY() (inTty, outTty *os.File, err error) {
// 	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
// 	if err != nil {
// 		return nil, nil, err //nolint:wrapcheck
// 	}
// 	return f, f, nil
// }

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

func restoreTerm(state *unix.Termios) {
	unix.IoctlSetTermios(int(DefaultInput.Fd()), unix.TCSETS, state)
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

				key MouseKey = MouseNone
				mod Mod      = 0
			)

			switch other {
			// wheel up/down
			case 64:
				switch primary {
				case 1:
					key = MouseWheelDown
				case 0:
					key = MouseWheelDown
				}
			// back/forward buttons
			case 128:
				switch primary {
				case 1:
					key = MouseForward
				case 0:
					key = MouseBackward
				}

			default:
				switch primary {
				case 0:
					key = MouseLeft
				case 1:
					key = MouseMiddle
				case 2:
					key = MouseRight
				case 3:
					key = MouseRelease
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
			key.Key = Key_home
		case "2":
			key.Key = Key_insert
		case "3":
			key.Key = Key_delete
		case "4":
			key.Key = Key_end
		case "5":
			key.Key = Key_pgup
		case "6":
			key.Key = Key_pgdown

		case "15":
			key.Key = Key_F5
		case "17":
			key.Key = Key_F6
		case "18":
			key.Key = Key_F7
		case "19":
			key.Key = Key_F8
		case "20":
			key.Key = Key_F9
		case "21":
			key.Key = Key_F10
		case "23":
			key.Key = Key_F11
		case "24":
			key.Key = Key_F12
		}

	case 'A':
		key.Key = Key_up
	case 'B':
		key.Key = Key_down
	case 'C':
		key.Key = Key_right
	case 'D':
		key.Key = Key_left
	case 'E':
		key.Key = Key_begin
	case 'F':
		key.Key = Key_end
	case 'H':
		key.Key = Key_home

	case 'P':
		key.Key = Key_F1
	case 'Q':
		key.Key = Key_F2
	case 'R':
		key.Key = Key_F3
	case 'S':
		key.Key = Key_F4

	default:
		return nil
	}

	if key.Key != 0 {
		return &key
	}
	return nil
}

func initInput(msgCh chan Msg) *unix.Termios {
	oldState, err := makeRaw(int(os.Stdin.Fd()))
	// TODO
	if err != nil {
		panic(err)
	}

	var (
		readCh = make(chan []byte)
	)

	// reader
	go func() {
		for {
			var buf [InputReaderBufferSize]byte
			n, err := DefaultInput.Read(buf[:])
			// TODO
			if err != nil {
				panic("read err" + err.Error())
			}
			readCh <- buf[:n]
		}
	}()

	// parser
	go func() {
		var (
			esc = false
		)
		for {
			buf := <-readCh

			fmt.Fprintf(Log, "\nred: %q %v(%d)\n", string(buf), buf, len(buf))

			// TODO: handle multiple esc sequences in one buf
			esc = buf[0] == ANSI_ESC && len(buf) > 1
			if esc {
				if k, ok := esc_keys_table[string(buf)]; ok {
					msgCh <- k
					continue
				}

				switch buf[1] {
				case 'O': // SS3
				case 'P': // DCS
				case '[': // CSI
					ev := parseCSI(buf)
					switch e := ev.(type) {
					case *MSG_KEY:
						msgCh <- *e
					case *MSG_MOUSE:
						msgCh <- *e
					}
				case ']': // OSC
				case '_': // APC
				case '^': // PM
				case 'X': // SOS

				// alt + key
				default:
					if len(buf) == 2 {
						msgCh <- MSG_KEY{Key: rune(buf[1]), Mod: ModAlt}
					}
				}
			} else {
				for _, b := range buf {
					r := rune(b)
					switch {
					// single byte printable ascii
					case r >= Key_space && r <= Key_tilde:
						fallthrough
					// control chars
					case (r >= Key_NUL && r <= Key_US) || r == Key_DEL:
						msgCh <- MSG_KEY{Key: r}
					}
				}
			}
		}
	}()

	return oldState
}
