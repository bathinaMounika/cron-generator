// Package crongenerator generates cron expressions distributed across daily time slots
// while respecting existing schedules and per-slot capacity limits.
package crongenerator

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const minutesPerDay = 1440

var dayFieldNames = [...]string{"day-of-month", "month", "day-of-week"}

// Config holds inputs for cron generation.
type Config struct {
	// ExistingCrons lists cron expressions already in use. New schedules will
	// avoid conflicting with these. Each entry must be a valid 5-field Unix
	// cron with wildcard day/month/weekday fields (e.g. "30 */2 * * *").
	ExistingCrons []string

	// RunsPerDay is the number of new cron runs to distribute across the day.
	// Must be >= 0 for Generate and > 0 for GetCron.
	RunsPerDay int

	// MaxRunsPerSlot is the maximum number of runs (existing + new) allowed in
	// any single time slot. Must be > 0.
	MaxRunsPerSlot int

	// SlotSizeMinutes is the width of each time slot in minutes. Must be > 0
	// and must evenly divide 1440 (e.g. 1, 5, 10, 15, 20, 30, 60).
	SlotSizeMinutes int
}

// Generate returns new daily cron expressions (minute hour * * *) spread across
// the day, avoiding conflicts with existing schedules.
//
// It returns an error if SlotSizeMinutes does not evenly divide 1440, if
// MaxRunsPerSlot is not positive, or if the requested RunsPerDay exceeds the
// available slot capacity.
func Generate(cfg Config) ([]string, error) {
	if cfg.RunsPerDay < 0 {
		return nil, errors.New("runsPerDay must be >= 0")
	}
	if cfg.RunsPerDay == 0 {
		return []string{}, nil
	}
	if cfg.MaxRunsPerSlot <= 0 {
		return nil, errors.New("maxRunsPerSlot must be > 0")
	}
	if cfg.SlotSizeMinutes <= 0 {
		return nil, errors.New("slotSizeMinutes must be > 0")
	}
	if minutesPerDay%cfg.SlotSizeMinutes != 0 {
		return nil, fmt.Errorf("slotSizeMinutes (%d) must evenly divide %d", cfg.SlotSizeMinutes, minutesPerDay)
	}

	slotsPerDay := minutesPerDay / cfg.SlotSizeMinutes
	slotRuns := make([]int, slotsPerDay)
	minuteOccupied := make([]bool, minutesPerDay)

	for _, expr := range cfg.ExistingCrons {
		trimmed := strings.TrimSpace(expr)
		if trimmed == "" {
			continue
		}
		times, err := dailyRunMinutes(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid existing cron %q: %w", expr, err)
		}
		for _, mod := range times {
			slot := mod / cfg.SlotSizeMinutes
			slotRuns[slot]++
			minuteOccupied[mod] = true
		}
	}

	selectedSlots, err := pickSlots(slotRuns, cfg.RunsPerDay, cfg.MaxRunsPerSlot)
	if err != nil {
		return nil, err
	}

	selectedMinutes := make([]int, 0, len(selectedSlots))
	for _, slot := range selectedSlots {
		minute, err := pickMinuteInSlot(slot, cfg.SlotSizeMinutes, minuteOccupied)
		if err != nil {
			return nil, err
		}
		selectedMinutes = append(selectedMinutes, minute)
		slotRuns[slot]++
		minuteOccupied[minute] = true
	}

	sort.Ints(selectedMinutes)
	crons := make([]string, len(selectedMinutes))
	for i, minute := range selectedMinutes {
		hour := minute / 60
		min := minute % 60
		crons[i] = fmt.Sprintf("%d %d * * *", min, hour)
	}
	return crons, nil
}

