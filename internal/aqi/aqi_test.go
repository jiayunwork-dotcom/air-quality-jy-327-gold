package aqi

import (
	"testing"

	"air-quality/internal/parse"
)

// TestSubIndexUnknownPollutant checks that an unknown pollutant name is an
// error condition.
func TestSubIndexUnknownPollutant(t *testing.T) {
	if _, err := SubIndex("xyz", 10.0); err == nil {
		t.Fatal("expected error for unknown pollutant, got nil")
	}
}

// TestAQIMax checks that the overall AQI equals the dominant (PM2.5) sub-index
// for a reading whose other pollutants are low.
func TestAQIMax(t *testing.T) {
	r := parse.Reading{
		PM25: 35.0, PM10: 10.0, SO2: 1.0, NO2: 1.0, CO: 0.2, O3: 0.01,
	}
	got := AQI(r)
	if got < 90 || got > 110 {
		t.Fatalf("expected AQI near 100 for pm25=35.0, got %d", got)
	}
}

// TestSubIndexAboveRangeClamps checks that a concentration above the last
// breakpoint still yields an AQI of at most 500.
func TestSubIndexAboveRangeClamps(t *testing.T) {
	got, err := SubIndex("pm25", 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 500 {
		t.Fatalf("expected AQI clamped to 500 for very high pm25, got %d", got)
	}
}

// TestLevelAt100IsModerate checks the Moderate / Unhealthy-for-Sensitive
// boundary at AQI 100.
func TestLevelAt100IsModerate(t *testing.T) {
	if Level(100) != "Moderate" {
		t.Fatalf("expected 100 to be Moderate, got %s", Level(100))
	}
}

// TestLevelClamp checks the category boundaries and graceful clamping of
// out-of-range AQI values.
func TestLevelClamp(t *testing.T) {
	if Level(-5) != "Good" {
		t.Fatal("expected negative AQI to clamp to Good")
	}
	if Level(999) != "Hazardous" {
		t.Fatal("expected AQI above 500 to clamp to Hazardous")
	}
	if Level(75) != "Moderate" {
		t.Fatalf("expected 75 to be Moderate, got %s", Level(75))
	}
	if Level(0) != "Good" {
		t.Fatalf("expected 0 to be Good, got %s", Level(0))
	}
}
