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
	val     int
	valType SplitValType
}

func NewSplit(v int, t SplitValType) Split {
	return Split{val: v, valType: t}
}
