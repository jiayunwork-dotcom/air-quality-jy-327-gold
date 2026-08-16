package main

import (
	"flag"
	"fmt"
	"os"

	"air-quality/internal/aqi"
	"air-quality/internal/analyze"
	"air-quality/internal/parse"
)

// main only parses flags and wires the internal packages together. All real
// logic lives in run(); main translates errors into process exit codes.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run parses flags, reads input, and prints a short analysis summary.
// Usage errors (unknown flag / -help) are handled by the flag package, which
// exits with code 2 after printing usage.
func run() error {
	input := flag.String("input", "", "path to CSV readings file (reads stdin if empty)")
	flag.Parse()

	var src *os.File
	if *input == "" {
		src = os.Stdin
	} else {
		f, err := os.Open(*input)
		if err != nil {
			return fmt.Errorf("open input: %w", err)
		}
		src = f
		defer f.Close()
	}

	readings, err := parse.ParseReadings(src)
	if err != nil {
		return fmt.Errorf("parse readings: %w", err)
	}

	worst, err := analyze.WorstStation(readings)
	if err != nil {
		return fmt.Errorf("worst station: %w", err)
	}

	rose, err := analyze.PollutionRose(readings, worst)
	if err != nil {
		return fmt.Errorf("pollution rose: %w", err)
	}

	overall := aqi.AQI(readings[0])
	fmt.Printf("readings:      %d\n", len(readings))
	fmt.Printf("worst station: %s\n", worst)
	fmt.Printf("first reading: AQI %d (%s)\n", overall, aqi.Level(overall))
	total := 0
	for _, v := range rose {
		total += len(v)
	}
	fmt.Printf("rose sectors:  %d (total PM2.5 samples: %d)\n", len(rose), total)
	return nil
}
