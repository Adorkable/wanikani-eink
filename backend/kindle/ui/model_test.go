package ui

import (
	"encoding/json"
	"image"
	"strings"
	"testing"

	"github.com/Adorkable/rmwani-kani/backend/core"
)

func newModel(t *testing.T) *Model {
	t.Helper()
	return NewModel(testFonts(t), 758, 1024)
}

// tap renders, finds the target with this label and taps its centre.
func (m *Model) tap(t *testing.T, label string) []Msg {
	t.Helper()
	m.Render()
	for i := len(m.targets) - 1; i >= 0; i-- {
		if m.targets[i].label == label {
			r := m.targets[i].r
			return m.Tap(image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2))
		}
	}
	var have []string
	for _, tg := range m.targets {
		have = append(have, tg.label)
	}
	t.Fatalf("no target %q; have %q", label, have)
	return nil
}

func (m *Model) has(label string) bool {
	m.Render()
	for _, tg := range m.targets {
		if tg.label == label {
			return true
		}
	}
	return false
}

func (m *Model) typeKeys(t *testing.T, s string) {
	t.Helper()
	for _, r := range s {
		k := string(r)
		if k == " " {
			k = "space"
		}
		m.tap(t, "key:"+k)
	}
}

func one(t *testing.T, msgs []Msg, typ uint32, payload string) {
	t.Helper()
	if len(msgs) != 1 || msgs[0].Type != typ || (payload != "" && msgs[0].Payload != payload) {
		t.Fatalf("msgs = %+v, want one %d %s", msgs, typ, payload)
	}
}

func none(t *testing.T, msgs []Msg) {
	t.Helper()
	if len(msgs) != 0 {
		t.Fatalf("unexpected msgs %+v", msgs)
	}
}

func question(ask string, s core.Settings) core.View {
	return core.View{Screen: "question", Ask: ask, Settings: s, Remaining: 5,
		Item: &core.ItemView{Type: "Vocabulary", Characters: "今日"}}
}

func TestTypingAReadingSubmitsKana(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.typeKeys(t, "kyoun")
	if m.shown() != "きょうn" {
		t.Fatalf("shown = %q", m.shown())
	}
	one(t, m.tap(t, "key:Enter"), 4, `{"text":"きょうん"}`)
	none(t, m.tap(t, "key:Enter")) // waiting for the reply
	none(t, m.tap(t, "key:a"))     // typing blocked while waiting
	// The reply asks again (retry notice): input clears, typing works again.
	v := question("reading", core.DefaultSettings())
	v.Notice = "We want the reading"
	m.SetView(v)
	if m.raw != "" || m.waiting {
		t.Fatalf("raw=%q waiting=%v after retry", m.raw, m.waiting)
	}
}

func TestBackspaceRemovesWholeKana(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.typeKeys(t, "kyou")
	m.tap(t, "key:← delete")
	if m.shown() != "きょ" {
		t.Fatalf("shown = %q", m.shown())
	}
}

func TestMeaningIsTypedAsIs(t *testing.T) {
	m := newModel(t)
	m.SetView(question("meaning", core.DefaultSettings()))
	none(t, m.tap(t, "key:Enter")) // nothing typed
	m.typeKeys(t, "to day")
	one(t, m.tap(t, "key:Enter"), 4, `{"text":"to day"}`)
}

func TestLightningSendsPeek(t *testing.T) {
	m := newModel(t)
	s := core.DefaultSettings()
	s.Lightning = true
	m.SetView(question("meaning", s))
	one(t, m.tap(t, "key:d"), 8, `{"text":"d"}`)
}

func TestCorrectScreenNext(t *testing.T) {
	m := newModel(t)
	v := question("meaning", core.DefaultSettings())
	v.Screen, v.Given = "correct", "today"
	m.SetView(v)
	one(t, m.tap(t, "key:Next"), 5, "")
}

func TestTopBarInSession(t *testing.T) {
	m := newModel(t)
	m.SetView(question("meaning", core.DefaultSettings()))
	if m.has("Skip") {
		t.Fatal("Skip shown without allowSkip")
	}
	one(t, m.tap(t, "End"), 7, "")
	one(t, m.tap(t, "Wrap up"), 10, "")
	s := core.DefaultSettings()
	s.AllowSkip = true
	m.SetView(question("meaning", s))
	one(t, m.tap(t, "Skip"), 9, "")
}

