# Cron Generator

[![Go Tests](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-tests.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-tests.yml)
[![Go Benchmarks](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml/badge.svg)](https://github.com/bathinaMounika/cron-generator/actions/workflows/go-benchmarks.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bathinaMounika/cron-generator/go.svg)](https://pkg.go.dev/github.com/bathinaMounika/cron-generator/go)
[![Go Report Card](https://goreportcard.com/badge/github.com/bathinaMounika/cron-generator/go)](https://goreportcard.com/report/github.com/bathinaMounika/cron-generator/go)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

Multi-language SDK for generating **daily cron expressions** spread evenly across time slots, while respecting existing schedules and per-slot capacity limits.

Recent tuning significantly improved `GetCron` throughput and memory efficiency in realistic production-like cases.
See exact before/after numbers in [Go performance tuning notes](go/README.md#performance-tuning-notes).
Highlights include up to ~31% lower latency and ~85% fewer allocations on hot `GetCron` paths.

## Use cases

- **Job orchestration platforms** -- spread batch jobs across the day to avoid thundering-herd spikes.
- **SaaS scheduling services** -- generate non-conflicting cron schedules for tenants sharing infrastructure.
- **CI/CD pipelines** -- distribute scheduled builds evenly to reduce peak runner load.
- **Monitoring and alerting** -- space health-check crons to maintain steady observability coverage.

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
├── go/              # Go module
├── python/          # PyPI package
├── typescript/      # npm package
├── examples/        # Runnable demos for each language
├── .github/         # CI workflows, issue & PR templates
├── CONTRIBUTING.md  # How to contribute
├── CHANGELOG.md     # Version history
├── SECURITY.md      # Vulnerability reporting
├── LICENSE          # Apache 2.0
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

Or use `GetCron` for a single consolidated expression:

```go
spec, err := crongenerator.GetCron(
    []string{"0 * * * *"}, 48, 2, 30,
)
// "0,30 * * * *"
```

See [Go README](go/README.md) for `Generate` vs `GetCron` guidance, config fields, and error handling.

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

## Promotion checklist

Steps to increase visibility after publishing:

- [ ] Add GitHub topic tags: `cron`, `cron-generator`, `scheduler`, `go`, `golang`, `cron-expression`
- [ ] Submit to [Awesome Go](https://github.com/avelino/awesome-go) under "Job Scheduler" or "Utilities"
- [ ] Write a blog post or [dev.to](https://dev.to) article introducing the library and benchmark results
- [ ] Share on [r/golang](https://www.reddit.com/r/golang/), [Go Forum](https://forum.golangbridge.org/), [Hacker News](https://news.ycombinator.com/), and X/Twitter
- [ ] Verify [pkg.go.dev](https://pkg.go.dev/github.com/bathinaMounika/cron-generator/go) listing after first `go get`
- [ ] Add `repository` URL to `python/pyproject.toml` for PyPI discoverability

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, code style, and how to submit changes.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
