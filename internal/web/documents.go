package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/docs"
	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/i18n"
	"github.com/standblatt/server/internal/modules"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/realtime"
	"github.com/standblatt/server/internal/store"
)

// categoryLabel returns the translated label of an age category; youth categories print as their code, e.g. U21.
func categoryLabel(l i18n.Lang, c domain.AgeCategory) string {
	switch c {
	case domain.Elite:
		return i18n.T(l, "Elite")
	case domain.Senior:
		return i18n.T(l, "Senior")
	case domain.Veteran:
		return i18n.T(l, "Veteran")
	case domain.SeniorVeteran:
		return i18n.T(l, "Senior veteran")
	}
	return strings.ToUpper(string(c))
}

var categoryShort = map[domain.AgeCategory]string{
	domain.U10: "U10", domain.U13: "U13", domain.U15: "U15", domain.U17: "U17", domain.U19: "U19", domain.U21: "U21",
	domain.Elite: "E", domain.Senior: "S", domain.Veteran: "V", domain.SeniorVeteran: "SV",
}

// swissDate formats a YYYY-MM-DD date as DD.MM.YYYY, empty when it does not parse.
func swissDate(iso string) string {
	if t, err := time.Parse(time.DateOnly, iso); err == nil {
		return t.Format("02.01.2006")
	}
	return ""
}

// rendered is a PDF together with where it may be printed.
type rendered struct {
	pdf      []byte
	filename string
	title    string
	document string
	rangeID  int64
	eventID  int64
}

// swissDateSpan writes the first and last of the days, "08.01.2027" or "20.12.2026–10.01.2027".
func swissDateSpan(days []string) string {
	if len(days) == 0 {
		return ""
	}
	first, last := swissDate(days[0]), swissDate(days[len(days)-1])
	if first == last {
		return first
	}
	return first + "–" + last
}

// printRange is the range a registration's documents print on: that of its lane, else the event's first.
func printRange(ev store.Event, reg *store.Registration) int64 {
	if reg != nil && reg.RangeID != nil {
		return *reg.RangeID
	}
	if len(ev.Ranges) > 0 {
		return ev.Ranges[0].ID
	}
	return 0
}

// docEvent returns the event header of documents with its days and language.
func docEvent(ev store.Event) docs.Event {
	return docs.Event{Name: ev.Name, Date: swissDateSpan(ev.Days), Organizer: ev.Organizer, Lang: i18n.Get(ev.Locale)}
}

// regEvent returns the event header of a registration's documents, dated with the day the shooter registered.
func regEvent(ev store.Event, reg store.Registration) docs.Event {
	d := docEvent(ev)
	d.Date = shootingDay(ev, reg)
	return d
}

// shootingDay is the day a registration was made in the event's time zone, as DD.MM.YYYY.
func shootingDay(ev store.Event, reg store.Registration) string {
	return reg.RegisteredAt.In(eventLoc(ev.Timezone)).Format("02.01.2006")
}

// docPerson returns the shooter block of documents for a registration.
func docPerson(l i18n.Lang, r store.Registration) docs.Person {
	return docs.Person{
		Lastname: r.Shooter.Lastname, Firstname: r.Shooter.Firstname, Birthday: swissDate(r.Shooter.Birthday), BirthYear: birthYear(r.Shooter.Birthday),
		License: r.Shooter.LicenseNumber, Club: r.ClubName, Category: categoryLabel(l, r.AgeCategory), CategoryShort: categoryShort[r.AgeCategory],
	}
}

// birthYear returns the year of a YYYY-MM-DD birthday, empty without one.
func birthYear(birthday string) string {
	if len(birthday) < 4 {
		return ""
	}
	return birthday[:4]
}

// filename joins the ASCII letters and digits of parts with underscores into a PDF file name.
func filename(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		for _, r := range p {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
				b.WriteRune(r)
			case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
				b.WriteByte('_')
			}
		}
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
			b.WriteByte('_')
		}
	}
	return strings.TrimSuffix(b.String(), "_") + ".pdf"
}

