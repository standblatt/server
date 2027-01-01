package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/modules"
)

// EventSettings are per-event options.
type EventSettings struct {
	ExcludedClubID        *int64    `json:"excludedClubId,omitempty" required:"false"`
	ShowLaneStatus        bool      `json:"showLaneStatus" required:"false"`
	PrintAwardValue       bool      `json:"printAwardValue" required:"false"`
	WreathCardFormID      *int64    `json:"wreathCardFormId,omitempty" required:"false" doc:"The print form of the wreath cards; the built-in one when left out"`
	ControlStripFormID    *int64    `json:"controlStripFormId,omitempty" required:"false" doc:"The print form of the control strips; the built-in one when left out"`
	LaneSheetFormID       *int64    `json:"laneSheetFormId,omitempty" required:"false" doc:"The print form of the lane sheets; the built-in one when left out"`
	ResultSheetFormID     *int64    `json:"resultSheetFormId,omitempty" required:"false" doc:"The print form of the result sheets; the built-in one when left out"`
	ClubCompetitionPrizes []float64 `json:"clubCompetitionPrizes,omitempty" required:"false" maxItems:"20" doc:"Prize money per rank of the club competition, first rank first"`
}

// EventRange is a range an event is shot on.
type EventRange struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	LaneCount     int     `json:"laneCount"`
	DisabledLanes []int32 `json:"disabledLanes"`
}

// Event is a competition of a tenant, shot on one or more ranges on one or more days.
type Event struct {
	ID         int64           `json:"id"`
	Ranges     []EventRange    `json:"ranges" doc:"In the order shown; documents print on the first one"`
	Name       string          `json:"name"`
	StartsOn   string          `json:"startsOn" format:"date" doc:"The main day: sorts the events"`
	Days       []string        `json:"days" doc:"All shooting days including the main day, sorted"`
	Schedule   domain.Schedule `json:"schedule"`
	Organizer  string          `json:"organizer"`
	Timezone   string          `json:"timezone"`
	Locale     string          `json:"locale" enum:"en,de,fr,it" doc:"Language of documents and kiosk displays"`
	Settings   EventSettings   `json:"settings"`
	ArchivedAt *time.Time      `json:"archivedAt,omitempty" doc:"Set when the event is archived: everything stays readable, nothing can be changed"`
	Modules    []string        `json:"modules" enum:"lanes,reservations,lane_sheet,control_strip,ammo,remote,attempts,multiplier,awards,special_prizes,club_competition,classifications,kiosk,public_ranking,helpers" doc:"The modules that are on: the chosen ones, the ones with data and what they require"`
	Template   bool            `json:"template" doc:"A template of the club: no registrations, new events are copied from it"`
	InUse      []string        `json:"modulesInUse" enum:"lanes,reservations,lane_sheet,control_strip,ammo,remote,attempts,multiplier,awards,special_prizes,club_competition,classifications,kiosk,public_ranking,helpers" doc:"The modules with data; they cannot be switched off"`
}

// EventInput holds the editable fields of an event.
type EventInput struct {
	RangeIDs  []int64         `json:"rangeIds" required:"false" doc:"Empty for an event without lanes: results are entered afterwards"`
	Name      string          `json:"name" minLength:"1" maxLength:"200"`
	StartsOn  string          `json:"startsOn" format:"date"`
	Schedule  domain.Schedule `json:"schedule" required:"false" doc:"Single days and/or a period; the main day is always a shooting day"`
	Days      []string        `json:"-"`
	Organizer string          `json:"organizer" maxLength:"200" required:"false"`
	Timezone  string          `json:"timezone" required:"false"`
	Locale    string          `json:"locale" required:"false" enum:"en,de,fr,it"`
	Settings  EventSettings   `json:"settings" required:"false"`
	Modules   []string        `json:"modules,omitempty" required:"false" enum:"lanes,reservations,lane_sheet,control_strip,ammo,remote,attempts,multiplier,awards,special_prizes,club_competition,classifications,kiosk,public_ranking,helpers" doc:"The modules to switch on; left out: all but the ammunition desk, remote shooters and the multiplier when creating, unchanged when updating"`
}

var eventCols = `e.id,
	coalesce((SELECT json_agg(json_build_object('id', rg.id, 'name', rg.name, 'laneCount', rg.lane_count, 'disabledLanes', rg.disabled_lanes) ORDER BY er.position)
		FROM event_ranges er JOIN ranges rg ON rg.id = er.range_id WHERE er.event_id = e.id), '[]'),
	e.name, e.starts_on::text, e.days::text[], e.schedule, e.organizer, e.timezone, e.locale, e.settings, e.archived_at, e.modules, e.template, ` + eventUsed

// ErrRangeUsed is returned when a range with registrations or programmes is removed from an event.
var ErrRangeUsed = errors.New("store: range has registrations or programmes")

