package store

import (
	"context"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/domain"
)

// RankingRow is a completed programme result of a shooter, before ranking. Attempts is set by CountingRows.
type RankingRow struct {
	ProgrammeID int64
	EntryID     int64
	ShooterID   int64
	Attempt     int
	Rule        domain.AttemptRule
	Firstname   string
	Lastname    string
	Birthday    string
	ClubName    string
	Category    domain.AgeCategory
	AwardName   string
	Series      []float64
	Mouches     int
	Shots       []float64
	Attempts    int
	Multiplier  *int
	Remote      bool
}

// ListRankingRows returns the completed results of all programmes of an event.
func (s *Store) ListRankingRows(ctx context.Context, tenantID, eventID int64) ([]RankingRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT en.programme_id, en.id, en.shooter_id, en.attempt, p.attempt_rule,
			sh.firstname, sh.lastname, coalesce(sh.birthday::text, ''), coalesce(c.name, ''), r.age_category, coalesce(t.name, ''),
			array_agg(re.points::float8 ORDER BY re.series_number), coalesce(sum(re.mouches), 0),
			coalesce((SELECT array_agg(x::float8 ORDER BY r2.series_number, o) FROM results r2, unnest(r2.shots) WITH ORDINALITY u(x, o)
				WHERE r2.entry_id = en.id), '{}'), 0, en.multiplier, r.remote
		FROM entries en
		JOIN programmes p ON p.id = en.programme_id
		JOIN registrations r ON r.id = en.registration_id
		JOIN shooters sh ON sh.id = r.shooter_id
		LEFT JOIN clubs c ON c.id = r.club_id
		LEFT JOIN award_tiers t ON t.id = en.award_tier_id
		JOIN results re ON re.entry_id = en.id
		WHERE en.tenant_id = $1 AND en.event_id = $2 AND en.status = 'completed'
		GROUP BY en.id, p.attempt_rule, sh.id, c.name, r.age_category, r.remote, t.name
		ORDER BY en.programme_id, en.shooter_id, en.attempt`, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RankingRow])
}

// KioskToken is a read-only display token for the rankings of one event.
type KioskToken struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	Secret     string     `json:"-"`
	Params     string     `json:"-"`
}

// CreateKioskToken stores a new kiosk token for an event with its secret, hash and display options (a query
// string); ErrNotFound if the event is not the tenant's.
func (s *Store) CreateKioskToken(ctx context.Context, tenantID, eventID int64, name, secret, tokenHash, params string) (int64, error) {
	if err := eventInTenant(ctx, s.pool, tenantID, eventID); err != nil {
		return 0, err
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO kiosk_tokens (tenant_id, event_id, name, secret, token_hash, params)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, tenantID, eventID, name, secret, tokenHash, params).Scan(&id)
	return id, mapErr(err)
}

// ListKioskTokens lists the kiosk tokens of an event; Secret is empty for tokens created before secrets were kept.
func (s *Store) ListKioskTokens(ctx context.Context, tenantID, eventID int64) ([]KioskToken, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, created_at, last_used_at, coalesce(secret, ''), params FROM kiosk_tokens
		WHERE tenant_id = $1 AND event_id = $2 ORDER BY created_at`, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[KioskToken])
}

// DeleteKioskToken revokes a kiosk token.
func (s *Store) DeleteKioskToken(ctx context.Context, tenantID, tokenID int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM kiosk_tokens WHERE tenant_id = $1 AND id = $2`, tenantID, tokenID))
}

// KioskEvent resolves a kiosk token hash to its tenant and event and records the use.
func (s *Store) KioskEvent(ctx context.Context, tokenHash string) (tenantID, eventID int64, err error) {
	err = s.pool.QueryRow(ctx, `UPDATE kiosk_tokens SET last_used_at = now()
		WHERE token_hash = $1 RETURNING tenant_id, event_id`, tokenHash).Scan(&tenantID, &eventID)
	return tenantID, eventID, mapErr(err)
}

// Placing is an entry's place in its programme's ranking.
type Placing struct {
	Rank         int
	Participants int
}

// Entry turns a ranking row into the input of domain.Rank, the total times the multiplier.
func (r RankingRow) Entry() domain.RankingEntry {
	total := 0.0
	for _, v := range r.Series {
		total += v
	}
	return domain.RankingEntry{Total: domain.Multiply(math.Round(total*100)/100, r.Multiplier), Mouches: r.Mouches, Series: r.Series, Shots: r.Shots, Birthday: r.Birthday, Category: r.Category, Remote: r.Remote}
}

// CountingRows keeps the counting attempt of every shooter in every programme, by the programme's attempt rule, and
// sets its Attempts to the number of completed attempts; rows must come in the order of ListRankingRows.
func CountingRows(rows []RankingRow) []RankingRow {
	out := []RankingRow{}
	for start := 0; start < len(rows); {
		end := start + 1
		for end < len(rows) && rows[end].ProgrammeID == rows[start].ProgrammeID && rows[end].ShooterID == rows[start].ShooterID {
			end++
		}
		group := rows[start:end]
		entries := make([]domain.RankingEntry, len(group))
		for i, r := range group {
			entries[i] = r.Entry()
		}
		best := group[domain.Counting(group[0].Rule, entries, 1)[0]]
		best.Attempts = len(group)
		out = append(out, best)
		start = end
	}
	return out
}

// CountingEntries returns the IDs of the counting attempts of an event (see CountingRows).
func (s *Store) CountingEntries(ctx context.Context, tenantID, eventID int64) (map[int64]bool, error) {
	rows, err := s.ListRankingRows(ctx, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	out := map[int64]bool{}
	for _, r := range CountingRows(rows) {
		out[r.EntryID] = true
	}
	return out, nil
}

// Placings ranks every programme of an event with domain.Rank and returns the place of each counting attempt.
func (s *Store) Placings(ctx context.Context, tenantID, eventID int64) (map[int64]Placing, error) {
	all, err := s.ListRankingRows(ctx, tenantID, eventID)
	if err != nil {
		return nil, err
	}
	rows := CountingRows(all)
	byProgramme := map[int64][]RankingRow{}
	for _, r := range rows {
		byProgramme[r.ProgrammeID] = append(byProgramme[r.ProgrammeID], r)
	}
	out := map[int64]Placing{}
	for _, list := range byProgramme {
		entries := make([]domain.RankingEntry, len(list))
		for i, r := range list {
			entries[i] = r.Entry()
		}
		for rank, i := range domain.Rank(entries) {
			out[list[i].EntryID] = Placing{Rank: rank + 1, Participants: len(list)}
		}
	}
	return out, nil
}
