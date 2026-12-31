// Package dict loads the unigram and bigram word models stored in a
// dictionary directory (see the makedict / makebigrams commands).
//
// The package keeps the models compact and read-mostly: Words is a single
// map from a folded word to its count and log probability, Bigrams stores all
// pairs in one flat slice grouped by the left word. Both loaders merge all
// source files before filtering, so a word or pair spread over several files
// survives when its summed count does.
package dict

// ScanBuffer is the largest dictionary or input line read at once.
const ScanBuffer = 1 << 20
