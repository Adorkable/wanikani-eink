package ui

import (
	"fmt"
	"image"
	"strings"

	"github.com/Adorkable/rmwani-kani/backend/core"
)

// answerSheet is the wrong-answer screen below the card (a port of
// AnswerSheet.qml): what you typed, tabs, one group at a time, Undo/Next.
func (m *Model) answerSheet(img *image.Gray) {
	top := m.bandBottom()
	x, w := margin, m.W-2*margin
	d := m.view.Details

	// What you typed, struck through.
	given := ""
	if m.view.Wrong != nil {
		given = m.view.Wrong.Given
	}
	y := top + 12
	gw := m.textAt(img, x, y, 44, 30, "×", Black)
	tw := m.textAt(img, x+gw+16, y, 44, 30, given, Black)
	fill(img, rect(x+gw+16, y+22, tw, 2), Black)
	y += 52

	// Undo / more / Next along the bottom.
	by := m.H - 16 - 72
	defer func() {
		if m.view.Settings.AllowUndo {
			m.button(img, rect(x, by, 220, 72), "Undo — typo", false, func() { m.send(msgUndo, nil) })
		}
		if m.revealed && m.canMore {
			l := "more ›"
			if m.more {
				l = "‹ less"
			}
			m.button(img, rect(m.W/2-70, by+8, 140, 56), l, false, func() { m.more = !m.more })
		}
		m.buttonPx(img, rect(m.W-margin-220, by, 220, 72), "Next →", 28, true, func() { m.send(msgNext, nil) })
	}()
	m.canMore = false

	if !m.revealed {
		m.button(img, rect((m.W-300)/2, y+60, 300, 76), "Show answer", false, func() { m.revealed = true })
		return
	}
	if d == nil {
		return
	}

	tabs := m.tabs()
	tw = w / len(tabs)
	for i, t := range tabs {
		t := t
		r := rect(x+i*tw, y, tw, 56)
		if i == len(tabs)-1 {
			r.Max.X = x + w
		}
		if m.tab == t.key {
			fill(img, r, Black)
			m.textCentered(img, r, m.fitOneLine(t.label, r.Dx()-8, 21, 14), t.label, White)
		} else {
			outline(img, r, border, Black)
			m.textCentered(img, r, m.fitOneLine(t.label, r.Dx()-8, 21, 14), t.label, Black)
		}
		m.on(r, "tab:"+t.key, func() { m.tab, m.more = t.key, false })
	}
	y += 56 + 16
	area := image.Rect(x, y, x+w, by-12)

	switch m.tab {
	case "reading":
		if r := d.Reading; r != nil {
			m.longTab(img, area, strings.Join(r.Readings, "、"), 38, nil, r.Mnemonic, r.Hint, r.Note, "reading_note", d.CanEdit)
		}
	case "meaning":
		mt := d.Meaning
		var extra func(y int) int
		if len(mt.Synonyms) > 0 || d.CanEdit {
			extra = func(y int) int { return m.synonymRow(img, area, y, mt, d.CanEdit) }
		}
		m.longTab(img, area, strings.Join(mt.Meanings, ", "), 32, extra, mt.Mnemonic, mt.Hint, mt.Note, "meaning_note", d.CanEdit)
	case "components":
		m.componentsTab(img, area, d.Components)
	case "sentences":
		m.sentencesTab(img, area, d.Sentences)
	case "stats":
		m.statsTab(img, area, d)
	}
}

// longTab: header on top, the note row pinned at the bottom (its Edit must
// stay reachable), and the mnemonic plus hint shrunk to fit between them.
// If they still do not fit, "more ›" gives them the whole area.
func (m *Model) longTab(img *image.Gray, area image.Rectangle, head string, headPx int, extra func(int) int,
	mnemonic, hint, note, noteField string, canEdit bool) {
	spans := ParseStyled(mnemonic, Black)
	if hint != "" {
		spans = append(spans, Span{Text: "\n", Color: Gray})
		spans = append(spans, ParseStyled("Hint: "+hint, Gray)...)
	}
	if m.more {
		fit := m.f.Fit(spans, area.Size(), 21, 15, 1.2)
		m.f.DrawFitted(img, area.Min, fit)
		m.canMore = true
		return
	}
	y := area.Min.Y
	y += m.paragraph(img, area.Min.X, y, area.Dx(), headPx, head, Black, 1.25, 0)
	if extra != nil {
		y = extra(y + 6)
	}
	y += 12

	// Note row at the bottom.
	noteText := "none"
	g := Gray
	if note != "" {
		noteText, g = note, Black
	}
	noteSpans := append([]Span{{Text: "Your note:  ", Color: g}}, ParseStyled(noteText, g)...)
	editW := 0
	if canEdit {
		editW = 90
	}
	noteFit := m.f.Fit(noteSpans, image.Pt(area.Dx()-editW, 90), 19, 16, 1.25)
	noteH := max(noteFit.Height(), 44)
	noteY := area.Max.Y - noteH
	m.f.DrawFitted(img, image.Pt(area.Min.X, noteY+(noteH-noteFit.Height())/2), noteFit)
	if canEdit {
		m.editMark(img, image.Pt(area.Max.X-76, noteY+(noteH-44)/2), noteField, rawNote(note))
	}

	box := image.Pt(area.Dx(), noteY-12-y)
	if box.Y > 20 {
		fit := m.f.Fit(spans, box, 21, 17, 1.2)
		m.f.DrawFitted(img, image.Pt(area.Min.X, y), fit)
		m.canMore = fit.Truncated
	} else {
		m.canMore = len(spans) > 0
	}
}

