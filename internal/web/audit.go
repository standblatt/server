package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
)

// auditKey holds the auditRecord of a request in its context.
const auditKey ctxKey = 12

// maxAuditBody is how much of a request body the audit log takes over; of longer ones it only names the size.
const maxAuditBody = 16 << 10

// auditBodyTags are the tags of operations whose request bodies are logged with their values. Every other operation
// only logs the names of the fields, so secrets and personal data stay out of the log unless a tag is added here.
var auditBodyTags = []string{
	"events", "programmes", "registrations", "results", "classifications", "ranges", "reservations", "tenants", "clubs", "documents", "forms", "kiosk", "helpers",
}

// auditBodyOps are single operations logged like auditBodyTags although their tag is not listed there.
var auditBodyOps = []string{"create-role", "update-role", "set-user-role", "set-booking-settings", "set-print-setting"}

// auditQuietOps are called over and over by devices without a person behind them, print agents, kiosk displays and open public rankings;
// they are logged at debug level, everything else at info level.
var auditQuietOps = []string{
	"agent-hello", "agent-next-job", "agent-pair-status", "kiosk-event", "kiosk-rankings", "kiosk-lanes", "kiosk-classifications", "public-ranking",
}

// statusClientClosed is what the audit log says, like nginx and Traefik, for a request that failed only because the
// client closed the connection.
const statusClientClosed = 499

// auditRecord collects what the audit log says about one request besides the operation and its path.
type auditRecord struct {
	actor   *slog.Attr
	attrs   []slog.Attr
	changes []map[string]any
	body    auditBody
	err     error // why the request failed with a 500
}

// auditBody keeps the first maxAuditBody bytes written to it and counts all of them.
type auditBody struct {
	buf bytes.Buffer
	n   int
}

// Write implements io.Writer and never fails.
func (b *auditBody) Write(p []byte) (int, error) {
	b.n += len(p)
	if room := maxAuditBody - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// startAudit puts an audit record into ctx and makes it read along with the JSON body of r.
func startAudit(ctx context.Context, r *http.Request) context.Context {
	rec := &auditRecord{}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") && r.Body != nil {
		r.Body = struct {
			io.Reader
			io.Closer
		}{io.TeeReader(r.Body, &rec.body), r.Body}
	}
	return context.WithValue(ctx, auditKey, rec)
}

// auditOf returns the audit record of a request, a throwaway one outside of requests.
func auditOf(ctx context.Context) *auditRecord {
	if rec, ok := ctx.Value(auditKey).(*auditRecord); ok {
		return rec
	}
	return &auditRecord{}
}

// auditAdd adds a value to the audit line of the request.
func auditAdd(ctx context.Context, key string, value any) {
	rec := auditOf(ctx)
	rec.attrs = append(rec.attrs, slog.Any(key, value))
}

// auditChange adds a saved change to the audit log of the request; call it only after saving. The caller may still
// complete the map. Requests with several changes log one line for each.
func auditChange(ctx context.Context, change map[string]any) {
	rec := auditOf(ctx)
	rec.changes = append(rec.changes, change)
}

// auditActor names who makes the request, for callers that only a handler can tell.
func auditActor(ctx context.Context, kind string, id int64, name string) {
	a := actorAttr(kind, id, name)
	auditOf(ctx).actor = &a
}

// actorAttr is the actor of an audit line.
func actorAttr(kind string, id int64, name string) slog.Attr {
	attrs := []any{slog.String("type", kind)}
	if id != 0 {
		attrs = append(attrs, slog.Int64("id", id))
	}
	if name != "" {
		attrs = append(attrs, slog.String("name", name))
	}
	return slog.Group("actor", attrs...)
}

