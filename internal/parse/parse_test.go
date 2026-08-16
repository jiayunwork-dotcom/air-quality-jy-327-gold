package parse

import (
	"strings"
	"testing"
)

// TestParseReadingsValid checks that a well-formed single-row CSV is parsed
// into exactly one Reading with the expected station and concentration.
func TestParseReadingsValid(t *testing.T) {
	csv := "station,ts,pm25,pm10,so2,no2,co,o3\n" +
		"A,2024-01-01T00:00:00Z,35.0,80.0,10.0,40.0,1.0,0.04\n"
	rs, err := ParseReadings(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs) != 1 {
		t.Fatalf("expected 1 reading, got %d", len(rs))
	}
	if rs[0].Station != "A" || rs[0].PM25 != 35.0 {
		t.Fatalf("unexpected reading: %+v", rs[0])
	}
}

// TestParseReadingsBadNumber checks that a non-numeric concentration yields an
// error rather than a zero value.
func TestParseReadingsBadNumber(t *testing.T) {
	csv := "station,ts,pm25,pm10,so2,no2,co,o3\n" +
		"A,2024-01-01T00:00:00Z,notanumber,80.0,10.0,40.0,1.0,0.04\n"
	if _, err := ParseReadings(strings.NewReader(csv)); err == nil {
		t.Fatal("expected error for bad number, got nil")
	}
}

// TestParseReadingsEmptyNonNil checks that a header-only CSV yields a
// non-nil empty slice rather than nil.
func TestParseReadingsEmptyNonNil(t *testing.T) {
	csv := "station,ts,pm25,pm10,so2,no2,co,o3\n"
	rs, err := ParseReadings(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rs == nil {
		t.Fatal("expected non-nil empty slice for header-only CSV")
	}
	if len(rs) != 0 {
		t.Fatalf("expected 0 readings, got %d", len(rs))
	}
}

// TestByStationNil checks that a nil input returns a non-nil, empty map.
func TestByStationNil(t *testing.T) {
	m := ByStation(nil)
	if m == nil {
		t.Fatal("expected non-nil map for nil input")
	}
	if len(m) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(m))
	}
}
