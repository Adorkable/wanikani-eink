package core

import "testing"

func TestStyleMarkup(t *testing.T) {
	cases := map[string]string{
		"A <kanji>big</kanji> & <reading>だい</reading>": "A <b>big</b> &amp; <u>だい</u>",
		"x < y":                   "x &lt; y",
		"<radical>a</radical>\nb": "<b>a</b><br>b",
		"<ja>日本</ja> <vocabulary>v</vocabulary> <meaning>m</meaning>": "日本 <b>v</b> <b>m</b>",
		`say "hi"`: "say &quot;hi&quot;",
		"it's":     "it&apos;s", // older Qt StyledText drops numeric entities like &#39;
	}
	for in, want := range cases {
		if got := styleMarkup(in); got != want {
			t.Errorf("styleMarkup(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlainTextEscapes(t *testing.T) {
	if got := plainText("<b>hi</b>\nyo"); got != "&lt;b&gt;hi&lt;/b&gt;<br>yo" {
		t.Fatalf("got %q", got)
	}
}

func TestStageName(t *testing.T) {
	for n, want := range map[int]string{1: "Apprentice I", 4: "Apprentice IV", 6: "Guru II", 9: "Burned", 0: ""} {
		if got := stageName(n); got != want {
			t.Errorf("stageName(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestStatsPct(t *testing.T) {
	if pct(9, 1) != 90 || pct(0, 0) != -1 {
		t.Fatalf("pct(9,1)=%d pct(0,0)=%d", pct(9, 1), pct(0, 0))
	}
}

func TestBuildDetailsTabsFollowSettings(t *testing.T) {
	school := vocabSchool()
	school.ReadingMnemonic = "<kanji>School</kanji> bell"
	school.MeaningNote = "<b>mine</b>"
	school.Sentences = []Sentence{{JA: "学校に行く。", EN: "I go to school."}}
	school.Components = []*Subject{{Object: "kanji", Characters: "学",
		Meanings: []Meaning{{"Study", true, true}}, Readings: []Reading{{"がく", true, true, "onyomi"}}}}
	school.Stats = &ReviewStats{MeaningCorrect: 9, MeaningIncorrect: 1}
	it := &Item{Subject: school, SRSStage: 6}

	set := DefaultSettings()
	d := buildDetails(it, set, true)
	if d.Reading == nil || d.Reading.Mnemonic != "<b>School</b> bell" || d.Reading.Readings[0] != "がっこう" {
		t.Fatalf("reading tab = %+v", d.Reading)
	}
	if d.Meaning.Note != "&lt;b&gt;mine&lt;/b&gt;" || d.Meaning.Synonyms[0] != "academy" {
		t.Fatalf("meaning tab = %+v", d.Meaning)
	}
	if len(d.Components) != 1 || d.ComponentsLabel != "Kanji" || d.Components[0].Reading != "がく" {
		t.Fatalf("components = %+v %q", d.Components, d.ComponentsLabel)
	}
	if d.Stats == nil || d.Stats.Stage != "Guru II" || d.Stats.MeaningPct != 90 || d.Stats.ReadingPct != -1 {
		t.Fatalf("stats = %+v", d.Stats)
	}
	if !d.CanEdit || len(d.Sentences) != 1 {
		t.Fatalf("canEdit/sentences wrong: %+v", d)
	}

	set.TabStats, set.TabKanji, set.TabSentences = false, false, false
	d = buildDetails(it, set, false)
	if d.Stats != nil || d.Components != nil || d.Sentences != nil || d.CanEdit {
		t.Fatalf("disabled tabs still present: %+v", d)
	}

	d = buildDetails(&Item{Subject: radicalGround()}, DefaultSettings(), true)
	if d.Reading != nil || d.Components != nil {
		t.Fatalf("radical details = %+v", d)
	}
}
