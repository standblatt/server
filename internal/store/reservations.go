package store

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrOverlap means a reservation would overlap another one on a lane.
var ErrOverlap = errors.New("store: reservation overlaps another one")

// Reservation blocks lanes of a range for a time. It shows as reserved from LeadMinutes before the start.
type Reservation struct {
	ID          int64     `json:"id"`
	RangeID     int64     `json:"rangeId"`
	Lanes       []int     `json:"lanes"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	LeadMinutes int       `json:"leadMinutes"`
	Description string    `json:"description"`
	// BookingRequestID is the online booking request the reservation was made for.
	BookingRequestID *int64 `json:"bookingRequestId,omitempty" required:"false"`
	// ClubID is the club of the master data that booking request was matched to.
	ClubID *int64 `json:"clubId,omitempty" required:"false"`
	// ReleasedLanes were given free before the end; they are no longer in Lanes.
	ReleasedLanes []int      `json:"releasedLanes" doc:"Lanes given free before the end; no longer in lanes"`
	ReleasedAt    *time.Time `json:"releasedAt,omitempty" required:"false" doc:"When the last of them was released"`
}

const reservationCols = `id, range_id, lanes, starts_at, ends_at, lead_minutes, description,
	(SELECT request_id FROM booking_items WHERE id = booking_item_id),
	(SELECT q.club_id FROM booking_items i JOIN booking_requests q ON q.id = i.request_id WHERE i.id = booking_item_id),
	released_lanes, released_at`

// ListReservations lists the reservations of a range ordered by start; past ones only with all.
func (s *Store) ListReservations(ctx context.Context, tenantID, rangeID int64, all bool) ([]Reservation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+reservationCols+` FROM reservations
		WHERE tenant_id = $1 AND range_id = $2 AND ($3 OR ends_at > now()) ORDER BY starts_at, id`, tenantID, rangeID, all)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Reservation])
}

// continues tells whether r follows p without a gap: another slot of the same online booking on the same lanes.
func (r Reservation) continues(p Reservation) bool {
	return r.BookingRequestID != nil && p.BookingRequestID != nil && *r.BookingRequestID == *p.BookingRequestID &&
		r.StartsAt.Equal(p.EndsAt) && slices.Equal(r.Lanes, p.Lanes)
}

// ActiveReservations lists the reservations of a range that are shown as reserved at time t. One that continues in
// the next slot of its online booking ends with the last of these slots.
func (s *Store) ActiveReservations(ctx context.Context, rangeID int64, t time.Time) ([]Reservation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+reservationCols+` FROM reservations
		WHERE range_id = $1 AND starts_at - make_interval(mins => lead_minutes) <= $2::timestamptz + interval '1 day' AND ends_at > $2
		ORDER BY starts_at, id`, rangeID, t)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Reservation])
	if err != nil {
		return nil, err
	}
	active := []Reservation{}
	for i, r := range list {
		if r.StartsAt.Add(-time.Duration(r.LeadMinutes) * time.Minute).After(t) {
			continue
		}
		for _, next := range list[i+1:] {
			if next.continues(r) {
				r.EndsAt = next.EndsAt
			}
		}
		active = append(active, r)
	}
	return active, nil
}

// GetReservation returns one reservation of a tenant.
func (s *Store) GetReservation(ctx context.Context, tenantID, id int64) (Reservation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+reservationCols+` FROM reservations WHERE tenant_id = $1 AND id = $2`, tenantID, id)
	if err != nil {
		return Reservation{}, err
	}
	r, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Reservation])
	return r, mapErr(err)
}

// SaveReservation inserts (ID 0) or updates a reservation. The range row is locked so that two overlapping
// reservations cannot be stored at the same time; ErrOverlap names none, the caller lists them with Overlaps.
func (s *Store) SaveReservation(ctx context.Context, tenantID int64, r Reservation) (int64, error) {
	id := r.ID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var locked int64
		if err := tx.QueryRow(ctx, `SELECT id FROM ranges WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, r.RangeID).Scan(&locked); err != nil {
			return err
		}
		var overlap bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reservations
			WHERE range_id = $1 AND id <> $2 AND lanes && $3 AND starts_at < $5 AND ends_at > $4)`,
			r.RangeID, r.ID, r.Lanes, r.StartsAt, r.EndsAt).Scan(&overlap); err != nil {
			return err
		}
		if overlap {
			return ErrOverlap
		}
		if r.ID == 0 {
			return tx.QueryRow(ctx, `INSERT INTO reservations (tenant_id, range_id, lanes, starts_at, ends_at, lead_minutes, description)
				VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
				tenantID, r.RangeID, r.Lanes, r.StartsAt, r.EndsAt, r.LeadMinutes, r.Description).Scan(&id)
		}
		// Lanes that are reserved again are no longer released.
		tag, err := tx.Exec(ctx, `UPDATE reservations SET lanes = $3, starts_at = $4, ends_at = $5, lead_minutes = $6, description = $7,
				released_lanes = ARRAY(SELECT l FROM unnest(released_lanes) l WHERE l <> ALL($3) ORDER BY l),
				released_at = CASE WHEN released_lanes <@ $3 THEN NULL ELSE released_at END
			WHERE tenant_id = $1 AND id = $2`, tenantID, r.ID, r.Lanes, r.StartsAt, r.EndsAt, r.LeadMinutes, r.Description)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
	if errors.Is(err, ErrOverlap) {
		return 0, err
	}
	return id, mapErr(err)
}

