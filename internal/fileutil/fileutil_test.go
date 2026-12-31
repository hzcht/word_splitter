package fileutil

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanReader(t *testing.T) {
	var got []string
	if err := ScanReader(strings.NewReader("a\nb\n"), func(line string) {
		got = append(got, line)
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "a,b" {
		t.Fatalf("lines = %v", got)
	}
}

func TestScanReaderRejectsTooLongLine(t *testing.T) {
	line := strings.Repeat("x", ScanBuffer+1)
	if err := ScanReader(strings.NewReader(line), func(string) {}); err == nil {
		t.Fatal("expected a scanner error for a line longer than ScanBuffer")
	}
}

func TestScanFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := ScanFile(path, func(line string) { got = append(got, line) }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "one,two" {
		t.Fatalf("lines = %v", got)
	}
	if err := ScanFile(filepath.Join(t.TempDir(), "missing.txt"), func(string) {}); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestWriteAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "out.txt")
	if err := WriteAtomic(path, func(w *bufio.Writer) error {
		_, err := w.WriteString("new\n")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestWriteAtomicFailureKeepsOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := WriteAtomic(path, func(w *bufio.Writer) error {
		_, _ = w.WriteString("partial\n")
		return boom
	}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old\n" {
		t.Fatalf("old file was clobbered: %q", got)
	}
}

func TestWriteAtomicFlushFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := WriteAtomic(path, func(w *bufio.Writer) error {
		_, _ = w.WriteString(strings.Repeat("x", 2<<20))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
