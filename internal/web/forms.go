package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/standblatt/server/internal/docs"
	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/i18n"
	"github.com/standblatt/server/internal/modules"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
)

// LayoutPath identifies a print form of a tenant in the URL.
type LayoutPath struct {
	TenantID int64 `path:"tenantId"`
	LayoutID int64 `path:"layoutId"`
}

// LayoutField is a placeholder of print forms with a made-up example value.
type LayoutField struct {
	Key     string `json:"key"`
	Example string `json:"example"`
}

const maxBackgroundBytes = 4 << 20

// baseValues are the placeholder values every data source shares: the shooter, the club, the event, the day the
// shooter shot (event.date) and today.
func baseValues(ev store.Event, sh store.Shooter, club store.Club, p docs.Person, day string) map[string]string {
	loc := eventLoc(ev.Timezone)
	return map[string]string{
		"shooter.firstname": p.Firstname, "shooter.lastname": p.Lastname, "shooter.name": p.Lastname + " " + p.Firstname,
		"shooter.license": p.License, "shooter.birthday": p.Birthday, "shooter.birthyear": p.BirthYear,
		"shooter.postalcode": sh.Postalcode, "shooter.city": sh.City,
		"club": p.Club, "club.ssv": club.SSVNumber,
		"event.name": ev.Name, "event.date": day, "event.organizer": ev.Organizer,
		"category": p.Category, "today": time.Now().In(loc).Format("02.01.2006"),
	}
}

// registrationValues are the placeholder values of a registration, as printed onto its lane sheet, control strip,
// result sheet or another form with the registration as data source. The ranking's address is there once every
// programme has results.
func (s *Server) registrationValues(ctx context.Context, tenantID int64, ev store.Event, reg store.Registration, programmes []store.Programme) (map[string]string, error) {
	sh, club, err := s.shooterClub(ctx, tenantID, reg)
	if err != nil {
		return nil, err
	}
	sheet, err := resultSheet(ctx, s.Store, tenantID, reg.ID)
	if err != nil {
		return nil, err
	}
	l := i18n.Get(ev.Locale)
	p := docPerson(l, reg)
	v := baseValues(ev, sh, club, p, shootingDay(ev, reg))
	v["category.short"] = p.CategoryShort
	v["registration"] = strconv.FormatInt(reg.ID, 10)
	v["registration.code"] = docs.Code(reg.ID, reg.Shooter.LicenseNumber)
	if reg.Lane != nil {
		v["lane"] = strconv.Itoa(*reg.Lane)
	}
	if reg.RangeID != nil && len(ev.Ranges) > 1 {
		for _, r := range ev.Ranges {
			if r.ID == *reg.RangeID {
				v["range"] = r.Name
			}
		}
	}
	byID := map[int64]store.Programme{}
	for _, pr := range programmes {
		byID[pr.ID] = pr
	}
	var titles []string
	var passes []domain.PassesEntry
	for _, e := range reg.Entries {
		pr := byID[e.ProgrammeID]
		titles = append(titles, programmeTitle(pr.Name, pr.Variant))
		passes = append(passes, domain.PassesEntry{ProgrammeID: pr.ID, Series: len(pr.Series), CombinableWithID: pr.CombinableWithID, CombinedSeries: e.CombinedSeries})
	}
	v["programmes"] = strings.Join(titles, ", ")
	v["passes"] = domain.PassesText(passes)
	completed := true
	for i, er := range sheet.Entries {
		p := fmt.Sprintf("p%d.", i+1)
		v[p+"title"] = er.Title
		if er.CombinedFrom != "" {
			v[p+"combined"] = er.CombinedFrom
			v[p+"shots"] = "0"
		} else {
			v[p+"shots"], v[p+"barcode"] = strconv.Itoa(byID[er.ProgrammeID].Shots), byID[er.ProgrammeID].Barcode
		}
		if er.Status != "completed" {
			completed = false
			continue
		}
		for j, r := range er.Results {
			v[p+"s"+strconv.Itoa(j+1)] = docs.Points(r.Points)
		}
		v[p+"total"], v[p+"max"] = docs.Points(er.Total), strconv.Itoa(er.MaxPoints)
		if er.Award != nil {
			v[p+"award"] = er.Award.Name
		}
	}
	if completed && slices.Contains(ev.Modules, modules.PublicRanking) {
		code, err := s.Store.RankingCode(ctx, tenantID, reg.ID)
		if err != nil {
			return nil, err
		}
		v["ranking.title"], v["ranking.url"] = i18n.T(l, "Your rank and the ranking"), s.link(ctx, "/r/"+code)
	}
	return v, nil
}

