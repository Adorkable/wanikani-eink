// Package ui is the Kindle frontend: it turns core Views into a grayscale
// screen image with tap targets, and taps into core messages. It has no
// device access, so it runs (and is tested and previewed) on a PC.
package ui

import (
	"sort"
	"strings"
)

// Romaji -> hiragana for typing readings; a port of app/qml/romaji.js.
// The typed romaji is kept and converted in full on every keystroke.

var romajiBase = map[string]string{
	"a": "あ", "i": "い", "u": "う", "e": "え", "o": "お",
	"ka": "か", "ki": "き", "ku": "く", "ke": "け", "ko": "こ",
	"ga": "が", "gi": "ぎ", "gu": "ぐ", "ge": "げ", "go": "ご",
	"sa": "さ", "si": "し", "shi": "し", "su": "す", "se": "せ", "so": "そ",
	"za": "ざ", "zi": "じ", "ji": "じ", "zu": "ず", "ze": "ぜ", "zo": "ぞ",
	"ta": "た", "ti": "ち", "chi": "ち", "tu": "つ", "tsu": "つ", "te": "て", "to": "と",
	"da": "だ", "di": "ぢ", "du": "づ", "de": "で", "do": "ど",
	"na": "な", "ni": "に", "nu": "ぬ", "ne": "ね", "no": "の",
	"ha": "は", "hi": "ひ", "hu": "ふ", "fu": "ふ", "he": "へ", "ho": "ほ",
	"ba": "ば", "bi": "び", "bu": "ぶ", "be": "べ", "bo": "ぼ",
	"pa": "ぱ", "pi": "ぴ", "pu": "ぷ", "pe": "ぺ", "po": "ぽ",
	"ma": "ま", "mi": "み", "mu": "む", "me": "め", "mo": "も",
	"ya": "や", "yu": "ゆ", "yo": "よ",
	"ra": "ら", "ri": "り", "ru": "る", "re": "れ", "ro": "ろ",
	"la": "ら", "li": "り", "lu": "る", "le": "れ", "lo": "ろ",
	"wa": "わ", "wi": "うぃ", "we": "うぇ", "wo": "を",
	"va": "ゔぁ", "vi": "ゔぃ", "vu": "ゔ", "ve": "ゔぇ", "vo": "ゔぉ",
	"fa": "ふぁ", "fi": "ふぃ", "fe": "ふぇ", "fo": "ふぉ",
	"ja": "じゃ", "ju": "じゅ", "je": "じぇ", "jo": "じょ",
	"sha": "しゃ", "shu": "しゅ", "she": "しぇ", "sho": "しょ",
	"cha": "ちゃ", "chu": "ちゅ", "che": "ちぇ", "cho": "ちょ",
	"tsa": "つぁ", "tsi": "つぃ", "tse": "つぇ", "tso": "つぉ",
	"thi": "てぃ", "dhi": "でぃ", "twu": "とぅ", "dwu": "どぅ",
	"xa": "ぁ", "xi": "ぃ", "xu": "ぅ", "xe": "ぇ", "xo": "ぉ",
	"xya": "ゃ", "xyu": "ゅ", "xyo": "ょ", "lya": "ゃ", "lyu": "ゅ", "lyo": "ょ",
	"xtu": "っ", "xtsu": "っ", "ltu": "っ", "ltsu": "っ", "xwa": "ゎ", "lwa": "ゎ",
	"xka": "ゕ", "xke": "ゖ",
}

var romajiTable = func() map[string]string {
	t := map[string]string{"-": "ー"}
	for k, v := range romajiBase {
		t[k] = v
	}
	yoon := map[string]string{"k": "き", "g": "ぎ", "s": "し", "z": "じ", "t": "ち", "c": "ち", "d": "ぢ",
		"n": "に", "h": "ひ", "b": "び", "p": "ぴ", "m": "み", "r": "り", "l": "り", "j": "じ"}
	smallY := map[string]string{"a": "ゃ", "u": "ゅ", "o": "ょ", "i": "ぃ", "e": "ぇ"}
	for c, k := range yoon {
		for v, s := range smallY {
			if _, ok := t[c+"y"+v]; !ok {
				t[c+"y"+v] = k + s
			}
		}
	}
	return t
}()

// romajiReverse maps a single kana to the shortest romaji that converts
// back to it (ties broken alphabetically, so it is deterministic).
var romajiReverse = func() map[rune]string {
	r := map[rune]string{'ん': "n'", 'ー': "-"}
	keys := make([]string, 0, len(romajiTable))
	for k := range romajiTable {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := []rune(romajiTable[k])
		if len(v) != 1 || v[0] == 'ー' {
			continue
		}
		if cur, ok := r[v[0]]; !ok || len(k) < len(cur) {
			r[v[0]] = k
		}
	}
	return r
}()

func isVowel(c byte) bool  { return strings.IndexByte("aiueo", c) >= 0 }
func isLetter(c byte) bool { return c >= 'a' && c <= 'z' }

// ToKana converts romaji to hiragana. Unfinished syllables stay in latin
// letters; a trailing "n" becomes ん only when finalize is true.
func ToKana(input string, finalize bool) string {
	s := strings.ToLower(input)
	at := func(i int) (byte, bool) {
		if i < len(s) {
			return s[i], true
		}
		return 0, false
	}
	var out strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		next, hasNext := at(i + 1)
		if c == 'n' {
			switch {
			case hasNext && next == '\'':
				out.WriteString("ん")
				i += 2
				continue
			case hasNext && next == 'n':
				// "nn" + vowel/y: ん, and the second n starts the next syllable.
				if third, ok := at(i + 2); ok && (isVowel(third) || third == 'y') {
					i++
				} else {
					i += 2
				}
				out.WriteString("ん")
				continue
			case !hasNext:
				if finalize {
					out.WriteString("ん")
				} else {
					out.WriteString("n")
				}
				i++
				continue
			case isLetter(next) && !isVowel(next) && next != 'y':
				out.WriteString("ん")
				i++
				continue
			}
		}
		// Doubled consonant: っ
		if isLetter(c) && !isVowel(c) && hasNext && c == next {
			out.WriteString("っ")
			i++
			continue
		}
		// "tch" as in "matcha"
		if third, ok := at(i + 2); c == 't' && next == 'c' && ok && third == 'h' {
			out.WriteString("っ")
			i++
			continue
		}
		matched := false
		for n := 4; n >= 1; n-- {
			if i+n <= len(s) {
				if k, ok := romajiTable[s[i:i+n]]; ok {
					out.WriteString(k)
					i += n
					matched = true
					break
				}
			}
		}
		if !matched {
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

func dropLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}

// Backspace deletes the last displayed character (a whole kana when
// converting) and returns the new raw romaji.
func Backspace(raw string, convert bool) string {
	if !convert {
		return dropLastRune(raw)
	}
	target := dropLastRune(ToKana(raw, false))
	best := 0
	for p := len(raw); p >= 0; p-- {
		d := ToKana(raw[:p], false)
		if d == target {
			return raw[:p]
		}
		if best == 0 && strings.HasPrefix(target, d) {
			best = p
		}
	}
	// Keep the longest prefix that still matches, then spell the rest.
	shown := ToKana(raw[:best], false)
	out := raw[:best]
	for _, k := range strings.TrimPrefix(target, shown) {
		if r, ok := romajiReverse[k]; ok {
			out += r
		} else {
			out += string(k)
		}
	}
	return out
}
