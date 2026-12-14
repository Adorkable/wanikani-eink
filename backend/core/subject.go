package core

import (
	"strings"
	"unicode"
)

// Subject is the subset of a WaniKani subject the app needs.
type Subject struct {
	ID          int
	Object      string // radical, kanji, vocabulary, kana_vocabulary
	Level       int
	Characters  string
	ImageURL    string // for radicals without characters
	ImageExt    string // ".png" or ".svg"
	ImagePath   string // local cached copy of ImageURL
	Meanings    []Meaning
	AuxMeanings []AuxMeaning
	Readings    []Reading
	Synonyms    []string // user's study-material synonyms

	MeaningMnemonic string
	MeaningHint     string
	ReadingMnemonic string
	ReadingHint     string
	Sentences       []Sentence
	PartsOfSpeech   []string
	ComponentIDs    []int
	Components      []*Subject

	// User study material (notes and synonyms live in one WaniKani resource).
	StudyMaterialID int
	MeaningNote     string
	ReadingNote     string

	Stats *ReviewStats
}

type Sentence struct {
	JA string `json:"ja"`
	EN string `json:"en"`
}

type ReviewStats struct {
	MeaningCorrect   int
	MeaningIncorrect int
	MeaningStreak    int
	ReadingCorrect   int
	ReadingIncorrect int
	ReadingStreak    int
}

// StudyMaterial is the user's notes and synonyms for a subject.
type StudyMaterial struct {
	ID          int      `json:"id,omitempty"`
	SubjectID   int      `json:"subject_id"`
	MeaningNote string   `json:"meaning_note"`
	ReadingNote string   `json:"reading_note"`
	Synonyms    []string `json:"meaning_synonyms"`
}

// Material returns the subject's study material as WaniKani stores it.
func (s *Subject) Material() StudyMaterial {
	return StudyMaterial{ID: s.StudyMaterialID, SubjectID: s.ID, MeaningNote: s.MeaningNote,
		ReadingNote: s.ReadingNote, Synonyms: append([]string{}, s.Synonyms...)}
}

// SetMaterial applies a study material to the subject (keeps a known ID).
func (s *Subject) SetMaterial(m StudyMaterial) {
	if m.ID != 0 {
		s.StudyMaterialID = m.ID
	}
	s.MeaningNote, s.ReadingNote = m.MeaningNote, m.ReadingNote
	s.Synonyms = append([]string{}, m.Synonyms...)
}

type Meaning struct {
	Meaning        string `json:"meaning"`
	Primary        bool   `json:"primary"`
	AcceptedAnswer bool   `json:"accepted_answer"`
}

type AuxMeaning struct {
	Meaning string `json:"meaning"`
	Type    string `json:"type"` // whitelist | blacklist
}

type Reading struct {
	Reading        string `json:"reading"`
	Primary        bool   `json:"primary"`
	AcceptedAnswer bool   `json:"accepted_answer"`
	Type           string `json:"type"` // kanji only: onyomi | kunyomi | nanori
}

// HasReading reports whether the subject asks a reading question.
func (s *Subject) HasReading() bool {
	return (s.Object == "kanji" || s.Object == "vocabulary") && len(s.Readings) > 0
}

// TypeLabel is the human name of the subject type.
func (s *Subject) TypeLabel() string {
	switch s.Object {
	case "radical":
		return "Radical"
	case "kanji":
		return "Kanji"
	case "kana_vocabulary":
		return "Kana Vocabulary"
	default:
		return "Vocabulary"
	}
}

// AcceptedMeanings lists accepted meanings, primary first, then synonyms.
func (s *Subject) AcceptedMeanings() []string {
	var out []string
	for _, m := range s.Meanings {
		if m.Primary && m.AcceptedAnswer {
			out = append(out, m.Meaning)
		}
	}
	for _, m := range s.Meanings {
		if !m.Primary && m.AcceptedAnswer {
			out = append(out, m.Meaning)
		}
	}
	out = append(out, s.Synonyms...)
	return out
}

// AcceptedReadings lists accepted readings, primary first.
func (s *Subject) AcceptedReadings() []string {
	var out []string
	for _, r := range s.Readings {
		if r.Primary && r.AcceptedAnswer {
			out = append(out, r.Reading)
		}
	}
	for _, r := range s.Readings {
		if !r.Primary && r.AcceptedAnswer {
			out = append(out, r.Reading)
		}
	}
	return out
}

