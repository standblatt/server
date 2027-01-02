package docs

import (
	"fmt"
	"strconv"

	"codeberg.org/go-pdf/fpdf/contrib/barcode"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/i18n"
)

// programmeKey is the placeholder of a field of the n-th programme of a registration, e.g. p1.title.
func programmeKey(n int, field string) string {
	return fmt.Sprintf("p%d.%s", n, field)
}

// block draws the programmes of a registration from the n-th on into the box of the element e, at least one, and
// returns the number of the next programme, which has no title when all are drawn. A block of results leaves out
// programmes without results.
func (d *doc) block(lang i18n.Lang, e domain.Element, values map[string]string, n int) int {
	y := e.Y
	for ; values[programmeKey(n, "title")] != ""; n++ {
		get := func(field string) string { return values[programmeKey(n, field)] }
		if e.Type == "results" && get("total") == "" {
			continue
		}
		h := programmeHeight(get)
		if e.Type == "results" {
			h = resultsHeight(get, e.W)
		}
		if y > e.Y && y+h > e.Y+e.H {
			return n
		}
		if e.Type == "results" {
			d.results(lang, get, e.X, y, e.W)
		} else {
			d.programme(lang, get, e.X, y, e.W)
		}
		y += h + 3
	}
	return n
}

// programmeHeight is the height of a programme in a block of programmes.
func programmeHeight(get func(string) string) float64 {
	if get("combined") == "" && digits(get("barcode")) != "" {
		return 16
	}
	return 7
}

// programme draws a box to tick, the title with the shots and the barcode of a programme, or the programme it
// takes its series from.
func (d *doc) programme(lang i18n.Lang, get func(string) string, x, y, w float64) {
	codeW := min(56, w*0.45)
	codeX := x + w - codeW
	shots, _ := strconv.Atoi(get("shots"))
	d.Rect(x, y+1, 3.5, 3.5, "D")
	d.SetFont("Helvetica", "", 10)
	d.text(x+6, y, codeX-x-8, 6, "", 10, "L", d.fit(i18n.Tf(lang, "%s – %d shots", get("title"), shots), codeX-x-8))
	code := digits(get("barcode"))
	switch {
	case get("combined") != "":
		d.SetFont("Helvetica", "I", 9)
		d.text(codeX, y, codeW, 6, "I", 9, "R", d.fit(i18n.Tf(lang, "Combined with %s", get("combined")), codeW))
	case code != "":
		key := barcode.RegisterTwoOfFive(d.Fpdf, code, true)
		barcode.Barcode(d.Fpdf, key, codeX, y, codeW, 12, false)
		d.text(codeX, y+12.5, codeW, 3, "", 7, "C", code)
	}
}

// resultsPerRow is the number of series boxes that fit beside the total in a block w wide.
func resultsPerRow(w float64) int {
	return max(int((w-44)/14.5)+1, 1)
}

// seriesOf returns the points of every series of a programme.
func seriesOf(get func(string) string) []string {
	var list []string
	for v := get("s1"); v != ""; v = get("s" + strconv.Itoa(len(list)+1)) {
		list = append(list, v)
	}
	return list
}

// resultsHeight is the height of a programme in a block of results w wide.
func resultsHeight(get func(string) string, w float64) float64 {
	rows := max((len(seriesOf(get))-1)/resultsPerRow(w), 0)
	h := 18 + 13*float64(rows)
	if get("award") != "" {
		h += 5
	}
	return h
}

// results draws the title, a box per series, the total and the award of a programme.
func (d *doc) results(lang i18n.Lang, get func(string) string, x, y, w float64) {
	d.SetFont("Helvetica", "B", 10)
	d.text(x, y, w, 6, "B", 10, "L", d.fit(get("title"), w))
	y += 7
	perRow := resultsPerRow(w)
	for i, v := range seriesOf(get) {
		if i > 0 && i%perRow == 0 {
			y += 13
		}
		bx := x + float64(i%perRow)*14.5
		d.Rect(bx, y, 13, 11, "D")
		d.text(bx, y+0.5, 13, 4, "", 7, "C", i18n.Tf(lang, "S%d", i+1))
		d.text(bx, y+4.5, 13, 6, "B", 10, "C", v)
	}
	right := x + w
	d.Rect(right-28, y, 28, 11, "D")
	d.text(right-28, y+0.5, 28, 4, "", 7, "C", i18n.T(lang, "TOTAL"))
	d.text(right-28, y+4.5, 28, 6, "B", 10, "C", get("total")+" / "+get("max"))
	if get("award") != "" {
		d.text(right-60, y+12, 60, 4, "", 8, "R", i18n.Tf(lang, "Award: %s", get("award")))
	}
}
