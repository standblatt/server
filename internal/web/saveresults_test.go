package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// awardsFixture is a shooter with two registrations: Main with Section taking its series from it and the first
// attempts at Best (only the best attempt is awarded) and Luck (all are) in the first, the second attempts in the other.
type awardsFixture struct {
	*env
	staff   *http.Client
	tenant  int64
	regs    []int64
	main    int64
	entries map[string]int64 // programme and attempt, e.g. "Best 2"
}

// awards makes an awardsFixture.
func (e *env) awards(t *testing.T) awardsFixture {
	t.Helper()
	ctx := context.Background()
	f := awardsFixture{env: e, tenant: e.tenant("Club"), entries: map[string]int64{}}
	e.user("helper", f.tenant, store.RoleStaff)
	f.staff = e.login("helper")
	ev := e.event(f.tenant, "Indoor")
	programme := func(name string, attempts int, countingOnly bool, multiplier *domain.Multiplier) int64 {
		tiers := []domain.AwardTier{}
		for i, n := range []string{"Badge", "Wreath"} {
			tiers = append(tiers, domain.AwardTier{Name: n, Kind: []domain.AwardKind{domain.AwardNatural, domain.AwardCard}[i], Value: float64(5 + 10*i), Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: float64(100 + 50*i)}}})
		}
		id, err := e.st.CreateProgramme(ctx, f.tenant, ev, domain.ProgrammeDefinition{Name: name, Attempts: attempts, AwardCountingOnly: countingOnly, Multiplier: multiplier,
			Series: []domain.Series{{Shots: 10, MaxPoints: 100}, {Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 20}}, Awards: tiers})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	main, section := programme("Main", 1, false, nil), programme("Section", 1, false, nil)
	best, luck := programme("Best", 2, true, &domain.Multiplier{Min: 1, Max: 3}), programme("Luck", 2, false, &domain.Multiplier{Min: 1, Max: 3})
	if err := e.st.SetCombination(ctx, f.tenant, section, &main); err != nil {
		t.Fatal(err)
	}
	anna, err := e.st.CreateShooter(ctx, f.tenant, store.ShooterInput{Firstname: "Anna", Lastname: "Adult", Birthday: "1990-01-01"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.main = main
	names := map[int64]string{main: "Main", section: "Section", best: "Best", luck: "Luck"}
	for _, choices := range [][]domain.ProgrammeChoice{
		{{ProgrammeID: main}, {ProgrammeID: section, CombinedSeries: []int{2, 1}}, {ProgrammeID: best}, {ProgrammeID: luck}},
		{{ProgrammeID: best}, {ProgrammeID: luck}},
	} {
		id, err := e.st.CreateRegistration(ctx, f.tenant, store.NewRegistration{EventID: ev, ShooterID: anna, AgeCategory: domain.Elite, Programmes: choices})
		if err != nil {
			t.Fatal(err)
		}
		f.regs = append(f.regs, id)
		reg, _ := e.st.GetRegistration(ctx, f.tenant, id)
		for _, en := range reg.Entries {
			f.entries[fmt.Sprintf("%s %d", names[en.ProgrammeID], en.Attempt)] = en.ID
		}
	}
	return f
}

// save saves two series of an entry, with a multiplier unless it is 0.
func (f awardsFixture) save(entry string, a, b float64, multiplier int) (int, []byte) {
	body := map[string]any{"series": []map[string]any{{"points": a}, {"points": b}}}
	if multiplier != 0 {
		body["multiplier"] = multiplier
	}
	return f.do(f.staff, "PUT", fmt.Sprintf("/api/tenants/%d/entries/%d/results", f.tenant, f.entries[entry]), body)
}

// awarded returns the award of every entry by name.
func (f awardsFixture) awarded(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, id := range f.regs {
		code, b := f.do(f.staff, "GET", fmt.Sprintf("/api/tenants/%d/registrations/%d/results", f.tenant, id), nil)
		expect(t, "result sheet", code, 200, b)
		var s web.ResultSheet
		json.Unmarshal(b, &s)
		for _, er := range s.Entries {
			if er.Award != nil {
				out[fmt.Sprintf("%s %d", er.Title, er.Attempt)] = er.Award.Name
			}
		}
	}
	return out
}

// failingWrites returns a connection to the database of st and a function that makes the nth row written to the
// tables from then on fail.
func failingWrites(t *testing.T, st *store.Store, tables ...string) (*pgx.Conn, func(n int)) {
	t.Helper()
	ctx := context.Background()
	db, err := pgx.Connect(ctx, st.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(ctx) })
	sql := `CREATE SEQUENCE boom_seq; CREATE TABLE boom_at (n int); INSERT INTO boom_at VALUES (0);
		CREATE FUNCTION boom() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			IF nextval('boom_seq') = (SELECT n FROM boom_at) THEN RAISE EXCEPTION 'boom'; END IF;
			RETURN coalesce(NEW, OLD); END $$;`
	for _, table := range tables {
		sql += `CREATE TRIGGER boom BEFORE INSERT OR UPDATE OR DELETE ON ` + table + ` FOR EACH ROW EXECUTE FUNCTION boom();`
	}
	if _, err := db.Exec(ctx, sql); err != nil {
		t.Fatal(err)
	}
	return db, func(n int) {
		t.Helper()
		if _, err := db.Exec(ctx, fmt.Sprintf(`SELECT setval('boom_seq', 1, false); UPDATE boom_at SET n = %d`, n)); err != nil {
			t.Fatal(err)
		}
	}
}

