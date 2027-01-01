package domain

import (
	"slices"
	"testing"
)

func TestClubKey(t *testing.T) {
	if got := ClubKey("  SG   Hilltown "); got != "sg hilltown" {
		t.Fatalf("got %q", got)
	}
}

func TestSimilarClubs(t *testing.T) {
	names := []string{"SG Hilltown", "S.G. Hilltown", "Pistolenclub Lakeside", "FSG Riverbank", "PC Lakeside", "Valley"}
	for _, c := range []struct {
		name string
		want []string
	}{
		{"sg hilltown", []string{"S.G. Hilltown"}},
		{"SG Hiltown", []string{"SG Hilltown", "S.G. Hilltown"}},
		{"Lakeside", []string{"PC Lakeside", "Pistolenclub Lakeside"}},
		{"FSG Riverbnak", []string{"FSG Riverbank"}},
		{"Mountain", nil},
		{"", nil},
	} {
		var got []string
		for _, i := range SimilarClubs(c.name, names) {
			got = append(got, names[i])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSimilarClubsWordOrderAndPlace(t *testing.T) {
	names := []string{
		"Hilltown Feldschützen", "Hilltown Pistolenschützen", "Lakeside Pistolenschützen", "Riverbank Pistolenschützen",
		"Valley-Mountain Pistolenschützen", "Wil Stadtschützen",
	}
	for _, c := range []struct {
		name string
		want []string
	}{
		{"Pistolenschützen Hilltown", []string{"Hilltown Pistolenschützen", "Hilltown Feldschützen"}},
		{"Pistolenschüzen Lakeside", []string{"Lakeside Pistolenschützen"}},
		{"PS Riverbank", []string{"Riverbank Pistolenschützen"}},
		{"PC Mountain", []string{"Valley-Mountain Pistolenschützen"}},
		{"PS Wil", []string{"Wil Stadtschützen"}},
		{"Pistolenschützen Seaport", nil},
	} {
		var got []string
		for _, i := range SimilarClubs(c.name, names) {
			got = append(got, names[i])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDigitsLicense(t *testing.T) {
	for in, want := range map[string]string{"": "", " 123 456 ": "123456", "12-3": "000123", "abc": "", "A-1234567": "1234567"} {
		if got := DigitsLicense(in); got != want {
			t.Errorf("DigitsLicense(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeLicense(t *testing.T) {
	for in, want := range map[string]string{"": "", " 123 ": "000123", "123456": "123456", "1234567": "1234567", "12a": "12a", "000001": "000001"} {
		if got := NormalizeLicense(in); got != want {
			t.Errorf("NormalizeLicense(%q) = %q, want %q", in, got, want)
		}
	}
}
