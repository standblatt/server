package domain

import (
	"strings"
	"testing"
)

func ptr(n int) *int { return &n }

func TestValidateResults(t *testing.T) {
	series := []Series{{Shots: 10, MaxPoints: 100}, {Shots: 5, MaxPoints: 50, TrackMouches: true}}
	ok := []SeriesResult{{Points: 100}, {Points: 47.5, Mouches: ptr(5)}}
	if errs := ValidateResults(series, ok); len(errs) != 0 {
		t.Fatalf("valid results rejected: %v", errs)
	}
	cases := map[string][]SeriesResult{
		"Enter all 2 series":              {{Points: 10}},
		"between 0 and 100":               {{Points: 100.5}, {Points: 1}},
		"Series 1 does not track":         {{Points: 1, Mouches: ptr(1)}, {Points: 1}},
		"mouches must be between 0 and 5": {{Points: 1}, {Points: 1, Mouches: ptr(6)}},
	}
	for want, results := range cases {
		if errs := ValidateResults(series, results); !strings.Contains(Join(errs, "|"), want) {
			t.Errorf("%s: got %v", want, errs)
		}
	}
}

func TestSingleShots(t *testing.T) {
	series := []Series{{Shots: 3, MaxPoints: 30, TrackShots: true}, {Shots: 2, MaxPoints: 20}}
	results := []SeriesResult{{Points: 1, Shots: []float64{10, 9.5, 8}}, {Points: 17}}
	NormalizeResults(results)
	if results[0].Points != 27.5 || results[1].Points != 17 {
		t.Fatalf("points from shots: %+v", results)
	}
	if errs := ValidateResults(series, results); len(errs) != 0 {
		t.Fatalf("valid shots rejected: %v", errs)
	}
	if errs := ValidateResults(series, []SeriesResult{{Points: 25}, {Points: 17}}); len(errs) != 0 {
		t.Fatalf("a series total without its shots is allowed: %v", errs)
	}
	cases := map[string][]SeriesResult{
		"Series 1: enter all 3 shots":           {{Shots: []float64{10, 10}}, {Points: 1}},
		"Series 2 does not record single shots": {{Points: 1}, {Shots: []float64{9, 9}}},
		"Series 1: a shot cannot be negative":   {{Shots: []float64{10, -1, 9}}, {Points: 1}},
	}
	for want, results := range cases {
		NormalizeResults(results)
		if errs := ValidateResults(series, results); !strings.Contains(Join(errs, "|"), want) {
			t.Errorf("%s: got %v", want, errs)
		}
	}
}

func TestTotalsAndCombination(t *testing.T) {
	results := []SeriesResult{{Points: 95}, {Points: 88.1, Mouches: ptr(2)}, {Points: 91.2}, {Points: 97, Mouches: ptr(1)}}
	if p, m := Totals(results); p != 371.3 || m != 3 {
		t.Fatalf("totals: %v %d", p, m)
	}
	got := CombinedResults(results, []int{4, 2})
	if len(got) != 2 || got[0].Points != 88.1 || got[1].Points != 97 {
		t.Fatalf("combined: %+v", got)
	}
}

func TestEligibleAwards(t *testing.T) {
	tiers := []Tier{
		{ID: 1, Position: 1, Name: "Badge", Kind: AwardNatural, Value: 0, Limits: []AwardLimit{{AgeCategory: Elite, Points: 80}}},
		{ID: 2, Position: 2, Name: "Wreath", Kind: AwardCard, Value: 25, Limits: []AwardLimit{{AgeCategory: Elite, Points: 90}, {AgeCategory: U21, Points: 85}}},
		{ID: 3, Position: 3, Name: "Gold", Kind: AwardCard, Value: 25, Limits: []AwardLimit{{AgeCategory: Elite, Points: 95}}},
		{ID: 4, Position: 4, Name: "Card 6", Kind: AwardCard, Value: 6, Limits: []AwardLimit{{AgeCategory: Senior, Points: 80}}},
		{ID: 5, Position: 5, Name: "Card 8", Kind: AwardCard, Value: 8, Limits: []AwardLimit{{AgeCategory: Senior, Points: 90}}},
	}
	names := func(ts []Tier) string {
		var s []string
		for _, t := range ts {
			s = append(s, t.Name)
		}
		return strings.Join(s, ",")
	}
	cases := []struct {
		cat   AgeCategory
		total float64
		want  string
	}{
		{Elite, 79.9, ""},
		{Elite, 80, "Badge"},
		{Elite, 96, "Wreath,Gold,Badge"},
		{U21, 86, "Wreath"},
		{Senior, 85, "Card 6"},
		{Senior, 100, "Card 8"},
		{Veteran, 100, ""},
	}
	for _, c := range cases {
		if got := names(EligibleAwards(tiers, c.cat, c.total)); got != c.want {
			t.Errorf("%s %.1f: got %q, want %q", c.cat, c.total, got, c.want)
		}
	}
}

