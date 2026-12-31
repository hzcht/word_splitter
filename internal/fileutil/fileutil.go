// Package fileutil holds the small file helpers shared by the command line
// tools: line scanning with a generous buffer and atomic replacement writes.
package fileutil

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
)

// ScanBuffer is the largest line accepted by ScanReader and ScanFile.
const ScanBuffer = 1 << 20

// ScanReader calls fn for every line of r. Lines longer than ScanBuffer make
// the scan fail instead of being silently truncated.
func ScanReader(r io.Reader, fn func(line string)) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), ScanBuffer)
	for sc.Scan() {
		fn(sc.Text())
	}
	return sc.Err()
}

// ScanFile opens path and calls fn for every line. The caller owns the
// callback and must not retain the line after returning.
func ScanFile(path string, fn func(line string)) error {
	// #nosec G304 -- path is an explicit CLI input or dictionary source chosen by the user.
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return ScanReader(f, fn)
}

// WriteAtomic writes path through a unique temporary file in the same
// directory and renames it into place only on success. A failed write never
// clobbers an existing file, and concurrent writers cannot collide on a fixed
// temporary name. Missing parent directories are created with 0750.
func WriteAtomic(path string, write func(w *bufio.Writer) error) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()

	w := bufio.NewWriterSize(f, 1<<20)
	if err = write(w); err != nil {
		return err
	}
	if err = w.Flush(); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
