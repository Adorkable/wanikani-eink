package core

// toHiragana maps katakana to hiragana, leaving everything else alone.
func toHiragana(s string) string {
	rs := []rune(s)
	for i, r := range rs {
		if r >= 0x30A1 && r <= 0x30F6 {
			rs[i] = r - 0x60
		}
	}
	return string(rs)
}

func isKana(r rune) bool {
	return (r >= 0x3041 && r <= 0x3096) || // hiragana
		(r >= 0x30A1 && r <= 0x30FA) || // katakana
		r == 0x30FC // ー
}

func isAllKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isKana(r) {
			return false
		}
	}
	return true
}

func containsKana(s string) bool {
	for _, r := range s {
		if isKana(r) {
			return true
		}
	}
	return false
}
