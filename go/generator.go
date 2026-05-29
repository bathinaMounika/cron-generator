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

// Config holds inputs for cron generation.
type Config struct {
	ExistingCrons   []string
	RunsPerDay      int
	MaxRunsPerSlot  int
	SlotSizeMinutes int
}

// Generate returns new daily cron expressions (minute hour * * *) spread across the day.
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
	slotMinutes := make([]map[int]struct{}, slotsPerDay)
	for i := range slotMinutes {
		slotMinutes[i] = make(map[int]struct{})
	}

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
			slotMinutes[slot][mod] = struct{}{}
		}
	}

	selectedSlots, err := pickSlots(slotRuns, cfg.RunsPerDay, cfg.MaxRunsPerSlot)
	if err != nil {
		return nil, err
	}

	crons := make([]string, 0, len(selectedSlots))
	for _, slot := range selectedSlots {
		minute, err := pickMinuteInSlot(slot, cfg.SlotSizeMinutes, slotMinutes[slot])
		if err != nil {
			return nil, err
		}
		hour := minute / 60
		min := minute % 60
		crons = append(crons, fmt.Sprintf("%d %d * * *", min, hour))
		slotRuns[slot]++
		slotMinutes[slot][minute] = struct{}{}
	}

	sort.Slice(crons, func(i, j int) bool {
		return cronMinuteOfDay(crons[i]) < cronMinuteOfDay(crons[j])
	})
	return crons, nil
}

func cronMinuteOfDay(expr string) int {
	fields := strings.Fields(expr)
	if len(fields) < 2 {
		return 0
	}
	minute, _ := strconv.Atoi(fields[0])
	hour, _ := strconv.Atoi(fields[1])
	return hour*60 + minute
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

func pickMinuteInSlot(slot, slotSize int, occupied map[int]struct{}) (int, error) {
	start := slot * slotSize
	end := start + slotSize
	if end > minutesPerDay {
		end = minutesPerDay
	}
	for minute := start; minute < end; minute++ {
		if _, ok := occupied[minute]; !ok {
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
		names := []string{"day-of-month", "month", "day-of-week"}
		if field != "*" {
			return nil, fmt.Errorf("%s field %q is not supported (use *)", names[i], field)
		}
	}

	runs := make([]int, 0, len(minutes)*len(hours))
	seen := make(map[int]struct{})
	for _, hour := range hours {
		for _, minute := range minutes {
			mod := hour*60 + minute
			if _, ok := seen[mod]; ok {
				continue
			}
			seen[mod] = struct{}{}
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
	seen := make(map[int]struct{})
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
			if _, ok := seen[value]; ok {
				continue
			}
			seen[value] = struct{}{}
			out = append(out, value)
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("field %q expanded to no values", field)
	}
	sort.Ints(out)
	return out, nil
}