// Overlaps lists the reservations that collide with r on a lane.
func (s *Store) Overlaps(ctx context.Context, r Reservation) ([]Reservation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+reservationCols+` FROM reservations
		WHERE range_id = $1 AND id <> $2 AND lanes && $3 AND starts_at < $5 AND ends_at > $4 ORDER BY starts_at`,
		r.RangeID, r.ID, r.Lanes, r.StartsAt, r.EndsAt)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Reservation])
}

// DeleteReservation removes a reservation and returns its range.
func (s *Store) DeleteReservation(ctx context.Context, tenantID, id int64) (int64, error) {
	var rangeID int64
	err := s.pool.QueryRow(ctx, `DELETE FROM reservations WHERE tenant_id = $1 AND id = $2 RETURNING range_id`, tenantID, id).Scan(&rangeID)
	return rangeID, mapErr(err)
}

const releaseLanes = `UPDATE reservations SET released_at = now(),
	released_lanes = ARRAY(SELECT l FROM unnest(released_lanes || lanes) l WHERE l = ANY(released_lanes) OR $3::int IS NULL OR l = $3::int ORDER BY l),
	lanes = ARRAY(SELECT l FROM unnest(lanes) l WHERE l <> $3::int ORDER BY l)
	WHERE tenant_id = $1 AND id = ANY($2) AND ends_at > now() AND cardinality(lanes) > 0 AND ($3::int IS NULL OR $3::int = ANY(lanes))
	RETURNING range_id`

// ReleaseReservation gives the lanes of a reservation free before its end; a past or released one stays as it is.
func (s *Store) ReleaseReservation(ctx context.Context, tenantID, id int64) (Reservation, error) {
	if _, err := s.pool.Exec(ctx, releaseLanes, tenantID, []int64{id}, nil); err != nil {
		return Reservation{}, err
	}
	return s.GetReservation(ctx, tenantID, id)
}

