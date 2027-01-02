package web_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/testdb"
	"github.com/standblatt/server/internal/web"
)

// mailQueue is a database with a connection to look into the queue of outgoing mails.
type mailQueue struct {
	t  *testing.T
	st *store.Store
	db *pgx.Conn
}

// newMailQueue connects to the database of st.
func newMailQueue(t *testing.T, st *store.Store) mailQueue {
	t.Helper()
	db, err := pgx.Connect(context.Background(), st.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(context.Background()) })
	return mailQueue{t, st, db}
}

// worker starts a replica that sends the queued mails with send; the returned function stops it and waits for its end.
func (q mailQueue) worker(send func(context.Context, mail.Message) error) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s := &web.Server{Store: q.st, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), SendMail: send}
	go func() {
		s.RunMails(ctx)
		close(done)
	}()
	stop := func() { cancel(); <-done }
	q.t.Cleanup(stop)
	return stop
}

// exec runs a statement.
func (q mailQueue) exec(sql string) {
	q.t.Helper()
	if _, err := q.db.Exec(context.Background(), sql); err != nil {
		q.t.Fatal(err)
	}
}

// waitFor waits until the query, a condition, is true.
func (q mailQueue) waitFor(condition string) {
	q.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var ok bool
		if err := q.db.QueryRow(context.Background(), "SELECT "+condition).Scan(&ok); err != nil {
			q.t.Fatal(err)
		}
		if ok {
			return
		}
		if time.Now().After(deadline) {
			q.t.Fatalf("never true: %s", condition)
		}
	}
}

// add queues a mail with a button and a table.
func (q mailQueue) add(to string) mail.Message {
	q.t.Helper()
	m := mail.Message{To: to, Subject: "Grüezi", Parts: []mail.Part{mail.P("Hello,"), mail.Button("Open", "https://example.org/?a=1&b=<2>"), mail.Table([]string{"Day", "Lanes"}, []string{"Monday", "1–3"})}}
	if err := q.st.QueueMail(context.Background(), m); err != nil {
		q.t.Fatal(err)
	}
	return m
}

const queueEmpty = `NOT EXISTS (SELECT FROM mails)`

// TestMailRetry checks that a mail survives a failing mail server and a replica that died while sending, and that it
// arrives unchanged and only once.
func TestMailRetry(t *testing.T) {
	t.Parallel()
	q := newMailQueue(t, testdb.New(t))
	want := q.add("anna@example.org")
	stop := q.worker(func(context.Context, mail.Message) error { return errors.New("mail server down") })
	q.waitFor(`attempts = 1 AND next_at BETWEEN now() + interval '40 seconds' AND now() + interval '1 minute' FROM mails`)
	q.exec(`UPDATE mails SET next_at = now()`)
	q.waitFor(`attempts = 2 AND next_at BETWEEN now() + interval '3 minutes' AND now() + interval '4 minutes' FROM mails`)
	q.exec(`UPDATE mails SET next_at = now(), attempts = 20`)
	q.waitFor(`attempts = 21 AND next_at BETWEEN now() + interval '59 minutes' AND now() + interval '60 minutes' FROM mails`)
	stop()

	q.exec(`UPDATE mails SET next_at = now()`)
	if _, _, err := q.st.ClaimMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := q.st.ClaimMail(context.Background()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a claimed mail is handed out again at once: %v", err)
	}
	box := make(mailbox, 10)
	q.worker(func(_ context.Context, m mail.Message) error { box <- m; return nil })
	q.exec(`UPDATE mails SET next_at = now()`)
	if got := box.next(t); got.To != want.To || got.Subject != want.Subject || got.Text() != want.Text() || got.HTML() != want.HTML() {
		t.Errorf("mail changed in the queue: %+v", got)
	}
	q.waitFor(queueEmpty)
	if len(box) != 0 {
		t.Error("mail sent twice")
	}
}

// TestMailReplicas checks that three replicas send every mail once, and that a stopping one finishes its mail.
func TestMailReplicas(t *testing.T) {
	t.Parallel()
	q := newMailQueue(t, testdb.New(t))
	const mails = 15
	for i := range mails {
		q.add(fmt.Sprintf("%d@example.org", i))
	}
	var mu sync.Mutex
	sent := map[string]int{}
	send := func(ctx context.Context, m mail.Message) error {
		time.Sleep(30 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		sent[m.To]++
		return ctx.Err()
	}
	for range 3 {
		q.worker(send)
	}
	q.waitFor(queueEmpty)
	mu.Lock()
	defer mu.Unlock()
	for i := range mails {
		if to := fmt.Sprintf("%d@example.org", i); sent[to] != 1 {
			t.Errorf("%s sent %d times", to, sent[to])
		}
	}
}

// TestMailShutdown checks that a stopping replica finishes the mail it is sending and takes no other.
func TestMailShutdown(t *testing.T) {
	t.Parallel()
	q := newMailQueue(t, testdb.New(t))
	q.add("first@example.org")
	q.add("second@example.org")
	started, release := make(chan struct{}), make(chan struct{})
	var ctxErr error
	stop := q.worker(func(ctx context.Context, _ mail.Message) error {
		close(started)
		<-release
		ctxErr = ctx.Err()
		return ctxErr
	})
	<-started
	time.AfterFunc(100*time.Millisecond, func() { close(release) })
	stop()
	if ctxErr != nil {
		t.Errorf("the mail was interrupted: %v", ctxErr)
	}
	q.waitFor(`array_agg(message->>'To') = '{second@example.org}' FROM mails`)
}

// TestInvitationNeedsItsMail checks that an invitation is not saved when its mail cannot be queued, and that a mail is
// queued although the client is gone.
func TestInvitationNeedsItsMail(t *testing.T) {
	t.Parallel()
	e, box := personalEnv(t, nil)
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	boss := e.login("boss")
	role, err := e.st.RoleIDByKey(context.Background(), tid, store.RoleStaff)
	if err != nil {
		t.Fatal(err)
	}
	q := newMailQueue(t, e.st)
	invite := func() (int, []byte) {
		return e.do(boss, "POST", fmt.Sprintf("/api/tenants/%d/invitations", tid), map[string]any{"emails": []string{"new@example.org"}, "roleId": role})
	}
	q.exec(`ALTER TABLE mails ADD CONSTRAINT refuse CHECK (attempts < 0) NOT VALID`)
	code, b := invite()
	expect(t, "invite without a queue", code, 500, b)
	q.waitFor(`NOT EXISTS (SELECT FROM invitations)`)
	q.exec(`ALTER TABLE mails DROP CONSTRAINT refuse`)
	code, b = invite()
	expect(t, "invite", code, 200, b)
	if m := box.next(t); m.To != "new@example.org" {
		t.Errorf("mail to %s", m.To)
	}

	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if err := web.MailForTest(&web.Server{Store: e.st}, gone, mail.Message{To: "late@example.org"}); err != nil {
		t.Errorf("mail of a client that is gone: %v", err)
	}
	if m := box.next(t); m.To != "late@example.org" {
		t.Errorf("mail to %s", m.To)
	}
}
