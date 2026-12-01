package client

import (
	"errors"
	"strconv"
	"time"

	"golang.org/x/sys/windows"
)

var getTickCount64 = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount64")

// GetTickCount64 includes time spent asleep, unlike some monotonic clocks.
func elapsedSinceBoot() (time.Duration, error) {
	if err := getTickCount64.Find(); err != nil {
		return 0, err
	}
	lower, upper, _ := getTickCount64.Call()
	ticks := uint64(lower)
	if strconv.IntSize == 32 {
		ticks |= uint64(upper) << 32
	}
	if ticks > uint64((1<<63-1)/int64(time.Millisecond)) {
		return 0, errors.New("系统启动时钟超出支持范围")
	}
	return time.Duration(ticks) * time.Millisecond, nil
}
