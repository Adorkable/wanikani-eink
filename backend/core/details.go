package core

import (
	"html"
	"strings"
)

// DetailsView is the answer sheet's content, one field per tab.
type DetailsView struct {
	Reading         *TabReading     `json:"reading,omitempty"`
	Meaning         TabMeaning      `json:"meaning"`
	Components      []ComponentView `json:"components,omitempty"`
	ComponentsLabel string          `json:"componentsLabel,omitempty"`
	Sentences       []Sentence      `json:"sentences,omitempty"`
	Stats           *StatsView      `json:"stats,omitempty"`
	CanEdit         bool            `json:"canEdit"`
}

type TabReading struct {
	Readings []string `json:"readings"`
	Mnemonic string   `json:"mnemonic"`
	Hint     string   `json:"hint"`
	Note     string   `json:"note"`
}

type TabMeaning struct {
	Meanings      []string `json:"meanings"`
	Synonyms      []string `json:"synonyms"`
	PartsOfSpeech []string `json:"partsOfSpeech"`
	Mnemonic      string   `json:"mnemonic"`
	Hint          string   `json:"hint"`
	Note          string   `json:"note"`
}

type ComponentView struct {
	Characters string `json:"characters"`
	Image      string `json:"image,omitempty"`
	Meaning    string `json:"meaning"`
	Reading    string `json:"reading,omitempty"`
}

type StatsView struct {
	Stage         string `json:"stage"`
	MeaningPct    int    `json:"meaningPct"` // -1 = no data
	ReadingPct    int    `json:"readingPct"`
	MeaningStreak int    `json:"meaningStreak"`
	ReadingStreak int    `json:"readingStreak"`
}

var markupReplacer = strings.NewReplacer(
	"&lt;radical&gt;", "<b>", "&lt;/radical&gt;", "</b>",
	"&lt;kanji&gt;", "<b>", "&lt;/kanji&gt;", "</b>",
	"&lt;vocabulary&gt;", "<b>", "&lt;/vocabulary&gt;", "</b>",
	"&lt;meaning&gt;", "<b>", "&lt;/meaning&gt;", "</b>",
	"&lt;reading&gt;", "<u>", "&lt;/reading&gt;", "</u>",
	"&lt;ja&gt;", "", "&lt;/ja&gt;", "",
	"\n", "<br>",
)

// styleMarkup turns WaniKani mnemonic markup into QML StyledText. Everything
// else is escaped, so stray < or & in the text show literally.
func styleMarkup(s string) string {
	return markupReplacer.Replace(escape(s))
}

// plainText escapes user text for StyledText.
func plainText(s string) string {
	return strings.ReplaceAll(escape(s), "\n", "<br>")
}

var entityFix = strings.NewReplacer("&#34;", "&quot;", "&#39;", "&apos;")

func escape(s string) string {
	// html.EscapeString uses numeric entities for quotes; older Qt StyledText
	// only knows the named ones and silently drops the rest.
	return entityFix.Replace(html.EscapeString(s))
}

var stageNames = []string{"", "Apprentice I", "Apprentice II", "Apprentice III", "Apprentice IV",
	"Guru I", "Guru II", "Master", "Enlightened", "Burned"}

func stageName(n int) string {
	if n < 0 || n >= len(stageNames) {
		return ""
	}
	return stageNames[n]
}

// pct is the percentage correct, or -1 when there are no answers yet.
func pct(correct, incorrect int) int {
	if correct+incorrect == 0 {
		return -1
	}
	return correct * 100 / (correct + incorrect)
}

func buildDetails(it *Item, set Settings, canEdit bool) *DetailsView {
	s := it.Subject
	d := &DetailsView{CanEdit: canEdit}
	if s.HasReading() {
		d.Reading = &TabReading{
			Readings: s.AcceptedReadings(),
			Mnemonic: styleMarkup(s.ReadingMnemonic),
			Hint:     styleMarkup(s.ReadingHint),
			Note:     plainText(s.ReadingNote),
		}
	}
	var meanings []string
	for _, m := range s.Meanings {
		if m.AcceptedAnswer {
			meanings = append(meanings, m.Meaning)
		}
	}
	d.Meaning = TabMeaning{
		Meanings:      meanings,
		Synonyms:      append([]string{}, s.Synonyms...),
		PartsOfSpeech: append([]string{}, s.PartsOfSpeech...),
		Mnemonic:      styleMarkup(s.MeaningMnemonic),
		Hint:          styleMarkup(s.MeaningHint),
		Note:          plainText(s.MeaningNote),
	}
	if set.TabKanji && len(s.Components) > 0 && (s.Object == "kanji" || s.Object == "vocabulary") {
		d.ComponentsLabel = "Kanji"
		if s.Object == "kanji" {
			d.ComponentsLabel = "Radicals"
		}
		for _, c := range s.Components {
			cv := ComponentView{Characters: c.Characters, Image: fileURL(c.ImagePath)}
			if ms := c.AcceptedMeanings(); len(ms) > 0 {
				cv.Meaning = ms[0]
			}
			if rs := c.AcceptedReadings(); len(rs) > 0 && c.Object == "kanji" {
				cv.Reading = rs[0]
			}
			d.Components = append(d.Components, cv)
		}
	}
	if set.TabSentences && len(s.Sentences) > 0 {
		d.Sentences = s.Sentences
	}
	if set.TabStats {
		st := &StatsView{Stage: stageName(it.SRSStage), MeaningPct: -1, ReadingPct: -1}
		if s.Stats != nil {
			st.MeaningPct = pct(s.Stats.MeaningCorrect, s.Stats.MeaningIncorrect)
			st.MeaningStreak = s.Stats.MeaningStreak
			if s.HasReading() {
				st.ReadingPct = pct(s.Stats.ReadingCorrect, s.Stats.ReadingIncorrect)
				st.ReadingStreak = s.Stats.ReadingStreak
			}
		}
		d.Stats = st
	}
	return d
}
