package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/modules"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/realtime"
	"github.com/standblatt/server/internal/store"
)

// EntryPath identifies an entry (a programme of a registration) in the URL.
type EntryPath struct {
	TenantID int64 `path:"tenantId"`
	EntryID  int64 `path:"entryId"`
}

// EntryResult is one programme of a registration with its results and awards.
type EntryResult struct {
	EntryID        int64                 `json:"entryId"`
	ProgrammeID    int64                 `json:"programmeId"`
	Title          string                `json:"title"`
	Attempt        int                   `json:"attempt" doc:"Number of the shooter's attempt at the programme"`
	Repeatable     bool                  `json:"repeatable" doc:"The programme allows several attempts"`
	Status         string                `json:"status" enum:"pending,completed"`
	Series         []domain.Series       `json:"series"`
	MaxPoints      int                   `json:"maxPoints"`
	CombinedFrom   string                `json:"combinedFrom,omitempty" doc:"Programme the series are taken from"`
	CombinedSeries []int                 `json:"combinedSeries"`
	Results        []domain.SeriesResult `json:"results"`
	Multiplier     *int                  `json:"multiplier,omitempty" doc:"The shooter's factor; the total is the points times it"`
	Range          *domain.Multiplier    `json:"multiplierRange,omitempty" doc:"The factors the programme allows; unset without a multiplier"`
	Total          float64               `json:"total"`
	Mouches        int                   `json:"mouches"`
	Award          *domain.Tier          `json:"award,omitempty"`
	EligibleAwards []domain.Tier         `json:"eligibleAwards"`
	Form           bool                  `json:"form" doc:"The programme has a print form for its results"`
}

// ResultSheet is a registration with the results of all its programmes.
type ResultSheet struct {
	Registration store.Registration `json:"registration"`
	Entries      []EntryResult      `json:"entries"`
}

// programmeTitle returns the programme name with the variant in parentheses when there is one.
func programmeTitle(name, variant string) string {
	if variant == "" {
		return name
	}
	return name + " (" + variant + ")"
}

// resultSheet builds the results of every entry of a registration with totals, awards and the awards it can choose from.
func resultSheet(ctx context.Context, st *store.Store, tenantID, registrationID int64) (ResultSheet, error) {
	reg, err := st.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return ResultSheet{}, notFound(err, "Registration not found")
	}
	programmes, err := st.ListProgrammes(ctx, tenantID, reg.EventID)
	if err != nil {
		return ResultSheet{}, err
	}
	byID := map[int64]store.Programme{}
	ids := make([]int64, 0, len(programmes))
	for _, p := range programmes {
		byID[p.ID] = p
		ids = append(ids, p.ID)
	}
	tiers, err := st.ProgrammeTiers(ctx, tenantID, ids)
	if err != nil {
		return ResultSheet{}, err
	}
	results, err := st.ListResults(ctx, tenantID, reg.ID)
	if err != nil {
		return ResultSheet{}, err
	}
	var counting map[int64]bool
	for _, e := range reg.Entries {
		if byID[e.ProgrammeID].AwardCountingOnly && counting == nil {
			if counting, err = st.CountingEntries(ctx, tenantID, reg.EventID); err != nil {
				return ResultSheet{}, err
			}
		}
	}
	sheet := ResultSheet{Registration: reg, Entries: []EntryResult{}}
	for _, e := range reg.Entries {
		p := byID[e.ProgrammeID]
		er := EntryResult{
			EntryID: e.ID, ProgrammeID: p.ID, Title: programmeTitle(p.Name, p.Variant), Status: e.Status,
			Attempt: e.Attempt, Repeatable: p.AttemptLimit() != 1,
			Series: p.Series, MaxPoints: p.MaxPoints, CombinedSeries: e.CombinedSeries,
			Results: results[e.ID], EligibleAwards: []domain.Tier{}, Form: p.LayoutID != nil,
			Multiplier: e.Multiplier, Range: p.Multiplier,
		}
		if er.Results == nil {
			er.Results = []domain.SeriesResult{}
		}
		if len(e.CombinedSeries) > 0 && p.CombinableWithID != nil {
			t := byID[*p.CombinableWithID]
			er.CombinedFrom = programmeTitle(t.Name, t.Variant)
		}
		er.Total, er.Mouches = domain.Totals(er.Results)
		er.Total = domain.Multiply(er.Total, er.Multiplier)
		if e.Status == "completed" && (!p.AwardCountingOnly || counting[e.ID]) {
			er.EligibleAwards = domain.EligibleAwards(tiers[p.ID], reg.AgeCategory, er.Total)
		}
		for _, t := range tiers[p.ID] {
			if e.AwardTierID != nil && t.ID == *e.AwardTierID {
				award := t
				er.Award = &award
			}
		}
		sheet.Entries = append(sheet.Entries, er)
	}
	return sheet, nil
}

