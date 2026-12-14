package core

import (
	"fmt"
	"math/rand"
	"testing"
)

func newTestSession(subjects ...*Subject) *Session {
	var items []*Item
	for i, s := range subjects {
		items = append(items, &Item{AssignmentID: 100 + i, Subject: s})
	}
	return NewSession(items, rand.New(rand.NewSource(1)))
}

func radicalGround() *Subject {
	return &Subject{Object: "radical", Characters: "一", Meanings: []Meaning{{"Ground", true, true}}}
}

func answerFor(it *Item) string {
	if it.Ask() == "meaning" {
		return it.Subject.AcceptedMeanings()[0]
	}
	return it.Subject.AcceptedReadings()[0]
}

func TestSessionAllCorrect(t *testing.T) {
	s := newTestSession(kanjiOne(), vocabSchool(), radicalGround())
	var completed []*Completed
	for steps := 0; s.Current() != nil; steps++ {
		if steps > 10 {
			t.Fatal("session did not finish")
		}
		it := s.Current()
		res, c := s.Answer(answerFor(it))
		if res.Verdict != Correct {
			t.Fatalf("expected correct, got %v", res)
		}
		if c != nil {
			completed = append(completed, c)
		}
	}
	// kanji 2 + vocab 2 + radical 1 questions = 5 steps; 3 items.
	if len(completed) != 3 || s.Done() != 3 {
		t.Fatalf("completed %d items, done %d", len(completed), s.Done())
	}
	for _, c := range completed {
		if c.WrongMeaning != 0 || c.WrongReading != 0 {
			t.Errorf("unexpected wrong counts %+v", c)
		}
	}
}

func TestSessionWrongRequeuesAndCounts(t *testing.T) {
	s := newTestSession(vocabSchool())
	if s.Current().Ask() != "meaning" {
		t.Fatal("meaning should be asked first")
	}
	res, _ := s.Answer("banana")
	if res.Verdict != Incorrect || s.Showing() == nil {
		t.Fatalf("expected incorrect with wrong screen, got %v", res)
	}
	// Answers are ignored while the wrong screen is up.
	if res, _ := s.Answer("school"); res.Verdict != Retry {
		t.Fatal("answer accepted while wrong screen showing")
	}
	s.Next()
	s.Answer("school")
	_, c := s.Answer("がっこう")
	if c == nil || c.WrongMeaning != 1 || c.WrongReading != 0 {
		t.Fatalf("completed = %+v", c)
	}
}

func TestSessionUndo(t *testing.T) {
	s := newTestSession(kanjiOne(), vocabSchool(), radicalGround())
	first := s.Current()
	s.Answer("zzzzzz")
	if s.Current() == first {
		t.Fatal("wrong item should move back in the queue")
	}
	if !s.Undo() {
		t.Fatal("undo failed")
	}
	if s.Current() != first || first.WrongMeaning != 0 || first.WrongReading != 0 || s.Showing() != nil {
		t.Fatal("undo did not restore state")
	}
	if s.Undo() {
		t.Fatal("second undo should do nothing")
	}
}

func manyRadicals(n int) []*Subject {
	var out []*Subject
	for i := 0; i < n; i++ {
		out = append(out, &Subject{ID: i + 1, Object: "radical", Characters: string(rune('A' + i)),
			Meanings: []Meaning{{fmt.Sprintf("r%d", i), true, true}}})
	}
	return out
}

func TestSkipMovesBackWithoutPenalty(t *testing.T) {
	s := newTestSession(manyRadicals(6)...)
	first := s.Current()
	if !s.Skip() {
		t.Fatal("skip refused")
	}
	if s.Current() == first || first.WrongMeaning != 0 || s.Remaining() != 6 {
		t.Fatal("skip did not move the item back cleanly")
	}
}

func TestSkipLastItemNoop(t *testing.T) {
	s := newTestSession(radicalGround())
	if s.Skip() {
		t.Fatal("skip of the only item should do nothing")
	}
}

func TestWrapUpKeepsOnlyInPlay(t *testing.T) {
	subs := append(manyRadicals(3), vocabSchool(), kanjiOne())
	s := newTestSession(subs...)
	// Miss whatever comes first; answer the meaning of the vocab / kanji when it shows.
	missed := s.Current()
	s.Answer("zzzzzz")
	s.Next()
	var half *Item
	for steps := 0; half == nil && steps < 20; steps++ {
		it := s.Current()
		if it != missed && it.Subject.HasReading() && it.NeedMeaning {
			s.Answer(answerFor(it))
			half = it
			break
		}
		s.Skip()
	}
	if half == nil {
		t.Fatal("never saw a two-question item")
	}
	current := s.Current()
	s.WrapUp()
	if !s.WrappingUp() {
		t.Fatal("not wrapping up")
	}
	allowed := map[*Item]bool{missed: true, half: true, current: true}
	for _, it := range s.queue {
		if !allowed[it] {
			t.Fatalf("untouched item %s still queued", it.Subject.Characters)
		}
	}
	for steps := 0; s.Current() != nil; steps++ {
		if steps > 20 {
			t.Fatal("wrap-up never finished")
		}
		s.Answer(answerFor(s.Current()))
	}
}

func TestSkipDuringWrapUpDropsUntouched(t *testing.T) {
	s := newTestSession(manyRadicals(4)...)
	s.WrapUp()
	if s.Remaining() != 1 {
		t.Fatalf("remaining = %d, want just the item on screen", s.Remaining())
	}
	if !s.Skip() || s.Current() != nil {
		t.Fatal("skipping an untouched item during wrap-up should drop it")
	}
}

func TestWrapUpOnWrongSheetSurvivesUndo(t *testing.T) {
	s := newTestSession(manyRadicals(5)...)
	missed := s.Current()
	s.Answer("zzzzzz") // wrong sheet is up
	s.WrapUp()
	if s.Remaining() != 1 {
		t.Fatalf("remaining after wrap-up = %d, want only the missed item", s.Remaining())
	}
	s.Undo()
	if s.Remaining() != 1 || s.Current() != missed || !s.WrappingUp() {
		t.Fatalf("undo brought back untouched items: remaining = %d", s.Remaining())
	}
}

func TestRegradeAfterSynonym(t *testing.T) {
	s := newTestSession(vocabSchool())
	s.Answer("pupil")
	if s.Showing() == nil {
		t.Fatal("expected wrong state")
	}
	s.Current() // still the same single item
	s.wrong.item.Subject.Synonyms = append(s.wrong.item.Subject.Synonyms, "pupil")
	res, _, ok := s.Regrade()
	if !ok || res.Verdict != Correct {
		t.Fatalf("regrade = %v %v", res, ok)
	}
	it := s.Current()
	if it.NeedMeaning || it.WrongMeaning != 0 || s.Showing() != nil {
		t.Fatalf("item after regrade = %+v", it)
	}
}

func TestRegradeNoMatch(t *testing.T) {
	s := newTestSession(vocabSchool())
	s.Answer("pupil")
	s.wrong.item.Subject.Synonyms = append(s.wrong.item.Subject.Synonyms, "student")
	if _, _, ok := s.Regrade(); ok {
		t.Fatal("regrade with a non-matching synonym")
	}
	if s.Showing() == nil || s.wrong.item.WrongMeaning != 1 {
		t.Fatal("wrong state changed")
	}
}

func TestSessionRetryDoesNotCount(t *testing.T) {
	s := newTestSession(kanjiOne())
	s.Answer("one")
	res, _ := s.Answer("ひと")
	if res.Verdict != Retry || s.Current().WrongReading != 0 {
		t.Fatalf("retry counted: %v", res)
	}
}
