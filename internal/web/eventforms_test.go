package web_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// pdfWords returns the text of a PDF via pdftotext, or "" (and skips the check) when it is not installed.
func pdfWords(t *testing.T, pdf []byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return ""
	}
	f := filepath.Join(t.TempDir(), "doc.pdf")
	os.WriteFile(f, pdf, 0o600)
	out, err := exec.Command("pdftotext", f, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestEventForms checks that an event's documents print through its chosen print forms and fall back
// to the built-in ones.
func TestEventForms(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	c := e.login("boss")
	ev := e.event(tid, "Match")
	main, _ := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{
		Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}},
		Awards: []domain.AwardTier{{Name: "Wreath", Kind: domain.AwardCard, Value: 15, Limits: []domain.AwardLimit{{AgeCategory: domain.Elite, Points: 90}}}},
	})
	sh, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "Anna", Lastname: "Winner", Birthday: "1990-01-01"}, nil)
	base := fmt.Sprintf("/api/tenants/%d", tid)
	evPath := fmt.Sprintf("%s/events/%d", base, ev)
	code, b := e.do(c, "POST", evPath+"/registrations", web.RegistrationInput{ShooterID: sh, Programmes: []domain.ProgrammeChoice{{ProgrammeID: main}}})
	expect(t, "register", code, 201, b)
	var reg store.Registration
	json.Unmarshal(b, &reg)
	code, b = e.do(c, "PUT", fmt.Sprintf("%s/entries/%d/results", base, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": 95}}})
	expect(t, "results", code, 200, b)
	wreath := fmt.Sprintf("%s/entries/%d/wreath-card", base, reg.Entries[0].ID)
	strip := fmt.Sprintf("%s/registrations/%d/documents/control_strip", base, reg.ID)

	code, b = e.do(c, "GET", wreath, nil)
	expect(t, "built-in wreath card", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, "Winner") {
		t.Fatalf("built-in wreath card: %s", txt)
	}
	code, b = e.do(c, "GET", strip, nil)
	expect(t, "built-in control strip", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, fmt.Sprintf("ID %d", reg.ID)) {
		t.Fatalf("built-in control strip: %s", txt)
	}
	zurich, _ := time.LoadLocation("Europe/Zurich")
	today := time.Now().In(zurich).Format("02.01.2006")
	for _, doc := range []string{wreath, fmt.Sprintf("%s/registrations/%d/documents/lane_sheet", base, reg.ID)} {
		code, b = e.do(c, "GET", doc, nil)
		expect(t, doc, code, 200, b)
		if txt := pdfWords(t, b); txt != "" && (!strings.Contains(txt, today) || strings.Contains(txt, "20.11.2026")) {
			t.Fatalf("%s is not dated with the day of the registration %s: %s", doc, today, txt)
		}
	}

	for doc, want := range map[string][]string{"lane_sheet": {"LANE _____\n", "\n–\n"}, "result_sheet": {"\n–\n"}} {
		code, b = e.do(c, "GET", fmt.Sprintf("%s/registrations/%d/documents/%s", base, reg.ID, doc), nil)
		expect(t, doc+" without lane and license", code, 200, b)
		txt := pdfWords(t, b)
		for _, w := range want {
			if txt != "" && !strings.Contains(txt, w) {
				t.Fatalf("%s has no %q: %s", doc, w, txt)
			}
		}
	}

	form := func(name, source, text string) int64 {
		code, b := e.do(c, "POST", base+"/layouts", map[string]any{"name": name, "width": 105, "height": 148, "source": source,
			"elements": []map[string]any{{"type": "text", "x": 10, "y": 10, "value": text}}})
		expect(t, "form "+name, code, 201, b)
		var l store.Layout
		json.Unmarshal(b, &l)
		return l.ID
	}
	card := form("Own card", "results", "CARD {{shooter.lastname}} {{award.value}}")
	label := form("Own strip", "registration", "STRIP {{passes}}")
	lane := form("Own lane sheet", "registration", "LANES {{p1.title}} {{p1.shots}}")
	result := form("Own result sheet", "registration", "RESULT {{p1.s1}} {{p1.total}}/{{p1.max}} {{p1.award}}")
	update := func(set map[string]any) (int, []byte) {
		return e.do(c, "PUT", evPath, map[string]any{"name": "Match", "startsOn": "2026-11-20", "settings": set})
	}
	code, b = update(map[string]any{"wreathCardFormId": label})
	expect(t, "registration form as wreath card", code, 422, b)
	code, b = update(map[string]any{"resultSheetFormId": card})
	expect(t, "results form as result sheet", code, 422, b)
	code, b = update(map[string]any{"wreathCardFormId": card, "controlStripFormId": label,
		"laneSheetFormId": lane, "resultSheetFormId": result, "printAwardValue": true})
	expect(t, "choose the forms", code, 204, b)

	code, b = e.do(c, "GET", wreath, nil)
	expect(t, "own wreath card", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, "CARD Winner CHF 15.00") {
		t.Fatalf("own wreath card: %s", txt)
	}
	code, b = e.do(c, "GET", strip, nil)
	expect(t, "own control strip", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, "STRIP P") {
		t.Fatalf("own control strip: %s", txt)
	}

	for doc, want := range map[string]string{"lane_sheet": "LANES Main 10", "result_sheet": "RESULT 95 95/100 Wreath"} {
		code, b = e.do(c, "GET", fmt.Sprintf("%s/registrations/%d/documents/%s", base, reg.ID, doc), nil)
		expect(t, "own "+doc, code, 200, b)
		if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, want) {
			t.Fatalf("own %s: %s", doc, txt)
		}
	}

	code, b = e.do(c, "DELETE", fmt.Sprintf("%s/layouts/%d", base, card), nil)
	expect(t, "delete the card", code, 204, b)
	code, b = e.do(c, "GET", wreath, nil)
	expect(t, "back to the built-in card", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && strings.Contains(txt, "CARD") {
		t.Fatalf("deleted form still prints: %s", txt)
	}

	code, b = e.do(c, "GET", base+"/layouts/fields?source=registration", nil)
	expect(t, "registration fields", code, 200, b)
	if !strings.Contains(string(b), "registration.code") || strings.Contains(string(b), `"total"`) {
		t.Fatalf("registration fields: %s", b)
	}
	code, b = e.do(c, "GET", base+"/layouts/builtin", nil)
	expect(t, "built-in forms", code, 200, b)
	code, b = e.do(c, "PUT", fmt.Sprintf("%s/programmes/%d/form", base, main), map[string]any{"layoutId": label})
	expect(t, "registration form on a programme", code, 422, b)
}

// TestCertificates checks registration documents and certificates of a programme and of a classification class.
func TestCertificates(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()
	tid := e.tenant("Club")
	e.user("boss", tid, store.RoleAdmin)
	c := e.login("boss")
	ev := e.event(tid, "Match")
	main, _ := e.st.CreateProgramme(ctx, tid, ev, domain.ProgrammeDefinition{
		Name: "Main", Series: []domain.Series{{Shots: 10, MaxPoints: 100}}, Prices: []domain.Price{{AgeCategory: domain.Elite, Price: 10}}, Awards: []domain.AwardTier{},
	})
	base := fmt.Sprintf("/api/tenants/%d", tid)
	evPath := fmt.Sprintf("%s/events/%d", base, ev)
	club, _ := e.st.CreateClub(ctx, tid, store.ClubInput{Name: "SG Test", SSVNumber: "123456"})
	var regs []store.Registration
	for i, name := range []string{"Gold", "Silver", "Bronze"} {
		sh, _ := e.st.CreateShooter(ctx, tid, store.ShooterInput{Firstname: "Anna", Lastname: name, Birthday: "1990-01-01"}, []int64{club.ID})
		code, b := e.do(c, "POST", evPath+"/registrations", web.RegistrationInput{ShooterID: sh, ClubID: &club.ID, Programmes: []domain.ProgrammeChoice{{ProgrammeID: main}}})
		expect(t, "register "+name, code, 201, b)
		var reg store.Registration
		json.Unmarshal(b, &reg)
		regs = append(regs, reg)
		code, b = e.do(c, "PUT", fmt.Sprintf("%s/entries/%d/results", base, reg.Entries[0].ID), map[string]any{"series": []map[string]any{{"points": 99 - i}}})
		expect(t, "results "+name, code, 200, b)
	}
	form := func(name, source, text string) int64 {
		code, b := e.do(c, "POST", base+"/layouts", map[string]any{"name": name, "width": 210, "height": 148, "source": source,
			"elements": []map[string]any{{"type": "text", "x": 10, "y": 10, "value": text}}})
		expect(t, "form "+name, code, 201, b)
		var l store.Layout
		json.Unmarshal(b, &l)
		return l.ID
	}
	card := form("Participant card", "registration", "CARD {{shooter.lastname}} {{programmes}}")
	cert := form("Certificate", "rank", "RANK {{rank}} {{shooter.lastname}} {{ranking}} {{class}} {{club.ssv}}")

	code, b := e.do(c, "GET", fmt.Sprintf("%s/registrations/%d/forms/%d", base, regs[0].ID, card), nil)
	expect(t, "participant card", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, "CARD Gold Main") {
		t.Fatalf("participant card: %s", txt)
	}
	code, b = e.do(c, "GET", fmt.Sprintf("%s/registrations/%d/forms/%d", base, regs[0].ID, cert), nil)
	expect(t, "rank form as registration document", code, 422, b)

	code, b = e.do(c, "GET", fmt.Sprintf("%s/certificates?layout=%d&programme=%d&from=1&to=2", evPath, cert, main), nil)
	expect(t, "certificates of a programme", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && (!strings.Contains(txt, "RANK 1 Gold Main") || !strings.Contains(txt, "RANK 2 Silver") || strings.Contains(txt, "Bronze")) {
		t.Fatalf("certificates of ranks 1–2: %s", txt)
	}
	code, b = e.do(c, "GET", fmt.Sprintf("%s/certificates?layout=%d&programme=%d&from=5&to=9", evPath, cert, main), nil)
	expect(t, "nobody ranked", code, 409, b)

	code, b = e.do(c, "POST", evPath+"/classifications", map[string]any{"name": "Championship", "parts": []map[string]any{{"programmeId": main, "count": 1}},
		"tieBreak": []string{"series"}, "classes": []map[string]any{{"name": "Adults", "categories": []string{"elite"}}}})
	expect(t, "classification", code, 201, b)
	var cl store.Classification
	json.Unmarshal(b, &cl)
	code, b = e.do(c, "GET", fmt.Sprintf("%s/certificates?layout=%d&classification=%d&class=Adults&to=1", evPath, cert, cl.ID), nil)
	expect(t, "certificates of a class", code, 200, b)
	if txt := pdfWords(t, b); txt != "" && !strings.Contains(txt, "RANK 1 Gold Championship Adults 123456") {
		t.Fatalf("classification certificate: %s", txt)
	}

	code, b = e.do(c, "POST", base+"/print", map[string]any{"document": "certificate", "eventId": ev, "layoutId": cert, "programmeId": main})
	expect(t, "print certificates", code, 200, b)
	code, b = e.do(c, "POST", base+"/print", map[string]any{"document": "form", "registrationId": regs[1].ID, "layoutId": card})
	expect(t, "print a participant card", code, 200, b)
}
