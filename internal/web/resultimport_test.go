package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// TestImportResultsIsAtomic lets every single write of an import fail in turn: each time nothing may be left of it,
// and the same file goes in completely afterwards.
func TestImportResultsIsAtomic(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	f := e.registrationFixture("Import")
	e.user("boss", f.tenant, store.RoleAdmin)
	boss := e.login("boss")
	ctx := context.Background()
	if _, err := e.st.CreateRegistration(ctx, f.tenant, store.NewRegistration{EventID: f.event, ShooterID: f.shooter, AgeCategory: domain.Elite,
		Programmes: []domain.ProgrammeChoice{{ProgrammeID: f.main}}}); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/tenants/%d/events/%d/results/import", f.tenant, f.event)
	db, failAt := failingWrites(t, e.st, "shooters", "shooter_clubs", "registrations", "entries", "results")
	state := func() string { return fmt.Sprint(dbState(t, db)) }

	file := "license;firstname;lastname;birthday;club;programme;s1;s2;s3;s4\n" +
		"100001;;;;;Main;90;91;92;93\n" +
		"100002;Neo;Newman;1990-02-02;Home;Main;80;81;82;83\n" +
		"100002;Neo;Newman;1990-02-02;Home;Section;70;71;;\n"
	writes := 0
	for n := 1; ; n++ {
		failAt(n)
		before := state()
		code, b := e.upload(boss, path, file)
		if code == 200 {
			var rep web.ResultImportReport
			json.Unmarshal(b, &rep)
			if rep.Imported != 3 || rep.CreatedShooters != 1 || len(rep.Errors) != 0 {
				t.Fatalf("report: %s", b)
			}
			break
		}
		expect(t, "import with a failing write", code, 500, b)
		if state() != before {
			t.Fatalf("write %d failed, but something was saved", n)
		}
		writes++
	}
	if writes < 15 {
		t.Errorf("only %d writes failed", writes)
	}
	var completed int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM registrations WHERE status = 'completed'`).Scan(&completed); err != nil || completed != 3 {
		t.Errorf("completed registrations after the import: %d %v", completed, err)
	}
}

// TestImportResultsRefusedLines checks that lines which only fail when they are saved are all reported with their
// number, in the language of the user, and that nothing of the file is imported then.
func TestImportResultsRefusedLines(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	f := e.registrationFixture("Import")
	e.user("boss", f.tenant, store.RoleAdmin)
	boss := e.login("boss")
	path := fmt.Sprintf("/api/tenants/%d/events/%d/results/import", f.tenant, f.event)
	db, _ := failingWrites(t, e.st)
	before := fmt.Sprint(dbState(t, db))

	code, b := e.upload(boss, path, "license;firstname;lastname;birthday;club;programme;s1;s2;s3;s4\n"+
		"100001;;;;;Main;90;91;92;93\n"+
		"100001;;;;;Junior;90;91;;\n"+
		"100002;Neo;Newman;1990-02-02;Home;Junior;80;81;;\n"+
		"100002;Neo;Newman;1990-02-02;Home;Main;80;81;82;83\n"+
		"100002;Neo;Neuman;1990-02-02;Home;Section;80;81;;\n"+
		";Yves;Young;;;Main;1;2;3;4\n")
	expect(t, "import", code, 200, b)
	var rep web.ResultImportReport
	json.Unmarshal(b, &rep)
	want := []struct {
		line int
		text string
	}{{3, "not open to the age category"}, {4, "not open to the age category"}, {6, "different names"}}
	if rep.Imported != 0 || rep.CreatedShooters != 0 || len(rep.Errors) != len(want) {
		t.Fatalf("report: %s", b)
	}
	for i, w := range want {
		if got := rep.Errors[i]; got.Line != w.line || !strings.Contains(got.Message, w.text) {
			t.Errorf("error %d: %+v, want line %d: %s", i, got, w.line, w.text)
		}
	}
	if after := fmt.Sprint(dbState(t, db)); after != before {
		t.Error("a refused file left something behind")
	}
}