// ListEvents lists the events of a tenant, newest first.
func (s *Store) ListEvents(ctx context.Context, tenantID int64) ([]Event, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+eventCols+` FROM events e
		WHERE e.tenant_id = $1 ORDER BY e.starts_on DESC, e.id DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
	for i := range list {
		list[i].effective()
	}
	return list, err
}

// effective turns the chosen modules into the ones that are on.
func (e *Event) effective() {
	e.Modules = modules.Effective(modules.Event, e.Modules, e.InUse, len(e.Ranges) > 0)
}

// GetEvent returns one event of a tenant.
func (s *Store) GetEvent(ctx context.Context, tenantID, eventID int64) (Event, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+eventCols+` FROM events e WHERE e.tenant_id = $1 AND e.id = $2`, tenantID, eventID)
	if err != nil {
		return Event{}, err
	}
	ev, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Event])
	ev.effective()
	return ev, mapErr(err)
}

// CreateEvent adds an event; every range must belong to the same tenant (ErrInUse otherwise).
func (s *Store) CreateEvent(ctx context.Context, tenantID int64, in EventInput) (int64, error) {
	var id int64
	in.Schedule = domain.NormalizeSchedule(in.Schedule, in.StartsOn)
	in.Days = in.Schedule.Dates()
	if in.Modules == nil {
		in.Modules = modules.Defaults(modules.Event)
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO events (tenant_id, name, starts_on, days, schedule, organizer, timezone, locale, settings, modules)
			VALUES ($1, $2, $3, $4::date[], $5, $6, $7, $8, $9, $10) RETURNING id`,
			tenantID, in.Name, in.StartsOn, in.Days, in.Schedule, in.Organizer, in.Timezone, in.Locale, in.Settings,
			modules.Effective(modules.Event, in.Modules, nil, true)).Scan(&id); err != nil {
			return err
		}
		return setEventRanges(ctx, tx, tenantID, id, in.RangeIDs)
	})
	return id, mapErr(err)
}

// UpdateEvent changes an event of a tenant. ErrInUse when a range is unknown, ErrRangeUsed when a range
// with registrations or programmes is dropped, ModuleUsedError when modules with data are switched off.
func (s *Store) UpdateEvent(ctx context.Context, tenantID, eventID int64, in EventInput) error {
	in.Schedule = domain.NormalizeSchedule(in.Schedule, in.StartsOn)
	in.Days = in.Schedule.Dates()
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var chosen []string
		if in.Modules != nil {
			chosen = modules.Effective(modules.Event, in.Modules, nil, true)
			var used []string
			if err := tx.QueryRow(ctx, `SELECT `+eventUsed+` FROM events e WHERE e.tenant_id = $1 AND e.id = $2`, tenantID, eventID).Scan(&used); err != nil {
				return err
			}
			if off := modules.Missing(used, chosen); len(off) > 0 {
				return &ModuleUsedError{Keys: off}
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE events SET name = $3, starts_on = $4, days = $5::date[], schedule = $6, organizer = $7,
			timezone = $8, locale = $9, settings = $10, modules = coalesce($11, modules) WHERE tenant_id = $1 AND id = $2`,
			tenantID, eventID, in.Name, in.StartsOn, in.Days, in.Schedule, in.Organizer, in.Timezone, in.Locale, in.Settings, chosen)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM registrations WHERE event_id = $1 AND range_id IS NOT NULL AND range_id <> ALL($2))
			OR EXISTS (SELECT 1 FROM programmes WHERE event_id = $1 AND range_id IS NOT NULL AND range_id <> ALL($2))`, eventID, in.RangeIDs).Scan(&used); err != nil {
			return err
		}
		if used {
			return ErrRangeUsed
		}
		if _, err := tx.Exec(ctx, `DELETE FROM event_ranges WHERE event_id = $1 AND range_id <> ALL($2)`, eventID, in.RangeIDs); err != nil {
			return err
		}
		return setEventRanges(ctx, tx, tenantID, eventID, in.RangeIDs)
	})
	return mapErr(err)
}

// setEventRanges upserts the ranges of an event in the given order; ErrInUse when one is not a range of the tenant.
func setEventRanges(ctx context.Context, tx pgx.Tx, tenantID, eventID int64, rangeIDs []int64) error {
	tag, err := tx.Exec(ctx, `INSERT INTO event_ranges (tenant_id, event_id, range_id, position)
		SELECT $1, $2, x.id, x.n FROM unnest($3::bigint[]) WITH ORDINALITY AS x(id, n)
		JOIN ranges r ON r.id = x.id AND r.tenant_id = $1
		ON CONFLICT (event_id, range_id) DO UPDATE SET position = EXCLUDED.position`, tenantID, eventID, rangeIDs)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(rangeIDs) {
		return ErrInUse
	}
	return nil
}

// SetEventArchived archives or unarchives an event of a tenant; doing it twice is not an error.
func (s *Store) SetEventArchived(ctx context.Context, tenantID, eventID int64, archived bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE events SET archived_at = CASE WHEN $3 THEN now() END
		WHERE tenant_id = $1 AND id = $2 AND (archived_at IS NOT NULL) <> $3`, tenantID, eventID, archived)
	if err != nil || tag.RowsAffected() > 0 {
		return mapErr(err)
	}
	_, err = s.GetEvent(ctx, tenantID, eventID)
	return err
}

// DeleteEvent removes an event of a tenant; ErrInUse if it has registrations, ErrArchived if it is archived.
func (s *Store) DeleteEvent(ctx context.Context, tenantID, eventID int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM events WHERE tenant_id = $1 AND id = $2`, tenantID, eventID))
}
