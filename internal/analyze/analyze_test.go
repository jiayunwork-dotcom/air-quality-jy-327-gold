package analyze

import (
	"testing"
	"time"

	"air-quality/internal/parse"
)

// sampleReadings builds a small two-station dataset for analysis tests.
func sampleReadings() []parse.Reading {
	mk := func(station string, hour int, pm25 float64) parse.Reading {
		return parse.Reading{
			Station:   station,
			Timestamp: time.Date(2024, 1, 1, hour, 0, 0, 0, time.UTC),
			PM25:      pm25,
		}
	}
	return []parse.Reading{
		mk("A", 0, 55.0),
		mk("A", 3, 60.0),
		mk("B", 0, 15.0),
		mk("B", 6, 18.0),
	}
}

// TestWorstStationEmpty checks that empty input is an error condition.
func TestWorstStationEmpty(t *testing.T) {
	if _, err := WorstStation(nil); err == nil {
		t.Fatal("expected error for empty readings, got nil")
	}
}

// TestExceedanceRate checks the fraction of readings exceeding a limit.
func TestExceedanceRate(t *testing.T) {
	rs := sampleReadings()
	rate, err := ExceedanceRate(rs, "pm25", 20.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 2 of 4 readings exceed 20.0 µg/m³.
	if rate != 0.5 {
		t.Fatalf("expected exceedance rate 0.5, got %v", rate)
	}
}

// TestExceedanceRateUnknownPollutant checks that an unknown pollutant name
// is an error condition.
func TestExceedanceRateUnknownPollutant(t *testing.T) {
	rs := sampleReadings()
	if _, err := ExceedanceRate(rs, "xyz", 10.0); err == nil {
		t.Fatal("expected error for unknown pollutant, got nil")
	}
}

// TestPollutionRoseResultsIndependent checks that concentrations stay in
// their own sector slices and are not aliased across sectors.
func TestPollutionRoseResultsIndependent(t *testing.T) {
	mk := func(hour int, pm25 float64) parse.Reading {
		return parse.Reading{
			Station:   "A",
			Timestamp: time.Date(2024, 1, 1, hour, 0, 0, 0, time.UTC),
			PM25:      pm25,
		}
	}
	rs := []parse.Reading{mk(0, 10.0), mk(3, 20.0)}
	rose, err := PollutionRose(rs, "A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rose[0]) != 1 || rose[0][0] != 10.0 {
		t.Fatalf("sector 0 want [10], got %v", rose[0])
	}
	if len(rose[45]) != 1 || rose[45][0] != 20.0 {
		t.Fatalf("sector 45 want [20], got %v", rose[45])
	}
}

// TestPollutionRoseStationAbsent checks that a missing station is an error.
func TestPollutionRoseStationAbsent(t *testing.T) {
	rs := sampleReadings()
	if _, err := PollutionRose(rs, "Z"); err == nil {
		t.Fatal("expected error for absent station, got nil")
	}
}

// TestPollutionRoseSectors checks that all 8 sectors are present and that the
// per-sector slices contain the expected number of samples.
func TestPollutionRoseSectors(t *testing.T) {
	rs := sampleReadings()
	rose, err := PollutionRose(rs, "A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rose) != 8 {
		t.Fatalf("expected 8 sectors, got %d", len(rose))
	}
	sum := 0
	for _, v := range rose {
		sum += len(v)
	}
	if sum != 2 {
		t.Fatalf("expected 2 samples in rose for station A, got %d", sum)
	}
}
