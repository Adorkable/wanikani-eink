package core

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings are the user's flow options, stored on the tablet.
type Settings struct {
	Lightning      bool `json:"lightning"`
	ConfirmCorrect bool `json:"confirmCorrect"`
	AutoShow       bool `json:"autoShow"`
	ExactMatch     bool `json:"exactMatch"`
	AllowUndo      bool `json:"allowUndo"`
	AllowSkip      bool `json:"allowSkip"`
	TabKanji       bool `json:"tabKanji"`
	TabSentences   bool `json:"tabSentences"`
	TabStats       bool `json:"tabStats"`
}

// DefaultSettings reproduce v1 behaviour.
func DefaultSettings() Settings {
	return Settings{AutoShow: true, AllowUndo: true, TabKanji: true, TabSentences: true, TabStats: true}
}

// LoadSettings reads settings; missing keys and unreadable files fall back to defaults.
func LoadSettings(path string) Settings {
	s := DefaultSettings()
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return DefaultSettings()
	}
	return s
}

func SaveSettings(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
