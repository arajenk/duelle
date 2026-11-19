// builds words/allowed.txt and words/answers.txt. run from repo root:
// go run ./tools/wordlist -min 3.0
package main

import (
	"flag"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	minScore := flag.Float64("min", 3.0, "min wordfreq zipf score for answers")
	flag.Parse()

	// blocked.txt is local only, so refuse to run without the slur filter
	blocked := readWordSet("tools/wordlist/blocked.txt")
	excluded := readWordSet("tools/wordlist/exclude.txt")
	freq := readFreq("tools/wordlist/freq.tsv")

	var allowed, answers []string
	for word, score := range freq {
		if len(word) != 5 || blocked[word] {
			continue
		}
		allowed = append(allowed, word)
		if score >= *minScore && !isSimplePlural(word, freq) && !excluded[word] {
			answers = append(answers, word)
		}
	}
	writeWords("words/allowed.txt", allowed)
	writeWords("words/answers.txt", answers)
	log.Printf("allowed %d, answers %d", len(allowed), len(answers))
}

// one trailing s on a real 4 letter word: books yes, glass and chaos no
func isSimplePlural(word string, freq map[string]float64) bool {
	if word[4] != 's' || word[3] == 's' {
		return false
	}
	_, baseIsWord := freq[word[:4]]
	return baseIsWord
}

// every word in a list file, lowercased, skipping # comment lines. a line can hold several words
func readWords(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var words []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		words = append(words, strings.Fields(strings.ToLower(line))...)
	}
	return words
}

func readWordSet(path string) map[string]bool {
	set := map[string]bool{}
	for _, word := range readWords(path) {
		set[word] = true
	}
	return set
}

// freq.tsv lines look like "crane<tab>4.21"
func readFreq(path string) map[string]float64 {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	freq := map[string]float64{}
	for line := range strings.SplitSeq(string(data), "\n") {
		if line == "" {
			continue
		}
		word, scoreText, ok := strings.Cut(line, "\t")
		if !ok {
			log.Fatalf("bad freq line: %q", line)
		}
		score, err := strconv.ParseFloat(scoreText, 64)
		if err != nil {
			log.Fatal(err)
		}
		freq[word] = score
	}
	return freq
}

func writeWords(path string, words []string) {
	slices.Sort(words)
	data := strings.Join(words, "\n") + "\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		log.Fatal(err)
	}
}
