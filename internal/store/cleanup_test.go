package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/testdb"
)

// cleanupFixture is a database with a user, a club, a range and a print agent, for rows with chosen ages.
type cleanupFixture struct {
	t                     *testing.T
	st                    *store.Store
	user, tenant, rangeID int64
	agent                 store.AgentRef
}

// newCleanupFixture creates the fixture.
func newCleanupFixture(t *testing.T) cleanupFixture {
	t.Helper()
	ctx := context.Background()
	f := cleanupFixture{t: t, st: testdb.New(t)}
	var err error
	if f.user, err = f.st.CreateUser(ctx, "anna", "x"); err != nil {
		t.Fatal(err)
	}
	if f.tenant, err = f.st.CreateTenant(ctx, "Club"); err != nil {
		t.Fatal(err)
	}
	r, err := f.st.CreateRange(ctx, f.tenant, store.RangeInput{Name: "10m", LaneCount: 5, DisabledLanes: []int32{}})
	if err != nil {
		t.Fatal(err)
	}
	f.rangeID = r.ID
	f.agent = store.AgentRef{TenantID: f.tenant, RangeID: r.ID}
	return f
}

// exec runs a statement of the fixture.
func (f cleanupFixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.st.Pool().Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatal(err)
	}
}

// left checks that the values of a column that are still in the table are exactly want, given in sorted order.
func (f cleanupFixture) left(query string, want ...string) {
	f.t.Helper()
	rows, err := f.st.Pool().Query(context.Background(), query)
	if err != nil {
		f.t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		f.t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		f.t.Errorf("%s: %v, want %v", query, got, want)
	}
}

// TestCleanup checks that every cleanup removes what is past its time and nothing that is still needed.
func TestCleanup(t *testing.T) {
	t.Parallel()
	f := newCleanupFixture(t)
	ctx := context.Background()

	for id, expires := range map[string]string{"expired": "-1 minute", "live": "1 minute"} {
		f.exec(`INSERT INTO sessions (id, user_id, expires_at, idle, ttl) VALUES ($1, $2, now() + $3::interval, '7 days', '30 days')`, id, f.user, expires)
		f.exec(`INSERT INTO user_tokens (id, user_id, kind, expires_at) VALUES ($1, $2, 'reset', now() + $3::interval)`, id, f.user, expires)
		f.exec(`INSERT INTO passkey_challenges (challenge, data, expires_at) VALUES ($1, '{}', now() + $2::interval)`, id, expires)
	}
	if n, err := f.st.DeleteExpiredSessions(ctx); err != nil || n != 1 {
		t.Errorf("sessions removed: %d %v", n, err)
	}
	f.left(`SELECT id FROM sessions ORDER BY id`, "live")
	if n, err := f.st.DeleteExpiredUserTokens(ctx); err != nil || n != 1 {
		t.Errorf("user tokens removed: %d %v", n, err)
	}
	f.left(`SELECT id FROM user_tokens ORDER BY id`, "live")
	if _, err := f.st.TakePasskeyChallenge(ctx, "expired"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expired challenge: %v", err)
	}
	if err := f.st.DeleteExpiredPasskeyChallenges(ctx); err != nil {
		t.Error(err)
	}
	f.left(`SELECT challenge FROM passkey_challenges ORDER BY challenge`, "live")

	for key, age := range map[string]string{"old": "25 hours", "recent": "23 hours"} {
		f.exec(`INSERT INTO rate_limits (key, count, window_start) VALUES ($1, 5, now() - $2::interval)`, key, age)
	}
	if err := f.st.DeleteOldRateLimits(ctx); err != nil {
		t.Error(err)
	}
	f.left(`SELECT key FROM rate_limits ORDER BY key`, "recent")

	role, err := f.st.RoleIDByKey(ctx, f.tenant, store.RoleStaff)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []struct {
		name, expires string
		accepted      *string
	}{
		{"accepted-long-ago", "5 days", new("-31 days")},
		{"accepted-recently", "-40 days", new("-29 days")},
		{"expired-long-ago", "-31 days", nil},
		{"expired-recently", "-29 days", nil},
		{"open", "7 days", nil},
	} {
		f.exec(`INSERT INTO invitations (tenant_id, email, role_id, token_hash, expires_at, accepted_at)
			VALUES ($1, $2, $3, $2, now() + $4::interval, now() + $5::interval)`, f.tenant, i.name, role, i.expires, i.accepted)
	}
	if err := f.st.DeleteOldInvitations(ctx); err != nil {
		t.Error(err)
	}
	f.left(`SELECT email FROM invitations ORDER BY email`, "accepted-recently", "expired-recently", "open")

	for code, expires := range map[string]string{"old": "-25 hours", "expired": "-23 hours", "waiting": "5 minutes"} {
		f.exec(`INSERT INTO agent_pairings (code, secret_hash, name, os, version, expires_at) VALUES ($1, $1, 'Hall', 'linux', '1', now() + $2::interval)`, code, expires)
	}
	if err := f.st.DeleteOldPairings(ctx); err != nil {
		t.Error(err)
	}
	f.left(`SELECT code FROM agent_pairings ORDER BY code`, "expired", "waiting")

	for _, status := range []string{"done", "queued"} {
		for age, created := range map[string]string{"old": "169 hours", "recent": "167 hours"} {
			f.exec(`INSERT INTO print_jobs (tenant_id, range_id, document, title, pdf, printer, status, created_at)
				VALUES ($1, $2, 'lane_sheet', $3, 'x', 'laser', $4, now() - $5::interval)`, f.tenant, f.rangeID, age+" "+status, status, created)
		}
	}
	if err := f.st.DeleteOldPrintJobs(ctx); err != nil {
		t.Error(err)
	}
	f.left(`SELECT title FROM print_jobs ORDER BY title`, "recent done", "recent queued")

	for to, age := range map[string]string{"old": "25 hours", "recent": "23 hours"} {
		f.exec(`INSERT INTO mails (message, created_at) VALUES (jsonb_build_object('To', $1::text), now() - $2::interval)`, to, age)
	}
	if n, err := f.st.DeleteOldMails(ctx); err != nil || n != 1 {
		t.Errorf("mails removed: %d %v", n, err)
	}
	f.left(`SELECT message->>'To' FROM mails`, "recent")
}

