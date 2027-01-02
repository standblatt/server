package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// auditLog collects the JSON log of a test server.
type auditLog struct {
	sync.Mutex
	buf bytes.Buffer
}

// Write implements io.Writer.
func (l *auditLog) Write(p []byte) (int, error) {
	l.Lock()
	defer l.Unlock()
	return l.buf.Write(p)
}

// take returns the audit lines of op since the last call and the whole log text, and empties the log.
func (l *auditLog) take(t *testing.T, op string) ([]map[string]any, string) {
	t.Helper()
	l.Lock()
	defer l.Unlock()
	text := l.buf.String()
	l.buf.Reset()
	var out []map[string]any
	for line := range strings.Lines(text) {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		if m["msg"] == "audit" && m["op"] == op {
			out = append(out, m)
		}
	}
	return out, text
}

// one is take for exactly one line.
func (l *auditLog) one(t *testing.T, op string) (map[string]any, string) {
	t.Helper()
	lines, text := l.take(t, op)
	if len(lines) != 1 {
		t.Fatalf("%s: %d audit lines in\n%s", op, len(lines), text)
	}
	return lines[0], text
}

// at returns the value under the path of keys and indexes in a decoded JSON value as text.
func at(v any, path ...any) string {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[p]
		case int:
			l, _ := v.([]any)
			if p >= len(l) {
				return "<nil>"
			}
			v = l[p]
		}
	}
	return fmt.Sprint(v)
}

