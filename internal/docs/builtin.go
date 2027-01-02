package docs

import (
	"math"

	"github.com/standblatt/server/internal/domain"
	"github.com/standblatt/server/internal/i18n"
)

// Built-in print forms: the documents Standblatt prints unless an event chooses a form of the club instead.
const (
	BuiltinWreathCard   = "wreath_card"
	BuiltinControlStrip = "control_strip"
	BuiltinLaneSheet    = "lane_sheet"
	BuiltinResultSheet  = "result_sheet"
)

// Builtin returns a built-in print form by key with its texts in lang; clubs copy them to change them.
func Builtin(key string, lang i18n.Lang) (domain.Layout, bool) {
	switch key {
	case BuiltinWreathCard:
		return domain.Layout{Width: 105, Height: 148, Source: domain.SourceResults, Elements: []domain.Element{
			{Type: "text", X: 30, Y: 94.5, W: 65, H: 6, Size: 10, Bold: true, Value: "{{shooter.lastname}}"},
			{Type: "text", X: 30, Y: 102.7, W: 50, H: 6, Size: 10, Value: "{{shooter.firstname}}"},
			{Type: "text", X: 85, Y: 102.7, W: 20, H: 6, Size: 10, Value: "{{shooter.birthyear}}"},
			{Type: "text", X: 30, Y: 111, W: 65, H: 5, Size: 10, Value: "{{club}}"},
			{Type: "text", X: 30, Y: 119.3, W: 65, H: 5, Size: 10, Value: "{{event.date}}"},
			{Type: "text", X: 15, Y: 131, W: 80, H: 4, Size: 8, Align: "R", Value: "{{event.organizer}}"},
			{Type: "text", X: 30, Y: 135.3, W: 65, H: 5, Size: 12, Bold: true, Value: "{{award.value}}"},
			{Type: "text", X: 30, Y: 140.3, W: 65, H: 4, Size: 8, Value: "{{award.value.words}}"},
		}}, true
	case BuiltinControlStrip:
		return domain.Layout{Width: 90.3, Height: 29, Source: domain.SourceRegistration, Elements: []domain.Element{
			{Type: "text", X: 2, Y: 1.5, W: 57, H: 3, Size: 7, Italic: true, Value: "{{event.name}}"},
			{Type: "text", X: 2, Y: 5, W: 57, H: 4, Size: 9, Bold: true, Value: "{{shooter.lastname}} {{shooter.firstname}}, {{shooter.birthday}}"},
			{Type: "text", X: 2, Y: 9.5, W: 57, H: 3.5, Size: 8, Value: "{{shooter.license}}"},
			{Type: "text", X: 2, Y: 13.5, W: 57, H: 3.5, Size: 8, Value: "{{club}}"},
			{Type: "text", X: 2, Y: 20, W: 12, H: 6, Size: 13, Bold: true, Value: "{{category.short}}"},
			{Type: "text", X: 16, Y: 20, W: 43, H: 3, Size: 7, Wrap: true, Value: "{{passes}}"},
			{Type: "qr", X: 63, Y: 1.5, W: 24, Value: "{{registration.code}}"},
			{Type: "text", X: 62, Y: 25.5, W: 26, H: 2.5, Size: 5, Bold: true, Align: "C", Value: "ID {{registration}}"},
		}}, true
	case BuiltinLaneSheet:
		return domain.Layout{Width: 148, Height: 210, Source: domain.SourceRegistration, Elements: append(
			sheetHead(i18n.T(lang, "LANE SHEET"), "{{shooter.name}}, {{shooter.birthday}}", 98, lang),
			domain.Element{Type: "qr", X: 112, Y: 32, W: 26, Value: "{{registration.code}}"},
			domain.Element{Type: "text", X: 110, Y: 58.5, W: 30, H: 3, Size: 6, Align: "C", Value: "ID {{registration}}"},
			domain.Element{Type: "line", X: 10, Y: 64, W: 128},
			domain.Element{Type: "text", X: 10, Y: 67, W: 128, H: 6, Size: 11, Bold: true, Value: "{{range}}"},
			domain.Element{Type: "text", X: 10, Y: 74, W: 128, H: 16, Size: 36, Bold: true, Value: i18n.T(lang, "LANE") + "  {{lane}}"},
			domain.Element{Type: "line", X: 10, Y: 93, W: 128},
			domain.Element{Type: "text", X: 10, Y: 97, W: 128, H: 6, Size: 11, Bold: true, Value: i18n.T(lang, "PROGRAMMES")},
			domain.Element{Type: "programmes", X: 10, Y: 106, W: 128, H: 98},
		)}, true
	case BuiltinResultSheet:
		return domain.Layout{Width: 148, Height: 210, Source: domain.SourceRegistration, Elements: append(
			sheetHead(i18n.T(lang, "RESULT SHEET"), "{{shooter.name}}, {{shooter.birthyear}}", 128, lang),
			domain.Element{Type: "line", X: 10, Y: 60, W: 128},
			domain.Element{Type: "results", X: 10, Y: 64, W: 128, H: 111},
			domain.Element{Type: "line", X: 10, Y: 177, W: 128},
			domain.Element{Type: "qr", X: 10, Y: 179, W: 22, Value: "{{ranking.url}}"},
			domain.Element{Type: "text", X: 36, Y: 179, W: 102, H: 6, Size: 10, Bold: true, Value: "{{ranking.title}}"},
			domain.Element{Type: "text", X: 36, Y: 185, W: 102, H: 4, Size: 7, Value: "{{ranking.url}}"},
			domain.Element{Type: "text", X: 36, Y: 194, W: 102, H: 6, Size: 10, Italic: true, Value: i18n.T(lang, "Thank you for taking part!")},
			domain.Element{Type: "text", X: 10, Y: 203, W: 128, H: 4, Size: 7, Align: "C", Value: "www.standblatt.ch"},
		)}, true
	}
	return domain.Layout{}, false
}

