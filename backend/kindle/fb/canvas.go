package fb

import (
	"encoding/binary"
	"image"
	"strings"
)

// Logical gray levels: 0 is black, 255 is white, whatever the panel stores.
const (
	Black uint8 = 0x00
	White uint8 = 0xFF
)

const varSize = 160 // struct fb_var_screeninfo: 40 x u32

// VarInfo is the part of struct fb_var_screeninfo we use.
type VarInfo struct {
	XRes, YRes               uint32
	XResVirtual, YResVirtual uint32
	BPP, Grayscale, Rotate   uint32
}

func ParseVar(b []byte) VarInfo {
	u := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i*4:]) }
	return VarInfo{XRes: u(0), YRes: u(1), XResVirtual: u(2), YResVirtual: u(3),
		BPP: u(6), Grayscale: u(7), Rotate: u(34)}
}

// FixInfo is the part of struct fb_fix_screeninfo we use.
type FixInfo struct {
	ID                  string
	SmemLen, LineLength uint32
}

// ParseFix reads struct fb_fix_screeninfo; its offsets depend on the size
// of unsigned long (4 on the Kindle's ARMv7, 8 on a 64-bit PC).
func ParseFix(b []byte, wordSize int) FixInfo {
	smem := 16 + wordSize        // after id[16], smem_start
	line := smem + 4*4 + 3*2 + 2 // smem_len type type_aux visual, 3 x u16, pad
	return FixInfo{
		ID:         strings.TrimRight(string(b[:16]), "\x00"),
		SmemLen:    binary.LittleEndian.Uint32(b[smem:]),
		LineLength: binary.LittleEndian.Uint32(b[line:]),
	}
}

// Layout is how pixels sit in the mapped framebuffer.
type Layout struct {
	Width, Height, Stride, BPP int
	Inverted                   bool // panel stores 0 as white
}

func NewLayout(v VarInfo, f FixInfo) Layout {
	stride := int(f.LineLength)
	if stride == 0 {
		stride = int(v.XResVirtual) * int(v.BPP) / 8
	}
	return Layout{Width: int(v.XRes), Height: int(v.YRes), Stride: stride, BPP: int(v.BPP),
		Inverted: v.Grayscale == 2 || v.Grayscale == 4} // GRAYSCALE_{8,4}BIT_INVERTED
}

// Canvas is a drawable view of framebuffer memory (or any byte slice).
type Canvas struct {
	Layout
	Pix []byte
}

func (c *Canvas) Bounds() image.Rectangle { return image.Rect(0, 0, c.Width, c.Height) }

// Fill sets every pixel of r (clipped to the screen) to the logical gray g.
func (c *Canvas) Fill(r image.Rectangle, g uint8) {
	r = r.Intersect(c.Bounds())
	if c.Inverted {
		g = ^g
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := y * c.Stride
		if c.BPP == 8 {
			for x := r.Min.X; x < r.Max.X; x++ {
				c.Pix[row+x] = g
			}
			continue
		}
		// 4bpp: even x in the high nibble (unverified on PW2, which is 8bpp).
		n := g >> 4
		for x := r.Min.X; x < r.Max.X; x++ {
			i := row + x/2
			if x%2 == 0 {
				c.Pix[i] = c.Pix[i]&0x0F | n<<4
			} else {
				c.Pix[i] = c.Pix[i]&0xF0 | n
			}
		}
	}
}

// Blit copies the pixels of src inside r (clipped to both) to the canvas.
func (c *Canvas) Blit(src *image.Gray, r image.Rectangle) {
	r = r.Intersect(c.Bounds()).Intersect(src.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		s := src.Pix[src.PixOffset(r.Min.X, y) : src.PixOffset(r.Max.X-1, y)+1]
		if c.BPP == 8 {
			d := c.Pix[y*c.Stride+r.Min.X : y*c.Stride+r.Max.X]
			if c.Inverted {
				for i, g := range s {
					d[i] = ^g
				}
			} else {
				copy(d, s)
			}
			continue
		}
		for i, g := range s {
			c.Fill(image.Rect(r.Min.X+i, y, r.Min.X+i+1, y+1), g)
		}
	}
}

// Get returns the logical gray at (x, y).
func (c *Canvas) Get(x, y int) uint8 {
	var g uint8
	if c.BPP == 8 {
		g = c.Pix[y*c.Stride+x]
	} else {
		b := c.Pix[y*c.Stride+x/2]
		if x%2 == 0 {
			b >>= 4
		}
		g = (b & 0x0F) * 0x11
	}
	if c.Inverted {
		g = ^g
	}
	return g
}
