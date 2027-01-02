package web_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"

	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/web"
)

const (
	keyUP = 0x01 // the person touched the key
	keyUV = 0x04 // and gave the PIN
	keyAT = 0x40 // the answer carries a new credential
)

var b64 = base64.RawURLEncoding

// softKey is a security key in software.
type softKey struct {
	t      *testing.T
	origin string
	id     []byte
	key    *ecdsa.PrivateKey
	user   string
	count  uint32
	flags  byte
	appID  bool           // iOS answers the appid extension although nobody asked for it
	client map[string]any // overrides what the browser would say
}

// newSoftKey returns a key for the origin whose holder gives the PIN.
func newSoftKey(t *testing.T, origin string) *softKey {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	rand.Read(id)
	return &softKey{t: t, origin: origin, id: id, key: key, flags: keyUP | keyUV}
}

// keyOptions is the part of the server's options the key needs.
type keyOptions struct {
	Options struct {
		Challenge, RPID    string
		RP, User           struct{ ID string }
		ExcludeCredentials []struct{ ID string }
	}
}

// clientData returns what the browser signs for the challenge.
func (k *softKey) clientData(kind, challenge string) []byte {
	data := map[string]any{"type": kind, "challenge": challenge, "origin": k.origin, "crossOrigin": false}
	maps.Copy(data, k.client)
	b, _ := json.Marshal(data)
	return b
}

// authData returns the authenticator data for a host name with the next counter.
func (k *softKey) authData(rpID string, flags byte) []byte {
	h := sha256.Sum256([]byte(rpID))
	k.count++
	return binary.BigEndian.AppendUint32(append(h[:], flags), k.count)
}

// create answers registration options like navigator.credentials.create.
func (k *softKey) create(o keyOptions) map[string]any {
	k.user = o.Options.User.ID
	point, err := k.key.PublicKey.Bytes()
	if err != nil {
		k.t.Fatal(err)
	}
	pub, err := webauthncbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		k.t.Fatal(err)
	}
	data := append(k.authData(o.Options.RP.ID, k.flags|keyAT), make([]byte, 16)...)
	data = append(binary.BigEndian.AppendUint16(data, uint16(len(k.id))), k.id...)
	att, err := webauthncbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": append(data, pub...)})
	if err != nil {
		k.t.Fatal(err)
	}
	return map[string]any{"id": b64.EncodeToString(k.id), "rawId": b64.EncodeToString(k.id), "type": "public-key", "response": map[string]any{
		"clientDataJSON": b64.EncodeToString(k.clientData("webauthn.create", o.Options.Challenge)), "attestationObject": b64.EncodeToString(att),
	}, "clientExtensionResults": map[string]any{"credProps": map[string]any{"rk": true}}}
}