// formValues are the placeholder values of an entry of a registration, as printed onto its form or wreath card.
func formValues(l i18n.Lang, ev store.Event, sh store.Shooter, club store.Club, reg store.Registration, er EntryResult) map[string]string {
	v := baseValues(ev, sh, club, docPerson(l, reg), shootingDay(ev, reg))
	v["programme"] = er.Title
	v["registration"] = strconv.FormatInt(reg.ID, 10)
	if reg.Lane != nil {
		v["lane"] = strconv.Itoa(*reg.Lane)
	}
	if len(er.Results) > 0 {
		v["total"], v["mouches"] = docs.Points(er.Total), strconv.Itoa(er.Mouches)
	}
	if er.Multiplier != nil {
		v["multiplier"] = strconv.Itoa(*er.Multiplier)
	}
	if er.Award != nil {
		v["award"] = er.Award.Name
		if ev.Settings.PrintAwardValue && er.Award.Value > 0 {
			v["award.value"] = fmt.Sprintf("CHF %.2f", er.Award.Value)
			v["award.value.words"] = domain.AmountInWords(ev.Locale, er.Award.Value)
		}
	}
	for i, r := range er.Results {
		n := "s" + strconv.Itoa(i+1)
		v[n] = docs.Points(r.Points)
		if r.Mouches != nil {
			v[n+".mouches"] = strconv.Itoa(*r.Mouches)
		}
		for j, shot := range r.Shots {
			v[n+".shot"+strconv.Itoa(j+1)] = docs.Points(shot)
		}
	}
	return v
}

// shooterClub loads the master data of the shooter and the club of a registration (an empty club without one).
func (s *Server) shooterClub(ctx context.Context, tenantID int64, reg store.Registration) (store.Shooter, store.Club, error) {
	var club store.Club
	sh, err := s.Store.GetShooter(ctx, tenantID, reg.Shooter.ID)
	if err != nil || reg.ClubID == nil {
		return sh, club, err
	}
	club, err = s.Store.GetClub(ctx, tenantID, *reg.ClubID)
	return sh, club, ignoreNotFound(err)
}

// eventLayout returns the print form an event chose for a built-in document, with its images, or the built-in form
// when the event chose none, the form is gone or has another data source, or the club switched print forms off.
func (s *Server) eventLayout(ctx context.Context, tenantID int64, chosen *int64, builtin string, lang i18n.Lang) (domain.Layout, map[int64][]byte, error) {
	def, _ := docs.Builtin(builtin, lang)
	if chosen == nil {
		return def, nil, nil
	}
	on, _, err := s.Store.ClubModules(ctx, tenantID)
	if err != nil || !slices.Contains(on, modules.Forms) {
		return def, nil, err
	}
	l, err := s.Store.GetLayout(ctx, tenantID, *chosen)
	if errors.Is(err, store.ErrNotFound) || err == nil && l.DataSource() != def.DataSource() {
		return def, nil, nil
	}
	if err != nil {
		return def, nil, err
	}
	images, err := s.Store.ImagesByID(ctx, tenantID, l.ImageIDs())
	return l.Layout, images, err
}

// checkEventForms answers 422 when an event chooses a print form for one of its documents that the club does
// not have or that prints another data source.
func (s *Server) checkEventForms(ctx context.Context, tenantID int64, set store.EventSettings) error {
	for _, c := range []struct {
		id     *int64
		source string
	}{{set.WreathCardFormID, domain.SourceResults}, {set.ControlStripFormID, domain.SourceRegistration},
		{set.LaneSheetFormID, domain.SourceRegistration}, {set.ResultSheetFormID, domain.SourceRegistration}} {
		if c.id == nil {
			continue
		}
		l, err := s.Store.GetLayout(ctx, tenantID, *c.id)
		if err != nil {
			return notFound(err, "Print form not found")
		}
		if l.DataSource() != c.source {
			return invalid("The print form %s prints another data source", l.Name)
		}
	}
	return nil
}

// entryForm is what a print form of an entry prints, with the event and registration it belongs to.
type entryForm struct {
	ev     store.Event
	reg    store.Registration
	result EntryResult
	values map[string]string
}

