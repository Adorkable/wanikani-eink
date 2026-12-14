package ui

import (
	"image"
	"reflect"
	"strings"
	"testing"
)

const fontPath = "../../../app/fonts/NotoSansJP-Regular.otf"

func testFonts(t *testing.T) *Fonts {
	t.Helper()
	f, err := LoadFont(fontPath)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestMeasureGrowsWithText(t *testing.T) {
	f := testFonts(t)
	a, b := f.Measure(30, "abc"), f.Measure(30, "abcabc")
	if a <= 0 || b <= a {
		t.Fatalf("Measure abc=%d abcabc=%d", a, b)
	}
	if k := f.Measure(40, "学"); k < 36 || k > 44 {
		t.Fatalf("a 40px kanji is %d wide, want ~40", k)
	}
}

func TestWrapLatinBreaksAtSpaces(t *testing.T) {
	f := testFonts(t)
	w := f.Measure(30, "one two")
	lines := f.Wrap(30, "one two three four", w)
	if strings.Join(lines, "|") != "one two|three|four" && strings.Join(lines, "|") != "one two|three four" {
		t.Fatalf("lines = %q", lines)
	}
	for _, l := range lines {
		if f.Measure(30, l) > w {
			t.Fatalf("line %q wider than %d", l, w)
		}
	}
}

func TestWrapJapaneseBreaksAnywhere(t *testing.T) {
	f := testFonts(t)
	lines := f.Wrap(40, "学校に行きます", f.Measure(40, "学校に"))
	if strings.Join(lines, "") != "学校に行きます" || len(lines) != 3 {
		t.Fatalf("lines = %q", lines)
	}
}

func TestWrapHonoursNewlinesAndLongWords(t *testing.T) {
	f := testFonts(t)
	lines := f.Wrap(30, "a\nb", 500)
	if !reflect.DeepEqual(lines, []string{"a", "b"}) {
		t.Fatalf("newline lines = %q", lines)
	}
	long := strings.Repeat("x", 40)
	lines = f.Wrap(30, long, f.Measure(30, "xxxxxxxxxx"))
	if strings.Join(lines, "") != long || len(lines) < 4 {
		t.Fatalf("long word lines = %q", lines)
	}
}

func TestParseStyled(t *testing.T) {
	got := ParseStyled("The <b>tree</b> &amp; <u>き</u><br>&lt;ok&gt; &quot;x&quot; &apos;", Black)
	want := []Span{
		{Text: "The ", Color: Black},
		{Text: "tree", Bold: true, Color: Black},
		{Text: " & ", Color: Black},
		{Text: "き", Under: true, Color: Black},
		{Text: "\n", Color: Black},
		{Text: `<ok> "x" '`, Color: Black},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseStyled =\n%+v\nwant\n%+v", got, want)
	}
}

func TestFitShrinksThenTruncates(t *testing.T) {
	f := testFonts(t)
	spans := ParseStyled(strings.Repeat("word ", 20), Black)
	box := image.Pt(400, 200)
	fit := f.Fit(spans, box, 40, 20, 1.15)
	if fit.Px >= 40 || fit.Px < 20 || fit.Truncated {
		t.Fatalf("medium text: px=%d truncated=%v", fit.Px, fit.Truncated)
	}
	if fit.Height() > box.Y {
		t.Fatalf("fit height %d > %d", fit.Height(), box.Y)
	}
	big := f.Fit(ParseStyled(strings.Repeat("word ", 400), Black), box, 40, 20, 1.15)
	if big.Px != 20 || !big.Truncated || big.Height() > box.Y {
		t.Fatalf("huge text: px=%d truncated=%v h=%d", big.Px, big.Truncated, big.Height())
	}
	small := f.Fit(ParseStyled("hi", Black), box, 40, 20, 1.15)
	if small.Px != 40 || small.Truncated {
		t.Fatalf("short text: px=%d", small.Px)
	}
}

func TestDrawPutsInkInsideBox(t *testing.T) {
	f := testFonts(t)
	img := image.NewGray(image.Rect(0, 0, 200, 60))
	fill(img, img.Bounds(), White)
	f.Draw(img, image.Pt(10, 10), 30, "学校", Black)
	ink := 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 200; x++ {
			if img.GrayAt(x, y).Y < 0x80 {
				ink++
				if x < 10 || y < 10 || y > 50 {
					t.Fatalf("ink outside the text box at %d,%d", x, y)
				}
			}
		}
	}
	if ink < 50 {
		t.Fatalf("only %d dark pixels", ink)
	}
}
