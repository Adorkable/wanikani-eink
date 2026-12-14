package ui

import "testing"

// Cases ported from app/test/romaji.test.mjs.

func TestToKanaWords(t *testing.T) {
	cases := map[string]string{
		"gakkou": "がっこう", "konnichiha": "こんにちは", "konnnichiha": "こんにちは",
		"onna": "おんな", "shinnyuu": "しんにゅう", "kanji": "かんじ", "gen'an": "げんあん",
		"kyou": "きょう", "jouzu": "じょうず", "tsukue": "つくえ", "matcha": "まっちゃ",
		"sanpo": "さんぽ", "ra-men": "らーめん", "hito": "ひと", "ichi": "いち",
		"chuugoku": "ちゅうごく",
		"shi":      "し", "si": "し", "fu": "ふ", "hu": "ふ", "ji": "じ", "zi": "じ",
	}
	for romaji, kana := range cases {
		if got := ToKana(romaji, true); got != kana {
			t.Errorf("ToKana(%q) = %q, want %q", romaji, got, kana)
		}
	}
}

func TestToKanaLive(t *testing.T) {
	cases := []struct {
		in       string
		finalize bool
		want     string
	}{
		{"k", false, "k"}, {"ky", false, "ky"}, {"kan", false, "かn"}, {"kan", true, "かん"},
		{"gak", false, "がk"}, {"gakk", false, "がっk"}, {"konn", false, "こん"},
	}
	for _, c := range cases {
		if got := ToKana(c.in, c.finalize); got != c.want {
			t.Errorf("ToKana(%q, %v) = %q, want %q", c.in, c.finalize, got, c.want)
		}
	}
}

func TestBackspace(t *testing.T) {
	shown := func(raw string) string { return ToKana(Backspace(raw, true), false) }
	if got := Backspace("gakkou", true); got != "gakko" {
		t.Errorf("Backspace(gakkou) = %q", got)
	}
	for raw, want := range map[string]string{"gakko": "がっ", "kyou": "きょ", "kyo": "き", "konnichiha": "こんにち", "kon": "こ"} {
		if got := shown(raw); got != want {
			t.Errorf("shown after Backspace(%q) = %q, want %q", raw, got, want)
		}
	}
	if got := ToKana(Backspace("gakko", true)+"ko", false); got != "がっこ" {
		t.Errorf("retype after backspace = %q", got)
	}
	for _, c := range []struct {
		raw     string
		convert bool
		want    string
	}{{"shi", true, ""}, {"kan", true, "ka"}, {"school", false, "schoo"}, {"", true, ""}} {
		if got := Backspace(c.raw, c.convert); got != c.want {
			t.Errorf("Backspace(%q, %v) = %q, want %q", c.raw, c.convert, got, c.want)
		}
	}
}