func TestMultiplier(t *testing.T) {
	m := &Multiplier{Min: 1, Max: 6}
	cases := map[string]struct {
		m    *Multiplier
		v    *int
		want string
	}{
		"in range":     {m, ptr(6), ""},
		"missing":      {m, nil, "missing"},
		"too high":     {m, ptr(7), "between 1 and 6"},
		"too low":      {m, ptr(0), "between 1 and 6"},
		"none needed":  {nil, nil, ""},
		"none allowed": {nil, ptr(2), "no multiplier"},
	}
	for name, c := range cases {
		if got := Join(c.m.Check(c.v), "|"); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q", name, got)
		}
	}
	if Multiply(63, ptr(6)) != 378 || Multiply(47.5, nil) != 47.5 {
		t.Fatal("multiply")
	}
	d := ProgrammeDefinition{Name: "Luck", Series: []Series{{Shots: 1, MaxPoints: 100}}, Multiplier: m}
	if d.MaxPoints() != 600 || len(d.Validate()) != 0 {
		t.Fatalf("max %d, problems %v", d.MaxPoints(), d.Validate())
	}
	d.Multiplier = &Multiplier{Min: 3, Max: 2}
	if len(d.Validate()) == 0 {
		t.Fatal("max below min accepted")
	}
}

// TestNextAward checks which award a shooter has after a correction.
func TestNextAward(t *testing.T) {
	tier := func(id int64, kind AwardKind, value, points float64) Tier {
		return Tier{ID: id, Position: int(id), Kind: kind, Value: value, Limits: []AwardLimit{{AgeCategory: Elite, Points: points}}}
	}
	badge, card, bigCard, prize := tier(1, AwardNatural, 5, 140), tier(2, AwardCard, 12, 150), tier(3, AwardCard, 20, 170), tier(4, AwardCash, 30, 180)
	twin := tier(5, AwardCard, 20, 170)
	tiers := []Tier{badge, card, bigCard, prize, twin}
	cases := map[string]struct {
		prior     *Tier
		was, now  float64
		handedOut bool
		want      int64
	}{
		"first results":                            {nil, 0, 162, false, 2},
		"automatic, corrected upwards":             {&badge, 140, 162, false, 2},
		"automatic, corrected downwards":           {&card, 162, 140, false, 1},
		"chosen, corrected upwards":                {&badge, 162, 185, false, 1},
		"chosen, no longer reached":                {&card, 185, 145, false, 1},
		"chosen card, a better card replaces it":   {&card, 0, 185, false, 3},
		"chosen card, falls back to a lesser card": {&bigCard, 185, 155, false, 2},
		"chosen of two equal cards":                {&twin, 185, 190, false, 5},
		"handed out, corrected upwards":            {&badge, 140, 162, true, 1},
		"handed out, a better card replaces it":    {&card, 155, 185, true, 2},
		"handed out, no longer reached":            {&card, 162, 145, true, 1},
		"handed out without an award":              {nil, 100, 145, true, 1},
	}
	for name, c := range cases {
		got := NextAward(c.prior, EligibleAwards(tiers, Elite, c.was), EligibleAwards(tiers, Elite, c.now), c.handedOut, Elite, c.now)
		if got.ID != c.want {
			t.Errorf("%s: award %d, want %d", name, got.ID, c.want)
		}
	}
}
