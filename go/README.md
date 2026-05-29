# cron-generator (Go)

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

## Publish

Tag a release on GitHub; consumers install via:

```bash
go get github.com/bathinaMounika/cron-generator/go@v0.1.0
```