// entryFormValues loads what the form of an entry prints: the event, the shooter, the club and the results.
func (s *Server) entryFormValues(ctx context.Context, tenantID, entryID int64) (entryForm, error) {
	var f entryForm
	e, err := s.Store.GetEntry(ctx, tenantID, entryID)
	if err != nil {
		return f, notFound(err, "Programme of the registration not found")
	}
	sheet, err := resultSheet(ctx, s.Store, tenantID, e.RegistrationID)
	if err != nil {
		return f, err
	}
	if f.ev, err = s.Store.GetEvent(ctx, tenantID, e.EventID); err != nil {
		return f, err
	}
	sh, club, err := s.shooterClub(ctx, tenantID, sheet.Registration)
	if err != nil {
		return f, err
	}
	i := slices.IndexFunc(sheet.Entries, func(x EntryResult) bool { return x.EntryID == e.ID })
	f.reg, f.result = sheet.Registration, sheet.Entries[i]
	f.values = formValues(i18n.Get(f.ev.Locale), f.ev, sh, club, f.reg, f.result)
	return f, nil
}

// renderForm prints the results of an entry onto the print form of its programme; 409 when it has none.
func (s *Server) renderForm(ctx context.Context, tenantID, entryID int64) (rendered, error) {
	f, err := s.entryFormValues(ctx, tenantID, entryID)
	if err != nil {
		return rendered{}, err
	}
	values := f.values
	p, err := s.Store.GetProgramme(ctx, tenantID, f.result.ProgrammeID)
	if err != nil {
		return rendered{}, err
	}
	if p.LayoutID == nil {
		return rendered{}, conflict("This programme has no print form")
	}
	l, images, err := s.sourceForm(ctx, tenantID, *p.LayoutID, domain.SourceResults)
	if err != nil {
		return rendered{}, err
	}
	pdf, err := docs.RenderLayout(i18n.Get(f.ev.Locale), l.Layout, []map[string]string{values}, nil, images, false)
	name := values["shooter.name"]
	return rendered{
		pdf: pdf, filename: filename(l.Name, values["shooter.lastname"], values["shooter.firstname"]),
		title: l.Name + " " + name, document: store.DocForm, rangeID: printRange(f.ev, &f.reg), eventID: f.ev.ID,
	}, err
}

