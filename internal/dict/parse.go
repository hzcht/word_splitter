package dict

import "strings"

func ParseWordCount(line string) (string, int) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", 0
	}
	if len(fields) > 1 {
		if _, ok := atoiField(fields[0]); ok {
			if _, ok := atoiField(fields[1]); !ok {
				return fields[1], atoiFieldMust(fields[0])
			}
		}
	}
	word := fields[0]
	count := 1
	for i := len(fields) - 1; i > 0; i-- {
		if n, ok := atoiField(fields[i]); ok {
			count = n
			break
		}
	}
	return word, count
}

// atoiFieldMust parses a decimal integer that is known to be parseable.
func atoiFieldMust(s string) int {
	n, _ := atoiField(s)
	return n
}

// ParseBigram accepts "w1 w2 count", "count w1 w2" and "w1 w2".
func ParseBigram(line string) (string, string, int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 2 || len(fields) > 3 {
		return "", "", 0, false
	}
	if len(fields) == 2 {
		return fields[0], fields[1], 1, true
	}
	if n, ok := atoiField(fields[0]); ok {
		return fields[1], fields[2], n, true
	}
	if n, ok := atoiField(fields[2]); ok {
		return fields[0], fields[1], n, true
	}
	return "", "", 0, false
}

// atoiField parses a non-negative decimal integer. It is a hand-rolled
// replacement for strconv.Atoi: dictionary counts are never negative and
// always fit in an int, and avoiding strconv keeps the parser allocation-free
// (strconv.Atoi allocates an error value for every non-numeric field).
func atoiField(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	const maxInt = int(^uint(0) >> 1)
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int(c - '0')
		if n > (maxInt-d)/10 {
			// Overflowed an int; treat as not-a-count.
			return 0, false
		}
		n = n*10 + d
	}
	return n, true
}

// readFile scans path line by line and calls fn for every line, tolerating
