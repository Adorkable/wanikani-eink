package ui

import (
	"fmt"
	"image"
	"strings"
)

// Render draws the current state and rebuilds the tap targets.
func (m *Model) Render() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, m.W, m.H))
	fill(img, img.Bounds(), White)
	m.targets = nil
	m.topBar(img)
	switch m.overlay {
	case "settings":
		m.settingsScreen(img)
	case "token":
		m.tokenScreen(img)
	case "editor":
		m.editorScreen(img)
	default:
		switch m.view.Screen {
		case "home":
			m.homeScreen(img)
		case "question", "correct":
			m.card(img)
			m.questionScreen(img)
		case "wrong":
			m.card(img)
			m.answerSheet(img)
		case "done":
			m.doneScreen(img)
		default: // loading, error, setup
			m.messageScreen(img)
		}
	}
	m.toast(img)
	return img
}

func (m *Model) topBar(img *image.Gray) {
	y := (topBarH - btnH) / 2
	x := 16
	add := func(label string, primary bool, do func()) {
		w := m.btnW(label)
		m.button(img, rect(x, y, w, btnH), label, primary, do)
		x += w + 12
	}
	switch {
	case m.overlay == "token":
		add("Back", false, func() { m.setOverlay(m.tokenFrom) })
	case m.overlay != "":
		add("Back", false, func() { m.setOverlay("") })
	case m.inSession():
		add("End", false, func() { m.send(msgHome, nil) })
	default:
		add("Exit", false, func() { m.exit = true })
	}
	if m.inSession() && m.overlay == "" {
		if m.view.WrappingUp {
			add("Wrapping up", true, func() {})
		} else {
			add("Wrap up", false, func() { m.send(msgWrapUp, nil) })
		}
	}
	if m.view.Screen == "question" && m.view.Settings.AllowSkip && m.overlay == "" {
		add("Skip", false, func() { m.send(msgSkip, nil) })
	}
	var parts []string
	if m.inSession() {
		parts = append(parts, fmt.Sprintf("%d done", m.view.Done), fmt.Sprintf("%d left", m.view.Remaining))
	}
	if m.view.Pending > 0 {
		parts = append(parts, fmt.Sprintf("%d to send", m.view.Pending))
	}
	if s := strings.Join(parts, " · "); s != "" {
		px := m.fitOneLine(s, m.W-x-16, 22, 14)
		m.textAt(img, m.W-16-m.f.Measure(px, s), 0, topBarH, px, s, Black)
	}
	fill(img, rect(0, topBarH-2, m.W, 2), Black)
}

func (m *Model) toast(img *image.Gray) {
	if m.view.Toast == "" {
		return
	}
	w := m.W - 2*margin
	lines := m.f.Wrap(20, m.view.Toast, w)
	h := len(lines)*26 + 24
	fill(img, rect(0, topBarH, m.W, h), Black)
	m.paragraph(img, margin, topBarH+12, w, 20, m.view.Toast, White, 1.3, 0)
}

// ---- Loading, error, setup ----------------------------------------------

func (m *Model) messageScreen(img *image.Gray) {
	w := m.W - 2*60
	title := m.view.Message
	if m.view.Screen == "setup" {
		title = "Add your WaniKani API token"
	}
	const lh = 39 // 30 px × 1.3
	h := len(m.f.Wrap(30, title, w)) * lh
	var body string
	if m.view.Screen == "setup" {
		body = "On wanikani.com, open Settings → API Tokens and create a token with the permissions " +
			"reviews:create, study_materials:create and study_materials:update. Then tap Enter token below."
		h += 30 + len(m.f.Wrap(21, body, w))*28 // 21 px × 1.35
	}
	if m.view.Screen != "loading" {
		h += 40 + btnH + 10
	}
	y := (topBarH + m.H - h) / 2
	y += m.paragraph(img, 60, y, w, 30, title, Black, 1.3, 1)
	if body != "" {
		y += 30
		y += m.paragraph(img, 60, y, w, 21, body, Gray, 1.35, 0)
	}
	if m.view.Screen == "loading" {
		return
	}
	y += 40
	setup := m.view.Screen == "setup"
	l1 := "Change token"
	if setup {
		l1 = "Enter token"
	}
	l2 := "Try again"
	w1, w2 := m.btnW(l1)+20, m.btnW(l2)+20
	x := (m.W - w1 - 24 - w2) / 2
	m.button(img, rect(x, y, w1, btnH+10), l1, setup || strings.Contains(m.view.Message, "API token"), func() { m.openToken("") })
	m.button(img, rect(x+w1+24, y, w2, btnH+10), l2, false, func() { m.send(msgRefresh, nil) })
}

