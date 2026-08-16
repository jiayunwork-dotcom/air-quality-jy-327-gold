# 题439 空气质量多站点监测与污染溯源分析 (air-quality)

A pure-CLI Go tool that ingests multi-station air-quality readings (CSV),
computes EPA-style AQI values, and performs simple pollution-source
apportionment: worst station by mean AQI, per-pollutant exceedance rates, and a
PM2.5 "pollution rose" grouped into 8 wind-direction-like sectors.

This is a **gold-state** implementation with no bugs planted — it is intended
as the reference ("题源") correct solution for a training question.

## Build

```bash
go build -o bin/air-quality .
```

## Run

```bash
# Read from a file:
air-quality -input example/readings.csv

# Read from stdin (CSV piped in):
cat example/readings.csv | air-quality
```

Flags:

- `-input <path>` — path to a CSV readings file. If omitted, reads from stdin.
- `-h` / `--help` — print usage and exit 2.

Exit codes:

- `0` — success.
- `1` — runtime error (missing/invalid input, parse failure, empty dataset).
- `2` — usage error (unknown flag / `-help`).

## Input format

CSV with header:

```
station,ts,pm25,pm10,so2,no2,co,o3
```

- `station` — station name (string).
- `ts` — RFC3339 timestamp, e.g. `2024-01-01T00:00:00Z`.
- `pm25,pm10,so2,no2,co,o3` — numeric concentrations.

## Package layout

- `internal/parse` — `Reading`, `ParseReadings`, `ByStation`.
- `internal/aqi` — `SubIndex`, `AQI`, `Level` (EPA AQI breakpoint tables).
- `internal/analyze` — `WorstStation`, `ExceedanceRate`, `PollutionRose`.

## Docker

```bash
docker build -t air-quality .
docker run --rm air-quality   # runs the binary with --help
```

## Tests

```bash
go vet ./...
go test ./...
```
