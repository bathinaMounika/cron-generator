# Cron Generator

[![Go Benchmarks](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)
[![Benchmark Trend](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/bathinaMounika/cron-generator/gh-pages/dev/bench/benchmark-data.json)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)

Multi-language SDK for generating **daily cron expressions** spread evenly across time slots, while respecting existing schedules and per-slot capacity limits.

Recent tuning significantly improved `GetCron` throughput and memory efficiency in realistic production-like cases.
See exact before/after numbers in [Go performance tuning notes](go/README.md#performance-tuning-notes).
Highlights include up to ~31% lower latency and ~85% fewer allocations on hot `GetCron` paths.

## Inputs

| Parameter | Go | Python | TypeScript | Description |
|-----------|-----|--------|------------|-------------|
| Existing crons | `ExistingCrons []string` | `existing_crons` | `existingCrons` | Cron expressions already in use |
| Runs per day | `RunsPerDay int` | `runs_per_day` | `runsPerDay` | Number of new crons to generate |
| Max runs per slot | `MaxRunsPerSlot int` | `max_runs_per_slot` | `maxRunsPerSlot` | Max crons allowed in the same slot |
| Slot size (minutes) | `SlotSizeMinutes int` | `slot_size_minutes` | `slotSizeMinutes` | Slot width (must divide 1440) |

Generated crons use standard 5-field Unix format: `minute hour * * *`.

## Repository layout

```
cron-generator/
├── go/           # Go module
├── python/       # PyPI package
├── typescript/   # npm package
├── LICENSE
└── README.md
```

## Quick start

### Go

```bash
go get github.com/bathinaMounika/cron-generator/go
```

```go
crons, err := crongenerator.Generate(crongenerator.Config{
    ExistingCrons:   []string{},
    RunsPerDay:      4,
    MaxRunsPerSlot:  1,
    SlotSizeMinutes: 60,
})
// ["0 0 * * *", "0 6 * * *", "0 12 * * *", "0 18 * * *"]
```

### Python

```bash
pip install cron-generator
```

```python
from cron_generator import Config, generate

crons = generate(Config(
    existing_crons=[],
    runs_per_day=4,
    max_runs_per_slot=1,
    slot_size_minutes=60,
))
```

### TypeScript / Node.js

```bash
npm install @bathina_mounika/cron-generator
```

```typescript
import { generate } from "@bathina_mounika/cron-generator";

const crons = generate({
  existingCrons: [],
  runsPerDay: 4,
  maxRunsPerSlot: 1,
  slotSizeMinutes: 60,
});
```

## How it works

1. The day is divided into slots of `slotSizeMinutes` (e.g. 60 → 24 hourly slots).
2. Existing crons are parsed to count how many runs fall in each slot.
3. New crons are placed in the least-occupied slots, spread evenly across the day.
4. Within each slot, the first free minute is chosen to avoid exact time collisions.

## Performance

Go benchmarks show strong throughput for common scheduling patterns, including microsecond-level `Generate` calls for typical hourly spread scenarios.

Run:

```bash
cd go && go test -run ^$ -bench . -benchmem
```

See detailed benchmark results in [`go/README.md`](go/README.md).

## Publishing

| Language | Registry | Command |
|----------|----------|---------|
| Go | GitHub (module proxy) | Tag `go/v0.1.0` and push; users run `go get github.com/bathinaMounika/cron-generator/go@v0.1.0` |
| Python | PyPI | `cd python && python -m build && twine upload dist/*` |
| TypeScript | npm | `cd typescript && npm publish --access public` |

See language-specific READMEs in each folder for details.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
