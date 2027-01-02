// Package docs renders the printed documents as PDF: ranking list, reports and print forms (layouts),
// among them the built-in lane sheet, control strip, result sheet and wreath card. It works on plain data and knows nothing about storage or HTTP.
package docs

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"codeberg.org/go-pdf/fpdf/contrib/barcode"
	"github.com/boombuler/barcode/qr"

	"github.com/standblatt/server/internal/i18n"
)

// Event is the event as printed in document headers; Lang is the language of the documents.
type Event struct {
	Name string
	Date string
	Lang i18n.Lang
}

// Person is the shooter as printed on a document.
type Person struct {
	Lastname      string
	Firstname     string
	Birthday      string
	BirthYear     string
	License       string
	Club          string
	Category      string
	CategoryShort string
}

// Code is the content of the registration QR code that scanners type into the search field.
func Code(registrationID int64, license string) string {
	if license == "" {
		license = "0"
	}
	return fmt.Sprintf("REGCODEAAAA%dAAAAL%s", registrationID, license)
}

type doc struct {
	*fpdf.Fpdf
	tr func(string) string
}

// newDoc starts a PDF in millimetres, in a standard size or, when size is empty, a custom w×h page.
func newDoc(orientation, size string, w, h float64) *doc {
	var pdf *fpdf.Fpdf
	if size == "" {
		pdf = fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: w, Ht: h}, OrientationStr: orientation})
	} else {
		pdf = fpdf.New(orientation, "mm", size, "")
	}
	pdf.SetCreator("Standblatt", true)
	pdf.SetAutoPageBreak(false, 0)
	return &doc{Fpdf: pdf, tr: pdf.UnicodeTranslatorFromDescriptor("")}
}

// text writes s in a cell at x, y in Helvetica, translated to cp1252.
func (d *doc) text(x, y, w, h float64, style string, size float64, align, s string) {
	d.SetFont("Helvetica", style, size)
	d.SetXY(x, y)
	d.CellFormat(w, h, d.tr(s), "", 0, align, false, 0, "")
}

