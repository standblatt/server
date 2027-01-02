package web

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/i18n"
	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/store"
)

const (
	passkeyTTL = 5 * time.Minute
	// passkeyIPMax is how many passkey logins an address may start, and answer, within loginWindow; a whole club may share one.
	passkeyIPMax = 200
)

// passkeyUser is a user as the webauthn library wants it.
type passkeyUser struct {
	store.User
	credentials []webauthn.Credential
}

// WebAuthnID returns the user handle stored on the key.
func (u passkeyUser) WebAuthnID() []byte { return binary.BigEndian.AppendUint64(nil, uint64(u.ID)) }

// WebAuthnName returns the name the browser shows for the passkey.
func (u passkeyUser) WebAuthnName() string { return u.Name }

// WebAuthnDisplayName returns the same name, accounts have no other.
func (u passkeyUser) WebAuthnDisplayName() string { return u.Name }

// WebAuthnCredentials returns the passkeys of the user.
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

// PasskeyOptions carries the options for the browser's credential API.
type PasskeyOptions struct {
	Body struct {
		Options any `json:"options" doc:"For PublicKeyCredential.parseCreationOptionsFromJSON or parseRequestOptionsFromJSON"`
	}
}

// PasskeyLoginInput is the request of POST /api/auth/passkey.
type PasskeyLoginInput struct {
	Body struct {
		Credential any  `json:"credential" doc:"PublicKeyCredential.toJSON() of navigator.credentials.get"`
		Remember   bool `json:"remember,omitempty" required:"false" doc:"Stay logged in for 90 days instead of 7 days of inactivity (30 at most)"`
	}
}

// webAuthn returns the library set up for the address of this server. Passkeys are bound to its host name.
func (s *Server) webAuthn(ctx context.Context) (*webauthn.WebAuthn, error) {
	u, err := url.Parse(s.link(ctx, ""))
	if err != nil {
		return nil, err
	}
	w, err := webauthn.New(&webauthn.Config{
		RPID: u.Hostname(), RPDisplayName: "Standblatt", RPOrigins: []string{u.Scheme + "://" + u.Host},
		AttestationPreference: protocol.PreferNoAttestation,
		// iOS answers the appid extension for security keys although it was not requested
		ExtensionsUnsolicitedOutputPolicy: protocol.UnsolicitedOutputPolicyIgnore,
	})
	if err != nil {
		s.Log.Warn("passkeys", "err", err)
		return nil, conflict("Passkeys do not work at the address of this server")
	}
	return w, nil
}

// The purposes of a passkey challenge. An answer only counts for what its challenge was made for.
const (
	passkeyAdd    = "add"    // adding a key to the account
	passkeyAlone  = "alone"  // a login with nothing but the key, which must verify the person
	passkeySecond = "second" // the second step of a login whose password was right
)

// passkeyChallenge is what the server keeps of a started registration or login.
type passkeyChallenge struct {
	Purpose string               `json:"purpose"`
	Session webauthn.SessionData `json:"session"`
}

// savePasskeyChallenge keeps a started registration or login until the browser answers.
func (s *Server) savePasskeyChallenge(ctx context.Context, purpose string, sess *webauthn.SessionData) error {
	data, err := json.Marshal(passkeyChallenge{purpose, *sess})
	if err != nil {
		return err
	}
	return s.Store.SavePasskeyChallenge(ctx, sess.Challenge, data, time.Now().Add(passkeyTTL))
}

// takePasskeyChallenge returns the started registration or login an answer belongs to; each challenge works once.
func (s *Server) takePasskeyChallenge(ctx context.Context, challenge string) (passkeyChallenge, error) {
	var c passkeyChallenge
	data, err := s.Store.TakePasskeyChallenge(ctx, challenge)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(data, &c)
}

