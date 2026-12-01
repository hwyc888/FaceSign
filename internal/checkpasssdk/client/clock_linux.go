package client

import (
	"time"

	"golang.org/x/sys/unix"
)

func elapsedSinceBoot() (time.Duration, error) {
	var timestamp unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &timestamp); err != nil {
		return 0, err
	}
	return time.Duration(timestamp.Sec)*time.Second + time.Duration(timestamp.Nsec), nil
}