// ResultLine is the result of a shooter in a programme, entered without the desk.
type ResultLine struct {
	ShooterID   int64                 `json:"shooterId"`
	ClubID      *int64                `json:"clubId,omitempty" required:"false" doc:"One of the shooter's clubs, used when a registration is created"`
	ProgrammeID int64                 `json:"programmeId"`
	Series      []domain.SeriesResult `json:"series"`
	Multiplier  *int                  `json:"multiplier,omitempty" required:"false" doc:"The shooter's factor, for programmes with a multiplier"`
	Remote      bool                  `json:"remote,omitempty" required:"false" doc:"The shooter shot elsewhere; marks the registration that is created"`
}

// enterResult saves a result line into the shooter's first attempt at the programme without results, or into a
// new attempt in a new registration without a lane; 409 when the shooter has no attempts left, or for a remote
// result when the shooter is registered on site.
func (s *Server) enterResult(ctx context.Context, tenantID, eventID int64, line ResultLine) (ResultSheet, error) {
	e, done, err := s.Store.FindEntry(ctx, tenantID, eventID, line.ShooterID, line.ProgrammeID)
	switch {
	case err == nil && !done:
		if line.Remote {
			onSite, err := s.registeredOnSite(ctx, tenantID, eventID, line.ShooterID, line.ProgrammeID)
			if err != nil {
				return ResultSheet{}, err
			}
			if onSite {
				return ResultSheet{}, conflict("The shooter is registered on site; mark the registration as remote first")
			}
		}
	case err == nil || errors.Is(err, store.ErrNotFound):
		p, err := s.Store.GetProgramme(ctx, tenantID, line.ProgrammeID)
		if err != nil || p.EventID != eventID {
			return ResultSheet{}, notFound(store.ErrNotFound, "Programme not found")
		}
		if done {
			n, err := s.Store.CompletedAttempts(ctx, tenantID, eventID, line.ShooterID, line.ProgrammeID)
			if err != nil {
				return ResultSheet{}, err
			}
			if err := attemptsLeft(p, n); err != nil {
				return ResultSheet{}, err
			}
		}
		domain.NormalizeResults(line.Series)
		if errs := append(domain.ValidateResults(p.Series, line.Series), p.Multiplier.Check(line.Multiplier)...); len(errs) > 0 {
			return ResultSheet{}, invalidList(errs)
		}
		if _, err := s.register(ctx, tenantID, eventID, RegistrationInput{ShooterID: line.ShooterID, ClubID: line.ClubID, Remote: line.Remote,
			Programmes: []domain.ProgrammeChoice{{ProgrammeID: line.ProgrammeID}}}); err != nil {
			return ResultSheet{}, err
		}
		if e, _, err = s.Store.FindEntry(ctx, tenantID, eventID, line.ShooterID, line.ProgrammeID); err != nil {
			return ResultSheet{}, err
		}
	default:
		return ResultSheet{}, err
	}
	return s.saveResults(ctx, tenantID, e, line.Series, line.Multiplier)
}