// passkeyUser returns u with the credential records of all their passkeys.
func (s *Server) passkeyUser(ctx context.Context, u store.User) (passkeyUser, error) {
	records, err := s.Store.PasskeyCredentials(ctx, u.ID)
	if err != nil {
		return passkeyUser{}, err
	}
	user := passkeyUser{User: u, credentials: make([]webauthn.Credential, len(records))}
	for i, r := range records {
		if err := json.Unmarshal(r, &user.credentials[i]); err != nil {
			return passkeyUser{}, err
		}
	}
	return user, nil
}

// askPasskey answers a login whose password was right with 428 and the options for the browser when the user has
// passkeys; the password alone is not enough then. The key need not verify the person here, the password did.
func (s *Server) askPasskey(ctx context.Context, u store.User) error {
	user, err := s.passkeyUser(ctx, u)
	if err != nil || len(user.credentials) == 0 {
		return err
	}
	w, err := s.webAuthn(ctx)
	if err != nil {
		return err
	}
	assertion, sess, err := w.BeginLogin(user, webauthn.WithUserVerification(protocol.VerificationPreferred))
	if err != nil {
		return err
	}
	if err := s.savePasskeyChallenge(ctx, passkeySecond, sess); err != nil {
		return err
	}
	return &apiError{status: http.StatusPreconditionRequired, parts: []domain.Problem{domain.Problemf("Confirm the login with your passkey.")}, passkey: assertion.Response}
}

// passkeyRefused logs why the answer of a key was not accepted and returns the error for the user.
func (s *Server) passkeyRefused(ctx context.Context, err error) error {
	detail := err.Error()
	var pe *protocol.Error
	if errors.As(err, &pe) {
		detail += ": " + pe.DevInfo
	}
	s.Log.Warn("passkey refused", "err", detail, "remote", reqInfo(ctx).ip)
	return unauthorized("The passkey was not accepted. Try again.")
}

// passkeyLogin checks the answer of a key and starts a session. Either the key did everything: it names the user and
// verified the person by PIN or biometrics. Or it is the second step after the password, for the user askPasskey saw.
func (s *Server) passkeyLogin(ctx context.Context, in *PasskeyLoginInput) (*LoginOutput, error) {
	if err := s.checkMaintenance(ctx); err != nil {
		return nil, err
	}
	if err := s.rateLimited(ctx, "passkey:login:ip:"+reqInfo(ctx).ip, loginWindow, passkeyIPMax); err != nil {
		return nil, err
	}
	w, err := s.webAuthn(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in.Body.Credential)
	if err != nil {
		return nil, err
	}
	answer, err := protocol.ParseCredentialRequestResponseBytes(raw)
	if err != nil {
		return nil, invalid("Not an answer of a passkey")
	}
	challenge, err := s.takePasskeyChallenge(ctx, answer.Response.CollectedClientData.Challenge)
	if errors.Is(err, store.ErrNotFound) {
		return nil, s.passkeyRefused(ctx, errors.New("unknown, used or expired challenge"))
	} else if err != nil {
		return nil, err
	}
	owner, err := s.Store.PasskeyOwner(ctx, answer.RawID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, s.passkeyRefused(ctx, errors.New("unknown passkey"))
	} else if err != nil {
		return nil, err
	}
	user, err := s.passkeyUser(ctx, owner)
	if err != nil {
		return nil, err
	}
	var cred *webauthn.Credential
	method := "passkey"
	switch challenge.Purpose {
	case passkeyAlone:
		_, cred, err = w.ValidatePasskeyLogin(func(_, _ []byte) (webauthn.User, error) { return user, nil }, challenge.Session, answer)
	case passkeySecond:
		method = "password+passkey"
		cred, err = w.ValidateLogin(user, challenge.Session, answer)
	default:
		err = errors.New("the challenge is not for a login")
	}
	if err != nil {
		return nil, s.passkeyRefused(ctx, err)
	}
	if cred.Authenticator.CloneWarning {
		return nil, s.passkeyRefused(ctx, errors.New("signature counter went backwards, the key may be a copy"))
	}
	data, err := json.Marshal(cred)
	if err != nil {
		return nil, err
	}
	err = s.Store.UsePasskey(ctx, cred.ID, data, cred.Authenticator.SignCount)
	if errors.Is(err, store.ErrNotFound) {
		return nil, s.passkeyRefused(ctx, errors.New("removed meanwhile, or another login with this counter came first"))
	} else if err != nil {
		return nil, err
	}
	return s.startSession(ctx, user.User, in.Body.Remember, method)
}