// TestSaveResultsIsAtomic lets every single write of a save fail in turn: nothing may change until all succeed.
func TestSaveResultsIsAtomic(t *testing.T) {
	t.Parallel()
	f := newEnv(t).awards(t)
	ctx := context.Background()
	for _, c := range []struct {
		entry      string
		a, b       float64
		multiplier int
	}{{"Main 1", 90, 80, 0}, {"Best 1", 60, 60, 2}, {"Best 2", 40, 40, 2}, {"Luck 1", 60, 60, 1}, {"Luck 2", 90, 90, 1}} {
		code, b := f.save(c.entry, c.a, c.b, c.multiplier)
		expect(t, c.entry, code, 200, b)
	}
	tiers, _ := f.st.ProgrammeTiers(ctx, f.tenant, []int64{f.main})
	var badge int64
	for _, tr := range tiers[f.main] {
		if tr.Name == "Badge" {
			badge = tr.ID
		}
	}
	awardPath := fmt.Sprintf("/api/tenants/%d/entries/%d/award", f.tenant, f.entries["Main 1"])
	code, b := f.do(f.staff, "PUT", awardPath, map[string]any{"tierId": badge})
	expect(t, "choose the badge", code, 200, b)

	db, failAt := failingWrites(t, f.st, "entries", "results", "registrations")
	state := func() (s string) {
		t.Helper()
		if err := db.QueryRow(ctx, `SELECT concat((SELECT json_agg(e ORDER BY id) FROM entries e), (SELECT json_agg(r ORDER BY entry_id, series_number) FROM results r),
			(SELECT json_agg(r ORDER BY id) FROM registrations r))`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, c := range []struct {
		name   string
		save   func() (int, []byte)
		writes int
		want   map[string]string
	}{
		{"correct Main and Section", func() (int, []byte) { return f.save("Main 1", 90, 85, 0) }, 10,
			map[string]string{"Main 1": "Badge", "Section 1": "Wreath", "Best 1": "Wreath", "Luck 1": "Badge", "Luck 2": "Wreath"}},
		{"the award moves to the other attempt", func() (int, []byte) { return f.save("Best 1", 10, 10, 2) }, 7,
			map[string]string{"Main 1": "Badge", "Section 1": "Wreath", "Best 2": "Wreath", "Luck 1": "Badge", "Luck 2": "Wreath"}},
		{"the multiplier changes the other attempt", func() (int, []byte) { return f.save("Luck 2", 50, 50, 2) }, 8,
			map[string]string{"Main 1": "Badge", "Section 1": "Wreath", "Best 2": "Wreath", "Luck 1": "Wreath", "Luck 2": "Wreath"}},
		{"choose no award", func() (int, []byte) { return f.do(f.staff, "PUT", awardPath, map[string]any{}) }, 1,
			map[string]string{"Section 1": "Wreath", "Best 2": "Wreath", "Luck 1": "Wreath", "Luck 2": "Wreath"}},
	} {
		before := state()
		for n := 1; ; n++ {
			failAt(n)
			code, b := c.save()
			if code == 200 {
				if n <= c.writes {
					t.Errorf("%s: only %d writes, expected at least %d", c.name, n-1, c.writes)
				}
				break
			}
			expect(t, c.name, code, 500, b)
			if after := state(); after != before {
				t.Fatalf("%s: write %d failed, but something was saved:\n%s\n%s", c.name, n, before, after)
			}
		}
		if got := f.awarded(t); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: awards %v, want %v", c.name, got, c.want)
		}
	}
}

// TestConcurrentAttempts saves both attempts of a shooter at the same time, in two registrations: every save succeeds
// and only the better attempt has the award.
func TestConcurrentAttempts(t *testing.T) {
	t.Parallel()
	f := newEnv(t).awards(t)
	for i := range 40 {
		points := [2]float64{float64(60 + rand.IntN(20)), float64(80 + rand.IntN(20))}
		better := 2
		if i%2 == 1 {
			points[0], points[1], better = points[1], points[0], 1
		}
		type answer struct {
			code int
			body []byte
		}
		done := make(chan answer)
		for j, p := range points {
			go func() {
				code, b := f.save(fmt.Sprintf("Best %d", j+1), p, p, 1+i%3)
				done <- answer{code, b}
			}()
		}
		for range points {
			a := <-done
			expect(t, "save", a.code, 200, a.body)
		}
		got := f.awarded(t)
		if got[fmt.Sprintf("Best %d", better)] == "" || got[fmt.Sprintf("Best %d", 3-better)] != "" {
			t.Fatalf("round %d, points %v: %v", i, points, got)
		}
	}
}