// sheetHead is the top of the built-in A5 sheets: title, event and the shooter's data in rows w wide. The event name
// gets the room the title leaves.
func sheetHead(title, name string, w float64, lang i18n.Lang) []domain.Element {
	d := newDoc("P", "A5", 0, 0)
	d.SetFont("Helvetica", "B", 16)
	nameW := max(58, math.Floor(124-d.GetStringWidth(d.tr(title))))
	els := []domain.Element{
		{Type: "text", X: 10, Y: 10, W: 128 - nameW, H: 9, Size: 16, Bold: true, Value: title},
		{Type: "text", X: 138 - nameW, Y: 10, W: nameW, H: 6, Size: 11, Bold: true, Align: "R", Value: "{{event.name}}"},
		{Type: "text", X: 80, Y: 16, W: 58, H: 5, Size: 9, Align: "R", Value: "{{event.date}}"},
		{Type: "text", X: 80, Y: 21, W: 58, H: 5, Size: 9, Align: "R", Value: "{{event.organizer}}"},
		{Type: "line", X: 10, Y: 28, W: 128},
	}
	for i, r := range [][2]string{{i18n.T(lang, "Name"), name}, {i18n.T(lang, "Club"), "{{club}}"}, {i18n.T(lang, "Category"), "{{category}}"}, {i18n.T(lang, "License"), "{{shooter.license}}"}} {
		y := 34 + float64(i)*5.5
		els = append(els,
			domain.Element{Type: "text", X: 10, Y: y, W: 25, H: 5, Size: 9, Value: r[0] + ":"},
			domain.Element{Type: "text", X: 35, Y: y, W: w - 25, H: 5, Size: 9, Bold: i == 0, Value: r[1]})
	}
	return els
}

// BuiltinKeys lists the built-in print forms.
var BuiltinKeys = []string{BuiltinLaneSheet, BuiltinControlStrip, BuiltinResultSheet, BuiltinWreathCard}
