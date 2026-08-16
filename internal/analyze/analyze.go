package analyze

import (
	"fmt"

	"air-quality/internal/aqi"
	"air-quality/internal/parse"
)

// pollutantValue returns the concentration of the named pollutant in a reading,
// or an error for an unknown pollutant name.
func pollutantValue(r parse.Reading, pollutant string) (float64, error) {
	switch pollutant {
	case "pm25":
		return r.PM25, nil
	case "pm10":
		return r.PM10, nil
	case "so2":
		return r.SO2, nil
	case "no2":
		return r.NO2, nil
	case "co":
		return r.CO, nil
	case "o3":
		return r.O3, nil
	default:
		return 0, fmt.Errorf("unknown pollutant: %q", pollutant)
	}
}

// WorstStation returns the station with the highest mean AQI across its
// readings. Ties are broken by lexicographically smaller station name so the
// result is deterministic. It returns an error if readings is empty.
func WorstStation(readings []parse.Reading) (string, error) {
	if len(readings) == 0 {
		return "", fmt.Errorf("no readings provided")
	}
	groups := parse.ByStation(readings)
	bestStation := ""
	bestMean := -1.0
	for station, rs := range groups {
		sum := 0
		for _, r := range rs {
			sum += aqi.AQI(r)
		}
		mean := float64(sum) / float64(len(rs))
		if mean > bestMean || (mean == bestMean && station < bestStation) {
			bestMean = mean
			bestStation = station
		}
	}
	return bestStation, nil
}

// ExceedanceRate returns the fraction of readings where the named pollutant
// exceeds limit. It returns an error for empty input or an unknown pollutant.
func ExceedanceRate(readings []parse.Reading, pollutant string, limit float64) (float64, error) {
	if len(readings) == 0 {
		return 0, fmt.Errorf("no readings provided")
	}
	count := 0
	for _, r := range readings {
		v, err := pollutantValue(r, pollutant)
		if err != nil {
			return 0, err
		}
		if v > limit {
			count++
		}
	}
	return float64(count) / float64(len(readings)), nil
}

// sectorForHour maps an hour-of-day to one of 8 wind-direction-like sectors
// (0,45,...,315 degrees). In deployments where wind direction is not measured,
// the timestamp hour is used as a deterministic stand-in so the rose can still
// be computed reproducibly.
func sectorForHour(hour int) int {
	h := hour % 24
	if h < 0 {
		h += 24
	}
	return (h / 3) * 45
}

// PollutionRose groups the PM2.5 concentrations of a station's readings into 8
// wind-direction sectors keyed by sector angle (0,45,...,315). Each key maps to
// a slice of concentrations observed in that sector. It returns an error if the
// station has no readings.
func PollutionRose(readings []parse.Reading, station string) (map[int][]float64, error) {
	groups := parse.ByStation(readings)
	rs, ok := groups[station]
	if !ok {
		return nil, fmt.Errorf("station %q not found", station)
	}
	rose := make(map[int][]float64)
	// Pre-initialize all 8 sectors so the key set is always complete.
	for _, s := range []int{0, 45, 90, 135, 180, 225, 270, 315} {
		rose[s] = []float64{}
	}
	for _, r := range rs {
		sector := sectorForHour(r.Timestamp.Hour())
		rose[sector] = append(rose[sector], r.PM25)
	}
	return rose, nil
}
