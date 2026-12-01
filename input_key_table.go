package tuib

import "fmt"

type MouseKey uint8

const (
	MouseLeft MouseKey = iota
	MouseMiddle
	MouseRight
	MouseRelease
	MouseWheelUp
	MouseWheelDown
	// TODO: horizontal scroll
	MouseBackward
	MouseForward
	MouseNone
)

const (
	MaxRune         = '\U0010FFFF' // Maximum valid Unicode code point.
	ReplacementChar = '\uFFFD'     // Represents invalid code points.
	MaxASCII        = '\u007F'     // maximum ASCII value.
	MaxLatin1       = '\u00FF'     // maximum Latin-1 value.
)

var keys_rev_table = map[rune]string{
	Key_NUL: "Key_NUL",
	Key_SOH: "Key_SOH",
	Key_STX: "Key_STX",
	Key_ETX: "Key_ETX",
	Key_EOT: "Key_EOT",
	Key_ENQ: "Key_ENQ",
	Key_ACK: "Key_ACK",
	Key_BEL: "Key_BEL",
	Key_BS:  "Key_BS",
	Key_HT:  "Key_HT",
	Key_LF:  "Key_LF",
	Key_VT:  "Key_VT",
	Key_FF:  "Key_FF",
	Key_CR:  "Key_CR",
	Key_SO:  "Key_SO",
	Key_SI:  "Key_SI",
	Key_DLE: "Key_DLE",
	Key_DC1: "Key_DC1",
	Key_DC2: "Key_DC2",
	Key_DC3: "Key_DC3",
	Key_DC4: "Key_DC4",
	Key_NAK: "Key_NAK",
	Key_SYN: "Key_SYN",
	Key_ETB: "Key_ETB",
	Key_CAN: "Key_CAN",
	Key_EM:  "Key_EM",
	Key_SUB: "Key_SUB",
	Key_ESC: "Key_ESC",
	Key_FS:  "Key_FS",
	Key_GS:  "Key_GS",
	Key_RS:  "Key_RS",
	Key_US:  "Key_US",
	Key_DEL: "Key_DEL",

	Key_space:  "Key_space",
	Key_excl:   "Key_excl",
	Key_quot:   "Key_quot",
	Key_num:    "Key_num",
	Key_dollar: "Key_dollar",
	Key_percnt: "Key_percnt",
	Key_amp:    "Key_amp",
	Key_apos:   "Key_apos",
	Key_lpar:   "Key_lpar",
	Key_rpar:   "Key_rpar",
	Key_ast:    "Key_ast",
	Key_plus:   "Key_plus",
	Key_comma:  "Key_comma",
	Key_minus:  "Key_minus",
	Key_period: "Key_period",
	Key_sol:    "Key_sol",
	Key_0:      "Key_0",
	Key_1:      "Key_1",
	Key_2:      "Key_2",
	Key_3:      "Key_3",
	Key_4:      "Key_4",
	Key_5:      "Key_5",
	Key_6:      "Key_6",
	Key_7:      "Key_7",
	Key_8:      "Key_8",
	Key_9:      "Key_9",
	Key_colon:  "Key_colon",
	Key_semi:   "Key_semi",
	Key_lt:     "Key_lt",
	Key_equals: "Key_equals",
	Key_gt:     "Key_gt",
	Key_quest:  "Key_quest",
	Key_commat: "Key_commat",
	Key_A:      "Key_A",
	Key_B:      "Key_B",
	Key_C:      "Key_C",
	Key_D:      "Key_D",
	Key_E:      "Key_E",
	Key_F:      "Key_F",
	Key_G:      "Key_G",
	Key_H:      "Key_H",
	Key_I:      "Key_I",
	Key_J:      "Key_J",
	Key_K:      "Key_K",
	Key_L:      "Key_L",
	Key_M:      "Key_M",
	Key_N:      "Key_N",
	Key_O:      "Key_O",
	Key_P:      "Key_P",
	Key_Q:      "Key_Q",
	Key_R:      "Key_R",
	Key_S:      "Key_S",
	Key_T:      "Key_T",
	Key_U:      "Key_U",
	Key_V:      "Key_V",
	Key_W:      "Key_W",
	Key_X:      "Key_X",
	Key_Y:      "Key_Y",
	Key_Z:      "Key_Z",
	Key_lbrack: "Key_lbrack",
	Key_bsol:   "Key_bsol",
	Key_rbrack: "Key_rbrack",
	Key_hat:    "Key_hat",
	Key_lowbar: "Key_lowbar",
	Key_grave:  "Key_grave",
	Key_a:      "Key_a",
	Key_b:      "Key_b",
	Key_c:      "Key_c",
	Key_d:      "Key_d",
	Key_e:      "Key_e",
	Key_f:      "Key_f",
	Key_g:      "Key_g",
	Key_h:      "Key_h",
	Key_i:      "Key_i",
	Key_j:      "Key_j",
	Key_k:      "Key_k",
	Key_l:      "Key_l",
	Key_m:      "Key_m",
	Key_n:      "Key_n",
	Key_o:      "Key_o",
	Key_p:      "Key_p",
	Key_q:      "Key_q",
	Key_r:      "Key_r",
	Key_s:      "Key_s",
	Key_t:      "Key_t",
	Key_u:      "Key_u",
	Key_v:      "Key_v",
	Key_w:      "Key_w",
	Key_x:      "Key_x",
	Key_y:      "Key_y",
	Key_z:      "Key_z",
	Key_lbrace: "Key_lbrace",
	Key_vert:   "Key_vert",
	Key_rbrace: "Key_rbrace",
	Key_tilde:  "Key_tilde",

	Key_insert: "Key_insert",
	Key_delete: "Key_delete",
	Key_pgup:   "Key_pgup",
	Key_pgdown: "Key_pgdown",

	Key_up:    "Key_up",
	Key_down:  "Key_down",
	Key_right: "Key_right",
	Key_left:  "Key_left",
	Key_begin: "Key_begin",
	Key_end:   "Key_end",
	Key_home:  "Key_home",

	Key_F1: "Key_F1",
	Key_F2: "Key_F2",
	Key_F3: "Key_F3",
	Key_F4: "Key_F4",

	Key_F5:  "Key_F5",
	Key_F6:  "Key_F6",
	Key_F7:  "Key_F7",
	Key_F8:  "Key_F8",
	Key_F9:  "Key_F9",
	Key_F10: "Key_F10",
	Key_F11: "Key_F11",
	Key_F12: "Key_F12",
}