func pickSlots(slotRuns []int, runsPerDay, maxRunsPerSlot int) ([]int, error) {
	slotsPerDay := len(slotRuns)
	occupancy := append([]int(nil), slotRuns...)
	selected := make([]int, 0, runsPerDay)

	for len(selected) < runsPerDay {
		preferred := 0
		if runsPerDay > 0 {
			preferred = (len(selected) * slotsPerDay) / runsPerDay
		}

		bestSlot := -1
		bestOcc := maxRunsPerSlot + 1
		bestDistance := slotsPerDay + 1
		for offset := 0; offset < slotsPerDay; offset++ {
			slot := (preferred + offset) % slotsPerDay
			if occupancy[slot] >= maxRunsPerSlot {
				continue
			}
			if occupancy[slot] < bestOcc {
				bestOcc = occupancy[slot]
				bestSlot = slot
				bestDistance = offset
				continue
			}
			if occupancy[slot] == bestOcc && offset < bestDistance {
				bestSlot = slot
				bestDistance = offset
			}
		}

		if bestSlot == -1 {
			return nil, fmt.Errorf("cannot place %d runs: only %d slot placements available under maxRunsPerSlot", runsPerDay, len(selected))
		}

		selected = append(selected, bestSlot)
		occupancy[bestSlot]++
	}

	return selected, nil
}

func pickMinuteInSlot(slot, slotSize int, occupied []bool) (int, error) {
	start := slot * slotSize
	end := start + slotSize
	if end > minutesPerDay {
		end = minutesPerDay
	}
	for minute := start; minute < end; minute++ {
		if !occupied[minute] {
			return minute, nil
		}
	}
	return 0, fmt.Errorf("no free minute in slot %d", slot)
}

func dailyRunMinutes(expr string) ([]int, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 cron fields, got %d", len(fields))
	}

	minutes, err := expandField(fields[0], 0, 59)
	if err != nil {
		return nil, fmt.Errorf("minute field: %w", err)
	}
	hours, err := expandField(fields[1], 0, 23)
	if err != nil {
		return nil, fmt.Errorf("hour field: %w", err)
	}

	// Only support daily schedules; reject month/day/week constraints beyond wildcard.
	for i, field := range fields[2:] {
		if field != "*" {
			return nil, fmt.Errorf("%s field %q is not supported (use *)", dayFieldNames[i], field)
		}
	}

	runs := make([]int, 0, len(minutes)*len(hours))
	seen := make([]bool, minutesPerDay)
	for _, hour := range hours {
		for _, minute := range minutes {
			mod := hour*60 + minute
			if seen[mod] {
				continue
			}
			seen[mod] = true
			runs = append(runs, mod)
		}
	}
	sort.Ints(runs)
	return runs, nil
}

func expandField(field string, minVal, maxVal int) ([]int, error) {
	if field == "*" {
		out := make([]int, 0, maxVal-minVal+1)
		for i := minVal; i <= maxVal; i++ {
			out = append(out, i)
		}
		return out, nil
	}

	parts := strings.Split(field, ",")
	seen := make([]bool, maxVal-minVal+1)
	out := make([]int, 0)

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("empty field segment")
		}

		step := 1
		base := part
		if strings.Contains(part, "/") {
			chunks := strings.Split(part, "/")
			if len(chunks) != 2 {
				return nil, fmt.Errorf("invalid step syntax %q", part)
			}
			base = chunks[0]
			parsedStep, err := strconv.Atoi(chunks[1])
			if err != nil || parsedStep <= 0 {
				return nil, fmt.Errorf("invalid step value in %q", part)
			}
			step = parsedStep
		}

		var values []int
		switch {
		case base == "*":
			for i := minVal; i <= maxVal; i += step {
				values = append(values, i)
			}
		case strings.Contains(base, "-"):
			bounds := strings.Split(base, "-")
			if len(bounds) != 2 {
				return nil, fmt.Errorf("invalid range %q", base)
			}
			start, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, fmt.Errorf("invalid range start in %q", base)
			}
			end, err := strconv.Atoi(bounds[1])

			if err != nil {
				return nil, fmt.Errorf("invalid range end in %q", base)
			}
			if start < minVal || end > maxVal || start > end {
				return nil, fmt.Errorf("range %q out of bounds [%d,%d]", base, minVal, maxVal)
			}
			for i := start; i <= end; i += step {
				values = append(values, i)
			}
		default:
			value, err := strconv.Atoi(base)
			if err != nil {
				return nil, fmt.Errorf("invalid value %q", base)
			}
			if value < minVal || value > maxVal {
				return nil, fmt.Errorf("value %d out of bounds [%d,%d]", value, minVal, maxVal)
			}
			values = append(values, value)
		}

		for _, value := range values {
			seenIdx := value - minVal
			if seen[seenIdx] {
				continue
			}
			seen[seenIdx] = true
			out = append(out, value)
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("field %q expanded to no values", field)
	}
	sort.Ints(out)
	return out, nil
}
