package core

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Session screens and the v2 actions on them. Runs on the app goroutine.

func (a *App) showQuestion(notice string) {
	s := a.session
	if s.Current() == nil {
		a.showDone()
		return
	}
	it := s.Current()
	a.show(View{
		Screen:    "question",
		Done:      s.Done(),
		Remaining: s.Remaining(),
		Item:      itemView(it.Subject),
		Ask:       it.Ask(),
		Notice:    notice,
		Last:      s.last,
	})
}

func (a *App) showWrong() {
	s := a.session
	w := s.Showing()
	a.show(View{
		Screen:    "wrong",
		Done:      s.Done(),
		Remaining: s.Remaining(),
		Item:      itemView(w.item.Subject),
		Ask:       w.ask,
		Wrong: &WrongView{
			Given:    w.given,
			Meanings: w.item.Subject.AcceptedMeanings(),
			Readings: w.item.Subject.AcceptedReadings(),
		},
		Details: buildDetails(w.item, a.settings, a.canEdit()),
	})
}

// showCorrect is the confirm-on-correct stop: ✓, the answer, and Next.
func (a *App) showCorrect(it *Item, ask, given, notice string) {
	s := a.session
	a.show(View{
		Screen:    "correct",
		Done:      s.Done(),
		Remaining: s.Remaining(),
		Item:      itemView(it.Subject),
		Ask:       ask,
		Given:     given,
		Notice:    notice,
	})
}

// afterCorrect moves on from a correct answer, stopping first if the user
// wants to confirm correct answers (lightning never stops).
func (a *App) afterCorrect(it *Item, ask, given, notice string, lightning bool) {
	if a.settings.ConfirmCorrect && !lightning {
		a.showCorrect(it, ask, given, notice)
		return
	}
	a.showQuestion(notice)
}

func (a *App) answer(text string, lightning bool) {
	s := a.session
	if s == nil || s.Current() == nil || a.view.Screen != "question" {
		return
	}
	it := s.Current()
	ask := it.Ask()
	res, completed := s.Answer(text)
	if completed != nil {
		a.sub.AddReview(*completed)
	}
	switch res.Verdict {
	case Correct:
		a.afterCorrect(it, ask, text, res.Message, lightning)
	case Retry:
		s.last = nil
		a.showQuestion(res.Message)
	case Incorrect:
		a.showWrong()
	}
}

func (a *App) peek(text string) {
	s := a.session
	if !a.settings.Lightning || s == nil || s.Current() == nil || a.view.Screen != "question" {
		return
	}
	it := s.Current()
	if LightningOK(it.Subject, it.Ask(), text, a.settings.ExactMatch) {
		a.answer(text, true)
	}
}

func (a *App) next() {
	if a.session == nil {
		return
	}
	switch a.view.Screen {
	case "wrong":
		a.session.Next()
		a.showQuestion("")
	case "correct":
		a.showQuestion("")
	}
}

func (a *App) wrapUp() {
	s := a.session
	if s == nil {
		return
	}
	s.WrapUp()
	switch a.view.Screen {
	case "question":
		a.showQuestion("")
	case "wrong":
		a.showWrong()
	default:
		a.view.Remaining = s.Remaining()
		a.render()
	}
}

func (a *App) saveSettings(payload []byte) {
	s := a.settings
	if err := json.Unmarshal(payload, &s); err != nil {
		log.Printf("settings: %v", err)
		return
	}
	a.settings = s
	if err := SaveSettings(filepath.Join(a.paths.ConfigDir, "settings.json"), s); err != nil {
		log.Printf("save settings: %v", err)
		a.toast = "Couldn't save settings."
	}
	if a.session != nil {
		a.session.Exact = s.ExactMatch
	}
	if a.view.Screen == "wrong" {
		a.showWrong()
		return
	}
	a.render()
}

const maxSynonyms = 8

