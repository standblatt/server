package web

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/docs"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
)

// exportReports are the reports in the export of an event, as far as their modules are on.
var exportReports = []string{
	ReportFinancial, ReportRevenue, ReportAwards, ReportClubCompetition, ReportClubParticipants, ReportSpecialPrizes,
	ReportAwardsOpen, ReportBookings, ReportClassifications,
}

// registerExport registers the download of an event as a ZIP of CSV files.
func (s *Server) registerExport(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "export-event", Metadata: needs("", permissions.ReportsView), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/events/{eventId}/export", Tags: []string{"reports"},
		Summary:   "Results, rankings and reports of an event and the shooters of the club as a ZIP of CSV files; needs shooters.view as well",
		Responses: map[string]*huma.Response{"200": {Description: "ZIP", Content: map[string]*huma.MediaType{"application/zip": {}}}},
	}, func(ctx context.Context, in *EventPath) (*FileOutput, error) {
		_, have, err := s.access(ctx, in.TenantID, permissions.ReportsView)
		if err != nil {
			return nil, err
		}
		if !permissions.Any(have, permissions.ShootersView) {
			return nil, forbidden("The export contains master data, which you may not view")
		}
		d, err := s.loadEventData(ctx, in.TenantID, in.EventID)
		if err != nil {
			return nil, err
		}
		b, err := s.exportEvent(ctx, in.TenantID, d)
		name := strings.TrimSuffix(filename(d.event.Name, d.event.StartsOn), ".pdf") + ".zip"
		return &FileOutput{ContentType: "application/zip", ContentDisposition: `attachment; filename="` + name + `"`, Body: b}, err
	})
}

// exportEvent builds the ZIP with the results, shooters, rankings and reports of an event.
func (s *Server) exportEvent(ctx context.Context, tenantID int64, d eventData) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name string, b []byte, err error) error {
		if err != nil {
			return err
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	}

	details, err := s.Store.ListEntryDetails(ctx, tenantID, d.event.ID)
	if err != nil {
		return nil, err
	}
	b, err := exportCSV(resultRows(d, details))
	if err := add("results.csv", b, err); err != nil {
		return nil, err
	}
	shooters, err := s.Store.SearchShooters(ctx, tenantID, "", 0, math.MaxInt32, 0)
	if err != nil {
		return nil, err
	}
	b, err = exportCSV(shooterRows(shooters))
	if err := add("shooters.csv", b, err); err != nil {
		return nil, err
	}
	rankings, err := s.rankings(ctx, tenantID, d.event.ID, nil)
	if err != nil {
		return nil, err
	}
	for i, p := range d.order {
		b, err := docs.ReportCSV(rankingReport(d.event, p, rankings))
		name := strings.TrimSuffix(filename(fmt.Sprintf("%02d", i+1), p.Name, p.Variant), ".pdf")
		if err := add("rankings/"+name+".csv", b, err); err != nil {
			return nil, err
		}
	}
	for _, kind := range exportReports {
		if k := reportModules[kind]; k != "" && !slices.Contains(d.event.Modules, k) {
			continue
		}
		r, _, err := s.loadReport(ctx, tenantID, d, kind)
		if err != nil {
			return nil, err
		}
		b, err := docs.ReportCSV(r)
		if err := add("reports/"+kind+".csv", b, err); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// exportCSV writes rows like docs.ReportCSV: UTF-8 with BOM, semicolon separated, safe to open in spreadsheets.
func exportCSV(rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	for _, r := range rows {
		w.Write(docs.CSVRow(r))
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// shooterRows returns the shooters in the columns of the shooter import, one row per shooter and club.
func shooterRows(list []store.Shooter) [][]string {
	rows := [][]string{{"license", "firstname", "lastname", "birthday", "postalcode", "city", "club"}}
	for _, sh := range list {
		row := []string{sh.LicenseNumber, sh.Firstname, sh.Lastname, sh.Birthday, sh.Postalcode, sh.City}
		for _, c := range sh.Clubs {
			rows = append(rows, append(slices.Clone(row), c.Name))
		}
		if len(sh.Clubs) == 0 {
			rows = append(rows, append(row, ""))
		}
	}
	return rows
}

// resultRows returns every entry of an event with the columns of the result import and further ones after them.
func resultRows(d eventData, details map[int64]store.EntryDetail) [][]string {
	series, shots := 0, map[int]int{}
	for _, p := range d.order {
		series = max(series, len(p.Series))
		for i, s := range p.Series {
			if s.TrackShots {
				shots[i] = max(shots[i], s.Shots)
			}
		}
	}
	head := []string{"license", "firstname", "lastname", "birthday", "club", "programme", "multiplier", "remote"}
	for i := range series {
		head = append(head, fmt.Sprintf("s%d", i+1), fmt.Sprintf("m%d", i+1))
		for k := range shots[i] {
			head = append(head, fmt.Sprintf("s%d_%d", i+1, k+1))
		}
	}
	rows := [][]string{append(head, "attempt", "category", "range", "lane", "status", "registered", "completed", "price", "award", "total")}

	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	opt := func(v *int) string {
		if v == nil {
			return ""
		}
		return strconv.Itoa(*v)
	}
	loc := eventLoc(d.event.Timezone)
	for _, f := range d.facts {
		e, p := details[f.EntryID], d.programmes[f.ProgrammeID]
		remote, completed, total := "no", "", ""
		if f.Remote {
			remote = "yes"
		}
		if f.CompletedAt != nil {
			completed = f.CompletedAt.In(loc).Format(time.DateTime)
		}
		if len(e.Series) > 0 {
			total = num(f.Total)
		}
		row := []string{e.LicenseNumber, f.Firstname, f.Lastname, e.Birthday, f.ClubName, programmeTitle(p.Name, p.Variant), opt(e.Multiplier), remote}
		for i := range series {
			var r struct {
				points, mouches string
				shots           []float64
			}
			if i < len(e.Series) {
				r.points, r.mouches, r.shots = num(e.Series[i].Points), opt(e.Series[i].Mouches), e.Series[i].Shots
			}
			row = append(row, r.points, r.mouches)
			for k := range shots[i] {
				v := ""
				if k < len(r.shots) {
					v = num(r.shots[k])
				}
				row = append(row, v)
			}
		}
		rows = append(rows, append(row, strconv.Itoa(f.Attempt), string(f.Category), e.RangeName, opt(e.Lane), f.EntryStatus,
			f.RegisteredAt.In(loc).Format(time.DateTime), completed, num(f.Price), f.AwardName, total))
	}
	return rows
}
