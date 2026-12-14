// Package ioc computes Linux ioctl request numbers (the generic _IOC
// encoding used on ARM): dir<<30 | size<<16 | type<<8 | nr.
package ioc

const (
	dirWrite = 1
	dirRead  = 2
)

func ioc(dir, typ, nr, size uint32) uint32 {
	return dir<<30 | size<<16 | typ<<8 | nr
}

// W is _IOW(typ, nr, size).
func W(typ byte, nr, size uint32) uint32 { return ioc(dirWrite, uint32(typ), nr, size) }

// R is _IOR(typ, nr, size).
func R(typ byte, nr, size uint32) uint32 { return ioc(dirRead, uint32(typ), nr, size) }

// WR is _IOWR(typ, nr, size).
func WR(typ byte, nr, size uint32) uint32 {
	return ioc(dirRead|dirWrite, uint32(typ), nr, size)
}