// get answers login options like navigator.credentials.get.
func (k *softKey) get(o keyOptions) map[string]any {
	client, auth := k.clientData("webauthn.get", o.Options.Challenge), k.authData(o.Options.RPID, k.flags)
	h := sha256.Sum256(client)
	h = sha256.Sum256(append(auth[:len(auth):len(auth)], h[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, k.key, h[:])
	if err != nil {
		k.t.Fatal(err)
	}
	return map[string]any{"id": b64.EncodeToString(k.id), "rawId": b64.EncodeToString(k.id), "type": "public-key", "response": map[string]any{
		"clientDataJSON": b64.EncodeToString(client), "authenticatorData": b64.EncodeToString(auth), "signature": b64.EncodeToString(sig), "userHandle": k.user,
	}, "clientExtensionResults": map[string]any{"appid": k.appID}}
}

// passkeyOrigin is the address the test servers for passkeys think they have.
const passkeyOrigin = "https://standblatt.test"

// passkeyEnv is a test server with the calls of the passkey API.
type passkeyEnv struct{ *env }

// options calls an endpoint that starts a registration or login.
func (e passkeyEnv) options(c *http.Client, path string, body any) (o keyOptions) {
	e.t.Helper()
	code, b := e.do(c, "POST", path, body)
	expect(e.t, path, code, 200, b)
	if err := json.Unmarshal(b, &o); err != nil || o.Options.Challenge == "" {
		e.t.Fatalf("options: %v %s", err, b)
	}
	return o
}

// start starts adding a passkey to the account of name.
func (e passkeyEnv) start(c *http.Client, name string) keyOptions {
	e.t.Helper()
	return e.options(c, "/api/me/passkeys/options", map[string]string{"password": "password-" + name})
}

// add sends the answer of a key that is to be added.
func (e passkeyEnv) add(c *http.Client, answer any) (int, []byte) {
	return e.do(c, "POST", "/api/me/passkeys", map[string]any{"name": " YubiKey ", "credential": answer})
}

// added adds a new key to the account of name and returns it with its ID.
func (e passkeyEnv) added(c *http.Client, name string) (*softKey, int64) {
	e.t.Helper()
	key := newSoftKey(e.t, passkeyOrigin)
	code, b := e.add(c, key.create(e.start(c, name)))
	expect(e.t, "add a key for "+name, code, 201, b)
	var p struct{ ID int64 }
	json.Unmarshal(b, &p)
	return key, p.ID
}

// loginOptions starts a login.
func (e passkeyEnv) loginOptions() keyOptions {
	e.t.Helper()
	return e.options(e.client(), "/api/auth/passkey/options", nil)
}

// answer sends the answer of a key to log in and returns the client, which then has the session.
func (e passkeyEnv) answer(answer any) (*http.Client, int, []byte) {
	c := e.client()
	code, b := e.do(c, "POST", "/api/auth/passkey", map[string]any{"credential": answer})
	return c, code, b
}

// TestPasskeys adds a security key, logs in with it and checks what the server refuses.
func TestPasskeys(t *testing.T) {
	t.Parallel()
	const origin = passkeyOrigin
	e := passkeyEnv{newEnvWith(t, func(s *web.Server) { s.PublicURL = origin })}
	tid := e.tenant("Club")
	annaID := e.user("anna", tid, "admin")
	e.user("bert", tid, "admin")
	anna, bert := e.login("anna"), e.login("bert")

	code, b := e.do(anna, "POST", "/api/me/passkeys/options", map[string]string{"password": "nope"})
	expect(t, "add with a wrong password", code, 403, b)
	code, b = e.add(bert, newSoftKey(t, origin).create(e.start(anna, "anna")))
	expect(t, "answer for another user", code, 422, b)
	noPIN := newSoftKey(t, origin)
	noPIN.flags = keyUP
	code, b = e.add(anna, noPIN.create(e.start(anna, "anna")))
	expect(t, "add without the PIN", code, 422, b)
	code, b = e.add(anna, newSoftKey(t, "https://evil.test").create(e.start(anna, "anna")))
	expect(t, "add from another site", code, 422, b)

	key := newSoftKey(t, origin)
	o := e.start(anna, "anna")
	code, b = e.add(anna, key.create(o))
	expect(t, "add", code, 201, b)
	var created struct {
		ID   int64
		Name string
	}
	json.Unmarshal(b, &created)
	if created.Name != "YubiKey" {
		t.Errorf("created: %s", b)
	}
	code, b = e.add(anna, key.create(o))
	expect(t, "add with a used challenge", code, 410, b)
	if got := e.start(anna, "anna").Options.ExcludeCredentials; len(got) != 1 || got[0].ID != b64.EncodeToString(key.id) {
		t.Errorf("exclude: %v", got)
	}

	o = e.loginOptions()
	c, code, b := e.answer(key.get(o))
	expect(t, "login", code, 200, b)
	code, b = e.do(c, "GET", "/api/me", nil)
	expect(t, "me", code, 200, b)
	var me web.Me
	json.Unmarshal(b, &me)
	if me.User.ID != annaID {
		t.Errorf("logged in as %s", b)
	}
	_, code, b = e.answer(key.get(o))
	expect(t, "login with a used challenge", code, 401, b)
	_, code, b = e.answer(key.get(e.start(anna, "anna")))
	expect(t, "login with a registration challenge", code, 401, b)

	refuse := func(what string, change func(k *softKey)) {
		t.Helper()
		k := *key
		change(&k)
		_, code, b := e.answer(k.get(e.loginOptions()))
		expect(t, what, code, 401, b)
	}
	refuse("login without the PIN", func(k *softKey) { k.flags = keyUP })
	refuse("login from another site", func(k *softKey) { k.origin = "https://evil.test" })
	refuse("login with an unknown key", func(k *softKey) { k.id = newSoftKey(t, origin).id })
	refuse("login with a wrong signature", func(k *softKey) { k.key = newSoftKey(t, origin).key })
	refuse("login as somebody else", func(k *softKey) { k.user = b64.EncodeToString(make([]byte, 8)) })
	refuse("login with a copied key", func(k *softKey) { k.count = 0 })

	code, b = e.do(anna, "GET", "/api/me/passkeys", nil)
	expect(t, "list", code, 200, b)
	var list []struct{ LastUsedAt *string }
	if json.Unmarshal(b, &list); len(list) != 1 || list[0].LastUsedAt == nil {
		t.Errorf("list: %s", b)
	}
	path := "/api/me/passkeys/" + strconv.FormatInt(created.ID, 10)
	code, b = e.do(bert, "DELETE", path, map[string]string{"password": "password-bert"})
	expect(t, "delete a foreign passkey", code, 404, b)
	code, b = e.do(anna, "DELETE", path, map[string]string{"password": "nope"})
	expect(t, "delete with a wrong password", code, 403, b)
	code, b = e.do(anna, "DELETE", path, map[string]string{"password": "password-anna"})
	expect(t, "delete", code, 204, b)
	code, b = e.do(c, "GET", "/api/me", nil)
	expect(t, "session opened with the removed key", code, 401, b)
	code, b = e.do(anna, "GET", "/api/me", nil)
	expect(t, "session that removed the key", code, 200, b)
	_, code, b = e.answer(key.get(e.loginOptions()))
	expect(t, "login with a removed key", code, 401, b)
}

// second logs in with the password and returns the options for the passkey the server then asks for.
func (e passkeyEnv) second(name string) (o keyOptions) {
	e.t.Helper()
	code, b := e.do(e.client(), "POST", "/api/auth/login", map[string]string{"name": name, "password": "password-" + name})
	expect(e.t, "password of a user with passkeys", code, 428, b)
	var problem struct {
		Errors []struct {
			Location string
			Value    json.RawMessage
		}
	}
	json.Unmarshal(b, &problem)
	if len(problem.Errors) != 1 || problem.Errors[0].Location != "passkey" || json.Unmarshal(problem.Errors[0].Value, &o.Options) != nil || o.Options.Challenge == "" {
		e.t.Fatalf("428 without options: %s", b)
	}
	return o
}

// TestPasskeySecondStep checks that the password alone never logs in a user with passkeys, and that only the own key
// finishes the login. A user has an authenticator app or passkeys, never both.
func TestPasskeySecondStep(t *testing.T) {
	t.Parallel()
	box := make(mailbox, 10)
	e := passkeyEnv{newEnvWith(t, func(s *web.Server) {
		s.PublicURL = passkeyOrigin
		s.SendMail = func(_ context.Context, m mail.Message) error { box <- m; return nil }
	})}
	tid := e.tenant("Club")
	annaID := e.user("anna", tid, "admin")
	e.user("eve", tid, "admin")
	e.user("otto", tid, "admin")
	anna, eve, otto := e.login("anna"), e.login("eve"), e.login("otto")
	key, id := e.added(anna, "anna")
	foreign, _ := e.added(eve, "eve")

	code, b := e.do(e.client(), "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "wrong"})
	if expect(t, "wrong password", code, 401, b); strings.Contains(string(b), "challenge") {
		t.Errorf("a wrong password shows the user's keys: %s", b)
	}
	code, b = e.do(e.client(), "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "password-anna", "code": "123456"})
	expect(t, "a made-up code does not replace the key", code, 428, b)

	touch := *key
	touch.flags = keyUP
	o := e.second("anna")
	c, code, b := e.answer(touch.get(o))
	expect(t, "password and a touch", code, 200, b)
	code, b = e.do(c, "GET", "/api/me", nil)
	expect(t, "me", code, 200, b)
	key.count = touch.count
	_, code, b = e.answer(key.get(o))
	expect(t, "the same challenge again", code, 401, b)

	_, code, b = e.answer(foreign.get(e.second("anna")))
	expect(t, "key of somebody else", code, 401, b)
	foreign.user = ""
	_, code, b = e.answer(foreign.get(e.second("anna")))
	expect(t, "key of somebody else without a user handle", code, 401, b)
	foreign.user = key.user
	_, code, b = e.answer(foreign.get(e.second("anna")))
	expect(t, "key of somebody else with the own user handle", code, 401, b)
	untouched := *key
	untouched.flags = 0
	_, code, b = e.answer(untouched.get(e.second("anna")))
	expect(t, "key not touched", code, 401, b)

	o = e.second("anna")
	o.Options.RP.ID, o.Options.User.ID = o.Options.RPID, key.user
	code, b = e.add(anna, newSoftKey(t, passkeyOrigin).create(o))
	expect(t, "add a key with the challenge of a login", code, 422, b)

	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	totp := func(user string) map[string]string {
		v, _ := web.TOTPCodeForTest(secret, time.Now())
		return map[string]string{"secret": secret, "code": v, "password": "password-" + user}
	}
	code, b = e.do(anna, "PUT", "/api/me/totp", totp("anna"))
	expect(t, "authenticator next to a passkey", code, 409, b)
	started := newSoftKey(t, passkeyOrigin).create(e.start(otto, "otto"))
	code, b = e.do(otto, "PUT", "/api/me/totp", totp("otto"))
	expect(t, "authenticator", code, 204, b)
	code, b = e.add(otto, started)
	expect(t, "passkey started before the authenticator", code, 409, b)
	code, b = e.do(otto, "POST", "/api/me/passkeys/options", map[string]string{"password": "password-otto"})
	expect(t, "passkey next to an authenticator", code, 409, b)

	code, b = e.do(anna, "DELETE", "/api/me/passkeys/"+strconv.FormatInt(id, 10), map[string]string{"password": "password-anna"})
	expect(t, "remove the last key", code, 204, b)
	anna = e.login("anna")

	if err := e.st.SetUserEmail(t.Context(), annaID, "anna@example.org", true); err != nil {
		t.Fatal(err)
	}
	key, _ = e.added(anna, "anna")
	box.next(t)
	code, b = e.do(e.client(), "POST", "/api/auth/forgot", map[string]string{"email": "anna@example.org"})
	expect(t, "forgot password", code, 204, b)
	code, b = e.do(e.client(), "POST", "/api/auth/reset", map[string]string{"token": box.token(t), "password": "password-by-mail"})
	expect(t, "reset by mail", code, 204, b)
	code, b = e.do(e.client(), "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "password-by-mail"})
	expect(t, "the mailbox alone does not get around the key", code, 428, b)
	_, code, b = e.answer(key.get(e.loginOptions()))
	expect(t, "the key still works after the reset", code, 200, b)
}
