package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/modules"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

var rankingLink = regexp.MustCompile(`/r/([\w-]{22})\)`)

// TestPublicRanking follows the link of a result sheet through the life of an event: off, open, closed, published.
func TestPublicRanking(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	f := e.registrationFixture("Public")
	e.user("boss", f.tenant, store.RoleAdmin)
	e.user("helper", f.tenant, store.RoleStaff)
	boss, staff, anon := e.login("boss"), e.login("helper"), e.client()
	base := fmt.Sprintf("/api/tenants/%d/events/%d", f.tenant, f.event)
	settings := base + "/public-ranking"

	def := func(name string, public bool) domain.ProgrammeDefinition {
		return domain.ProgrammeDefinition{Name: name, ShowOnRankings: !public, HideOnPublicRanking: !public, Attempts: 2, Series: []domain.Series{{Shots: 10, MaxPoints: 100}},
			Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}, {AgeCategory: domain.U21, Price: 10}}, Awards: []domain.AwardTier{}}
	}
	open, err := e.st.CreateProgramme(ctx, f.tenant, f.event, def("Open", true))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{f.main, f.section, f.junior} {
		p, _ := e.st.GetProgramme(ctx, f.tenant, id)
		p.HideOnPublicRanking = true
		if err := e.st.UpdateProgramme(ctx, f.tenant, id, p.ProgrammeDefinition); err != nil {
			t.Fatal(err)
		}
	}
	hidden, _ := e.st.CreateProgramme(ctx, f.tenant, f.event, def("Hidden", false))
	if _, err := e.st.CreateClassification(ctx, f.tenant, f.event, domain.ClassificationDefinition{Name: "Champion", ShowOnKiosk: true, TieBreak: domain.SSVTieBreak,
		Parts: []domain.ClassificationPart{{ProgrammeID: open, Count: 1}}, Classes: []domain.ClassificationClass{}}); err != nil {
		t.Fatal(err)
	}
	shoot := func(shooter, programme int64, points float64) store.Registration {
		t.Helper()
		code, b := e.do(staff, "POST", base+"/registrations", web.RegistrationInput{ShooterID: shooter, Programmes: []domain.ProgrammeChoice{{ProgrammeID: programme}}})
		expect(t, "register", code, 201, b)
		var reg store.Registration
		json.Unmarshal(b, &reg)
		code, b = e.do(staff, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/results", f.tenant, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": points}}})
		expect(t, "results", code, 200, b)
		return reg
	}
	first := shoot(f.shooter, open, 95)
	second := shoot(f.shooter, open, 80)
	shoot(f.youth, open, 90)
	shoot(f.youth, hidden, 90)

	sheet := func(reg int64) string {
		t.Helper()
		code, b := e.do(staff, "GET", fmt.Sprintf("/api/tenants/%d/registrations/%d/documents/result_sheet", f.tenant, reg), nil)
		expect(t, "result sheet", code, 200, nil)
		if m := rankingLink.FindSubmatch(b); m != nil {
			return string(m[1])
		}
		return ""
	}
	if link := sheet(second.ID); link != "" {
		t.Fatalf("link on the sheet while the module is off: %s", link)
	}
	ev, _ := e.st.GetEvent(ctx, f.tenant, f.event)
	setModule := func(on bool) {
		t.Helper()
		keys := slices.DeleteFunc(slices.Clone(ev.Modules), func(k string) bool { return k == modules.PublicRanking })
		if on {
			keys = append(keys, modules.PublicRanking)
		}
		code, b := e.do(boss, "PUT", base, store.EventInput{RangeIDs: []int64{ev.Ranges[0].ID}, Name: ev.Name, StartsOn: ev.StartsOn, Timezone: ev.Timezone, Locale: "en", Modules: keys})
		if code >= 300 {
			t.Fatalf("set modules: %d %s", code, b)
		}
	}
	setModule(true)
	link := sheet(second.ID)
	if link == "" || sheet(second.ID) != link || sheet(first.ID) == link {
		t.Fatalf("one lasting link per registration, got %q", link)
	}

	get := func(want int) (r web.PublicRanking) {
		t.Helper()
		code, b := e.do(anon, "GET", "/api/public-ranking/"+link, nil)
		expect(t, "public ranking", code, want, b)
		if strings.Contains(string(b), "1990") || strings.Contains(string(b), "2007") {
			t.Fatalf("birth year in the public ranking: %s", b)
		}
		if strings.Contains(string(b), "100001") || strings.Contains(string(b), "icense") {
			t.Fatalf("license number in the public ranking: %s", b)
		}
		json.Unmarshal(b, &r)
		return r
	}
	r := get(200)
	if r.Final || r.URL != "" || len(r.Rankings) != 1 || r.Rankings[0].Title != "Open" || len(r.Rankings[0].Lines) != 2 {
		t.Fatalf("open event: %+v", r)
	}
	if r.Firstname != "Anna" || r.Lastname != "Adult" || r.AgeCategory != domain.Elite {
		t.Fatalf("whose sheet it is: %+v", r)
	}
	if top := r.Rankings[0].Lines[0]; top.EntryID != first.Entries[0].ID || !slices.Contains(r.EntryIDs, top.EntryID) || slices.Contains(r.EntryIDs, r.Rankings[0].Lines[1].EntryID) {
		t.Fatalf("the counting attempt of the other registration is the shooter's: %+v", r)
	}
	if len(r.Classifications) != 1 || r.Classifications[0].Classes[0].Lines[0].ShooterID != r.ShooterID {
		t.Fatalf("classification: %+v", r.Classifications)
	}
	code, b := e.do(anon, "GET", "/api/public-ranking/nope", nil)
	expect(t, "unknown code", code, 404, b)

	if err := e.st.SetEventArchived(ctx, f.tenant, f.event, true); err != nil {
		t.Fatal(err)
	}
	if !get(200).Final || sheet(first.ID) == "" {
		t.Fatal("a closed event has final ranks and prints links")
	}
	for _, bad := range []string{"javascript:alert(1)", "www.example.org", "https://"} {
		code, b = e.do(boss, "PUT", settings, web.PublicRankingSettings{URL: bad})
		expect(t, "address "+bad, code, 422, b)
	}
	code, b = e.do(boss, "PUT", settings, web.PublicRankingSettings{URL: "https://club.example.org/ranking.pdf"})
	expect(t, "address on a closed event", code, 204, b)
	code, b = e.do(boss, "GET", settings, nil)
	expect(t, "read the address", code, 200, b)
	if get(200).URL != "https://club.example.org/ranking.pdf" || !strings.Contains(string(b), "ranking.pdf") {
		t.Fatalf("address: %s", b)
	}
	code, b = e.do(boss, "PUT", settings, web.PublicRankingSettings{})
	expect(t, "clear the address", code, 204, b)

	e.st.SetEventArchived(ctx, f.tenant, f.event, false)
	setModule(false)
	get(404)
	setModule(true)
	get(200)
}
