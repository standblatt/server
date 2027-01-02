package docs

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/standblatt/server/internal/i18n"
)

var person = Person{
	Lastname: "Böckli", Firstname: "Fritz", Birthday: "02.05.1930", BirthYear: "1930", License: "114870",
	Club: "Frauenfeld Stadtschützen Gesellschaft mit einem sehr langen Namen", Category: "Senior veteran", CategoryShort: "SV",
}

func pdfText(t *testing.T, pdf []byte) string {
	t.Helper()
	if dir := os.Getenv("DOCS_OUT"); dir != "" {
		os.WriteFile(dir+"/"+strings.ReplaceAll(t.Name(), "/", "_")+".pdf", pdf, 0o644)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", pdf[:min(20, len(pdf))])
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return ""
	}
	f, _ := os.CreateTemp(t.TempDir(), "*.pdf")
	f.Write(pdf)
	f.Close()
	out, err := exec.Command("pdftotext", "-layout", f.Name(), "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func pageSize(t *testing.T, pdf []byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdfinfo"); err != nil {
		return ""
	}
	f, _ := os.CreateTemp(t.TempDir(), "*.pdf")
	f.Write(pdf)
	f.Close()
	out, _ := exec.Command("pdfinfo", f.Name()).Output()
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(l, "Page size:") {
			return strings.TrimSpace(strings.TrimPrefix(l, "Page size:"))
		}
	}
	return ""
}

func expectText(t *testing.T, text string, want ...string) {
	t.Helper()
	if text == "" {
		return
	}
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q in:\n%s", w, text)
		}
	}
}

func TestCode(t *testing.T) {
	if got := Code(42, ""); got != "REGCODEAAAA42AAAAL0" {
		t.Fatal(got)
	}
	if got := Code(42, "013756"); got != "REGCODEAAAA42AAAAL013756" {
		t.Fatal(got)
	}
}

// sheetValues are the values of person's registration with n programmes.
func sheetValues(n int) map[string]string {
	v := map[string]string{"event.name": "Indoor 2026", "event.date": "20.11.2026", "event.organizer": "SV Muster", "shooter.name": "Böckli Fritz",
		"shooter.birthday": "02.05.1930", "shooter.birthyear": "1930", "club": person.Club, "registration": "42", "registration.code": Code(42, "")}
	for i := 1; i <= n; i++ {
		for k, s := range map[string]string{"title": fmt.Sprintf("Main %d", i), "shots": "20", "barcode": "706625002584250(75)",
			"s1": "95", "s2": "88.5", "total": "183.5", "max": "200", "award": "Wreath"} {
			v[programmeKey(i, k)] = s
		}
	}
	return v
}

// renderBuiltin renders a built-in form with values and checks its number of pages.
func renderBuiltin(t *testing.T, key string, v map[string]string, pages int) []byte {
	t.Helper()
	l, _ := Builtin(key, i18n.Get("en"))
	pdf, err := RenderLayout(i18n.Get("en"), l, []map[string]string{v}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(pdf, []byte("/Type /Page\n")); got != pages {
		t.Errorf("%d pages, want %d", got, pages)
	}
	if s := pageSize(t, pdf); s != "" && !strings.HasPrefix(s, "419.5") {
		t.Errorf("the sheet should be A5, got %s", s)
	}
	return pdf
}

// TestLaneSheet checks the built-in lane sheet, also when its programmes need a second page.
func TestLaneSheet(t *testing.T) {
	v := sheetValues(1)
	v["lane"] = "7"
	v["p2.title"], v["p2.combined"] = "Section", "Main"
	expectText(t, pdfText(t, renderBuiltin(t, BuiltinLaneSheet, v, 1)), "LANE SHEET", "Indoor 2026", "Böckli Fritz, 02.05.1930", "LANE 7", "Main 1 – 20 shots", "070662500258425075", "Combined with Main")
	expectText(t, pdfText(t, renderBuiltin(t, BuiltinLaneSheet, sheetValues(8), 2)), "Main 1 –", "Main 5 –", "Main 6 –", "Main 8 –")
}

// TestSheetEventName checks that a long event name is not shortened on the built-in sheets.
func TestSheetEventName(t *testing.T) {
	const name = "42. Cantonal Airgun Championship 2027"
	for _, key := range []string{BuiltinLaneSheet, BuiltinResultSheet} {
		v := sheetValues(1)
		v["event.name"] = name
		expectText(t, pdfText(t, renderBuiltin(t, key, v, 1)), name)
	}
}

func TestControlStrip(t *testing.T) {
	l, _ := Builtin(BuiltinControlStrip, i18n.Get("en"))
	pdf, err := RenderLayout(i18n.Get("en"), l, []map[string]string{{"event.name": "Indoor 2026", "shooter.lastname": "Böckli", "shooter.firstname": "Fritz",
		"shooter.birthday": "02.05.1930", "club": "SV", "category.short": "SV", "passes": "P1 P2 + P0", "registration": "42", "registration.code": Code(42, "")}}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	expectText(t, pdfText(t, pdf), "Böckli Fritz", "SV", "P1 P2 + P0", "ID 42")
	if s := pageSize(t, pdf); s != "" && !strings.HasPrefix(s, "255.9") && !strings.HasPrefix(s, "256") {
		t.Errorf("label should be 90.3 × 29 mm landscape, got %s", s)
	}
}

// TestResultSheet checks the built-in result sheet with the link to the ranking, also over several pages, and that
// programmes without results are left out.
func TestResultSheet(t *testing.T) {
	const url = "https://app.example.org/r/AbCdEfGhIjKlMnOpQrStUv"
	for n, pages := range map[int]int{1: 1, 4: 1, 6: 2} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			v := sheetValues(n)
			v["ranking.url"], v["ranking.title"] = url, "Your rank and the ranking"
			v[programmeKey(n+1, "title")] = "Not shot yet"
			pdf := renderBuiltin(t, BuiltinResultSheet, v, pages)
			if !bytes.Contains(pdf, []byte("/URI ("+url+")")) {
				t.Error("the address is not a link")
			}
			text := pdfText(t, pdf)
			expectText(t, text, "RESULT SHEET", "Böckli Fritz, 1930", "88.5", "183.5 / 200", "Award: Wreath", fmt.Sprintf("Main %d", n), "Your rank and the ranking", url, "Thank you")
			if strings.Contains(text, "Not shot yet") {
				t.Error("a programme without results is on the sheet")
			}
		})
	}
}

