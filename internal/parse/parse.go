package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Reading is a single air-quality observation from one monitoring station.
type Reading struct {
	Station   string
	Timestamp time.Time
	PM25      float64
	PM10      float64
	SO2       float64
	NO2       float64
	CO        float64
	O3        float64
}

// ParseReadings reads CSV data whose header is:
//
//	station,ts,pm25,pm10,so2,no2,co,o3
//
// It returns the parsed readings. It returns an error on a malformed header,
// a row with the wrong number of fields, a bad RFC3339 timestamp, or a
// non-numeric concentration field.
func ParseReadings(r io.Reader) ([]Reading, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // validate field count manually for clear errors
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	want := []string{"station", "ts", "pm25", "pm10", "so2", "no2", "co", "o3"}
	if len(header) != len(want) {
		return nil, fmt.Errorf("header: expected %d columns, got %d", len(want), len(header))
	}
	for i, h := range header {
		if h != want[i] {
			return nil, fmt.Errorf("header: unexpected column %d %q, want %q", i, h, want[i])
		}
	}

	out := make([]Reading, 0)
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", line, err)
		}
		line++
		if len(rec) != 8 {
			return nil, fmt.Errorf("row %d: expected 8 fields, got %d", line, len(rec))
		}

		ts, err := time.Parse(time.RFC3339, rec[1])
		if err != nil {
			return nil, fmt.Errorf("row %d: bad timestamp %q: %w", line, rec[1], err)
		}

		fields := []string{"pm25", "pm10", "so2", "no2", "co", "o3"}
		nums := make([]float64, 6)
		for i := 0; i < 6; i++ {
			v, err := strconv.ParseFloat(rec[2+i], 64)
			if err != nil {
				return nil, fmt.Errorf("row %d: bad %s value %q: %w", line, fields[i], rec[2+i], err)
			}
			nums[i] = v
		}

		out = append(out, Reading{
			Station:   rec[0],
			Timestamp: ts,
			PM25:      nums[0],
			PM10:      nums[1],
			SO2:       nums[2],
			NO2:       nums[3],
			CO:        nums[4],
			O3:        nums[5],
		})
	}
	return out, nil
}

// ByStation groups readings by station name. A nil or empty input yields a
// non-nil, empty map.
func ByStation(readings []Reading) map[string][]Reading {
	out := make(map[string][]Reading)
	if readings == nil {
		return out
	}
	for _, rd := range readings {
		out[rd.Station] = append(out[rd.Station], rd)
	}
	return out
}
