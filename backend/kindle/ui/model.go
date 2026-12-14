package ui

import (
	"bytes"
	"encoding/json"
	"image"
	"strings"

	"github.com/Adorkable/rmwani-kani/backend/core"
)

// Message types to core (the same numbers Main.qml sends).
const (
	msgHello          = 1
	msgRefresh        = 2
	msgStart          = 3
	msgAnswer         = 4
	msgNext           = 5
	msgUndo           = 6
	msgHome           = 7
	msgPeek           = 8
	msgSkip           = 9
	msgWrapUp         = 10
	msgSettings       = 11
	msgEdit           = 12
	msgSetToken       = 13
	msgTokenPageOpen  = 14
	msgTokenPageClose = 15
)

// Msg is a message for core.App.Handle.
type Msg struct {
	Type    uint32
	Payload string
}

// Hello is the first message a frontend sends.
var Hello = Msg{Type: msgHello, Payload: "{}"}

type target struct {
	r     image.Rectangle
	label string
	do    func()
}

// Model is the Kindle frontend: the latest View plus the state Main.qml
// keeps for itself. Not safe for concurrent use.
type Model struct {
	f    *Fonts
	W, H int
	view core.View

	raw     string // typed romaji / English
	waiting bool   // an answer is on its way to the backend

	overlay   string // "" | settings | token | editor
	tokenFrom string // where the token screen goes back to
	revealed  bool   // answer sheet shown
	editField string

	keyset string // keyboard: abc | sym
	shift  bool

	tab     string // answer sheet tab
	more    bool   // mnemonic takes the whole tab
	canMore bool   // set while rendering

	edText   string // editor
	tokText  string
	tokSent  bool
	tokShown string // last shown token status (edge detection)

	exit    bool
	targets []target
	out     []Msg
	images  map[string]*image.Gray
}

func NewModel(f *Fonts, w, h int) *Model {
	return &Model{f: f, W: w, H: h, revealed: true, keyset: "abc", tab: "meaning",
		view: core.View{Screen: "loading", Message: "Starting…"}, images: map[string]*image.Gray{}}
}

// Exit reports whether the user asked to leave the app.
func (m *Model) Exit() bool { return m.exit }

// Screen is the current view's screen name.
func (m *Model) Screen() string { return m.view.Screen }

// Overlay is the open overlay ("" if none).
func (m *Model) Overlay() string { return m.overlay }

func (m *Model) send(typ uint32, obj any) {
	payload := "{}"
	if obj != nil {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.Encode(obj)
		payload = strings.TrimSuffix(b.String(), "\n")
	}
	m.out = append(m.out, Msg{Type: typ, Payload: payload})
}

func (m *Model) flush() []Msg {
	out := m.out
	m.out = nil
	return out
}

// SetView takes a new view from core and returns any messages it causes.
func (m *Model) SetView(v core.View) []Msg {
	prev := m.view
	if ClearsInput(&prev, &v, m.waiting) {
		m.raw = ""
	}
	newSheet := OpensSheet(&prev, &v)
	if newSheet {
		m.revealed = v.Settings.AutoShow
	}
	m.waiting = false
	m.view = v
	if v.Screen != "wrong" && m.overlay == "editor" {
		m.setOverlay("")
	}
	if newSheet || !m.hasTab(m.tab) {
		m.resetTab()
	}
	m.checkTokenSaved()
	return m.flush()
}

// Tap runs the topmost target under p and returns the messages it causes.
func (m *Model) Tap(p image.Point) []Msg {
	for i := len(m.targets) - 1; i >= 0; i-- {
		if p.In(m.targets[i].r) {
			m.targets[i].do()
			m.checkTokenSaved()
			break
		}
	}
	return m.flush()
}

// TapLabel taps the target with this label (for previews and tests);
// false if there is none. Call Render first.
func (m *Model) TapLabel(label string) ([]Msg, bool) {
	for i := len(m.targets) - 1; i >= 0; i-- {
		if m.targets[i].label == label {
			r := m.targets[i].r
			return m.Tap(r.Min.Add(r.Size().Div(2))), true
		}
	}
	return nil, false
}

func (m *Model) on(r image.Rectangle, label string, do func()) {
	m.targets = append(m.targets, target{r: r, label: label, do: do})
}

func (m *Model) setOverlay(o string) {
	prev := m.overlay
	if o == prev {
		return
	}
	m.overlay = o
	m.keyset, m.shift = "abc", false
	if o == "token" {
		m.send(msgTokenPageOpen, nil)
	} else if prev == "token" {
		m.send(msgTokenPageClose, nil)
		m.tokSent, m.tokText = false, ""
	}
	m.tokShown = m.tokenStatus()
}