// registrationContext loads a registration with its event and the event's programmes, 404 when the registration is missing.
func (s *Server) registrationContext(ctx context.Context, tenantID, registrationID int64) (store.Registration, store.Event, []store.Programme, error) {
	reg, err := s.Store.GetRegistration(ctx, tenantID, registrationID)
	if err != nil {
		return reg, store.Event{}, nil, notFound(err, "Registration not found")
	}
	ev, err := s.Store.GetEvent(ctx, tenantID, reg.EventID)
	if err != nil {
		return reg, ev, nil, err
	}
	programmes, err := s.Store.ListProgrammes(ctx, tenantID, reg.EventID)
	return reg, ev, programmes, err
}

// pdfOp is a GET operation that answers a PDF.
func pdfOp(op, tag, path, summary string) huma.Operation {
	return huma.Operation{
		OperationID: op, Method: http.MethodGet, Path: path, Tags: []string{tag}, Summary: summary,
		Responses: map[string]*huma.Response{"200": {Description: "PDF", Content: map[string]*huma.MediaType{"application/pdf": {}}}},
	}
}

// renderRegistrationDoc renders the lane sheet, control strip or result sheet of a registration.
func (s *Server) renderRegistrationDoc(ctx context.Context, tenantID, registrationID int64, document string) (rendered, error) {
	reg, ev, programmes, err := s.registrationContext(ctx, tenantID, registrationID)
	if err != nil {
		return rendered{}, err
	}
	if k := documentModules[document]; k != "" {
		if err := requireModule(ev, k); err != nil {
			return rendered{}, err
		}
	}
	byID := map[int64]store.Programme{}
	for _, p := range programmes {
		byID[p.ID] = p
	}
	l := i18n.Get(ev.Locale)
	person := docPerson(l, reg)
	out := rendered{document: document, rangeID: printRange(ev, &reg), eventID: ev.ID}
	name := reg.Shooter.Lastname + " " + reg.Shooter.Firstname
	switch document {
	case store.DocLaneSheet:
		sheet := docs.LaneSheet{Event: regEvent(ev, reg), Person: person, RegistrationID: reg.ID, Lane: reg.Lane}
		if reg.RangeID != nil && len(ev.Ranges) > 1 {
			for _, r := range ev.Ranges {
				if r.ID == *reg.RangeID {
					sheet.Range = r.Name
				}
			}
		}
		for _, e := range reg.Entries {
			p := byID[e.ProgrammeID]
			lp := docs.LaneSheetProgramme{Title: programmeTitle(p.Name, p.Variant), Shots: p.Shots, Barcode: p.Barcode}
			if len(e.CombinedSeries) > 0 && p.CombinableWithID != nil {
				t := byID[*p.CombinableWithID]
				lp.CombinedWith, lp.Shots = programmeTitle(t.Name, t.Variant), 0
			}
			sheet.Programmes = append(sheet.Programmes, lp)
		}
		out.pdf, err = docs.RenderLaneSheet(sheet)
		out.filename, out.title = filename("Lane_sheet", reg.Shooter.LicenseNumber, reg.Shooter.Lastname), i18n.Tf(l, "Lane sheet %s", name)
	case store.DocControlStrip:
		layout, images, err := s.eventLayout(ctx, tenantID, ev.Settings.ControlStripFormID, docs.BuiltinControlStrip)
		if err != nil {
			return out, err
		}
		sh, club, err := s.shooterClub(ctx, tenantID, reg)
		if err != nil {
			return out, err
		}
		out.pdf, err = docs.RenderLayout(layout, []map[string]string{registrationValues(l, ev, sh, club, reg, programmes)}, nil, images, false)
		out.filename, out.title = filename("Control_strip", reg.Shooter.LicenseNumber, reg.Shooter.Lastname), i18n.Tf(l, "Control strip %s", name)
		return out, err
	case store.DocResultSheet:
		sheet, err := s.resultSheet(ctx, tenantID, reg.ID)
		if err != nil {
			return out, err
		}
		rs := docs.ResultSheet{Event: regEvent(ev, reg), Person: person}
		for _, er := range sheet.Entries {
			if er.Status != "completed" {
				return out, conflict("Not all programmes have results yet")
			}
			points := make([]float64, len(er.Results))
			for i, r := range er.Results {
				points[i] = r.Points
			}
			award := ""
			if er.Award != nil {
				award = er.Award.Name
			}
			rs.Programmes = append(rs.Programmes, docs.ResultSheetProgramme{Title: er.Title, Series: points, Total: er.Total, MaxPoints: er.MaxPoints, Award: award})
		}
		if slices.Contains(ev.Modules, modules.PublicRanking) {
			code, err := s.Store.RankingCode(ctx, tenantID, reg.ID)
			if err != nil {
				return out, err
			}
			rs.RankingURL = s.link(ctx, "/r/"+code)
		}
		out.pdf, err = docs.RenderResultSheet(rs)
		out.filename, out.title = filename("Result_sheet", reg.Shooter.Lastname, reg.Shooter.Firstname), i18n.Tf(l, "Result sheet %s", name)
		return out, err
	default:
		return out, invalid("Unknown document %s", document)
	}
	return out, err
}