func (m *Model) synonymRow(img *image.Gray, area image.Rectangle, y int, mt core.TabMeaning, canEdit bool) int {
	s := "Synonyms: none"
	if len(mt.Synonyms) > 0 {
		s = "Synonyms: " + strings.Join(mt.Synonyms, ", ")
	}
	if len(mt.PartsOfSpeech) > 0 {
		s += "  ·  " + strings.Join(mt.PartsOfSpeech, ", ")
	}
	w := area.Dx()
	if canEdit {
		w -= 90
	}
	h := m.paragraph(img, area.Min.X, y+8, w, 19, s, Black, 1.3, 0) + 8
	if canEdit {
		m.editMark(img, image.Pt(area.Max.X-76, y), "synonyms", "")
		h = max(h, 44)
	}
	return y + h
}

func (m *Model) editMark(img *image.Gray, at image.Point, field, current string) {
	r := rect(at.X, at.Y, 76, 44)
	outline(img, r, border, Black)
	m.textCentered(img, r, 19, "Edit", Black)
	m.on(r, "edit:"+field, func() { m.editNote(field, current) })
}

func (m *Model) componentsTab(img *image.Gray, area image.Rectangle, cs []core.ComponentView) {
	y := area.Min.Y
	rowH := 84
	for _, c := range cs {
		if y+rowH > area.Max.Y {
			break
		}
		m.drawItem(img, rect(area.Min.X, y, 110, rowH), c.Characters, c.Image, 64)
		tx := area.Min.X + 130
		if c.Reading != "" {
			m.f.Draw(img, image.Pt(tx, y+8), 25, c.Meaning, Black)
			m.f.Draw(img, image.Pt(tx, y+44), 21, c.Reading, Gray)
		} else {
			m.textAt(img, tx, y, rowH, 25, c.Meaning, Black)
		}
		y += rowH + 8
	}
}

func (m *Model) sentencesTab(img *image.Gray, area image.Rectangle, ss []core.Sentence) {
	y := area.Min.Y
	for _, s := range ss {
		ja := m.f.Wrap(23, s.JA, area.Dx())
		en := m.f.Wrap(18, s.EN, area.Dx())
		h := len(ja)*30 + len(en)*24 + 6
		if y+h > area.Max.Y {
			break
		}
		y += m.paragraph(img, area.Min.X, y, area.Dx(), 23, s.JA, Black, 1.3, 0) + 6
		y += m.paragraph(img, area.Min.X, y, area.Dx(), 18, s.EN, Gray, 1.3, 0) + 18
	}
}

func (m *Model) statsTab(img *image.Gray, area image.Rectangle, d *core.DetailsView) {
	s := d.Stats
	pct := func(p int) string {
		if p < 0 {
			return "no answers yet"
		}
		return fmt.Sprintf("%d%% correct", p)
	}
	stage := s.Stage
	if stage == "" {
		stage = "—"
	}
	rows := [][2]string{{"SRS stage", stage}, {"Meaning", fmt.Sprintf("%s,  streak %d", pct(s.MeaningPct), s.MeaningStreak)}}
	if d.Reading != nil {
		rows = append(rows, [2]string{"Reading", fmt.Sprintf("%s,  streak %d", pct(s.ReadingPct), s.ReadingStreak)})
	}
	y := area.Min.Y
	for _, r := range rows {
		m.textAt(img, area.Min.X, y, 50, 21, r[0], Gray)
		m.textAt(img, area.Min.X+170, y, 50, 24, r[1], Black)
		y += 60
	}
}
