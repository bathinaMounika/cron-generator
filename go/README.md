# cron-generator (Go)

[![Go Benchmarks](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)
[![Benchmark Trend](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/bathinaMounika/cron-generator/gh-pages/dev/bench/benchmark-data.json)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)

Generate cron expressions distributed across daily time slots.

## Install

```bash
go get github.com/bathinaMounika/cron-generator/go
```

## Usage

```go
package main

import (
	"fmt"

	crongenerator "github.com/bathinaMounika/cron-generator/go"
)

func main() {
	crons, err := crongenerator.Generate(crongenerator.Config{
		ExistingCrons:   []string{},
		RunsPerDay:      4,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(crons)
	// [0 0 * * * 0 6 * * * 0 12 * * * 0 18 * * *]
}
```

## Development

```bash
go test ./...
```

## Performance benchmarks

`cron-generator` is designed for low-latency schedule generation in request/response services and batch planners.

Run benchmarks locally:

```bash
go test -run ^$ -bench . -benchmem
```

Measured on Linux amd64 (13th Gen Intel Core i5-1345U):

- `BenchmarkGenerate/HourlySpread_EmptyExisting`: `3.67 us/op`, `3001 B/op`, `45 allocs/op`
- `BenchmarkGenerate/QuarterHour_DenseExisting`: `66.23 us/op`, `39071 B/op`, `344 allocs/op`
- `BenchmarkGenerate/MinuteSlots_HighDemand`: `1.26 ms/op`, `328264 B/op`, `3053 allocs/op`
- `BenchmarkGetCron/Hourly24Runs`: `91.25 us/op`, `3329 B/op`, `149 allocs/op`
- `BenchmarkGetCron/HalfHourly48Runs`: `129.55 us/op`, `5427 B/op`, `225 allocs/op`
- `BenchmarkGetCron/QuarterHourly96Runs`: `189.98 us/op`, `9373 B/op`, `364 allocs/op`

These numbers show sub-millisecond performance for common generation workloads, with predictable scaling as slot density and daily run count increase.

## Performance tuning notes

The `GetCron` path was optimized to reduce allocations in slot simulation and candidate evaluation loops.

Benchmark command used for before/after:

```bash
go test -run ^$ -bench '^BenchmarkGetCron$' -benchmem
```

Measured on Linux amd64 (13th Gen Intel Core i5-1345U):

- `BenchmarkGetCron/Hourly24Runs`
  - Before: `90513 ns/op`, `3330 B/op`, `149 allocs/op`
  - After: `74670 ns/op`, `1488 B/op`, `47 allocs/op`
  - Improvement: ~`17.5%` faster, ~`55.3%` less memory, ~`68.5%` fewer allocations
- `BenchmarkGetCron/HalfHourly48Runs`
  - Before: `119999 ns/op`, `5427 B/op`, `225 allocs/op`
  - After: `87500 ns/op`, `1929 B/op`, `50 allocs/op`
  - Improvement: ~`27.1%` faster, ~`64.5%` less memory, ~`77.8%` fewer allocations
- `BenchmarkGetCron/QuarterHourly96Runs`
  - Before: `156914 ns/op`, `9373 B/op`, `364 allocs/op`
  - After: `107774 ns/op`, `2889 B/op`, `55 allocs/op`
  - Improvement: ~`31.3%` faster, ~`69.2%` less memory, ~`84.9%` fewer allocations

## Publish

Tag a release on GitHub; consumers install via:

```bash
go get github.com/bathinaMounika/cron-generator/go@v0.1.0
```
