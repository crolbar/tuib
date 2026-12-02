package tuib

type SplitValType int

const (
	Percantage SplitValType = iota
	Min
	Max
	Length
)

type SplitOrientation int

const (
	Vertical SplitOrientation = iota
	Horizontal
)

type Split struct {
	Val     int
	ValType SplitValType
	Id      FrameKey
}

func NewSplit(v int, t SplitValType, key ...FrameKey) Split {
	var id FrameKey
	if len(key) == 0 {
		id = -1
	} else {
		id = key[0]
	}

	return Split{Val: v, ValType: t, Id: id}
}
