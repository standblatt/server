package domain

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// ClubKey is what club names are matched by: lower case with single spaces, so "SG  hilltown " is "sg hilltown".
func ClubKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

// looseKey is the club key with only letters and digits, so "S.G. Hilltown" and "SG Hilltown" meet.
func looseKey(key string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, key)
}

// clubWords returns the words of a club key in alphabetical order, only letters and digits, so "Pistol Club Hilltown"
// and "Hilltown Pistol Club" meet.
func clubWords(key string) []string {
	words := strings.FieldsFunc(key, func(r rune) bool { return unicode.IsSpace(r) || r == '-' || r == '/' })
	for i, w := range words {
		words[i] = looseKey(w)
	}
	slices.Sort(words)
	return slices.Compact(words)
}

// SimilarClubs returns the indexes of names that look like name without matching its key: the same letters and
// digits or the same words in another order, a few typos apart, one containing the other, or a shared word that
// few names have, usually the place. Best first, at most five.
func SimilarClubs(name string, names []string) []int {
	key := ClubKey(name)
	loose := looseKey(key)
	limit := 2
	if len([]rune(loose)) >= 12 {
		limit = 3
	}
	words := clubWords(key)
	nameWords := make([][]string, len(names))
	uses := map[string]int{}
	for i, n := range names {
		nameWords[i] = clubWords(ClubKey(n))
		for _, w := range nameWords[i] {
			uses[w]++
		}
	}
	// ponytail: rarity tells places from words like "Pistolenschützen", so a very short list suggests one club too many
	rareShared := func(w string) bool {
		return len([]rune(w)) >= 3 && uses[w] <= 3 && slices.Contains(words, w)
	}
	type hit struct{ i, score int }
	var hits []hit
	for i, n := range names {
		k := ClubKey(n)
		if k == key || loose == "" {
			continue
		}
		l := looseKey(k)
		short, long := l, loose
		if len(short) > len(long) {
			short, long = long, short
		}
		switch d := min(levenshtein(loose, l), levenshtein(strings.Join(words, ""), strings.Join(nameWords[i], ""))); {
		case d <= limit:
			hits = append(hits, hit{i, d})
		case len([]rune(short)) >= 4 && strings.Contains(long, short):
			hits = append(hits, hit{i, limit + 1})
		case slices.ContainsFunc(nameWords[i], rareShared):
			hits = append(hits, hit{i, limit + 2})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(a.score, b.score) })
	out := make([]int, 0, 5)
	for _, h := range hits[:min(len(hits), 5)] {
		out = append(out, h.i)
	}
	return out
}

// levenshtein counts the single-rune edits between a and b.
func levenshtein(a, b string) int {
	x, y := []rune(a), []rune(b)
	prev := make([]int, len(y)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(x); i++ {
		cur := make([]int, len(y)+1)
		cur[0] = i
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(y)]
}

// NormalizeLicense trims a licence number and pads a purely numeric one to six digits, as the SSV numbers are stored.
func NormalizeLicense(l string) string {
	l = strings.TrimSpace(l)
	if l == "" || len(l) >= 6 || strings.Trim(l, "0123456789") != "" {
		return l
	}
	return strings.Repeat("0", 6-len(l)) + l
}

// DigitsLicense is NormalizeLicense over only the digits of l, for licences typed by the public ("123 456").
func DigitsLicense(l string) string {
	return NormalizeLicense(strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, l))
}
