package ui

import "image"

// Diff is the bounding box of pixels that differ between two frames of the
// same size (all of next if there is no previous frame).
func Diff(prev, next *image.Gray) image.Rectangle {
	if prev == nil || prev.Bounds() != next.Bounds() {
		return next.Bounds()
	}
	b := next.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		pr := prev.Pix[prev.PixOffset(b.Min.X, y) : prev.PixOffset(b.Max.X-1, y)+1]
		nr := next.Pix[next.PixOffset(b.Min.X, y) : next.PixOffset(b.Max.X-1, y)+1]
		if string(pr) == string(nr) {
			continue
		}
		minY, maxY = min(minY, y), y
		for x := range nr {
			if pr[x] != nr[x] {
				minX = min(minX, b.Min.X+x)
				break
			}
		}
		for x := len(nr) - 1; x >= 0; x-- {
			if pr[x] != nr[x] {
				maxX = max(maxX, b.Min.X+x)
				break
			}
		}
	}
	if maxY < minY {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// Refresher decides when an update should flash the panel (a full GC16
// refresh) to clear e-ink ghosting: on opening the answer sheet, and on
// every FlashEvery-th page change. Pages are "screen/overlay" keys.
type Refresher struct {
	FlashEvery int
	changes    int
}

func (p *Refresher) Flash(prevPage, nextPage string) bool {
	if prevPage == nextPage {
		return false
	}
	if isSheet(nextPage) && !isSheet(prevPage) {
		p.changes = 0
		return true
	}
	p.changes++
	if p.FlashEvery > 0 && p.changes >= p.FlashEvery {
		p.changes = 0
		return true
	}
	return false
}

func isSheet(page string) bool { return page == "wrong/" }

// Page is the current page key for Refresher.
func (m *Model) Page() string { return m.view.Screen + "/" + m.overlay }