// registerForms registers the print forms: editing, background scans, previews, the form of a programme and of an entry.
func (s *Server) registerForms(api huma.API) {
	type layoutsOut struct{ Body []store.Layout }
	huma.Register(api, huma.Operation{
		OperationID: "list-layouts", Metadata: needs(modules.Forms, permissions.EventsView), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/layouts", Tags: []string{"forms"},
	}, func(ctx context.Context, in *TenantPath) (*layoutsOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		list, err := s.Store.ListLayouts(ctx, in.TenantID)
		return &layoutsOut{Body: list}, err
	})

	type fieldsIn struct {
		TenantPath
		Source string `query:"source" required:"false" enum:"results,registration,rank," doc:"The data source of the form; results when left out"`
	}
	type builtinLayout struct {
		Key    string            `json:"key" enum:"lane_sheet,control_strip,result_sheet,wreath_card"`
		Layout store.LayoutInput `json:"layout" doc:"Name is the key; the client names its copy"`
	}
	type builtinOut struct{ Body []builtinLayout }
	huma.Register(api, huma.Operation{
		OperationID: "list-builtin-layouts", Metadata: needs(modules.Forms, permissions.EventsView), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/layouts/builtin", Tags: []string{"forms"},
		Summary: "The built-in print forms (lane sheet, control strip, result sheet, wreath card) in the language of the request, to copy and change",
	}, func(ctx context.Context, in *TenantPath) (*builtinOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		out := &builtinOut{Body: []builtinLayout{}}
		for _, k := range docs.BuiltinKeys {
			l, _ := docs.Builtin(k, mailLang(ctx, ""))
			out.Body = append(out.Body, builtinLayout{Key: k, Layout: store.LayoutInput{Name: k, Layout: l}})
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "list-layout-fields", Metadata: needs(modules.Forms, permissions.EventsView), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/layouts/fields", Tags: []string{"forms"},
		Summary: "The placeholders of print forms with example values",
	}, func(ctx context.Context, in *fieldsIn) (*struct{ Body []LayoutField }, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		out := []LayoutField{}
		for k, v := range docs.SampleValues(in.Source) {
			out = append(out, LayoutField{Key: k, Example: v})
		}
		slices.SortFunc(out, func(a, b LayoutField) int { return strings.Compare(a.Key, b.Key) })
		return &struct{ Body []LayoutField }{Body: out}, nil
	})

	type layoutIn struct {
		TenantPath
		Body store.LayoutInput
	}
	type layoutOut struct{ Body store.Layout }
	huma.Register(api, huma.Operation{
		OperationID: "create-layout", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodPost, Path: "/api/tenants/{tenantId}/layouts", Tags: []string{"forms"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *layoutIn) (*layoutOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		in.Body.Name = strings.TrimSpace(in.Body.Name)
		if err := s.checkLayoutImages(ctx, in.TenantID, in.Body); err != nil {
			return nil, err
		}
		id, err := s.Store.CreateLayout(ctx, in.TenantID, in.Body)
		if err != nil {
			return nil, layoutConflict(err)
		}
		l, err := s.Store.GetLayout(ctx, in.TenantID, id)
		return &layoutOut{Body: l}, err
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-layout", Metadata: needs(modules.Forms, permissions.EventsView), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/layouts/{layoutId}", Tags: []string{"forms"},
	}, func(ctx context.Context, in *LayoutPath) (*layoutOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		l, err := s.Store.GetLayout(ctx, in.TenantID, in.LayoutID)
		return &layoutOut{Body: l}, notFound(err, "Print form not found")
	})

	type layoutUpdateIn struct {
		LayoutPath
		Body store.LayoutInput
	}
	huma.Register(api, huma.Operation{
		OperationID: "update-layout", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/layouts/{layoutId}", Tags: []string{"forms"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *layoutUpdateIn) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		in.Body.Name = strings.TrimSpace(in.Body.Name)
		if err := s.checkLayoutImages(ctx, in.TenantID, in.Body); err != nil {
			return nil, err
		}
		return nil, layoutConflict(s.Store.UpdateLayout(ctx, in.TenantID, in.LayoutID, in.Body))
	})

	huma.Register(api, huma.Operation{
		OperationID: "delete-layout", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodDelete, Path: "/api/tenants/{tenantId}/layouts/{layoutId}", Tags: []string{"forms"},
		Summary: "Delete a print form; programmes that use it no longer print a form", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *LayoutPath) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		return nil, notFound(s.Store.DeleteLayout(ctx, in.TenantID, in.LayoutID), "Print form not found")
	})

	type backgroundIn struct {
		LayoutPath
		RawBody huma.MultipartFormFiles[struct {
			File huma.FormFile `form:"file" contentType:"image/png,image/jpeg,application/octet-stream" required:"true"`
		}]
	}
	huma.Register(api, huma.Operation{
		OperationID: "set-layout-background", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/layouts/{layoutId}/background", Tags: []string{"forms"},
		Summary: "Store a scan of the empty form (PNG or JPEG) for the preview; it is never printed", DefaultStatus: http.StatusNoContent,
		MaxBodyBytes: maxBackgroundBytes + 64<<10,
	}, func(ctx context.Context, in *backgroundIn) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(in.RawBody.Data().File, maxBackgroundBytes+1))
		if err != nil {
			return nil, err
		}
		if len(b) > maxBackgroundBytes {
			return nil, invalid("The scan is larger than 4 MB")
		}
		if t := http.DetectContentType(b); t != "image/png" && t != "image/jpeg" {
			return nil, invalid("The scan must be a PNG or JPEG image")
		}
		return nil, notFound(s.Store.SetLayoutBackground(ctx, in.TenantID, in.LayoutID, b), "Print form not found")
	})

	huma.Register(api, huma.Operation{
		OperationID: "delete-layout-background", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodDelete, Path: "/api/tenants/{tenantId}/layouts/{layoutId}/background", Tags: []string{"forms"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *LayoutPath) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		return nil, notFound(s.Store.SetLayoutBackground(ctx, in.TenantID, in.LayoutID, nil), "Print form not found")
	})

	type imageOut struct {
		ContentType  string `header:"Content-Type"`
		CacheControl string `header:"Cache-Control"`
		Body         []byte
	}
	huma.Register(api, huma.Operation{
		OperationID: "get-layout-background", Metadata: needs(modules.Forms, permissions.FormsManage), Method: http.MethodGet, Path: "/api/tenants/{tenantId}/layouts/{layoutId}/background", Tags: []string{"forms"},
		Summary:   "The scan of the empty form, for the editor",
		Responses: map[string]*huma.Response{"200": {Description: "PNG or JPEG", Content: map[string]*huma.MediaType{"image/png": {}, "image/jpeg": {}}}},
	}, func(ctx context.Context, in *LayoutPath) (*imageOut, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		bg, err := s.Store.LayoutBackground(ctx, in.TenantID, in.LayoutID)
		if err != nil {
			return nil, notFound(err, "Print form not found")
		}
		if len(bg) == 0 {
			return nil, notFound(store.ErrNotFound, "The print form has no scan")
		}
		return &imageOut{ContentType: http.DetectContentType(bg), CacheControl: "no-cache", Body: bg}, nil
	})

	type previewIn struct {
		LayoutPath
		EntryID int64 `query:"entryId" required:"false" doc:"Fill in the results of this entry instead of made-up values"`
		Print   bool  `query:"print" required:"false" doc:"Render as printed: with the printer offset and without the background"`
	}
	huma.Register(api, withNeeds(pdfOp("preview-layout", "forms", "/api/tenants/{tenantId}/layouts/{layoutId}/preview", "The form with the scan of the empty form behind it"), modules.Forms, permissions.FormsManage),
		func(ctx context.Context, in *previewIn) (*PDFOutput, error) {
			if _, _, err := s.access(ctx, in.TenantID); err != nil {
				return nil, err
			}
			l, err := s.Store.GetLayout(ctx, in.TenantID, in.LayoutID)
			if err != nil {
				return nil, notFound(err, "Print form not found")
			}
			var bg []byte
			if !in.Print {
				if bg, err = s.Store.LayoutBackground(ctx, in.TenantID, in.LayoutID); err != nil {
					return nil, err
				}
			}
			values := docs.SampleValues(l.DataSource())
			if in.EntryID != 0 && l.DataSource() == domain.SourceResults {
				f, err := s.entryFormValues(ctx, in.TenantID, in.EntryID)
				if err != nil {
					return nil, err
				}
				values = f.values
			}
			images, err := s.Store.ImagesByID(ctx, in.TenantID, l.ImageIDs())
			if err != nil {
				return nil, err
			}
			pdf, err := docs.RenderLayout(mailLang(ctx, ""), l.Layout, []map[string]string{values}, bg, images, !in.Print)
			return pdfOut(rendered{pdf: pdf, filename: filename(l.Name, "preview")}, err)
		})

	huma.Register(api, withNeeds(pdfOp("entry-form", "forms", "/api/tenants/{tenantId}/entries/{entryId}/form", "The results of an entry printed onto the form of its programme"), modules.Forms, permissions.EventsOperate),
		func(ctx context.Context, in *EntryPath) (*PDFOutput, error) {
			if _, _, err := s.access(ctx, in.TenantID); err != nil {
				return nil, err
			}
			return pdfOut(s.renderForm(ctx, in.TenantID, in.EntryID))
		})

	type formIn struct {
		ProgrammePath
		Body struct {
			LayoutID *int64 `json:"layoutId,omitempty" required:"false" doc:"A print form of the club; leave out for none"`
		}
	}
	huma.Register(api, huma.Operation{
		OperationID: "set-programme-form", Metadata: needs(modules.Forms, permissions.EventsConfigure), Method: http.MethodPut, Path: "/api/tenants/{tenantId}/programmes/{programmeId}/form", Tags: []string{"programmes"},
		Summary: "Choose the print form of a programme; allowed while shooters are registered", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *formIn) (*struct{}, error) {
		if _, _, err := s.access(ctx, in.TenantID); err != nil {
			return nil, err
		}
		if in.Body.LayoutID != nil {
			if l, err := s.Store.GetLayout(ctx, in.TenantID, *in.Body.LayoutID); err == nil && l.DataSource() != domain.SourceResults {
				return nil, invalid("Only print forms of results can print a programme")
			}
		}
		return nil, s.programmeChanged(ctx, in.TenantID, in.ProgrammeID, notFound(s.Store.SetProgrammeLayout(ctx, in.TenantID, in.ProgrammeID, in.Body.LayoutID), "Programme or print form not found"))
	})
}

// layoutConflict maps a taken name to 409 and a missing form to 404.
func layoutConflict(err error) error {
	if errors.Is(err, store.ErrExists) {
		return conflict("A print form with this name already exists")
	}
	return notFound(err, "Print form not found")
}
