package ui

import (
	"image"
	"math"
	"strings"
)

// Keyboard geometry: four rows at the bottom of the screen.
const (
	kbGap    = 6
	kbKeyH   = 72
	kbMargin = 12
	kbH      = 4*kbKeyH + 3*kbGap
)

// keyboardTop is where the keyboard starts.
func (m *Model) keyboardTop() int { return m.H - kbMargin - kbH }

// kbSpec says what a keyboard is for.
type kbSpec struct {
	full       bool // notes and tokens: Shift and ?123
	enterLabel string
	canSubmit  bool
	typed      func(string)
	backspace  func()
	onEnter    func()
}

type key struct {
	label, value string
	span         float64
	dark         bool
	px           int
	hit          func()
}

// keyboard draws the on-screen keyboard (a port of Keyboard.qml); keys
// are tap targets labelled "key:<label>".
func (m *Model) keyboard(img *image.Gray, k kbSpec) {
	w := m.W - 2*kbMargin
	keyW := float64(w-kbGap*11) / 10
	upper := k.full && m.keyset == "abc" && m.shift
	press := func(ch string) {
		if upper {
			ch = strings.ToUpper(ch)
			m.shift = false
		}
		k.typed(ch)
	}
	letters := func(s string) []key {
		var ks []key
		for _, r := range s {
			l := string(r)
			if upper {
				l = strings.ToUpper(l)
			}
			ks = append(ks, key{label: l, value: string(r), span: 1})
		}
		return ks
	}
	sym := m.keyset == "sym"
	var rows [4][]key
	if sym {
		rows[0], rows[1] = letters("1234567890"), letters(`-/:;()&@"`)
	} else {
		rows[0], rows[1] = letters("qwertyuiop"), letters("asdfghjkl")
	}
	if k.full && !sym {
		rows[2] = append(rows[2], key{label: "⇧", span: 1, dark: m.shift, hit: func() { m.shift = !m.shift }})
	}
	if sym {
		rows[2] = append(rows[2], letters(".,?!'#%+=")...)
	} else {
		rows[2] = append(rows[2], letters("zxcvbnm")...)
		rows[2] = append(rows[2], key{label: "-", value: "-", span: 1})
	}
	if !k.full {
		rows[2] = append(rows[2], key{label: "'", value: "'", span: 1})
	}
	if k.full {
		l := "?123"
		if sym {
			l = "ABC"
		}
		rows[3] = append(rows[3], key{label: l, span: 2, px: 20, hit: func() {
			if m.keyset == "sym" {
				m.keyset = "abc"
			} else {
				m.keyset = "sym"
			}
			m.shift = false
		}})
	}
	spaceSpan, enterSpan := 4.0, 3.0
	if k.full {
		spaceSpan, enterSpan = 3, 2
	}
	rows[3] = append(rows[3],
		key{label: "← delete", span: 2, px: 20, hit: k.backspace},
		key{label: "space", value: " ", span: spaceSpan, px: 20},
		key{label: k.enterLabel, span: enterSpan, px: 22, dark: true, hit: k.onEnter},
	)

	y := m.keyboardTop()
	for _, row := range rows {
		total := 0.0
		for i, kk := range row {
			total += keyW*kk.span + float64(kbGap)*(math.Ceil(kk.span)-1)
			if i > 0 {
				total += kbGap
			}
		}
		x := float64(m.W)/2 - total/2
		for _, kk := range row {
			kw := keyW*kk.span + float64(kbGap)*(math.Ceil(kk.span)-1)
			r := image.Rect(int(x+0.5), y, int(x+kw+0.5), y+kbKeyH)
			px := kk.px
			if px == 0 {
				px = 32
			}
			dim := kk.label == k.enterLabel && !k.canSubmit
			switch {
			case dim:
				fill(img, r, 0xB4)
				m.textCentered(img, r, px, kk.label, White)
			case kk.dark:
				fill(img, r, Black)
				m.textCentered(img, r, px, kk.label, White)
			default:
				fill(img, r, White)
				outline(img, r, border, Black)
				m.textCentered(img, r, px, kk.label, Black)
			}
			kk := kk
			name := kk.label // targets are named by what they type (not the shifted label)
			if kk.value != "" && kk.value != " " {
				name = kk.value
			}
			m.on(r, "key:"+name, func() {
				if kk.value != "" {
					press(kk.value)
				} else if kk.hit != nil {
					kk.hit()
				}
			})
			x += kw + kbGap
		}
		y += kbKeyH + kbGap
	}
}