// ReleaseFinished gives lanes booked online free once a registration is completed, and returns the ranges whose lanes
// changed. With announced shooters, all lanes are released when every one of them is done; without, the lane the
// shooter of the same club shot on. Only slots without a break around the shooting are released, later ones stay.
func (s *Store) ReleaseFinished(ctx context.Context, tenantID, registrationID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT rv.id, q.id, rv.starts_at, rv.ends_at, rv.lead_minutes, NOT a.any, r.lane, r.event_id,
			coalesce(r.started_at, r.registered_at), r.completed_at
		FROM registrations r
		JOIN booking_requests q ON q.tenant_id = r.tenant_id AND q.event_id = r.event_id AND q.status = 'confirmed'
		CROSS JOIN LATERAL (SELECT EXISTS (SELECT 1 FROM booking_shooters b WHERE b.request_id = q.id) AS any) a
		JOIN booking_items i ON i.request_id = q.id
		JOIN reservations rv ON rv.booking_item_id = i.id
		WHERE r.tenant_id = $1 AND r.id = $2 AND r.status = 'completed' AND CASE WHEN a.any
			THEN EXISTS (SELECT 1 FROM booking_shooters b WHERE b.request_id = q.id AND b.shooter_id = r.shooter_id)
			ELSE q.club_id = r.club_id AND rv.range_id = r.range_id AND r.lane = ANY(rv.lanes || rv.released_lanes) END
		ORDER BY q.id, rv.starts_at`, tenantID, registrationID)
	if err != nil {
		return nil, err
	}
	type slot struct {
		ID, Request int64
		Start, End  time.Time
		Lead        int
		ByLane      bool
		Lane        *int
		Event       int64
		From, To    time.Time
	}
	slots, err := pgx.CollectRows(rows, pgx.RowToStructByPos[slot])
	if err != nil {
		return nil, err
	}
	var ranges []int64
	for len(slots) > 0 {
		first, end, n := slots[0], slots[0].End, 1
		ids := []int64{first.ID}
		for n < len(slots) && slots[n].Request == first.Request && !slots[n].Start.After(end) {
			if slots[n].End.After(end) {
				end = slots[n].End
			}
			ids = append(ids, slots[n].ID)
			n++
		}
		slots = slots[n:]
		shown := first.Start.Add(-time.Duration(first.Lead) * time.Minute)
		if first.From.Before(shown) && first.To.Before(first.Start) {
			continue
		}
		var lane *int
		if first.ByLane {
			lane = first.Lane
		} else {
			var done bool
			if err := s.pool.QueryRow(ctx, `SELECT bool_and(EXISTS (SELECT 1 FROM registrations r WHERE r.tenant_id = $1 AND r.event_id = $2 AND r.shooter_id = b.shooter_id
						AND r.status = 'completed' AND (coalesce(r.started_at, r.registered_at) >= $4 OR r.completed_at >= $5))
					AND NOT EXISTS (SELECT 1 FROM registrations r WHERE r.tenant_id = $1 AND r.event_id = $2 AND r.shooter_id = b.shooter_id AND r.status <> 'completed'))
				FROM booking_shooters b WHERE b.request_id = $3`, tenantID, first.Event, first.Request, shown, first.Start).Scan(&done); err != nil {
				return nil, err
			}
			if !done {
				continue
			}
		}
		rows, err := s.pool.Query(ctx, releaseLanes, tenantID, ids, lane)
		if err != nil {
			return nil, err
		}
		changed, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, changed...)
	}
	slices.Sort(ranges)
	return slices.Compact(ranges), nil
}

// EventRef is an event to notify.
type EventRef struct {
	TenantID int64
	EventID  int64
}

// EventsOfRange lists the open events (not closed, no templates) of a range; lane changes are announced to them.
func (s *Store) EventsOfRange(ctx context.Context, rangeID int64) ([]EventRef, error) {
	rows, err := s.pool.Query(ctx, `SELECT e.tenant_id, e.id FROM events e JOIN event_ranges er ON er.event_id = e.id
		WHERE er.range_id = $1 AND e.archived_at IS NULL AND NOT e.template`, rangeID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[EventRef])
}

const reservationTickKey = "reservation_tick"

// ReservationTick finds the ranges whose reservations started showing or ended since the previous tick and
// remembers now as the new tick. Only one replica runs it at a time (transaction advisory lock); others get nil.
func (s *Store) ReservationTick(ctx context.Context, now time.Time) ([]int64, error) {
	var ranges []int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var got bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(7346264)`).Scan(&got); err != nil || !got {
			return err
		}
		var last time.Time
		err := tx.QueryRow(ctx, `SELECT value::timestamptz FROM settings WHERE key = $1`, reservationTickKey).Scan(&last)
		if errors.Is(err, pgx.ErrNoRows) {
			last = now.Add(-time.Minute)
		} else if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT range_id FROM reservations
			WHERE starts_at - make_interval(mins => lead_minutes) BETWEEN $1 AND $2 OR ends_at BETWEEN $1 AND $2`, last, now)
		if err != nil {
			return err
		}
		if ranges, err = pgx.CollectRows(rows, pgx.RowTo[int64]); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, reservationTickKey, now.Format(time.RFC3339Nano))
		return err
	})
	return ranges, err
}