// renderWreathCard renders the wreath card of an entry, 409 when its award is not a wreath card.
func (s *Server) renderWreathCard(ctx context.Context, tenantID, entryID int64) (rendered, error) {
	f, err := s.entryFormValues(ctx, tenantID, entryID)
	if err != nil {
		return rendered{}, err
	}
	if f.result.Award == nil || f.result.Award.Kind != domain.AwardCard {
		return rendered{}, conflict("This programme has no wreath card award")
	}
	layout, images, err := s.eventLayout(ctx, tenantID, f.ev.Settings.WreathCardFormID, docs.BuiltinWreathCard)
	if err != nil {
		return rendered{}, err
	}
	l := i18n.Get(f.ev.Locale)
	name := f.reg.Shooter.Lastname + " " + f.reg.Shooter.Firstname
	pdf, err := docs.RenderLayout(layout, []map[string]string{f.values}, nil, images, false)
	return rendered{
		pdf: pdf, filename: filename("Wreath_card", f.reg.Shooter.Lastname, f.reg.Shooter.Firstname), title: i18n.Tf(l, "Wreath card %s", name),
		document: store.DocWreathCard, rangeID: printRange(f.ev, &f.reg), eventID: f.ev.ID,
	}, err
}

// renderRanking renders the ranking list PDF of a programme, kiosk-hidden programmes included.
func (s *Server) renderRanking(ctx context.Context, tenantID, programmeID int64) (rendered, error) {
	p, err := s.Store.GetProgramme(ctx, tenantID, programmeID)
	if err != nil {
		return rendered{}, notFound(err, "Programme not found")
	}
	ev, err := s.Store.GetEvent(ctx, tenantID, p.EventID)
	if err != nil {
		return rendered{}, err
	}
	rankings, err := s.rankings(ctx, tenantID, p.EventID, false)
	if err != nil {
		return rendered{}, err
	}
	list := docs.RankingList{Event: docEvent(ev), Title: programmeTitle(p.Name, p.Variant), SeriesCount: len(p.Series), Generated: eventNow(ev)}
	for _, r := range rankings {
		if r.ProgrammeID != p.ID {
			continue
		}
		for _, l := range r.Lines {
			line := docs.RankingLine{
				Rank: l.Rank, Lastname: l.Lastname, Firstname: l.Firstname, BirthYear: l.BirthYear,
				CategoryShort: categoryShort[l.Category], Club: l.Club, Series: l.Series, Total: l.Total, Remote: l.Remote,
			}
			if r.Repeatable {
				line.Note = fmt.Sprintf("(%d/%d)", l.Attempt, l.Attempts)
			}
			if l.Multiplier != nil {
				line.Note = strings.TrimSpace(fmt.Sprintf("%s ×%d", line.Note, *l.Multiplier))
			}
			list.Lines = append(list.Lines, line)
		}
	}
	pdf, err := docs.RenderRankingList(list)
	return rendered{pdf: pdf, filename: filename("Ranking", p.Name, p.Variant)}, err
}

// PDFOutput is a PDF shown in the browser.
type PDFOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	Body               []byte
}

// pdfOut turns a rendered document into an inline PDF response.
func pdfOut(r rendered, err error) (*PDFOutput, error) {
	if err != nil {
		return nil, err
	}
	return &PDFOutput{ContentType: "application/pdf", ContentDisposition: fmt.Sprintf(`inline; filename="%s"`, r.filename), Body: r.pdf}, nil
}

// PrintRequest names what to print: a registration document, the wreath card or print form of an entry, a print
// form of a registration (registrationId and layoutId) or certificates (eventId and the fields of Certificates).
type PrintRequest struct {
	Document       string `json:"document" enum:"lane_sheet,control_strip,result_sheet,wreath_card,form,certificate"`
	RegistrationID int64  `json:"registrationId,omitempty" required:"false"`
	EntryID        int64  `json:"entryId,omitempty" required:"false"`
	EventID        int64  `json:"eventId,omitempty" required:"false"`
	Certificates
}