func (m *Model) openToken(from string) {
	m.tokenFrom = from
	m.setOverlay("token")
}

// tokenStatus is the backend's token status, but only one that answers a
// token sent since the screen opened (the status lingers in later views).
func (m *Model) tokenStatus() string {
	if m.overlay != "token" {
		return ""
	}
	if m.tokSent || (m.view.TokenPage != nil && m.view.TokenPage.Used) {
		return m.view.TokenStatus
	}
	return ""
}

func (m *Model) checkTokenSaved() {
	s := m.tokenStatus()
	if s == m.tokShown {
		return
	}
	m.tokShown = s
	if s == "saved" {
		m.tokSent, m.tokText = false, ""
		m.setOverlay(m.tokenFrom)
	}
}

// ---- Question --------------------------------------------------------

func (m *Model) inSession() bool {
	s := m.view.Screen
	return s == "question" || s == "correct" || s == "wrong"
}

func (m *Model) isReading() bool { return m.view.Ask == "reading" }

func (m *Model) shown() string {
	if m.isReading() {
		return ToKana(m.raw, false)
	}
	return m.raw
}

func (m *Model) answerText() string {
	t := strings.TrimSpace(m.raw)
	if m.isReading() {
		return ToKana(t, true)
	}
	return t
}

func (m *Model) typed(ch string) {
	if m.waiting || m.view.Screen != "question" {
		return
	}
	m.raw += ch
	if m.view.Settings.Lightning && strings.TrimSpace(m.raw) != "" {
		m.send(msgPeek, map[string]string{"text": m.answerText()})
	}
}

func (m *Model) submit() {
	if m.view.Screen == "correct" {
		m.send(msgNext, nil)
		return
	}
	if strings.TrimSpace(m.raw) == "" || m.waiting {
		return
	}
	m.waiting = true
	m.send(msgAnswer, map[string]string{"text": m.answerText()})
}

func (m *Model) backspace() {
	if !m.waiting && m.view.Screen == "question" {
		m.raw = Backspace(m.raw, m.isReading())
	}
}

// ---- Answer sheet -----------------------------------------------------

type tabInfo struct{ key, label string }

func (m *Model) tabs() []tabInfo {
	d := m.view.Details
	if d == nil {
		return nil
	}
	var t []tabInfo
	if d.Reading != nil {
		t = append(t, tabInfo{"reading", "Reading"})
	}
	t = append(t, tabInfo{"meaning", "Meaning"})
	if len(d.Components) > 0 {
		label := d.ComponentsLabel
		if label == "" {
			label = "Kanji"
		}
		t = append(t, tabInfo{"components", label})
	}
	if len(d.Sentences) > 0 {
		t = append(t, tabInfo{"sentences", "Sentences"})
	}
	if d.Stats != nil {
		t = append(t, tabInfo{"stats", "Stats"})
	}
	return t
}

func (m *Model) hasTab(key string) bool {
	for _, t := range m.tabs() {
		if t.key == key {
			return true
		}
	}
	return m.view.Details == nil
}

func (m *Model) resetTab() {
	m.more = false
	m.tab = "meaning"
	if m.isReading() && m.view.Details != nil && m.view.Details.Reading != nil {
		m.tab = "reading"
	}
}

var rawNoteReplacer = strings.NewReplacer("<br>", "\n", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&")

// rawNote turns a note escaped for display back into editable text.
func rawNote(s string) string { return rawNoteReplacer.Replace(s) }

func (m *Model) editNote(field, current string) {
	m.editField = field
	m.edText = current
	if field == "synonyms" {
		m.edText = ""
	}
	m.setOverlay("editor")
}

// ---- Editor -----------------------------------------------------------

func (m *Model) edSubmit() {
	if m.editField == "synonyms" {
		t := strings.TrimSpace(m.edText)
		if t == "" {
			return
		}
		m.send(msgEdit, map[string]string{"field": "add_synonym", "text": t})
		m.edText = ""
		return
	}
	m.send(msgEdit, map[string]string{"field": m.editField, "text": m.edText})
	m.setOverlay("")
}

// ---- Settings ---------------------------------------------------------

func (m *Model) toggleSetting(key string) {
	b, _ := json.Marshal(m.view.Settings)
	var s map[string]any
	json.Unmarshal(b, &s)
	v, _ := s[key].(bool)
	s[key] = !v
	m.send(msgSettings, s)
}