// TestAudit checks who and what the audit log names for changes, refusals and exports, and what it leaves out.
func TestAudit(t *testing.T) {
	t.Parallel()
	log := &auditLog{}
	e := newEnvWith(t, func(s *web.Server) { s.Log = slog.New(slog.NewJSONHandler(log, nil)) })
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	clerkID := e.user("clerk", tid, store.RoleStaff)
	boss, clerk := e.login("boss"), e.login("clerk")
	if m, text := log.take(t, "login"); len(m) != 2 || at(m[1], "actor", "name") != "clerk" || strings.Contains(text, "password-clerk") {
		t.Fatalf("login: %v", m)
	}
	ev := e.event(tid, "Indoor")
	p, err := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{
		Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 20}},
		Awards: []domain.AwardTier{{Name: "Badge", Kind: domain.AwardNatural, Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: 90}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/api/tenants/%d", tid)

	code, b := e.do(boss, "POST", base+"/shooters", map[string]any{"firstname": "Annabelle", "lastname": "Muster", "birthday": "1990-01-01", "licenseNumber": "", "city": "Musterlingen", "postalcode": ""})
	expect(t, "shooter", code, 201, b)
	var shooter store.Shooter
	json.Unmarshal(b, &shooter)
	m, text := log.one(t, "create-shooter")
	if at(m, "created") != fmt.Sprint(shooter.ID) || !strings.Contains(at(m, "fields"), "lastname") || m["body"] != nil {
		t.Errorf("create-shooter: %v", m)
	}
	for _, private := range []string{"Annabelle", "Muster", "1990-01-01"} {
		if strings.Contains(text, private) {
			t.Errorf("%q is in the log", private)
		}
	}

	lane := 1
	code, b = e.do(clerk, "POST", fmt.Sprintf("%s/events/%d/registrations", base, ev), web.RegistrationInput{ShooterID: shooter.ID, Lane: &lane, Programmes: []domain.ProgrammeChoice{{ProgrammeID: p}}})
	expect(t, "register", code, 201, b)
	var reg store.Registration
	json.Unmarshal(b, &reg)
	if m, _ := log.one(t, "create-registration"); at(m, "body", "shooterId") != fmt.Sprint(shooter.ID) || at(m, "created") != fmt.Sprint(reg.ID) || at(m, "eventId") != fmt.Sprint(ev) {
		t.Errorf("create-registration: %v", m)
	}

	results := fmt.Sprintf("%s/entries/%d/results", base, reg.Entries[0].ID)
	series := func(points int) map[string]any {
		return map[string]any{"series": []map[string]any{{"points": points}}}
	}
	code, b = e.do(clerk, "PUT", results, series(92))
	expect(t, "save", code, 200, b)
	log.take(t, "")
	code, b = e.do(clerk, "PUT", results, series(85))
	expect(t, "correct", code, 200, b)
	m, text = log.one(t, "save-results")
	if at(m, "actor", "id") != fmt.Sprint(clerkID) || at(m, "shooterId") != fmt.Sprint(shooter.ID) || at(m, "remote") == "" ||
		at(m, "before", 0, "results", 0, "points") != "92" || at(m, "after", 0, "results", 0, "points") != "85" ||
		at(m, "before", 0, "awardTierId") == "<nil>" || at(m, "after", 0, "awardTierId") != "<nil>" {
		t.Errorf("save-results: %s", text)
	}
	if viaTokens == (m["apiToken"] == nil) {
		t.Errorf("apiToken: %v", m)
	}
	code, b = e.do(clerk, "PUT", results, series(101))
	expect(t, "too many points", code, 422, b)
	if m, _ := log.one(t, "save-results"); at(m, "status") != "422" || m["before"] != nil || m["body"] != nil {
		t.Errorf("refused results: %v", m)
	}

	code, b = e.do(boss, "POST", fmt.Sprintf("%s/events/%d/helper-codes", base, ev), map[string]any{"name": "Table 2", "role": "results"})
	expect(t, "helper link", code, 201, b)
	var link struct {
		Code   store.HelperCode
		Secret string
	}
	json.Unmarshal(b, &link)
	if m, text := log.one(t, "create-helper-code"); at(m, "created") != fmt.Sprint(link.Code.ID) || strings.Contains(text, link.Secret) {
		t.Errorf("create-helper-code: %s", text)
	}
	code, b = e.helper("PUT", results, link.Secret, series(95))
	expect(t, "helper", code, 200, b)
	if m, text := log.one(t, "save-results"); at(m, "actor", "type") != "helper" || at(m, "actor", "name") != "Table 2" || strings.Contains(text, link.Secret) {
		t.Errorf("helper: %s", text)
	}

	code, b = e.do(clerk, "PUT", fmt.Sprintf("%s/users/%d", base, clerkID), map[string]any{"roleId": e.role(tid, store.RoleAdmin)})
	expect(t, "own role", code, 403, b)
	if m, _ := log.one(t, "set-user-role"); at(m, "status") != "403" || at(m, "actor", "name") != "clerk" {
		t.Errorf("forbidden: %v", m)
	}
	code, b = e.do(boss, "PUT", fmt.Sprintf("%s/users/%d", base, clerkID), map[string]any{"roleId": e.role(tid, "board")})
	expect(t, "role", code, 204, b)
	if m, _ := log.one(t, "set-user-role"); at(m, "before") != fmt.Sprint(e.role(tid, store.RoleStaff)) || at(m, "after") != fmt.Sprint(e.role(tid, "board")) {
		t.Errorf("role: %v", m)
	}

	e.do(clerk, "GET", fmt.Sprintf("%s/events/%d", base, ev), nil)
	if m, _ := log.one(t, "get-event"); at(m, "level") != "INFO" || at(m, "actor", "name") != "clerk" {
		t.Errorf("read: %v", m)
	}
	e.kiosk("GET", "/api/kiosk/rankings", "unknown")
	if m, _ := log.take(t, "kiosk-rankings"); len(m) != 0 {
		t.Errorf("a polling display at info level: %v", m)
	}
	code, b = e.do(clerk, "GET", fmt.Sprintf("%s/programmes/%d/ranking.csv", base, p), nil)
	expect(t, "csv", code, 200, b)
	log.one(t, "ranking-csv")

	code, b = e.do(clerk, "DELETE", fmt.Sprintf("%s/registrations/%d", base, reg.ID), nil)
	expect(t, "delete", code, 204, b)
	if m, text := log.one(t, "delete-registration"); at(m, "before", "shooterId") != fmt.Sprint(shooter.ID) || at(m, "results", fmt.Sprint(reg.Entries[0].ID), 0, "points") != "95" {
		t.Errorf("delete: %s", text)
	}

	code, b = e.do(clerk, "PUT", "/api/me/password", map[string]string{"currentPassword": "password-clerk", "newPassword": "another-secret"})
	expect(t, "password", code, 204, b)
	if m, text := log.one(t, "change-password"); m["body"] != nil || strings.Contains(text, "password-clerk") || strings.Contains(text, "another-secret") {
		t.Errorf("password in the log: %s", text)
	}

	req, _ := http.NewRequest("GET", e.srv.URL+base+"/events", nil)
	req.Header.Set("Authorization", "Bearer sb_unknown")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if m, text := log.one(t, "api-token-refused"); at(m, "status") != "401" || strings.Contains(text, "sb_unknown") {
		t.Errorf("unknown token: %s", text)
	}
}

