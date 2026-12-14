package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultAPIBase = "https://api.wanikani.com/v2"

// Client talks to the WaniKani API v2. It is safe for concurrent use.
type Client struct {
	Base  string
	HTTP  *http.Client
	mu    sync.RWMutex
	token string
}

func NewClient(token string) *Client {
	return &Client{Base: defaultAPIBase, token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// SetToken replaces the API token for all later requests.
func (c *Client) SetToken(t string) {
	c.mu.Lock()
	c.token = t
	c.mu.Unlock()
}

func (c *Client) Token() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.token
}

// ErrAuth means the token was rejected.
var ErrAuth = errors.New("WaniKani rejected the API token")

// ErrForbidden means the token lacks a permission for this request.
var ErrForbidden = errors.New("the API token lacks permission for this")

// PermanentError is a request WaniKani will never accept (don't retry).
type PermanentError struct{ Msg string }

func (e *PermanentError) Error() string { return e.Msg }

func (c *Client) do(method, u string, body any) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token())
	req.Header.Set("Wanikani-Revision", "20170710")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, ErrAuth
	case resp.StatusCode == http.StatusForbidden:
		return nil, ErrForbidden
	case resp.StatusCode == http.StatusUnprocessableEntity:
		return nil, &PermanentError{fmt.Sprintf("WaniKani refused: %s", strings.TrimSpace(string(data)))}
	case resp.StatusCode >= 300:
		return nil, fmt.Errorf("WaniKani returned %s", resp.Status)
	}
	return data, nil
}

type collection struct {
	Pages struct {
		NextURL *string `json:"next_url"`
	} `json:"pages"`
	TotalCount int               `json:"total_count"`
	Data       []json.RawMessage `json:"data"`
}

// getAll follows pagination and returns every resource in a collection.
func (c *Client) getAll(path string, q url.Values) ([]json.RawMessage, error) {
	u := c.Base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var out []json.RawMessage
	for u != "" {
		data, err := c.do("GET", u, nil)
		if err != nil {
			return nil, err
		}
		var col collection
		if err := json.Unmarshal(data, &col); err != nil {
			return nil, fmt.Errorf("bad response: %w", err)
		}
		out = append(out, col.Data...)
		u = ""
		if col.Pages.NextURL != nil {
			u = *col.Pages.NextURL
		}
	}
	return out, nil
}

// Assignment is an assignment that is due for review.
type Assignment struct {
	ID        int
	SubjectID int
	SRSStage  int
}

func (c *Client) DueAssignments() ([]Assignment, error) {
	raw, err := c.getAll("/assignments", url.Values{
		"immediately_available_for_review": {"true"},
		"hidden":                           {"false"},
	})
	if err != nil {
		return nil, err
	}
	out := make([]Assignment, 0, len(raw))
	for _, r := range raw {
		var a struct {
			ID   int `json:"id"`
			Data struct {
				SubjectID int `json:"subject_id"`
				SRSStage  int `json:"srs_stage"`
			} `json:"data"`
		}
		if err := json.Unmarshal(r, &a); err != nil {
			return nil, err
		}
		out = append(out, Assignment{a.ID, a.Data.SubjectID, a.Data.SRSStage})
	}
	return out, nil
}

func idChunks(ids []int, size int) [][]int {
	var out [][]int
	for len(ids) > 0 {
		n := min(size, len(ids))
		out = append(out, ids[:n])
		ids = ids[n:]
	}
	return out
}

func joinIDs(ids []int) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = strconv.Itoa(id)
	}
	return strings.Join(s, ",")
}

func (c *Client) Subjects(ids []int) (map[int]*Subject, error) {
	out := map[int]*Subject{}
	for _, chunk := range idChunks(ids, 200) {
		raw, err := c.getAll("/subjects", url.Values{"ids": {joinIDs(chunk)}})
		if err != nil {
			return nil, err
		}
		for _, r := range raw {
			s, err := parseSubject(r)
			if err != nil {
				return nil, err
			}
			out[s.ID] = s
		}
	}
	return out, nil
}

