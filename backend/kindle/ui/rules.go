package ui

import "github.com/Adorkable/rmwani-kani/backend/core"

// Gray levels (0 black, 255 white).
const (
	Black uint8 = 0x00
	Gray  uint8 = 0x55 // secondary text
	Faint uint8 = 0x99 // placeholders
	White uint8 = 0xFF
)

// How the frontend reacts to a new view; a port of app/qml/viewrules.js.

// ClearsInput: should the typed answer be wiped? Only when the question
// changes, or when this view replies to the answer just sent (waiting) and
// carries a notice (retry). Background re-renders keep what is typed.
func ClearsInput(prev, next *core.View, waiting bool) bool {
	if next.Screen != "question" {
		return false
	}
	if prev.Screen != "question" || next.Ask != prev.Ask {
		return true
	}
	if !sameItem(prev.Item, next.Item) {
		return true
	}
	return waiting && next.Notice != ""
}

func sameItem(a, b *core.ItemView) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// OpensSheet: is this a new wrong-answer sheet (not a re-render of one)?
func OpensSheet(prev, next *core.View) bool {
	return next.Screen == "wrong" && prev.Screen != "wrong"
}

// Band is the question band's look.
type Band struct {
	Fill, Text uint8
	Outline    bool
}

// BandStyle: three distinct grays so the question type shows at a glance:
// meaning = white with an outline, kanji reading = light gray, vocabulary
// reading = black.
func BandStyle(typ, ask string) Band {
	switch {
	case ask != "reading":
		return Band{Fill: White, Text: Black, Outline: true}
	case typ == "Kanji":
		return Band{Fill: 0xB4, Text: Black}
	default:
		return Band{Fill: Black, Text: White}
	}
}
