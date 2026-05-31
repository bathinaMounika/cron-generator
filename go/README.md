# cron-generator (Go)

[![Go Tests](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-tests.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-tests.yml)
[![Go Benchmarks](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bathinaMounika/cron-generator/go.svg)](https://pkg.go.dev/github.com/bathinaMounika/cron-generator/go)
[![Go Report Card](https://goreportcard.com/badge/github.com/bathinaMounika/cron-generator/go)](https://goreportcard.com/report/github.com/bathinaMounika/cron-generator/go)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](../LICENSE)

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

### GetCron -- single consolidated expression

`GetCron` returns one cron expression that fires `runsPerDay` times, fitting within
per-slot capacity limits alongside existing schedules. Use this when your scheduler
accepts a single cron spec rather than a list.

```go
spec, err := crongenerator.GetCron(
    []string{"0 * * * *"}, // existing crons
    48,                     // runs per day
    2,                      // max runs per slot
    30,                     // slot size in minutes
)
// "0,30 * * * *"
```

### When to use Generate vs GetCron

| | `Generate` | `GetCron` |
|---|---|---|
| Returns | Multiple `minute hour * * *` expressions | Single consolidated expression (e.g. `*/2 * * * *`) |
| Best for | Assigning individual job triggers | Schedulers that accept one cron spec |
| Dependencies | None (pure Go) | `github.com/robfig/cron/v3` |

### Error handling

Both functions return descriptive errors for invalid inputs:

```go
_, err := crongenerator.Generate(crongenerator.Config{
    RunsPerDay:      1,
    MaxRunsPerSlot:  1,
    SlotSizeMinutes: 7, // does not divide 1440
})
// err: "slotSizeMinutes (7) must evenly divide 1440"
```

### Config fields

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `ExistingCrons` | `[]string` | Valid 5-field Unix cron, daily only (`* * *` for day/month/weekday) | Schedules already in use to avoid conflicts |
| `RunsPerDay` | `int` | >= 0 for `Generate`, > 0 for `GetCron` | Number of new runs to schedule per day |
| `MaxRunsPerSlot` | `int` | > 0 | Maximum runs allowed in any single time slot |
| `SlotSizeMinutes` | `int` | > 0, must evenly divide 1440 (e.g. 1, 5, 10, 15, 20, 30, 60) | Width of each time slot in minutes |

### Limitations

- Only daily schedules are supported (day-of-month, month, and day-of-week fields must be `*`).
- Cron expressions use standard 5-field Unix format: `minute hour * * *`.
- `SlotSizeMinutes` must evenly divide 1440 (24 hours).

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
