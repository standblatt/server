package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/standblatt/server/internal/domain"
)

// RankingTarget is what the code of a result sheet leads to: the shooter with all their entries in the event.
type RankingTarget struct {
	TenantID  int64
	EventID   int64
	ShooterID int64
	EntryIDs  []int64
	Firstname string
	Lastname  string
	License   string
	Category  domain.AgeCategory
}

// RankingCode returns the code of a registration's public ranking, made up on the first call and the same ever after.
func (s *Store) RankingCode(ctx context.Context, tenantID, registrationID int64) (string, error) {
	b := make([]byte, 16)
	rand.Read(b)
	if _, err := s.pool.Exec(ctx, `INSERT INTO ranking_codes (code, tenant_id, registration_id)
		SELECT $3, tenant_id, id FROM registrations WHERE tenant_id = $1 AND id = $2
		ON CONFLICT (registration_id) DO NOTHING`, tenantID, registrationID, base64.RawURLEncoding.EncodeToString(b)); err != nil {
		return "", mapErr(err)
	}
	var code string
	err := s.pool.QueryRow(ctx, `SELECT code FROM ranking_codes WHERE tenant_id = $1 AND registration_id = $2`, tenantID, registrationID).Scan(&code)
	return code, mapErr(err)
}

// RankingByCode returns the shooter and event behind a public ranking code. The entries are those of all registrations
// of the shooter, because the counting attempt may belong to another one.
func (s *Store) RankingByCode(ctx context.Context, code string) (RankingTarget, error) {
	var t RankingTarget
	err := s.pool.QueryRow(ctx, `SELECT r.tenant_id, r.event_id, r.shooter_id,
			ARRAY(SELECT en.id FROM entries en WHERE en.tenant_id = r.tenant_id AND en.event_id = r.event_id AND en.shooter_id = r.shooter_id ORDER BY en.id),
			sh.firstname, sh.lastname, coalesce(sh.license_number, ''), r.age_category
		FROM ranking_codes c JOIN registrations r ON r.id = c.registration_id AND r.tenant_id = c.tenant_id
		JOIN shooters sh ON sh.id = r.shooter_id AND sh.tenant_id = r.tenant_id WHERE c.code = $1`, code).
		Scan(&t.TenantID, &t.EventID, &t.ShooterID, &t.EntryIDs, &t.Firstname, &t.Lastname, &t.License, &t.Category)
	return t, mapErr(err)
}

// RankingURL returns the address of the club's own ranking of an event, "" when none is set.
func (s *Store) RankingURL(ctx context.Context, tenantID, eventID int64) (string, error) {
	var url string
	err := s.pool.QueryRow(ctx, `SELECT coalesce(p.url, '') FROM events e LEFT JOIN ranking_pages p ON p.event_id = e.id
		WHERE e.tenant_id = $1 AND e.id = $2`, tenantID, eventID).Scan(&url)
	return url, mapErr(err)
}

// SetRankingURL stores the address of the club's own ranking of an event, also when the event is closed; "" clears it.
func (s *Store) SetRankingURL(ctx context.Context, tenantID, eventID int64, url string) error {
	return affected(s.pool.Exec(ctx, `INSERT INTO ranking_pages (event_id, tenant_id, url)
		SELECT id, tenant_id, $3 FROM events WHERE tenant_id = $1 AND id = $2
		ON CONFLICT (event_id) DO UPDATE SET url = EXCLUDED.url`, tenantID, eventID, url))
}
