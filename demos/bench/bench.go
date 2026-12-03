package bench

import "time"

var (
	startTime = time.Now()
)

func Start() time.Time {
	startTime = time.Now()
	return startTime
}

func End() time.Duration {
	return time.Since(startTime)
}
