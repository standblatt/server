package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/web"
)

// manyAddresses sends every request from another client address, so rate limits do not hide what a test looks for.
type manyAddresses struct{ n atomic.Uint32 }

// RoundTrip implements http.RoundTripper.
func (m *manyAddresses) RoundTrip(r *http.Request) (*http.Response, error) {
	n := m.n.Add(1)
	r.Header.Set("X-Forwarded-For", fmt.Sprintf("10.%d.%d.%d", n>>16&255, n>>8&255, n&255))
	return http.DefaultTransport.RoundTrip(r)
}

// with returns a copy of a key's answer with one field of its response replaced.
func with(answer map[string]any, field string, value any) map[string]any {
	out, resp := maps.Clone(answer), maps.Clone(answer["response"].(map[string]any))
	resp[field] = value
	out["response"] = resp
	return out
}

// TestPasskeyAttacks tries to log in, or to take over an account, without the key of its owner.
func TestPasskeyAttacks(t *testing.T) {
	t.Parallel()
	log, box := &auditLog{}, make(mailbox, 10)
	e := passkeyEnv{newEnvWith(t, func(s *web.Server) {
		s.PublicURL, s.TrustProxy = passkeyOrigin, true
		s.Log = slog.New(slog.NewJSONHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
		s.SendMail = func(_ context.Context, m mail.Message) error { box <- m; return nil }
	})}
	tid := e.tenant("Club")
	annaID := e.user("anna", tid, "admin")
	e.user("eve", tid, "staff")
	if err := e.st.SetUserEmail(t.Context(), annaID, "anna@example.org", true); err != nil {
		t.Fatal(err)
	}
	anna, eve := e.login("anna"), e.login("eve")
	key, _ := e.added(anna, "anna")
	if m := box.next(t); m.To != "anna@example.org" || !strings.Contains(m.Text(), "YubiKey") || !strings.Contains(m.Text(), passkeyOrigin+"/forgot-password") {
		t.Errorf("mail about the new key: %+v", m)
	}
	addresses := &manyAddresses{}
	fresh := func() *http.Client { c := e.client(); c.Transport = addresses; return c }
	options := func() keyOptions { t.Helper(); return e.options(fresh(), "/api/auth/passkey/options", nil) }
	send := func(answer any) (int, []byte) {
		return e.do(fresh(), "POST", "/api/auth/passkey", map[string]any{"credential": answer})
	}

	t.Run("every changed byte", func(t *testing.T) {
		probe := key.get(options())
		for _, field := range []string{"clientDataJSON", "authenticatorData", "signature", "userHandle"} {
			raw, _ := b64.DecodeString(probe["response"].(map[string]any)[field].(string))
			for i := range len(raw) - 2 {
				answer := key.get(options())
				raw, _ := b64.DecodeString(answer["response"].(map[string]any)[field].(string))
				raw[i] ^= 1
				if code, b := send(with(answer, field, b64.EncodeToString(raw))); code != 401 && code != 422 {
					t.Errorf("%s with byte %d changed: %d %s", field, i, code, b)
				}
			}
		}
	})

	t.Run("forged answers", func(t *testing.T) {
		viaAppID := func(answer map[string]any) map[string]any {
			answer["clientExtensionResults"] = map[string]any{"appid": true}
			return answer
		}
		sign := func(client map[string]any, rpID string, flags byte) map[string]any {
			o := options()
			o.Options.RPID = rpID
			k := *key
			k.count, k.flags = key.count+1000, flags
			k.client = client
			return k.get(o)
		}
		for name, answer := range map[string]any{
			"host name of another site": sign(nil, "evil.test", keyUP|keyUV),
			"another site as app ID":    viaAppID(sign(nil, "https://evil.test", keyUP|keyUV)),
			"parent domain":             sign(nil, "test", keyUP|keyUV),
			"frame of another site":     sign(map[string]any{"crossOrigin": true, "topOrigin": "https://evil.test"}, "standblatt.test", keyUP|keyUV),
			"registration as login":     sign(map[string]any{"type": "webauthn.create"}, "standblatt.test", keyUP|keyUV),
			"subdomain":                 sign(map[string]any{"origin": "https://evil.standblatt.test"}, "standblatt.test", keyUP|keyUV),
			"without TLS":               sign(map[string]any{"origin": "http://standblatt.test"}, "standblatt.test", keyUP|keyUV),
			"own challenge":             sign(map[string]any{"challenge": b64.EncodeToString(bytes.Repeat([]byte{1}, 32))}, "standblatt.test", keyUP|keyUV),
			"empty challenge":           sign(map[string]any{"challenge": ""}, "standblatt.test", keyUP|keyUV),
			"not touched":               sign(nil, "standblatt.test", keyUV),
			"without user handle":       with(sign(nil, "standblatt.test", keyUP|keyUV), "userHandle", ""),
			"nothing":                   nil, "text": "x", "list": []int{1}, "empty": map[string]any{},
			"deep": json.RawMessage(strings.Repeat("[", 5000) + strings.Repeat("]", 5000)),
		} {
			if code, b := send(answer); code != 401 && code != 422 && code != 400 {
				t.Errorf("%s: %d %s", name, code, b)
			}
		}
		// the same forging without a lie works, so the refusals above have the reason they claim
		code, b := send(sign(nil, "standblatt.test", keyUP|keyUV))
		expect(t, "honest answer", code, 200, b)
		key.count += 2000
	})

	// race sends the answers at the same time and returns how many logged in.
	race := func(answers ...any) int {
		var ok atomic.Int32
		var wg sync.WaitGroup
		for _, a := range answers {
			wg.Go(func() {
				if code, _ := send(a); code == 200 {
					ok.Add(1)
				}
			})
		}
		wg.Wait()
		return int(ok.Load())
	}
	t.Run("replay and copies at the same time", func(t *testing.T) {
		one := key.get(options())
		if n := race(one, one, one, one, one, one, one, one); n != 1 {
			t.Errorf("one answer logged in %d times", n)
		}
		var copies []any
		for range 8 {
			k := *key
			copies = append(copies, k.get(options()))
		}
		key.count++
		if n := race(copies...); n != 1 {
			t.Errorf("%d copies with the same counter logged in", n)
		}
	})

	t.Run("taking over a credential ID", func(t *testing.T) {
		fake := newSoftKey(t, passkeyOrigin)
		fake.id = key.id
		code, b := e.add(eve, fake.create(e.start(eve, "eve")))
		expect(t, "add the ID of a foreign key", code, 422, b)
		code, b = e.add(eve, newSoftKey(t, passkeyOrigin).create(e.start(anna, "anna")))
		expect(t, "add with the options of another user", code, 422, b)
		own, _ := e.added(eve, "eve")
		own.user = key.user
		code, b = send(own.get(options()))
		expect(t, "own key with a foreign user handle", code, 401, b)
		code, b = send(key.get(options()))
		expect(t, "the owner's login", code, 200, b)
	})

	t.Run("expired challenge", func(t *testing.T) {
		answer := key.get(options())
		conn, err := pgx.Connect(t.Context(), e.st.ConnString())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close(context.Background())
		if _, err := conn.Exec(t.Context(), `UPDATE passkey_challenges SET expires_at = now() - interval '1 second'`); err != nil {
			t.Fatal(err)
		}
		code, b := send(answer)
		expect(t, "login after the time is up", code, 401, b)
	})

	t.Run("other credentials and other sites", func(t *testing.T) {
		code, b := e.do(anna, "POST", "/api/me/tokens", map[string]any{"name": "x", "scopes": []string{"training:read", "training:write"}, "expiresInDays": 30})
		expect(t, "create a token", code, 201, b)
		var tok struct{ Token string }
		json.Unmarshal(b, &tok)
		request := func(c *http.Client, method, path, body string, header ...string) int {
			r, _ := http.NewRequest(method, e.srv.URL+path, strings.NewReader(body))
			for i := 0; i < len(header); i += 2 {
				r.Header.Set(header[i], header[i+1])
			}
			resp, err := c.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			return resp.StatusCode
		}
		for _, call := range [][3]string{
			{"GET", "/api/me/passkeys"}, {"DELETE", "/api/me/passkeys/1", `{"password":"password-anna"}`}, {"POST", "/api/auth/passkey/options"},
			{"POST", "/api/me/passkeys/options", `{"password":"password-anna"}`}, {"POST", "/api/me/passkeys", `{"name":"x","credential":{}}`},
		} {
			for _, secret := range []string{tok.Token, "sh_" + strings.Repeat("0", 40)} {
				open := call[1] == "/api/auth/passkey/options" && secret != tok.Token // anybody may start a login
				if code := request(e.client(), call[0], call[1], call[2], "Authorization", "Bearer "+secret, "Content-Type", "application/json"); code != 403 && code != 401 && !open {
					t.Errorf("%s %s with %.3s: %d", call[0], call[1], secret, code)
				}
			}
			if code := request(anna, call[0], call[1], call[2], "Origin", "https://evil.test", "Sec-Fetch-Site", "cross-site"); call[0] != "GET" && code != 403 {
				t.Errorf("%s %s from another site: %d", call[0], call[1], code)
			}
		}
	})

	t.Run("maintenance", func(t *testing.T) {
		if err := e.st.SetMaintenance(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		code, b := send(key.get(options()))
		expect(t, "login during maintenance", code, 503, b)
		if err := e.st.SetMaintenance(t.Context(), false); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("flooding", func(t *testing.T) {
		last := 0
		for range 201 {
			_, last, _ = e.answer(map[string]any{})
		}
		if last != 429 {
			t.Errorf("answer 201 from one address: %d", last)
		}
		c := e.client()
		code, b := e.do(c, "POST", "/api/auth/login", map[string]string{"name": "anna", "password": "password-anna"})
		expect(t, "the password login from there still works", code, 428, b)
	})

	t.Run("log", func(t *testing.T) {
		answer := key.get(options())
		code, b := send(answer)
		expect(t, "login", code, 200, b)
		time.Sleep(50 * time.Millisecond)
		_, text := log.take(t, "")
		resp := answer["response"].(map[string]any)
		for _, secret := range []string{"password-anna", resp["signature"].(string), resp["clientDataJSON"].(string)} {
			if strings.Contains(text, secret) {
				t.Errorf("the log contains %q", secret)
			}
		}
		if !strings.Contains(text, `"method":"passkey"`) {
			t.Error("the log does not tell how the user logged in")
		}
	})
}