// callerAttr returns the actor of a request: the one a handler named, the helper link, the user or nobody.
func callerAttr(ctx context.Context, rec *auditRecord) slog.Attr {
	if rec.actor != nil {
		return *rec.actor
	}
	if h := helperOf(ctx); h != nil {
		return actorAttr("helper", h.ID, h.Name)
	}
	if u, err := currentUser(ctx); err == nil {
		return actorAttr("user", u.ID, u.Name)
	}
	return actorAttr("anonymous", 0, "")
}

// audit is the huma middleware that writes the audit log: one line per operation with the actor, the client address,
// the IDs in the path, the status and the request body (see auditBodyTags), at info level
// except for auditQuietOps. The cause of a 500 gets a line of its own at error level.
func (s *Server) audit(ctx huma.Context, next func(huma.Context)) {
	next(ctx)
	op, c := ctx.Operation(), ctx.Context()
	if err := auditOf(c).err; err != nil && !clientGone(c) {
		s.Log.Error("request failed", "op", op.OperationID, "err", err)
	}
	level := slog.LevelInfo
	if slices.Contains(auditQuietOps, op.OperationID) {
		level = slog.LevelDebug
	}
	if !s.Log.Enabled(c, level) {
		return
	}
	status := ctx.Status()
	if status == http.StatusInternalServerError && clientGone(c) {
		status = statusClientClosed
	}
	rec := auditOf(c)
	attrs := []slog.Attr{slog.String("op", op.OperationID), slog.Int("status", status), callerAttr(c, rec), slog.String("remote", reqInfo(c).ip)}
	if t := tokenOf(c); t != nil {
		attrs = append(attrs, slog.Int64("apiToken", t.ID))
	}
	for _, p := range op.Parameters {
		if p.In != "path" {
			continue
		}
		if v, ok := auditParam(p.Name, ctx.Param(p.Name)); ok {
			attrs = append(attrs, slog.Any(p.Name, v))
		}
	}
	attrs = append(attrs, rec.attrs...)
	body := bodyAttr(op, ctx.Status(), &rec.body)
	if len(rec.changes) == 1 {
		s.Log.LogAttrs(c, level, "audit", slices.Concat(attrs, body, changeAttrs(rec.changes[0]))...)
		return
	}
	s.Log.LogAttrs(c, level, "audit", slices.Concat(attrs, body)...)
	for _, change := range rec.changes {
		s.Log.LogAttrs(c, level, "audit", slices.Concat(attrs, changeAttrs(change))...)
	}
}

// auditParam returns a path parameter for the log: numeric IDs and the kind of a report or document, never the
// secrets of public links.
func auditParam(name, value string) (any, bool) {
	if name == "code" || name == "token" {
		return nil, false
	}
	if id, err := strconv.ParseInt(value, 10, 64); err == nil {
		return id, true
	}
	return value, name == "report" || name == "document"
}

// auditsBody reports whether the values of an operation's request body are logged, not only the field names.
func auditsBody(op *huma.Operation) bool {
	return slices.Contains(auditBodyOps, op.OperationID) || slices.ContainsFunc(op.Tags, func(t string) bool { return slices.Contains(auditBodyTags, t) })
}

// bodyAttr returns the request body for the log: its values where auditsBody allows it and the body passed
// validation, else the sorted names of its fields, or only the size of a long one.
func bodyAttr(op *huma.Operation, status int, b *auditBody) []slog.Attr {
	if b.n == 0 {
		return nil
	}
	if b.n > maxAuditBody {
		return []slog.Attr{slog.Int("bodyBytes", b.n)}
	}
	if auditsBody(op) && status != http.StatusBadRequest && status != http.StatusUnprocessableEntity {
		var compact bytes.Buffer
		if json.Compact(&compact, b.buf.Bytes()) == nil {
			return []slog.Attr{slog.Any("body", json.RawMessage(compact.Bytes()))}
		}
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b.buf.Bytes(), &fields) != nil {
		return []slog.Attr{slog.Int("bodyBytes", b.n)}
	}
	return []slog.Attr{slog.Any("fields", slices.Sorted(maps.Keys(fields)))}
}