func parseSubject(r json.RawMessage) (*Subject, error) {
	var v struct {
		ID     int    `json:"id"`
		Object string `json:"object"`
		Data   struct {
			Level           int          `json:"level"`
			Characters      *string      `json:"characters"`
			Meanings        []Meaning    `json:"meanings"`
			AuxMeanings     []AuxMeaning `json:"auxiliary_meanings"`
			Readings        []Reading    `json:"readings"`
			MeaningMnemonic *string      `json:"meaning_mnemonic"`
			MeaningHint     *string      `json:"meaning_hint"`
			ReadingMnemonic *string      `json:"reading_mnemonic"`
			ReadingHint     *string      `json:"reading_hint"`
			Sentences       []Sentence   `json:"context_sentences"`
			PartsOfSpeech   []string     `json:"parts_of_speech"`
			ComponentIDs    []int        `json:"component_subject_ids"`
			CharacterImages []struct {
				URL         string `json:"url"`
				ContentType string `json:"content_type"`
				Metadata    struct {
					Dimensions   string `json:"dimensions"`
					InlineStyles *bool  `json:"inline_styles"`
				} `json:"metadata"`
			} `json:"character_images"`
		} `json:"data"`
	}
	if err := json.Unmarshal(r, &v); err != nil {
		return nil, err
	}
	s := &Subject{
		ID: v.ID, Object: v.Object, Level: v.Data.Level,
		Meanings: v.Data.Meanings, AuxMeanings: v.Data.AuxMeanings, Readings: v.Data.Readings,
		MeaningMnemonic: str(v.Data.MeaningMnemonic), MeaningHint: str(v.Data.MeaningHint),
		ReadingMnemonic: str(v.Data.ReadingMnemonic), ReadingHint: str(v.Data.ReadingHint),
		Sentences: v.Data.Sentences, PartsOfSpeech: v.Data.PartsOfSpeech, ComponentIDs: v.Data.ComponentIDs,
	}
	if v.Data.Characters != nil {
		s.Characters = *v.Data.Characters
	}
	if s.Characters == "" {
		// Prefer the largest PNG, else an SVG with inline styles.
		best := 0
		for _, img := range v.Data.CharacterImages {
			if img.ContentType == "image/png" {
				w, _ := strconv.Atoi(strings.SplitN(img.Metadata.Dimensions, "x", 2)[0])
				if w > best {
					best, s.ImageURL, s.ImageExt = w, img.URL, ".png"
				}
			}
		}
		if s.ImageURL == "" {
			for _, img := range v.Data.CharacterImages {
				if img.ContentType == "image/svg+xml" && (img.Metadata.InlineStyles == nil || *img.Metadata.InlineStyles) {
					s.ImageURL, s.ImageExt = img.URL, ".svg"
					break
				}
			}
		}
	}
	return s, nil
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// StudyMaterials returns the user's notes and synonyms per subject ID.
func (c *Client) StudyMaterials(subjectIDs []int) (map[int]*StudyMaterial, error) {
	out := map[int]*StudyMaterial{}
	for _, chunk := range idChunks(subjectIDs, 200) {
		raw, err := c.getAll("/study_materials", url.Values{"subject_ids": {joinIDs(chunk)}})
		if err != nil {
			return nil, err
		}
		for _, r := range raw {
			var v struct {
				ID   int `json:"id"`
				Data struct {
					SubjectID   int      `json:"subject_id"`
					Synonyms    []string `json:"meaning_synonyms"`
					MeaningNote *string  `json:"meaning_note"`
					ReadingNote *string  `json:"reading_note"`
				} `json:"data"`
			}
			if err := json.Unmarshal(r, &v); err != nil {
				return nil, err
			}
			out[v.Data.SubjectID] = &StudyMaterial{ID: v.ID, SubjectID: v.Data.SubjectID,
				MeaningNote: str(v.Data.MeaningNote), ReadingNote: str(v.Data.ReadingNote), Synonyms: v.Data.Synonyms}
		}
	}
	return out, nil
}

// ReviewStatistics returns the user's answer statistics per subject ID.
func (c *Client) ReviewStatistics(subjectIDs []int) (map[int]*ReviewStats, error) {
	out := map[int]*ReviewStats{}
	for _, chunk := range idChunks(subjectIDs, 200) {
		raw, err := c.getAll("/review_statistics", url.Values{"subject_ids": {joinIDs(chunk)}})
		if err != nil {
			return nil, err
		}
		for _, r := range raw {
			var v struct {
				Data struct {
					SubjectID        int `json:"subject_id"`
					MeaningCorrect   int `json:"meaning_correct"`
					MeaningIncorrect int `json:"meaning_incorrect"`
					MeaningStreak    int `json:"meaning_current_streak"`
					ReadingCorrect   int `json:"reading_correct"`
					ReadingIncorrect int `json:"reading_incorrect"`
					ReadingStreak    int `json:"reading_current_streak"`
				} `json:"data"`
			}
			if err := json.Unmarshal(r, &v); err != nil {
				return nil, err
			}
			d := v.Data
			out[d.SubjectID] = &ReviewStats{d.MeaningCorrect, d.MeaningIncorrect, d.MeaningStreak,
				d.ReadingCorrect, d.ReadingIncorrect, d.ReadingStreak}
		}
	}
	return out, nil
}

// UpsertStudyMaterial creates (ID 0) or updates the user's study material
// and returns its ID.
func (c *Client) UpsertStudyMaterial(m StudyMaterial) (int, error) {
	fields := map[string]any{
		"meaning_note":     m.MeaningNote,
		"reading_note":     m.ReadingNote,
		"meaning_synonyms": append([]string{}, m.Synonyms...),
	}
	method, u := "PUT", c.Base+"/study_materials/"+strconv.Itoa(m.ID)
	if m.ID == 0 {
		method, u = "POST", c.Base+"/study_materials"
		fields["subject_id"] = m.SubjectID
	}
	data, err := c.do(method, u, map[string]any{"study_material": fields})
	if err != nil {
		return 0, err
	}
	var v struct {
		ID int `json:"id"`
	}
	json.Unmarshal(data, &v)
	if v.ID == 0 {
		v.ID = m.ID
	}
	return v.ID, nil
}

// CheckToken verifies the token with a cheap authenticated request.
func (c *Client) CheckToken() error {
	_, err := c.do("GET", c.Base+"/user", nil)
	return err
}

// SubmitReview records a finished review.
func (c *Client) SubmitReview(r Completed) error {
	_, err := c.do("POST", c.Base+"/reviews", map[string]any{"review": r})
	return err
}

// Download fetches a URL without the API token (images live on a CDN).
func (c *Client) Download(u string) ([]byte, error) {
	resp, err := c.HTTP.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download %s: %s", u, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
