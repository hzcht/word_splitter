package text

import "testing"

func FuzzFold(f *testing.F) {
	for _, seed := range []string{"Zürich", "naïve", "ABC123", "привет", "a-b", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Fold(s)
		if again := Fold(got); again != got {
			t.Fatalf("Fold is not idempotent for %q: %q -> %q", s, got, again)
		}
	})
}

func FuzzIsSplittable(f *testing.F) {
	for _, seed := range []string{"abc", "a1b2", "007", "a-b", "café", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !IsSplittable(s) {
			return
		}
		if s == "" {
			t.Fatal("empty string cannot be splittable")
		}
		for _, r := range s {
			if !IsSplitRune(r) {
				t.Fatalf("splittable string %q contains non-split rune %q", s, r)
			}
		}
	})
}
