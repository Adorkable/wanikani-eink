package core

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeWK is a minimal WaniKani API: two due reviews (a kanji and a radical
// drawn as an image), paginated assignments, and a reviews endpoint.
type fakeWK struct {
	mu             sync.Mutex
	reviews        []map[string]any
	reviewAuth     []string
	materials      []map[string]any // POST/PUT bodies, with "_method"
	failPOST       bool
	reviewToken    string // if set, reviews with another Authorization fail with 503
	forbidMaterial bool
	srv            *httptest.Server
}

func validToken(r *http.Request) bool {
	a := r.Header.Get("Authorization")
	return a == "Bearer good-token" || a == "Bearer new-token"
}

func newFakeWK(t *testing.T) *fakeWK {
	f := &fakeWK{}
	mux := http.NewServeMux()
	page := func(w http.ResponseWriter, data any, next string) {
		var nextURL any
		if next != "" {
			nextURL = f.srv.URL + next
		}
		json.NewEncoder(w).Encode(map[string]any{
			"object": "collection", "pages": map[string]any{"next_url": nextURL}, "data": data,
		})
	}
	mux.HandleFunc("/assignments", func(w http.ResponseWriter, r *http.Request) {
		if !validToken(r) {
			w.WriteHeader(401)
			return
		}
		if r.URL.Query().Get("page_after_id") == "" {
			page(w, []any{map[string]any{"id": 1, "data": map[string]any{"subject_id": 440, "srs_stage": 6}}}, "/assignments?page_after_id=1")
			return
		}
		page(w, []any{map[string]any{"id": 2, "data": map[string]any{"subject_id": 8762, "srs_stage": 2}}}, "")
	})
	subjects := func() map[string]any {
		return map[string]any{
			"440": map[string]any{"id": 440, "object": "kanji", "data": map[string]any{
				"level": 1, "characters": "一",
				"meanings":           []any{map[string]any{"meaning": "One", "primary": true, "accepted_answer": true}},
				"auxiliary_meanings": []any{},
				"readings": []any{
					map[string]any{"reading": "いち", "primary": true, "accepted_answer": true, "type": "onyomi"},
				},
				"meaning_mnemonic":      "Lying on the <radical>ground</radical> is <kanji>one</kanji>.",
				"meaning_hint":          "Count it.",
				"reading_mnemonic":      "<reading>いち</reading> like itchy.",
				"reading_hint":          nil,
				"component_subject_ids": []int{1},
			}},
			"1": map[string]any{"id": 1, "object": "radical", "data": map[string]any{
				"level": 1, "characters": "一",
				"meanings":         []any{map[string]any{"meaning": "Ground", "primary": true, "accepted_answer": true}},
				"meaning_mnemonic": "flat",
			}},
			"8762": map[string]any{"id": 8762, "object": "radical", "data": map[string]any{
				"level": 1, "characters": nil,
				"meanings": []any{map[string]any{"meaning": "Gun", "primary": true, "accepted_answer": true}},
				"character_images": []any{
					map[string]any{"url": f.srv.URL + "/img/a", "content_type": "image/png", "metadata": map[string]any{"dimensions": "64x64"}},
					map[string]any{"url": f.srv.URL + "/img/b", "content_type": "image/png", "metadata": map[string]any{"dimensions": "256x256"}},
				},
			}},
		}
	}
	mux.HandleFunc("/subjects", func(w http.ResponseWriter, r *http.Request) {
		var out []any
		all := subjects()
		for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
			if s, ok := all[id]; ok {
				out = append(out, s)
			}
		}
		page(w, out, "")
	})
	mux.HandleFunc("/review_statistics", func(w http.ResponseWriter, r *http.Request) {
		page(w, []any{map[string]any{"data": map[string]any{"subject_id": 440,
			"meaning_correct": 9, "meaning_incorrect": 1, "meaning_current_streak": 4,
			"reading_correct": 3, "reading_incorrect": 1, "reading_current_streak": 2}}}, "")
	})
	material := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			page(w, []any{map[string]any{"id": 77, "data": map[string]any{"subject_id": 8762,
				"meaning_synonyms": []string{"pistol"}, "meaning_note": "pew", "reading_note": nil}}}, "")
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.forbidMaterial {
			w.WriteHeader(403)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var v map[string]map[string]any
		json.Unmarshal(body, &v)
		m := v["study_material"]
		m["_method"] = r.Method + " " + r.URL.Path
		f.materials = append(f.materials, m)
		json.NewEncoder(w).Encode(map[string]any{"id": 900, "object": "study_material"})
	}
	mux.HandleFunc("/study_materials", material)
	mux.HandleFunc("/study_materials/", material)
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if !validToken(r) {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"object":"user","data":{"username":"x"}}`)
	})
	mux.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.URL.Path)
	})
	mux.HandleFunc("/reviews", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method != "POST" || r.Header.Get("Wanikani-Revision") != "20170710" {
			w.WriteHeader(400)
			return
		}
		if f.failPOST || (f.reviewToken != "" && r.Header.Get("Authorization") != f.reviewToken) {
			w.WriteHeader(503)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var v map[string]map[string]any
		json.Unmarshal(body, &v)
		f.reviews = append(f.reviews, v["review"])
		f.reviewAuth = append(f.reviewAuth, r.Header.Get("Authorization"))
		w.WriteHeader(201)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

type harness struct {
	t     *testing.T
	app   *App
	views chan View
	dir   string
}

func newHarness(t *testing.T, fake *fakeWK, token string) *harness {
	dir := t.TempDir()
	paths := Paths{ConfigDir: filepath.Join(dir, "config"), CacheDir: filepath.Join(dir, "cache")}
	if token != "" {
		os.MkdirAll(paths.ConfigDir, 0o700)
		os.WriteFile(filepath.Join(paths.ConfigDir, "token"), []byte(token+"\n"), 0o600)
	}
	h := &harness{t: t, views: make(chan View, 100), dir: dir}
	h.app = NewApp(paths, func(v View) { h.views <- v }, rand.New(rand.NewSource(7)))
	h.app.apiBase = fake.srv.URL
	h.app.submitRetry = 50 * time.Millisecond
	stop, loopDone := make(chan struct{}), make(chan struct{})
	// Stop the loop and the submitter before t.TempDir is removed; on Windows
	// a late pending.json write made the cleanup fail.
	t.Cleanup(func() { close(stop); <-loopDone; h.app.Close() })
	go func() { h.app.Loop(stop); close(loopDone) }()
	h.send(msgHello, "{}") // creates the client
	h.waitFor("")          // first view
	return h
}

// waitUntil returns the first view matching pred.
func (h *harness) waitUntil(what string, pred func(View) bool) View {
	h.t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case v := <-h.views:
			if pred(v) {
				return v
			}
		case <-timeout:
			h.t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// expectNoView fails if any view arrives within d.
func (h *harness) expectNoView(d time.Duration) {
	h.t.Helper()
	select {
	case v := <-h.views:
		h.t.Fatalf("unexpected view %+v", v)
	case <-time.After(d):
	}
}

// startSession goes from hello to the first question.
func (h *harness) startSession() View {
	h.send(msgRefresh, "{}")
	h.waitFor("home")
	h.send(msgStart, "{}")
	return h.waitFor("question")
}

// advanceTo answers correctly until the kanji's question of the given kind.
func (h *harness) advanceTo(q View, ask string) View {
	h.t.Helper()
	for steps := 0; !(q.Item.Type == "Kanji" && q.Ask == ask); steps++ {
		if steps > 5 || q.Screen != "question" {
			h.t.Fatalf("never reached kanji %s (at %+v)", ask, q)
		}
		ans := map[string]string{"Kanji/meaning": "one", "Kanji/reading": "いち", "Radical/meaning": "pistol"}[q.Item.Type+"/"+q.Ask]
		b, _ := json.Marshal(map[string]string{"text": ans})
		h.send(msgAnswer, string(b))
		q = h.waitFor("")
	}
	return q
}

func (h *harness) settings(mut func(*Settings)) {
	s := DefaultSettings()
	mut(&s)
	b, _ := json.Marshal(s)
	h.send(msgSettings, string(b))
	h.waitUntil("settings echo", func(v View) bool { return v.Settings == s })
}

func TestConfirmCorrectStops(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.settings(func(s *Settings) { s.ConfirmCorrect = true })
	q := h.advanceTo(h.startSession(), "meaning")
	h.send(msgAnswer, `{"text":"one"}`)
	c := h.waitFor("")
	if c.Screen != "correct" || c.Given != "one" {
		t.Fatalf("view = %s %q, want correct screen", c.Screen, c.Given)
	}
	h.send(msgNext, "{}")
	n := h.waitFor("")
	if n.Screen != "question" || n.Ask != "reading" || n.Item.Characters != q.Item.Characters {
		t.Fatalf("after next = %+v", n)
	}
}

func TestPeekAdvancesOnlyWhenRight(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.settings(func(s *Settings) { s.Lightning = true; s.ConfirmCorrect = true })
	h.advanceTo(h.startSession(), "meaning")
	h.send(msgPeek, `{"text":"on"}`)
	h.expectNoView(200 * time.Millisecond)
	h.send(msgPeek, `{"text":"one"}`)
	n := h.waitFor("")
	if n.Screen != "question" || n.Ask != "reading" {
		t.Fatalf("peek did not advance straight to the next question: %+v", n)
	}
}

func TestSettingsPersistAndEcho(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.settings(func(s *Settings) { s.AllowSkip = true; s.TabStats = false })
	got := LoadSettings(filepath.Join(h.dir, "config", "settings.json"))
	if !got.AllowSkip || got.TabStats {
		t.Fatalf("saved settings = %+v", got)
	}
}

func TestWrongViewHasDetails(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.advanceTo(h.startSession(), "meaning")
	h.send(msgAnswer, `{"text":"two"}`)
	w := h.waitFor("wrong")
	d := w.Details
	if d == nil || d.Reading == nil || d.Reading.Mnemonic == "" || d.Stats == nil || d.Stats.Stage != "Guru II" || !d.CanEdit {
		t.Fatalf("details = %+v", d)
	}
	if len(d.Components) != 1 || d.ComponentsLabel != "Radicals" {
		t.Fatalf("components = %+v %q", d.Components, d.ComponentsLabel)
	}
}

func TestEditAddSynonymRegrades(t *testing.T) {
	fake := newFakeWK(t)
	h := newHarness(t, fake, "good-token")
	h.advanceTo(h.startSession(), "meaning")
	h.send(msgAnswer, `{"text":"uno"}`)
	h.waitFor("wrong")
	h.send(msgEdit, `{"field":"add_synonym","text":"uno"}`)
	n := h.waitFor("")
	if n.Screen != "question" || n.Ask != "reading" || n.Item.Type != "Kanji" {
		t.Fatalf("after synonym = %+v", n)
	}
	h.waitUntil("material posted", func(View) bool {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return len(fake.materials) == 1
	})
	fake.mu.Lock()
	m := fake.materials[0]
	fake.mu.Unlock()
	if m["_method"] != "POST /study_materials" || m["subject_id"].(float64) != 440 || m["meaning_synonyms"].([]any)[0] != "uno" {
		t.Fatalf("material = %v", m)
	}
	// Finish the kanji: its review must have no meaning miss.
	h.send(msgAnswer, `{"text":"いち"}`)
	h.waitUntil("kanji review", func(View) bool {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		for _, r := range fake.reviews {
			if r["assignment_id"].(float64) == 1 {
				return true
			}
		}
		return false
	})
	fake.mu.Lock()
	defer fake.mu.Unlock()
	for _, r := range fake.reviews {
		if r["assignment_id"].(float64) == 1 && r["incorrect_meaning_answers"].(float64) != 0 {
			t.Fatalf("regraded miss still counted: %v", r)
		}
	}
}

func TestEditForbiddenRollsBack(t *testing.T) {
	fake := newFakeWK(t)
	fake.forbidMaterial = true
	h := newHarness(t, fake, "good-token")
	h.advanceTo(h.startSession(), "meaning")
	h.send(msgAnswer, `{"text":"two"}`)
	h.waitFor("wrong")
	h.send(msgEdit, `{"field":"meaning_note","text":"my note"}`)
	v := h.waitUntil("refusal toast", func(v View) bool { return strings.Contains(v.Toast, "study_materials:create") })
	if v.Screen != "wrong" || v.Details.Meaning.Note != "" || v.Details.CanEdit {
		t.Fatalf("after refusal = %+v / %+v", v, v.Details)
	}
}

func TestEditRefusesNinthSynonym(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.advanceTo(h.startSession(), "meaning")
	h.send(msgAnswer, `{"text":"two"}`)
	h.waitFor("wrong")
	for i := 0; i < 8; i++ {
		h.send(msgEdit, fmt.Sprintf(`{"field":"add_synonym","text":"s%d"}`, i))
		n := i + 1
		h.waitUntil("synonym added", func(v View) bool { return v.Details != nil && len(v.Details.Meaning.Synonyms) == n })
	}
	h.send(msgEdit, `{"field":"add_synonym","text":"s9"}`)
	v := h.waitUntil("toast", func(v View) bool { return v.Toast != "" })
	if v.Toast != "WaniKani allows at most 8 synonyms." || len(v.Details.Meaning.Synonyms) != 8 {
		t.Fatalf("toast %q synonyms %v", v.Toast, v.Details.Meaning.Synonyms)
	}
}

func TestSkipAndWrapUpMessages(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.settings(func(s *Settings) { s.AllowSkip = true })
	q := h.startSession()
	h.send(msgSkip, "{}")
	n := h.waitFor("question")
	if n.Item.Characters == q.Item.Characters && n.Item.Image == q.Item.Image {
		t.Fatalf("skip did not change the item")
	}
	h.send(msgWrapUp, "{}")
	w := h.waitFor("")
	if !w.WrappingUp || w.Remaining != 1 {
		t.Fatalf("wrap up view = %+v", w)
	}
}

func TestSetTokenRejectedKeepsOld(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	h.send(msgSetToken, `{"token":"bad-token"}`)
	v := h.waitUntil("rejected", func(v View) bool { return v.TokenStatus == "rejected" })
	data, _ := os.ReadFile(filepath.Join(h.dir, "config", "token"))
	if strings.TrimSpace(string(data)) != "good-token" || v.TokenHint != "…oken" {
		t.Fatalf("token file %q hint %q", data, v.TokenHint)
	}
}

func TestViewCarriesVersion(t *testing.T) {
	old := Version
	Version = "9.8.7"
	t.Cleanup(func() { Version = old })
	h := newHarness(t, newFakeWK(t), "good-token")
	v := h.waitFor("home")
	if v.Version != "9.8.7" {
		t.Fatalf("view version = %q", v.Version)
	}
}

func TestSetTokenFromSetupScreen(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "")
	h.send(msgSetToken, `{"token":"new-token"}`)
	h.waitUntil("saved", func(v View) bool { return v.TokenStatus == "saved" })
	h.waitFor("home")
}

func TestSetTokenSavedWhilePending(t *testing.T) {
	fake := newFakeWK(t)
	fake.failPOST = true
	h := newHarness(t, fake, "good-token")
	q := h.startSession()
	if q.Item.Type == "Kanji" {
		q = h.advanceTo(q, "reading")
		h.send(msgAnswer, `{"text":"いち"}`)
	} else {
		h.send(msgAnswer, `{"text":"pistol"}`)
	}
	h.waitUntil("one pending", func(v View) bool { return v.Pending == 1 })
	h.send(msgSetToken, `{"token":"new-token"}`)
	h.waitUntil("saved", func(v View) bool { return v.TokenStatus == "saved" })
	// A retry already in flight still carries the old token, so only accept
	// the new one: the review gets through only once the app switches tokens.
	fake.mu.Lock()
	fake.failPOST = false
	fake.reviewToken = "Bearer new-token"
	fake.mu.Unlock()
	h.app.Post(func() { h.app.sub.Kick() })
	h.waitUntil("review sent with the new token", func(View) bool {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return len(fake.reviewAuth) == 1
	})
}

func (h *harness) send(typ uint32, payload string) {
	h.app.Post(func() { h.app.Handle(typ, []byte(payload)) })
}

// waitFor returns the next view with the given screen ("" = any view),
// skipping others.
func (h *harness) waitFor(screen string) View {
	h.t.Helper()
	timeout := time.After(5 * time.Second)
	var last View
	for {
		select {
		case v := <-h.views:
			if screen == "" || v.Screen == screen {
				return v
			}
			last = v
		case <-timeout:
			h.t.Fatalf("timed out waiting for screen %q; last view %s %q", screen, last.Screen, last.Message)
		}
	}
}

func TestAppNoToken(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "")
	h.send(msgRefresh, "{}")
	if v := h.waitFor(""); v.Screen != "setup" {
		t.Fatalf("screen = %s", v.Screen)
	}
}

func TestAppBadToken(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "bad-token")
	h.send(msgRefresh, "{}")
	v := h.waitFor("error")
	if v.Message == "" {
		t.Fatal("no error message")
	}
}

func TestAppFullSession(t *testing.T) {
	fake := newFakeWK(t)
	h := newHarness(t, fake, "good-token")
	h.send(msgRefresh, "{}")
	home := h.waitFor("home")
	if home.Available != 2 {
		t.Fatalf("available = %d, want 2 (pagination)", home.Available)
	}
	h.send(msgStart, "{}")
	q := h.waitFor("question")

	answers := map[string]map[string]string{
		"Kanji":   {"meaning": "one", "reading": "いち"},
		"Radical": {"meaning": "pistol"}, // user synonym
	}
	wrongDone := false
	for steps := 0; q.Screen == "question"; steps++ {
		if steps > 10 {
			t.Fatal("session did not end")
		}
		if q.Item.Type == "Radical" && q.Item.Image == "" {
			t.Fatal("radical image not cached")
		}
		ans := answers[q.Item.Type][q.Ask]
		if !wrongDone && q.Item.Type == "Kanji" && q.Ask == "reading" {
			wrongDone = true
			h.send(msgAnswer, `{"text":"に"}`)
			w := h.waitFor("wrong")
			if w.Wrong.Given != "に" || w.Wrong.Readings[0] != "いち" {
				t.Fatalf("wrong view = %+v", w.Wrong)
			}
			h.send(msgNext, "{}")
			q = h.waitFor("")
			continue
		}
		b, _ := json.Marshal(map[string]string{"text": ans})
		h.send(msgAnswer, string(b))
		q = h.waitFor("")
	}
	if q.Screen != "done" || q.Summary.Reviewed != 2 || q.Summary.CorrectPct != 50 || len(q.Summary.Missed) != 1 {
		t.Fatalf("done view = %+v / %+v", q, q.Summary)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		fake.mu.Lock()
		n := len(fake.reviews)
		fake.mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("got %d reviews submitted, want 2", n)
		}
		time.Sleep(20 * time.Millisecond)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	for _, r := range fake.reviews {
		if r["assignment_id"].(float64) == 1 && r["incorrect_reading_answers"].(float64) != 1 {
			t.Errorf("kanji review = %v, want 1 incorrect reading", r)
		}
	}
}

func TestLoadItemsFillsDetails(t *testing.T) {
	fake := newFakeWK(t)
	c := NewClient("good-token")
	c.Base = fake.srv.URL
	items, err := loadItems(c, t.TempDir(), []Assignment{{ID: 1, SubjectID: 440, SRSStage: 6}, {ID: 2, SubjectID: 8762, SRSStage: 2}})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int]*Item{}
	for _, it := range items {
		byID[it.Subject.ID] = it
	}
	one, gun := byID[440], byID[8762]
	if one == nil || gun == nil {
		t.Fatalf("items = %v", items)
	}
	s := one.Subject
	if one.SRSStage != 6 || s.MeaningMnemonic == "" || s.ReadingMnemonic == "" || s.MeaningHint != "Count it." || s.ReadingHint != "" {
		t.Errorf("kanji fields = %+v", s)
	}
	if len(s.Components) != 1 || s.Components[0].Meanings[0].Meaning != "Ground" {
		t.Errorf("components = %+v", s.Components)
	}
	if s.Stats == nil || s.Stats.MeaningCorrect != 9 || s.Stats.ReadingStreak != 2 {
		t.Errorf("stats = %+v", s.Stats)
	}
	g := gun.Subject
	if g.StudyMaterialID != 77 || g.MeaningNote != "pew" || g.ReadingNote != "" || g.Synonyms[0] != "pistol" {
		t.Errorf("study material = %+v", g)
	}
}