// changeAttrs returns the values of a change in the order of their keys.
func changeAttrs(change map[string]any) []slog.Attr {
	out := make([]slog.Attr, 0, len(change))
	for _, k := range slices.Sorted(maps.Keys(change)) {
		out = append(out, slog.Any(k, change[k]))
	}
	return out
}

// auditCreated is the huma transformer that notes the ID of a new object in the audit log; it returns v unchanged.
func auditCreated(ctx huma.Context, status string, v any) (any, error) {
	if status == "201" {
		if id := createdID(reflect.ValueOf(v), true); id != 0 {
			auditAdd(ctx.Context(), "created", id)
		}
	}
	return v, nil
}

// createdID returns the ID field of a response, or with nested set that of the first struct in it that has one.
func createdID(v reflect.Value, nested bool) int64 {
	v = reflect.Indirect(v)
	if v.Kind() != reflect.Struct {
		return 0
	}
	if f := v.FieldByName("ID"); f.IsValid() && f.CanInt() {
		return f.Int()
	}
	if nested {
		for i := range v.NumField() {
			if id := createdID(v.Field(i), false); id != 0 {
				return id
			}
		}
	}
	return 0
}

// auditedEntry is the result and award of an entry in the audit log.
type auditedEntry struct {
	EntryID     int64                 `json:"entryId"`
	ProgrammeID int64                 `json:"programmeId"`
	Results     []domain.SeriesResult `json:"results"`
	Multiplier  *int                  `json:"multiplier,omitempty"`
	Total       float64               `json:"total"`
	AwardTierID *int64                `json:"awardTierId,omitempty"`
}

// auditSheet returns the results and awards of a registration for the audit log.
func auditSheet(sheet ResultSheet) []auditedEntry {
	out := make([]auditedEntry, 0, len(sheet.Entries))
	for _, e := range sheet.Entries {
		a := auditedEntry{EntryID: e.EntryID, ProgrammeID: e.ProgrammeID, Results: e.Results, Multiplier: e.Multiplier, Total: e.Total}
		if e.Award != nil {
			a.AwardTierID = &e.Award.ID
		}
		out = append(out, a)
	}
	return out
}

// sheetChange is an audit change of the results or awards of a registration; the caller sets "after".
func sheetChange(before ResultSheet) map[string]any {
	r := before.Registration
	return map[string]any{"eventId": r.EventID, "registrationId": r.ID, "shooterId": r.Shooter.ID, "before": auditSheet(before)}
}

// auditedRegistration is a registration in the audit log, with the shooter only as ID.
type auditedRegistration struct {
	EventID        int64              `json:"eventId"`
	ShooterID      int64              `json:"shooterId"`
	ClubID         *int64             `json:"clubId,omitempty"`
	AgeCategory    domain.AgeCategory `json:"ageCategory"`
	RangeID        *int64             `json:"rangeId,omitempty"`
	Lane           *int               `json:"lane,omitempty"`
	Remote         bool               `json:"remote,omitempty"`
	Status         string             `json:"status"`
	RegisteredAt   time.Time          `json:"registeredAt"`
	AmmoIssuedAt   *time.Time         `json:"ammoIssuedAt,omitempty"`
	AwardsIssuedAt *time.Time         `json:"awardsIssuedAt,omitempty"`
	Entries        []store.Entry      `json:"entries"`
}

// auditRegistration returns a registration for the audit log.
func auditRegistration(r store.Registration) auditedRegistration {
	return auditedRegistration{EventID: r.EventID, ShooterID: r.Shooter.ID, ClubID: r.ClubID, AgeCategory: r.AgeCategory, RangeID: r.RangeID, Lane: r.Lane, Remote: r.Remote,
		Status: r.Status, RegisteredAt: r.RegisteredAt, AmmoIssuedAt: r.AmmoIssuedAt, AwardsIssuedAt: r.AwardsIssuedAt, Entries: r.Entries}
}
