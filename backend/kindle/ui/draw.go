package ui

import (
	"fmt"
	"image"
	"image/png"
	"net/url"
	"os"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// Sizes for the PW2 (758×1024, 212 ppi: 10 px ≈ 1.2 mm).
const (
	topBarH = 72
	margin  = 24
	btnH    = 56
	btnFont = 24
	border  = 2
)

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

// outline draws a t-pixel border just inside r.
func outline(img *image.Gray, r image.Rectangle, t int, g uint8) {
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t), g)
	fill(img, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y), g)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+t, r.Max.Y), g)
	fill(img, image.Rect(r.Max.X-t, r.Min.Y, r.Max.X, r.Max.Y), g)
}

// textAt draws one line of text vertically centred in a band at y..y+h,
// starting at x; returns the width.
func (m *Model) textAt(img *image.Gray, x, y, h, px int, s string, g uint8) int {
	return m.f.Draw(img, image.Pt(x, y+(h-m.f.LineBox(px))/2), px, s, g)
}

// textCentered draws one line centred in r.
func (m *Model) textCentered(img *image.Gray, r image.Rectangle, px int, s string, g uint8) {
	w := m.f.Measure(px, s)
	m.textAt(img, r.Min.X+(r.Dx()-w)/2, r.Min.Y, r.Dy(), px, s, g)
}

// paragraph wraps s into width w at (x, y) and returns the height used.
// align: 0 left, 1 centre.
func (m *Model) paragraph(img *image.Gray, x, y, w, px int, s string, g uint8, lineH float64, align int) int {
	lh := int(float64(px)*lineH + 0.5)
	lines := m.f.Wrap(px, s, w)
	for i, l := range lines {
		lx := x
		if align == 1 {
			lx = x + (w-m.f.Measure(px, l))/2
		}
		m.f.Draw(img, image.Pt(lx, y+i*lh), px, l, g)
	}
	return len(lines) * lh
}

// button draws a button with a tap target labelled by its text.
func (m *Model) button(img *image.Gray, r image.Rectangle, label string, primary bool, do func()) {
	m.buttonPx(img, r, label, btnFont, primary, do)
}

func (m *Model) buttonPx(img *image.Gray, r image.Rectangle, label string, px int, primary bool, do func()) {
	if primary {
		fill(img, r, Black)
		m.textCentered(img, r, px, label, White)
	} else {
		fill(img, r, White)
		outline(img, r, border, Black)
		m.textCentered(img, r, px, label, Black)
	}
	m.on(r, label, do)
}

// btnW is a button just wide enough for its label.
func (m *Model) btnW(label string) int { return m.f.Measure(btnFont, label) + 40 }

// fitOneLine shrinks px until s fits in w (down to min).
func (m *Model) fitOneLine(s string, w, px, min int) int {
	for px > min && m.f.Measure(px, s) > w {
		px--
	}
	return px
}

// elideLeft drops leading characters until s fits w, marking the cut.
func (m *Model) elideLeft(s string, w, px int) string {
	if m.f.Measure(px, s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && m.f.Measure(px, "…"+string(r)) > w {
		r = r[1:]
	}
	return "…" + string(r)
}

// itemImage loads a radical image (a file:// URL from core) scaled to fit
// size×size, composited on white. nil if it cannot be shown (e.g. SVG).
func (m *Model) itemImage(src string, size int) *image.Gray {
	key := fmt.Sprintf("%s@%d", src, size)
	if img, ok := m.images[key]; ok {
		return img
	}
	var out *image.Gray
	if u, err := url.Parse(src); err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".png") {
		if f, err := os.Open(u.Path); err == nil {
			if pic, err := png.Decode(f); err == nil {
				b := pic.Bounds()
				w, h := size, size
				if b.Dx() > b.Dy() {
					h = size * b.Dy() / b.Dx()
				} else {
					w = size * b.Dx() / b.Dy()
				}
				out = image.NewGray(image.Rect(0, 0, w, h))
				fill(out, out.Bounds(), White)
				xdraw.CatmullRom.Scale(out, out.Bounds(), pic, b, xdraw.Over, nil)
			}
			f.Close()
		}
	}
	m.images[key] = out
	return out
}

// drawItem draws an item's characters (or radical image) centred in r at
// up to px, or a note if neither is available.
func (m *Model) drawItem(img *image.Gray, r image.Rectangle, chars, image_ string, px int) {
	if chars != "" {
		n := len([]rune(chars))
		px = min(px, (r.Dx()-20)/max(1, n))
		m.textCentered(img, r, px, chars, Black)
		return
	}
	if pic := m.itemImage(image_, min(px, r.Dy())); pic != nil {
		at := image.Pt(r.Min.X+(r.Dx()-pic.Bounds().Dx())/2, r.Min.Y+(r.Dy()-pic.Bounds().Dy())/2)
		xdraw.Draw(img, pic.Bounds().Add(at), pic, image.Point{}, xdraw.Src)
		return
	}
	if r.Dx() < 300 { // a list row: a small gray box, not a sentence
		s := min(px, r.Dx(), r.Dy()) * 2 / 3
		outline(img, rect(r.Min.X+(r.Dx()-s)/2, r.Min.Y+(r.Dy()-s)/2, s, s), border, Faint)
		return
	}
	m.textCentered(img, r, 20, "(radical image unavailable)", Gray)
}
