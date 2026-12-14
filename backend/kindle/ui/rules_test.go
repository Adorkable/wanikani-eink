package ui

import (
	"testing"

	"github.com/Adorkable/rmwani-kani/backend/core"
)

// Cases ported from app/test/viewrules.test.mjs.

func TestBandStyles(t *testing.T) {
	meaning := BandStyle("Kanji", "meaning")
	kanji := BandStyle("Kanji", "reading")
	vocab := BandStyle("Vocabulary", "reading")
	if meaning != (Band{Fill: White, Text: Black, Outline: true}) {
		t.Errorf("meaning = %+v", meaning)
	}
	if kanji != (Band{Fill: 0xB4, Text: Black}) {
		t.Errorf("kanji reading = %+v", kanji)
	}
	if vocab != (Band{Fill: Black, Text: White}) {
		t.Errorf("vocab reading = %+v", vocab)
	}
	if BandStyle("Radical", "meaning") != meaning || BandStyle("Vocabulary", "meaning") != meaning {
		t.Error("meaning bands differ by type")
	}
	if BandStyle("Kana Vocabulary", "reading") != vocab {
		t.Error("kana vocabulary reading band")
	}
}

var school = &core.ItemView{Type: "Vocabulary", Characters: "学校"}

func q(f func(v *core.View)) *core.View {
	v := &core.View{Screen: "question", Ask: "meaning", Item: school}
	if f != nil {
		f(v)
	}
	return v
}

func TestRerenderKeepsInput(t *testing.T) {
	prev := q(func(v *core.View) { v.Notice = "Close enough: School" })
	if ClearsInput(prev, q(func(v *core.View) { v.Notice = "Close enough: School"; v.Pending = 1 }), false) {
		t.Error("same question with notice cleared input")
	}
	if ClearsInput(q(nil), q(func(v *core.View) { v.Pending = 2 }), false) {
		t.Error("pending change cleared input")
	}
	// A copy of the same item (new pointer) is still the same question.
	if ClearsInput(q(nil), q(func(v *core.View) { c := *school; v.Item = &c }), false) {
		t.Error("equal item cleared input")
	}
}

func TestNewQuestionClearsInput(t *testing.T) {
	if !ClearsInput(q(nil), q(func(v *core.View) { v.Ask = "reading" }), false) {
		t.Error("ask change")
	}
	if !ClearsInput(q(nil), q(func(v *core.View) { v.Item = &core.ItemView{Type: "Vocabulary", Characters: "一"} }), false) {
		t.Error("item change")
	}
	if !ClearsInput(&core.View{Screen: "wrong"}, q(func(v *core.View) { v.Notice = "Undone. Try again." }), false) {
		t.Error("from wrong")
	}
	rq := q(func(v *core.View) { v.Ask = "reading" })
	if !ClearsInput(rq, q(func(v *core.View) { v.Ask = "reading"; v.Notice = "Right reading, but…" }), true) {
		t.Error("retry reply")
	}
	if ClearsInput(q(nil), &core.View{Screen: "wrong"}, true) {
		t.Error("non-question view cleared input")
	}
}

func TestOpensSheet(t *testing.T) {
	if !OpensSheet(q(nil), &core.View{Screen: "wrong"}) {
		t.Error("question -> wrong")
	}
	if OpensSheet(&core.View{Screen: "wrong"}, &core.View{Screen: "wrong", Toast: "x"}) {
		t.Error("wrong -> wrong")
	}
}