// PrintResult tells whether the document went to a printer; if not, the client shows the PDF instead.
type PrintResult struct {
	Queued bool  `json:"queued"`
	JobID  int64 `json:"jobId,omitempty"`
}

// registerDocuments registers the PDF endpoints and the print endpoint.
func (s *Server) registerDocuments(api huma.API) {
	type regDocIn struct {
		RegistrationPath
		Document string `path:"document" enum:"lane_sheet,control_strip,result_sheet"`
	}
	huma.Register(api, withNeeds(pdfOp("registration-document", "documents", "/api/tenants/{tenantId}/registrations/{registrationId}/documents/{document}", ""), "", permissions.EventsOperate),
		func(ctx context.Context, in *regDocIn) (*PDFOutput, error) {
			if _, _, err := s.access(ctx, in.TenantID); err != nil {
				return nil, err
			}
			if err := s.helperDocument(ctx, in.TenantID, in.RegistrationID, 0, in.Document); err != nil {
				return nil, err
			}
			return pdfOut(s.renderRegistrationDoc(ctx, in.TenantID, in.RegistrationID, in.Document))
		})
	huma.Register(api, withNeeds(pdfOp("wreath-card", "documents", "/api/tenants/{tenantId}/entries/{entryId}/wreath-card", ""), modules.Awards, permissions.EventsOperate),
		func(ctx context.Context, in *EntryPath) (*PDFOutput, error) {
			if _, _, err := s.access(ctx, in.TenantID); err != nil {
				return nil, err
			}
			return pdfOut(s.renderWreathCard(ctx, in.TenantID, in.EntryID))
		})
	huma.Register(api, withNeeds(pdfOp("ranking-pdf", "documents", "/api/tenants/{tenantId}/programmes/{programmeId}/ranking", ""), "", permissions.EventsView),
		func(ctx context.Context, in *ProgrammePath) (*PDFOutput, error) {
			if _, _, err := s.access(ctx, in.TenantID); err != nil {
				return nil, err
			}
			return pdfOut(s.renderRanking(ctx, in.TenantID, in.ProgrammeID))
		})

	type printIn struct {
		TenantPath
		Body PrintRequest
	}
	type printOut struct{ Body PrintResult }
	huma.Register(api, huma.Operation{
		OperationID: "print", Metadata: needs("", permissions.EventsOperate), Method: http.MethodPost, Path: "/api/tenants/{tenantId}/print", Tags: []string{"documents"},
		Summary: "Send a document to the printer of its range; queued is false when no printer is set up or no agent is online",
	}, func(ctx context.Context, in *printIn) (*printOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		if err := s.helperDocument(ctx, in.TenantID, in.Body.RegistrationID, in.Body.EntryID, in.Body.Document); err != nil {
			return nil, err
		}
		var r rendered
		var err error
		switch in.Body.Document {
		case store.DocWreathCard:
			r, err = s.renderWreathCard(ctx, in.TenantID, in.Body.EntryID)
		case store.DocForm:
			if in.Body.EntryID == 0 {
				r, err = s.renderRegistrationForm(ctx, in.TenantID, in.Body.RegistrationID, in.Body.LayoutID)
			} else {
				r, err = s.renderForm(ctx, in.TenantID, in.Body.EntryID)
			}
		case store.DocCertificate:
			r, err = s.renderCertificates(ctx, in.TenantID, in.Body.EventID, in.Body.Certificates)
		default:
			r, err = s.renderRegistrationDoc(ctx, in.TenantID, in.Body.RegistrationID, in.Body.Document)
		}
		if err != nil {
			return nil, err
		}
		id, err := s.Store.EnqueuePrint(ctx, in.TenantID, r.rangeID, &r.eventID, r.document, r.title, r.pdf)
		if errors.Is(err, store.ErrNoPrinter) {
			return &printOut{Body: PrintResult{}}, nil
		}
		if err != nil {
			return nil, err
		}
		s.notify(ctx, in.TenantID, r.eventID, realtime.TopicPrint)
		return &printOut{Body: PrintResult{Queued: true, JobID: id}}, nil
	})
}
