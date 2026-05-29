package crongenerator

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// slotMap tracks run counts per time slot (s0 … sN-1).
type slotMap map[string]int

func initializeSlotMap(numSlots int) slotMap {
	slots := make(slotMap, numSlots)
	for i := 0; i < numSlots; i++ {
		slots[fmt.Sprintf("s%d", i)] = 0
	}
	return slots
}

func updateSlotMap(slots slotMap, spec string, startTime, endTime time.Time, numSlots, slotSizeMinutes int) error {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return err
	}

	secondsPerSlot := slotSizeMinutes * 60
	t := startTime
	startDay := time.Now().UTC().Truncate(24 * time.Hour)

	for t.Before(endTime) {
		next := schedule.Next(t)
		if next.After(endTime) {
			break
		}

		startSeconds := int(next.Sub(startDay).Seconds())
		slotStart := startSeconds / secondsPerSlot
		slotEnd := (startSeconds + secondsPerSlot - 1) / secondsPerSlot

		slots[fmt.Sprintf("s%d", slotStart)]++

		if slotEnd < numSlots && slotEnd != slotStart {
			slots[fmt.Sprintf("s%d", slotEnd)]++
		}

		t = next
	}
	return nil
}

func generateMinuteOptions(runsPerHour, slotSizeMinutes int) []string {
	interval := 60 / runsPerHour
	var options []string
	for start := 0; start < interval; start += slotSizeMinutes {
		var combination []string
		for i := 0; i < runsPerHour; i++ {
			minute := (start + i*interval) % 60
			combination = append(combination, fmt.Sprintf("%d", minute))
		}
		options = append(options, strings.Join(combination, ","))
	}
	return options
}

func generateCandidateCron(runsPerDay, startHour int, fixedMinute string) (string, error) {
	if runsPerDay == 24 || runsPerDay > 24 {
		return fmt.Sprintf("%s * * * *", fixedMinute), nil
	}

	interval := float64(minutesPerDay) / float64(runsPerDay)
	intervalHours := int(math.Round(interval / 60.0))

	if runsPerDay == 1 {
		return fmt.Sprintf("%s %d * * *", fixedMinute, startHour), nil
	}
	if intervalHours*runsPerDay == 24 {
		end := 23
		step := intervalHours
		if startHour == 0 {
			return fmt.Sprintf("%s */%d * * *", fixedMinute, step), nil
		}
		return fmt.Sprintf("%s %d-%d/%d * * *", fixedMinute, startHour, end, step), nil
	}

	return "", fmt.Errorf("unable to generate cron expression")
}

func suggestCron(existingCrons []string, runsPerDay int, startTime, endTime time.Time, numSlots, maxRunsPerSlot, slotSizeMinutes int) (string, error) {
	slots := initializeSlotMap(numSlots)
	for _, spec := range existingCrons {
		if err := updateSlotMap(slots, spec, startTime, endTime, numSlots, slotSizeMinutes); err != nil {
			return "", err
		}
	}

	maxStartHour := 24 / runsPerDay
	if maxStartHour == 0 {
		maxStartHour = 1
	}

	runsPerHour := int(math.Ceil(float64(runsPerDay) / 24.0))
	minuteOptions := generateMinuteOptions(runsPerHour, slotSizeMinutes)

	for _, fixedMinute := range minuteOptions {
		for startHour := 0; startHour < maxStartHour; startHour++ {
			candidateSpec, err := generateCandidateCron(runsPerDay, startHour, fixedMinute)
			if err != nil {
				continue
			}

			maxRuns := 0
			candidateSlots := initializeSlotMap(numSlots)
			if err := updateSlotMap(candidateSlots, candidateSpec, startTime, endTime, numSlots, slotSizeMinutes); err != nil {
				continue
			}
			for k, count := range candidateSlots {
				if candidateSlots[k] > 0 && candidateSlots[k]+slots[k] > maxRuns {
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

// GetCron returns a single cron expression with runsPerDay daily runs that fits
// within maxRunsPerSlot per slotSizeMinutes-wide slot, accounting for existingCrons.
func GetCron(existingCrons []string, runsPerDay, maxRunsPerSlot, slotSizeMinutes int) (string, error) {
	if runsPerDay <= 0 {
		return "", fmt.Errorf("runsPerDay must be positive")
	}

	numSlots := minutesPerDay / slotSizeMinutes
	startTime := time.Now().UTC().Truncate(24 * time.Hour).Add(-time.Second)
	endTime := startTime.Add(24*time.Hour - 60*time.Second)

	return suggestCron(existingCrons, runsPerDay, startTime, endTime, numSlots, maxRunsPerSlot, slotSizeMinutes)
}
