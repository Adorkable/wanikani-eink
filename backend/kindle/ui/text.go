package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Fonts renders one OpenType font at any pixel size (faces are cached).
type Fonts struct {
	f     *opentype.Font
	faces map[int]font.Face
}

func LoadFont(path string) (*Fonts, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &Fonts{f: f, faces: map[int]font.Face{}}, nil
}

func (fs *Fonts) face(px int) font.Face {
	if f, ok := fs.faces[px]; ok {
		return f
	}
	f, err := opentype.NewFace(fs.f, &opentype.FaceOptions{Size: float64(px), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err) // only fails for invalid options
	}
	fs.faces[px] = f
	return f
}

// Measure is the advance width of s at px.
func (fs *Fonts) Measure(px int, s string) int {
	return font.MeasureString(fs.face(px), s).Ceil()
}

// Draw draws s with its line box's top-left at p and returns its width.
func (fs *Fonts) Draw(img *image.Gray, p image.Point, px int, s string, g uint8) int {
	f := fs.face(px)
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{g}), Face: f,
		Dot: fixed.P(p.X, p.Y+f.Metrics().Ascent.Ceil())}
	d.DrawString(s)
	return (d.Dot.X - fixed.I(p.X)).Ceil()
}

// LineBox is the height of one line of text at px (ascent + descent).
func (fs *Fonts) LineBox(px int) int {
	m := fs.face(px).Metrics()
	return (m.Ascent + m.Descent).Ceil()
}

func fill(img *image.Gray, r image.Rectangle, g uint8) {
	draw.Draw(img, r, image.NewUniform(color.Gray{g}), image.Point{}, draw.Src)
}

// ---- Styled text ------------------------------------------------------

// Span is a run of text in one style. Text "\n" is a line break.
type Span struct {
	Text        string
	Bold, Under bool
	Color       uint8
}

var unescape = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&#39;", "'", "&amp;", "&")

// ParseStyled reads the StyledText subset core produces for notes and
// mnemonics: <b> <u> <br> and the basic entities.
func ParseStyled(s string, g uint8) []Span {
	var out []Span
	var bold, under bool
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			t := unescape.Replace(cur.String())
			if n := len(out); n > 0 && out[n-1].Text != "\n" && out[n-1].Bold == bold && out[n-1].Under == under {
				out[n-1].Text += t
			} else {
				out = append(out, Span{Text: t, Bold: bold, Under: under, Color: g})
			}
			cur.Reset()
		}
	}
	for len(s) > 0 {
		if s[0] == '<' {
			if end := strings.IndexByte(s, '>'); end > 0 {
				tag := strings.ToLower(s[1:end])
				known := true
				switch tag {
				case "b":
					flush()
					bold = true
				case "/b":
					flush()
					bold = false
				case "u":
					flush()
					under = true
				case "/u":
					flush()
					under = false
				case "br", "br/", "br /":
					flush()
					out = append(out, Span{Text: "\n", Color: g})
				default:
					known = false
				}
				if known {
					s = s[end+1:]
					continue
				}
			}
		}
		_, n := utf8.DecodeRuneInString(s)
		cur.WriteString(s[:n])
		s = s[n:]
	}
	flush()
	return out
}

// piece is a laid-out fragment of one line.
type piece struct {
	Span
	X int
}

type token struct {
	text  string
	span  int
	space bool
	brk   bool
}

func isCJK(r rune) bool { return r >= 0x2E80 }

// tokenize splits spans into words, spaces, single CJK characters and
// breaks: the units a line may be broken between.
func tokenize(spans []Span) []token {
	var toks []token
	for i, sp := range spans {
		if sp.Text == "\n" {
			toks = append(toks, token{span: i, brk: true})
			continue
		}
		var word strings.Builder
		endWord := func() {
			if word.Len() > 0 {
				toks = append(toks, token{text: word.String(), span: i})
				word.Reset()
			}
		}
		for _, r := range sp.Text {
			switch {
			case r == '\n':
				endWord()
				toks = append(toks, token{span: i, brk: true})
			case r == ' ':
				endWord()
				toks = append(toks, token{text: " ", span: i, space: true})
			case isCJK(r):
				endWord()
				toks = append(toks, token{text: string(r), span: i})
			default:
				word.WriteRune(r)
			}
		}
		endWord()
	}
	return toks
}