// ---- Home ------------------------------------------------------------------

func (m *Model) homeScreen(img *image.Gray) {
	cx := m.W / 2
	y := 200
	n := fmt.Sprint(m.view.Available)
	m.textCentered(img, rect(0, y, m.W, 170), 150, n, Black)
	y += 180
	label := "reviews available"
	if m.view.Available == 1 {
		label = "review available"
	}
	m.textCentered(img, rect(0, y, m.W, 40), 28, label, Black)
	y += 90
	bw := 340
	if m.view.Available > 0 {
		m.buttonPx(img, rect(cx-bw/2, y, bw, 80), "Start reviews", 30, true, func() { m.send(msgStart, nil) })
		y += 110
	}
	m.button(img, rect(cx-bw/2, y, bw, 64), "Refresh", false, func() { m.send(msgRefresh, nil) })
	y += 88
	m.button(img, rect(cx-bw/2, y, bw, 64), "Settings", false, func() { m.setOverlay("settings") })
}

// ---- Card and band -----------------------------------------------------------

func (m *Model) cardH() int {
	if m.view.Screen == "wrong" {
		return 150
	}
	return 270
}

// bandBottom is where the screen below the card and band starts.
func (m *Model) bandBottom() int { return topBarH + m.cardH() + 64 }

func (m *Model) card(img *image.Gray) {
	it := m.view.Item
	if it == nil {
		return
	}
	ch := m.cardH()
	m.textCentered(img, rect(0, topBarH+8, m.W, 30), 20, it.Type, Gray)
	px := 150
	if m.view.Screen == "wrong" {
		px = 90
	}
	m.drawItem(img, rect(0, topBarH+38, m.W, ch-44), it.Characters, it.Image, px)

	band := rect(0, topBarH+ch, m.W, 64)
	look := BandStyle(it.Type, m.view.Ask)
	fill(img, band, look.Fill)
	if look.Outline {
		outline(img, band, 3, Black)
	}
	what := "Meaning"
	if m.isReading() {
		what = "Reading"
	}
	m.textCentered(img, band, 30, strings.TrimSpace(it.Type+" "+what), look.Text)
}

// ---- Question / correct ----------------------------------------------------------

func (m *Model) questionScreen(img *image.Gray) {
	y := m.bandBottom() + 22
	correct := m.view.Screen == "correct"
	box := rect(30, y, m.W-60, 84)
	t := 2
	if correct {
		t = 5
	}
	outline(img, box, t, Black)
	text, g := m.shown(), Black
	switch {
	case correct:
		text = "✓  " + m.view.Given
	case text == "":
		text, g = "answer", Faint
		if m.isReading() {
			text = "答え"
		}
	}
	px := 42
	m.textCentered(img, box, px, m.elideLeft(text, box.Dx()-40, px), g)

	notice, ng := m.view.Notice, Black
	switch {
	case correct && notice == "":
		notice = "Correct"
	case !correct && notice == "" && m.view.Last != nil:
		notice, ng = "✓  "+m.view.Last.Characters+"   "+m.view.Last.Answer, Gray
	}
	if notice != "" {
		m.paragraph(img, 30, box.Max.Y+16, m.W-60, 21, notice, ng, 1.3, 1)
	}

	enter := "Enter"
	if correct {
		enter = "Next"
	}
	m.keyboard(img, kbSpec{
		enterLabel: enter,
		canSubmit:  correct || (strings.TrimSpace(m.raw) != "" && !m.waiting),
		typed:      m.typed,
		backspace:  m.backspace,
		onEnter:    m.submit,
	})
}

