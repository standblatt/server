package store_test

import (
	"context"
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
