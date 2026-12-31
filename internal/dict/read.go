package dict

import (
	"bufio"
	"os"
)

func readFile(path string, fn func(line string)) error {
	// #nosec G304 -- path is a dictionary source discovered in the -dicts directory.
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), ScanBuffer)
	for sc.Scan() {
		fn(sc.Text())
	}
	return sc.Err()
}

// sizeHint estimates how many entries a "word count" line list of the given
// file sizes holds, so the merge map can be allocated at its final capacity
// instead of growing while it is filled.
func sizeHint(files []string, bytesPerEntry int) int {
	var n int
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			n += int(st.Size()) / bytesPerEntry
		}
	}
	if n < 1024 {
		n = 1024
	}
	return n
}