// noAuthenticator refuses passkeys while an authenticator app protects the login; an account has one or the other.
func (s *Server) noAuthenticator(ctx context.Context, userID int64) error {
	secret, _, err := s.Store.TOTP(ctx, userID)
	if err == nil && s.TOTP && secret != "" {
		err = conflict("An authenticator app already protects the login; switch it off first")
	}
	return err
}

// factorAdded tells the user by mail about a new passkey or authenticator app, so a foreign one does not go unnoticed.
// The callers end the other sessions: one opened with the password alone must not profit from the new factor.
func (s *Server) factorAdded(ctx context.Context, u store.User, subject, text string) {
	a, err := s.Store.GetAccount(ctx, u.ID)
	if err != nil {
		s.Log.Error("second factor mail", "err", err)
		return
	}
	if !a.EmailVerified {
		return
	}
	l := mailLang(ctx, u.Locale)
	err = s.mail(ctx, mail.Message{To: a.Email, Subject: subject, Parts: []mail.Part{
		mail.P(greeting(l, u.Name)),
		mail.P(text),
		mail.P(i18n.T(l, "Was it not you? Set a new password with this link first. Then ask the operator of the platform to reset your second factor: that removes it and logs out every device.")),
		mail.P(i18n.T(l, "Your other devices were logged out, but API tokens keep working: check in your account that you know all of them.")),
		mail.Button(i18n.T(l, "Choose a new password"), s.link(ctx, "/forgot-password")),
	}})
	if err != nil {
		s.Log.Error("second factor mail", "err", err)
	}
}

