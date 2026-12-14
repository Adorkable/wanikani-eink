package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// EditOp is a change to a subject's study material. Before is kept so a
// refused edit can be rolled back on the tablet.
type EditOp struct {
	Before StudyMaterial `json:"before"`
	After  StudyMaterial `json:"after"`
}

// SubmitAPI is what the submitter needs from the WaniKani client.
type SubmitAPI interface {
	SubmitReview(Completed) error
	UpsertStudyMaterial(StudyMaterial) (int, error)
}

// SubmitHooks are called from the submitter goroutine.
type SubmitHooks struct {
	Changed    func()                     // queue length changed
	MaterialID func(subjectID, id int)    // a new study material was created
	Rejected   func(op EditOp, err error) // WaniKani refused an edit
}

type pendingFile struct {
	Reviews []Completed `json:"reviews"`
	Edits   []EditOp    `json:"edits"`
}

// Submitter sends finished reviews and study-material edits to WaniKani.
// They wait in a file until sent, so lost wifi or a crash loses nothing.
// Reviews and edits are separate lanes: one stuck lane never blocks the other.
type Submitter struct {
	mu      sync.Mutex
	reviews []Completed
	edits   []EditOp
	ids     map[int]int // subject ID -> study material ID learned from POSTs
	path    string
	api     SubmitAPI
	hooks   SubmitHooks
	wake    chan struct{}
	retry   time.Duration
}

func NewSubmitter(path string, api SubmitAPI, hooks SubmitHooks) *Submitter {
	s := &Submitter{path: path, api: api, hooks: hooks, ids: map[int]int{},
		wake: make(chan struct{}, 1), retry: time.Minute}
	data, err := os.ReadFile(path)
	if err == nil {
		if err := s.load(data); err != nil {
			log.Printf("pending file unreadable, keeping it aside: %v", err)
			os.Rename(path, path+".bad")
		}
	}
	return s
}

func (s *Submitter) load(data []byte) error {
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '[' {
		return json.Unmarshal(t, &s.reviews) // v1 format: a bare list of reviews
	}
	var f pendingFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	s.reviews, s.edits = f.Reviews, f.Edits
	return nil
}

func (s *Submitter) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.reviews) + len(s.edits)
}

func (s *Submitter) AddReview(c Completed) {
	s.mu.Lock()
	s.reviews = append(s.reviews, c)
	s.saveLocked()
	s.mu.Unlock()
	s.Kick()
}

func (s *Submitter) AddEdit(op EditOp) {
	s.mu.Lock()
	s.edits = append(s.edits, op)
	s.saveLocked()
	s.mu.Unlock()
	s.Kick()
}

// Kick asks the worker to try again now.
func (s *Submitter) Kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Submitter) saveLocked() {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		log.Printf("save pending: %v", err)
		return
	}
	data, _ := json.Marshal(pendingFile{Reviews: s.reviews, Edits: s.edits})
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		log.Printf("save pending: %v", err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Printf("save pending: %v", err)
	}
}

// Run sends pending work until stop is closed.
func (s *Submitter) Run(stop <-chan struct{}) {
	for {
		s.drain()
		timer := time.NewTimer(s.retry)
		select {
		case <-stop:
			timer.Stop()
			return
		case <-s.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (s *Submitter) changed() {
	if s.hooks.Changed != nil {
		s.hooks.Changed()
	}
}

// drain works both lanes until each is empty or stuck.
func (s *Submitter) drain() {
	s.drainReviews()
	s.drainEdits()
}

func (s *Submitter) drainReviews() {
	for {
		s.mu.Lock()
		if len(s.reviews) == 0 {
			s.mu.Unlock()
			return
		}
		next := s.reviews[0]
		s.mu.Unlock()

		err := s.api.SubmitReview(next)
		var perm *PermanentError
		if err != nil && !errors.As(err, &perm) {
			log.Printf("submit %d failed, will retry: %v", next.AssignmentID, err)
			return
		}
		if err != nil {
			log.Printf("submit %d dropped: %v", next.AssignmentID, err)
		}
		s.mu.Lock()
		s.reviews = s.reviews[1:]
		s.saveLocked()
		s.mu.Unlock()
		s.changed()
	}
}

func (s *Submitter) drainEdits() {
	for {
		s.mu.Lock()
		if len(s.edits) == 0 {
			s.mu.Unlock()
			return
		}
		op := s.edits[0]
		if op.After.ID == 0 {
			op.After.ID = s.ids[op.After.SubjectID]
		}
		s.mu.Unlock()

		id, err := s.api.UpsertStudyMaterial(op.After)
		var perm *PermanentError
		refused := errors.Is(err, ErrForbidden) || errors.As(err, &perm)
		if err != nil && !refused {
			log.Printf("edit for subject %d failed, will retry: %v", op.After.SubjectID, err)
			return
		}
		s.mu.Lock()
		s.edits = s.edits[1:]
		if err == nil && op.After.ID == 0 && id != 0 {
			s.ids[op.After.SubjectID] = id
		}
		s.saveLocked()
		s.mu.Unlock()
		if err == nil && op.After.ID == 0 && id != 0 && s.hooks.MaterialID != nil {
			s.hooks.MaterialID(op.After.SubjectID, id)
		}
		if refused {
			log.Printf("edit for subject %d refused: %v", op.After.SubjectID, err)
			if s.hooks.Rejected != nil {
				s.hooks.Rejected(op, err)
			}
		}
		s.changed()
	}
}
