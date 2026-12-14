package core

import "math/rand"

// Item is one assignment under review.
type Item struct {
	AssignmentID int
	SRSStage     int // before this review
	Subject      *Subject
	NeedMeaning  bool
	NeedReading  bool
	WrongMeaning int
	WrongReading int
}

// Ask is the question currently asked of an item: "meaning" or "reading".
func (it *Item) Ask() string {
	if it.NeedMeaning {
		return "meaning"
	}
	return "reading"
}

// Completed is a finished item, ready to submit to WaniKani.
type Completed struct {
	AssignmentID int `json:"assignment_id"`
	WrongMeaning int `json:"incorrect_meaning_answers"`
	WrongReading int `json:"incorrect_reading_answers"`
}

type wrongState struct {
	item   *Item
	ask    string
	given  string
	queue  []*Item
	wrongM int
	wrongR int
}

// Session is a review session. It is not safe for concurrent use.
type Session struct {
	queue    []*Item // queue[0] is the current item
	total    int
	finished []*Item
	rng      *rand.Rand
	wrong    *wrongState // set while showing a wrong answer
	last     *LastAnswer // last correct answer, for the notice line
	Exact    bool        // no typo tolerance for meanings
	wrapping bool
}

type LastAnswer struct {
	Characters string `json:"characters"`
	Answer     string `json:"answer"`
}

func NewSession(items []*Item, rng *rand.Rand) *Session {
	q := append([]*Item(nil), items...)
	rng.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
	for _, it := range q {
		it.NeedMeaning = true
		it.NeedReading = it.Subject.HasReading()
	}
	return &Session{queue: q, total: len(q), rng: rng}
}

func (s *Session) Current() *Item {
	if len(s.queue) == 0 {
		return nil
	}
	return s.queue[0]
}

func (s *Session) Remaining() int { return len(s.queue) }
func (s *Session) Done() int      { return len(s.finished) }
func (s *Session) Showing() *wrongState {
	return s.wrong
}

// Answer grades text for the current question. When the item is finished,
// it is returned so the caller can submit it.
func (s *Session) Answer(text string) (CheckResult, *Completed) {
	it := s.Current()
	if it == nil || s.wrong != nil {
		return CheckResult{Verdict: Retry}, nil
	}
	ask := it.Ask()
	var res CheckResult
	if ask == "meaning" {
		res = CheckMeaning(it.Subject, text, s.Exact)
	} else {
		res = CheckReading(it.Subject, text)
	}
	switch res.Verdict {
	case Correct:
		s.last = &LastAnswer{Characters: displayChars(it.Subject), Answer: text}
		if ask == "meaning" {
			it.NeedMeaning = false
		} else {
			it.NeedReading = false
		}
		if !it.NeedMeaning && !it.NeedReading {
			s.queue = s.queue[1:]
			s.finished = append(s.finished, it)
			return res, &Completed{it.AssignmentID, it.WrongMeaning, it.WrongReading}
		}
	case Incorrect:
		s.last = nil
		s.wrong = &wrongState{
			item: it, ask: ask, given: text,
			queue:  append([]*Item(nil), s.queue...),
			wrongM: it.WrongMeaning, wrongR: it.WrongReading,
		}
		if ask == "meaning" {
			it.WrongMeaning++
		} else {
			it.WrongReading++
		}
		s.requeueHead()
	}
	return res, nil
}

// requeueHead sends the current item back 3–10 places.
func (s *Session) requeueHead() {
	it := s.queue[0]
	rest := s.queue[1:]
	pos := 3 + s.rng.Intn(8)
	if pos > len(rest) {
		pos = len(rest)
	}
	q := make([]*Item, 0, len(s.queue))
	q = append(q, rest[:pos]...)
	q = append(q, it)
	q = append(q, rest[pos:]...)
	s.queue = q
}

// InPlay reports whether the item has any progress this session.
func (it *Item) InPlay() bool {
	return it.WrongMeaning+it.WrongReading > 0 || (!it.NeedMeaning && it.NeedReading)
}

// Skip moves the current item back without answering. While wrapping up,
// an untouched item is dropped instead (it stays due on WaniKani).
func (s *Session) Skip() bool {
	it := s.Current()
	if it == nil || s.wrong != nil {
		return false
	}
	if s.wrapping && !it.InPlay() {
		s.queue = s.queue[1:]
		s.last = nil
		return true
	}
	if len(s.queue) < 2 {
		return false
	}
	s.requeueHead()
	s.last = nil
	return true
}

// WrapUp stops new items: only the item on screen and items in play remain.
// On the wrong sheet the item on screen is the missed one (already moved
// back), and Undo's snapshot is filtered too so Undo cannot restore the
// dropped items.
func (s *Session) WrapUp() {
	s.wrapping = true
	var onScreen *Item
	if s.wrong != nil {
		onScreen = s.wrong.item
	} else if len(s.queue) > 0 {
		onScreen = s.queue[0]
	}
	keep := func(queue []*Item) []*Item {
		var q []*Item
		for _, it := range queue {
			if it == onScreen || it.InPlay() {
				q = append(q, it)
			}
		}
		return q
	}
	s.queue = keep(s.queue)
	if s.wrong != nil {
		s.wrong.queue = keep(s.wrong.queue)
	}
}

func (s *Session) WrappingUp() bool { return s.wrapping }

// Regrade re-checks a wrong meaning answer after a synonym was added. If the
// answer now counts, the miss is undone and the answer applied as correct.
func (s *Session) Regrade() (CheckResult, *Completed, bool) {
	w := s.wrong
	if w == nil || w.ask != "meaning" {
		return CheckResult{}, nil, false
	}
	if CheckMeaning(w.item.Subject, w.given, s.Exact).Verdict != Correct {
		return CheckResult{}, nil, false
	}
	s.Undo()
	res, c := s.Answer(w.given)
	return res, c, true
}

// Next leaves the wrong-answer screen.
func (s *Session) Next() { s.wrong = nil }

// Undo reverts the last wrong answer, so the question is asked again.
func (s *Session) Undo() bool {
	w := s.wrong
	if w == nil {
		return false
	}
	s.queue = w.queue
	w.item.WrongMeaning = w.wrongM
	w.item.WrongReading = w.wrongR
	s.wrong = nil
	return true
}

// FindSubject finds a review subject in this session (components are not searched).
func (s *Session) FindSubject(id int) *Subject {
	for _, list := range [][]*Item{s.queue, s.finished} {
		for _, it := range list {
			if it.Subject.ID == id {
				return it.Subject
			}
		}
	}
	return nil
}

func displayChars(sub *Subject) string {
	if sub.Characters != "" {
		return sub.Characters
	}
	if len(sub.Meanings) > 0 {
		return sub.Meanings[0].Meaning
	}
	return "?"
}
