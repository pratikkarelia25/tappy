package session

import "time"

// StartTimer signals done once duration has elapsed.
func StartTimer(duration time.Duration, done chan<- bool) *time.Timer {
	timer := time.AfterFunc(duration, func() {
		done <- true
	})
	return timer
}