// TestRequeueStalePrintJobs checks that a job whose agent went silent is handed out again, at most three times, and
// that jobs being printed, waiting or finished stay as they are.
func TestRequeueStalePrintJobs(t *testing.T) {
	t.Parallel()
	f := newCleanupFixture(t)
	ctx := context.Background()
	add := func(title, status string, attempts int, claimed string) {
		t.Helper()
		f.exec(`INSERT INTO print_jobs (tenant_id, range_id, document, title, pdf, printer, status, attempts, claimed_at)
			VALUES ($1, $2, 'lane_sheet', $3, 'x', 'laser', $4, $5, now() - $6::interval)`, f.tenant, f.rangeID, title, status, attempts, claimed)
	}
	add("done", "done", 1, "1 hour")
	add("failed", "failed", 1, "1 hour")
	add("printing", "printing", 1, "1 minute")
	add("silent", "printing", 1, "3 minutes")

	requeue := func() {
		t.Helper()
		if err := f.st.RequeueStalePrintJobs(ctx, 2*time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	const state = `SELECT title || ' ' || status || ' ' || attempts || ' ' || (finished_at IS NOT NULL) || ' ' || error FROM print_jobs ORDER BY title`
	requeue()
	f.left(state, "done done 1 false ", "failed failed 1 false ", "printing printing 1 false ", "silent queued 1 false ")

	for range 2 {
		if j, err := f.st.ClaimPrintJob(ctx, f.agent); err != nil || j.Title != "silent" {
			t.Fatalf("claimed job: %+v %v", j, err)
		}
		f.exec(`UPDATE print_jobs SET claimed_at = now() - interval '3 minutes' WHERE title = 'silent'`)
		requeue()
	}
	f.left(state, "done done 1 false ", "failed failed 1 false ", "printing printing 1 false ", "silent failed 3 true The print agent did not confirm the job")
	if j, err := f.st.ClaimPrintJob(ctx, f.agent); err == nil {
		t.Errorf("a job is still handed out: %+v", j)
	}
}
