package tuib

import (
	"fmt"
	"os"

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
			fmt.Fprintf(Log, "\nred: %q(%d)\n", string(buf), len(buf))

			esc = buf[0] == ANSI_ESC && len(buf) > 1
			if esc {
				if k, ok := esc_keys_table[string(buf)]; ok {
					msgCh <- MSG_KEY{Key: k}
				}
			} else {
				for _, b := range buf {
					r := rune(b)
					// single byte printable ascii
					if r >= Key_space && r <= Key_DEL {
						msgCh <- MSG_KEY{Key: r}
					}

					// control chars
					if r >= Key_NUL && r <= Key_US {
						msgCh <- MSG_KEY{Key: r}
					}
				}
			}
		}
	}()

	return oldState
}
