// Package fb draws to the Kindle Paperwhite 2 framebuffer and asks the
// i.MX EPDC to refresh the e-ink panel. Struct layouts and constants are
// from FBInk's eink/mxcfb-kindle.h (the FW 5.1+ mxcfb_update_data, and the
// PW2 variant of MXCFB_WAIT_FOR_UPDATE_COMPLETE).
package fb

import "github.com/Adorkable/rmwani-kani/backend/kindle/ioc"

type Rect struct{ Top, Left, Width, Height uint32 }

type AltBuffer struct {
	PhysAddr, Width, Height uint32
	Region                  Rect
}

// UpdateData is struct mxcfb_update_data (Kindle FW 5.1+, PW2).
type UpdateData struct {
	Region       Rect
	Waveform     uint32
	Mode         uint32
	Marker       uint32
	HistBW       uint32
	HistGray     uint32
	Temp         int32
	Flags        uint32
	AltBufferDat AltBuffer
}

// MarkerData is struct mxcfb_update_marker_data (PW2).
type MarkerData struct{ Marker, CollisionTest uint32 }

var (
	sendUpdate   = ioc.W('F', 0x2E, 72)
	waitComplete = ioc.WR('F', 0x2F, 8)
)

// Waveform modes (Kindle numbering, not Kobo's).
const (
	WaveformInit     = 0x0
	WaveformDU       = 0x1 // fast, black/white only
	WaveformGC16     = 0x2 // full quality grayscale
	WaveformGC16Fast = 0x3
	WaveformA2       = 0x4
	WaveformGL16     = 0x5
	WaveformREAGL    = 0x8
	WaveformAuto     = 257
)

const (
	modePartial    = 0x0
	modeFull       = 0x1
	tempUseAmbient = 0x1000
	flagMonochrome = 0x02
)
