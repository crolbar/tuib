package ansi

import "strconv"

const ()

var (
	ESC                byte = '\x1b'
	CSI                     = []byte{'\x1b', '['}
	CPR                     = append(CSI, []byte("6n")...)
	SGR_RESET               = append(CSI, []byte("m")...)
	CURSOR_HIDE             = append(CSI, []byte("?25l")...)
	CURSOR_SHOW             = append(CSI, []byte("?25h")...)
	ERASE_DISPLAY           = append(CSI, []byte("2J")...)
	EL_START                = append(CSI, []byte("0K")...)
	EL_END                  = append(CSI, []byte("1K")...)
	EL_LINE                 = append(CSI, []byte("2K")...)
	ALT_SCREEN_SET          = append(CSI, []byte("?1049h")...)
	ALT_SCREEN_RESET        = append(CSI, []byte("?1049l")...)
	MOUSE_NORMAL_SET        = append(CSI, []byte("?1000h")...) // only button clicks
	MOUSE_NORMAL_RESET      = append(CSI, []byte("?1000l")...)
	MOUSE_BUTTON_SET        = append(CSI, []byte("?1002h")...) // `normal` + mouse draging (press + mouse motion)
	MOUSE_BUTTON_RESET      = append(CSI, []byte("?1002l")...)
	MOUSE_ANY_SET           = append(CSI, []byte("?1003h")...) // `normal` + all mouse motion
	MOUSE_ANY_RESET         = append(CSI, []byte("?1003l")...)

	// 4-6 bytes
	ECH = func(x uint16) []byte {
		buf := make([]byte, 2, 6)
		copy(buf, CSI)
		buf = strconv.AppendInt(buf, int64(x), 10)
		buf = append(buf, 'X')
		return buf
	}

	// 6-10 bytes
	CUP = func(y, x uint16) []byte {
		buf := make([]byte, 2, 16)
		copy(buf, CSI)
		buf = strconv.AppendInt(buf, int64(y), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(x), 10)
		buf = append(buf, 'H')
		return buf
	}
	FG_RGB = func(r, g, b uint8) []byte {
		buf := make([]byte, 2, 24)
		copy(buf, CSI)
		buf = append(buf, []byte("38;2;")...)

		buf = strconv.AppendInt(buf, int64(r), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(g), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(b), 10)
		buf = append(buf, 'm')

		return buf
	}
	BG_RGB = func(r, g, b uint8) []byte {
		buf := make([]byte, 2, 24)
		copy(buf, CSI)
		buf = append(buf, []byte("48;2;")...)

		buf = strconv.AppendInt(buf, int64(r), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(g), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(b), 10)
		buf = append(buf, 'm')

		return buf
	}
)
