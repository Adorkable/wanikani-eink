package core

import "testing"

func TestRevertEditOnlyUndoesItsOwnChange(t *testing.T) {
	sm := func(mn string, syn ...string) StudyMaterial {
		return StudyMaterial{SubjectID: 1, MeaningNote: mn, Synonyms: syn}
	}
	// Offline: add A, add B, then edit the note. All three queued.
	op1 := EditOp{Before: sm(""), After: sm("", "A")}
	op2 := EditOp{Before: sm("", "A"), After: sm("", "A", "B")}
	op3 := EditOp{Before: sm("", "A", "B"), After: sm("note", "A", "B")}
	cur := op3.After

	// Both synonym edits refused: neither synonym may survive, the note stays.
	cur = revertEdit(cur, op1)
	cur = revertEdit(cur, op2)
	if len(cur.Synonyms) != 0 || cur.MeaningNote != "note" {
		t.Fatalf("after refusing both synonyms: %+v", cur)
	}

	// A refused note edit leaves later synonyms alone.
	cur = revertEdit(sm("note", "A", "B"), op3)
	if cur.MeaningNote != "" || len(cur.Synonyms) != 2 {
		t.Fatalf("after refusing the note: %+v", cur)
	}

	// A refused removal puts the synonym back.
	op4 := EditOp{Before: sm("", "A", "B"), After: sm("", "B")}
	cur = revertEdit(sm("", "B"), op4)
	if len(cur.Synonyms) != 2 {
		t.Fatalf("after refusing a removal: %+v", cur)
	}
}

func kanjiOne() *Subject {
	return &Subject{
		Object:     "kanji",
		Characters: "一",
		Meanings:   []Meaning{{"One", true, true}},
		AuxMeanings: []AuxMeaning{
			{"1", "whitelist"},
			{"First", "blacklist"},
		},
		Readings: []Reading{
			{"いち", true, true, "onyomi"},
			{"いつ", false, true, "onyomi"},
			{"ひと", false, false, "kunyomi"},
		},
	}
}

func vocabSchool() *Subject {
	return &Subject{
		Object:     "vocabulary",
		Characters: "学校",
		Meanings:   []Meaning{{"School", true, true}},
		Readings:   []Reading{{"がっこう", true, true, ""}},
		Synonyms:   []string{"academy"},
	}
}

func TestCheckMeaning(t *testing.T) {
	cases := []struct {
		s      *Subject
		answer string
		want   Verdict
	}{
		{kanjiOne(), "one", Correct},
		{kanjiOne(), "  ONE ", Correct},
		{kanjiOne(), "1", Correct},       // whitelist
		{kanjiOne(), "first", Incorrect}, // blacklist
		{kanjiOne(), "two", Incorrect},
		{kanjiOne(), "on", Incorrect}, // short words need exact match
		{kanjiOne(), "", Retry},
		{vocabSchool(), "schol", Correct},   // one typo on a 6-letter word
		{vocabSchool(), "academy", Correct}, // user synonym
		{vocabSchool(), "skate", Incorrect},
		{vocabSchool(), "がっこう", Retry},
	}
	for _, c := range cases {
		got := CheckMeaning(c.s, c.answer, false)
		if got.Verdict != c.want {
			t.Errorf("CheckMeaning(%s, %q) = %v (%s), want %v", c.s.Characters, c.answer, got.Verdict, got.Message, c.want)
		}
	}
}

func TestCheckReading(t *testing.T) {
	cases := []struct {
		s      *Subject
		answer string
		want   Verdict
	}{
		{kanjiOne(), "いち", Correct},
		{kanjiOne(), "いつ", Correct},
		{kanjiOne(), "イチ", Correct}, // katakana accepted
		{kanjiOne(), "ひと", Retry},   // valid but not the wanted reading
		{kanjiOne(), "に", Incorrect},
		{kanjiOne(), "ichi", Retry}, // not kana
		{vocabSchool(), "がっこう", Correct},
		{vocabSchool(), "がこう", Incorrect},
	}
	for _, c := range cases {
		got := CheckReading(c.s, c.answer)
		if got.Verdict != c.want {
			t.Errorf("CheckReading(%s, %q) = %v (%s), want %v", c.s.Characters, c.answer, got.Verdict, got.Message, c.want)
		}
	}
	if m := CheckReading(kanjiOne(), "ひと").Message; m != "Right reading, but we want the on'yomi." {
		t.Errorf("retry message = %q", m)
	}
}

func TestCheckMeaningExact(t *testing.T) {
	if got := CheckMeaning(vocabSchool(), "schol", true); got.Verdict != Incorrect {
		t.Fatalf("exact: schol = %v", got.Verdict)
	}
	if got := CheckMeaning(vocabSchool(), "School", true); got.Verdict != Correct {
		t.Fatalf("exact: School = %v", got.Verdict)
	}
}

func TestLightning(t *testing.T) {
	s := vocabSchool()
	for text, want := range map[string]bool{"scho": false, "schol": false, "shcool": true, "school": true, "academy": true} {
		if got := LightningOK(s, "meaning", text, false); got != want {
			t.Errorf("LightningOK(school, %q) = %v, want %v", text, got, want)
		}
	}
	if LightningOK(s, "meaning", "shcool", true) {
		t.Error("exact lightning accepted a typo")
	}
	if !LightningOK(kanjiOne(), "reading", "いち", false) || LightningOK(kanjiOne(), "reading", "い", false) {
		t.Error("reading lightning wrong")
	}
	if LightningOK(kanjiOne(), "reading", "ひと", false) {
		t.Error("lightning fired on a retry reading")
	}
	two := &Subject{Object: "vocabulary", Meanings: []Meaning{{"One", true, true}, {"One Person", false, true}}}
	if !LightningOK(two, "meaning", "one", false) {
		t.Error("short accepted answer should fire")
	}
	if LightningOK(kanjiOne(), "meaning", "first", false) {
		t.Error("blacklisted answer fired")
	}
}

func TestMeaningTolerance(t *testing.T) {
	for n, want := range map[int]int{3: 0, 4: 1, 6: 2, 8: 2, 14: 3, 21: 4} {
		if got := meaningTolerance(n); got != want {
			t.Errorf("meaningTolerance(%d) = %d, want %d", n, got, want)
		}
	}
}
