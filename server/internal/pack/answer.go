package pack

import (
	"strings"
	"unicode"
)

// alike makes letters the same that people mix up, also between Ukrainian and Russian.
var alike = strings.NewReplacer("киев", "киив", "ґ", "г", "і", "и", "ї", "и", "ы", "и", "й", "и", "є", "е", "ё", "е", "э", "е", "ь", "", "ъ", "", "’", "", "'", "", "ʼ", "", "`", "", "\u0301", "")

func plain(s string) []string {
	return strings.FieldsFunc(alike.Replace(strings.ToLower(s)), func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsDigit(c) })
}

// Right says whether what a player typed is one of the answers. Small typos are
// forgiven in words, never in numbers.
func Right(typed string, answers []string) bool {
	got := plain(typed)
	if len(got) == 0 || len(got) > 12 {
		return false
	}
	for _, a := range answers {
		want := plain(a)
		if len(want) > 0 && (close(strings.Join(got, ""), strings.Join(want, "")) || inside(got, want)) {
			return true
		}
	}
	return false
}

// inside finds a long enough answer among extra words: "це князь Володимир".
func inside(got, want []string) bool {
	if len([]rune(strings.Join(want, ""))) < 4 || len(got) > len(want)+2 {
		return false
	}
	for i := 0; i+len(want) <= len(got); i++ {
		all := true
		for j, w := range want {
			all = all && close(got[i+j], w)
		}
		if all && !contains(got, "не") {
			return true
		}
	}
	return false
}

func contains(list []string, word string) bool {
	for _, w := range list {
		if w == word {
			return true
		}
	}
	return false
}

func close(a, b string) bool {
	if a == b {
		return true
	}
	x, y := []rune(a), []rune(b)
	most := 0
	switch {
	case strings.ContainsFunc(b, unicode.IsDigit) || strings.ContainsFunc(a, unicode.IsDigit):
	case len(y) >= 9:
		most = 2
	case len(y) >= 5:
		most = 1
	}
	return most > 0 && distance(x, y) <= most
}

// distance counts letters to add, drop, change or swap.
func distance(a, b []rune) int {
	before, last := make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range last {
		last[j] = j
	}
	for i := 1; i <= len(a); i++ {
		now := make([]int, len(b)+1)
		now[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			now[j] = min(last[j]+1, now[j-1]+1, last[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				now[j] = min(now[j], before[j-2]+1)
			}
		}
		before, last = last, now
	}
	return last[len(b)]
}
