package dict

import "testing"

func FuzzParseWordCount(f *testing.F) {
	for _, seed := range []string{"the 12", "12 word", "word\t42", "1\t70533", "", "   "} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		word, count := ParseWordCount(s)
		if word == "" && count != 0 {
			t.Fatalf("empty word with count %d", count)
		}
		if count < 0 {
			t.Fatalf("negative count %d", count)
		}
	})
}

func FuzzParseBigram(f *testing.F) {
	for _, seed := range []string{"new york 10", "10 new york", "new york", "a b c d", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, _, count, ok := ParseBigram(s)
		if ok && count < 0 {
			t.Fatalf("accepted negative count %d", count)
		}
	})
}