func TestHomeAndExit(t *testing.T) {
	m := newModel(t)
	m.SetView(core.View{Screen: "home", Available: 3, Settings: core.DefaultSettings()})
	one(t, m.tap(t, "Start reviews"), 3, "")
	one(t, m.tap(t, "Refresh"), 2, "")
	if m.Exit() {
		t.Fatal("exit before tapping Exit")
	}
	none(t, m.tap(t, "Exit"))
	if !m.Exit() {
		t.Fatal("Exit did not exit")
	}
}

// The version sits at the bottom of Settings, in gray, and nowhere else changes.
func TestSettingsShowsVersionAtBottom(t *testing.T) {
	render := func(version string) *image.Gray {
		m := newModel(t)
		m.SetView(core.View{Screen: "home", Settings: core.DefaultSettings(), Version: version})
		none(t, m.tap(t, "Settings"))
		return m.Render()
	}
	without, with := render(""), render("0.5.0")
	strip := 60 // bottom strip where the version goes
	var dark int
	for y := 0; y < without.Rect.Dy(); y++ {
		for x := 0; x < without.Rect.Dx(); x++ {
			a, b := without.GrayAt(x, y).Y, with.GrayAt(x, y).Y
			if a == b {
				continue
			}
			if y < without.Rect.Dy()-strip {
				t.Fatalf("version changed pixel (%d,%d) above the bottom strip", x, y)
			}
			if b < 0x40 {
				dark++
			}
		}
	}
	if with.Pix == nil || bytesEqual(without.Pix, with.Pix) {
		t.Fatal("no version drawn")
	}
	if dark > 0 {
		t.Fatalf("version should be subtle gray, found %d near-black pixels", dark)
	}
}

func bytesEqual(a, b []byte) bool { return string(a) == string(b) }

func TestSettingsToggleSendsWholeObject(t *testing.T) {
	m := newModel(t)
	m.SetView(core.View{Screen: "home", Settings: core.DefaultSettings()})
	none(t, m.tap(t, "Settings"))
	msgs := m.tap(t, "toggle:lightning")
	one(t, msgs, 11, "")
	var s core.Settings
	if err := json.Unmarshal([]byte(msgs[0].Payload), &s); err != nil {
		t.Fatal(err)
	}
	want := core.DefaultSettings()
	want.Lightning = true
	if s != want {
		t.Fatalf("settings = %+v", s)
	}
}

func TestTokenScreenFromSettings(t *testing.T) {
	m := newModel(t)
	home := core.View{Screen: "home", Settings: core.DefaultSettings()}
	m.SetView(home)
	m.tap(t, "Settings")
	one(t, m.tap(t, "API token"), 14, "")
	none(t, m.tap(t, "key:Save")) // nothing typed
	m.tap(t, "key:⇧")
	m.typeKeys(t, "ab")
	if m.tokText != "Ab" {
		t.Fatalf("token text = %q (shift is one capital)", m.tokText)
	}
	one(t, m.tap(t, "key:Save"), 13, `{"token":"Ab"}`)
	v := home
	v.TokenStatus = "saved"
	one(t, m.SetView(v), 15, "")
	if m.overlay != "settings" || m.tokText != "" {
		t.Fatalf("after saved: overlay=%q text=%q", m.overlay, m.tokText)
	}
	// Opening again: the lingering "saved" status must not close it.
	one(t, m.tap(t, "API token"), 14, "")
	none(t, m.SetView(v))
	if m.overlay != "token" {
		t.Fatalf("stale saved status closed the token screen")
	}
	one(t, m.tap(t, "Back"), 15, "")
	if m.overlay != "settings" {
		t.Fatalf("Back from token went to %q", m.overlay)
	}
}

func TestTokenSymbolsLayer(t *testing.T) {
	m := newModel(t)
	m.SetView(core.View{Screen: "setup", Settings: core.DefaultSettings()})
	one(t, m.tap(t, "Enter token"), 14, "")
	m.tap(t, "key:?123")
	m.typeKeys(t, "1-")
	if m.tokText != "1-" {
		t.Fatalf("token text = %q", m.tokText)
	}
	one(t, m.tap(t, "Cancel"), 15, "")
	if m.overlay != "" {
		t.Fatalf("overlay = %q", m.overlay)
	}
}

func wrongView(autoShow bool) core.View {
	s := core.DefaultSettings()
	s.AutoShow = autoShow
	return core.View{Screen: "wrong", Ask: "reading", Settings: s,
		Item:  &core.ItemView{Type: "Kanji", Characters: "日"},
		Wrong: &core.WrongView{Given: "にち"},
		Details: &core.DetailsView{
			Reading: &core.TabReading{Readings: []string{"にち", "じつ"}, Mnemonic: "A <u>reading</u> story."},
			Meaning: core.TabMeaning{Meanings: []string{"Sun", "Day"}, Synonyms: []string{"old"}, Mnemonic: "The <b>sun</b>.",
				Note: "line1<br>&lt;2&gt;"},
			Components: []core.ComponentView{{Characters: "日", Meaning: "Sun"}},
			Stats:      &core.StatsView{Stage: "Guru", MeaningPct: 90, ReadingPct: -1},
			CanEdit:    true,
		}}
}

