package crongenerator

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

func initializeSlotCounts(numSlots int) []int {
	return make([]int, numSlots)
}

func updateSlotCounts(slots []int, spec string, startTime, endTime, startDay time.Time, numSlots, slotSizeMinutes int) error {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return err
	}

	secondsPerSlot := slotSizeMinutes * 60
	t := startTime

	for t.Before(endTime) {
		next := schedule.Next(t)
		if next.After(endTime) {
			break
		}

		startSeconds := int(next.Sub(startDay).Seconds())
		slotStart := startSeconds / secondsPerSlot
		slotEnd := (startSeconds + secondsPerSlot - 1) / secondsPerSlot

		slots[slotStart]++

		if slotEnd < numSlots && slotEnd != slotStart {
			slots[slotEnd]++
		}

		t = next
	}
	return nil
}

func generateMinuteOptions(runsPerHour, slotSizeMinutes int) []string {
	interval := 60 / runsPerHour
	optionCap := interval / slotSizeMinutes
	if optionCap < 1 {
		optionCap = 1
	}
	options := make([]string, 0, optionCap)
	for start := 0; start < interval; start += slotSizeMinutes {
		combination := make([]string, 0, runsPerHour)
		for i := 0; i < runsPerHour; i++ {
			minute := (start + i*interval) % 60
			combination = append(combination, strconv.Itoa(minute))
		}
		options = append(options, strings.Join(combination, ","))
	}
	return options
}

func generateCandidateCron(runsPerDay, startHour int, fixedMinute string) (string, error) {
	if runsPerDay >= 24 {
		return fmt.Sprintf("%s * * * *", fixedMinute), nil
	}

	if runsPerDay == 1 {
		return fmt.Sprintf("%s %d * * *", fixedMinute, startHour), nil
	}
	if 24%runsPerDay == 0 {
		step := 24 / runsPerDay
		if startHour == 0 {
			return fmt.Sprintf("%s */%d * * *", fixedMinute, step), nil
		}
		return fmt.Sprintf("%s %d-23/%d * * *", fixedMinute, startHour, step), nil
	}

	return "", fmt.Errorf("unable to generate cron expression")
}

func suggestCron(existingCrons []string, runsPerDay int, startTime, endTime time.Time, numSlots, maxRunsPerSlot, slotSizeMinutes int) (string, error) {
	slots := initializeSlotCounts(numSlots)
	startDay := startTime.Add(time.Second)
	for _, spec := range existingCrons {
		if err := updateSlotCounts(slots, spec, startTime, endTime, startDay, numSlots, slotSizeMinutes); err != nil {
			return "", err
		}
	}

	maxStartHour := 24 / runsPerDay
	if maxStartHour == 0 {
		maxStartHour = 1
	}

	runsPerHour := (runsPerDay + 23) / 24
	minuteOptions := generateMinuteOptions(runsPerHour, slotSizeMinutes)
	candidateSlots := initializeSlotCounts(numSlots)

	for _, fixedMinute := range minuteOptions {
		for startHour := 0; startHour < maxStartHour; startHour++ {
			candidateSpec, err := generateCandidateCron(runsPerDay, startHour, fixedMinute)
			if err != nil {
				continue
			}

			clear(candidateSlots)
			if err := updateSlotCounts(candidateSlots, candidateSpec, startTime, endTime, startDay, numSlots, slotSizeMinutes); err != nil {
				continue
			}

			violatesCapacity := false
			for i, count := range candidateSlots {
				if count > 0 && count+slots[i] > maxRunsPerSlot {
					violatesCapacity = true
					break
				}
			}

			if !violatesCapacity {
				return candidateSpec, nil
			}
		}
	}
	return "", fmt.Errorf("unable to suggest cron expression")
}

// GetCron returns a single cron expression with runsPerDay daily runs that fits
// within maxRunsPerSlot per slotSizeMinutes-wide slot, accounting for
// existingCrons. Unlike Generate, it returns one consolidated expression
// (e.g. "0,30 * * * *") rather than multiple individual expressions.
//
// It returns an error if runsPerDay is not positive or if no valid schedule
// can be found within the capacity constraints.
func GetCron(existingCrons []string, runsPerDay, maxRunsPerSlot, slotSizeMinutes int) (string, error) {
	if runsPerDay <= 0 {
		return "", fmt.Errorf("runsPerDay must be positive")
	}

	numSlots := minutesPerDay / slotSizeMinutes
	startTime := time.Now().UTC().Truncate(24 * time.Hour).Add(-time.Second)
	endTime := startTime.Add(24*time.Hour - 60*time.Second)

	return suggestCron(existingCrons, runsPerDay, startTime, endTime, numSlots, maxRunsPerSlot, slotSizeMinutes)
}
