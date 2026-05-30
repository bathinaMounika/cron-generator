package crongenerator

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

const (
	minutesPerDay = 24 * 60 // 1440 minutes in a day
)

// SlotMap tracks the number of runs in each slot (s0 to sN-1)
type SlotMap map[string]int

// InitializeSlotMap creates a map with s0 to sN-1 keys
func InitializeSlotMap(numSlots int) SlotMap {
	slots := make(SlotMap)
	for i := 0; i < numSlots; i++ {
		slots[fmt.Sprintf("s%d", i)] = 0
	}
	return slots
}

// UpdateSlotMap increments run counts if a cron falls into a slot
func UpdateSlotMap(slots SlotMap, spec string, startTime time.Time, endTime time.Time, numSlots int, slotSizeInMinutes int) error {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return err
	}

	// Calculate seconds per slot based on slot size in minutes
	secondsPerSlot := slotSizeInMinutes * 60

	t := startTime
	startDay := time.Now().UTC().Truncate(24 * time.Hour)

	for t.Before(endTime) {
		next := schedule.Next(t)
		if next.After(endTime) {
			break
		}

		// Calculate slot indices based on configurable slot size
		startSeconds := int(next.Sub(startDay).Seconds())
		slotStart := startSeconds / secondsPerSlot
		slotEnd := (startSeconds + secondsPerSlot - 1) / secondsPerSlot

		// Increment count in the start slot
		slots[fmt.Sprintf("s%d", slotStart)]++

		// If the run spans into the next slot, increment that too
		if slotEnd < numSlots && slotEnd != slotStart {
			slots[fmt.Sprintf("s%d", slotEnd)]++
		}

		t = next
	}
	return nil
}

// generates all possible equally spaced minute combinations
func generateMinuteOptions(runsPerHour int, slotSizeInMinutes int) []string {
	var options []string

	interval := 60 / runsPerHour

	// Generate all possible combinations
	for start := 0; start < interval; start += slotSizeInMinutes {
		var combination []string
		for i := 0; i < runsPerHour; i++ {
			minute := (start + i*interval) % 60
			combination = append(combination, fmt.Sprintf("%d", minute))
		}
		options = append(options, strings.Join(combination, ","))
	}
	return options
}

func GenerateCandidateCron(runsPerDay int, startHour int, fixedMinute string) (string, error) {
	if runsPerDay == 24 || runsPerDay > 24 {
		return fmt.Sprintf("%s * * * *", fixedMinute), nil
	}

	interval := minutesPerDay / float64(runsPerDay)
	intervalHours := int(math.Round(interval / 60.0))

	if runsPerDay == 1 {
		return fmt.Sprintf("%s %d * * *", fixedMinute, startHour), nil
	} else if intervalHours*runsPerDay == 24 {
		start := startHour
		end := 23
		step := intervalHours
		// print start, end, step
		if start == 0 {
			return fmt.Sprintf("%s */%d * * *", fixedMinute, step), nil
		}
		return fmt.Sprintf("%s %d-%d/%d * * *", fixedMinute, start, end, step), nil
	}

	return "", fmt.Errorf("unable to generate cron expression")
}

// SuggestCron suggests a cron schedule with configurable max runs per slot and equally spaced runs
func SuggestCron(existingCrons []string, runsPerDay int, startTime time.Time, endTime time.Time, numSlots int, maxRunsPerSlot int, slotSizeInMinutes int) (string, error) {
	// Initialize slot map
	slots := InitializeSlotMap(numSlots)

	// Update slot map with existing crons
	for _, spec := range existingCrons {
		if err := UpdateSlotMap(slots, spec, startTime, endTime, numSlots, slotSizeInMinutes); err != nil {
			return "", err
		}
	}

	maxStartHour := int(24 / runsPerDay)
	if maxStartHour == 0 {
		maxStartHour = 1 // Ensure at least one iteration for high runsPerDay
	}

	runsPerHour := int(math.Ceil(float64(runsPerDay) / 24.0))
	minuteOptions := generateMinuteOptions(runsPerHour, slotSizeInMinutes)

	for _, fixedMinute := range minuteOptions {
		for startHour := 0; startHour < maxStartHour; startHour++ {
			candidateSpec, err := GenerateCandidateCron(runsPerDay, startHour, fixedMinute)
			if err != nil {
				continue
			}

			// Check max runs per slot for slots used by candidate spec
			maxRuns := 0
			candidateSlots := InitializeSlotMap(numSlots)
			if err := UpdateSlotMap(candidateSlots, candidateSpec, startTime, endTime, numSlots, slotSizeInMinutes); err != nil {
				continue
			}
			for k, count := range candidateSlots {
				if (candidateSlots[k] > 0) && (candidateSlots[k]+slots[k] > maxRuns) {
					maxRuns = count + slots[k]
				}
			}

			if maxRuns <= maxRunsPerSlot {
				return candidateSpec, nil
			}
		}
	}
	return "", fmt.Errorf("unable to suggest cron expression")
}

func GetCron(existingCrons []string, runsPerDay int, maxRunsPerSlot int, slotSizeInMinutes int) (string, error) {
	if runsPerDay <= 0 {
		return "", fmt.Errorf("runsPerDay must be positive")
	}
	var numSlots = minutesPerDay / slotSizeInMinutes
	startTime := time.Now().UTC().Truncate(24 * time.Hour).Add(-time.Second)
	endTime := startTime.Add(24*time.Hour - 60*time.Second)

	spec, err := SuggestCron(existingCrons, runsPerDay, startTime, endTime, numSlots, maxRunsPerSlot, slotSizeInMinutes)
	fmt.Printf("Suggested cron: %s for %d runs per day\n", spec, runsPerDay)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return "", err
	}
	return spec, nil
}
