package main

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// tests run from tools/wordlist, so paths are relative to that
func load(t *testing.T, path string) []string {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("missing %s: %v", path, err)
	}
	return readWords(path)
}

func set(words []string) map[string]bool {
	m := map[string]bool{}
	for _, w := range words {
		m[w] = true
	}
	return m
}

func TestListsAreFiveLowercaseLetters(t *testing.T) {
	re := regexp.MustCompile(`^[a-z]{5}$`)
	for _, path := range []string{"../../words/allowed.txt", "../../words/answers.txt"} {
		for _, w := range load(t, path) {
			if !re.MatchString(w) {
				t.Errorf("%s: bad word %q", path, w)
			}
		}
	}
}

func TestNoDuplicates(t *testing.T) {
	for _, path := range []string{"../../words/allowed.txt", "../../words/answers.txt"} {
		seen := map[string]bool{}
		for _, w := range load(t, path) {
			if seen[w] {
				t.Errorf("%s: duplicate %q", path, w)
			}
			seen[w] = true
		}
	}
}

func TestAnswersAreAllowed(t *testing.T) {
	allowed := set(load(t, "../../words/allowed.txt"))
	for _, w := range load(t, "../../words/answers.txt") {
		if !allowed[w] {
			t.Errorf("answer %q not in allowed", w)
		}
	}
}

func TestEnoughAnswers(t *testing.T) {
	if n := len(load(t, "../../words/answers.txt")); n < 1500 {
		t.Errorf("only %d answers, want at least 1500", n)
	}
}

func TestExcludedNotInAnswers(t *testing.T) {
	answers := set(load(t, "../../words/answers.txt"))
	for _, w := range load(t, "exclude.txt") {
		if answers[w] {
			t.Errorf("excluded %q is in answers", w)
		}
	}
}

func TestBlockedNotInEitherList(t *testing.T) {
	if _, err := os.Stat("blocked.txt"); err != nil {
		t.Skip("blocked.txt is local only, not here")
	}
	allowed := set(load(t, "../../words/allowed.txt"))
	answers := set(load(t, "../../words/answers.txt"))
	for _, w := range load(t, "blocked.txt") {
		if allowed[w] || answers[w] {
			t.Errorf("blocked word found in a list (not printing it)")
		}
	}
}

// break: dropping the base word check, the ss check, or the trailing s check
func TestIsSimplePlural(t *testing.T) {
	freq := map[string]float64{"book": 4.0, "boot": 4.0, "glas": 1.0}
	tests := []struct {
		word string
		want bool
	}{
		{"books", true},  // book is a word
		{"chaos", false}, // chao isn't a word
		{"glass", false}, // ends in ss, even though glas is in the map
		{"crane", false}, // no trailing s
		{"booth", false}, // boot is a word, but no trailing s
		{"boxes", false}, // boxe isn't a word, -es plurals stay
	}
	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			if got := isSimplePlural(tt.word, freq); got != tt.want {
				t.Errorf("isSimplePlural(%q) = %v, want %v", tt.word, got, tt.want)
			}
		})
	}
}

// break: generator writes an empty or truncated allowed list
func TestEnoughAllowed(t *testing.T) {
	if n := len(load(t, "../../words/allowed.txt")); n < 8000 {
		t.Errorf("only %d allowed words, want at least 8000", n)
	}
}

// break: a hand-typed capital in blocked.txt or exclude.txt silently never matches
func TestReadWordsLowercases(t *testing.T) {
	path := t.TempDir() + "/list.txt"
	if err := os.WriteFile(path, []byte("# comment\nCRANE Batch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readWords(path)
	want := []string{"crane", "batch"}
	if !slices.Equal(got, want) {
		t.Errorf("readWords = %q, want %q", got, want)
	}
}
