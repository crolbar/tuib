package tuib

import (
	"fmt"
	"math"
	"slices"
)

type SplitValType uint8

const (
	SVTMin SplitValType = iota
	SVTLength
	SVTPercentage
	SVTMax
	SVTAbsorber
)

type SplitOrientation uint8

const (
	Vertical SplitOrientation = iota
	Horizontal
)

type Split struct {
	Val        uint16
	ValType    SplitValType
	Id         FrameKey
	SpaceTaken uint16
}
type Splits []Split

func NewSplit(v uint16, t SplitValType, key ...FrameKey) Split {
	var id FrameKey
	if len(key) == 0 {
		id = -1
	} else {
		id = key[0]
	}

	return Split{Val: v, ValType: t, Id: id}
}

func (s Split) String() string {
	n := ""
	switch s.ValType {
	case SVTMin:
		n = "Min"
	case SVTLength:
		n = "Length"
	case SVTPercentage:
		n = "Percantage"
	case SVTMax:
		n = "Max"
	case SVTAbsorber:
		n = "Absorber"
	}
	return fmt.Sprintf("{%s, %d, st: %d}", n, s.Val, s.SpaceTaken)
}

// Takes Minimum `v` cell space.
// If space is left it acts as an absorber.
func Min(v uint16, key ...FrameKey) Split {
	return NewSplit(v, SVTMin, key...)
}

// Takes exactly `v` cell space available after Min.
func Length(v uint16, key ...FrameKey) Split {
	return NewSplit(v, SVTLength, key...)
}

// Takes `v` percantages of cell space available after Min and Length
func Percentage(v uint16, key ...FrameKey) Split {
	return NewSplit(min(v, 100), SVTPercentage, key...)
}

// Takes Maximum `v` cell space available after Min, Length and Percantage.
// Basicly an Absorber with a cap.
func Max(v uint16, key ...FrameKey) Split {
	return NewSplit(v, SVTMax, key...)
}

// Takes up any cell space thats left over after all other types.
// The left over is evenly split between all absorbers.
// TODO: make val of absorber do something
func Absorber(v uint16, key ...FrameKey) Split {
	return NewSplit(v, SVTAbsorber, key...)
}

func setSplitSpaceTaken(splits []*Split, space uint16) {
	for _, s := range splits {
		s.SpaceTaken = space
	}
}

func (splits Splits) distributeSpace(space uint16) {
	sorted := make([]*Split, len(splits))
	for i := range splits {
		sorted[i] = &splits[i]
	}
	slices.SortFunc(sorted, func(a *Split, b *Split) int {
		diff := int(a.ValType) - int(b.ValType)
		if diff == 0 {
			return int(a.Val) - int(b.Val)
		}
		return diff
	})

	var (
		spaceLeft        = space
		firstAbsorberIdx = len(sorted)

		// data[i][j]
		// i is kind of like our priority, the lower the number, the higher
		// the priority. bigger priority means we get the space we want before
		// the other splits.
		// Priority is determened by the SVT (with SVTMin having the highest priority)
		// and the value of the split (lower value higher priority).
		// Splits with the same priority will split the spaceLeft when the
		// combined space they want is bigger than the spaceLeft.

		// j=0 is the number of splits in that priority
		// j=1 is the spaceWant by a split in that priority
		// j=2 is the idx that this priority start at in the `sorted` slice
		// j=3 is the SVT of this prio
		// Absorbers are not here, they absorb what is left after these guys.
		priorities = make([][4]uint16, 0, len(sorted))
		currPrio   []uint16
	)

	for sidx, s := range sorted {
		var spaceWant uint16
		switch s.ValType {
		case SVTMax, SVTMin, SVTLength:
			spaceWant = s.Val
		case SVTPercentage:
			spaceWant = uint16(math.Round(float64(space) * (float64(s.Val) / float64(100))))
		}

		if s.ValType == SVTAbsorber {
			firstAbsorberIdx = sidx
			break
		}

		if sidx == 0 ||
			// if we have a change in SVT or Val we move to the next (lower) priority
			(sorted[sidx-1].Val != s.Val || sorted[sidx-1].ValType != s.ValType) {

			priorities = append(priorities, [4]uint16{})
			currPrio = priorities[len(priorities)-1][:]

			currPrio[2] = uint16(sidx)
			currPrio[3] = uint16(s.ValType)
		}

		currPrio[0] += 1
		if currPrio[1] != 0 && currPrio[1] != spaceWant {
			panic("should not happen")
		}
		currPrio[1] = spaceWant
	}

	for i := 0; i < len(priorities); {
		var (
			prio              = priorities[i]
			combinedSpaceWant = prio[0] * prio[1]
		)

		// if the space this prio want is bigger than space we have
		if combinedSpaceWant > spaceLeft {
			combinedPrios := prio

			// combine lower prios with the same svt
			j := i + 1
			for ; j < len(priorities) && priorities[j][3] == prio[3]; j++ {
				combinedPrios[0] += priorities[j][0]
			}

			evenSpace := spaceLeft / combinedPrios[0]

			// combine higher prios of the same svt that have spaceWant > evenSpace
			j = i - 1
			for ; j >= 0 && priorities[j][3] == prio[3] && priorities[j][1] > evenSpace; j-- {
				combinedPrios[2] = priorities[j][2]
				combinedPrios[0] += priorities[j][0]
				spaceLeft += priorities[j][0] * priorities[j][1]

				evenSpace = spaceLeft / combinedPrios[0]
			}

			// split evenSpace across
			prioSplits := sorted[combinedPrios[2] : combinedPrios[2]+combinedPrios[0]]
			setSplitSpaceTaken(prioSplits, evenSpace)
			spaceLeft -= combinedPrios[0] * evenSpace
			break
		} else {
			// give want space to all splits in this prio
			prioSplits := sorted[prio[2] : prio[2]+prio[0]]
			setSplitSpaceTaken(prioSplits, prio[1])
			spaceLeft -= prio[0] * prio[1]

			i++
		}
	}

	// absorb whats left
	if spaceLeft > 0 {
		absorbers := sorted[firstAbsorberIdx:]
		absorbersLen := uint16(len(absorbers))

		// take all min splitters that should absorb
		for i := 0; i < len(sorted); i++ {
			if sorted[i].ValType != SVTMin {
				break
			}
			minSplit := sorted[i]

			tmpEvenSpace := (spaceLeft + minSplit.SpaceTaken) / (absorbersLen + 1)
			if tmpEvenSpace > minSplit.SpaceTaken {
				spaceLeft += minSplit.SpaceTaken
				minSplit.SpaceTaken = 0
				absorbers = append(absorbers, minSplit)
				absorbersLen = uint16(len(absorbers))
			}
		}

		absorbersLen = uint16(len(absorbers))
		if absorbersLen > 0 {
			evenSpace := spaceLeft / absorbersLen

			setSplitSpaceTaken(absorbers, evenSpace)
			spaceLeft -= evenSpace * absorbersLen

			for spaceLeft > 0 {
				for _, a := range absorbers {
					a.SpaceTaken += 1
					spaceLeft -= 1
					if spaceLeft == 0 {
						break
					}
				}
			}
		}
	}
}
