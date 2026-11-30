package tuib

import (
	"os"

	"golang.org/x/sys/unix"
)

var DefaultInput *os.File = os.Stdin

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
	if err != nil {
		panic(err)
	}

	go func() {
		for {
			var buf []byte = make([]byte, 16)
			n, err := DefaultInput.Read(buf)
			if err != nil {
				panic("read err" + err.Error())
			}
			buf = buf[:n]

			// fmt.Fprintf(Log, "red: \n", string(buf))
			if n == 1 {
				msgCh <- MSG_KEY{Key: rune(buf[0])}
			}
		}
	}()

	return oldState
}