// layout wraps spans into lines no wider than maxW.
func (fs *Fonts) layout(px int, spans []Span, maxW int) [][]piece {
	face := fs.face(px)
	limit := fixed.I(maxW)
	var lines [][]piece
	var line []piece
	var x fixed.Int26_6
	newLine := func() {
		// drop trailing spaces
		for len(line) > 0 {
			k := len(line) - 1
			line[k].Text = strings.TrimRight(line[k].Text, " ")
			if line[k].Text != "" {
				break
			}
			line = line[:k]
		}
		lines = append(lines, line)
		line, x = nil, 0
	}
	add := func(t string, sp Span, w fixed.Int26_6) {
		if n := len(line); n > 0 && line[n-1].Span.Bold == sp.Bold && line[n-1].Under == sp.Under && line[n-1].Color == sp.Color {
			line[n-1].Text += t
		} else {
			p := piece{Span: sp, X: x.Round()}
			p.Text = t
			line = append(line, p)
		}
		x += w
	}
	for _, tk := range tokenize(spans) {
		sp := spans[tk.span]
		if tk.brk {
			newLine()
			continue
		}
		if tk.space && x == 0 {
			continue // no leading spaces
		}
		w := font.MeasureString(face, tk.text)
		if x+w > limit && x > 0 && !tk.space {
			newLine()
		}
		if w > limit { // a word wider than the line: break it by character
			for _, r := range tk.text {
				rw := font.MeasureString(face, string(r))
				if x+rw > limit && x > 0 {
					newLine()
				}
				add(string(r), sp, rw)
			}
			continue
		}
		add(tk.text, sp, w)
	}
	if len(line) > 0 || len(lines) == 0 {
		newLine()
	}
	return lines
}

// Wrap breaks plain text into lines no wider than maxW.
func (fs *Fonts) Wrap(px int, s string, maxW int) []string {
	var out []string
	for _, l := range fs.layout(px, []Span{{Text: s}}, maxW) {
		var b strings.Builder
		for _, p := range l {
			b.WriteString(p.Text)
		}
		out = append(out, b.String())
	}
	return out
}

// Fitted is styled text laid out to fit a box.
type Fitted struct {
	Px, LineH int
	Lines     [][]piece
	Truncated bool
}

func (f Fitted) Height() int { return len(f.Lines) * f.LineH }

// Fit lays spans out in box at the largest size from maxPx down to minPx
// that fits; at minPx, extra lines are cut and the last ends in "…".
func (fs *Fonts) Fit(spans []Span, box image.Point, maxPx, minPx int, lineHeight float64) Fitted {
	for px := maxPx; ; px-- {
		lh := int(float64(px)*lineHeight + 0.5)
		lines := fs.layout(px, spans, box.X)
		if len(lines)*lh <= box.Y {
			return Fitted{Px: px, LineH: lh, Lines: lines}
		}
		if px > minPx {
			continue
		}
		n := max(1, box.Y/lh)
		lines = lines[:n]
		last := lines[n-1]
		ell := fs.Measure(px, "…")
		for {
			w := 0
			if k := len(last); k > 0 {
				w = last[k-1].X + fs.Measure(px, last[k-1].Text)
			}
			if w+ell <= box.X || len(last) == 0 {
				break
			}
			k := len(last) - 1
			r := []rune(last[k].Text)
			if len(r) <= 1 {
				last = last[:k]
			} else {
				last[k].Text = string(r[:len(r)-1])
			}
		}
		ep := piece{Span: Span{Text: "…", Color: Black}}
		if k := len(last); k > 0 {
			ep.X = last[k-1].X + fs.Measure(px, last[k-1].Text)
			ep.Color = last[k-1].Color
		}
		lines[n-1] = append(last, ep)
		return Fitted{Px: px, LineH: lh, Lines: lines, Truncated: true}
	}
}

// DrawFitted draws laid-out text with its top-left at p.
func (fs *Fonts) DrawFitted(img *image.Gray, p image.Point, f Fitted) {
	asc := fs.face(f.Px).Metrics().Ascent.Ceil()
	for i, line := range f.Lines {
		y := p.Y + i*f.LineH
		for _, pc := range line {
			w := fs.Draw(img, image.Pt(p.X+pc.X, y), f.Px, pc.Text, pc.Color)
			if pc.Bold {
				fs.Draw(img, image.Pt(p.X+pc.X+1, y), f.Px, pc.Text, pc.Color)
			}
			if pc.Under {
				uy := y + asc + max(2, f.Px/12)
				fill(img, image.Rect(p.X+pc.X, uy, p.X+pc.X+w, uy+max(1, f.Px/20)), pc.Color)
			}
		}
	}
}
