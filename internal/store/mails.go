package store

import (
	"context"

	"github.com/standblatt/server/internal/mail"
)

// QueueMail adds a mail to the queue of outgoing mails.
func (s *Store) QueueMail(ctx context.Context, m mail.Message) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO mails (message) VALUES ($1)`, m)
	return err
}

// ClaimMail takes the next due mail and sets its next attempt (after 1, 4, 9 … minutes, at most an hour), which happens
// unless DeleteMail removes the mail first; so a mail also survives a replica that stops while sending it.
// ErrNotFound means that none is due.
func (s *Store) ClaimMail(ctx context.Context) (id int64, m mail.Message, err error) {
	err = s.pool.QueryRow(ctx, `UPDATE mails SET attempts = attempts + 1, next_at = now() + least(60, (attempts + 1) * (attempts + 1)) * interval '1 minute'
		WHERE id = (SELECT id FROM mails WHERE next_at <= now() ORDER BY next_at, id LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id, message`).Scan(&id, &m)
	return id, m, mapErr(err)
}

// DeleteMail removes a sent mail from the queue.
func (s *Store) DeleteMail(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM mails WHERE id = $1`, id)
	return err
}

// DeleteOldMails gives up on mails that could not be sent for a day and returns their number.
func (s *Store) DeleteOldMails(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM mails WHERE created_at < now() - interval '1 day'`)
	return tag.RowsAffected(), err
}