// edit changes a note or synonym of the item on the wrong-answer sheet.
func (a *App) edit(field, text string) {
	s := a.session
	if s == nil || s.Showing() == nil || a.view.Screen != "wrong" {
		return
	}
	if !a.canEdit() {
		a.toast = "Editing is off: the token lacks study-material permissions."
		a.showWrong()
		return
	}
	w := s.Showing()
	sub := w.item.Subject
	before := sub.Material()
	text = strings.TrimSpace(text)
	switch field {
	case "meaning_note":
		sub.MeaningNote = text
	case "reading_note":
		sub.ReadingNote = text
	case "add_synonym":
		if text == "" {
			a.showWrong()
			return
		}
		for _, syn := range sub.Synonyms {
			if strings.EqualFold(syn, text) {
				a.showWrong()
				return
			}
		}
		if len(sub.Synonyms) >= maxSynonyms {
			a.toast = "WaniKani allows at most 8 synonyms."
			a.showWrong()
			return
		}
		sub.Synonyms = append(sub.Synonyms, text)
	case "remove_synonym":
		kept := sub.Synonyms[:0:0]
		for _, syn := range sub.Synonyms {
			if syn != text {
				kept = append(kept, syn)
			}
		}
		sub.Synonyms = kept
	default:
		return
	}
	a.sub.AddEdit(EditOp{Before: before, After: sub.Material()})

	if field == "add_synonym" {
		it, ask, given := w.item, w.ask, w.given
		res, completed, ok := s.Regrade()
		if ok {
			if completed != nil {
				a.sub.AddReview(*completed)
			}
			notice := "Synonym added: counted as correct."
			if res.Message != "" {
				notice = res.Message
			}
			a.afterCorrect(it, ask, given, notice, false)
			return
		}
	}
	a.showWrong()
}

func (a *App) findSubject(id int) *Subject {
	if a.session == nil {
		return nil
	}
	return a.session.FindSubject(id)
}

func (a *App) materialID(subjectID, id int) {
	if sub := a.findSubject(subjectID); sub != nil && sub.StudyMaterialID == 0 {
		sub.StudyMaterialID = id
	}
}

// revertEdit takes back only what op changed, so later queued edits to other
// fields or synonyms survive. A field changed again since op is left alone.
func revertEdit(cur StudyMaterial, op EditOp) StudyMaterial {
	if op.Before.MeaningNote != op.After.MeaningNote && cur.MeaningNote == op.After.MeaningNote {
		cur.MeaningNote = op.Before.MeaningNote
	}
	if op.Before.ReadingNote != op.After.ReadingNote && cur.ReadingNote == op.After.ReadingNote {
		cur.ReadingNote = op.Before.ReadingNote
	}
	has := func(list []string, s string) bool {
		for _, x := range list {
			if x == s {
				return true
			}
		}
		return false
	}
	var syn []string
	for _, s := range cur.Synonyms {
		if has(op.After.Synonyms, s) && !has(op.Before.Synonyms, s) {
			continue // added by op
		}
		syn = append(syn, s)
	}
	for _, s := range op.Before.Synonyms {
		if !has(op.After.Synonyms, s) && !has(syn, s) {
			syn = append(syn, s) // removed by op
		}
	}
	cur.Synonyms = syn
	return cur
}

// editRejected undoes a refused edit on the tablet and says why.
func (a *App) editRejected(op EditOp, err error) {
	if sub := a.findSubject(op.After.SubjectID); sub != nil {
		sub.SetMaterial(revertEdit(sub.Material(), op))
	}
	if errors.Is(err, ErrForbidden) {
		a.editingDisabled = true
		a.toast = "WaniKani refused the edit: the token needs study_materials:create and " +
			"study_materials:update. Change it in Settings → API token."
	} else {
		a.toast = "WaniKani refused the edit; it was undone."
	}
	if a.view.Screen == "wrong" && a.session != nil && a.session.Showing() != nil {
		a.showWrong()
		return
	}
	a.render()
}

// setToken checks a new API token with WaniKani and saves it if accepted.
func (a *App) setToken(token string) {
	token = strings.TrimSpace(token)
	if token == "" {
		a.tokenStatus = "rejected"
		a.tokenResult("rejected")
		a.render()
		return
	}
	a.tokenStatus = "checking"
	a.render()
	check := a.newClient(token)
	go func() {
		err := check.CheckToken()
		a.Post(func() { a.tokenChecked(token, err) })
	}()
}

func (a *App) tokenChecked(token string, err error) {
	switch {
	case errors.Is(err, ErrAuth):
		a.tokenStatus = "rejected"
		a.tokenResult("rejected")
		a.render()
		return
	case err != nil:
		log.Printf("token check: %v", err)
		a.tokenStatus = "network"
		a.tokenResult("network")
		a.render()
		return
	}
	p := filepath.Join(a.paths.ConfigDir, "token")
	if err := os.MkdirAll(a.paths.ConfigDir, 0o700); err == nil {
		err = os.WriteFile(p, []byte(token+"\n"), 0o600)
	}
	if err != nil {
		log.Printf("save token: %v", err)
	}
	if a.client == nil {
		a.ensureClient()
	} else {
		a.client.SetToken(token)
		a.sub.Kick()
	}
	a.editingDisabled = false
	a.tokenStatus = "saved"
	a.tokenResult("saved")
	a.render()
	if a.session == nil {
		a.refresh()
	}
}