// ---- Done ------------------------------------------------------------------------

func (m *Model) doneScreen(img *image.Gray) {
	x, w := 50, m.W-100
	y := topBarH + 50
	m.f.Draw(img, image.Pt(x, y), 44, "Session complete", Black)
	y += 70
	sum := m.view.Summary
	if sum == nil {
		return
	}
	m.f.Draw(img, image.Pt(x, y), 24, fmt.Sprintf("%d reviewed  ·  %d%% correct", sum.Reviewed, sum.CorrectPct), Gray)
	y += 50
	btnTop := m.H - 60 - 80
	if len(sum.Missed) > 0 {
		fill(img, rect(x, y, w, 2), Black)
		y += 20
		m.f.Draw(img, image.Pt(x, y), 24, "To look at again", Black)
		y += 50
		rowH := 58
		shown := 0
		for _, mv := range sum.Missed {
			if y+rowH > btnTop-50 {
				break
			}
			m.drawItem(img, rect(x, y, 150, rowH), mv.Characters, mv.Image, 40)
			s := mv.Meaning
			if mv.Reading != "" {
				s += "   " + mv.Reading
			}
			m.textAt(img, x+170, y, rowH, 22, s, Black)
			y += rowH
			shown++
		}
		if rest := len(sum.Missed) - shown; rest > 0 {
			m.f.Draw(img, image.Pt(x, y+8), 22, fmt.Sprintf("and %d more", rest), Gray)
		}
	}
	m.buttonPx(img, rect((m.W-340)/2, btnTop, 340, 80), "Back to start", 28, true, func() { m.send(msgHome, nil) })
}

// ---- Settings --------------------------------------------------------------------

var answeringToggles = []struct{ key, label string }{
	{"lightning", "Lightning mode"},
	{"confirmCorrect", "Confirm correct answers"},
	{"autoShow", "Show answer when wrong"},
	{"exactMatch", "Exact match only"},
	{"allowUndo", "Allow Undo"},
	{"allowSkip", "Allow Skip"},
}

var tabToggles = []struct{ key, label string }{
	{"tabKanji", "Kanji / Radicals"},
	{"tabSentences", "Sentences"},
	{"tabStats", "Stats"},
}

func (m *Model) settingOn(key string) bool {
	s := m.view.Settings
	return map[string]bool{
		"lightning": s.Lightning, "confirmCorrect": s.ConfirmCorrect, "autoShow": s.AutoShow,
		"exactMatch": s.ExactMatch, "allowUndo": s.AllowUndo, "allowSkip": s.AllowSkip,
		"tabKanji": s.TabKanji, "tabSentences": s.TabSentences, "tabStats": s.TabStats,
	}[key]
}

