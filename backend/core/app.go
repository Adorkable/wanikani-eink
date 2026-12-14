// Package core is the platform-independent WaniKani review app: session
// logic, the WaniKani client, settings and the token paste page. A frontend
// (reMarkable AppLoad, Kindle, ...) feeds it message types and payloads via
// App.Post/App.Handle and draws the View values it is sent.
package core

import (
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Message types, frontend -> backend.
const (
	msgHello    = 1
	msgRefresh  = 2
	msgStart    = 3
	msgAnswer   = 4
	msgNext     = 5
	msgUndo     = 6
	msgHome     = 7 // "End": leave the session now
	msgPeek     = 8 // lightning: text typed so far
	msgSkip     = 9
	msgWrapUp   = 10
	msgSettings = 11
	msgEdit     = 12
	msgSetToken = 13

	msgTokenPageOpen  = 14 // token screen opened: start the paste page
	msgTokenPageClose = 15 // token screen closed
)

// MsgView is the message type a frontend transport uses for a View sent
// backend -> frontend (a JSON-encoded View).
const MsgView = 100

type View struct {
	Screen      string         `json:"screen"` // setup loading error home question correct wrong done
	Message     string         `json:"message,omitempty"`
	Settings    Settings       `json:"settings"`
	Version     string         `json:"version"` // app version, shown at the bottom of Settings
	WrappingUp  bool           `json:"wrappingUp"`
	Details     *DetailsView   `json:"details,omitempty"` // wrong screen
	Given       string         `json:"given,omitempty"`   // correct screen
	Toast       string         `json:"toast,omitempty"`
	TokenHint   string         `json:"tokenHint,omitempty"`
	TokenStatus string         `json:"tokenStatus,omitempty"` // checking saved rejected network
	TokenPage   *TokenPageView `json:"tokenPage,omitempty"`   // paste page, while the token screen is open
	Available   int            `json:"available"`
	Pending     int            `json:"pending"`
	Done        int            `json:"done"`
	Remaining   int            `json:"remaining"`
	Item        *ItemView      `json:"item,omitempty"`
	Ask         string         `json:"ask,omitempty"` // meaning | reading
	Notice      string         `json:"notice,omitempty"`
	Last        *LastAnswer    `json:"last,omitempty"`
	Wrong       *WrongView     `json:"wrong,omitempty"`
	Summary     *SummaryView   `json:"summary,omitempty"`
}

type ItemView struct {
	Type       string `json:"type"`
	Characters string `json:"characters"`
	Image      string `json:"image,omitempty"` // file:// URL
}

type WrongView struct {
	Given    string   `json:"given"`
	Meanings []string `json:"meanings"`
	Readings []string `json:"readings"`
}

type SummaryView struct {
	Reviewed   int          `json:"reviewed"`
	CorrectPct int          `json:"correctPct"`
	Missed     []MissedView `json:"missed"`
}

type MissedView struct {
	Characters string `json:"characters"`
	Image      string `json:"image,omitempty"`
	Meaning    string `json:"meaning"`
	Reading    string `json:"reading,omitempty"`
}

type Paths struct {
	ConfigDir string
	CacheDir  string
}

// App is the backend state machine. All state is touched only from the
// goroutine running Loop; other goroutines post closures to events.
type App struct {
	paths   Paths
	client  *Client
	sub     *Submitter
	send    func(View)
	events  chan func()
	rng     *rand.Rand
	view    View
	due     []Assignment
	session *Session

	settings        Settings
	editingDisabled bool   // WaniKani refused an edit for lack of permission
	toast           string // one-line notice, cleared by the next user action
	tokenStatus     string
	gen             int // numbers network requests; only the newest may change the screen
	tp              *tokenPage

	tokenPageAddr string // tests: listen address for the paste page

	apiBase     string        // tests: fake WaniKani server
	submitRetry time.Duration // tests: faster retries
	subStop     chan struct{}
	subDone     chan struct{}
}

func NewApp(paths Paths, send func(View), rng *rand.Rand) *App {
	return &App{paths: paths, send: send, events: make(chan func(), 64), rng: rng,
		settings: LoadSettings(filepath.Join(paths.ConfigDir, "settings.json"))}
}

func (a *App) newClient(token string) *Client {
	c := NewClient(token)
	if a.apiBase != "" {
		c.Base = a.apiBase
	}
	return c
}

func (a *App) canEdit() bool { return a.client != nil && !a.editingDisabled }

func readToken(configDir string) string {
	if t := strings.TrimSpace(os.Getenv("WANIKANI_TOKEN")); t != "" {
		return t
	}
	data, err := os.ReadFile(filepath.Join(configDir, "token"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// Post runs f on the app goroutine.
func (a *App) Post(f func()) { a.events <- f }

// Loop runs events until stop is closed.
func (a *App) Loop(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case f := <-a.events:
			f()
		}
	}
}

func (a *App) render() {
	if a.sub != nil {
		a.view.Pending = a.sub.Count()
	}
	a.view.Settings = a.settings
	a.view.Version = Version
	a.view.WrappingUp = a.session != nil && a.session.WrappingUp()
	a.view.Toast = a.toast
	a.view.TokenStatus = a.tokenStatus
	a.view.TokenPage = nil
	if a.tp != nil {
		a.view.TokenPage = a.tp.view()
	}
	a.view.TokenHint = ""
	if a.client != nil {
		if t := a.client.Token(); len(t) >= 4 {
			a.view.TokenHint = "…" + t[len(t)-4:]
		}
	}
	a.send(a.view)
}

func (a *App) show(v View) {
	a.view = v
	a.render()
}

// Handle processes a frontend message. Call it on the app goroutine.
func (a *App) Handle(typ uint32, payload []byte) {
	var p struct {
		Text  string `json:"text"`
		Field string `json:"field"`
		Token string `json:"token"`
	}
	json.Unmarshal(payload, &p)
	if typ != msgPeek {
		a.toast = ""
		a.tokenStatus = ""
	}
	switch typ {
	case msgHello, msgRefresh, msgHome:
		a.session = nil
		a.refresh()
	case msgStart:
		a.start()
	case msgAnswer:
		a.answer(p.Text, false)
	case msgPeek:
		a.peek(p.Text)
	case msgNext:
		a.next()
	case msgUndo:
		if a.settings.AllowUndo && a.session != nil && a.session.Undo() {
			a.showQuestion("Undone. Try again.")
		}
	case msgSkip:
		if a.settings.AllowSkip && a.session != nil && a.view.Screen == "question" && a.session.Skip() {
			a.showQuestion("")
		}
	case msgWrapUp:
		a.wrapUp()
	case msgSettings:
		a.saveSettings(payload)
	case msgEdit:
		a.edit(p.Field, p.Text)
	case msgSetToken:
		a.setToken(p.Token)
	case msgTokenPageOpen:
		a.openTokenPage()
	case msgTokenPageClose:
		a.closeTokenPage()
		a.render()
	}
}

func (a *App) ensureClient() bool {
	if a.client != nil {
		return true
	}
	token := readToken(a.paths.ConfigDir)
	if token == "" {
		a.show(View{Screen: "setup", Message: filepath.ToSlash(filepath.Join(a.paths.ConfigDir, "token"))})
		return false
	}
	a.client = a.newClient(token)
	a.sub = NewSubmitter(filepath.Join(a.paths.ConfigDir, "pending.json"), a.client, SubmitHooks{
		Changed:    func() { a.Post(a.render) },
		MaterialID: func(subject, id int) { a.Post(func() { a.materialID(subject, id) }) },
		Rejected:   func(op EditOp, err error) { a.Post(func() { a.editRejected(op, err) }) },
	})
	if a.submitRetry > 0 {
		a.sub.retry = a.submitRetry
	}
	a.subStop, a.subDone = make(chan struct{}), make(chan struct{})
	go func() { a.sub.Run(a.subStop); close(a.subDone) }()
	return true
}

// Close stops the submitter and waits for it. Call it after Loop has
// returned; queued events are discarded so a hook's Post cannot block it.
func (a *App) Close() {
	if a.tp != nil {
		a.tp.timer.Stop()
		a.tp.srv.Close()
	}
	if a.subStop == nil {
		return
	}
	close(a.subStop)
	for {
		select {
		case <-a.subDone:
			return
		case <-a.events:
		}
	}
}

func (a *App) errorView(err error) View {
	msg := err.Error()
	if errors.Is(err, ErrAuth) {
		msg = "WaniKani rejected the API token. Tap Change token below to enter a new one."
	} else if strings.HasPrefix(msg, "network:") {
		msg = "Can't reach WaniKani. Is wifi on?"
	}
	return View{Screen: "error", Message: msg}
}

func (a *App) refresh() {
	if !a.ensureClient() {
		return
	}
	a.sub.Kick()
	a.show(View{Screen: "loading", Message: "Checking for reviews…"})
	client := a.client
	a.gen++
	gen := a.gen
	go func() {
		due, err := client.DueAssignments()
		a.Post(func() {
			if gen != a.gen || a.view.Screen != "loading" {
				return // superseded by a later request
			}
			if err != nil {
				log.Printf("refresh: %v", err)
				a.show(a.errorView(err))
				return
			}
			a.due = due
			a.show(View{Screen: "home", Available: len(due)})
		})
	}()
}

func (a *App) start() {
	if a.client == nil || len(a.due) == 0 {
		a.refresh()
		return
	}
	due := a.due
	a.show(View{Screen: "loading", Message: "Loading " + strconv.Itoa(len(due)) + " reviews…"})
	client, cache := a.client, a.paths.CacheDir
	a.gen++
	gen := a.gen
	go func() {
		items, err := loadItems(client, cache, due)
		a.Post(func() {
			if gen != a.gen || a.view.Screen != "loading" {
				return // superseded by a later request
			}
			if err != nil {
				log.Printf("start: %v", err)
				a.show(a.errorView(err))
				return
			}
			a.session = NewSession(items, a.rng)
			a.session.Exact = a.settings.ExactMatch
			a.showQuestion("")
		})
	}()
}

func loadItems(client *Client, cacheDir string, due []Assignment) ([]*Item, error) {
	ids := make([]int, len(due))
	for i, d := range due {
		ids[i] = d.SubjectID
	}
	subjects, err := client.Subjects(ids)
	if err != nil {
		return nil, err
	}
	// Component subjects (for the Kanji / Radicals tab) not already loaded.
	var extra []int
	seen := map[int]bool{}
	for _, s := range subjects {
		for _, cid := range s.ComponentIDs {
			if subjects[cid] == nil && !seen[cid] {
				seen[cid] = true
				extra = append(extra, cid)
			}
		}
	}
	if len(extra) > 0 {
		more, err := client.Subjects(extra)
		if err != nil {
			return nil, err
		}
		for id, s := range more {
			subjects[id] = s
		}
	}
	materials, err := client.StudyMaterials(ids)
	if err != nil {
		return nil, err
	}
	stats, err := client.ReviewStatistics(ids)
	if err != nil {
		return nil, err
	}
	var items []*Item
	for _, d := range due {
		s := subjects[d.SubjectID]
		if s == nil {
			continue
		}
		if m := materials[s.ID]; m != nil {
			s.SetMaterial(*m)
		}
		s.Stats = stats[s.ID]
		s.Components = nil
		for _, cid := range s.ComponentIDs {
			if c := subjects[cid]; c != nil {
				if c.ImageURL != "" && c.ImagePath == "" {
					c.ImagePath = cacheImage(client, cacheDir, c)
				}
				s.Components = append(s.Components, c)
			}
		}
		if s.ImageURL != "" && s.ImagePath == "" {
			s.ImagePath = cacheImage(client, cacheDir, s)
		}
		items = append(items, &Item{AssignmentID: d.ID, SRSStage: d.SRSStage, Subject: s})
	}
	return items, nil
}

// cacheImage downloads a radical image once and returns its local path.
func cacheImage(client *Client, cacheDir string, s *Subject) string {
	p := filepath.Join(cacheDir, "img", strconv.Itoa(s.ID)+s.ImageExt)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	data, err := client.Download(s.ImageURL)
	if err != nil {
		log.Printf("image %d: %v", s.ID, err)
		return ""
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		log.Printf("image %d: %v", s.ID, err)
		return ""
	}
	return p
}

func fileURL(p string) string {
	if p == "" {
		return ""
	}
	return "file://" + filepath.ToSlash(p)
}

func itemView(s *Subject) *ItemView {
	return &ItemView{Type: s.TypeLabel(), Characters: s.Characters, Image: fileURL(s.ImagePath)}
}

func (a *App) showDone() {
	s := a.session
	sum := &SummaryView{Reviewed: s.Done(), Missed: []MissedView{}}
	perfect := 0
	for _, it := range s.finished {
		if it.WrongMeaning == 0 && it.WrongReading == 0 {
			perfect++
			continue
		}
		m := MissedView{Characters: it.Subject.Characters, Image: fileURL(it.Subject.ImagePath)}
		if ms := it.Subject.AcceptedMeanings(); len(ms) > 0 {
			m.Meaning = ms[0]
		}
		if rs := it.Subject.AcceptedReadings(); len(rs) > 0 {
			m.Reading = rs[0]
		}
		sum.Missed = append(sum.Missed, m)
	}
	if s.Done() > 0 {
		sum.CorrectPct = perfect * 100 / s.Done()
	}
	a.session = nil
	a.due = nil
	a.show(View{Screen: "done", Summary: sum})
}
