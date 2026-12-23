package main

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/testdb"
)

func TestLoadConfigPublicURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("STANDBLATT_SMTP_HOST", "mail.example.org")
	t.Setenv("STANDBLATT_PUBLIC_URL", "")
	if _, err := loadConfig(); err == nil {
		t.Fatal("SMTP without a public URL: want an error")
	}
	t.Setenv("STANDBLATT_PUBLIC_URL", "https://app.example.org")
	if _, err := loadConfig(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STANDBLATT_SMTP_HOST", "")
	t.Setenv("STANDBLATT_PUBLIC_URL", "")
	if _, err := loadConfig(); err != nil {
		t.Fatalf("mails only logged: %v", err)
	}
}

func TestLoadMatomo(t *testing.T) {
	m, err := loadMatomo("https://analytics.example.org", "33")
	if err != nil || m.URL != "https://analytics.example.org/" || m.SiteID != 33 {
		t.Fatalf("got %+v, %v", m, err)
	}
	if m, err := loadMatomo("", ""); err != nil || m.URL != "" {
		t.Fatalf("unset: got %+v, %v", m, err)
	}
	for _, c := range [][2]string{{"https://analytics.example.org/", ""}, {"", "33"}, {"analytics.example.org", "33"}, {"https://analytics.example.org/", "x"}, {"https://analytics.example.org/", "0"}} {
		if _, err := loadMatomo(c[0], c[1]); err == nil {
			t.Errorf("%q, %q: want an error", c[0], c[1])
		}
	}
}

// TestJanitor checks that the janitor cleans up every table it is responsible for as soon as it starts, and that it stops with its context.
func TestJanitor(t *testing.T) {
	st := testdb.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	user, err := st.CreateUser(ctx, "anna", "x")
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := st.CreateTenant(ctx, "Club")
	if err != nil {
		t.Fatal(err)
	}
	r, err := st.CreateRange(ctx, tenant, store.RangeInput{Name: "10m", LaneCount: 5, DisabledLanes: []int32{}})
	if err != nil {
		t.Fatal(err)
	}
	role, err := st.RoleIDByKey(ctx, tenant, store.RoleStaff)
	if err != nil {
		t.Fatal(err)
	}
	db, err := pgx.Connect(ctx, st.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(context.Background())
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO sessions (id, user_id, expires_at, idle, ttl) VALUES ('x', $1, now() - interval '1 year', '7 days', '30 days')`, []any{user}},
		{`INSERT INTO user_tokens (id, user_id, kind, expires_at) VALUES ('x', $1, 'reset', now() - interval '1 year')`, []any{user}},
		{`INSERT INTO rate_limits (key, count, window_start) VALUES ('x', 1, now() - interval '1 year')`, nil},
		{`INSERT INTO invitations (tenant_id, email, role_id, token_hash, expires_at) VALUES ($1, 'x', $2, 'x', now() - interval '1 year')`, []any{tenant, role}},
		{`INSERT INTO agent_pairings (code, secret_hash, name, os, version, expires_at) VALUES ('x', 'x', 'x', 'linux', '1', now() - interval '1 year')`, nil},
		{`INSERT INTO print_jobs (tenant_id, range_id, document, title, pdf, printer, created_at) VALUES ($1, $2, 'lane_sheet', 'x', 'x', 'x', now() - interval '1 year')`, []any{tenant, r.ID}},
	} {
		if _, err := db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}

	run, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		janitor(run, st, slog.New(slog.NewTextHandler(io.Discard, nil)))
		close(done)
	}()
	for _, table := range []string{"sessions", "user_tokens", "rate_limits", "invitations", "agent_pairings", "print_jobs"} {
		for n := 1; n > 0; time.Sleep(10 * time.Millisecond) {
			if err := db.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
				t.Fatalf("%s is not cleaned up: %v", table, err)
			}
		}
	}
	stop()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("the janitor does not stop")
	}
}
