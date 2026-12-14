package fb

import (
	"encoding/binary"
	"image"
	"testing"
	"unsafe"
)

func TestUpdateDataIs72Bytes(t *testing.T) {
	if n := unsafe.Sizeof(UpdateData{}); n != 72 {
		t.Fatalf("sizeof(UpdateData) = %d, want 72 (mxcfb_update_data, Kindle FW 5.1+)", n)
	}
	if n := unsafe.Sizeof(MarkerData{}); n != 8 {
		t.Fatalf("sizeof(MarkerData) = %d, want 8", n)
	}
}

func TestIoctlNumbers(t *testing.T) {
	if sendUpdate != 0x4048462E || waitComplete != 0xC008462F {
		t.Fatalf("send=%#x wait=%#x", sendUpdate, waitComplete)
	}
}

func varBytes(vals map[int]uint32) []byte {
	b := make([]byte, varSize)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[i*4:], v)
	}
	return b
}

func TestParseVar(t *testing.T) {
	v := ParseVar(varBytes(map[int]uint32{0: 758, 1: 1024, 2: 768, 3: 2048, 6: 8, 7: 1, 34: 3}))
	want := VarInfo{XRes: 758, YRes: 1024, XResVirtual: 768, YResVirtual: 2048, BPP: 8, Grayscale: 1, Rotate: 3}
	if v != want {
		t.Fatalf("ParseVar = %+v, want %+v", v, want)
	}
}

func TestParseFix32And64(t *testing.T) {
	b := make([]byte, 80)
	copy(b, "mxc_epdc_fb")
	binary.LittleEndian.PutUint32(b[20:], 1572864)
	binary.LittleEndian.PutUint32(b[44:], 768)
	f := ParseFix(b, 4)
	if f.ID != "mxc_epdc_fb" || f.SmemLen != 1572864 || f.LineLength != 768 {
		t.Fatalf("ParseFix(32-bit) = %+v", f)
	}
	b = make([]byte, 80)
	binary.LittleEndian.PutUint32(b[24:], 99)
	binary.LittleEndian.PutUint32(b[48:], 800)
	f = ParseFix(b, 8)
	if f.SmemLen != 99 || f.LineLength != 800 {
		t.Fatalf("ParseFix(64-bit) = %+v", f)
	}
}

func TestLayoutStrideFallback(t *testing.T) {
	l := NewLayout(VarInfo{XRes: 758, YRes: 1024, XResVirtual: 768, BPP: 8, Grayscale: 1}, FixInfo{LineLength: 0})
	if l.Stride != 768 || l.Width != 758 || l.Height != 1024 || l.Inverted {
		t.Fatalf("layout = %+v", l)
	}
	l = NewLayout(VarInfo{XRes: 758, YRes: 1024, BPP: 8, Grayscale: 2}, FixInfo{LineLength: 800})
	if l.Stride != 800 || !l.Inverted {
		t.Fatalf("inverted layout = %+v", l)
	}
}

func TestFill8bpp(t *testing.T) {
	c := &Canvas{Layout: Layout{Width: 4, Height: 3, Stride: 5, BPP: 8}, Pix: make([]byte, 15)}
	c.Fill(image.Rect(1, 1, 10, 10), 0x80) // clipped to the screen
	want := []byte{0, 0, 0, 0, 0, 0, 0x80, 0x80, 0x80, 0, 0, 0x80, 0x80, 0x80, 0}
	if string(c.Pix) != string(want) {
		t.Fatalf("pix = %v, want %v", c.Pix, want)
	}
}

func TestFillInverted(t *testing.T) {
	c := &Canvas{Layout: Layout{Width: 2, Height: 1, Stride: 2, BPP: 8, Inverted: true}, Pix: make([]byte, 2)}
	c.Fill(image.Rect(0, 0, 2, 1), White)
	if c.Pix[0] != 0 || c.Pix[1] != 0 {
		t.Fatalf("inverted white = %v, want zeros", c.Pix)
	}
}

func TestFill4bpp(t *testing.T) {
	c := &Canvas{Layout: Layout{Width: 4, Height: 1, Stride: 2, BPP: 4}, Pix: make([]byte, 2)}
	c.Fill(image.Rect(1, 0, 3, 1), 0xFF)
	if c.Pix[0] != 0x0F || c.Pix[1] != 0xF0 {
		t.Fatalf("4bpp pix = %#v", c.Pix)
	}
}

func TestBlit(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 4, 2))
	for i := range src.Pix {
		src.Pix[i] = uint8(i * 0x11)
	}
	c := &Canvas{Layout: Layout{Width: 4, Height: 2, Stride: 6, BPP: 8}, Pix: make([]byte, 12)}
	c.Blit(src, image.Rect(1, 0, 3, 2))
	want := []byte{0, 0x11, 0x22, 0, 0, 0, 0, 0x55, 0x66, 0, 0, 0}
	if string(c.Pix) != string(want) {
		t.Fatalf("pix = %x, want %x", c.Pix, want)
	}
	inv := &Canvas{Layout: Layout{Width: 4, Height: 2, Stride: 4, BPP: 8, Inverted: true}, Pix: make([]byte, 8)}
	inv.Blit(src, src.Bounds())
	if inv.Get(3, 1) != 0x77 || inv.Pix[7] != ^uint8(0x77) {
		t.Fatalf("inverted blit: %x", inv.Pix)
	}
	four := &Canvas{Layout: Layout{Width: 4, Height: 2, Stride: 2, BPP: 4}, Pix: make([]byte, 4)}
	four.Blit(src, src.Bounds())
	if four.Get(1, 0) != 0x11 || four.Get(3, 1) != 0x77 {
		t.Fatalf("4bpp blit: %x", four.Pix)
	}
}

func TestGetRoundTrip(t *testing.T) {
	c := &Canvas{Layout: Layout{Width: 2, Height: 1, Stride: 2, BPP: 8, Inverted: true}, Pix: make([]byte, 2)}
	c.Fill(image.Rect(0, 0, 1, 1), Black)
	if c.Get(0, 0) != Black || c.Get(1, 0) != White {
		t.Fatalf("Get = %v %v", c.Get(0, 0), c.Get(1, 0))
	}
}
