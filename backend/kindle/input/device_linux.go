package input

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"github.com/Adorkable/rmwani-kani/backend/kindle/ioc"
)

func ioctl(fd uintptr, req uint32, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(req), uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

// Info describes one /dev/input/event* device.
type Info struct {
	Path  string
	Name  string
	MT    bool // reports ABS_MT_POSITION_X/Y
	HasXY bool // reports ABS_X/Y
	X, Y  Axis // ranges of the axes it will use
}

func (i Info) String() string {
	return fmt.Sprintf("%s %q mt=%v xy=%v x=%d..%d y=%d..%d", i.Path, i.Name, i.MT, i.HasXY, i.X.Min, i.X.Max, i.Y.Min, i.Y.Max)
}

func describe(path string) (Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return Info{Path: path}, err
	}
	defer f.Close()
	in := Info{Path: path}
	var name [256]byte
	if ioctl(f.Fd(), ioc.R('E', 0x06, 256), unsafe.Pointer(&name[0])) == nil {
		in.Name = strings.TrimRight(string(name[:]), "\x00")
	}
	var bits [8]byte // ABS_* codes 0..0x3f
	if ioctl(f.Fd(), ioc.R('E', 0x20+EvAbs, 8), unsafe.Pointer(&bits[0])) != nil {
		return in, nil
	}
	has := func(code int) bool { return bits[code/8]&(1<<(code%8)) != 0 }
	in.MT = has(AbsMTPositionX) && has(AbsMTPositionY)
	in.HasXY = has(AbsX) && has(AbsY)
	axis := func(code int) Axis {
		var a [6]int32 // value min max fuzz flat resolution
		ioctl(f.Fd(), ioc.R('E', uint32(0x40+code), 24), unsafe.Pointer(&a[0]))
		return Axis{Min: a[1], Max: a[2]}
	}
	if in.MT {
		in.X, in.Y = axis(AbsMTPositionX), axis(AbsMTPositionY)
	} else if in.HasXY {
		in.X, in.Y = axis(AbsX), axis(AbsY)
	}
	return in, nil
}

// Scan describes every event device, and picks the touch panel: the
// first multitouch device, else the first with ABS_X/Y.
func Scan() (all []Info, touch *Info) {
	paths, _ := filepath.Glob("/dev/input/event*")
	sort.Strings(paths)
	for _, p := range paths {
		in, err := describe(p)
		if err != nil {
			in.Name = "error: " + err.Error()
		}
		all = append(all, in)
	}
	for _, want := range []func(Info) bool{func(i Info) bool { return i.MT }, func(i Info) bool { return i.HasXY }} {
		for i := range all {
			if want(all[i]) {
				return all, &all[i]
			}
		}
	}
	return all, nil
}

// Device is an open event device.
type Device struct{ f *os.File }

// Open opens an event device; with grab, other readers (the Kindle UI)
// stop receiving its events until Close.
func Open(path string, grab bool) (*Device, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	if grab {
		one := int32(1)
		if err := ioctl(f.Fd(), ioc.W('E', 0x90, 4), unsafe.Pointer(&one)); err != nil {
			f.Close()
			return nil, fmt.Errorf("EVIOCGRAB: %w", err)
		}
	}
	return &Device{f: f}, nil
}

// Events reads events until the device is closed or fails.
func (d *Device) Events(out chan<- Event) error {
	word := int(unsafe.Sizeof(uintptr(0)))
	size := 2*word + 8
	buf := make([]byte, size*64)
	for {
		n, err := d.f.Read(buf)
		if err != nil {
			return err
		}
		for o := 0; o+size <= n; o += size {
			out <- ParseEvent(buf[o:o+size], word)
		}
	}
}

func (d *Device) Close() error {
	zero := int32(0)
	ioctl(d.f.Fd(), ioc.W('E', 0x90, 4), unsafe.Pointer(&zero))
	return d.f.Close()
}
