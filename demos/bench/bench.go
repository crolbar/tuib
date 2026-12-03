package bench

import (
	"slices"
	"time"
)

type Bench struct {
	startTime time.Time
	Elapsed   time.Duration

	started   bool
	prevTimes []time.Duration
}

func (b *Bench) Start() time.Time {
	if b.started {
		return b.startTime
	}
	b.startTime = time.Now()
	return b.startTime
}

const samples = 150

func (b *Bench) GetLac() (time.Duration, time.Duration) {
	n := len(b.prevTimes)
	if n == 0 {
		return time.Microsecond, time.Microsecond
	}

	if n > samples {
		b.prevTimes = b.prevTimes[n%samples : n]
		n = samples
	}

	sorted := make([]time.Duration, n)
	copy(sorted, b.prevTimes)
	slices.Sort(sorted)
	return sorted[n/2], sorted[min(int(0.99*float32(n)), n-1)]
}

func (b *Bench) End() time.Duration {
	if b.Elapsed != 0 {
		b.prevTimes = append(b.prevTimes, b.Elapsed)
	}
	b.Elapsed = time.Since(b.startTime)
	b.started = false
	return b.Elapsed
}