func (m *Model) settingsScreen(img *image.Gray) {
	x, w := 40, m.W-80
	y := topBarH + 20
	m.f.Draw(img, image.Pt(x, y), 36, "Settings", Black)
	y += 64
	rowH := 62
	section := func(s string) {
		m.f.Draw(img, image.Pt(x, y+8), 20, s, Gray)
		y += 40
	}
	toggle := func(key, label string) {
		r := rect(x, y, w, rowH)
		m.textAt(img, x, y, rowH, 25, label, Black)
		sw := rect(x+w-84, y+(rowH-40)/2, 84, 40)
		if m.settingOn(key) {
			fill(img, sw, Black)
			fill(img, rect(sw.Max.X-36, sw.Min.Y+4, 32, 32), White)
		} else {
			outline(img, sw, border, Black)
			outline(img, rect(sw.Min.X+4, sw.Min.Y+4, 32, 32), border, Black)
		}
		fill(img, rect(x, y+rowH-1, w, 1), 0xCC)
		m.on(r, "toggle:"+key, func() { m.toggleSetting(key) })
		y += rowH
	}
	section("Answering")
	for _, t := range answeringToggles {
		toggle(t.key, t.label)
	}
	y += 20
	section("Answer sheet tabs")
	for _, t := range tabToggles {
		toggle(t.key, t.label)
	}
	y += 30
	r := rect(x, y, w, 70)
	outline(img, r, border, Black)
	m.textAt(img, x+20, y, 70, 25, "API token", Black)
	m.textAt(img, x+w-40, y, 70, 30, "›", Black)
	m.on(r, "API token", func() { m.openToken("settings") })

	if v := m.view.Version; v != "" {
		s := "Version " + v
		m.f.Draw(img, image.Pt((m.W-m.f.Measure(16, s))/2, m.H-40), 16, s, Gray)
	}
}

// ---- Token -------------------------------------------------------------------------

func (m *Model) tokenScreen(img *image.Gray) {
	x, w := 30, m.W-60
	y := topBarH + 16
	m.textAt(img, x, y, btnH, 32, "API token", Black)
	cw := m.btnW("Cancel")
	m.button(img, rect(x+w-cw, y, cw, btnH), "Cancel", false, func() {
		m.tokText = ""
		m.setOverlay(m.tokenFrom)
	})
	y += btnH + 16

	hint := ""
	if h := strings.TrimPrefix(m.view.TokenHint, "…"); h != "" {
		hint = "Current token ends in " + h + ". "
	}
	hint += "Create a token on wanikani.com → Settings → API Tokens with the permissions " +
		"reviews:create, study_materials:create and study_materials:update."
	y += m.paragraph(img, x, y, w, 19, hint, Gray, 1.3, 0) + 14

	// Paste from a computer: the easy way on a Kindle.
	if p := m.view.TokenPage; p != nil && len(p.URLs) > 0 {
		top := y
		y += 14
		y += m.paragraph(img, x+16, y, w-32, 21, "Paste it from your computer: open", Black, 1.3, 0)
		for _, u := range p.URLs {
			px := m.fitOneLine(u, w-32, 28, 18)
			m.f.Draw(img, image.Pt(x+16, y+4), px, u, Black)
			y += px + 14
		}
		dx := m.f.Draw(img, image.Pt(x+16, y+6), 21, "and enter the code  ", Black)
		m.f.Draw(img, image.Pt(x+16+dx, y), 30, p.Code, Black)
		m.f.Draw(img, image.Pt(x+17+dx, y), 30, p.Code, Black)
		y += 48
		outline(img, image.Rect(x, top, x+w, y), border, Black)
		y += 16
		m.f.Draw(img, image.Pt(x, y), 19, "Or type it:", Gray)
		y += 30
	}

	box := rect(x, y, w, 64)
	outline(img, box, border, Black)
	text, g := m.tokText+"▏", Black
	if m.tokText == "" {
		text, g = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", Faint
	}
	m.textAt(img, x+14, y, 64, 22, m.elideLeft(text, w-28, 22), g)
	y += 64 + 12

	status := ""
	switch m.tokenStatus() {
	case "checking":
		status = "Checking with WaniKani…"
	case "rejected":
		status = "WaniKani rejected this token. Your old token is still in use."
	case "network":
		status = "Couldn't reach WaniKani. Is wifi on?"
	default:
		if n := len(m.tokText); n > 0 {
			status = fmt.Sprintf("%d characters (a token has 36)", n)
		}
	}
	if status != "" {
		m.paragraph(img, x, y, w, 21, status, Black, 1.3, 0)
	}

	can := strings.TrimSpace(m.tokText) != "" && m.tokenStatus() != "checking"
	m.keyboard(img, kbSpec{
		full: true, enterLabel: "Save", canSubmit: can,
		typed:     func(ch string) { m.tokText += ch },
		backspace: func() { m.tokText = dropLastRune(m.tokText) },
		onEnter: func() {
			if can {
				m.tokSent = true
				m.send(msgSetToken, map[string]string{"token": strings.TrimSpace(m.tokText)})
			}
		},
	})
}

