package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// adminPanel is a client of the admin panel.
type adminPanel struct {
	e *env
	c *http.Client
}

// admin logs into the admin panel.
func (e *env) admin() adminPanel {
	e.t.Helper()
	p := adminPanel{e, e.client()}
	if code, body := p.post("/admin/login", "token", adminToken); code != 303 {
		e.t.Fatalf("admin login: %d %s", code, body)
	}
	return p
}

// post submits a form of name and value pairs and returns the status and the page, or the redirect target.
func (p adminPanel) post(path string, pairs ...string) (int, string) {
	p.e.t.Helper()
	form := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		form.Set(pairs[i], pairs[i+1])
	}
	resp, err := p.c.PostForm(p.e.srv.URL+path, form)
	return p.read(resp, err)
}

// get loads a page of the panel.
func (p adminPanel) get(path string) (int, string) {
	p.e.t.Helper()
	resp, err := p.c.Get(p.e.srv.URL + path)
	return p.read(resp, err)
}

// read returns the status of a response with its body, or its Location for redirects.
func (p adminPanel) read(resp *http.Response, err error) (int, string) {
	p.e.t.Helper()
	if err != nil {
		p.e.t.Fatal(err)
	}
	defer resp.Body.Close()
	if loc := resp.Header.Get("Location"); loc != "" {
		return resp.StatusCode, loc
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// done submits a form and expects the redirect to the page to.
func (p adminPanel) done(path, to string, pairs ...string) {
	p.e.t.Helper()
	if code, loc := p.post(path, pairs...); code != 303 || loc != to {
		p.e.t.Fatalf("%s: %d %s, want a redirect to %s", path, code, loc, to)
	}
}

// loggedIn reports whether the session of c still works.
func (e *env) loggedIn(c *http.Client) bool {
	e.t.Helper()
	code, _ := e.do(c, "GET", "/api/me", nil)
	return code == 200
}

// loginStatus is the status of a login with name and password.
func (e *env) loginStatus(name, password string) int {
	e.t.Helper()
	code, _ := e.do(e.client(), "POST", "/api/auth/login", map[string]string{"name": name, "password": password})
	return code
}

// TestAdminAccess checks that no action or page of the panel works without its cookie, after logging out or from another site.
func TestAdminAccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	uid := e.user("anna", tid, store.RoleAdmin)
	anna := e.login("anna")
	club, user := fmt.Sprintf("/admin/clubs/%d", tid), fmt.Sprintf("/admin/users/%d", uid)
	uidText := fmt.Sprint(uid)

	refused := func(who string, p adminPanel) {
		t.Helper()
		for _, path := range []string{"/admin/clubs", club + "/delete", club + "/members", club + "/members/delete", "/admin/users", user + "/email",
			user + "/password", user + "/password-link", user + "/sessions/delete", user + "/totp/delete", user + "/memberships/delete", user + "/delete",
			"/admin/sessions/delete", "/admin/maintenance", "/admin/templates", "/admin/templates/1/delete"} {
			if code, _ := p.post(path, "name", "intruder", "password", "intruder-password", "on", "true", "user", uidText, "tenant", fmt.Sprint(tid), "role", "admin"); code != 401 {
				t.Errorf("%s: POST %s: %d, want 401", who, path, code)
			}
		}
		for _, path := range []string{"/admin/clubs", club, "/admin/users", user, "/admin/library", "/admin/system", "/admin/templates/1"} {
			if code, body := p.get(path); code != 401 || strings.Contains(body, "anna") {
				t.Errorf("%s: GET %s: %d, want 401", who, path, code)
			}
		}
	}
	refused("visitor", adminPanel{e, e.client()})
	refused("club admin", adminPanel{e, anna})
	p := e.admin()
	p.done("/admin/logout", "/admin")
	refused("logged out", p)

	p = e.admin()
	req, _ := http.NewRequest("POST", e.srv.URL+user+"/delete", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := p.c.Do(req)
	if code, _ := p.read(resp, err); code != 403 {
		t.Errorf("action from another site: %d, want 403", code)
	}

	if on, _ := e.st.Maintenance(ctx); on || !e.loggedIn(anna) || e.loginStatus("anna", "password-anna") != 200 {
		t.Error("a refused action had an effect")
	}
	if ms, _ := e.st.Members(ctx, tid); len(ms) != 1 {
		t.Errorf("members: %+v", ms)
	}
}

// TestAdminUserActions checks the actions on a user page and that they leave other users alone.
func TestAdminUserActions(t *testing.T) {
	t.Parallel()
	log := &auditLog{}
	e := newEnvWith(t, func(s *web.Server) { s.Log = slog.New(slog.NewJSONHandler(log, nil)) })
	ctx := context.Background()
	tid := e.tenant("Club")
	uid := e.user("anna", tid, store.RoleStaff)
	e.user("bruno", tid, store.RoleAdmin)
	anna, bruno := e.login("anna"), e.login("bruno")
	p := e.admin()
	user := fmt.Sprintf("/admin/users/%d", uid)

	p.done(user+"/email", user, "email", "anna@example.org")
	if code, body := p.post("/admin/users", "name", "second", "email", "anna@example.org"); code != 422 || !strings.Contains(body, "Another account uses this email address") {
		t.Errorf("new user with a taken email: %d", code)
	}
	if _, err := e.st.UserByName(ctx, "second"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the refused user exists: %v", err)
	}

	if code, body := p.post(user+"/password", "password", "short"); code != 422 || !strings.Contains(body, "at least 10 characters") {
		t.Errorf("short password: %d", code)
	}
	secret := "sb_admin_test"
	if _, err := e.st.CreateAPIToken(ctx, uid, "script", web.SessionIDForTest(secret), permissions.Scopes(), []int64{}, nil); err != nil {
		t.Fatal(err)
	}
	log.take(t, "")
	p.done(user+"/password", user, "password", "anna-new-password")
	if m, text := log.one(t, "admin: password set"); at(m, "actor", "type") != "operator" || at(m, "target") != fmt.Sprint(uid) || strings.Contains(text, "anna-new-password") {
		t.Errorf("audit: %s", text)
	}
	if old, set := e.loginStatus("anna", "password-anna"), e.loginStatus("anna", "anna-new-password"); old != 401 || set != 200 {
		t.Errorf("old password %d, new password %d", old, set)
	}
	if e.loggedIn(anna) || !e.loggedIn(bruno) {
		t.Error("setting a password: the user is still in or another one is out")
	}
	if _, err := e.st.APITokenByHash(ctx, web.SessionIDForTest(secret)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("API token after setting a password: %v", err)
	}
	anna = e.client()
	code, b := e.do(anna, "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "anna-new-password"})
	expect(t, "new session", code, 200, b)

	if err := e.st.SetTOTP(ctx, uid, "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"); err != nil {
		t.Fatal(err)
	}
	if code := e.loginStatus("anna", "anna-new-password"); code != http.StatusPreconditionRequired {
		t.Fatalf("login with a second factor: %d", code)
	}
	if _, err := e.st.CreatePasskey(ctx, uid, "key", []byte("key"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	p.done(user+"/totp/delete", user)
	if keys, err := e.st.ListPasskeys(ctx, uid); err != nil || len(keys) != 0 {
		t.Errorf("passkeys after the reset: %v %v", keys, err)
	}
	if e.loggedIn(anna) || !e.loggedIn(bruno) {
		t.Error("resetting the second factor: the user is still in or another one is out")
	}
	if code := e.loginStatus("anna", "anna-new-password"); code != 200 {
		t.Errorf("login after the second factor was reset: %d", code)
	}

	code, b = e.do(anna, "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "anna-new-password"})
	expect(t, "login after the reset", code, 200, b)
	if !e.loggedIn(anna) {
		t.Fatal("anna has no session to revoke")
	}
	if code, body := p.post(user + "/sessions/delete"); code != 200 || !strings.Contains(body, "session(s) revoked") {
		t.Errorf("log out everywhere: %d", code)
	}
	if e.loggedIn(anna) || !e.loggedIn(bruno) {
		t.Error("logging out one user: that user is still in or another one is out")
	}

	p.done(user+"/memberships/delete", user, "tenant", fmt.Sprint(tid))
	if ms, _ := e.st.Members(ctx, tid); len(ms) != 1 || ms[0].Name != "bruno" {
		t.Errorf("members after removing anna: %+v", ms)
	}

	log.take(t, "")
	p.done(user+"/delete", "/admin/users")
	log.one(t, "admin: user deleted")
	if _, err := e.st.UserByName(ctx, "anna"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("deleted user: %v", err)
	}
	if !e.loggedIn(bruno) {
		t.Error("deleting anna logged bruno out")
	}
	for _, path := range []string{"/password", "/totp/delete", "/delete", "/email"} {
		if code, _ := p.post(user+path, "password", "anna-new-password", "email", "anna@example.org"); code != 404 {
			t.Errorf("%s of a deleted user: %d, want 404", path, code)
		}
	}
	if code, _ := p.get(user); code != 404 {
		t.Errorf("page of a deleted user: %d, want 404", code)
	}
}

// TestAdminDeleteClub checks that deleting a club takes all its data, a closed event with registrations included, and
// nothing of other clubs or the accounts of its members.
func TestAdminDeleteClub(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	gone, stays := e.registrationFixture("Gone"), e.registrationFixture("Stays")
	bossID := e.user("boss", gone.tenant, store.RoleAdmin)
	if err := e.st.SetMembership(ctx, stays.tenant, bossID, e.role(stays.tenant, store.RoleAdmin)); err != nil {
		t.Fatal(err)
	}
	boss := e.login("boss")
	for _, f := range []regFixture{gone, stays} {
		event := fmt.Sprintf("/api/tenants/%d/events/%d", f.tenant, f.event)
		code, b := e.do(boss, "POST", event+"/registrations", web.RegistrationInput{ShooterID: f.shooter, Programmes: []domain.ProgrammeChoice{{ProgrammeID: f.main}}})
		expect(t, "register", code, 201, b)
		code, b = e.do(boss, "PUT", event+"/archived", map[string]bool{"archived": true})
		if code >= 300 {
			t.Fatalf("close event: %d %s", code, b)
		}
	}

	p := e.admin()
	club := fmt.Sprintf("/admin/clubs/%d", gone.tenant)
	p.done(club+"/delete", "/admin/clubs")
	if _, err := e.st.GetTenant(ctx, gone.tenant); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("deleted club: %v", err)
	}
	if code, _ := p.post(club + "/delete"); code != 404 {
		t.Errorf("deleting it again: %d, want 404", code)
	}
	if regs, err := e.st.ListRegistrations(ctx, stays.tenant, stays.event, false); err != nil || len(regs) != 1 {
		t.Errorf("registrations of the other club: %d %v", len(regs), err)
	}
	code, b := e.do(boss, "GET", "/api/me", nil)
	expect(t, "member of the deleted club", code, 200, b)
	var me web.Me
	json.Unmarshal(b, &me)
	if len(me.Tenants) != 1 || me.Tenants[0].TenantID != stays.tenant {
		t.Errorf("clubs of the member: %+v", me.Tenants)
	}

	club = fmt.Sprintf("/admin/clubs/%d", stays.tenant)
	p.done(club+"/members/delete", club, "user", fmt.Sprint(bossID))
	if ms, _ := e.st.Members(ctx, stays.tenant); len(ms) != 0 {
		t.Errorf("members: %+v", ms)
	}
}

// TestAdminSystem checks maintenance mode, logging everyone out, the overview, the language and deleting a template.
func TestAdminSystem(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("anna", tid, store.RoleStaff)
	e.user("bruno", tid, store.RoleAdmin)
	anna, bruno := e.login("anna"), e.login("bruno")
	p := e.admin()

	p.done("/admin/maintenance", "/admin/system", "on", "true")
	if code := e.loginStatus("anna", "password-anna"); code != http.StatusServiceUnavailable {
		t.Errorf("login during maintenance: %d", code)
	}
	if !e.loggedIn(anna) {
		t.Error("maintenance ended a session")
	}
	p.done("/admin/maintenance", "/admin", "on", "false", "back", "/admin")
	if code := e.loginStatus("anna", "password-anna"); code != 200 {
		t.Errorf("login after maintenance: %d", code)
	}

	if code, body := p.post("/admin/sessions/delete"); code != 200 || !strings.Contains(body, "everyone is logged out") {
		t.Errorf("revoke all sessions: %d", code)
	}
	if e.loggedIn(anna) || e.loggedIn(bruno) {
		t.Error("a session survived")
	}
	if code, _ := p.get("/admin"); code != 200 {
		t.Errorf("overview: %d", code)
	}

	p.done("/admin/lang", "/admin/system", "lang", "de", "back", "/admin/system")
	if _, body := p.get("/admin/system"); !strings.Contains(body, "Wartungsmodus") {
		t.Error("the panel is not German")
	}
	for _, back := range []string{"https://example.org/", "//example.org", "/admin//example.org"} {
		p.done("/admin/lang", "/admin", "lang", "en", "back", back)
	}

	id, err := e.st.SaveTemplate(ctx, domain.ProgrammeDefinition{Name: "Obligatory"})
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/templates/%d/delete", id)
	p.done(path, "/admin/library")
	if list, _ := e.st.ListTemplates(ctx); len(list) != 0 {
		t.Errorf("templates: %+v", list)
	}
	if code, _ := p.post(path); code != 404 {
		t.Errorf("deleting it again: %d, want 404", code)
	}
}
