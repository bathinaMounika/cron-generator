package main

import (
	"fmt"
	"log"

	crongenerator "github.com/bathinaMounika/cron-generator/go"
)

func main() {
	// Generate multiple cron expressions spread across the day.
	crons, err := crongenerator.Generate(crongenerator.Config{
		ExistingCrons:   []string{"0 0 * * *"},
		RunsPerDay:      4,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Generate:", crons)

	// GetCron returns a single consolidated cron expression.
	spec, err := crongenerator.GetCron(
		[]string{"0 * * * *"},
		48,
		2,
		30,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("GetCron:", spec)
}
