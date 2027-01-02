package web_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
)

// TestExportEvent checks the files of the export, that shooters.csv and results.csv fit the imports, and the permissions.
func TestExportEvent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	e.user("member", tid, store.RoleMember)
	boss := e.login("boss")
	base := fmt.Sprintf("/api/tenants/%d", tid)
	ev := e.event(tid, "Indoor")
	export := fmt.Sprintf("%s/events/%d/export", base, ev)
	post := func(path string, body any) {
		t.Helper()
		if code, b := e.send(boss, "POST", base+path, body); code >= 300 {
			t.Fatalf("%s: %d %s", path, code, b)
		}
	}
	post("/clubs", obj{"name": "Home"})
	post("/clubs", obj{"name": "Guests"})
	post("/shooters/import", file{content: []byte("license;firstname;lastname;birthday;club\n100100;Ida;Test;1990-01-01;Home\n100100;Ida;Test;1990-01-01;Guests\n;Zoe;Absent;1991-01-01;\n")})
	prog := isolationProgramme("Main", 1)
	prog["series"] = []obj{{"shots": 2, "maxPoints": 20, "trackShots": true, "trackMouches": true}, {"shots": 10, "maxPoints": 100}}
	post(fmt.Sprintf("/events/%d/programmes", ev), prog)
	post(fmt.Sprintf("/events/%d/results/import", ev), file{content: []byte("license;programme;club;m1;s1_1;s1_2;s2\n100100;Main;Home;1;9;10;95\n")})

	code, b := e.do(boss, "GET", export, nil)
	expect(t, "export", code, 200, b)
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(r)
		r.Close()
		files[f.Name] = string(content)
	}
	for name, want := range map[string]string{
		"results.csv":           "\n100100;Ida;Test;1990-01-01;Home;Main;;no;19;1;9;10;95;;1;elite;",
		"shooters.csv":          "\n100100;Ida;Test;1990-01-01;;;Guests\n100100;Ida;Test;1990-01-01;;;Home\n",
		"rankings/01_Main.csv":  "\n1;Test;Ida;1990;Elite;Home;19;95;114;1\n",
		"reports/financial.csv": "CHF 10.00",
	} {
		if !strings.Contains(files[name], want) {
			t.Errorf("%s misses %q:\n%s", name, want, files[name])
		}
	}
	if !strings.Contains(files["shooters.csv"], ";Zoe;Absent;1991-01-01;;;\n") || !strings.HasSuffix(files["results.csv"], ";10;Wreath;114\n") {
		t.Errorf("shooter without a registration or total missing:\n%s\n%s", files["shooters.csv"], files["results.csv"])
	}

	// The files go into another club as they are.
	other := e.tenant("Other")
	e.user("other", other, store.RoleAdmin)
	target, otherBase := e.login("other"), fmt.Sprintf("/api/tenants/%d", other)
	otherEvent := e.event(other, "Copy")
	for _, c := range []struct {
		path string
		body any
	}{
		{"/clubs", obj{"name": "Home"}}, {"/clubs", obj{"name": "Guests"}}, {fmt.Sprintf("/events/%d/programmes", otherEvent), prog},
		{"/shooters/import", file{content: []byte(files["shooters.csv"])}},
		{fmt.Sprintf("/events/%d/results/import", otherEvent), file{content: []byte(files["results.csv"])}},
	} {
		if code, b := e.send(target, "POST", otherBase+c.path, c.body); code >= 300 || strings.Contains(string(b), `"line"`) {
			t.Fatalf("%s: %d %s", c.path, code, b)
		}
	}
	code, b = e.do(target, "GET", export, nil)
	expect(t, "export of another club", code, 404, b)
	code, b = e.do(target, "GET", fmt.Sprintf("%s/events/%d/export", otherBase, ev), nil)
	expect(t, "foreign event", code, 404, b)
	if err := e.st.UpdateRole(context.Background(), tid, e.role(tid, store.RoleMember), store.RoleInput{Permissions: []string{permissions.ReportsView}}); err != nil {
		t.Fatal(err)
	}
	code, b = e.do(e.login("member"), "GET", export, nil)
	expect(t, "export without master data", code, 403, b)
}
