package aqi

import (
	"fmt"

	"air-quality/internal/parse"
)

// bp maps a concentration range [cLo,cHi] to an AQI index range [iLo,iHi].
type bp struct {
	cLo, cHi, iLo, iHi float64
}

// tables holds EPA-style AQI breakpoint tables per pollutant. Concentration
// units follow the common EPA conventions (µg/m³ for pm25/pm10/so2/no2, ppm for
// co/o3); the algorithm is unit-agnostic as long as values are self-consistent.
var tables = map[string][]bp{
	"pm25": {
		{0.0, 12.0, 0, 50},
		{12.1, 35.4, 51, 100},
		{35.5, 55.4, 101, 150},
		{55.5, 150.4, 151, 200},
		{150.5, 250.4, 201, 300},
		{250.5, 350.4, 301, 400},
		{350.5, 500.4, 401, 500},
	},
	"pm10": {
		{0, 54, 0, 50},
		{55, 154, 51, 100},
		{155, 254, 101, 150},
		{255, 354, 151, 200},
		{355, 424, 201, 300},
		{425, 504, 301, 400},
		{505, 604, 401, 500},
	},
	"so2": {
		{0, 35, 0, 50},
		{36, 75, 51, 100},
		{76, 185, 101, 150},
		{186, 304, 151, 200},
		{305, 604, 201, 300},
		{605, 804, 301, 400},
		{805, 1004, 401, 500},
	},
	"no2": {
		{0, 53, 0, 50},
		{54, 100, 51, 100},
		{101, 360, 101, 150},
		{361, 649, 151, 200},
		{650, 1249, 201, 300},
		{1250, 1649, 301, 400},
		{1650, 2049, 401, 500},
	},
	"co": {
		{0.0, 4.4, 0, 50},
		{4.5, 9.4, 51, 100},
		{9.5, 12.4, 101, 150},
		{12.5, 15.4, 151, 200},
		{15.5, 30.4, 201, 300},
		{30.5, 40.4, 301, 400},
		{40.5, 50.4, 401, 500},
	},
	"o3": {
		{0.0, 0.054, 0, 50},
		{0.055, 0.070, 51, 100},
		{0.071, 0.085, 101, 150},
		{0.086, 0.105, 151, 200},
		{0.106, 0.200, 201, 300},
		{0.201, 0.404, 301, 400},
		{0.405, 0.504, 401, 500},
	},
}

// SubIndex returns the EPA AQI sub-index for a pollutant at the given
// concentration. It returns an error for an unknown pollutant name or a
// negative concentration.
func SubIndex(pollutant string, conc float64) (int, error) {
	t, ok := tables[pollutant]
	if !ok {
		return 0, fmt.Errorf("unknown pollutant: %q", pollutant)
	}
	if conc < 0 {
		return 0, fmt.Errorf("negative concentration for %q: %v", pollutant, conc)
	}
	for _, b := range t {
		if conc >= b.cLo && conc <= b.cHi {
			iq := (b.iHi-b.iLo)/(b.cHi-b.cLo)*(conc-b.cLo) + b.iLo
			return int(iq + 0.5), nil
		}
	}
	// Concentration above the highest breakpoint: extrapolate and clamp to 500.
	last := t[len(t)-1]
	iq := (last.iHi-last.iLo)/(last.cHi-last.cLo)*(conc-last.cLo) + last.iLo
	if iq > 500 {
		iq = 500
	}
	return int(iq + 0.5), nil
}

// pollutants lists the six monitored pollutants in a stable order.
var pollutants = []string{"pm25", "pm10", "so2", "no2", "co", "o3"}

// AQI returns the overall AQI for a reading, defined as the maximum sub-index
// across all pollutants. Pollutants with invalid (negative) concentrations are
// skipped.
func AQI(r parse.Reading) int {
	best := 0
	for _, p := range pollutants {
		var c float64
		switch p {
		case "pm25":
			c = r.PM25
		case "pm10":
			c = r.PM10
		case "so2":
			c = r.SO2
		case "no2":
			c = r.NO2
		case "co":
			c = r.CO
		case "o3":
			c = r.O3
		}
		idx, err := SubIndex(p, c)
		if err != nil {
			continue
		}
		if idx > best {
			best = idx
		}
	}
	return best
}

// Level returns the EPA category name for an AQI value, clamping negative
// values to "Good" and values above 500 to "Hazardous".
func Level(aqi int) string {
	switch {
	case aqi < 0:
		return "Good"
	case aqi <= 50:
		return "Good"
	case aqi <= 100:
		return "Moderate"
	case aqi <= 150:
		return "Unhealthy for Sensitive Groups"
	case aqi <= 200:
		return "Unhealthy"
	case aqi <= 300:
		return "Very Unhealthy"
	case aqi <= 500:
		return "Hazardous"
	default:
		return "Hazardous"
	}
}
