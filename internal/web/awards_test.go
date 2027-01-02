package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

func TestAwardsHandout(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	c := e.login("boss")
	ev := e.event(tid, "Match")
	main, err := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{
		Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}},
		Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}},
		Awards: []domain.AwardTier{{Name: "Payout 20", Kind: domain.AwardCash, Value: 20, Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: 90}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "Anna", Lastname: "Winner", Birthday: "1990-01-01"}, nil)
	code, b := e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/events/%d/registrations", tid, ev), web.RegistrationInput{ShooterID: id, Programmes: []domain.ProgrammeChoice{{ProgrammeID: main}}})
	expect(t, "register", code, 201, b)
	var reg store.Registration
	json.Unmarshal(b, &reg)
	code, b = e.do(c, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/results", tid, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": 95}}})
	expect(t, "results", code, 200, b)
	var sheet web.ResultSheet
	json.Unmarshal(b, &sheet)
	if sheet.Entries[0].Award == nil || sheet.Entries[0].Award.Kind != domain.AwardCash {
		t.Fatalf("cash award not given: %s", b)
	}

	report := fmt.Sprintf("/api/tenants/%d/events/%d/reports/awards_open?format=csv", tid, ev)
	code, b = e.do(c, "GET", report, nil)
	expect(t, "open report", code, 200, b)
	if !strings.Contains(string(b), "Winner") || !strings.Contains(string(b), "20.00") {
		t.Fatalf("open report misses the payout: %s", b)
	}
	code, b = e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/registrations/%d/awards-issued", tid, reg.ID), nil)
	expect(t, "hand out", code, 204, b)
	code, b = e.do(c, "GET", fmt.Sprintf("/api/tenants/%d/registrations/%d", tid, reg.ID), nil)
	expect(t, "get", code, 200, b)
	json.Unmarshal(b, &reg)
	if reg.AwardsIssuedAt == nil {
		t.Fatalf("handout not recorded: %s", b)
	}
	code, b = e.do(c, "GET", report, nil)
	expect(t, "open report after", code, 200, b)
	if strings.Contains(string(b), "Winner") {
		t.Fatalf("handed-out award still listed: %s", b)
	}
	code, b = e.do(c, "DELETE", fmt.Sprintf("/api/tenants/%d/registrations/%d/awards-issued", tid, reg.ID), nil)
	expect(t, "take back", code, 204, b)
	code, b = e.do(c, "GET", fmt.Sprintf("/api/tenants/%d/registrations/%d", tid, reg.ID), nil)
	expect(t, "get", code, 200, b)
	var after store.Registration
	json.Unmarshal(b, &after)
	if after.AwardsIssuedAt != nil {
		t.Fatalf("handout still recorded: %s", b)
	}
	code, b = e.do(c, "GET", fmt.Sprintf("/api/tenants/%d/events/%d/reports/awards?format=csv", tid, ev), nil)
	expect(t, "awards report", code, 200, b)
	if !strings.Contains(string(b), "Cash prize") {
		t.Fatalf("awards report without the cash kind: %s", b)
	}
}

