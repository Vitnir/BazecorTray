// Package instance ensures that only one BazecorTray runs per user session.
package instance

import "errors"

// ErrAlreadyRunning reports that another instance holds the lock.
var ErrAlreadyRunning = errors.New("BazecorTray is already running")

// Acquire takes the single-instance lock of the current user. It returns a
// function that releases the lock, or ErrAlreadyRunning if another instance
// holds it. The operating system releases the lock when the process ends,
// also after a crash.
func Acquire() (release func(), err error) {
	return acquire()
}