// TestAuditBodies checks that no operation whose request values are logged takes secrets or personal data.
func TestAuditBodies(t *testing.T) {
	t.Parallel()
	private := []string{"password", "currentPassword", "newPassword", "secret", "token", "code", "email", "emails", "firstname", "lastname", "birthday", "licenseNumber", "phone", "contact"}
	ops := web.AuditedBodiesForTest()
	if len(ops) == 0 {
		t.Fatal("no operations")
	}
	for op, fields := range ops {
		for _, f := range fields {
			if slices.Contains(private, f) {
				t.Errorf("%s logs %q", op, f)
			}
		}
	}
}

// TestAuditClientGone checks that a request the client gave up is no server error in the log.
func TestAuditClientGone(t *testing.T) {
	t.Parallel()
	log := &auditLog{}
	var server *web.Server
	e := newEnvWith(t, func(s *web.Server) {
		s.Log, server = slog.New(slog.NewJSONHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug})), s
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, header := range map[string][2]string{
		"helper":  {"Authorization", "Bearer sh_x"},
		"token":   {"Authorization", "Bearer sb_x"},
		"session": {"Cookie", "standblatt_session=x"},
	} {
		r := httptest.NewRequestWithContext(ctx, "GET", "/api/helper", nil)
		r.Header.Set(header[0], header[1])
		server.Handler().ServeHTTP(httptest.NewRecorder(), r)
		if _, text := log.take(t, ""); strings.Contains(text, `"ERROR"`) {
			t.Errorf("%s: %s", name, text)
		}
	}
	code, b := e.do(e.client(), "POST", "/api/agent/pair", map[string]any{"name": "PC", "os": "linux", "version": "v1"})
	expect(t, "pair", code, 201, b)
	var pair struct{ Secret string }
	json.Unmarshal(b, &pair)
	r := httptest.NewRequestWithContext(ctx, "POST", "/api/agent/pair/status", strings.NewReader(`{"secret":"`+pair.Secret+`"}`))
	r.Header.Set("Content-Type", "application/json")
	server.Handler().ServeHTTP(httptest.NewRecorder(), r)
	if line, text := log.one(t, "agent-pair-status"); at(line, "status") != "499" {
		t.Errorf("status of a request the client gave up: %s", text)
	}
}

// TestServerErrorCause checks that the cause of a 500 is in the log and not in the answer, whether the handler or a
// middleware fails.
func TestServerErrorCause(t *testing.T) {
	t.Parallel()
	log := &auditLog{}
	e := newEnvWith(t, func(s *web.Server) { s.Log = slog.New(slog.NewJSONHandler(log, nil)) })
	tid := e.tenant("Club")
	e.user("anna", tid, store.RoleStaff)
	anna := e.login("anna")
	db, err := pgx.Connect(t.Context(), e.st.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(context.Background())
	for _, c := range []struct {
		client      *http.Client
		table, path string
	}{
		{e.client(), "events", "/api/booking/abc"},
		{anna, "roles", fmt.Sprintf("/api/tenants/%d/events", tid)},
	} {
		if _, err := db.Exec(t.Context(), "ALTER TABLE "+c.table+" RENAME TO broken"); err != nil {
			t.Fatal(err)
		}
		log.take(t, "")
		code, b := e.do(c.client, "GET", c.path, nil)
		expect(t, c.path, code, 500, b)
		if strings.Contains(string(b), "SQLSTATE") || strings.Contains(string(b), c.table) {
			t.Errorf("%s tells the cause: %s", c.path, b)
		}
		if _, text := log.take(t, ""); !strings.Contains(text, `"msg":"request failed"`) || !strings.Contains(text, "SQLSTATE 42P01") {
			t.Errorf("%s: no cause in the log:\n%s", c.path, text)
		}
		if _, err := db.Exec(t.Context(), "ALTER TABLE broken RENAME TO "+c.table); err != nil {
			t.Fatal(err)
		}
	}
}