// TestAwardsMoney checks the amounts the desk pays out and the values printed on a wreath card: only cash prizes count
// as cash, handed-out awards are gone, and the awards report is sorted by kind and name.
func TestAwardsMoney(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("helper", tid, store.RoleStaff)
	c := e.login("helper")
	ev := e.event(tid, "Match")
	shoot := func(lastname, award string, kind domain.AwardKind, value, points float64) store.Registration {
		t.Helper()
		p, err := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{Name: "For " + lastname, Series: []domain.Series{{Shots: 10, MaxPoints: 100, TrackMouches: true}},
			Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}},
			Awards: []domain.AwardTier{{Name: award, Kind: kind, Value: value, Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: 50}}}}})
		if err != nil {
			t.Fatal(err)
		}
		id, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "X", Lastname: lastname, Birthday: "1990-01-01"}, nil)
		code, b := e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/events/%d/registrations", tid, ev), web.RegistrationInput{ShooterID: id, Programmes: []domain.ProgrammeChoice{{ProgrammeID: p}}})
		expect(t, "register", code, 201, b)
		var reg store.Registration
		json.Unmarshal(b, &reg)
		if points > 0 {
			code, b = e.do(c, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/results", tid, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": points, "mouches": 2}}})
			expect(t, "results", code, 200, b)
		}
		return reg
	}
	report := func(name string) []string {
		t.Helper()
		code, b := e.do(c, "GET", fmt.Sprintf("/api/tenants/%d/events/%d/reports/%s?format=csv", tid, ev, name), nil)
		expect(t, name, code, 200, b)
		return strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")
	}
	contains := func(lines []string, want string) {
		t.Helper()
		if !slices.Contains(lines, want) {
			t.Errorf("no line %q in\n%s", want, strings.Join(lines, "\n"))
		}
	}

	shoot("Cash20", "Payout", domain.AwardCash, 20, 95)
	paid := shoot("Cash12", "Payout", domain.AwardCash, 12.5, 90)
	shoot("Ham", "Ham", domain.AwardNatural, 30, 80)
	shoot("Zed", "Wreath", domain.AwardCard, 15, 70)
	shoot("Bear", "Badge", domain.AwardCard, 8, 60)
	pending := shoot("Nobody", "Payout", domain.AwardCash, 99, 0)

	open := report("awards_open")
	contains(open, "Shooters with awards to collect;5")
	contains(open, "Cash to pay out;CHF 32.50")
	contains(open, "Total;;;;;5;CHF 85.50")
	code, b := e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/registrations/%d/awards-issued", tid, paid.ID), nil)
	expect(t, "hand out", code, 204, b)
	open = report("awards_open")
	contains(open, "Shooters with awards to collect;4")
	contains(open, "Cash to pay out;CHF 20.00")
	contains(open, "Total;;;;;4;CHF 73.00")

	var order []string
	for _, l := range report("awards") {
		if name, _, ok := strings.Cut(l, ";X;"); ok {
			order = append(order, name)
		}
	}
	if got := strings.Join(order, " "); got != "Bear Zed Cash20 Cash12 Ham" && got != "Bear Zed Cash12 Cash20 Ham" {
		t.Errorf("awards by kind and name: %s", got)
	}

	s := &web.Server{Store: e.st}
	v, err := s.EntryFormValuesForTest(ctx, tid, paid.Entries[0].ID)
	if err != nil || v["total"] != "90" || v["mouches"] != "2" || v["s1"] != "90" || v["award"] != "Payout" {
		t.Errorf("values on the form: %v %v", v, err)
	}
	if v, err = s.EntryFormValuesForTest(ctx, tid, pending.Entries[0].ID); err != nil || v["total"] != "" || v["mouches"] != "" {
		t.Errorf("a form without results shows a total: %v %v", v, err)
	}
}

// TestSwissDateSpan checks the dates of an event on documents.
func TestSwissDateSpan(t *testing.T) {
	t.Parallel()
	for want, days := range map[string][]string{
		"":                      nil,
		"08.01.2027":            {"2027-01-08"},
		"20.12.2026–10.01.2027": {"2026-12-20", "2027-01-02", "2027-01-10"},
	} {
		if got := web.SwissDateSpanForTest(days); got != want {
			t.Errorf("%v: %q, want %q", days, got, want)
		}
	}
}

