package ui

import (
	"image"
	"testing"
)

func TestDiff(t *testing.T) {
	a := image.NewGray(image.Rect(0, 0, 100, 50))
	b := image.NewGray(image.Rect(0, 0, 100, 50))
	if r := Diff(a, b); !r.Empty() {
		t.Fatalf("identical frames differ in %v", r)
	}
	b.Pix[b.PixOffset(10, 5)] = 0xFF
	b.Pix[b.PixOffset(40, 30)] = 0x80
	if r := Diff(a, b); r != image.Rect(10, 5, 41, 31) {
		t.Fatalf("Diff = %v", r)
	}
	if r := Diff(nil, b); r != b.Bounds() {
		t.Fatalf("Diff from nothing = %v", r)
	}
}

func TestRefreshPolicy(t *testing.T) {
	var p Refresher
	p.FlashEvery = 3
	if p.Flash("home/", "home/") {
		t.Fatal("same page flashed")
	}
	if !p.Flash("question/", "wrong/") {
		t.Fatal("opening the answer sheet did not flash")
	}
	if p.Flash("wrong/", "question/") {
		t.Fatal("leaving the answer sheet flashed")
	}
	// Every FlashEvery-th page change flashes, to clear ghosting.
	got := []bool{p.Flash("question/", "correct/"), p.Flash("correct/", "question/"), p.Flash("question/", "correct/")}
	if got[0] || !got[1] || got[2] {
		t.Fatalf("page change flashes = %v, want [false true false]", got)
	}
}