type Verdict int

const (
	Correct Verdict = iota
	Incorrect
	Retry // not counted: ask again with a hint
)

type CheckResult struct {
	Verdict Verdict
	Message string
}

func normalizeMeaning(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '-' || r == '/' || unicode.IsSpace(r):
			b.WriteRune(' ')
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// meaningTolerance is how many edits a meaning answer of this length may have.
func meaningTolerance(n int) int {
	switch {
	case n <= 3:
		return 0
	case n <= 5:
		return 1
	case n <= 7:
		return 2
	default:
		return 2 + (n-7)/7
	}
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// meaningCandidates are all answers accepted for the meaning question.
func (s *Subject) meaningCandidates() []string {
	var candidates []string
	for _, m := range s.Meanings {
		if m.AcceptedAnswer {
			candidates = append(candidates, m.Meaning)
		}
	}
	for _, aux := range s.AuxMeanings {
		if aux.Type == "whitelist" {
			candidates = append(candidates, aux.Meaning)
		}
	}
	return append(candidates, s.Synonyms...)
}

func (s *Subject) blacklisted(normalized string) bool {
	for _, aux := range s.AuxMeanings {
		if aux.Type == "blacklist" && normalizeMeaning(aux.Meaning) == normalized {
			return true
		}
	}
	return false
}

// CheckMeaning grades a meaning answer. With exact, typos are not forgiven.
func CheckMeaning(s *Subject, answer string, exact bool) CheckResult {
	a := normalizeMeaning(answer)
	if a == "" {
		return CheckResult{Retry, "Type an answer."}
	}
	if containsKana(answer) {
		return CheckResult{Retry, "We want the meaning, in English."}
	}
	if s.blacklisted(a) {
		return CheckResult{Verdict: Incorrect}
	}
	candidates := s.meaningCandidates()
	for _, c := range candidates {
		if normalizeMeaning(c) == a {
			return CheckResult{Verdict: Correct}
		}
	}
	if !exact {
		for _, c := range candidates {
			n := normalizeMeaning(c)
			if levenshtein(n, a) <= meaningTolerance(len([]rune(n))) {
				return CheckResult{Correct, "Close enough: " + c}
			}
		}
	}
	return CheckResult{Verdict: Incorrect}
}

// LightningOK reports whether text, typed so far, already counts as a
// correct answer. Typo tolerance only applies once the text is at least as
// long as the accepted answer, so it never fires mid-word.
func LightningOK(s *Subject, ask, text string, exact bool) bool {
	if ask == "reading" {
		return CheckReading(s, text).Verdict == Correct
	}
	a := normalizeMeaning(text)
	if a == "" || containsKana(text) || s.blacklisted(a) {
		return false
	}
	for _, c := range s.meaningCandidates() {
		n := normalizeMeaning(c)
		if n == a {
			return true
		}
		if !exact && len([]rune(a)) >= len([]rune(n)) && levenshtein(n, a) <= meaningTolerance(len([]rune(n))) {
			return true
		}
	}
	return false
}

var readingTypeName = map[string]string{
	"onyomi":  "on'yomi",
	"kunyomi": "kun'yomi",
	"nanori":  "nanori",
}

// CheckReading grades a reading answer (already converted to kana).
func CheckReading(s *Subject, answer string) CheckResult {
	a := toHiragana(strings.Join(strings.Fields(answer), ""))
	if a == "" {
		return CheckResult{Retry, "Type an answer."}
	}
	if !isAllKana(a) {
		return CheckResult{Retry, "We want the reading, in kana."}
	}
	for _, r := range s.Readings {
		if r.AcceptedAnswer && toHiragana(r.Reading) == a {
			return CheckResult{Verdict: Correct}
		}
	}
	if s.Object == "kanji" {
		for _, r := range s.Readings {
			if !r.AcceptedAnswer && toHiragana(r.Reading) == a {
				want := "reading"
				for _, acc := range s.Readings {
					if acc.AcceptedAnswer && acc.Primary {
						want = readingTypeName[acc.Type]
						break
					}
				}
				return CheckResult{Retry, "Right reading, but we want the " + want + "."}
			}
		}
	}
	return CheckResult{Verdict: Incorrect}
}