// ---- Editor --------------------------------------------------------------------------

func (m *Model) editorScreen(img *image.Gray) {
	x, w := 30, m.W-60
	y := topBarH + 16
	syn := m.editField == "synonyms"
	title := map[string]string{"meaning_note": "Meaning note", "reading_note": "Reading note"}[m.editField]
	if syn {
		title = "Synonyms"
	}
	m.textAt(img, x, y, btnH, 30, title, Black)
	bx := x + w
	if !syn {
		sw := m.btnW("Save")
		bx -= sw
		m.button(img, rect(bx, y, sw, btnH), "Save", true, m.edSubmit)
		bx -= 12
	}
	l := "Cancel"
	if syn {
		l = "Done"
	}
	cw := m.btnW(l)
	m.button(img, rect(bx-cw, y, cw, btnH), l, false, func() {
		if syn {
			m.edSubmit() // a typed synonym is added, not thrown away
		}
		m.setOverlay("")
	})
	y += btnH + 20

	kbTop := m.keyboardTop()
	if syn {
		var syns []string
		if d := m.view.Details; d != nil {
			syns = d.Meaning.Synonyms
		}
		if len(syns) == 0 {
			m.f.Draw(img, image.Pt(x, y), 21, "No synonyms yet.", Gray)
			y += 40
		}
		cx := x
		for _, s := range syns {
			s := s
			cw := m.f.Measure(22, s) + 70
			if cx+cw > x+w && cx > x {
				cx, y = x, y+60
			}
			chip := rect(cx, y, cw, 48)
			outline(img, chip, border, Black)
			m.textAt(img, cx+14, y, 48, 22, s, Black)
			m.textAt(img, chip.Max.X-34, y, 48, 26, "×", Black)
			m.on(chip, "syn:"+s, func() { m.send(msgEdit, map[string]string{"field": "remove_synonym", "text": s}) })
			cx += cw + 12
		}
		if len(syns) > 0 {
			y += 60
		}
		y += 10
	}

	boxH := 70
	if !syn {
		boxH = kbTop - 20 - y
	}
	box := rect(x, y, w, boxH)
	outline(img, box, border, Black)
	px := 24
	if m.edText == "" {
		ph := "write your note"
		if syn {
			ph = "type a synonym, then tap Add"
		}
		m.textAt(img, x+14, y, min(boxH, 70), px, ph, Faint)
	} else {
		// Show the end of the text: that is where typing happens.
		lh := int(float64(px)*1.3 + 0.5)
		lines := m.f.Wrap(px, m.edText+"▏", w-28)
		fit := max(1, (boxH-20)/lh)
		if len(lines) > fit {
			lines = lines[len(lines)-fit:]
		}
		ty := y + 10
		if syn {
			ty = y + (boxH-lh)/2
		}
		for i, l := range lines {
			m.f.Draw(img, image.Pt(x+14, ty+i*lh), px, l, Black)
		}
	}

	enter := "Save"
	can := true
	if syn {
		enter, can = "Add", strings.TrimSpace(m.edText) != ""
	}
	m.keyboard(img, kbSpec{
		full: true, enterLabel: enter, canSubmit: can,
		typed:     func(ch string) { m.edText += ch },
		backspace: func() { m.edText = dropLastRune(m.edText) },
		onEnter:   m.edSubmit,
	})
}
