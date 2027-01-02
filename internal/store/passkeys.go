package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Passkey is a passkey or security key of a user as the account page lists it.
type Passkey struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// ListPasskeys returns the passkeys of the user, oldest first.
func (s *Store) ListPasskeys(ctx context.Context, userID int64) ([]Passkey, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, created_at, last_used_at FROM passkeys WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Passkey])
}

// PasskeyCredentials returns the credential records (JSON) of the user's passkeys.
func (s *Store) PasskeyCredentials(ctx context.Context, userID int64) ([][]byte, error) {
	rows, err := s.pool.Query(ctx, `SELECT credential FROM passkeys WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[[]byte])
}

// CreatePasskey stores a new passkey of the user with its credential record (JSON).
func (s *Store) CreatePasskey(ctx context.Context, userID int64, name string, credentialID, credential []byte) (Passkey, error) {
	p := Passkey{Name: name}
	err := s.pool.QueryRow(ctx, `INSERT INTO passkeys (user_id, name, credential_id, credential) VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`, userID, name, credentialID, credential).Scan(&p.ID, &p.CreatedAt)
	return p, mapErr(err)
}

// DeletePasskey removes a passkey of the user.
func (s *Store) DeletePasskey(ctx context.Context, userID, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM passkeys WHERE user_id = $1 AND id = $2`, userID, id))
}

// DeleteUserPasskeys removes every passkey of the user (the operator resets the second factor).
func (s *Store) DeleteUserPasskeys(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM passkeys WHERE user_id = $1`, userID)
	return err
}

// PasskeyOwner finds the user of a credential ID; ErrNotFound when nobody has it.
func (s *Store) PasskeyOwner(ctx context.Context, credentialID []byte) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `SELECT u.id, u.name, u.locale, u.created_at
		FROM passkeys p JOIN users u ON u.id = p.user_id WHERE p.credential_id = $1`, credentialID).
		Scan(&u.ID, &u.Name, &u.Locale, &u.CreatedAt)
	return u, mapErr(err)
}

// UsePasskey records a login with a passkey and its new credential record. ErrNotFound when the passkey was removed or
// another login with the same or a higher signature counter came first, which is how a copied key shows; keys that do
// not count always send 0.
func (s *Store) UsePasskey(ctx context.Context, credentialID, credential []byte, signCount uint32) error {
	return affected(s.pool.Exec(ctx, `UPDATE passkeys SET credential = $2, last_used_at = now() WHERE credential_id = $1
		AND ($3 = 0 OR coalesce((credential #>> '{authenticator,signCount}')::bigint, 0) < $3)`, credentialID, credential, int64(signCount)))
}

// SavePasskeyChallenge keeps the session data (JSON) of a started registration or login.
func (s *Store) SavePasskeyChallenge(ctx context.Context, challenge string, data []byte, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO passkey_challenges (challenge, data, expires_at) VALUES ($1, $2, $3)`, challenge, data, expiresAt)
	return err
}

// TakePasskeyChallenge returns the session data of an open challenge and removes it; ErrNotFound when it was used or has expired.
func (s *Store) TakePasskeyChallenge(ctx context.Context, challenge string) ([]byte, error) {
	var data []byte
	err := s.pool.QueryRow(ctx, `DELETE FROM passkey_challenges WHERE challenge = $1 AND expires_at > now() RETURNING data`, challenge).Scan(&data)
	return data, mapErr(err)
}

// DeleteExpiredPasskeyChallenges removes challenges nobody answered in time.
func (s *Store) DeleteExpiredPasskeyChallenges(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM passkey_challenges WHERE expires_at <= now()`)
	return err
}

// HasSecondFactor reports whether the user has a passkey or, where totp allows it, an authenticator app.
func (s *Store) HasSecondFactor(ctx context.Context, userID int64, totp bool) (bool, error) {
	var has bool
	err := s.pool.QueryRow(ctx, `SELECT ($2 AND totp_secret IS NOT NULL) OR EXISTS (SELECT 1 FROM passkeys WHERE user_id = $1)
		FROM users WHERE id = $1`, userID, totp).Scan(&has)
	return has, mapErr(err)
}
