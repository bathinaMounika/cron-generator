# Contributing to cron-generator

Thank you for considering a contribution! This guide covers the basics.

## Reporting issues

Open a [GitHub Issue](https://github.com/bathinaMounika/cron-generator/issues) with:

- A clear title and description.
- Steps to reproduce (if applicable).
- Expected vs actual behavior.

## Development setup

### Go

```bash
cd go
go test ./...                          # unit tests
go test -run ^$ -bench . -benchmem     # benchmarks
```

### Python

```bash
cd python
pip install -e ".[dev]"
pytest
```

### TypeScript

```bash
cd typescript
npm install
npm test
```

## Submitting changes

1. Fork the repository and create a feature branch from `main`.
2. Write tests for new functionality.
3. Run existing tests to ensure nothing is broken.
4. Keep commits focused -- one logical change per commit.
5. Open a pull request with a clear description of the change.

## Code style

- **Go** -- follow `gofmt` and `golangci-lint` defaults.
- **Python** -- follow PEP 8; use `ruff` for linting.
- **TypeScript** -- follow the existing ESLint config.

## Versioning

This project follows [Semantic Versioning](https://semver.org/). Breaking changes increment the major version.

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