// fit shortens s with an ellipsis until it fits into width w.
func (d *doc) fit(s string, w float64) string {
	if d.GetStringWidth(d.tr(s)) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && d.GetStringWidth(d.tr(string(r)+"…")) > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// qr draws a QR code of code as a square of the given size at x, y.
func (d *doc) qr(code string, x, y, size float64) {
	key := barcode.RegisterQR(d.Fpdf, code, qr.H, qr.Unicode)
	barcode.Barcode(d.Fpdf, key, x, y, size, size, false)
}

// bytes returns the finished PDF.
func (d *doc) bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := d.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Points formats a score: whole numbers without decimals, otherwise one decimal.
func Points(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// digits keeps only the digits of s and pads them to an even length with a leading zero, as I25 needs.
func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if b.Len()%2 == 1 {
		return "0" + b.String()
	}
	return b.String()
}

// orDash returns s, or a dash when s is empty.
func orDash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

// RankingLine is one line of a printed ranking; Note follows the name, e.g. the counting attempt,
// and Remote adds a boxed R that the header explains.
type RankingLine struct {
	Rank          int
	Lastname      string
	Firstname     string
	BirthYear     string
	CategoryShort string
	Club          string
	Series        []float64
	Total         float64
	Note          string
	Remote        bool
}

// RankingList is the ranking of one programme for printing.
type RankingList struct {
	Event       Event
	Title       string
	SeriesCount int
	Lines       []RankingLine
	Generated   time.Time
}

// RenderRankingList renders a ranking on A4 portrait, repeating the column header on every page.
func RenderRankingList(r RankingList) ([]byte, error) {
	d := newDoc("P", "A4", 0, 0)
	l := r.Event.Lang
	left, width := 10.0, 190.0
	fixed := []float64{10, 12, 10}
	seriesW, totalW := 11.0, 14.0
	rest := width - fixed[0] - fixed[1] - fixed[2] - totalW - seriesW*float64(r.SeriesCount)
	nameW := rest * 0.5
	clubW := rest - nameW
	cols := []struct {
		title string
		w     float64
		align string
	}{{i18n.T(l, "Rank"), fixed[0], "C"}, {i18n.T(l, "Name"), nameW, "L"}, {i18n.T(l, "Year"), fixed[1], "C"}, {i18n.T(l, "Cat."), fixed[2], "C"}, {i18n.T(l, "Club"), clubW, "L"}}
	for i := 0; i < r.SeriesCount; i++ {
		cols = append(cols, struct {
			title string
			w     float64
			align string
		}{i18n.Tf(l, "S%d", i+1), seriesW, "C"})
	}
	cols = append(cols, struct {
		title string
		w     float64
		align string
	}{i18n.T(l, "Total"), totalW, "R"})

	head := func(y float64) float64 {
		d.SetFillColor(229, 231, 235)
		x := left
		for _, c := range cols {
			d.SetFont("Helvetica", "B", 7)
			d.SetXY(x, y)
			d.CellFormat(c.w, 5, d.tr(c.title), "1", 0, c.align, true, 0, "")
			x += c.w
		}
		return y + 5
	}
	podium := [][3]int{{254, 243, 199}, {229, 231, 235}, {254, 215, 170}}

	d.AddPage()
	d.text(left, 10, width, 6, "B", 12, "C", i18n.T(l, "RANKING"))
	d.text(left, 17, width, 5, "B", 10, "C", r.Event.Name)
	d.text(left, 23, width, 5, "B", 9, "C", r.Title)
	d.SetTextColor(80, 80, 80)
	info := i18n.Tf(l, "Shooters: %d", len(r.Lines)) + " · " + r.Event.Date
	if slices.ContainsFunc(r.Lines, func(x RankingLine) bool { return x.Remote }) {
		info += " · R: " + i18n.T(l, "Remote = shot elsewhere")
	}
	d.text(left, 29, width, 4, "", 8, "C", info)
	d.SetTextColor(0, 0, 0)
	y := head(38)
	for _, l := range r.Lines {
		if y > 280 {
			d.AddPage()
			y = head(10)
		}
		fill := l.Rank <= 3
		if fill {
			c := podium[l.Rank-1]
			d.SetFillColor(c[0], c[1], c[2])
		}
		d.SetFont("Helvetica", "", 7)
		values := []string{strconv.Itoa(l.Rank), "", orDash(l.BirthYear), l.CategoryShort, d.fit(l.Club, clubW-2)}
		for i := 0; i < r.SeriesCount; i++ {
			v := "–"
			if i < len(l.Series) {
				v = Points(l.Series[i])
			}
			values = append(values, v)
		}
		values = append(values, Points(l.Total))
		x := left
		for i, c := range cols {
			style := ""
			if i == 0 || i == len(cols)-1 && l.Rank <= 3 {
				style = "B"
			}
			d.SetFont("Helvetica", style, 7)
			d.SetXY(x, y)
			d.CellFormat(c.w, 4.5, d.tr(values[i]), "1", 0, c.align, fill, 0, "")
			if i == 1 {
				d.SetFont("Helvetica", "B", 7)
				d.SetXY(x+0.5, y)
				note := ""
				if l.Note != "" {
					note = " " + l.Note
				}
				noteW := d.GetStringWidth(d.tr(note))
				if l.Remote {
					noteW += 4
				}
				last := d.fit(l.Lastname, c.w-3-noteW)
				lastW := d.GetStringWidth(d.tr(last)) + 0.5
				d.CellFormat(lastW, 4.5, d.tr(last), "", 0, "L", false, 0, "")
				rest := c.w - lastW - 2
				d.SetFont("Helvetica", "", 7)
				d.SetX(x + 0.5 + lastW)
				first := d.tr(d.fit(" "+l.Firstname, rest-noteW) + note)
				d.CellFormat(rest, 4.5, first, "", 0, "L", false, 0, "")
				if l.Remote {
					d.SetXY(x+lastW+d.GetStringWidth(first)+2.5, y+0.75)
					d.SetFont("Helvetica", "B", 5.5)
					d.CellFormat(3, 3, "R", "1", 0, "C", false, 0, "")
				}
			}
			x += c.w
		}
		y += 4.5
	}
	d.SetTextColor(100, 100, 100)
	d.text(left, 287, width, 4, "", 7, "C", i18n.Tf(l, "Generated %s", r.Generated.Format("02.01.2006 15:04"))+" · www.standblatt.ch")
	return d.bytes()
}
