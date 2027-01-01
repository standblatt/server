package web

import (
	"slices"
	"testing"
	"time"

	"github.com/standblatt/server/internal/store"
)

// TestStatisticsDays checks that registrations count on the day of registration and shooters on the day they finish.
func TestStatisticsDays(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	fact := func(registration, shooter int64, registered, completed string) store.EntryFact {
		f := store.EntryFact{ProgrammeID: 1, RegistrationID: registration, ShooterID: shooter, Price: 10, RegisteredAt: at(registered)}
		if completed != "" {
			done := at(completed)
			f.CompletedAt = &done
		}
		return f
	}
	d := eventData{
		event: store.Event{Timezone: "Europe/Zurich"},
		order: []store.Programme{{ID: 1}},
		facts: []store.EntryFact{
			fact(1, 1, "2026-01-02T15:00:00Z", "2026-01-09T16:00:00Z"),
			fact(2, 2, "2026-01-02T15:00:00Z", "2026-01-02T16:00:00Z"),
			fact(2, 2, "2026-01-02T15:00:00Z", "2026-01-02T16:00:00Z"),
			fact(3, 2, "2026-01-02T17:00:00Z", "2026-01-02T18:00:00Z"),
			fact(4, 2, "2026-01-03T10:00:00Z", "2026-01-03T11:00:00Z"),
			fact(5, 3, "2026-01-03T10:00:00Z", ""),
			fact(6, 4, "2026-01-03T22:30:00Z", "2026-01-03T23:30:00Z"),
		},
	}
	want := []DayStat{
		{Date: "2026-01-02", Registrations: 3, Shooters: 1, Revenue: 40, Hours: [24]int{16: 2, 18: 1}},
		{Date: "2026-01-03", Registrations: 3, Shooters: 1, Revenue: 30, Hours: [24]int{11: 2, 23: 1}},
		{Date: "2026-01-04", Shooters: 1},
		{Date: "2026-01-09", Shooters: 1},
	}
	if got := d.statistics().Days; !slices.Equal(got, want) {
		t.Fatalf("days:\n got %+v\nwant %+v", got, want)
	}
}
