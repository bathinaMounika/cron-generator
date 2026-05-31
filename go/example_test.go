package crongenerator_test

import (
	"fmt"
	"log"

	crongenerator "github.com/bathinaMounika/cron-generator/go"
)

func ExampleGenerate() {
	crons, err := crongenerator.Generate(crongenerator.Config{
		ExistingCrons:   []string{},
		RunsPerDay:      4,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range crons {
		fmt.Println(c)
	}
	// Output:
	// 0 0 * * *
	// 0 6 * * *
	// 0 12 * * *
	// 0 18 * * *
}

func ExampleGenerate_withExisting() {
	crons, err := crongenerator.Generate(crongenerator.Config{
		ExistingCrons:   []string{"0 0 * * *"},
		RunsPerDay:      2,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(crons), "crons generated, none at midnight")
	// Output:
	// 2 crons generated, none at midnight
}

func ExampleGetCron() {
	spec, err := crongenerator.GetCron(
		[]string{"0 * * * *"},
		48,
		2,
		30,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(spec)
	// Output:
	// 0,30 * * * *
}
