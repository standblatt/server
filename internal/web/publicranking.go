package web

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/modules"
	"github.com/standblatt/server/internal/permissions"
)

// PublicRanking is the page behind the QR code of a result sheet: the public rankings of the event and which lines
// are the shooter's.
type PublicRanking struct {
	Event           string                  `json:"event"`
	Organizer       string                  `json:"organizer"`
	Days            []string                `json:"days"`
	Locale          string                  `json:"locale"`
	Final           bool                    `json:"final" doc:"The event is closed, the ranks no longer change"`
	URL             string                  `json:"url" doc:"Address of the club's own ranking, empty without one"`
	ShooterID       int64                   `json:"shooterId" doc:"The shooter's lines in the classifications"`
	Firstname       string                  `json:"firstname"`
	Lastname        string                  `json:"lastname"`
	LicenseNumber   string                  `json:"licenseNumber" doc:"The shooter's license number, empty without one"`
	AgeCategory     domain.AgeCategory      `json:"ageCategory" enum:"u10,u13,u15,u17,u19,u21,elite,senior,veteran,senior_veteran"`
	EntryIDs        []int64                 `json:"entryIds" doc:"The shooter's lines in the rankings"`
	Rankings        []ProgrammeRanking      `json:"rankings"`
	Classifications []ClassificationRanking `json:"classifications"`
}

// PublicRankingSettings is what a club sets for the public ranking of an event.
type PublicRankingSettings struct {
	URL string `json:"url" maxLength:"500" doc:"Address of the club's own ranking (http or https), shown as a button; empty for none"`
}

// publicRanking builds the public ranking of a result sheet's code, without birth years.
func (s *Server) publicRanking(ctx context.Context, code string) (PublicRanking, error) {
	var out PublicRanking
	t, err := s.Store.RankingByCode(ctx, code)
	if err != nil {
		return out, notFound(err, "Unknown link")
	}
	ev, err := s.Store.GetEvent(ctx, t.TenantID, t.EventID)
	if err != nil {
		return out, err
	}
	if err := requireModule(ev, modules.PublicRanking); err != nil {
		return out, err
	}
	out = PublicRanking{Event: ev.Name, Organizer: ev.Organizer, Days: ev.Days, Locale: ev.Locale, Final: ev.ArchivedAt != nil, ShooterID: t.ShooterID, EntryIDs: t.EntryIDs,
		Firstname: t.Firstname, Lastname: t.Lastname, LicenseNumber: t.License, AgeCategory: t.Category}
	if out.URL, err = s.Store.RankingURL(ctx, t.TenantID, t.EventID); err != nil {
		return out, err
	}
	if out.Rankings, err = s.rankings(ctx, t.TenantID, t.EventID, onPublicRanking); err != nil {
		return out, err
	}
	if out.Classifications, err = s.classificationRankings(ctx, t.TenantID, t.EventID, true); err != nil {
		return out, err
	}
	for _, r := range out.Rankings {
		for i := range r.Lines {
			r.Lines[i].BirthYear = ""
		}
	}
	for _, c := range out.Classifications {
		for _, cl := range c.Classes {
			for i := range cl.Lines {
				cl.Lines[i].BirthYear = ""
			}
			for i := range cl.Unranked {
				cl.Unranked[i].BirthYear = ""
			}
		}
	}
	return out, nil
}

// registerPublicRanking registers the public ranking and its settings.
func (s *Server) registerPublicRanking(api huma.API) {
	type codeIn struct {
		Code string `path:"code"`
	}
	type rankingOut struct{ Body PublicRanking }
	huma.Register(api, huma.Operation{
		OperationID: "public-ranking", Method: http.MethodGet, Path: "/api/public-ranking/{code}", Tags: []string{"rankings"},
		Summary: "The rankings of an event for the holder of a result sheet, no login needed",
	}, func(ctx context.Context, in *codeIn) (*rankingOut, error) {
		r, err := s.publicRanking(ctx, in.Code)
		if err != nil {
			return nil, err
		}
		return &rankingOut{Body: r}, nil
	})

	type settingsOut struct{ Body PublicRankingSettings }
	huma.Register(api, huma.Operation{
		OperationID: "get-public-ranking-settings", Metadata: needs(modules.PublicRanking, permissions.EventsConfigure), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/events/{eventId}/public-ranking", Tags: []string{"rankings"},
	}, func(ctx context.Context, in *EventPath) (*settingsOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		u, err := s.Store.RankingURL(ctx, in.TenantID, in.EventID)
		return &settingsOut{Body: PublicRankingSettings{URL: u}}, notFound(err, "Event not found")
	})

	type settingsIn struct {
		EventPath
		Body PublicRankingSettings
	}
	huma.Register(api, huma.Operation{
		OperationID: "set-public-ranking-settings", Metadata: needs(modules.PublicRanking, permissions.EventsConfigure), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/events/{eventId}/public-ranking", Tags: []string{"rankings"},
		Summary: "Set the address of the club's own ranking; works on closed events too", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *settingsIn) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		raw := strings.TrimSpace(in.Body.URL)
		if u, err := url.Parse(raw); raw != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
			return nil, invalid("Enter a complete address starting with https://")
		}
		return nil, notFound(s.Store.SetRankingURL(ctx, in.TenantID, in.EventID, raw), "Event not found")
	})
}