// TestAwardAfterCorrection checks the award after results are corrected: an automatic one follows the total, a chosen
// or handed-out one stays, also on another attempt whose total changes with the multiplier.
func TestAwardAfterCorrection(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("helper", tid, store.RoleStaff)
	c := e.login("helper")
	ev := e.event(tid, "Match")
	award := func(name string, kind domain.AwardKind, value, points float64) domain.AwardTier {
		return domain.AwardTier{Name: name, Kind: kind, Value: value, Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: points}}}
	}
	def := domain.ProgrammeDefinition{Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}},
		Awards: []domain.AwardTier{award("Badge", domain.AwardNatural, 5, 40), award("Card", domain.AwardCard, 12, 60)}}
	main, err := e.st.CreateProgramme(ctx, tid, ev, def)
	if err != nil {
		t.Fatal(err)
	}
	def.Name, def.Attempts, def.Multiplier = "Luck", 2, &domain.Multiplier{Min: 1, Max: 2}
	luck, err := e.st.CreateProgramme(ctx, tid, ev, def)
	if err != nil {
		t.Fatal(err)
	}
	register := func(shooter, programme int64) store.Registration {
		t.Helper()
		code, b := e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/events/%d/registrations", tid, ev), web.RegistrationInput{ShooterID: shooter, Programmes: []domain.ProgrammeChoice{{ProgrammeID: programme}}})
		expect(t, "register", code, 201, b)
		var reg store.Registration
		json.Unmarshal(b, &reg)
		return reg
	}
	awardOf := func(reg store.Registration) domain.Tier {
		t.Helper()
		code, b := e.do(c, "GET", fmt.Sprintf("/api/tenants/%d/registrations/%d/results", tid, reg.ID), nil)
		expect(t, "results", code, 200, b)
		var sheet web.ResultSheet
		json.Unmarshal(b, &sheet)
		if sheet.Entries[0].Award == nil {
			return domain.Tier{Name: "none"}
		}
		return *sheet.Entries[0].Award
	}
	save := func(reg store.Registration, points int, multiplier *int, want string) {
		t.Helper()
		body := map[string]any{"series": []map[string]any{{"points": points}}}
		if multiplier != nil {
			body["multiplier"] = *multiplier
		}
		code, b := e.do(c, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/results", tid, reg.Entries[0].ID), body)
		expect(t, "save results", code, 200, b)
		if got := awardOf(reg).Name; got != want {
			t.Errorf("%d points: award %q, want %q", points, got, want)
		}
	}
	choose := func(reg store.Registration, name string) {
		t.Helper()
		p, err := e.st.GetProgramme(ctx, tid, reg.Entries[0].ProgrammeID)
		if err != nil {
			t.Fatal(err)
		}
		tiers, err := e.st.ProgrammeTiers(ctx, tid, []int64{p.ID})
		if err != nil {
			t.Fatal(err)
		}
		for _, tier := range tiers[p.ID] {
			if tier.Name == name {
				code, b := e.do(c, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/award", tid, reg.Entries[0].ID), map[string]any{"tierId": tier.ID})
				expect(t, "choose", code, 200, b)
			}
		}
	}
	handOut := func(reg store.Registration) {
		t.Helper()
		code, b := e.do(c, "POST", fmt.Sprintf("/api/tenants/%d/registrations/%d/awards-issued", tid, reg.ID), nil)
		expect(t, "hand out", code, 204, b)
	}
	shooter := func(name string) int64 {
		id, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "X", Lastname: name, Birthday: "1990-01-01"}, nil)
		return id
	}

	automatic := register(shooter("Automatic"), main)
	save(automatic, 40, nil, "Badge")
	save(automatic, 62, nil, "Card")
	choose(automatic, "Badge")
	save(automatic, 70, nil, "Badge")
	save(automatic, 30, nil, "none")

	collected := register(shooter("Collected"), main)
	save(collected, 40, nil, "Badge")
	handOut(collected)
	save(collected, 62, nil, "Badge")

	one, two := 1, 2
	for _, handedOut := range []bool{false, true} {
		id := shooter(fmt.Sprintf("Luck %v", handedOut))
		first := register(id, luck)
		save(first, 45, &one, "Badge")
		if handedOut {
			handOut(first)
		}
		second := register(id, luck)
		save(second, 50, &two, "Card")
		want := map[bool]string{false: "Card", true: "Badge"}[handedOut]
		if got := awardOf(first).Name; got != want {
			t.Errorf("first attempt after the multiplier changed (handed out: %v): %q, want %q", handedOut, got, want)
		}
	}
}
