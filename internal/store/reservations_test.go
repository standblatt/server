package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/testdb"
)

// booked is a confirmed online booking of today's slots on a range of six lanes.
type booked struct {
	tenant, rng, event, request, club, programme int64
}

// book asks for the items, given as start, end (from now) and lane count, and confirms the request.
func book(t *testing.T, st *store.Store, shooters []domain.BookingShooter, items ...[3]int) booked {
	t.Helper()
	ctx := context.Background()
	must := func(id int64, err error) int64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	var b booked
	b.tenant = must(st.CreateTenant(ctx, "Host"))
	rng, err := st.CreateRange(ctx, b.tenant, store.RangeInput{Name: "10m", LaneCount: 6})
	b.rng = must(rng.ID, err)
	b.event = must(st.CreateEvent(ctx, b.tenant, store.EventInput{RangeIDs: []int64{b.rng}, Name: "Cup", StartsOn: time.Now().Format(time.DateOnly), Timezone: "Europe/Zurich", Locale: "en"}))
	b.programme = must(st.CreateProgramme(ctx, b.tenant, b.event, domain.ProgrammeDefinition{
		Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 5}}, Awards: []domain.AwardTier{}, UnlimitedAttempts: true,
	}))
	now := time.Now().Truncate(time.Second)
	in := store.BookingRequestInput{Club: "Guests", Contact: "Gina", Email: "g@example.org", Shooters: shooters}
	for _, it := range items {
		in.Items = append(in.Items, domain.BookingItem{RangeID: b.rng, Start: now.Add(time.Duration(it[0]) * time.Minute), End: now.Add(time.Duration(it[1]) * time.Minute), Lanes: it[2]})
	}
	b.request = must(st.CreateBookingRequest(ctx, b.tenant, b.event, in, "hash"))
	if err := st.ConfirmBooking(ctx, b.tenant, b.request, nil); err != nil {
		t.Fatal(err)
	}
	r, err := st.GetBookingRequest(ctx, b.tenant, b.request)
	if err != nil {
		t.Fatal(err)
	}
	b.club = *r.ClubID
	return b
}

func TestSlotsInARowAreOneReservation(t *testing.T) {
	t.Parallel()
	st := testdb.New(t)
	b := book(t, st, nil, [3]int{-10, 20, 2}, [3]int{20, 50, 2}, [3]int{50, 80, 2}, [3]int{110, 140, 2})
	now := time.Now()
	list, err := st.ActiveReservations(context.Background(), b.rng, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("no active reservation")
	}
	for _, r := range list {
		if left := r.EndsAt.Sub(now); left < 79*time.Minute || left > 81*time.Minute {
			t.Errorf("reservation ends in %s, want 80 minutes: %+v", left, r)
		}
	}
}

// shoot registers a shooter on a lane and finishes the registration; it returns the ranges that changed.
func (b booked) shoot(t *testing.T, st *store.Store, shooter, club int64, lane int, finish bool) int {
	t.Helper()
	ctx := context.Background()
	id, err := st.CreateRegistration(ctx, b.tenant, store.NewRegistration{EventID: b.event, ShooterID: shooter, ClubID: &club, AgeCategory: domain.Elite,
		RangeID: &b.rng, Lane: &lane, Programmes: []domain.ProgrammeChoice{{ProgrammeID: b.programme}}})
	if err != nil {
		t.Fatal(err)
	}
	if !finish {
		return 0
	}
	if err := st.FinishRegistration(ctx, b.tenant, id); err != nil {
		t.Fatal(err)
	}
	ranges, err := st.ReleaseFinished(ctx, b.tenant, id)
	if err != nil {
		t.Fatal(err)
	}
	return len(ranges)
}

// held lists the lanes still reserved per reservation, in order of time.
func (b booked) held(t *testing.T, st *store.Store) string {
	t.Helper()
	list, err := st.ListReservations(context.Background(), b.tenant, b.rng, true)
	if err != nil {
		t.Fatal(err)
	}
	out := ""
	for _, r := range list {
		out += fmt.Sprint(r.Lanes)
		if (len(r.ReleasedLanes) > 0) != (r.ReleasedAt != nil) {
			t.Errorf("released lanes without a time or the other way round: %+v", r)
		}
	}
	return out
}

func TestReleaseWhenAnnouncedShootersAreDone(t *testing.T) {
	t.Parallel()
	st := testdb.New(t)
	b := book(t, st, []domain.BookingShooter{{Firstname: "Ann", Lastname: "One", Birthday: "1990-01-01"}, {Firstname: "Ben", Lastname: "Two", Birthday: "1991-01-01"}},
		[3]int{-10, 20, 2}, [3]int{20, 50, 2}, [3]int{110, 140, 2})
	req, err := st.GetBookingRequest(context.Background(), b.tenant, b.request)
	if err != nil {
		t.Fatal(err)
	}
	ann, ben := *req.Shooters[0].ShooterID, *req.Shooters[1].ShooterID
	stranger, err := st.CreateShooter(context.Background(), b.tenant, store.ShooterInput{Firstname: "Cy", Lastname: "Three", Birthday: "1992-01-01"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.shoot(t, st, stranger, b.club, 1, true)
	if n := b.shoot(t, st, ann, b.club, 1, true); n != 0 || b.held(t, st) != "[1 2][1 2][1 2]" {
		t.Fatalf("released before the last shooter is done: %s", b.held(t, st))
	}
	if n := b.shoot(t, st, ben, b.club, 2, true); n != 1 || b.held(t, st) != "[][][1 2]" {
		t.Fatalf("the slots up to the break should be released: %d %s", n, b.held(t, st))
	}
	req, _ = st.GetBookingRequest(context.Background(), b.tenant, b.request)
	if len(req.Items[0].Assigned) != 0 || fmt.Sprint(req.Items[0].Released) != "[1 2]" {
		t.Errorf("request item: %+v", req.Items[0])
	}
}

func TestReleaseByLaneWithoutAnnouncedShooters(t *testing.T) {
	t.Parallel()
	st := testdb.New(t)
	b := book(t, st, nil, [3]int{-10, 20, 3}, [3]int{20, 50, 3}, [3]int{110, 140, 3})
	ctx := context.Background()
	var ids []int64
	for _, name := range []string{"A", "B", "C"} {
		id, err := st.CreateShooter(ctx, b.tenant, store.ShooterInput{Firstname: name, Lastname: "Guest", Birthday: "1990-01-01"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	other, err := st.EnsureClub(ctx, b.tenant, "Another club")
	if err != nil {
		t.Fatal(err)
	}
	b.shoot(t, st, ids[0], other, 1, true)
	b.shoot(t, st, ids[1], b.club, 5, true)
	if b.held(t, st) != "[1 2 3][1 2 3][1 2 3]" {
		t.Fatalf("another club or another lane released something: %s", b.held(t, st))
	}
	if b.shoot(t, st, ids[2], b.club, 2, true); b.held(t, st) != "[1 3][1 3][1 2 3]" {
		t.Fatalf("lane 2 should be released up to the break: %s", b.held(t, st))
	}
	list, _ := st.ListReservations(ctx, b.tenant, b.rng, true)
	r := list[0]
	r.Lanes = []int{1, 2, 3}
	if _, err := st.SaveReservation(ctx, b.tenant, r); err != nil || b.held(t, st) != "[1 2 3][1 3][1 2 3]" {
		t.Fatalf("reserve a released lane again: %v %s", err, b.held(t, st))
	}
}
