package web

import (
	"slices"
	"strings"
)

// kioskRanks is how many lines of a ranking a kiosk display gets.
const kioskRanks = 50

// RankingView chooses the lines of rankings a page shows; the zero value means all of them.
type RankingView struct {
	Q      string `query:"q" maxLength:"100" doc:"Only lines whose first name, last name or club contain every word"`
	Limit  int    `query:"limit" minimum:"0" maximum:"1000" doc:"Lines per ranking, 0 for all"`
	Offset int    `query:"offset" minimum:"0" doc:"Lines to skip in each ranking; past the end, the last page is returned"`
}

// viewLines returns the lines of a view as a new slice and how many match its search; name returns the text searched.
func viewLines[T any](v RankingView, lines []T, name func(T) string) ([]T, int) {
	out := lines
	if words := strings.Fields(strings.ToLower(v.Q)); len(words) > 0 {
		out = []T{}
		for _, l := range lines {
			text := strings.ToLower(name(l))
			if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) }) {
				out = append(out, l)
			}
		}
	}
	matches := len(out)
	if v.Limit > 0 && matches > 0 {
		from := min(v.Offset, (matches-1)/v.Limit*v.Limit)
		out = out[from:min(matches, from+v.Limit)]
	}
	return append(make([]T, 0, len(out)), out...), matches
}

// programmes cuts programme rankings to the view.
func (v RankingView) programmes(list []ProgrammeRanking) []ProgrammeRanking {
	out := slices.Clone(list)
	for i := range out {
		out[i].Lines, out[i].Matches = viewLines(v, out[i].Lines, func(l RankingLine) string { return l.Firstname + " " + l.Lastname + " " + l.Club })
	}
	return out
}

// classifications cuts classification rankings to the view; the unranked shooters follow the ranked ones.
func (v RankingView) classifications(list []ClassificationRanking) []ClassificationRanking {
	out := slices.Clone(list)
	for i := range out {
		out[i].Classes = slices.Clone(out[i].Classes)
		for j := range out[i].Classes {
			c := &out[i].Classes[j]
			var lines []ClassificationLine
			lines, c.Matches = viewLines(v, slices.Concat(c.Lines, c.Unranked), func(l ClassificationLine) string { return l.Firstname + " " + l.Lastname + " " + l.Club })
			c.Lines, c.Unranked = []ClassificationLine{}, []ClassificationLine{}
			for _, l := range lines {
				if l.Rank > 0 {
					c.Lines = append(c.Lines, l)
				} else {
					c.Unranked = append(c.Unranked, l)
				}
			}
		}
	}
	return out
}
