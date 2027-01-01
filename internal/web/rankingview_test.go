package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// TestRankingPages pages and searches a ranking and the completed registrations.
func TestRankingPages(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	boss := e.login("boss")
	ev := e.event(tid, "Big")
	main, err := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{
		Name: "Main", ShowOnRankings: true, Series: []domain.Series{{Shots: 10, MaxPoints: 100}},
		Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}}, Awards: []domain.AwardTier{},
	})
	if err != nil {
		t.Fatal(err)
	}
	club, err := e.st.CreateClub(ctx, tid, store.ClubInput{Name: "SG Muster"})
	if err != nil {
		t.Fatal(err)
	}
	clubID := club.ID
	base := fmt.Sprintf("/api/tenants/%d", tid)
	event := fmt.Sprintf("%s/events/%d", base, ev)
	var shooters []int64
	for i := range 5 {
		id, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "Pat", Lastname: fmt.Sprintf("Nr%d", i+1), Birthday: "1990-01-01"}, []int64{clubID})
		code, b := e.do(boss, "POST", event+"/registrations", web.RegistrationInput{ShooterID: id, ClubID: &clubID, Programmes: []domain.ProgrammeChoice{{ProgrammeID: main}}})
		expect(t, "register", code, 201, b)
		var reg store.Registration
		json.Unmarshal(b, &reg)
		shooters = append(shooters, id)
		code, b = e.do(boss, "PUT", fmt.Sprintf("%s/entries/%d/results", base, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": 95 - i}}})
		expect(t, "results", code, 200, b)
	}
	ranking := func(query string) web.ProgrammeRanking {
		t.Helper()
		code, b := e.do(boss, "GET", event+"/rankings"+query, nil)
		expect(t, "rankings "+query, code, 200, b)
		var list []web.ProgrammeRanking
		json.Unmarshal(b, &list)
		if len(list) != 1 {
			t.Fatalf("rankings %s: %s", query, b)
		}
		return list[0]
	}
	for query, want := range map[string]string{
		"":                   "5 5 [1 2 3 4 5]",
		"?limit=2":           "5 5 [1 2]",
		"?limit=2&offset=2":  "5 5 [3 4]",
		"?limit=2&offset=40": "5 5 [5]",
		"?q=NR4+pat&limit=2": "5 1 [4]",
		"?q=muster&limit=3":  "5 5 [1 2 3]",
		"?q=nobody&limit=2":  "5 0 []",
		"?programme=" + strconv.FormatInt(main, 10): "5 5 [1 2 3 4 5]",
	} {
		r := ranking(query)
		ranks := []int{}
		for _, l := range r.Lines {
			ranks = append(ranks, l.Rank)
		}
		if got := fmt.Sprintf("%d %d %v", r.Count, r.Matches, ranks); got != want {
			t.Errorf("rankings%s: got %s, want %s", query, got, want)
		}
	}

	page := func(query string) (string, string) {
		t.Helper()
		req, _ := http.NewRequest("GET", e.srv.URL+event+"/registrations"+query, nil)
		resp, err := boss.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var list []store.Registration
		json.NewDecoder(resp.Body).Decode(&list)
		names := ""
		for _, r := range list {
			names += r.Shooter.Lastname + " "
		}
		return resp.Header.Get("X-Total-Count"), names
	}
	for query, want := range map[string]string{
		"":                                 "0 ",
		"?completed=true&limit=2&offset=3": "5 Nr2 Nr1 ",
		fmt.Sprintf("?completed=true&shooters=%d,%d", shooters[0], shooters[2]): "2 Nr3 Nr1 ",
	} {
		if total, names := page(query); total+" "+names != want {
			t.Errorf("registrations%s: got %q, want %q", query, total+" "+names, want)
		}
	}
}