// registerPasskeys registers the login with a passkey or security key and the endpoints that manage the own ones.
func (s *Server) registerPasskeys(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "passkey-login-options", Method: http.MethodPost, Path: "/api/auth/passkey/options", Tags: []string{"auth"},
		Summary: "Start a login with a passkey or security key",
	}, func(ctx context.Context, _ *struct{}) (*PasskeyOptions, error) {
		if err := s.rateLimited(ctx, "passkey:options:ip:"+reqInfo(ctx).ip, loginWindow, passkeyIPMax); err != nil {
			return nil, err
		}
		w, err := s.webAuthn(ctx)
		if err != nil {
			return nil, err
		}
		assertion, sess, err := w.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			return nil, err
		}
		out := &PasskeyOptions{}
		out.Body.Options = assertion.Response
		return out, s.savePasskeyChallenge(ctx, passkeyAlone, sess)
	})

	huma.Register(api, huma.Operation{
		OperationID: "passkey-login", Method: http.MethodPost, Path: "/api/auth/passkey", Tags: []string{"auth"},
		Summary: "Log in with a passkey or security key and start a session",
	}, s.passkeyLogin)

	huma.Register(api, huma.Operation{
		OperationID: "list-passkeys", Method: http.MethodGet, Path: "/api/me/passkeys", Tags: []string{"auth"},
		Summary: "The passkeys and security keys of the logged-in user",
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body []store.Passkey }, error) {
		u, err := currentUser(ctx)
		if err != nil {
			return nil, err
		}
		list, err := s.Store.ListPasskeys(ctx, u.ID)
		return &struct{ Body []store.Passkey }{list}, err
	})

	type optionsIn struct {
		Body struct {
			Password string `json:"password" minLength:"1"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "passkey-options", Method: http.MethodPost, Path: "/api/me/passkeys/options", Tags: []string{"auth"},
		Summary: "Start adding a passkey or security key; needs the password",
	}, func(ctx context.Context, in *optionsIn) (*PasskeyOptions, error) {
		u, err := s.checkPassword(ctx, in.Body.Password)
		if err != nil {
			return nil, err
		}
		if err := s.noAuthenticator(ctx, u.ID); err != nil {
			return nil, err
		}
		w, err := s.webAuthn(ctx)
		if err != nil {
			return nil, err
		}
		user, err := s.passkeyUser(ctx, u)
		if err != nil {
			return nil, err
		}
		creation, sess, err := w.BeginRegistration(user,
			webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
				ResidentKey: protocol.ResidentKeyRequirementRequired, RequireResidentKey: protocol.ResidentKeyRequired(),
				UserVerification: protocol.VerificationRequired,
			}),
			webauthn.WithExclusions(webauthn.Credentials(user.credentials).CredentialDescriptors()))
		if err != nil {
			return nil, err
		}
		out := &PasskeyOptions{}
		out.Body.Options = creation.Response
		return out, s.savePasskeyChallenge(ctx, passkeyAdd, sess)
	})

	type createIn struct {
		Body struct {
			Name       string `json:"name" minLength:"1" maxLength:"100"`
			Credential any    `json:"credential" doc:"PublicKeyCredential.toJSON() of navigator.credentials.create"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "create-passkey", Method: http.MethodPost, Path: "/api/me/passkeys", Tags: []string{"auth"},
		Summary: "Add the passkey or security key the browser created", DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *createIn) (*struct{ Body store.Passkey }, error) {
		u, err := currentUser(ctx)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSpace(in.Body.Name)
		if name == "" {
			return nil, invalid("Name is required")
		}
		if err := s.noAuthenticator(ctx, u.ID); err != nil {
			return nil, err
		}
		w, err := s.webAuthn(ctx)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(in.Body.Credential)
		if err != nil {
			return nil, err
		}
		answer, err := protocol.ParseCredentialCreationResponseBytes(raw)
		if err != nil {
			return nil, invalid("Not an answer of a passkey")
		}
		challenge, err := s.takePasskeyChallenge(ctx, answer.Response.CollectedClientData.Challenge)
		if errors.Is(err, store.ErrNotFound) {
			return nil, gone("This took too long. Start again.")
		} else if err != nil {
			return nil, err
		}
		cred, err := w.CreateCredential(passkeyUser{User: u}, challenge.Session, answer)
		if err != nil || challenge.Purpose != passkeyAdd {
			s.Log.Warn("passkey not added", "user", u.Name, "err", err)
			return nil, invalid("The passkey could not be added")
		}
		data, err := json.Marshal(cred)
		if err != nil {
			return nil, err
		}
		p, err := s.Store.CreatePasskey(ctx, u.ID, name, cred.ID, data)
		if errors.Is(err, store.ErrExists) {
			return nil, invalid("The passkey could not be added")
		} else if err != nil {
			return nil, err
		}
		s.Log.Info("passkey added", "user", u.Name)
		l := mailLang(ctx, u.Locale)
		s.factorAdded(ctx, u, i18n.T(l, "New passkey in your Standblatt account"),
			i18n.Tf(l, "the passkey or security key “%s” was added to your account. It can log in without your password.", name))
		return &struct{ Body store.Passkey }{p}, s.endOtherSessions(ctx, u.ID)
	})

	type deleteIn struct {
		ID   int64 `path:"id"`
		Body struct {
			Password string `json:"password" minLength:"1"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "delete-passkey", Method: http.MethodDelete, Path: "/api/me/passkeys/{id}", Tags: []string{"auth"},
		Summary: "Remove a passkey or security key and end the other sessions; needs the password", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *deleteIn) (*struct{}, error) {
		u, err := s.checkPassword(ctx, in.Body.Password)
		if err != nil {
			return nil, err
		}
		if err := s.Store.DeletePasskey(ctx, u.ID, in.ID); err != nil {
			return nil, notFound(err, "Passkey not found")
		}
		// whoever holds a lost key may be logged in with it
		if err := s.endOtherSessions(ctx, u.ID); err != nil {
			return nil, err
		}
		s.Log.Info("passkey removed", "user", u.Name)
		return nil, nil
	})
}
