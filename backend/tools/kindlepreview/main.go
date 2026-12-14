// Command kindlepreview renders every Kindle screen to PNG, for checking
// layouts on a PC. Usage (from backend/):
//
//	go run ./tools/kindlepreview [-font ../app/fonts/NotoSansJP-Regular.otf] [-out ../build/kindle-preview]
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Adorkable/rmwani-kani/backend/core"
	"github.com/Adorkable/rmwani-kani/backend/kindle/ui"
)

func main() {
	fontPath := flag.String("font", "../app/fonts/NotoSansJP-Regular.otf", "font file")
	out := flag.String("out", "../build/kindle-preview", "output directory")
	flag.Parse()
	f, err := ui.LoadFont(*fontPath)
	if err != nil {
		log.Fatal(err)
	}
	os.MkdirAll(*out, 0o755)

	s := core.DefaultSettings()
	q := func(typ, chars, ask string) core.View {
		return core.View{Screen: "question", Ask: ask, Settings: s, Done: 12, Remaining: 31, Pending: 1,
			Item: &core.ItemView{Type: typ, Characters: chars}}
	}
	details := &core.DetailsView{
		Reading: &core.TabReading{Readings: []string{"にち", "じつ"},
			Mnemonic: "Imagine a <b>sun</b> shining on your <u>knee</u> (<u>にち</u>). It's so hot your knee starts to sweat, and you remember: the reading is にち.",
			Hint:     "Think of your knee getting a tan."},
		Meaning: core.TabMeaning{Meanings: []string{"Sun", "Day"}, Synonyms: []string{"daytime", "solar"},
			PartsOfSpeech: []string{"noun"},
			Mnemonic: "The kanji looks like a window with the <b>sun</b> shining through it. Every <b>day</b> the sun rises, " +
				"comes in through the window and lights up the room. When you see this kanji, picture that window and the " +
				"bright sun behind it. That's the sun, and that's a day. Keep picturing it until it sticks, and it will stick. " +
				"Now imagine waking up every morning to that same window. The light pours in, warm and golden, and you know " +
				"another <b>day</b> has started. The <b>sun</b> is the reason for the day; without it there would be no day at all. " +
				"So whenever this kanji shows up, think of the window, the sun, and the start of a brand new day.",
			Hint: "Day and sun go together: the sun makes the day.",
			Note: "Same as 曜日 in 日曜日"},
		Components: []core.ComponentView{{Characters: "日", Meaning: "Sun", Reading: "にち"}, {Characters: "口", Meaning: "Mouth"}},
		Sentences: []core.Sentence{
			{JA: "今日はいい天気ですね。", EN: "Nice weather today, isn't it?"},
			{JA: "日曜日に友達と映画を見に行きました。", EN: "On Sunday I went to see a movie with a friend."}},
		Stats:   &core.StatsView{Stage: "Guru II", MeaningPct: 92, ReadingPct: 80, MeaningStreak: 4, ReadingStreak: 2},
		CanEdit: true,
	}
	wrong := func(ask string, autoShow bool) core.View {
		ws := s
		ws.AutoShow = autoShow
		return core.View{Screen: "wrong", Ask: ask, Settings: ws, Done: 12, Remaining: 31,
			Item: &core.ItemView{Type: "Kanji", Characters: "日"}, Wrong: &core.WrongView{Given: "ひ"}, Details: details}
	}

	type scene struct {
		name  string
		views []core.View
		taps  []string
	}
	scenes := []scene{
		{"01-setup", []core.View{{Screen: "setup", Settings: s}}, nil},
		{"02-error", []core.View{{Screen: "error", Settings: s, Message: "WaniKani rejected the API token. Tap Change token below to enter a new one."}}, nil},
		{"03-home", []core.View{{Screen: "home", Settings: s, Available: 42, Pending: 2}}, nil},
		{"04-home-toast", []core.View{{Screen: "home", Settings: s, Available: 0, Toast: "Couldn't send 2 reviews; will retry."}}, nil},
		{"05-question-meaning", []core.View{q("Vocabulary", "今日", "meaning")}, []string{"key:t", "key:o", "key:d", "key:a", "key:y"}},
		{"06-question-vocab-reading", []core.View{q("Vocabulary", "学校", "reading")}, []string{"key:g", "key:a", "key:k", "key:k", "key:o"}},
		{"07-question-kanji-reading", []core.View{q("Kanji", "日", "reading")}, nil},
		{"08-question-radical-notice", []core.View{func() core.View {
			v := q("Radical", "", "meaning")
			v.Notice = "Close enough: Ground. We'd also accept Earth."
			v.Last = &core.LastAnswer{Characters: "日", Answer: "sun"}
			return v
		}()}, nil},
		{"09-correct", []core.View{func() core.View {
			v := q("Vocabulary", "一人", "reading")
			v.Screen, v.Given = "correct", "ひとり"
			return v
		}()}, nil},
		{"10-wrong-reading", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, nil},
		{"11-wrong-meaning", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:meaning"}},
		{"12-wrong-meaning-more", []core.View{q("Kanji", "日", "reading"), func() core.View {
			v := wrong("reading", true)
			d := *v.Details
			d.Meaning.Mnemonic = strings.Repeat(d.Meaning.Mnemonic+" ", 3)
			v.Details = &d
			return v
		}()}, []string{"tab:meaning", "more ›"}},
		{"13-wrong-hidden", []core.View{q("Kanji", "日", "reading"), wrong("reading", false)}, nil},
		{"14-wrong-components", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:components"}},
		{"15-wrong-sentences", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:sentences"}},
		{"16-wrong-stats", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:stats"}},
		{"17-done", []core.View{{Screen: "done", Settings: s, Summary: &core.SummaryView{Reviewed: 43, CorrectPct: 86,
			Missed: []core.MissedView{{Characters: "日", Meaning: "Sun", Reading: "にち"}, {Characters: "学校", Meaning: "School", Reading: "がっこう"},
				{Characters: "", Meaning: "Ground"}}}}}, nil},
		{"18-settings", []core.View{{Screen: "home", Settings: s, Version: "0.5.0"}}, []string{"Settings"}},
		{"19-token-page", []core.View{{Screen: "home", Settings: s}, {Screen: "home", Settings: s, TokenHint: "…3f9a",
			TokenPage: &core.TokenPageView{URLs: []string{"http://192.168.1.57:8735"}, Port: 8735, Code: "4821"}}},
			[]string{"Settings", "API token", "key:⇧", "key:a", "key:b"}},
		{"20-editor-note", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:meaning", "edit:meaning_note"}},
		{"21-editor-synonyms", []core.View{q("Kanji", "日", "reading"), wrong("reading", true)}, []string{"tab:meaning", "edit:synonyms", "key:s", "key:o"}},
		{"22-keyboard-symbols", []core.View{{Screen: "home", Settings: s}}, []string{"Settings", "API token", "key:?123"}},
	}
	for _, sc := range scenes {
		m := ui.NewModel(f, 758, 1024)
		for i, v := range sc.views {
			if i == len(sc.views)-1 && len(sc.taps) > 0 && v.TokenPage != nil {
				// The token page arrives after the screen opens: tap first.
				for _, t := range sc.taps {
					m.Render()
					if _, ok := m.TapLabel(t); !ok {
						log.Fatalf("%s: no target %q", sc.name, t)
					}
				}
				sc.taps = nil
			}
			m.SetView(v)
		}
		for _, t := range sc.taps {
			m.Render()
			if _, ok := m.TapLabel(t); !ok {
				log.Printf("%s: no target %q", sc.name, t)
			}
		}
		img := m.Render()
		p := filepath.Join(*out, sc.name+".png")
		w, err := os.Create(p)
		if err != nil {
			log.Fatal(err)
		}
		png.Encode(w, img)
		w.Close()
	}
	log.Printf("wrote %d screens to %s", len(scenes), *out)
}