func TestWreathCard(t *testing.T) {
	l, _ := Builtin(BuiltinWreathCard, i18n.Get("en"))
	pdf, err := RenderLayout(i18n.Get("en"), l, []map[string]string{{"shooter.lastname": "Böckli", "shooter.firstname": "Fritz", "shooter.birthyear": "1930", "club": "SV",
		"event.date": "20.11.2026", "award.value": "CHF 25.00", "award.value.words": "Twenty-five francs", "event.organizer": "SV Muster"}}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	expectText(t, pdfText(t, pdf), "Böckli", "CHF 25.00", "Twenty-five francs")
	if s := pageSize(t, pdf); s != "" && !strings.HasPrefix(s, "297.6") {
		t.Errorf("wreath card should be A6, got %s", s)
	}
}

func TestRankingList(t *testing.T) {
	var lines []RankingLine
	for i := 1; i <= 120; i++ {
		lines = append(lines, RankingLine{Rank: i, Lastname: "Shooter", Firstname: "Number", BirthYear: "1980", CategoryShort: "E", Club: person.Club, Series: []float64{95, 90}, Total: 185})
	}
	lines[1].Lastname, lines[1].Firstname, lines[1].Note, lines[1].Remote = "Oberhänsli-Winterberger", "Bernhardina-Magdalena", "(2/3)", true
	lines[2].Note, lines[2].Remote = "(2/3)", true
	pdf, err := RenderRankingList(RankingList{Event: Event{Name: "Indoor 2026", Date: "20.11.2026"}, Title: "Main", SeriesCount: 2, Lines: lines, Generated: time.Date(2026, 11, 20, 18, 5, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	text := pdfText(t, pdf)
	expectText(t, text, "RANKING", "Main", "Shooters: 120", "Generated 20.11.2026 18:05", "Oberhänsli-Winterberger")
	if text != "" && (strings.Count(text, "(2/3)") != 2 || !strings.Contains(text, "R: Remote = shot elsewhere")) {
		t.Errorf("a long name pushes the note out of the cell")
	}
	if text != "" && strings.Count(text, "Rank") < 2 {
		t.Errorf("column header should repeat on every page")
	}
}

func TestReport(t *testing.T) {
	var rows [][]string
	for i := 0; i < 70; i++ {
		rows = append(rows, []string{"Field match", "Stgw 90", "12", "CHF 240.00"})
	}
	r := Report{
		Title: "Financial report", Subtitle: "Indoor 2026", Summary: [][2]string{{"Revenue", "CHF 1'234.50"}},
		Sections: []Section{{
			Heading: "Revenue by programme",
			Columns: []Column{{"Programme", 4, "L"}, {"Variant", 2, "L"}, {"Participants", 1, "C"}, {"Revenue", 1.5, "R"}},
			Rows:    rows, Total: []string{"Total", "", "840", "CHF 16'800.00"},
		}},
		Generated: time.Date(2026, 11, 20, 18, 5, 0, 0, time.UTC),
	}
	pdf, err := RenderReport(r)
	if err != nil {
		t.Fatal(err)
	}
	text := pdfText(t, pdf)
	expectText(t, text, "Financial report", "Revenue by programme", "CHF 16'800.00", "page 2")
	if text != "" && strings.Count(text, "Participants") < 2 {
		t.Errorf("table header should repeat on the second page")
	}

	csvOut, err := ReportCSV(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(csvOut)
	if !strings.HasPrefix(s, "\xef\xbb\xbfFinancial report\n") || !strings.Contains(s, "\nProgramme;Variant;Participants;Revenue\n") ||
		!strings.Contains(s, "\nTotal;;840;CHF 16'800.00\n") || !strings.Contains(s, "Revenue;CHF 1'234.50") {
		t.Fatalf("csv:\n%s", s)
	}
}

// TestCSVRow checks that text from outside cannot run as a formula while numbers stay numbers.
func TestCSVRow(t *testing.T) {
	for in, want := range map[string]string{
		`=HYPERLINK("http://x","y")`: `'=HYPERLINK("http://x","y")`, "=1+2": "'=1+2", "@SUM(A1)": "'@SUM(A1)", "+cmd|' /C calc'!A0": "'+cmd|' /C calc'!A0",
		"-A1": "'-A1", " =A1": "' =A1", "\t=A1": "'\t=A1",
		"": "", "-": "-", "-5.50": "-5.50", "+41 71 000 00 00": "+41 71 000 00 00", "Hilltown": "Hilltown", "a=b": "a=b", "CHF -5.00": "CHF -5.00",
	} {
		if got := CSVRow([]string{in})[0]; got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	out, err := ReportCSV(Report{Title: "R", Sections: []Section{{Columns: []Column{{"Club", 1, "L"}}, Rows: [][]string{{"=A1"}}}}})
	if err != nil || !strings.Contains(string(out), "\n'=A1\n") {
		t.Errorf("report: %q %v", out, err)
	}
}
