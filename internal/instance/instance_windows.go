//go:build windows

package instance

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

// The "Local\" namespace makes the mutex specific to the user session.
const mutexName = `Local\BazecorTray-single-instance`

func acquire() (func(), error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		windows.CloseHandle(h)
		return nil, ErrAlreadyRunning
	}
	if err != nil {
		return nil, fmt.Errorf("cannot create mutex %s: %w", mutexName, err)
	}
	return func() { windows.CloseHandle(h) }, nil
}
