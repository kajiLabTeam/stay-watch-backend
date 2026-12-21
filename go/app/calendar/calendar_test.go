package calendar

import (
	"reflect"
	"testing"
)

func TestOpenDaysBetween(t *testing.T) {
	from, _ := ParseDate("2026-12-28")
	to, _ := ParseDate("2027-01-04")
	closed := map[string]bool{"2026-12-29": true, "2027-01-01": true, "2027-01-02": true}
	got := OpenDaysBetween(from, to, closed)
	want := []string{"2026-12-28", "2026-12-30", "2026-12-31", "2027-01-03", "2027-01-04"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOpenDaysBetweenSingleDay(t *testing.T) {
	d, _ := ParseDate("2026-12-22")
	if got := OpenDaysBetween(d, d, nil); len(got) != 1 || got[0] != "2026-12-22" {
		t.Fatalf("got %v", got)
	}
}

func TestValidateDateRange(t *testing.T) {
	a, _ := ParseDate("2026-01-01")
	b, _ := ParseDate("2026-12-31")
	if err := ValidateDateRange(b, a); err == nil {
		t.Error("from after to should fail")
	}
	if err := ValidateDateRange(a, b); err != nil {
		t.Errorf("one year should pass: %v", err)
	}
	if err := ValidateDateRange(a, a.AddDate(4, 0, 0)); err == nil {
		t.Error("four years should fail")
	}
}

func TestParseDate(t *testing.T) {
	if _, err := ParseDate("2026-13-01"); err == nil {
		t.Error("invalid month should fail")
	}
	d, err := ParseDate("2026-12-22")
	if err != nil || d.Hour() != 0 || d.Format(DateLayout) != "2026-12-22" {
		t.Fatalf("got %v, %v", d, err)
	}
}