// registeredOnSite reports whether the shooter's attempt at a programme that waits for results belongs to a
// registration without the remote mark.
func (s *Server) registeredOnSite(ctx context.Context, tenantID, eventID, shooterID, programmeID int64) (bool, error) {
	e, done, err := s.Store.FindEntry(ctx, tenantID, eventID, shooterID, programmeID)
	if errors.Is(err, store.ErrNotFound) || err == nil && done {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	reg, err := s.Store.GetRegistration(ctx, tenantID, e.RegistrationID)
	return !reg.Remote, err
}

// attemptsLeft returns a 409 when a shooter with n completed attempts may not shoot the programme again.
func attemptsLeft(p store.Programme, n int) error {
	switch limit := p.AttemptLimit(); {
	case limit == 1 && n > 0:
		return conflict("The shooter already has results in this programme")
	case limit > 0 && n >= limit:
		return conflict("The shooter has no attempts left in this programme")
	}
	return nil
}

// saveResults replaces the results and the multiplier of an entry, picks the award (see defaultAwards), also for the
// shooter's other attempts when the multiplier changed their totals, and tells the event's clients; it returns the
// result sheet of the registration.
func (s *Server) saveResults(ctx context.Context, tenantID int64, e store.EntryRef, series []domain.SeriesResult, multiplier *int) (ResultSheet, error) {
	if len(e.CombinedSeries) > 0 {
		return ResultSheet{}, conflict("This programme takes its results from another programme")
	}
	p, err := s.Store.GetProgramme(ctx, tenantID, e.ProgrammeID)
	if err != nil {
		return ResultSheet{}, err
	}
	domain.NormalizeResults(series)
	if errs := append(domain.ValidateResults(p.Series, series), p.Multiplier.Check(multiplier)...); len(errs) > 0 {
		return ResultSheet{}, invalidList(errs)
	}
	var before, sheet ResultSheet
	var completed bool
	err = s.Store.InTx(ctx, func(st *store.Store) error {
		if err := st.LockShooter(ctx, tenantID, e.RegistrationID); err != nil {
			return err
		}
		var err error
		if before, err = resultSheet(ctx, st, tenantID, e.RegistrationID); err != nil {
			return err
		}
		var attempts []store.EntryRef
		if p.Multiplier != nil || p.AwardCountingOnly {
			if attempts, err = st.Attempts(ctx, tenantID, e.ID); err != nil {
				return err
			}
		}
		sheets := map[int64]ResultSheet{e.RegistrationID: before}
		for _, a := range attempts {
			if _, ok := sheets[a.RegistrationID]; ok {
				continue
			}
			if sheets[a.RegistrationID], err = resultSheet(ctx, st, tenantID, a.RegistrationID); err != nil {
				return err
			}
		}
		if completed, err = st.SaveResults(ctx, tenantID, e, series, multiplier); err != nil {
			return err
		}
		if err := defaultAwards(ctx, st, tenantID, e, before); err != nil {
			return err
		}
		if p.AwardCountingOnly {
			if err := moveAward(ctx, st, tenantID, e, attempts, sheets); err != nil {
				return err
			}
		} else {
			for _, a := range attempts {
				if a.ID == e.ID {
					continue
				}
				if err := defaultAwards(ctx, st, tenantID, a, sheets[a.RegistrationID]); err != nil {
					return err
				}
			}
		}
		sheet, err = resultSheet(ctx, st, tenantID, e.RegistrationID)
		return err
	})
	if err != nil {
		return ResultSheet{}, err
	}
	change := sheetChange(before)
	change["after"] = auditSheet(sheet)
	auditChange(ctx, change)
	topics := []string{realtime.TopicResults, realtime.TopicRegistrations}
	if completed {
		topics = append(topics, realtime.TopicLanes)
		s.releaseFinished(ctx, tenantID, e.RegistrationID)
	}
	s.notify(ctx, tenantID, e.EventID, topics...)
	return sheet, nil
}

// defaultAwards gives the saved entry and the entries that take series from it an award again, see domain.NextAward;
// before is the sheet of the registration from before the results were saved.
func defaultAwards(ctx context.Context, st *store.Store, tenantID int64, e store.EntryRef, before ResultSheet) error {
	prior := map[int64]EntryResult{}
	for _, er := range before.Entries {
		prior[er.EntryID] = er
	}
	sheet, err := resultSheet(ctx, st, tenantID, e.RegistrationID)
	if err != nil {
		return err
	}
	for _, er := range sheet.Entries {
		if (er.EntryID != e.ID && len(er.CombinedSeries) == 0) || er.Award != nil || len(er.EligibleAwards) == 0 {
			continue
		}
		was := prior[er.EntryID]
		tier := domain.NextAward(was.Award, was.EligibleAwards, er.EligibleAwards, before.Registration.AwardsIssuedAt != nil, sheet.Registration.AgeCategory, er.Total)
		if err := st.SetAward(ctx, tenantID, er.EntryID, &tier.ID); err != nil {
			return err
		}
	}
	return nil
}

// moveAward keeps the award of a programme that awards only the counting attempt on that attempt: the shooter's
// other attempts lose theirs, and the counting one in another registration gets the default award. sheets are the
// registrations of the attempts from before the results were saved.
func moveAward(ctx context.Context, st *store.Store, tenantID int64, e store.EntryRef, attempts []store.EntryRef, sheets map[int64]ResultSheet) error {
	counting, err := st.CountingEntries(ctx, tenantID, e.EventID)
	if err != nil {
		return err
	}
	for _, a := range attempts {
		switch {
		case counting[a.ID] && a.RegistrationID != e.RegistrationID:
			if err := defaultAwards(ctx, st, tenantID, a, sheets[a.RegistrationID]); err != nil {
				return err
			}
		case !counting[a.ID]:
			if err := st.SetAward(ctx, tenantID, a.ID, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

// registerResults registers the result and award endpoints.
func (s *Server) registerResults(api huma.API) {
	type sheetOut struct{ Body ResultSheet }
	huma.Register(api, huma.Operation{
		OperationID: "get-results", Metadata: needs("", permissions.EventsOperate), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/registrations/{registrationId}/results", Tags: []string{"results"},
	}, func(ctx context.Context, in *RegistrationPath) (*sheetOut, error) {
		sheet, err := resultSheet(ctx, s.Store, in.TenantID, in.RegistrationID)
		return &sheetOut{Body: sheet}, err
	})

	type saveIn struct {
		EntryPath
		Body struct {
			Series     []domain.SeriesResult `json:"series"`
			Multiplier *int                  `json:"multiplier,omitempty" required:"false" doc:"The shooter's factor, for programmes with a multiplier; it applies to all the shooter's attempts at the programme"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "save-results", Metadata: needs("", permissions.EventsOperate), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/entries/{entryId}/results", Tags: []string{"results"},
		Summary:     "Replace the results of a programme and choose its award",
		Description: "Keeps the award of the programme and of the programmes that take series from it while it is still reached, otherwise gives the most valuable award reached.",
	}, func(ctx context.Context, in *saveIn) (*sheetOut, error) {
		e, err := s.Store.GetEntry(ctx, in.TenantID, in.EntryID)
		if err != nil {
			return nil, notFound(err, "Programme of the registration not found")
		}
		sheet, err := s.saveResults(ctx, in.TenantID, e, in.Body.Series, in.Body.Multiplier)
		return &sheetOut{Body: sheet}, err
	})

	type enterIn struct {
		EventPath
		Body ResultLine
	}
	huma.Register(api, huma.Operation{
		OperationID: "enter-result", Metadata: needs("", permissions.EventsOperate), Method: http.MethodPost, Path: "/api/tenants/{tenantId}/events/{eventId}/results", Tags: []string{"results"},
		Summary:     "Enter the results of a shooter in a programme without the desk",
		Description: "Fills the shooter's first attempt at the programme without results, otherwise registers the shooter without a lane for a new attempt. 409 when the shooter has no attempts left.",
	}, func(ctx context.Context, in *enterIn) (*sheetOut, error) {
		sheet, err := s.enterResult(ctx, in.TenantID, in.EventID, in.Body)
		return &sheetOut{Body: sheet}, err
	})

	type awardIn struct {
		EntryPath
		Body struct {
			TierID *int64 `json:"tierId,omitempty" required:"false" doc:"One of the eligible awards, or omitted for none"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "set-award", Metadata: needs(modules.Awards, permissions.EventsOperate), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/entries/{entryId}/award", Tags: []string{"results"},
	}, func(ctx context.Context, in *awardIn) (*sheetOut, error) {
		e, err := s.Store.GetEntry(ctx, in.TenantID, in.EntryID)
		if err != nil {
			return nil, notFound(err, "Programme of the registration not found")
		}
		var before, sheet ResultSheet
		err = s.Store.InTx(ctx, func(st *store.Store) error {
			if err := st.LockShooter(ctx, in.TenantID, e.RegistrationID); err != nil {
				return err
			}
			var err error
			if before, err = resultSheet(ctx, st, in.TenantID, e.RegistrationID); err != nil {
				return err
			}
			if in.Body.TierID != nil {
				ok := false
				for _, er := range before.Entries {
					if er.EntryID != e.ID {
						continue
					}
					for _, t := range er.EligibleAwards {
						ok = ok || t.ID == *in.Body.TierID
					}
				}
				if !ok {
					return invalid("This award has not been reached")
				}
			}
			if err := st.SetAward(ctx, in.TenantID, e.ID, in.Body.TierID); err != nil {
				return err
			}
			sheet, err = resultSheet(ctx, st, in.TenantID, e.RegistrationID)
			return err
		})
		if err != nil {
			return nil, err
		}
		change := sheetChange(before)
		change["after"] = auditSheet(sheet)
		auditChange(ctx, change)
		s.notify(ctx, in.TenantID, e.EventID, realtime.TopicResults)
		return &sheetOut{Body: sheet}, nil
	})
}
