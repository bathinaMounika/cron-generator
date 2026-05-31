# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Go test CI workflow with multi-version matrix, linting, and coverage.
- Go benchmark CI workflow with historical trend tracking.
- `GetCron` documentation and usage examples in READMEs.
- `ExampleGenerate` and `ExampleGetCron` testable godoc examples.
- `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`.
- GitHub Issue and PR templates.
- Dependabot configuration for Go, Python, and npm.
- Runnable examples in `examples/` for all three languages.

### Changed
- Optimized `Generate` hot path: replaced per-slot maps with boolean arrays,
  sort integers before formatting cron strings.
- Optimized `GetCron` hot path: replaced string-keyed slot maps with integer
  slices, added early-exit capacity checks, reduced allocations.
- Removed orphaned `go/suggest/` package (duplicate of `GetCron` with debug prints).

### Performance
- `Generate` (hourly spread): ~66% faster, ~82% fewer allocations.
- `GetCron` (96 runs/day): ~31% faster, ~85% fewer allocations.

## [0.1.0] - 2025-05-29

### Added
- Initial release with `Generate` and `GetCron` APIs.
- Go, Python, and TypeScript implementations.
- Apache License 2.0.

[Unreleased]: https://github.com/bathinaMounika/cron-generator/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/bathinaMounika/cron-generator/releases/tag/v0.1.0
