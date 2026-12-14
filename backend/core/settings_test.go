package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsDefaultsWhenMissing(t *testing.T) {
	got := LoadSettings(filepath.Join(t.TempDir(), "nope.json"))
	if got != DefaultSettings() {
		t.Fatalf("got %+v, want defaults", got)
	}
	d := DefaultSettings()
	if d.Lightning || d.ConfirmCorrect || !d.AutoShow || d.ExactMatch || !d.AllowUndo || d.AllowSkip ||
		!d.TabKanji || !d.TabSentences || !d.TabStats {
		t.Fatalf("defaults = %+v", d)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	s := DefaultSettings()
	s.Lightning, s.TabStats = true, false
	if err := SaveSettings(p, s); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(p); got != s {
		t.Fatalf("got %+v, want %+v", got, s)
	}
}

func TestSettingsPartialFileKeepsDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(p, []byte(`{"lightning":true}`), 0o600)
	got := LoadSettings(p)
	if !got.Lightning || !got.AutoShow || !got.AllowUndo {
		t.Fatalf("got %+v", got)
	}
}
