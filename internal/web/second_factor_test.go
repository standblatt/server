package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

const testSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

// missing reports what /api/me says about the second factor for the only club of the client.
func (e *env) missing(c *http.Client) bool {
	e.t.Helper()
	code, b := e.do(c, "GET", "/api/me", nil)
	expect(e.t, "me", code, 200, b)
	var me web.Me
	json.Unmarshal(b, &me)
	if len(me.Tenants) != 1 {
		e.t.Fatalf("clubs: %s", b)
	}
	return me.Tenants[0].SecondFactorMissing
}

// TestAdminSecondFactor checks that a club is closed to its admins until they have a second factor, with sessions and
// API tokens, and closes again when they lose it.
func TestAdminSecondFactor(t *testing.T) {
	t.Parallel()
	box := make(mailbox, 10)
	e := newEnvWith(t, func(s *web.Server) {
		s.Admin2FA = true
		s.SendMail = func(_ context.Context, m mail.Message) error { box <- m; return nil }
	})
	ctx := context.Background()
	tid := e.tenant("Club")
	uid := e.user("anna", tid, store.RoleAdmin)
	e.user("max", tid, store.RoleMember)
	anna, max := e.login("anna"), e.login("max")
	base := fmt.Sprintf("/api/tenants/%d", tid)
	closed := func(name string) {
		t.Helper()
		for _, r := range [][2]string{{"GET", "/events"}, {"GET", "/shooters"}, {"GET", "/users"}, {"GET", "/roles"}} {
			code, b := e.do(anna, r[0], base+r[1], nil)
			if expect(t, name+r[1], code, 403, b); !strings.Contains(string(b), "second factor") {
				t.Errorf("%s: %s", name, b)
			}
		}
		code, b := e.do(anna, "POST", base+"/events", map[string]any{"name": "Cup", "startsOn": "2027-03-01"})
		expect(t, name+"create an event", code, 403, b)
		code, b = e.do(anna, "GET", base+"/events/1/live", nil)
		expect(t, name+"live updates", code, 403, b)
		if !e.missing(anna) {
			t.Errorf("%s: me does not tell", name)
		}
	}
	closed("without a factor ")
	code, b := e.do(max, "GET", base+"/events", nil)
	expect(t, "another role", code, 200, b)
	if e.missing(max) {
		t.Error("a member is told to set up a factor")
	}
	code, b = e.do(anna, "GET", "/api/my", nil)
	expect(t, "the own training log", code, 200, b)

	if err := e.st.SetUserEmail(ctx, uid, "anna@example.org", true); err != nil {
		t.Fatal(err)
	}
	now, _ := web.TOTPCodeForTest(testSecret, time.Now())
	code, b = e.do(anna, "PUT", "/api/me/totp", map[string]string{"secret": testSecret, "code": now, "password": "wrong"})
	expect(t, "a stolen session cannot add a factor", code, 403, b)
	closed("after the attempt ")
	code, b = e.do(anna, "PUT", "/api/me/totp", map[string]string{"secret": testSecret, "code": now, "password": "password-anna"})
	expect(t, "authenticator", code, 204, b)
	if m := box.next(t); m.To != "anna@example.org" || !strings.Contains(m.Text(), "authenticator app was added") {
		t.Errorf("mail: %+v", m)
	}
	code, b = e.do(anna, "GET", base+"/roles", nil)
	expect(t, "with an authenticator", code, 200, b)
	var roles []store.Role
	json.Unmarshal(b, &roles)
	for _, r := range roles {
		if r.SecondFactorRequired != (r.Key == store.RoleAdmin) {
			t.Errorf("role %s: %v", r.Key, r.SecondFactorRequired)
		}
	}
	anna.Transport = nil // only a login changes the requirement
	code, b = e.do(anna, "PUT", fmt.Sprintf("%s/roles/%d", base, e.role(tid, store.RoleAdmin)), map[string]any{"name": "", "permissions": []string{}, "secondFactorRequired": false})
	expect(t, "switch it off for admins", code, 409, b)

	code, b = e.do(anna, "POST", "/api/me/totp/disable", map[string]string{"password": "password-anna"})
	expect(t, "remove the authenticator", code, 204, b)
	closed("after removing it ")
	if _, err := e.st.CreatePasskey(ctx, uid, "key", []byte("key"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	code, b = e.do(anna, "GET", base+"/events", nil)
	expect(t, "with a passkey", code, 200, b)
}

// TestTOTPOffIsNoFactor checks that a stored authenticator does not count on a server that ignores it.
func TestTOTPOffIsNoFactor(t *testing.T) {
	t.Parallel()
	e := newEnvWith(t, func(s *web.Server) { s.Admin2FA, s.TOTP = true, false })
	tid := e.tenant("Club")
	uid := e.user("anna", tid, store.RoleAdmin)
	if err := e.st.SetTOTP(context.Background(), uid, testSecret); err != nil {
		t.Fatal(err)
	}
	code, b := e.do(e.login("anna"), "GET", fmt.Sprintf("/api/tenants/%d/events", tid), nil)
	expect(t, "ignored authenticator", code, 403, b)
}

// TestRoleSecondFactor checks the switch per role: who may change it, that nobody locks themselves out and that it
// closes the club to the members of the role only.
func TestRoleSecondFactor(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	e.user("max", tid, store.RoleMember)
	bea := e.user("bea", tid, store.RoleBoard)
	admin, max, board := e.login("boss"), e.login("max"), e.login("bea")
	byToken := &http.Client{Transport: admin.Transport}
	admin.Transport, board.Transport = nil, nil // only a login changes the requirement
	base := fmt.Sprintf("/api/tenants/%d", tid)
	set := func(c *http.Client, role string, perms []string, on any) (int, []byte) {
		t.Helper()
		body := map[string]any{"name": "", "permissions": perms}
		if on != nil {
			body["secondFactorRequired"] = on
		}
		return e.do(c, "PUT", fmt.Sprintf("%s/roles/%d", base, e.role(tid, role)), body)
	}
	required := func(role string) bool {
		t.Helper()
		r, err := e.st.GetRole(ctx, tid, e.role(tid, role))
		if err != nil {
			t.Fatal(err)
		}
		return r.SecondFactorRequired
	}
	view := []string{permissions.EventsView}

	code, b := set(admin, store.RoleAdmin, []string{}, true)
	expect(t, "lock oneself out", code, 409, b)
	if viaTokens {
		byToken.Jar = admin.Jar
		code, b = set(byToken, store.RoleMember, view, true)
		expect(t, "by API token", code, 403, b)
	}
	code, b = set(admin, store.RoleMember, view, true)
	expect(t, "require it for members", code, 204, b)
	code, b = e.do(max, "GET", base+"/events", nil)
	expect(t, "member without a factor", code, 403, b)
	code, b = e.do(board, "GET", base+"/events", nil)
	expect(t, "another role", code, 200, b)
	code, b = e.do(admin, "GET", base+"/users", nil)
	expect(t, "users", code, 200, b)
	if strings.Contains(string(b), `"secondFactor":true`) || !strings.Contains(string(b), `"secondFactor":false`) {
		t.Errorf("users: %s", b)
	}
	code, b = set(admin, store.RoleMember, view, nil)
	if expect(t, "save the role without the field", code, 204, b); !required(store.RoleMember) {
		t.Error("leaving the field out switched the requirement off")
	}

	manage := []string{permissions.EventsView, permissions.ClubManage}
	code, b = set(admin, store.RoleBoard, manage, true)
	expect(t, "board", code, 204, b)
	if _, err := e.st.CreatePasskey(ctx, bea, "key", []byte("bea"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{store.RoleBoard, store.RoleMember} {
		code, b = set(board, role, view, false)
		if expect(t, "a manager switches it off for "+role, code, 403, b); !required(role) {
			t.Errorf("%s: switched off", role)
		}
	}
	code, b = e.do(board, "POST", base+"/roles", map[string]any{"name": "Loose", "permissions": view, "secondFactorRequired": true})
	expect(t, "a manager makes a role with it", code, 403, b)
	code, b = e.do(admin, "POST", base+"/roles", map[string]any{"name": "Strict", "permissions": view, "secondFactorRequired": true})
	if expect(t, "a new role with it", code, 201, b); !strings.Contains(string(b), `"secondFactorRequired":true`) {
		t.Errorf("new role: %s", b)
	}
	code, b = set(admin, store.RoleMember, view, false)
	expect(t, "switch it off", code, 204, b)
	code, b = e.do(max, "GET", base+"/events", nil)
	expect(t, "member afterwards", code, 200, b)
}

// TestFactorEndsOldAccess checks that what somebody with only the password opened before does not profit from the
// factor the user adds: other sessions end, and a closed club gets no API token.
func TestFactorEndsOldAccess(t *testing.T) {
	t.Parallel()
	e := passkeyEnv{newEnvWith(t, func(s *web.Server) { s.Admin2FA, s.PublicURL = true, passkeyOrigin })}
	tid := e.tenant("Club")
	e.user("anna", tid, store.RoleAdmin)
	e.user("bert", tid, store.RoleAdmin)
	token := map[string]any{"name": "sleeper", "scopes": []string{permissions.ShootersView}, "tenants": []int64{tid}}
	events := fmt.Sprintf("/api/tenants/%d/events", tid)
	for name, add := range map[string]func(c *http.Client){
		"anna": func(c *http.Client) { e.added(c, "anna") },
		"bert": func(c *http.Client) {
			now, _ := web.TOTPCodeForTest(testSecret, time.Now())
			code, b := e.do(c, "PUT", "/api/me/totp", map[string]string{"secret": testSecret, "code": now, "password": "password-bert"})
			expect(t, "authenticator", code, 204, b)
		},
	} {
		user, thief := e.login(name), e.login(name)
		code, b := e.do(thief, "POST", "/api/me/tokens", token)
		expect(t, name+": token for a closed club", code, 403, b)
		code, b = e.do(thief, "POST", "/api/me/tokens", map[string]any{"name": "log", "scopes": []string{permissions.TrainingRead}, "tenants": []int64{}})
		expect(t, name+": token for the training log", code, 201, b)
		add(user)
		code, b = e.do(thief, "GET", "/api/me", nil)
		expect(t, name+": the older session", code, 401, b)
		code, b = e.do(user, "GET", events, nil)
		expect(t, name+": the own session", code, 200, b)
		code, b = e.do(user, "POST", "/api/me/tokens", token)
		expect(t, name+": token with a factor", code, 201, b)
	}
}

// TestSecondFactorEverywhere calls every operation of a club and the live updates as an admin without a second factor,
// with a session and with an API token made earlier: all are refused, and none is once the admin has a factor.
func TestSecondFactorEverywhere(t *testing.T) {
	t.Parallel()
	e := newEnvWith(t, func(s *web.Server) { s.Admin2FA = true })
	ctx := context.Background()
	tid := e.tenant("Club")
	uid := e.user("anna", tid, store.RoleAdmin)
	session := e.login("anna")
	session.Transport = nil
	const secret = "sb_made_before_the_requirement"
	if _, err := e.st.CreateAPIToken(ctx, uid, "old", web.SessionIDForTest(secret), permissions.Scopes(), []int64{tid}, nil); err != nil {
		t.Fatal(err)
	}
	clients := map[string]*http.Client{"session": session, "token": withToken(secret)}
	ops := append(web.ClubOperationsForTest(), web.OperationForTest{Method: "GET", Path: "/api/tenants/{tenantId}/events/{eventId}/live"})
	each := func(check func(what string, code int, closed bool)) {
		t.Helper()
		for name, c := range clients {
			for _, op := range ops {
				var body any
				if op.Method != "GET" && op.Method != "DELETE" {
					body = map[string]any{}
				}
				code, b := e.do(c, op.Method, clubPath(op.Path, tid), body)
				check(fmt.Sprintf("%s: %s %s: %d %s", name, op.Method, op.Path, code, b), code, strings.Contains(string(b), "needs a second factor"))
			}
		}
	}
	each(func(what string, code int, closed bool) {
		if code != 403 || !closed {
			t.Errorf("without a factor: %s", what)
		}
	})
	if _, err := e.st.CreatePasskey(ctx, uid, "key", []byte("key"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	each(func(what string, _ int, closed bool) {
		if closed {
			t.Errorf("with a passkey: %s", what)
		}
	})
}
