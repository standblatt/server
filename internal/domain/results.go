package domain

import (
	"math"
	"slices"
	"sort"
)

// SeriesResult is the score of one series. Mouches is nil for series that do not track them.
type SeriesResult struct {
	Points  float64   `json:"points" minimum:"0"`
	Mouches *int      `json:"mouches,omitempty" required:"false" minimum:"0"`
	Shots   []float64 `json:"shots,omitempty" required:"false" doc:"Every shot of the series, for series that track shots; the points become their sum"`
}

// NormalizeResults sets the points of every series that comes with its shots to their sum.
func NormalizeResults(results []SeriesResult) {
	for i, r := range results {
		if len(r.Shots) == 0 {
			continue
		}
		sum := 0.0
		for _, v := range r.Shots {
			sum += v
		}
		results[i].Points = Round2(sum)
	}
}

// ValidateResults checks one result per series against the series definitions.
func ValidateResults(series []Series, results []SeriesResult) []Problem {
	if len(results) != len(series) {
		return []Problem{Problemf("Enter all %d series", len(series))}
	}
	var errs []Problem
	for i, r := range results {
		s := series[i]
		if r.Points < 0 || r.Points > float64(s.MaxPoints) || math.IsNaN(r.Points) {
			errs = append(errs, Problemf("Series %d: points must be between 0 and %d", i+1, s.MaxPoints))
		}
		switch {
		case len(r.Shots) > 0 && !s.TrackShots:
			errs = append(errs, Problemf("Series %d does not record single shots", i+1))
		case len(r.Shots) > 0 && len(r.Shots) != s.Shots:
			errs = append(errs, Problemf("Series %d: enter all %d shots", i+1, s.Shots))
		case slices.ContainsFunc(r.Shots, func(v float64) bool { return v < 0 || math.IsNaN(v) }):
			errs = append(errs, Problemf("Series %d: a shot cannot be negative", i+1))
		}
		switch {
		case r.Mouches != nil && !s.TrackMouches:
			errs = append(errs, Problemf("Series %d does not track mouches", i+1))
		case r.Mouches != nil && (*r.Mouches < 0 || *r.Mouches > s.Shots):
			errs = append(errs, Problemf("Series %d: mouches must be between 0 and %d", i+1, s.Shots))
		}
	}
	return errs
}

// Totals sums points and mouches.
func Totals(results []SeriesResult) (points float64, mouches int) {
	for _, r := range results {
		points += r.Points
		if r.Mouches != nil {
			mouches += *r.Mouches
		}
	}
	return Round2(points), mouches
}

// Check returns a problem unless v is a factor in the range; a programme without a multiplier (nil) takes none.
func (m *Multiplier) Check(v *int) []Problem {
	switch {
	case m == nil && v != nil:
		return []Problem{Problemf("The programme has no multiplier")}
	case m != nil && v == nil:
		return []Problem{Problemf("The multiplier is missing")}
	case m != nil && (*v < m.Min || *v > m.Max):
		return []Problem{Problemf("The multiplier must be between %d and %d", m.Min, m.Max)}
	}
	return nil
}

// Multiply returns the total times the multiplier, or the total unchanged without one.
func Multiply(total float64, m *int) float64 {
	if m == nil {
		return total
	}
	return Round2(total * float64(*m))
}

// CombinedResults picks the given series (1-based) of a target programme's results for a combined programme,
// numbered from 1 in ascending order of the picked series.
func CombinedResults(target []SeriesResult, picked []int) []SeriesResult {
	sorted := append([]int(nil), picked...)
	sort.Ints(sorted)
	out := make([]SeriesResult, 0, len(sorted))
	for _, n := range sorted {
		if n >= 1 && n <= len(target) {
			out = append(out, target[n-1])
		}
	}
	return out
}

// Tier is an award tier of a stored programme.
type Tier struct {
	ID       int64        `json:"id"`
	Position int          `json:"position"`
	Name     string       `json:"name"`
	Kind     AwardKind    `json:"kind" enum:"natural,card,cash"`
	Value    float64      `json:"value"`
	Limits   []AwardLimit `json:"limits"`
}

// EligibleAwards returns the tiers a total reaches in an age category, most valuable first. A tier without
// a limit for the category is not available to it, and a tier of a kind whose more valuable tier is also
// reached is left out: nobody picks the CHF 6 wreath card when the CHF 8 one is reached.
func EligibleAwards(tiers []Tier, category AgeCategory, total float64) []Tier {
	var reached []Tier
	best := map[AwardKind]float64{}
	for _, t := range tiers {
		for _, l := range t.Limits {
			if l.AgeCategory == category && total+1e-9 >= l.Points {
				reached = append(reached, t)
				best[t.Kind] = max(best[t.Kind], t.Value)
				break
			}
		}
	}
	out := []Tier{}
	for _, t := range reached {
		if t.Value >= best[t.Kind] {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		return out[i].Position < out[j].Position
	})
	return out
}

// NextAward picks the award after results were saved again, from the tiers now reached (at least one). One that was
// handed out stays while the total reaches it. One that somebody chose, because it was not the most valuable of the
// tiers reached before, stays too, or the one of its kind that replaces it. Otherwise it is the most valuable.
func NextAward(prior *Tier, before, now []Tier, handedOut bool, category AgeCategory, total float64) Tier {
	if prior == nil {
		return now[0]
	}
	if handedOut && len(EligibleAwards([]Tier{*prior}, category, total)) > 0 {
		return *prior
	}
	if len(before) > 0 && before[0].ID == prior.ID {
		return now[0]
	}
	for _, t := range now {
		if t.ID == prior.ID {
			return t
		}
	}
	for _, t := range now {
		if t.Kind == prior.Kind {
			return t
		}
	}
	return now[0]
}