func TestAnswerSheet(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.SetView(wrongView(true))
	if m.tab != "reading" {
		t.Fatalf("tab = %q, want reading for a reading question", m.tab)
	}
	for _, l := range []string{"tab:reading", "tab:meaning", "tab:components", "tab:stats"} {
		if !m.has(l) {
			t.Fatalf("missing %s", l)
		}
	}
	if m.has("tab:sentences") {
		t.Fatal("sentences tab without sentences")
	}
	m.tap(t, "tab:meaning")
	m.SetView(wrongView(true)) // a re-render keeps the tab
	if m.tab != "meaning" {
		t.Fatalf("re-render reset tab to %q", m.tab)
	}
	one(t, m.tap(t, "Undo — typo"), 6, "")
	one(t, m.tap(t, "Next →"), 5, "")
}

func TestSheetHiddenUntilShowAnswer(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.SetView(wrongView(false))
	if m.has("tab:meaning") {
		t.Fatal("tabs shown before Show answer")
	}
	none(t, m.tap(t, "Show answer"))
	if !m.has("tab:meaning") {
		t.Fatal("tabs not shown after Show answer")
	}
}

func TestEditNote(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.SetView(wrongView(true))
	m.tap(t, "tab:meaning")
	none(t, m.tap(t, "edit:meaning_note"))
	if m.overlay != "editor" || m.edText != "line1\n<2>" {
		t.Fatalf("overlay=%q text=%q", m.overlay, m.edText)
	}
	m.tap(t, "key:← delete")
	m.tap(t, "key:?123")
	m.typeKeys(t, "3")
	one(t, m.tap(t, "Save"), 12, `{"field":"meaning_note","text":"line1\n<23"}`)
	if m.overlay != "" {
		t.Fatalf("editor still open after Save")
	}
}

func TestEditSynonyms(t *testing.T) {
	m := newModel(t)
	m.SetView(question("reading", core.DefaultSettings()))
	m.SetView(wrongView(true))
	m.tap(t, "tab:meaning")
	m.tap(t, "edit:synonyms")
	if m.edText != "" {
		t.Fatalf("synonym editor starts with %q", m.edText)
	}
	none(t, m.tap(t, "key:Add"))
	m.typeKeys(t, "sol")
	one(t, m.tap(t, "key:Add"), 12, `{"field":"add_synonym","text":"sol"}`)
	one(t, m.tap(t, "syn:old"), 12, `{"field":"remove_synonym","text":"old"}`)
	m.typeKeys(t, "star")
	one(t, m.tap(t, "Done"), 12, `{"field":"add_synonym","text":"star"}`)
	if m.overlay != "" {
		t.Fatal("Done left the editor open")
	}
	// The editor closes if the session moves off the wrong screen.
	m.tap(t, "edit:synonyms")
	m.SetView(question("meaning", core.DefaultSettings()))
	if m.overlay != "" {
		t.Fatal("editor open on a question")
	}
}

func TestRenderEveryScreenWithoutPanics(t *testing.T) {
	m := newModel(t)
	views := []core.View{
		{Screen: "loading", Message: "Starting…"},
		{Screen: "setup"},
		{Screen: "error", Message: "WaniKani rejected the API token. Tap Change token below."},
		{Screen: "home", Available: 0, Pending: 2, Toast: "Saved"},
		question("meaning", core.DefaultSettings()),
		wrongView(true),
		{Screen: "done", Summary: &core.SummaryView{Reviewed: 12, CorrectPct: 75,
			Missed: []core.MissedView{{Characters: "日", Meaning: "Sun", Reading: "にち"}}}},
	}
	for _, v := range views {
		m.SetView(v)
		img := m.Render()
		if img.Bounds() != image.Rect(0, 0, 758, 1024) {
			t.Fatalf("%s: bounds %v", v.Screen, img.Bounds())
		}
	}
	m.SetView(wrongView(true))
	for _, tab := range []string{"meaning", "components", "stats"} {
		m.tap(t, "tab:"+tab)
	}
	if !strings.Contains(m.tab, "stats") {
		t.Fatalf("tab = %q", m.tab)
	}
}
