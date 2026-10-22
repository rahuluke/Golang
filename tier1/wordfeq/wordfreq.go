package wordfreq

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
)

func CountWords(r io.Reader) (map[string]int, error) {
	freq := make(map[string]int)
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		for _, word := range strings.Fields(scanner.Text()) {
			freq[word]++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning input: %w", err)
	}
	return freq, nil
}
func TopN(freq map[string]int, n int) [][2]string {

	type pair struct {
		word string

		count int
	}
	pairs := make([]pair, 0, len(freq))
	for w, c := range freq {
		pairs = append(pairs, pair{w, c})
	}

	slices.SortFunc(pairs, func(a, b pair) int {
		if a.count != b.count {
			return b.count - a.count // descending count
		}
		return strings.Compare(a.word, b.word) // ascending word
	})

	if n > len(pairs) {
		n = len(pairs)
	}

	result := make([][2]string, n)
	for i := 0; i < n; i++ {
		result[i] = [2]string{pairs[i].word, fmt.Sprintf("%d", pairs[i].count)}
	}
	return result
}
