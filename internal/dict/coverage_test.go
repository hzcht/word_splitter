package dict

import (
	"path/filepath"
	"testing"
)

func TestWordsAccessors(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "alpha 2\nbeta 5\n")
	w, err := LoadWords(dir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if w.Len() != 2 || w.MaxLen() != 5 || w.Total() != 7 {
		t.Errorf("Len=%d MaxLen=%d Total=%d", w.Len(), w.MaxLen(), w.Total())
	}
	if lp, ok := w.LogProb("alpha"); !ok || lp >= 0 {
		t.Errorf("LogProb(alpha) = %v, %v", lp, ok)
	}
	if _, ok := w.LogProb("missing"); ok {
		t.Error("LogProb(missing) should not be found")
	}
}

func TestBigramsAccessors(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "b.bigrams"), "new\tyork\t150\n")
	b, err := LoadBigrams(dir, 1, 40)
	if err != nil {
		t.Fatal(err)
	}
	if b == nil || b.Len() != 1 {
		t.Fatalf("bigrams = %v", b)
	}
	uni := func(string) float64 { return 0.5 }
	if got, want := b.Cond("new", "york", uni), b.CondLegacy("new", "york", uni); got != want {
		t.Errorf("seen pair: Cond=%v CondLegacy=%v, want equal", got, want)
	}
}

func TestCacheInvalidPayloads(t *testing.T) {
	if _, ok := payload(nil); ok {
		t.Error("nil payload must be rejected")
	}
	if _, ok := payload([]byte{1, 2, 3, 4}); ok {
		t.Error("bad CRC payload must be rejected")
	}
	if _, ok := readWordsCache([]byte("bad"), 1, 1, nil); ok {
		t.Error("bad words cache must be rejected")
	}
	if _, ok := readBigramsCache([]byte("bad"), 1, 1, nil); ok {
		t.Error("bad bigrams cache must be rejected")
	}
	buf := bigramsCache(nil, 1, 1, nil)
	body, ok := payload(buf.Bytes())
	if !ok {
		t.Fatal("fresh cache payload has a bad CRC")
	}
	if b, ok := readBigramsCache(body, 1, 1, nil); !ok || b != nil {
		t.Errorf("zero-group cache = (%v, %v), want (nil, true)", b, ok)
	}
	r := &cacheReader{ok: true}
	if r.need(-1) || r.need(1) {
		t.Error("need must reject negative or out-of-range reads")
	}
	if r.str() != "" {
		t.Error("str on a failed reader must return empty")
	}
}
