package fb

import (
	"fmt"
	"image"
	"os"
	"syscall"
	"unsafe"
)

const (
	ioctlGetVar = 0x4600 // FBIOGET_VSCREENINFO
	ioctlGetFix = 0x4602 // FBIOGET_FSCREENINFO
)

// Device is an open, memory-mapped framebuffer.
type Device struct {
	Canvas
	Var    VarInfo
	Fix    FixInfo
	f      *os.File
	mem    []byte
	marker uint32
}

func ioctl(fd uintptr, req uint32, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(req), uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

// Open opens and maps a framebuffer device such as /dev/fb0.
func Open(path string) (*Device, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	var vb [varSize]byte
	var fbuf [128]byte
	if err := ioctl(f.Fd(), ioctlGetVar, unsafe.Pointer(&vb[0])); err != nil {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_VSCREENINFO: %w", err)
	}
	if err := ioctl(f.Fd(), ioctlGetFix, unsafe.Pointer(&fbuf[0])); err != nil {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_FSCREENINFO: %w", err)
	}
	d := &Device{Var: ParseVar(vb[:]), Fix: ParseFix(fbuf[:], int(unsafe.Sizeof(uintptr(0)))), f: f,
		marker: uint32(os.Getpid())}
	d.Layout = NewLayout(d.Var, d.Fix)
	if d.BPP != 8 && d.BPP != 4 {
		f.Close()
		return nil, fmt.Errorf("unsupported %d bpp", d.BPP)
	}
	size := int(d.Fix.SmemLen)
	if need := d.Stride * d.Height; size < need {
		size = need
	}
	d.mem, err = syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap %d bytes: %w", size, err)
	}
	d.Pix = d.mem
	return d, nil
}

// Update asks the EPDC to refresh r with the given waveform; full flashes
// the region (clears ghosting). It returns the update marker to Wait on.
func (d *Device) Update(r image.Rectangle, waveform uint32, full bool) (uint32, error) {
	r = r.Intersect(d.Bounds())
	if r.Empty() {
		return 0, nil
	}
	d.marker++
	if d.marker == 0 {
		d.marker = 1
	}
	u := UpdateData{
		Region:   Rect{Top: uint32(r.Min.Y), Left: uint32(r.Min.X), Width: uint32(r.Dx()), Height: uint32(r.Dy())},
		Waveform: waveform,
		Mode:     modePartial,
		Marker:   d.marker,
		Temp:     tempUseAmbient,
	}
	if full {
		u.Mode = modeFull
	}
	if waveform == WaveformA2 {
		u.Flags = flagMonochrome
	}
	if err := ioctl(d.f.Fd(), sendUpdate, unsafe.Pointer(&u)); err != nil {
		return 0, fmt.Errorf("MXCFB_SEND_UPDATE: %w", err)
	}
	return d.marker, nil
}

// Wait blocks until the update with this marker is on the panel.
func (d *Device) Wait(marker uint32) error {
	m := MarkerData{Marker: marker}
	if err := ioctl(d.f.Fd(), waitComplete, unsafe.Pointer(&m)); err != nil {
		return fmt.Errorf("MXCFB_WAIT_FOR_UPDATE_COMPLETE: %w", err)
	}
	return nil
}

func (d *Device) Close() error {
	syscall.Munmap(d.mem)
	return d.f.Close()
}
