// Package input reads Linux evdev touch events and turns them into taps.
package input

import (
	"encoding/binary"
	"image"
)

// Event types and codes from linux/input-event-codes.h.
const (
	EvSyn = 0x00
	EvKey = 0x01
	EvAbs = 0x03

	SynReport = 0x00
	BtnTouch  = 0x14a

	AbsX            = 0x00
	AbsY            = 0x01
	AbsMTSlot       = 0x2f
	AbsMTPositionX  = 0x35
	AbsMTPositionY  = 0x36
	AbsMTTrackingID = 0x39
)

type Event struct {
	Type, Code uint16
	Value      int32
}

// ParseEvent decodes struct input_event: a timeval (two longs of wordSize
// bytes), then u16 type, u16 code, s32 value.
func ParseEvent(b []byte, wordSize int) Event {
	o := 2 * wordSize
	return Event{
		Type:  binary.LittleEndian.Uint16(b[o:]),
		Code:  binary.LittleEndian.Uint16(b[o+2:]),
		Value: int32(binary.LittleEndian.Uint32(b[o+4:])),
	}
}

// Axis is an absolute axis range (struct input_absinfo min/max).
type Axis struct{ Min, Max int32 }

// Scale maps a raw axis value onto 0..size-1.
func (a Axis) Scale(v int32, size int) int {
	if a.Max <= a.Min {
		return int(v)
	}
	p := int(int64(v-a.Min) * int64(size) / int64(a.Max-a.Min+1))
	return max(0, min(size-1, p))
}

// Tap is a touch that went down and up without moving more than the slop.
type Tap struct {
	Pos        image.Point // screen pixels
	RawX, RawY int32       // as the panel reported them
}

// Tracker follows the first finger (slot 0) through single-touch
// (BTN_TOUCH + ABS_X/Y) or multitouch (slots, tracking IDs) reports.
type Tracker struct {
	toScreen    func(x, y int32) image.Point
	slop        int
	slot        int32
	rawX, rawY  int32
	down, wasDn bool
	start       image.Point
	moved       bool
}

func NewTracker(toScreen func(x, y int32) image.Point, slop int) *Tracker {
	return &Tracker{toScreen: toScreen, slop: slop}
}

// Feed takes one event; at the end of a report it may return a tap.
func (t *Tracker) Feed(e Event) (Tap, bool) {
	switch e.Type {
	case EvKey:
		if e.Code == BtnTouch {
			t.down = e.Value != 0
		}
	case EvAbs:
		switch e.Code {
		case AbsMTSlot:
			t.slot = e.Value
		case AbsX:
			t.rawX = e.Value
		case AbsY:
			t.rawY = e.Value
		case AbsMTPositionX:
			if t.slot == 0 {
				t.rawX = e.Value
			}
		case AbsMTPositionY:
			if t.slot == 0 {
				t.rawY = e.Value
			}
		case AbsMTTrackingID:
			if t.slot == 0 {
				t.down = e.Value >= 0
			}
		}
	case EvSyn:
		if e.Code == SynReport {
			return t.report()
		}
	}
	return Tap{}, false
}

func (t *Tracker) report() (Tap, bool) {
	pos := t.toScreen(t.rawX, t.rawY)
	was := t.wasDn
	t.wasDn = t.down
	switch {
	case t.down && !was:
		t.start, t.moved = pos, false
	case t.down:
		d := pos.Sub(t.start)
		if d.X*d.X+d.Y*d.Y > t.slop*t.slop {
			t.moved = true
		}
	case was && !t.moved:
		return Tap{Pos: pos, RawX: t.rawX, RawY: t.rawY}, true
	}
	return Tap{}, false
}