func GetKeyName(key rune) string {
	return keys_rev_table[key]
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
	case MouseLeft:
		name = "MouseLeft"
	case MouseMiddle:
		name = "MouseMiddle"
	case MouseRight:
		name = "MouseRight"
	case MouseRelease:
		name = "MouseRelease"
	case MouseWheelUp:
		name = "MouseWheelUp"
	case MouseWheelDown:
		name = "MouseWheelDown"
	case MouseBackward:
		name = "MouseBackward"
	case MouseForward:
		name = "MouseForward"
	case MouseNone:
		name = "MouseNone"
	}

	return fmt.Sprintf("%s%s - %d,%d", mods, name, m.X, m.Y)
}

var esc_keys_table = map[string]MSG_KEY{
	"\x1bOP": {Key: Key_F1},
	"\x1bOQ": {Key: Key_F2},
	"\x1bOR": {Key: Key_F3},
	"\x1bOS": {Key: Key_F4},
}

const (
	// special keys

	Key_up = MaxRune + iota + 1
	Key_down
	Key_right
	Key_left

	Key_begin
	Key_insert
	Key_delete
	Key_pgup
	Key_pgdown
	Key_home
	Key_end

	Key_F1
	Key_F2
	Key_F3
	Key_F4
	Key_F5
	Key_F6
	Key_F7
	Key_F8
	Key_F9
	Key_F10
	Key_F11
	Key_F12

	// ascii char set

	// control chars

	Key_NUL rune = 0x00 // Null
	Key_SOH rune = 0x01 // Start of Heading
	Key_STX rune = 0x02 // Start of Text
	Key_ETX rune = 0x03 // End of Text
	Key_EOT rune = 0x04 // End of Transmission
	Key_ENQ rune = 0x05 // Enquiry
	Key_ACK rune = 0x06 // Acknowledge
	Key_BEL rune = 0x07 // Bell
	Key_BS  rune = 0x08 // Backspace
	Key_HT  rune = 0x09 // Horizontal Tab
	Key_LF  rune = 0x0A // NL Line Feed, New Line
	Key_VT  rune = 0x0B // Vertical Tab
	Key_FF  rune = 0x0C // NP Form Feed, New Page
	Key_CR  rune = 0x0D // Carriage Return
	Key_SO  rune = 0x0E // Shift Out
	Key_SI  rune = 0x0F // Shift In
	Key_DLE rune = 0x10 // Data Link Escape
	Key_DC1 rune = 0x11 // Device Control 1
	Key_DC2 rune = 0x12 // Device Control 2
	Key_DC3 rune = 0x13 // Device Control 3
	Key_DC4 rune = 0x14 // Device Control 4
	Key_NAK rune = 0x15 // Negative Acknowledge
	Key_SYN rune = 0x16 // Synchronous Idle
	Key_ETB rune = 0x17 // End of Transmission Block
	Key_CAN rune = 0x18 // Cancel
	Key_EM  rune = 0x19 // End of Medium
	Key_SUB rune = 0x1A // Substitute
	Key_ESC rune = 0x1B // Escape
	Key_FS  rune = 0x1C // File Separator
	Key_GS  rune = 0x1D // Group Separator
	Key_RS  rune = 0x1E // Record Separator
	Key_US  rune = 0x1F // Unit Separator
	Key_DEL rune = 0x7F

	// visible chars
	Key_space  rune = 0x20
	Key_excl   rune = 0x21
	Key_quot   rune = 0x22
	Key_num    rune = 0x23
	Key_dollar rune = 0x24
	Key_percnt rune = 0x25
	Key_amp    rune = 0x26
	Key_apos   rune = 0x27
	Key_lpar   rune = 0x28
	Key_rpar   rune = 0x29
	Key_ast    rune = 0x2A
	Key_plus   rune = 0x2B
	Key_comma  rune = 0x2C
	Key_minus  rune = 0x2D
	Key_period rune = 0x2E
	Key_sol    rune = 0x2F
	Key_0      rune = 0x30
	Key_1      rune = 0x31
	Key_2      rune = 0x32
	Key_3      rune = 0x33
	Key_4      rune = 0x34
	Key_5      rune = 0x35
	Key_6      rune = 0x36
	Key_7      rune = 0x37
	Key_8      rune = 0x38
	Key_9      rune = 0x39
	Key_colon  rune = 0x3A
	Key_semi   rune = 0x3B
	Key_lt     rune = 0x3C
	Key_equals rune = 0x3D
	Key_gt     rune = 0x3E
	Key_quest  rune = 0x3F
	Key_commat rune = 0x40
	Key_A      rune = 0x41
	Key_B      rune = 0x42
	Key_C      rune = 0x43
	Key_D      rune = 0x44
	Key_E      rune = 0x45
	Key_F      rune = 0x46
	Key_G      rune = 0x47
	Key_H      rune = 0x48
	Key_I      rune = 0x49
	Key_J      rune = 0x4A
	Key_K      rune = 0x4B
	Key_L      rune = 0x4C
	Key_M      rune = 0x4D
	Key_N      rune = 0x4E
	Key_O      rune = 0x4F
	Key_P      rune = 0x50
	Key_Q      rune = 0x51
	Key_R      rune = 0x52
	Key_S      rune = 0x53
	Key_T      rune = 0x54
	Key_U      rune = 0x55
	Key_V      rune = 0x56
	Key_W      rune = 0x57
	Key_X      rune = 0x58
	Key_Y      rune = 0x59
	Key_Z      rune = 0x5A
	Key_lbrack rune = 0x5B
	Key_bsol   rune = 0x5C
	Key_rbrack rune = 0x5D
	Key_hat    rune = 0x5E
	Key_lowbar rune = 0x5F
	Key_grave  rune = 0x60
	Key_a      rune = 0x61
	Key_b      rune = 0x62
	Key_c      rune = 0x63
	Key_d      rune = 0x64
	Key_e      rune = 0x65
	Key_f      rune = 0x66
	Key_g      rune = 0x67
	Key_h      rune = 0x68
	Key_i      rune = 0x69
	Key_j      rune = 0x6A
	Key_k      rune = 0x6B
	Key_l      rune = 0x6C
	Key_m      rune = 0x6D
	Key_n      rune = 0x6E
	Key_o      rune = 0x6F
	Key_p      rune = 0x70
	Key_q      rune = 0x71
	Key_r      rune = 0x72
	Key_s      rune = 0x73
	Key_t      rune = 0x74
	Key_u      rune = 0x75
	Key_v      rune = 0x76
	Key_w      rune = 0x77
	Key_x      rune = 0x78
	Key_y      rune = 0x79
	Key_z      rune = 0x7A
	Key_lbrace rune = 0x7B
	Key_vert   rune = 0x7C
	Key_rbrace rune = 0x7D
	Key_tilde  rune = 0x7E
)
