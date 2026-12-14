package input

import (
	"encoding/binary"
	"image"
	"testing"
)

func TestParseEvent(t *testing.T) {
	for _, word := range []int{4, 8} {
		b := make([]byte, 2*word+8)
		binary.LittleEndian.PutUint16(b[2*word:], EvAbs)
		binary.LittleEndian.PutUint16(b[2*word+2:], AbsMTPositionX)
		minus5 := int32(-5)
		binary.LittleEndian.PutUint32(b[2*word+4:], uint32(minus5))
		e := ParseEvent(b, word)
		if e != (Event{EvAbs, AbsMTPositionX, -5}) {
			t.Fatalf("word %d: ParseEvent = %+v", word, e)
		}
	}
}

func TestAxisScale(t *testing.T) {
	a := Axis{Min: 0, Max: 4095}
	if got := a.Scale(0, 758); got != 0 {
		t.Fatalf("Scale(0) = %d", got)
	}
	if got := a.Scale(4095, 758); got != 757 {
		t.Fatalf("Scale(max) = %d, want 757", got)
	}
	if got := a.Scale(2048, 758); got != 379 {
		t.Fatalf("Scale(mid) = %d, want 379", got)
	}
}

func identity(x, y int32) image.Point { return image.Pt(int(x), int(y)) }

func feed(tr *Tracker, evs ...Event) []Tap {
	var taps []Tap
	for _, e := range evs {
		if tap, ok := tr.Feed(e); ok {
			taps = append(taps, tap)
		}
	}
	return taps
}

var syn = Event{EvSyn, SynReport, 0}

func TestTapBtnTouch(t *testing.T) {
	tr := NewTracker(identity, 20)
	taps := feed(tr,
		Event{EvAbs, AbsX, 100}, Event{EvAbs, AbsY, 200}, Event{EvKey, BtnTouch, 1}, syn,
		Event{EvAbs, AbsX, 105}, syn,
		Event{EvKey, BtnTouch, 0}, syn)
	if len(taps) != 1 || taps[0].Pos != image.Pt(105, 200) || taps[0].RawX != 105 || taps[0].RawY != 200 {
		t.Fatalf("taps = %+v", taps)
	}
}

func TestTapMultitouchTrackingID(t *testing.T) {
	tr := NewTracker(identity, 20)
	taps := feed(tr,
		Event{EvAbs, AbsMTTrackingID, 7}, Event{EvAbs, AbsMTPositionX, 300}, Event{EvAbs, AbsMTPositionY, 400}, syn,
		Event{EvAbs, AbsMTTrackingID, -1}, syn)
	if len(taps) != 1 || taps[0].Pos != image.Pt(300, 400) {
		t.Fatalf("taps = %+v", taps)
	}
}

func TestDragIsNotATap(t *testing.T) {
	tr := NewTracker(identity, 20)
	taps := feed(tr,
		Event{EvAbs, AbsX, 100}, Event{EvAbs, AbsY, 100}, Event{EvKey, BtnTouch, 1}, syn,
		Event{EvAbs, AbsX, 160}, syn,
		Event{EvKey, BtnTouch, 0}, syn)
	if len(taps) != 0 {
		t.Fatalf("drag produced taps %+v", taps)
	}
}

func TestOnlyFirstSlotCounts(t *testing.T) {
	tr := NewTracker(identity, 20)
	taps := feed(tr,
		Event{EvAbs, AbsMTSlot, 0}, Event{EvAbs, AbsMTTrackingID, 1}, Event{EvAbs, AbsMTPositionX, 10}, Event{EvAbs, AbsMTPositionY, 10}, syn,
		Event{EvAbs, AbsMTSlot, 1}, Event{EvAbs, AbsMTTrackingID, 2}, Event{EvAbs, AbsMTPositionX, 500}, syn,
		Event{EvAbs, AbsMTTrackingID, -1}, syn, // second finger up: not a tap
		Event{EvAbs, AbsMTSlot, 0}, Event{EvAbs, AbsMTTrackingID, -1}, syn)
	if len(taps) != 1 || taps[0].Pos != image.Pt(10, 10) {
		t.Fatalf("taps = %+v", taps)
	}
}
