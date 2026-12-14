package core

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type fakeAPI struct {
	reviewErr error
	editErrs  []error // returned in order, then nil
	reviews   []Completed
	edits     []StudyMaterial
	nextID    int
}

func (f *fakeAPI) SubmitReview(c Completed) error {
	if f.reviewErr != nil {
		return f.reviewErr
	}
	f.reviews = append(f.reviews, c)
	return nil
}

func (f *fakeAPI) UpsertStudyMaterial(m StudyMaterial) (int, error) {
	if len(f.editErrs) > 0 {
		err := f.editErrs[0]
		f.editErrs = f.editErrs[1:]
		if err != nil {
			return 0, err
		}
	}
	f.edits = append(f.edits, m)
	if m.ID == 0 {
		f.nextID++
		return 1000 + f.nextID, nil
	}
	return m.ID, nil
}

func TestSubmitterKeepsReviewsUntilSent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pending.json")
	api := &fakeAPI{reviewErr: fmt.Errorf("network: down")}
	s := NewSubmitter(p, api, SubmitHooks{})
	s.AddReview(Completed{AssignmentID: 9})
	s.drain()
	if s.Count() != 1 {
		t.Fatal("review dropped after failure")
	}
	// A new process picks the review up from disk.
	api.reviewErr = nil
	s2 := NewSubmitter(p, api, SubmitHooks{})
	s2.drain()
	if len(api.reviews) != 1 || api.reviews[0].AssignmentID != 9 || s2.Count() != 0 {
		t.Fatalf("sent = %v", api.reviews)
	}
}

func TestSubmitterLoadsV1PendingArray(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pending.json")
	os.WriteFile(p, []byte(`[{"assignment_id":5,"incorrect_meaning_answers":1,"incorrect_reading_answers":0}]`), 0o600)
	api := &fakeAPI{}
	s := NewSubmitter(p, api, SubmitHooks{})
	if s.Count() != 1 {
		t.Fatalf("count = %d", s.Count())
	}
	s.drain()
	if len(api.reviews) != 1 || api.reviews[0].AssignmentID != 5 || api.reviews[0].WrongMeaning != 1 {
		t.Fatalf("reviews = %v", api.reviews)
	}
}

func TestEditFailureDoesNotBlockReviews(t *testing.T) {
	api := &fakeAPI{editErrs: []error{fmt.Errorf("network: down")}}
	s := NewSubmitter(filepath.Join(t.TempDir(), "p.json"), api, SubmitHooks{})
	s.AddEdit(EditOp{After: StudyMaterial{SubjectID: 1, MeaningNote: "x"}})
	s.AddReview(Completed{AssignmentID: 3})
	s.drain()
	if len(api.reviews) != 1 {
		t.Fatal("review blocked by failing edit")
	}
	if s.Count() != 1 {
		t.Fatalf("edit should stay queued, count = %d", s.Count())
	}
}

func TestEditRejectedCallsHook(t *testing.T) {
	api := &fakeAPI{editErrs: []error{ErrForbidden}}
	var got EditOp
	var gotErr error
	s := NewSubmitter(filepath.Join(t.TempDir(), "p.json"), api, SubmitHooks{
		Rejected: func(op EditOp, err error) { got, gotErr = op, err },
	})
	op := EditOp{Before: StudyMaterial{SubjectID: 1}, After: StudyMaterial{SubjectID: 1, Synonyms: []string{"a"}}}
	s.AddEdit(op)
	s.drain()
	if gotErr != ErrForbidden || got.After.Synonyms[0] != "a" || s.Count() != 0 {
		t.Fatalf("hook got %+v %v, count %d", got, gotErr, s.Count())
	}
}

func TestSecondEditUsesIDFromFirstPost(t *testing.T) {
	api := &fakeAPI{}
	var learned [2]int
	s := NewSubmitter(filepath.Join(t.TempDir(), "p.json"), api, SubmitHooks{
		MaterialID: func(subject, id int) { learned = [2]int{subject, id} },
	})
	s.AddEdit(EditOp{After: StudyMaterial{SubjectID: 7, MeaningNote: "one"}})
	s.AddEdit(EditOp{After: StudyMaterial{SubjectID: 7, MeaningNote: "two"}})
	s.drain()
	if len(api.edits) != 2 || api.edits[0].ID != 0 || api.edits[1].ID != 1001 {
		t.Fatalf("edits = %+v", api.edits)
	}
	if learned != [2]int{7, 1001} {
		t.Fatalf("learned = %v", learned)
	}
}
