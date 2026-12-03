//go:build freebsd
package rtprio

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/unix"
)

// <sys/rtprio.h>
const (
	// priority types
	RTP_PRIO_ITHD     = 1 // PRI_ITHD
	RTP_PRIO_REALTIME = 2 // PRI_REALTIME
	RTP_PRIO_NORMAL   = 3 // PRI_TIMESHARE
	RTP_PRIO_IDLE     = 4 // PRI_IDLE

	// priority range
	RTP_PRIO_MIN = 0
	RTP_PRIO_MAX = 31

	// rtprio() syscall functions
	RTP_LOOKUP = 0
	RTP_SET    = 1
)

// Scheduling class information
type Rtp struct {
	Type uint16 // scheduling class
	Prio uint16
}

// errors: EFAULT EINVAL EPERM ESRCH
func RtprioSet(pid int, rtp *Rtp) error {
	_, _, errno := unix.Syscall(
		unix.SYS_RTPRIO,
		uintptr(RTP_SET),
		uintptr(pid),
		uintptr(unsafe.Pointer(rtp)),
	)

	return errors.New(
		unix.ErrnoName(errno),
	)
}

// errors: EFAULT EINVAL EPERM ESRCH
func RtprioLookup(pid int, rtp *Rtp) error {
	_, _, errno := unix.Syscall(
		unix.SYS_RTPRIO,
		uintptr(RTP_LOOKUP),
		uintptr(pid),
		uintptr(unsafe.Pointer(rtp)),
	)

	return errors.New(
		unix.ErrnoName(errno),
	)
}

func RtprioSetRTForCaller() error {
	return RtprioSet(
		0,
		&Rtp{
			Type: RTP_PRIO_REALTIME,
			Prio: 0,
		},
	)
}
